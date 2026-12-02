// Suite: closed Requirement path lists and named resource measurements
// Invariant: a Task admits its new paths and names the build of each resource ceiling.
// Boundary IN: authored Task text, a temporary repository and speccheck.Check
// Boundary OUT: command execution, resource measurement and semantic judgment
package speccheck_test

import (
	"path/filepath"
	"strings"
	"testing"

	"roundfix/internal/spec"
	"roundfix/internal/speccheck"
)

func TestExclusivePathRequirementsReportsAClosedListBesideNewFiles(t *testing.T) {
	t.Parallel()
	const before = "13. MUST mudar só `cmd/legatus/install.go`, criado pela task_02, e `go.sum`; `cmd/legatus/main.go` fica com a task_04 nesta onda."
	const after = "13. MUST, entre os arquivos que já existem, mudar só `go.mod`, `go.sum` e `cmd/legatus/install.go`, criado pela task_02;\n    os demais arquivos são os novos declarados em Context (`internal/firebird`, `internal/guard`, `internal/part`) e a\n    ADR nova da Requirement 11. `cmd/legatus/main.go` fica com a task_04 nesta onda."
	for _, tc := range []struct {
		name, requirement, context string
		want                       bool
	}{
		{"Legatus before", before, "internal/firebird/reader.go", true},
		{"Legatus after", after, "internal/firebird/reader.go", false},
		{"existing cited paths", before, "cmd/legatus/install.go", false},
		{"English only", "1. MUST change ONLY `go.mod` and `go.sum`.", "internal/firebird/reader.go", true},
		{"Portuguese somente", "1. MUST mudar SOMENTE `go.mod` e `go.sum`.", "internal/firebird/reader.go", true},
		{"Portuguese apenas", "1. MUST mudar apenas `go.mod` e `go.sum`.", "internal/firebird/reader.go", true},
		{"whole word", "1. MUST change notonly `go.mod` and `go.sum`.", "internal/firebird/reader.go", false},
		{"one path", "1. MUST change only `go.mod`.", "internal/firebird/reader.go", false},
		{"without MUST", "1. Change only `go.mod` and `go.sum`.", "internal/firebird/reader.go", false},
		{"directory boundary", "1. MUST change only `go.mod`, `go.sum` and `internal/fire`.", "internal/firebird/reader.go", true},
		{"new dotted directory", "1. MUST change only `go.mod` and `internal/firebird.v2`.", "internal/firebird.v2/reader.go", false},
		{"existing directory", "1. MUST change only `go.mod` and `cmd/legatus`.", "cmd/legatus/new.go", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := t.TempDir()
			for _, path := range []string{"go.mod", "go.sum", "cmd/legatus/install.go", "cmd/legatus/main.go"} {
				writeCitationFixtureFile(t, repo, path, "fixture\n")
			}
			content := "---\nstatus: pending\ntype: backend\n---\n# Paths\n\n## Requirements\n\n" + tc.requirement + "\n\n## Context\n\n- interface: `" + tc.context + "`\n\n## Verification\n\n- `test -f go.mod`\n"
			writeCitationFixtureFile(t, repo, "task_01.md", content)
			task := spec.Task{ID: "task_01", File: "task_01.md"}
			if err := spec.ReloadTask(repo, &task); err != nil {
				t.Fatal(err)
			}
			got := speccheck.ExclusivePathRequirements(task, []byte(content), repo)
			if !tc.want {
				if len(got) != 0 {
					t.Fatalf("findings = %#v, want none", got)
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("findings = %#v, want one", got)
			}
			finding := got[0]
			if finding.Code != speccheck.CodeRequirementPathsExclusive || finding.Severity != speccheck.SeverityError || !strings.Contains(finding.Summary, tc.context) || len(finding.Where) != 1 || finding.Where[0].Line != 9 || finding.Where[0].Path != task.File {
				t.Fatalf("finding = %#v", finding)
			}
		})
	}
	for _, section := range []string{"Context", "Requirements", "References", "Overview"} {
		t.Run("citation in "+section, func(t *testing.T) {
			t.Parallel()
			repo := t.TempDir()
			for _, path := range []string{"go.mod", "go.sum"} {
				writeCitationFixtureFile(t, repo, path, "fixture\n")
			}
			task := spec.Task{File: "task.md", Requirements: []spec.TaskDeclaration{{Text: "MUST change only `go.mod` and `go.sum`.", Line: 7}}}
			content := []byte("## " + section + "\n\n`internal/first.go` and `internal/second.go`\n")
			got := speccheck.ExclusivePathRequirements(task, content, repo)
			if section == "Overview" {
				if len(got) != 0 {
					t.Fatalf("Overview findings = %#v", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0].Summary, "internal/first.go") {
				t.Fatalf("first missing path findings = %#v", got)
			}
		})
	}

}

func TestUnnamedMeasuredBuildReportsACeilingWithoutItsBuild(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, text string
		want       bool
	}{
		{"agent memory", "MUST keep the agent memory under 32 MB.", true},
		{"product binary", "MUST keep the agent memory under 32 MB on the product binary.", false},
		{"race flag", "MUST keep the agent memory under 32 MB with -race.", false},
		{"no unit", "MUST keep the agent memory under 32.", false},
		{"Portuguese", "MUST manter memória abaixo de 32 MiB.", true},
		{"time", "MUST keep latency under 1.5 ms.", true},
		{"seconds", "MUST keep duration under 2 s.", true},
		{"heap", "MUST keep heap under 1 GiB.", true},
		{"allocation", "MUST keep allocation under 4 KB.", true},
		{"RSS", "MUST keep RSS under 1 GB.", true},
		{"tempo", "MUST manter tempo abaixo de 2 s.", true},
		{"duração", "MUST manter duração abaixo de 2 s.", true},
		{"binário", "MUST manter memória abaixo de 32 MB no binário.", false},
		{"make", "MUST keep memory under 32 MB measured with make verify.", false},
		{"build", "MUST keep memory under 32 MB in the release build.", false},
		{"race detector", "MUST keep memory under 32 MB with the race detector.", false},
		{"not a resource", "MUST write a 32 MB file.", false},
		{"word boundary", "MUST keep runtime below 2 ms.", false},
		{"unit boundary", "MUST keep memory below 2 MBps.", false},
		{"build boundary", "MUST keep memory under 32 MB with makebelieve.", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			task := spec.Task{Requirements: []spec.TaskDeclaration{{Text: tc.text, Line: 17}}}
			got := speccheck.UnnamedMeasuredBuild(task, "fixture/task_01.md")
			if !tc.want {
				if len(got) != 0 {
					t.Fatalf("findings = %#v, want none", got)
				}
				return
			}
			if len(got) != 1 || got[0].Code != speccheck.CodeMeasurementBuildUnnamed || got[0].Severity != speccheck.SeverityGap || len(got[0].Where) != 1 || got[0].Where[0].Line != 17 || got[0].Where[0].Path != "fixture/task_01.md" {
				t.Fatalf("finding = %#v", got)
			}
		})
	}
	task := spec.Task{Requirements: []spec.TaskDeclaration{{Text: "MUST keep memory under 32 MB.", Line: 11}, {Text: "MUST keep time under 2 s.", Line: 12}}}
	if got := speccheck.UnnamedMeasuredBuild(task, "task.md"); len(got) != 2 {
		t.Fatalf("per Requirement findings = %#v", got)
	}
}

