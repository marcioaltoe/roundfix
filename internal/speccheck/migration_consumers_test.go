package speccheck_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"roundfix/internal/gittest"
	"roundfix/internal/speccheck"
)

func TestSpecCheckRequiresTheTestsThatKnowTheMigrationList(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, context, consumers, text, created, status, kind string
		checkpoint                                            bool
		want                                                  int
	}{
		{name: "unnamed", want: 1},
		{name: "interface", context: "- interface: `db/migrate_test.go`\n"},
		{name: "in progress", status: "in_progress", want: 1},
		{name: "failed", status: "failed", want: 1},
		{name: "extension mismatch", created: "db/migrations/003_c.py"},
		{name: "directory component boundary", created: "db/migrations_backup/003_c.sql"},
		{name: "context", context: "- instruction: `db/migrate_test.go`\n"},
		{name: "prose is not a suite", consumers: "Read `db/migrate_test.go`.\n", want: 1},
		{name: "suite", consumers: "- migrations — consumers: `db/migrate_test.go`\n"},
		{name: "checkpoint context", checkpoint: true},
		{name: "single file", text: "001_a.sql"},
		{name: "outside directory", created: "db/schema/003_c.sql"},
		{name: "completed", status: "completed"},
		{name: "qa", kind: "qa"},
		{name: "directory reference", text: "db/migrations", want: 1},
		{name: "unrelated directory", text: "other/migrations"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			created := tc.created
			if created == "" {
				created = "db/migrations/003_c.sql"
			}
			consumers := tc.consumers
			if tc.checkpoint {
				consumers = "- checkpoint: task_02\n"
			}
			section := "## Context\n\n- creates: `" + created + "`\n" + tc.context + "\n## Consumers\n\n" + consumers
			tasks := []consumerFixtureTask{{id: "task_01", status: tc.status, kind: tc.kind, section: section, commands: []string{"test -f db/migrate_test.go"}}}
			qa := consumerDeclinedQA
			if tc.kind == "qa" {
				qa = "qa: task_01\n"
				tasks[0].commands = nil
			}
			if tc.checkpoint {
				tasks = append(tasks, consumerFixtureTask{id: "task_02", needs: []string{"task_01"}, section: "## Context\n\n- instruction: `db/migrate_test.go`\n\n" + consumerNoneSection})
			}
			root := writeConsumerFixture(t, qa, tasks...)
			text := tc.text
			if text == "" {
				text = "001_a.sql 002_b.sql"
			}
			writeCitationFixtureFile(t, root, "db/migrations/001_a.sql", "select 1;")
			writeCitationFixtureFile(t, root, "db/migrations/002_b.sql", "select 2;")
			writeCitationFixtureFile(t, root, "db/migrate_test.go", text)
			// An untracked test must never become a consumer.
			writeCitationFixtureFile(t, root, "db/untracked_test.go", "db/migrations")
			gittest.InitRepo(t, root)
			gittest.Run(t, root, "add", "docs", "db/migrations", "db/migrate_test.go")
			result := checkProofFixture(t, root, speccheck.StageTasks)
			findings := findingsWithCode(result, speccheck.CodeMigrationConsumersUnnamed)
			if len(findings) != tc.want {
				t.Fatalf("findings = %#v, want %d", findings, tc.want)
			}
			if tc.want == 0 {
				return
			}
			finding := findings[0]
			wantSummary := fmt.Sprintf("docs/specs/proof/task_01.md creates %s but names nowhere db/migrate_test.go, which knows the list of db/migrations", created)
			wantFix := "Name db/migrate_test.go under ## Context (interface: when the Task changes it, instruction: when it only reads it) or as a consumer suite under ## Consumers, following the write-tasks rule \"Consumers of a shared contract\"."
			if finding.Severity != speccheck.SeverityError || finding.Summary != wantSummary || finding.Fix != wantFix || !hasExactLocation(finding, "docs/specs/proof/task_01.md", 11) {
				t.Fatalf("finding = %#v", finding)
			}
			if tc.name == "unnamed" {
				// All supported language spellings consume the same list; ordinary source does not.
				names := []string{"db/other_test.go", "db/example_test.py", "db/test_example.py", "db/example_test.rs"}
				for _, ext := range []string{"js", "jsx", "mjs", "cjs", "ts", "tsx", "mts", "cts"} {
					names = append(names, "db/example.test."+ext, "db/example.spec."+ext)
				}
				for _, name := range append(names, "db/source.go") {
					writeCitationFixtureFile(t, root, name, "db/migrations")
					gittest.Run(t, root, "add", name)
				}
				multiple := checkProofFixture(t, root, speccheck.StageTasks)
				if got := len(findingsWithCode(multiple, speccheck.CodeMigrationConsumersUnnamed)); got != len(names)+1 {
					t.Fatalf("multiple consumers = %d, want %d", got, len(names)+1)
				}
			}
			for _, stage := range []speccheck.Stage{speccheck.StagePRD, speccheck.StageTechSpec} {
				staged := checkProofFixture(t, root, stage)
				if len(findingsWithCode(staged, speccheck.CodeMigrationConsumersUnnamed)) != 0 {
					t.Fatalf("migration finding at %s", stage)
				}
			}
			if tc.name == "unnamed" {
				if err := os.Remove(filepath.Join(root, "docs/specs/proof/_tasks.md")); err != nil {
					t.Fatal(err)
				}
				missing := checkProofFixture(t, root, speccheck.StageTasks)
				if !hasSkip(missing, speccheck.CodeMigrationConsumersUnnamed, "_tasks.md") {
					t.Fatalf("missing manifest skips = %#v", missing.Skipped)
				}
			}
		})
	}
}
