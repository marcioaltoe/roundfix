// Suite: static selector proof and formatter-only Verification classification
// Invariant: filtered tests require pass evidence and cleanliness alone proves no Task work.
// Boundary IN: authored Verification text and the public Spec Consistency Check
// Boundary OUT: command execution and general shell validation
package speccheck_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"roundfix/internal/spec"
	"roundfix/internal/speccheck"
)

func TestUnprovenTestSelectorsReportsASelectorWithoutAPassProof(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, command string
		unproven      bool
	}{
		{"Legatus before", `go test -count=1 -run 'TestPairTranscript' ./cmd/legatus/`, true},
		{"Legatus after", `f="$(mktemp)"; go test -count=1 -run '^(TestPairTranscript)$' -v ./cmd/legatus/ > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestPairTranscript; do grep -q -- "--- PASS: $t " "$f" || { echo "missing test: $t"; exit 1; }; done`, false},
		{"Go unfiltered", `go test ./x`, false},
		{"Cargo filtered", `cargo test some_name`, true},
		{"Cargo proved", `cargo test some_name | grep 'test some_name ... ok'`, false},
		{"Go captured without proof", `out="$(go test -run TestX ./x)"`, true},
		{"Cargo redirected unfiltered", `cargo test > output.txt`, false},
		{"Go equals flag", `go test ./x -run=TestX`, true},
		{"Cargo unfiltered", `cargo test --workspace`, false},
		{"Cargo package option", `cargo test -p example some_name`, true},
		{"Cargo package only", `cargo test -p example`, false},
		{"Go grep without pass", `go test -run TestX ./x | grep ok`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := speccheck.UnprovenTestSelectors(spec.Task{Verification: []string{tc.command}})
			var want []string
			if tc.unproven {
				want = []string{tc.command}
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("UnprovenTestSelectors() = %q, want %q", got, want)
			}
		})
	}
	commands := []string{`go test -run TestX ./x`, `cargo test some_name`}
	if got := speccheck.UnprovenTestSelectors(spec.Task{Verification: commands}); !reflect.DeepEqual(got, commands) {
		t.Fatalf("order = %q, want %q", got, commands)
	}
}