func TestSpecCheckReportsTheNewRequirementCodes(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"pending", "completed"} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()
			repo := t.TempDir()
			const slug = "requirement-paths"
			base := "docs/specs/" + slug + "/"
			writeCitationFixtureFile(t, repo, "go.mod", "fixture\n")
			writeCitationFixtureFile(t, repo, "go.sum", "fixture\n")
			writeCitationFixtureFile(t, repo, base+"_prd.md", "---\nspec: "+slug+"\nstatus: active\n---\n# Requirements\n")
			writeCitationFixtureFile(t, repo, base+"_tasks.md", "---\nschema: spec-tasks/v1\nspec: "+slug+"\nqa: declined\nqa_reason: isolated fixture\ngraph:\n  nodes:\n    - id: task_01\n      file: task_01.md\n      needs: []\n---\n")
			writeCitationFixtureFile(t, repo, base+"task_01.md", "---\nstatus: "+status+"\ntype: backend\ncomplexity: low\n---\n# Requirement paths\n\n## Requirements\n\n1. MUST change only `go.mod` and `go.sum`.\n2. MUST keep memory under 32 MB.\n\n## References\n\n- `_techspec.md`\n\n## Context\n\n- creates: `internal/firebird/reader.go`\n\n## Verification\n\n- `test -f go.mod`\n")
			writeCitationFixtureFile(t, repo, base+"_techspec.md", "# Fixture\n")
			root := filepath.Join(repo, "docs/specs")
			result, err := speccheck.Check(root, repo, slug)
			if err != nil {
				t.Fatal(err)
			}
			for _, code := range []string{speccheck.CodeRequirementPathsExclusive, speccheck.CodeMeasurementBuildUnnamed} {
				got := findingsWithCode(result, code)
				if status == "completed" {
					if len(got) != 0 {
						t.Fatalf("completed findings = %#v", got)
					}
					continue
				}
				wantSeverity, wantLine := speccheck.SeverityError, 10
				if code == speccheck.CodeMeasurementBuildUnnamed {
					wantSeverity, wantLine = speccheck.SeverityGap, 11
				}
				if len(got) != 1 || got[0].Severity != wantSeverity || !hasExactLocation(got[0], base+"task_01.md", wantLine) {
					t.Fatalf("%s findings = %#v", code, got)
				}
			}
			speccheck.PromoteGaps(&result)
			for _, got := range findingsWithCode(result, speccheck.CodeMeasurementBuildUnnamed) {
				if got.Severity != speccheck.SeverityError {
					t.Fatalf("strict finding = %#v", got)
				}
			}
			staged, err := speccheck.CheckStage(root, repo, slug, speccheck.StageTechSpec)
			if err != nil {
				t.Fatal(err)
			}
			for _, code := range []string{speccheck.CodeRequirementPathsExclusive, speccheck.CodeMeasurementBuildUnnamed} {
				if len(findingsWithCode(staged, code)) != 0 || !hasSkip(staged, code, "stage techspec") {
					t.Fatalf("stage result for %s = %#v", code, staged)
				}
			}
		})
	}
}
