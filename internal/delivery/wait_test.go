package delivery

import (
	"encoding/json"
	"testing"

	"roundfix/internal/store"
)

func TestDiffQueueWaitReportsEachDecisionEventOnce(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		prev      WaitSnapshot
		stage     store.DeliveryStage
		decisions []DecisionLine
		kinds     []WaitEventKind
	}{
		{"park", WaitSnapshot{Question: "spec\n" + BlockerQueueDeadline}, store.DeliveryStageParked, nil, []WaitEventKind{"parked"}},
		{"merge", WaitSnapshot{}, store.DeliveryStageMerged, nil, []WaitEventKind{"merged"}},
		{"decision", WaitSnapshot{}, store.DeliveryStageRunning, []DecisionLine{{Item: "spec", RunID: "run", Cursor: 1, TaskID: "task", Question: "choose"}}, []WaitEventKind{"decision-needed"}},
		{"unordered decisions", WaitSnapshot{}, store.DeliveryStageRunning, []DecisionLine{{Item: "spec", RunID: "run", Cursor: 3}, {Item: "spec", RunID: "run", Cursor: 1}, {Item: "other", RunID: "run", Cursor: 4}}, []WaitEventKind{"decision-needed", "decision-needed"}},
		{"new run", WaitSnapshot{Items: map[string]WaitMark{"spec": {RunID: "old", DecisionCursor: 9}}}, store.DeliveryStageRunning, []DecisionLine{{Item: "spec", RunID: "run", Cursor: 1}, {Item: "spec", RunID: "old", Cursor: 10}}, []WaitEventKind{"decision-needed"}},
		{"question", WaitSnapshot{Items: map[string]WaitMark{"spec": {Stage: store.DeliveryStageParked, Blocker: BlockerQueueDeadline, RunID: "run"}}}, store.DeliveryStageParked, nil, []WaitEventKind{"question"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			queue := store.DeliveryQueue{Items: []store.DeliveryQueueItem{{SpecSlug: "spec", RunID: "run", Stage: tc.stage, Blocker: BlockerQueueDeadline, MergeCommit: "commit"}}}
			events, next := DiffQueueWait(tc.prev, queue, tc.decisions)
			if len(events) != len(tc.kinds) {
				t.Fatalf("events = %+v", events)
			}
			for i, kind := range tc.kinds {
				if events[i].Kind != kind {
					t.Fatalf("event = %+v", events[i])
				}
			}
			repeated, _ := DiffQueueWait(next, queue, tc.decisions)
			if len(repeated) != 0 {
				t.Fatalf("repeated = %+v", repeated)
			}
		})
	}
}

func TestDiffQueueWaitIgnoresProgressStageChangesAndCapacityWaits(t *testing.T) {
	t.Parallel()
	for _, stage := range []store.DeliveryStage{store.DeliveryStageRunning, store.DeliveryStageReviewing, store.DeliveryStageQueued} {
		for _, blocker := range []string{"", "run-slot-wait: capacity", "machine-verification-capacity: waiting"} {
			queue := store.DeliveryQueue{Items: []store.DeliveryQueueItem{{SpecSlug: "spec", Stage: stage, Blocker: blocker}}}
			events, _ := DiffQueueWait(WaitSnapshot{}, queue, nil)
			if len(events) != 0 {
				t.Fatalf("stage %s: %+v", stage, events)
			}
		}
	}
}

