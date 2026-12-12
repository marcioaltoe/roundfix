package cli

import (
	"context"
	"encoding/json"
	"fmt"

	"roundfix/internal/delivery"
	"roundfix/internal/runevent"
	"roundfix/internal/store"
)

// deliveryDecisionLines reads the latest implement Run, including terminal Runs.
func deliveryDecisionLines(ctx context.Context, runStore *store.Store, gitRoot string, queue store.DeliveryQueue) ([]delivery.DecisionLine, error) {
	return decisionLinesOfStages(ctx, runStore, gitRoot, queue, func(stage store.DeliveryStage) bool {
		return stage == store.DeliveryStageRunning || stage == store.DeliveryStageParked
	})
}

// deliveryWaitDecisionLines also reads an item that has left Implement, so a
// Queue Wait still reports a decision of a Run that went straight to review
// between two of its reads. The wait's own cursor reports each decision once.
func deliveryWaitDecisionLines(ctx context.Context, runStore *store.Store, gitRoot string, queue store.DeliveryQueue) ([]delivery.DecisionLine, error) {
	return decisionLinesOfStages(ctx, runStore, gitRoot, queue, func(stage store.DeliveryStage) bool {
		return stage != store.DeliveryStageQueued && stage != store.DeliveryStageMerged
	})
}

func decisionLinesOfStages(ctx context.Context, runStore *store.Store, gitRoot string, queue store.DeliveryQueue, reads func(store.DeliveryStage) bool) ([]delivery.DecisionLine, error) {
	runs, err := runStore.ListRuns(ctx, store.ListRunsQuery{GitRoot: gitRoot, States: store.StatesAll})
	if err != nil {
		return nil, fmt.Errorf("read delivery decision Runs: %w", err)
	}
	var lines []delivery.DecisionLine
	for _, item := range queue.Items {
		if !reads(item.Stage) {
			continue
		}
		for _, run := range runs {
			if run.Kind != store.KindImplement || run.SpecSlug != item.SpecSlug || run.LocalBranch != item.Branch {
				continue
			}
			events, err := runStore.RunEventsOfKinds(ctx, run.ID, runevent.KindDaemonTask)
			if err != nil {
				return nil, fmt.Errorf("read delivery decisions: %w", err)
			}
			for _, event := range events {
				var task struct {
					Task            string   `json:"task"`
					Phase           string   `json:"phase"`
					DecisionsNeeded []string `json:"decisions_needed"`
				}
				if err := json.Unmarshal(event.Event.Payload, &task); err != nil {
					return nil, fmt.Errorf("read Task event of Run %s: %w", run.ID, err)
				}
				if task.Phase != "settled" {
					continue
				}
				for _, question := range task.DecisionsNeeded {
					lines = append(lines, delivery.DecisionLine{Item: item.SpecSlug, RunID: run.ID, Cursor: event.Cursor, TaskID: task.Task, Question: question})
				}
			}
			break
		}
	}
	return lines, nil
}

func renderDeliveryDecisionLines(decisions []delivery.DecisionLine) []string {
	var lines []string
	for _, decision := range decisions {
		lines = append(lines, fmt.Sprintf("Decision needed: %s %s: %s", decision.Item, decision.TaskID, decision.Question))
	}
	return lines
}
