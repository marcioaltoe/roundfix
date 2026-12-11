package store

import (
	"context"
	"encoding/json"
	"fmt"

	"roundfix/internal/runevent"
)

// RunStageTokenUsage groups retained prompt events by stage. The caller compares
// its prompt count with durable totals before using this journal projection.
func (store *Store) RunStageTokenUsage(ctx context.Context, runID string) (TokenUsageReport, error) {
	report := TokenUsageReport{}
	groups := map[string]*tokenAccumulator{}
	total := newTokenAccumulator()
	stageCosts := map[[3]string]float64{}
	var cursor int64
	for {
		events, err := store.RunEventsAfter(ctx, runID, cursor, 500)
		if err != nil {
			return report, err
		}
		if len(events) == 0 {
			break
		}
		for _, entry := range events {
			cursor = entry.Cursor
			if entry.Event.Kind != runevent.KindDaemonTokenUsage {
				continue
			}
			var payload struct {
				Stage   string     `json:"stage"`
				Session string     `json:"session"`
				Basis   string     `json:"basis"`
				Tokens  *int64     `json:"total_tokens"`
				Cost    *TokenCost `json:"cost"`
			}
			if err := json.Unmarshal(entry.Event.Payload, &payload); err != nil {
				return report, fmt.Errorf("decode stage usage: %w", err)
			}
			// Older events cannot distinguish Task turns from repair turns.
			if payload.Stage == "" {
				return TokenUsageReport{}, nil
			}
			if payload.Basis != "unreported" && payload.Tokens == nil {
				return TokenUsageReport{}, nil
			}
			record := TokenUsageRecord{RunID: runID, Session: payload.Session, Basis: payload.Basis, TotalTokens: payload.Tokens}
			if payload.Cost != nil {
				record.CostAmount = &payload.Cost.Amount
				record.CostCurrency = payload.Cost.Currency
			}
			accumulator, found := groups[payload.Stage]
			if !found {
				accumulator = newTokenAccumulator()
				accumulator.previousCosts = stageCosts
				groups[payload.Stage] = accumulator
				report.Scopes = append(report.Scopes, ScopeTokenUsage{ScopeKind: payload.Stage})
			}
			accumulator.add(record)
			total.add(record)
		}
	}
	for i := range report.Scopes {
		report.Scopes[i].TokenTotals = groups[report.Scopes[i].ScopeKind].totals
	}
	report.Total = total.totals
	return report, nil
}

// DeliveryQueueRunIDs includes Runs replaced by retries, just like queue totals.
func (store *Store) DeliveryQueueRunIDs(ctx context.Context, gitRoot string) ([]string, error) {
	rows, err := store.db.QueryContext(ctx, `SELECT run_id FROM delivery_queue_runs WHERE git_root = ? ORDER BY spec_slug, run_id`, gitRoot)
	if err != nil {
		return nil, fmt.Errorf("read queue usage Runs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan queue usage Run: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate queue usage Runs: %w", err)
	}
	return ids, nil
}
