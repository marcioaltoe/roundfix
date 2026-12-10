package spec

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestArchiveRecordOutcomeKeepsTheFloorUnderALongFrontMatter(t *testing.T) {
	t.Parallel()
	r := ArchiveRecord{Spec: "0445-fixture", Title: "Fixture", Disposition: ArchiveQAOverride, Source: "docs/specs/0445-fixture", SourceRevision: strings.Repeat("a", 40), Outcome: strings.Repeat("This sentence preserves the detailed archive outcome with sufficient context for a reader to understand what was delivered. ", 3), QAOverride: &QAArchiveOverrideRecord{Approval: "maintainer", Reason: "approved", QAOutcome: "fail", QATaskStatus: "failed", Revision: strings.Repeat("a", 40)}}
	initial, err := RenderArchiveRecord(r)
	if err != nil {
		t.Fatal(err)
	}
	r.QAOverride.Reason = strings.Repeat("x", ArchiveRecordTargetBytes-len(initial)+len(r.Outcome)-30)
	got, err := RenderArchiveRecord(r)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseArchiveRecord(got)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Outcome != strings.TrimSpace(r.Outcome) || len(got) <= ArchiveRecordTargetBytes || len(got) >= ArchiveRecordTargetBytes+ArchiveRecordOutcomeFloorBytes {
		t.Fatalf("outcome=%q bytes=%d", parsed.Outcome, len(got))
	}
	r.Outcome = strings.Repeat("x", 700)
	got, err = RenderArchiveRecord(r)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err = ParseArchiveRecord(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(parsed.Outcome, "…") || len(parsed.Outcome) > ArchiveRecordOutcomeFloorBytes {
		t.Fatal("floor shortening failed")
	}
}

func TestRecordArchivePullRequestKeepsTheBodyBytes(t *testing.T) {
	t.Parallel()
	r := ArchiveRecord{Spec: "0445-fixture", Title: "Fixture", Disposition: ArchiveNoQA, Source: "docs/specs/0445-fixture", SourceRevision: strings.Repeat("a", 40), Outcome: "Cut outcome…"}
	before, err := RenderArchiveRecord(r)
	if err != nil {
		t.Fatal(err)
	}
	before = append(before, []byte("\nSecond paragraph.\n\n## Supplied QA evidence\n\n```text\nexact bytes  \n```\n")...)
	path := filepath.Join(t.TempDir(), "record.md")
	if err := os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	if changed, err := RecordArchivePullRequest(path, "7"); err != nil || !changed {
		t.Fatalf("%v %v", changed, err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, a, _ := splitFrontmatter(before)
	_, b, _ := splitFrontmatter(after)
	if !bytes.Equal(a, b) || !bytes.Contains(after, []byte("pull_request: \"7\"")) {
		t.Fatal("body or pull request differs")
	}
}
