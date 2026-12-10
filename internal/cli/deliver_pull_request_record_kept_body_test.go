package cli

import (
	"os"
	"path/filepath"
	"roundfix/internal/spec"
	"strings"
	"testing"
)

func TestPullRequestRecordChangeIsExactForAKeptBody(t *testing.T) {
	t.Parallel()
	before, err := spec.RenderArchiveRecord(spec.ArchiveRecord{Spec: "0445-fixture", Title: "Fixture", Disposition: spec.ArchiveNoQA, Source: "docs/specs/0445-fixture", SourceRevision: strings.Repeat("a", 40), Outcome: "Cut outcome…"})
	if err != nil {
		t.Fatal(err)
	}
	before = append(before, []byte("\nSecond paragraph.\n\n## Supplied QA evidence\n\n```text\nexact bytes  \n```\n")...)
	path := filepath.Join(t.TempDir(), "record.md")
	if err := os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.RecordArchivePullRequest(path, "7"); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !pullRequestRecordChangeIsExact(before, after, "7") {
		t.Fatal("kept body rejected")
	}
}
