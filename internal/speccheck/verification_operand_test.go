package speccheck_test

import (
	"path/filepath"
	"strings"
	"testing"

	"roundfix/internal/speccheck"
)

func TestSpecCheckReportsFindingsForALongVerificationOperand(t *testing.T) {
	t.Parallel()
	const slug = "long-verification-operand"
	repoRoot := t.TempDir()
	prefix := "docs/specs/" + slug + "/"
	writeCitationFixtureFile(t, repoRoot, prefix+"_prd.md", "---\nspec: "+slug+"\nstatus: active\n---\n\n# Long Verification operand\n")
	writeCitationFixtureFile(t, repoRoot, prefix+"_tasks.md", "---\nschema: spec-tasks/v1\nspec: "+slug+"\nqa: declined\nqa_reason: isolated reader fixture\ngraph:\n  nodes:\n    - id: task_01\n      file: task_01.md\n      needs: []\n---\n")
	command := `grep -q "` + strings.Repeat("a", 256) + `" missing.txt`
	writeCitationFixtureFile(t, repoRoot, prefix+"task_01.md", "---\ntask: task_01\nspec: "+slug+"\nstatus: pending\ntype: backend\ncomplexity: low\n---\n\n# Task: Long operand\n\n## Verification\n\n- `"+command+"`\n")
	result, err := speccheck.Check(filepath.Join(repoRoot, "docs", "specs"), repoRoot, slug)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.Slug != slug {
		t.Fatalf("Check slug = %q, want %q", result.Slug, slug)
	}
	if len(result.Findings) == 0 {
		t.Fatal("Check returned no findings for the intentionally incomplete Spec")
	}
}
