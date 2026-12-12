package delivery

import "roundfix/internal/store"

type WaitEventKind string

type WaitEvent struct {
	Item      string
	Kind      WaitEventKind
	ParkClass ParkClass
	Detail    string
	Next      string
}

type WaitMark struct {
	Stage      store.DeliveryStage
	Blocker    string
	RetryCount int
	RunID      string
	// DecisionRunID names the Run whose decisions DecisionCursor covers. It is
	// kept apart from RunID because the item records an Implement Run only
	// after that Run exits, while its decisions are reported as they appear.
	DecisionRunID  string
	DecisionCursor int64
}

type DecisionLine struct {
	Item     string
	RunID    string
	Cursor   int64
	TaskID   string
	Question string
}

type WaitSnapshot struct {
	Items    map[string]WaitMark
	Question string
}

// DiffQueueWait compares observable decisions without mutating the previous snapshot.
func DiffQueueWait(prev WaitSnapshot, queue store.DeliveryQueue, decisions []DecisionLine) ([]WaitEvent, WaitSnapshot) {
	next := WaitSnapshot{Items: make(map[string]WaitMark)}
	var events []WaitEvent
	for _, item := range queue.Items {
		old := prev.Items[item.SpecSlug]
		mark := WaitMark{Stage: item.Stage, Blocker: item.Blocker, RetryCount: item.RetryCount, RunID: item.RunID, DecisionRunID: old.DecisionRunID, DecisionCursor: old.DecisionCursor}
		if mark.DecisionRunID == "" && mark.DecisionCursor > 0 {
			// A snapshot saved before DecisionRunID kept its cursor under RunID.
			mark.DecisionRunID = old.RunID
		}
		if item.Stage == store.DeliveryStageParked && (old.Stage != item.Stage || old.Blocker != item.Blocker || old.RetryCount != item.RetryCount || old.RunID != item.RunID) {
			class := ClassifyPark(queue, item)
			events = append(events, WaitEvent{Item: item.SpecSlug, Kind: "parked", ParkClass: class.Class, Detail: item.Blocker, Next: class.Next})
		}
		if item.Stage == store.DeliveryStageMerged && old.Stage != item.Stage {
			events = append(events, WaitEvent{Item: item.SpecSlug, Kind: "merged", Detail: item.MergeCommit, Next: "none"})
		}
		if runID, ok := decisionRunFor(item, old, decisions); ok {
			if runID != mark.DecisionRunID {
				mark.DecisionRunID, mark.DecisionCursor = runID, 0
			}
			floor := mark.DecisionCursor
			for _, line := range decisions {
				if line.Item != item.SpecSlug || line.RunID != runID || line.Cursor <= floor {
					continue
				}
				// Compare against the previous cursor so multiple questions in one event survive.
				events = append(events, WaitEvent{Item: item.SpecSlug, Kind: "decision-needed", Detail: line.TaskID + ": " + line.Question, Next: "roundfix deliver status"})
				mark.DecisionCursor = max(mark.DecisionCursor, line.Cursor)
			}
		}
		next.Items[item.SpecSlug] = mark
	}
	if question, ok := PendingQuestionFor(queue); ok {
		next.Question = question.SpecSlug + "\n" + question.Blocker
		if next.Question != prev.Question {
			events = append(events, WaitEvent{Item: question.SpecSlug, Kind: "question", Detail: question.Blocker, Next: question.Answer})
		}
	}
	return events, next
}

// decisionRunFor picks the Run whose decisions the item reports: the Run the
// item records, or a Run it has not recorded yet, such as the Implement Run
// still working or one that went straight to review before the item recorded
// it. A Run the item recorded and then replaced is never reported again.
func decisionRunFor(item store.DeliveryQueueItem, old WaitMark, decisions []DecisionLine) (string, bool) {
	runID, found := "", false
	for _, line := range decisions {
		if line.Item != item.SpecSlug {
			continue
		}
		if line.RunID == item.RunID {
			return line.RunID, true
		}
		replaced := old.RunID != "" && line.RunID == old.RunID
		if !found && !replaced {
			runID, found = line.RunID, true
		}
	}
	return runID, found
}