func TestVacuousVerificationCommandsReportsAFormatterAndVetCommand(t *testing.T) {
	t.Parallel()
	for _, testCase := range []struct {
		name, command string
		vacuous       bool
	}{
		{"formatter and vet", `test -z "$(gofmt -l internal/cli/follow_up_queue_test.go)" && go vet ./internal/cli`, true},
		{"vet and test", `go vet ./x && go test ./x`, false},
		{"formatter and test", `test -z "$(gofmt -l x.go)" && go test ./x`, false},
		{"vet pipeline", `go vet ./x | grep expected`, false},

		{
			name:    "an assertion over which paths changed",
			command: "git diff --name-only HEAD | grep -v -E '^(kept)$' | grep -q . && exit 1 || exit 0",
			vacuous: true,
		},
		{
			name:    "a porcelain cleanliness check",
			command: "git status --porcelain | grep -q . && exit 1 || exit 0",
			vacuous: true,
		},
		{
			// Verified on a clean tree on 2026-08-10: git writes nothing, grep
			// matches nothing, and the command exits 1. It fails on an
			// unchanged tree rather than passing, so it is not vacuous.
			name:    "a nonempty-diff assertion fails on an unchanged tree",
			command: "git diff --name-status HEAD | grep -q .",
			vacuous: false,
		},
		{
			name:    "the same paths with a predicate that passes when empty",
			command: "git diff --name-status HEAD | grep -q . && exit 1 || exit 0",
			vacuous: true,
		},
		{
			// The equality predicate compares two snapshots captured by earlier
			// chain segments. An intervening command (`make regen`) can change
			// the second snapshot, so `[ "$s1" = "$s2" ]` is not a guaranteed
			// success: its operands are variables, not statically proven
			// values. The matcher must not report it vacuous.
			name:    "a two-snapshot comparison with an intervening command",
			command: `s1="$(git status --porcelain)"; make regen >/dev/null 2>&1; s2="$(git status --porcelain)"; [ "$s1" = "$s2" ]`,
			vacuous: false,
		},
		{
			name:    "a named test that does not exist yet",
			command: "go test ./internal/agent -run '^TestX$' -count=1 -v 2>&1 | tee /dev/stderr | grep -q '^--- PASS: TestX'",
			vacuous: false,
		},
		{
			name:    "a grep over declared source",
			command: "grep -c 'Declared break' internal/agent/selection_test.go",
			vacuous: false,
		},
		{
			// git --exit-code does not make the terminal `grep -q .` pass on an
			// unchanged tree; grep still receives no input and exits 1.
			name:    "an exit-code diff piped into grep still fails when empty",
			command: "git diff --exit-code HEAD | grep -q .",
			vacuous: false,
		},
		{
			// A terminal that consumes empty output successfully: cat exits 0
			// on an unchanged tree, so the command passes before any work.
			name:    "a diff piped into cat passes when empty",
			command: "git diff --name-only HEAD | cat",
			vacuous: true,
		},
		{
			// An inverted empty-output check: it asserts changes exist, so on
			// an unchanged tree the terminal `exit 1` fires and fails honestly.
			name:    "an inverted empty-output check fails when empty",
			command: "git diff --name-status HEAD | grep -q . && exit 1",
			vacuous: false,
		},
		{
			// A success form inside another command's quoted argument is not a
			// terminal predicate: grep finds no lines in an unchanged tree's
			// empty output and exits 1, whatever text it was asked to match.
			name:    "a quoted success form inside grep still fails when empty",
			command: "git diff --name-only HEAD | grep -q 'exit 0'",
			vacuous: false,
		},
		{
			// `&&` short-circuits: grep -q . fails on an unchanged tree, so
			// cat is skipped and never decides the exit status, which stays 1.
			name:    "an and-chain whose tail is skipped when empty fails honestly",
			command: "git diff --name-only HEAD | grep -q . && cat",
			vacuous: false,
		},
		{
			// `||` runs its right side when the left fails, so the terminal cat
			// does execute on an unchanged tree and is genuinely vacuous.
			name:    "an or-chain whose tail runs when the left fails passes when empty",
			command: "git diff --name-only HEAD | grep -q . || cat",
			vacuous: true,
		},
		{
			// A quoted test -z form is likewise a grep of ordinary text, not an
			// empty-string test, so it fails on an unchanged tree.
			name:    "a quoted empty-test inside grep still fails when empty",
			command: `git diff --name-only HEAD | grep -q 'test -z'`,
			vacuous: false,
		},
		{
			// `test -z "$(printf x)"` reads a substitution of fixed non-empty
			// output, not the working tree, so it fails on an unchanged tree.
			name:    "an empty-test over non-empty command substitution fails",
			command: `git diff --name-only HEAD | test -z "$(printf x)"`,
			vacuous: false,
		},
		{
			// Single quotes make the operand literal text, not a substitution;
			// `'$(printf x)'` is a fixed non-empty string that fails the test.
			name:    "a single-quoted command substitution is literal and fails",
			command: `git diff --name-only HEAD | test -z '$(printf x)'`,
			vacuous: false,
		},
		{
			// A working-tree substitution is genuinely vacuous: an unchanged
			// tree yields an empty value from it and the test passes.
			name:    "an empty-test over a working-tree substitution passes when empty",
			command: `git diff --name-only HEAD | test -z "$(git diff --name-only HEAD)"`,
			vacuous: true,
		},
		{
			// The bracket form behaves like the test form.
			name:    "a bracket empty-test over a working-tree substitution passes when empty",
			command: `git diff --name-only HEAD | [ -z "$(git diff --name-only HEAD)" ]`,
			vacuous: true,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := speccheck.VacuousVerificationCommands(spec.Task{Verification: []string{testCase.command}})
			if (len(got) == 1) != testCase.vacuous {
				t.Fatalf("VacuousVerificationCommands(%q) = %q, want vacuous %v", testCase.command, got, testCase.vacuous)
			}
		})
	}
}

