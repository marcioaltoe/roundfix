// Boundary: fake reviewer reports, persisted review JSON, and a temporary Run Database.
package cli

import (
	"encoding/json"
	"reflect"
	"testing"

	"roundfix/internal/agent"
	"roundfix/internal/runevent"
	"roundfix/internal/store"
	"roundfix/internal/testfixture"
)

func TestReviewRecordsTheUsageItsRunnerReturns(t *testing.T) {
	t.Parallel()
	for _, basis := range []agent.UsageBasis{"", agent.UsageBasisTurn, agent.UsageBasisRequestSum} {
		t.Run(string(basis), func(t *testing.T) {
			input, output, cached, written, thought := int64(10), int64(5), int64(3), int64(2), int64(1)
			report := agent.TurnUsage{Basis: basis, TotalTokens: 21, InputTokens: &input, OutputTokens: &output, CachedReadTokens: &cached, CachedWriteTokens: &written, ThoughtTokens: &thought, Readings: 4}
			if basis == "" {
				report = agent.TurnUsage{}
			}
			runner := &reviewCommandRunner{results: []reviewCommandRunResult{{result: agent.ExecuteResult{Message: "No findings", Usage: report}}}}
			fixture := newReviewCommandFixture(t, "codex", runner)
			code, record, stderr := fixture.run(t)
			if code != exitOK {
				t.Fatalf("code=%d stderr=%s", code, stderr)
			}
			usage := record.Usage
			if usage == nil || usage.Prompts != 1 {
				t.Fatalf("usage=%+v", usage)
			}
			if basis == "" {
				if usage.Basis != "unreported" || usage.ReportedPrompts != 0 || usage.TotalTokens != nil {
					t.Fatalf("unreported=%+v", usage)
				}
			} else if usage.Basis != string(basis) || usage.ReportedPrompts != 1 || usage.TotalTokens == nil || *usage.TotalTokens != report.TotalTokens || usage.Readings != report.Readings || !reflect.DeepEqual(usage.InputTokens, report.InputTokens) || !reflect.DeepEqual(usage.OutputTokens, report.OutputTokens) || !reflect.DeepEqual(usage.CachedReadTokens, report.CachedReadTokens) || !reflect.DeepEqual(usage.CachedWriteTokens, report.CachedWriteTokens) || !reflect.DeepEqual(usage.ThoughtTokens, report.ThoughtTokens) {
				t.Fatalf("usage=%+v report=%+v", usage, report)
			}
			persisted, err := readReviewRecordAtHead(fixture.artifactDir, fixture.repository, fixture.headCommit)
			if err != nil || !reflect.DeepEqual(persisted.Usage, usage) {
				t.Fatalf("persisted=%+v err=%v", persisted.Usage, err)
			}
		})
	}
}

func TestThePrePRReviewUsageIsJournaledOnTheItemsRun(t *testing.T) {
	t.Parallel()
	f := newDeliveryItemFixture(t)
	binary := testfixture.FixtureBinary(t, "review-usage", `package main
 import ("fmt"; "os")
 func main() { if len(os.Args) > 1 && os.Args[1] == "review" { fmt.Print(os.Getenv("DELIVERY_ITEM_STDOUT")) } }
 `)
	f.workflow.loaded.Config.Delivery.ItemBinary.Build = deliveryItemBuildCommand(binary)
	ctx := commandContextForTest(t, t.Context())
	run, err := f.workflow.store.CreateRun(ctx, store.CreateRunRequest{Kind: store.KindImplement, GitRoot: f.repo, SpecSlug: "widget", LocalBranch: "feat/widget"})
	if err != nil {
		t.Fatal(err)
	}
	queue, err := f.workflow.store.CreateDeliveryQueue(ctx, f.repo, []string{"widget"})
	if err != nil {
		t.Fatal(err)
	}
	item := queue.Items[0]
	item.RunID = run.ID
	if err := f.workflow.store.UpdateDeliveryQueueItem(ctx, f.repo, item); err != nil {
		t.Fatal(err)
	}
	tokens := int64(321)
	record := reviewRecord{HeadCommit: f.head, Outcome: reviewOutcomeReviewed, Lineage: &reviewLineage{Round: 2}, Usage: &reviewUsage{Basis: "turn", Prompts: 2, ReportedPrompts: 1, TotalTokens: &tokens}}
	encoded, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	setCommandEnvForTest(t, "DELIVERY_ITEM_STDOUT", string(encoded))
	if _, err := f.workflow.Review(commandContextForTest(t, t.Context()), f.repo, "widget", f.head); err != nil {
		t.Fatal(err)
	}
	events, err := f.workflow.store.RunEventsAfter(ctx, run.ID, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	var found int
	for _, event := range events {
		if event.Event.Kind != runevent.KindDeliveryReviewUsage {
			continue
		}
		found++
		var payload struct {
			Round int          `json:"round"`
			Usage *reviewUsage `json:"usage"`
		}
		if err := json.Unmarshal(event.Event.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if payload.Round != 2 || !reflect.DeepEqual(payload.Usage, record.Usage) {
			t.Fatalf("payload=%+v", payload)
		}
	}
	if found != 1 {
		t.Fatalf("review usage events=%d", found)
	}
	total, err := f.workflow.store.RunTokenUsage(ctx, run.ID)
	if err != nil || total.Total.Prompts != 0 {
		t.Fatalf("Run total=%+v err=%v", total, err)
	}
	record.Reused = true
	if err := f.workflow.journalReviewUsage(ctx, "widget", record); err != nil {
		t.Fatal(err)
	}
	after, err := f.workflow.store.RunEventsAfter(ctx, run.ID, 0, 100)
	if err != nil || len(after) != len(events) {
		t.Fatalf("reused review added usage: %v", err)
	}
}

func TestReviewUsageKeepsReportedAndUnreportedPromptsApart(t *testing.T) {
	t.Parallel()
	usage := &reviewUsage{Basis: "unreported"}
	usage.add(agent.TurnUsage{Basis: agent.UsageBasisTurn, TotalTokens: 30})
	usage.add(agent.TurnUsage{})
	usage.add(agent.TurnUsage{Basis: agent.UsageBasisRequestSum, TotalTokens: 20})
	if usage.Prompts != 3 || usage.ReportedPrompts != 2 || usage.TotalTokens == nil || *usage.TotalTokens != 50 || usage.Basis != "mixed" {
		t.Fatalf("usage=%+v", usage)
	}
}
