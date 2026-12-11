package delivery

import (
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