func TestSpecCheckReportsAnUnprovenSelectorAsAGapAndStrictRefusesIt(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		status spec.Status
		kind   spec.TaskType
		want   int
	}{
		{"pending", spec.StatusPending, spec.TaskTypeBackend, 1},
		{"completed", spec.StatusCompleted, spec.TaskTypeBackend, 0},
		{"QA", spec.StatusPending, spec.TaskTypeQA, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := t.TempDir()
			const slug = "selector-proof"
			base := "docs/specs/" + slug + "/"
			writeCitationFixtureFile(t, repo, base+"_prd.md", "---\nspec: "+slug+"\nstatus: active\n---\n# Selector proof\n")
			qa := "qa: declined\nqa_reason: isolated fixture"
			if tc.kind == spec.TaskTypeQA {
				qa = "qa: task_01"
			}
			writeCitationFixtureFile(t, repo, base+"_tasks.md", "---\nschema: spec-tasks/v1\nspec: "+slug+"\n"+qa+"\ngraph:\n  nodes:\n    - id: task_01\n      file: task_01.md\n      needs: []\n---\n")
			writeCitationFixtureFile(t, repo, base+"task_01.md", "---\ntask: task_01\nspec: "+slug+"\nstatus: "+string(tc.status)+"\ntype: "+string(tc.kind)+"\ncomplexity: low\n---\n# Selector\n\n## Verification\n\n- `go test -run TestX ./x`\n")
			result, err := speccheck.Check(filepath.Join(repo, "docs/specs"), repo, slug)
			if err != nil {
				t.Fatal(err)
			}
			findings := findingsWithCode(result, speccheck.CodeVerifySelectorUnproven)
			if len(findings) != tc.want {
				t.Fatalf("findings = %#v, want %d", findings, tc.want)
			}
			if tc.want == 0 {
				return
			}
			if findings[0].Severity != speccheck.SeverityGap || len(findings[0].Where) != 1 || findings[0].Where[0].Path != base+"task_01.md" || !strings.Contains(findings[0].Fix, "--- PASS") {
				t.Fatalf("finding = %#v", findings[0])
			}
			speccheck.PromoteGaps(&result)
			if got := findingsWithCode(result, speccheck.CodeVerifySelectorUnproven); got[0].Severity != speccheck.SeverityError {
				t.Fatalf("strict findings = %#v", got)
			}
		})
	}
	repo, root, slug := writeStageScopeFixture(t)
	result, err := speccheck.CheckStage(root, repo, slug, speccheck.StageTechSpec)
	if err != nil {
		t.Fatal(err)
	}
	if !hasSkip(result, speccheck.CodeVerifySelectorUnproven, "stage techspec") {
		t.Fatalf("skips = %#v", result.Skipped)
	}
}

func TestSubsumedSelectorRaisesANodeIdBesideItsContainingPath(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		command, selector, argument string
	}{
		{"pytest tests/test_a.py::test_new tests/test_a.py", "tests/test_a.py::test_new", "tests/test_a.py"},
		{"uv run pytest -q tests/test_a.py tests/test_a.py::test_new", "tests/test_a.py::test_new", "tests/test_a.py"},
		{"uv run --group dev pytest tests tests/test_a.py::test_new", "tests/test_a.py::test_new", "tests"},
		{"python -m pytest tests/ tests/test_a.py::TestNew", "tests/test_a.py::TestNew", "tests/"},
		{"python3.12 -m pytest . tests/test_a.py::test_new", "tests/test_a.py::test_new", "."},
		{"pytest ./tests/test_a.py tests/test_a.py::test_new", "tests/test_a.py::test_new", "./tests/test_a.py"},
		{"pytest tests/test_a.py::TestNew tests/test_a.py::TestNew::test_it", "tests/test_a.py::TestNew::test_it", "tests/test_a.py::TestNew"},
		{"pytest tests/test_a.py::test_it tests/test_a.py::test_it[new]", "tests/test_a.py::test_it[new]", "tests/test_a.py::test_it"},
		{"out=\"$(pytest tests/test_a.py::test_new tests/test_a.py 2>&1)\" || exit 1", "tests/test_a.py::test_new", "tests/test_a.py"},
		{"cd tools && .venv/bin/pytest tests/test_a.py::test_new tests", "tests/test_a.py::test_new", "tests"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			t.Parallel()
			root := writeConsumerFixture(t, consumerDeclinedQA, consumerFixtureTask{id: "task_01", commands: []string{"echo setup", tc.command}})
			content, err := os.ReadFile(filepath.Join(root, "docs/specs/proof/task_01.md"))
			if err != nil {
				t.Fatal(err)
			}
			before, _, _ := strings.Cut(string(content), "- `"+tc.command+"`")
			line := strings.Count(before, "\n") + 1
			wantSummary := fmt.Sprintf("Task task_01 Verification passes the test selector %s together with %s, which contains it; pytest runs %s whole and ignores the selector, so a test that does not exist yet goes unnoticed", tc.selector, tc.argument, tc.argument)
			wantFix := fmt.Sprintf("Name only the selectors in one command and run %s in a separate command, following the write-tasks rule \"Test selectors and their containing path\".", tc.argument)
			for _, stage := range []speccheck.Stage{speccheck.StageAll, speccheck.StageTasks} {
				findings := findingsWithCode(checkProofFixture(t, root, stage), speccheck.CodeVerifySubsumedSelector)
				if len(findings) != 1 {
					t.Fatalf("stage %s findings = %#v, want exactly one selector error", stage, findings)
				}
				finding := findings[0]
				if finding.Code != "SC-VERIFY-SUBSUMED-SELECTOR" || finding.Severity != speccheck.SeverityError || finding.Summary != wantSummary || finding.Fix != wantFix {
					t.Errorf("stage %s finding = %#v, want error %q with fix %q", stage, finding, wantSummary, wantFix)
				}
				if len(finding.Where) != 1 || !hasExactLocation(finding, "docs/specs/proof/task_01.md", line) {
					t.Errorf("stage %s location = %#v, want Verification line %d", stage, finding.Where, line)
				}
			}
		})
	}
}

