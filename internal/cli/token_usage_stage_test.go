// Suite: Stage usage rendering.
// Invariant: stage prompts partition the durable total; delivery review is separate.
// Boundary IN: persisted usage and journal events in a temporary Roundfix Home.
// Boundary OUT: runtime usage parsing and ceiling enforcement.
package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"roundfix/internal/runevent"
	"roundfix/internal/store"
)

func seedStageUsage(t *testing.T) (string, string, store.Run) {
	t.Helper()
	home, repo := withCLIWorkspace(t)
	run := createEventsRun(t, home, repo, store.StateClean)
	writer, err := store.Open(t.Context(), home)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := writer.Close(); err != nil {
			t.Error(err)
		}
	}()
	for i, stage := range []string{"task", "repair", "review", "qa", "task"} {
		count := int64((i + 1) * 10)
		row := store.TokenUsageRecord{RunID: run.ID, Stage: stage, ScopeKind: "task", ScopeID: "task_01", Session: fmt.Sprint(i), Basis: "turn", TotalTokens: &count}
		if stage == "qa" {
			row.Basis = "unreported"
			row.TotalTokens = nil
		}
		if err := writer.AppendTokenUsage(t.Context(), row); err != nil {
			t.Fatal(err)
		}
	}
	raw := json.RawMessage(`{"round":1,"usage":{"basis":"turn","prompts":2,"reported_prompts":1,"total_tokens":900}}`)
	if _, err := writer.AppendRunEvent(t.Context(), runevent.RunEvent{RunID: run.ID, Source: runevent.SourceDaemon, Kind: runevent.KindDeliveryReviewUsage, Payload: raw}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "docs", "specs"), 0755); err != nil {
		t.Fatal(err)
	}
	queue, err := writer.CreateDeliveryQueue(t.Context(), repo, []string{run.SpecSlug})
	if err != nil {
		t.Fatal(err)
	}
	item := queue.Items[0]
	item.RunID = run.ID
	if err := writer.UpdateDeliveryQueueItem(t.Context(), repo, item); err != nil {
		t.Fatal(err)
	}
	return home, repo, run
}

func renderStageUsage(t *testing.T, home string, run store.Run, surface string) string {
	t.Helper()
	var out, diag bytes.Buffer
	if surface == "implement" {
		reader, err := store.OpenReader(t.Context(), home)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = reader.Close() }()
		printImplementTokenUsage(t.Context(), reader, run.ID, &out, &diag)
	} else {
		args := []string{"runs", "show", run.ID}
		if surface == "deliver" {
			args = []string{"deliver", "status"}
		}
		if code := runCLI(t, args, &out, &diag); code != 0 {
			t.Fatalf("exit=%d: %s", code, &diag)
		}
	}
	if diag.Len() != 0 {
		t.Fatalf("diagnostic: %s", &diag)
	}
	return out.String()
}

func assertStageUsage(t *testing.T, output, total string) {
	t.Helper()
	previous := -1
	for _, line := range []string{
		"Task: 60 from 2 of 2 prompt(s); cost not reported\n",
		"Repair: 20 from 1 of 1 prompt(s); cost not reported\n",
		"Review: 30 from 1 of 1 prompt(s); cost not reported\n",
		"QA: none reported by 1 prompt(s); cost not reported\n",
		total,
		"Pre-PR review: 900 from 1 of 2 prompt(s); 1 unreported prompt(s)\n",
	} {
		index := strings.Index(output, line)
		if index <= previous || strings.Count(output, line) != 1 {
			t.Fatalf("missing, repeated or unordered %q:\n%s", line, output)
		}
		previous = index
	}
}

func TestRunsShowPrintsOneUsageLinePerStage(t *testing.T) {
	t.Parallel()
	home, _, run := seedStageUsage(t)
	assertStageUsage(t, renderStageUsage(t, home, run, "runs"), "Tokens: 110 from 4 of 5 prompt(s); cost not reported\n")
}

func TestImplementSummaryPrintsOneUsageLinePerStage(t *testing.T) {
	t.Parallel()
	home, _, run := seedStageUsage(t)
	assertStageUsage(t, renderStageUsage(t, home, run, "implement"), "Tokens: 110 from 4 of 5 prompt(s); cost not reported\n")
}

func TestDeliverStatusPrintsOneUsageLinePerStageAndThePrePRReview(t *testing.T) {
	t.Parallel()
	home, _, run := seedStageUsage(t)
	assertStageUsage(t, renderStageUsage(t, home, run, "deliver"), "Usage: 110 tokens from 4 of 5 prompt(s) across 1 Run(s); cost not reported\n")
}

