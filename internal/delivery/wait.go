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
	Stage          store.DeliveryStage
	Blocker        string
	RetryCount     int
	RunID          string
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
		mark := WaitMark{Stage: item.Stage, Blocker: item.Blocker, RetryCount: item.RetryCount, RunID: item.RunID}
		if old.RunID == item.RunID {
			mark.DecisionCursor = old.DecisionCursor
		}
		if item.Stage == store.DeliveryStageParked && (old.Stage != item.Stage || old.Blocker != item.Blocker || old.RetryCount != item.RetryCount || old.RunID != item.RunID) {
			class := ClassifyPark(queue, item)
			events = append(events, WaitEvent{Item: item.SpecSlug, Kind: "parked", ParkClass: class.Class, Detail: item.Blocker, Next: class.Next})
		}
		if item.Stage == store.DeliveryStageMerged && old.Stage != item.Stage {
			events = append(events, WaitEvent{Item: item.SpecSlug, Kind: "merged", Detail: item.MergeCommit, Next: "none"})
		}
		for _, line := range decisions {
			if line.Item != item.SpecSlug || line.RunID != item.RunID || line.Cursor <= mark.DecisionCursor {
				continue
			}
			// Compare against the previous cursor so multiple questions in one event survive.
			if line.Cursor > old.DecisionCursor || old.RunID != item.RunID {
				events = append(events, WaitEvent{Item: item.SpecSlug, Kind: "decision-needed", Detail: line.TaskID + ": " + line.Question, Next: "roundfix deliver status"})
			}
		}
		for _, line := range decisions {
			if line.Item == item.SpecSlug && line.RunID == item.RunID && line.Cursor > mark.DecisionCursor {
				mark.DecisionCursor = line.Cursor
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
