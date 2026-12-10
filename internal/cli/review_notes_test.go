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
	for _, answer := range []string{"Findings:\n- No defect here", "Findings:\n- No defect here\n- internal/cli/review.go:42: real defect"} {
		record, code := classifyReviewCommandResult(reviewRecord{}, agent.ExecuteResult{Message: answer, StopReason: "end_turn"}, nil)
		if len(record.Notes) != 1 {
			t.Fatalf("record = %+v", record)
		}
		if len(record.FindingItems) == 0 {
			if code != exitOK || record.Outcome != reviewOutcomeReviewed {
				t.Fatalf("record=%+v code=%d", record, code)
			}
		} else if code != exitRunFailed || len(record.FindingItems) != 1 || record.FindingItems[0].ID != "F1" {
			t.Fatalf("record=%+v code=%d", record, code)
		}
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
	record, code := classifyReviewCommandResult(reviewRecord{}, agent.ExecuteResult{Message: "No findings\ninternal/cli/review.go:42: classifier ignores trailing findings", StopReason: "end_turn"}, nil)
	if code != exitPreflight || record.Reason != "unclassifiable agent output: no-findings verdict does not account for other content" {
		t.Fatalf("record=%+v code=%d", record, code)
	}
}