func TestAVerificationRerunPrintsAStageWithNoAgentTurn(t *testing.T) {
	t.Parallel()
	home, _, run := seedStageUsage(t)
	writer, err := store.Open(t.Context(), home)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := writer.AppendRunEvent(t.Context(), runevent.RunEvent{RunID: run.ID, Source: runevent.SourceDaemon, Kind: runevent.KindDaemonVerification, Payload: json.RawMessage(`{"task":"task_01","rerun":true}`)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	for _, surface := range []string{"runs", "implement", "deliver"} {
		t.Run(surface, func(t *testing.T) {
			output := renderStageUsage(t, home, run, surface)
			if strings.Count(output, "Verification Rerun task_01: no Agent turn\n") != 1 {
				t.Fatal(output)
			}
			if !strings.Contains(output, "110") || !strings.Contains(output, "4 of 5 prompt(s)") {
				t.Fatal(output)
			}
		})
	}
}

func TestAnUnreportedStagePrintsUnreportedNeverZero(t *testing.T) {
	t.Parallel()
	home, _, run := seedStageUsage(t)
	for _, surface := range []string{"runs", "implement", "deliver"} {
		t.Run(surface, func(t *testing.T) {
			output := renderStageUsage(t, home, run, surface)
			if !strings.Contains(output, "QA: none reported by 1 prompt(s)") || strings.Contains(output, "QA: 0") {
				t.Fatal(output)
			}
		})
	}
}

func TestAUsageWithoutStagesPrintsTheTotalsByScopeKind(t *testing.T) {
	t.Parallel()
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy=%v", legacy), func(t *testing.T) {
			home, _, run := seedUsageRun(t, false)
			writer, err := store.Open(t.Context(), home)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := writer.PruneTerminalRuns(t.Context(), time.Now().Add(time.Hour)); err != nil {
				t.Fatal(err)
			}
			if legacy {
				if _, err := writer.AppendRunEvent(t.Context(), runevent.RunEvent{RunID: run.ID, Source: runevent.SourceDaemon, Kind: runevent.KindDaemonTokenUsage, Payload: json.RawMessage(`{"scope_kind":"task","scope_id":"task_01","basis":"turn","total_tokens":5639755}`)}); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			output := renderStageUsage(t, home, run, "runs")
			for _, line := range []string{"task_01\tcodex/gpt-6.1-sol/high\t5639755 tokens (request-sum)", "task_02\tclaude/opus/high\t4019995 tokens (turn)", "Tokens: 9659750 from 2 of 3 prompt(s)"} {
				if !strings.Contains(output, line) {
					t.Fatalf("missing %q: %s", line, output)
				}
			}
			if strings.Contains(output, "Task:") {
				t.Fatal(output)
			}
		})
	}
}

func TestStageUsageAccountsForReviewRoundsAndQueueRetries(t *testing.T) {
	t.Parallel()
	home, repo, run := seedStageUsage(t)
	writer, err := store.Open(t.Context(), home)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.AppendRunEvent(t.Context(), runevent.RunEvent{RunID: run.ID, Source: runevent.SourceDaemon, Kind: runevent.KindDeliveryReviewUsage, Payload: json.RawMessage(`{"round":2,"usage":{"prompts":1,"reported_prompts":0}}`)}); err != nil {
		t.Fatal(err)
	}
	retry, err := writer.CreateRun(t.Context(), store.CreateRunRequest{Kind: store.KindImplement, GitRoot: repo, LocalBranch: "feat/retry", HeadSHA: "retry", SpecSlug: run.SpecSlug, Agent: "codex"})
	if err != nil {
		t.Fatal(err)
	}
	tokens := int64(7)
	if err := writer.AppendTokenUsage(t.Context(), store.TokenUsageRecord{RunID: retry.ID, Stage: "task", ScopeKind: "task", ScopeID: "task_01", Session: "retry", Basis: "turn", TotalTokens: &tokens}); err != nil {
		t.Fatal(err)
	}
	queue, _, err := writer.DeliveryQueue(t.Context(), repo)
	if err != nil {
		t.Fatal(err)
	}
	item := queue.Items[0]
	item.RunID = retry.ID
	if err := writer.UpdateDeliveryQueueItem(t.Context(), repo, item); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	output := renderStageUsage(t, home, run, "deliver")
	for _, line := range []string{"Task: 60 from 2 of 2 prompt(s)", "Task: 7 from 1 of 1 prompt(s)", "Usage: 117 tokens from 5 of 6 prompt(s) across 2 Run(s)", "Pre-PR review: 900 from 1 of 3 prompt(s); 2 unreported prompt(s)"} {
		if strings.Count(output, line) != 1 {
			t.Fatalf("missing or repeated %q: %s", line, output)
		}
	}
}
