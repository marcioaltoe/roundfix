package cli

import (
	"context"
	"encoding/json"
	"fmt"

	"roundfix/internal/agent"
	"roundfix/internal/runevent"
)

// reviewUsage records provider reports separately from the Run's token total.
// Nil counts remain absent when the provider did not report them.
type reviewUsage struct {
	Basis             string `json:"basis"`
	Prompts           int    `json:"prompts"`
	ReportedPrompts   int    `json:"reported_prompts"`
	TotalTokens       *int64 `json:"total_tokens,omitempty"`
	InputTokens       *int64 `json:"input_tokens,omitempty"`
	OutputTokens      *int64 `json:"output_tokens,omitempty"`
	CachedReadTokens  *int64 `json:"cached_read_tokens,omitempty"`
	CachedWriteTokens *int64 `json:"cached_write_tokens,omitempty"`
	ThoughtTokens     *int64 `json:"thought_tokens,omitempty"`
	Readings          int    `json:"readings"`
}

func (usage *reviewUsage) add(report agent.TurnUsage) {
	usage.Prompts++
	usage.Readings += report.Readings
	if report.Basis == "" {
		return
	}
	if usage.ReportedPrompts == 0 {
		usage.Basis = string(report.Basis)
	} else if usage.Basis != string(report.Basis) {
		usage.Basis = "mixed"
	}
	usage.ReportedPrompts++
	addReviewCount(&usage.TotalTokens, &report.TotalTokens)
	addReviewCount(&usage.InputTokens, report.InputTokens)
	addReviewCount(&usage.OutputTokens, report.OutputTokens)
	addReviewCount(&usage.CachedReadTokens, report.CachedReadTokens)
	addReviewCount(&usage.CachedWriteTokens, report.CachedWriteTokens)
	addReviewCount(&usage.ThoughtTokens, report.ThoughtTokens)
}

func addReviewCount(total **int64, count *int64) {
	if count == nil {
		return
	}
	if *total == nil {
		*total = new(int64)
	}
	**total += *count
}

func (workflow *commandDeliveryWorkflow) journalReviewUsage(ctx context.Context, specSlug string, record reviewRecord) error {
	// Reused evidence incurs no new prompts and must not count twice.
	if record.Usage == nil || record.Reused {
		return nil
	}
	queue, found, err := workflow.store.DeliveryQueue(ctx, workflow.loaded.GitRoot)
	if err != nil {
		return fmt.Errorf("read queue for review usage: %w", err)
	}
	if !found {
		return nil
	}
	for _, item := range queue.Items {
		if item.SpecSlug != specSlug || item.RunID == "" {
			continue
		}
		round := 1
		if record.Lineage != nil {
			round = record.Lineage.Round
		}
		payload, err := json.Marshal(map[string]any{"round": round, "usage": record.Usage})
		if err != nil {
			return fmt.Errorf("encode review usage: %w", err)
		}
		_, err = workflow.store.AppendRunEvent(ctx, runevent.RunEvent{RunID: item.RunID, Source: runevent.SourceDaemon, Kind: runevent.KindDeliveryReviewUsage, Payload: payload})
		if err != nil {
			return fmt.Errorf("journal pre-PR review usage: %w", err)
		}
		return nil
	}
	return nil
}
