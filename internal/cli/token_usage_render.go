package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"roundfix/internal/app"
	"roundfix/internal/runevent"
	"roundfix/internal/store"
)

// formatTokenTotals keeps absent reports distinct from reported zero usage.
func formatTokenTotals(totals store.TokenTotals) (tokens, cost string) {
	switch {
	case totals.Prompts == 0:
		tokens = "no prompts recorded"
	case totals.Tokens == nil:
		tokens = fmt.Sprintf("none reported by %d prompt(s)", totals.Prompts)
	default:
		tokens = fmt.Sprintf("%d from %d of %d prompt(s)", *totals.Tokens, totals.ReportedPrompts, totals.Prompts)
	}
	cost = "cost not reported"
	if len(totals.Costs) > 0 {
		amounts := make([]string, 0, len(totals.Costs))
		for _, reported := range totals.Costs {
			amounts = append(amounts, fmt.Sprintf("%.2f %s", reported.Amount, reported.Currency))
		}
		cost = fmt.Sprintf("cost %s from %d of %d Agent Session(s)", strings.Join(amounts, " + "), totals.CostSessions, totals.Sessions)
	}
	return tokens, cost
}

func printTokenTotals(output io.Writer, totals store.TokenTotals) {
	tokens, cost := formatTokenTotals(totals)
	fmt.Fprintf(output, "Tokens: %s; %s\n", tokens, cost)
}

func printImplementTokenUsage(ctx context.Context, runStore *store.Store, runID string, stdout, stderr io.Writer) {
	report, err := runStore.RunTokenUsage(context.WithoutCancel(ctx), runID)
	if err != nil {
		fmt.Fprintf(stderr, "%s: warning: token usage unavailable for Run %s: %v\n", app.Name, runID, err)
		fmt.Fprintln(stdout, "Tokens: unavailable")
		return
	}
	details, err := readUsageDetails(context.WithoutCancel(ctx), runStore, runID, report.Total)
	if err != nil {
		fmt.Fprintf(stderr, "%s: warning: stage usage unavailable: %v\n", app.Name, err)
	}
	fmt.Fprint(stdout, details.stages)
	if report.Total.Prompts == 0 {
		tokens, _ := formatTokenTotals(report.Total)
		fmt.Fprintf(stdout, "Tokens: %s\n", tokens)
		fmt.Fprint(stdout, details.review)
		return
	}
	printTokenTotals(stdout, report.Total)
	fmt.Fprint(stdout, details.review)
}

func printDeliveryUsage(output io.Writer, totals store.TokenTotals) {
	tokens, cost := formatTokenTotals(totals)
	if totals.Runs == 0 {
		fmt.Fprintln(output, "Usage: no Runs recorded")
		return
	}
	if totals.Tokens != nil {
		tokens = strings.Replace(tokens, strconv.FormatInt(*totals.Tokens, 10), strconv.FormatInt(*totals.Tokens, 10)+" tokens", 1)
	}
	fmt.Fprintf(output, "Usage: %s across %d Run(s); %s\n", tokens, totals.Runs, cost)
}

// usageDetails supplements durable totals without changing their accounting.
type usageDetails struct {
	stages, review string
	hasStages      bool
}

func readUsageDetails(ctx context.Context, runStore *store.Store, runID string, total store.TokenTotals) (usageDetails, error) {
	var details usageDetails
	report, err := runStore.RunStageTokenUsage(ctx, runID)
	if err != nil {
		return details, err
	}
	if report.Total.Prompts == total.Prompts && report.Total.ReportedPrompts == total.ReportedPrompts && sameTokenCount(report.Total.Tokens, total.Tokens) {
		var lines strings.Builder
		for _, stage := range report.Scopes {
			label := map[string]string{"task": "Task", "repair": "Repair", "review": "Review", "qa": "QA"}[stage.ScopeKind]
			if label == "" {
				label = stage.ScopeKind
			}
			tokens, cost := formatTokenTotals(stage.TokenTotals)
			fmt.Fprintf(&lines, "%s: %s; %s\n", label, tokens, cost)
		}
		details.stages = lines.String()
		details.hasStages = len(report.Scopes) > 0
	}
	var cursor int64
	reruns := map[string]bool{}
	var review store.TokenTotals
	for {
		events, err := runStore.RunEventsAfter(ctx, runID, cursor, 500)
		if err != nil {
			return details, err
		}
		if len(events) == 0 {
			break
		}
		for _, entry := range events {
			cursor = entry.Cursor
			switch entry.Event.Kind {
			case runevent.KindDaemonVerification:
				var payload struct {
					Task  string `json:"task"`
					Rerun bool   `json:"rerun"`
				}
				if err := json.Unmarshal(entry.Event.Payload, &payload); err != nil {
					return details, fmt.Errorf("decode Verification Rerun: %w", err)
				}
				if payload.Rerun && !reruns[payload.Task] {
					details.stages += fmt.Sprintf("Verification Rerun %s: no Agent turn\n", payload.Task)
					reruns[payload.Task] = true
				}
			case runevent.KindDeliveryReviewUsage:
				var payload struct {
					Usage reviewUsage `json:"usage"`
				}
				if err := json.Unmarshal(entry.Event.Payload, &payload); err != nil {
					return details, fmt.Errorf("decode pre-PR review usage: %w", err)
				}
				usage := payload.Usage
				review.Prompts += usage.Prompts
				review.ReportedPrompts += usage.ReportedPrompts
				addReviewCount(&review.Tokens, usage.TotalTokens)
			}
		}
	}
	if review.Prompts > 0 {
		tokens, _ := formatTokenTotals(review)
		details.review = fmt.Sprintf("Pre-PR review: %s; %d unreported prompt(s)\n", tokens, review.Prompts-review.ReportedPrompts)
	}
	return details, nil
}

func sameTokenCount(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