func TestSubsumedSelectorAcceptsSelectorsNoArgumentContains(t *testing.T) {
	t.Parallel()
	for _, command := range []string{
		"pytest tests/test_a.py::test_new",
		"pytest tests/test_a.py::test_new tests/test_b.py",
		"pytest tests/test_a.py::test_new tests/test_a.py::test_old",
		"pytest tests/test_ab.py::test_new tests/test_a",
		"pytest --keep-duplicates tests/test_a.py::test_new tests/test_a.py",
		"pytest --deselect tests/test_a.py::test_old tests/test_a.py::test_old[new]",
		"pytest -k tests/test_a.py tests/test_a.py::test_new",
		"pytest tests/test_a.py::test_new; pytest tests/test_a.py",
		"grep -qF -- tests/test_a.py::test_new tests/test_a.py",
		"pytest tests/test_a.py::test_new tests/test_a.py::test_new",
	} {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			root := writeConsumerFixture(t, consumerDeclinedQA, consumerFixtureTask{id: "task_01", commands: []string{command}})
			for _, stage := range []speccheck.Stage{speccheck.StageAll, speccheck.StageTasks} {
				if findings := findingsWithCode(checkProofFixture(t, root, stage), speccheck.CodeVerifySubsumedSelector); len(findings) != 0 {
					t.Errorf("stage %s findings = %#v, want none", stage, findings)
				}
			}
		})
	}
}

func TestSubsumedSelectorJudgesOnlyPendingNonQATasks(t *testing.T) {
	t.Parallel()
	const command = "pytest tests/test_a.py::test_new tests/test_a.py"
	for _, status := range []string{"completed", "in_progress"} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()
			root := writeConsumerFixture(t, consumerDeclinedQA, consumerFixtureTask{id: "task_01", status: status, commands: []string{command}})
			for _, stage := range []speccheck.Stage{speccheck.StageAll, speccheck.StageTasks} {
				if findings := findingsWithCode(checkProofFixture(t, root, stage), speccheck.CodeVerifySubsumedSelector); len(findings) != 0 {
					t.Errorf("stage %s findings = %#v, want none for a %s Task", stage, findings, status)
				}
			}
		})
	}
	t.Run("prd stage", func(t *testing.T) {
		t.Parallel()
		root := writeConsumerFixture(t, consumerDeclinedQA, consumerFixtureTask{id: "task_01", commands: []string{command}})
		result := checkProofFixture(t, root, speccheck.StagePRD)
		if findings := findingsWithCode(result, speccheck.CodeVerifySubsumedSelector); len(findings) != 0 {
			t.Errorf("findings = %#v, want none at the PRD stage", findings)
		}
		if !hasSkip(result, speccheck.CodeVerifySubsumedSelector, "stage "+string(speccheck.StagePRD)) {
			t.Errorf("skips = %#v, want the code skipped at the PRD stage", result.Skipped)
		}
	})
}