func TestDiffQueueWaitReportsADecisionBeforeTheItemRecordsItsRun(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		recorded      string
		next          string
		stage         store.DeliveryStage
		previousLines []DecisionLine
	}{
		{"first Run went straight to review", "", "run", store.DeliveryStageReviewing, nil},
		{"retry Run not yet recorded", "old", "run", store.DeliveryStageReviewing, []DecisionLine{{Item: "spec", RunID: "old", Cursor: 7, TaskID: "task_01", Question: "old?"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var snapshot WaitSnapshot
			if tc.previousLines != nil {
				queue := store.DeliveryQueue{Items: []store.DeliveryQueueItem{{SpecSlug: "spec", RunID: tc.recorded, Stage: store.DeliveryStageRunning}}}
				events, next := DiffQueueWait(WaitSnapshot{}, queue, tc.previousLines)
				if len(events) != 1 {
					t.Fatalf("old decision events = %+v", events)
				}
				snapshot = next
			}
			decision := DecisionLine{Item: "spec", RunID: "run", Cursor: 3, TaskID: "task_02", Question: "choose?"}
			running := store.DeliveryQueue{Items: []store.DeliveryQueueItem{{SpecSlug: "spec", RunID: tc.recorded, Stage: store.DeliveryStageRunning}}}
			events, snapshot := DiffQueueWait(snapshot, running, []DecisionLine{decision})
			if len(events) != 1 || events[0].Kind != "decision-needed" || events[0].Detail != "task_02: choose?" {
				t.Fatalf("unrecorded Run events = %+v", events)
			}
			if mark := snapshot.Items["spec"]; mark.RunID != tc.recorded || mark.DecisionRunID != "run" || mark.DecisionCursor != 3 {
				t.Fatalf("mark = %+v", mark)
			}
			// The item records the Run only when Implement exits; the decision stays reported once.
			recorded := store.DeliveryQueue{Items: []store.DeliveryQueueItem{{SpecSlug: "spec", RunID: tc.next, Stage: tc.stage}}}
			if repeated, _ := DiffQueueWait(snapshot, recorded, []DecisionLine{decision}); len(repeated) != 0 {
				t.Fatalf("repeated = %+v", repeated)
			}
		})
	}
}

func TestDiffQueueWaitNeverReportsTheDecisionsOfAReplacedRun(t *testing.T) {
	t.Parallel()
	prev := WaitSnapshot{Items: map[string]WaitMark{"spec": {RunID: "old", Stage: store.DeliveryStageRunning}}}
	queue := store.DeliveryQueue{Items: []store.DeliveryQueueItem{{SpecSlug: "spec", RunID: "run", Stage: store.DeliveryStageRunning}}}
	events, next := DiffQueueWait(prev, queue, []DecisionLine{{Item: "spec", RunID: "old", Cursor: 5, TaskID: "task_01", Question: "stale?"}})
	if len(events) != 0 {
		t.Fatalf("events = %+v", events)
	}
	if mark := next.Items["spec"]; mark.DecisionRunID != "" || mark.DecisionCursor != 0 {
		t.Fatalf("mark = %+v", mark)
	}
}

func TestDiffQueueWaitKeepsTheCursorOfASnapshotSavedBeforeDecisionRunID(t *testing.T) {
	t.Parallel()
	// The previous implementation saved the cursor under RunID alone.
	var prev WaitSnapshot
	if err := json.Unmarshal([]byte(`{"Items":{"spec":{"Stage":"running","RunID":"run","DecisionCursor":4}}}`), &prev); err != nil {
		t.Fatal(err)
	}
	queue := store.DeliveryQueue{Items: []store.DeliveryQueueItem{{SpecSlug: "spec", RunID: "run", Stage: store.DeliveryStageRunning}}}
	acknowledged := DecisionLine{Item: "spec", RunID: "run", Cursor: 4, TaskID: "task_01", Question: "seen?"}
	events, next := DiffQueueWait(prev, queue, []DecisionLine{acknowledged})
	if len(events) != 0 {
		t.Fatalf("acknowledged decision reported again: %+v", events)
	}
	if mark := next.Items["spec"]; mark.DecisionRunID != "run" || mark.DecisionCursor != 4 {
		t.Fatalf("mark = %+v", mark)
	}
	fresh := DecisionLine{Item: "spec", RunID: "run", Cursor: 5, TaskID: "task_02", Question: "new?"}
	if events, _ := DiffQueueWait(next, queue, []DecisionLine{acknowledged, fresh}); len(events) != 1 || events[0].Detail != "task_02: new?" {
		t.Fatalf("events = %+v", events)
	}
}
