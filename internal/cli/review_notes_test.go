// Suite: Review Notes
// Invariant: notes never become findings; located defects still block.
// Boundary IN: final Agent answers at the review classifier.
// Boundary OUT: provider execution and finding validation.
package cli

import (
	"roundfix/internal/agent"
	"testing"
)

func TestReviewRecordsANoDefectEntryAsANote(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		answer   string
		notes    int
		findings int
	}{
		{"note alone", "Findings:\n- No defect here", 1, 0},
		{"note after a line location", "Findings:\n- internal/cli/review.go:42: no defect here", 1, 0},
		{"note after an anchor location", "Findings:\n- internal/cli/review.go#L42 - no defect here", 1, 0},
		{"note after a symbol extension", "Findings:\n- parser.c++:42: no defect here", 1, 0},
		{"note after a file without an extension", "Findings:\n- Dockerfile:12: no defect here", 1, 0},
		{"note after a line range", "Findings:\n- internal/cli/review.go:42-48: no defect here", 1, 0},
		{"note beside a real finding", "Findings:\n- No defect here\n- internal/cli/review.go:42: real defect", 1, 1},
		{"label is not a location", "Findings:\n- Security: no issue is logged when auth.go:42 accepts an expired token", 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			record, code := classifyReviewCommandResult(reviewRecord{}, agent.ExecuteResult{Message: tc.answer, StopReason: "end_turn"}, nil)
			wantCode, wantOutcome := exitOK, reviewOutcomeReviewed
			if tc.findings > 0 {
				wantCode, wantOutcome = exitRunFailed, reviewOutcomeFindings
			}
			if code != wantCode || record.Outcome != wantOutcome || len(record.Notes) != tc.notes || len(record.FindingItems) != tc.findings {
				t.Fatalf("record=%+v code=%d", record, code)
			}
			if tc.findings > 0 && record.FindingItems[0].ID != "F1" {
				t.Fatalf("finding ID = %q, want F1", record.FindingItems[0].ID)
			}
		})
	}
}
func TestReviewRecordsNotesAfterALeadingNoFindingsVerdict(t *testing.T) {
	t.Parallel()
	for _, answer := range []string{"No findings.\nEverything looks consistent.", "Findings: none\nEverything looks consistent.", "No findings\nNo defect in internal/cli/review.go:42"} {
		record, code := classifyReviewCommandResult(reviewRecord{}, agent.ExecuteResult{Message: answer, StopReason: "end_turn"}, nil)
		if code != exitOK || record.Outcome != reviewOutcomeReviewed || len(record.Notes) != 1 || len(record.FindingItems) != 0 {
			t.Fatalf("record=%+v code=%d", record, code)
		}
	}
}
func TestReviewBlocksALocatedLineAfterALeadingNoFindingsVerdict(t *testing.T) {
	t.Parallel()
	for _, line := range []string{
		"internal/cli/review.go:42: classifier ignores trailing findings",
		"parser.c++:42: buffer overflow on empty input",
		"auth.go#L42: expired tokens are accepted",
		"auth.go#l42: expired tokens are accepted",
		"Security: no issue is logged when auth.go:42 accepts an expired token",
	} {
		record, code := classifyReviewCommandResult(reviewRecord{}, agent.ExecuteResult{Message: "No findings\n" + line, StopReason: "end_turn"}, nil)
		if code != exitPreflight || record.Reason != "unclassifiable agent output: no-findings verdict does not account for other content" {
			t.Fatalf("line=%q record=%+v code=%d", line, record, code)
		}
	}
}
