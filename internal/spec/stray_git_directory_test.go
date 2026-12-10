package spec

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAStrayGitDirectoryAboveIsNotGitMetadata(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"empty", "info", "gitdir", "head"} {
		t.Run(kind, func(t *testing.T) {
			parent := t.TempDir()
			root := filepath.Join(parent, "child")
			if err := os.Mkdir(root, 0755); err != nil {
				t.Fatal(err)
			}
			entry := filepath.Join(parent, ".git")
			switch kind {
			case "gitdir":
				writeFile(t, entry, "gitdir: missing\n")
			case "head":
				writeFile(t, filepath.Join(entry, "HEAD"), "invalid HEAD\n")
			default:
				if err := os.Mkdir(entry, 0755); err != nil {
					t.Fatal(err)
				}
				if kind == "info" {
					if err := os.Mkdir(filepath.Join(entry, "info"), 0755); err != nil {
						t.Fatal(err)
					}
				}
			}
			report := filepath.Join(root, "report.md")
			writeFile(t, report, "[present](present.log)\n[missing](missing.log)\n")
			writeFile(t, filepath.Join(root, "present.log"), "evidence\n")
			refuse := kind == "gitdir" || kind == "head"
			plan, err := PlanArchiveRelink(t.Context(), root, "docs/specs", "docs/history/specs", "docs/specs/owner", "docs/history/specs/owner.md", []string{"references/source.md"})
			if (err != nil) != refuse {
				t.Errorf("archive error = %v; refuse=%v", err, refuse)
			}
			if !refuse && len(plan.Promote)+len(plan.Relinked)+len(plan.Unrelinked) != 0 {
				t.Errorf("unexpected plan: %+v", plan)
			}
			links, err := UnresolvedEvidenceLinks(t.Context(), report)
			if (err != nil) != refuse {
				t.Errorf("links error = %v; refuse=%v", err, refuse)
			}
			if !refuse && (len(links) != 1 || links[0].Destination != "missing.log") {
				t.Errorf("disk links = %+v", links)
			}
			items, err := FindBorrowedEvidence(t.Context(), report, BorrowedEvidenceOptions{RunBranchPrefix: "roundfix/run-"})
			if (err != nil) != refuse || (!refuse && len(items) != 0) {
				t.Errorf("borrowed = %+v, %v; refuse=%v", items, err, refuse)
			}
		})
	}
}
