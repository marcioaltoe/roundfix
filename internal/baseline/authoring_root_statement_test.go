// Suite: Authoring Phase root statement
// Invariant: the Spec workflow root block states the Claude Code model rule and its harness scope once.
// Boundary IN: embedded template, temporary Baseline plan, and Standard TypeScript formatter golden.
// Boundary OUT: applying a repository refresh and user-level instruction files.

package baseline

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTheSpecWorkflowRootBlockStatesHowAnAuthoringPhaseKeepsItsModel(t *testing.T) {
	t.Parallel()

	const firstSentence = "In Claude Code, a skill's `model` and `effort` header applies only when a person types the skill (`/skill`); a skill an Agent activates runs on the session's model (anthropics/claude-code#98898, measured 2026-11-14)."
	const lastSentence = "This bullet does not apply to Codex or OpenCode, whose models come from the Agent Selection Profiles."
	catalog := mustEmbeddedCatalog(t)
	template, ok := catalog.TemplateContent("template.root.spec-workflow")
	if !ok {
		t.Fatal("missing Spec workflow root template")
	}
	assertSentences := func(t *testing.T, source, content string) {
		t.Helper()
		normalized := strings.Join(strings.Fields(content), " ")
		for _, sentence := range []string{firstSentence, lastSentence} {
			if count := strings.Count(normalized, sentence); count != 1 {
				t.Errorf("%s sentence count = %d, want 1: %q", source, count, sentence)
			}
		}
	}

	t.Run("plan_postimage", func(t *testing.T) {
		plan := buildTestPlan(t, newPlanRepository(t))
		content := string(planPostimage(t, plan, "AGENTS.md").Content)
		assertSentences(t, "AGENTS.md postimage", content)
		_, block, ok := strings.Cut(content, "<!-- setup-context-driven:begin id=root.spec-workflow ")
		if !ok {
			t.Fatal("AGENTS.md postimage lacks the Spec workflow begin marker")
		}
		block, _, ok = strings.Cut(block, "<!-- setup-context-driven:end id=root.spec-workflow -->")
		if !ok {
			t.Fatal("AGENTS.md postimage lacks the Spec workflow end marker")
		}
		assertSentences(t, "root.spec-workflow block", block)
	})

	t.Run("formatter_golden", func(t *testing.T) {
		golden, ok := catalog.Asset("formatter-fixtures/standard-typescript-monorepo/golden/AGENTS.md")
		if !ok {
			t.Fatal("missing Standard TypeScript AGENTS.md formatter golden")
		}
		assertSentences(t, "Spec workflow template", string(template.Data))
		assertSentences(t, "Standard TypeScript AGENTS.md formatter golden", string(golden.Data))
	})

	t.Run("scoped_to_claude_code", func(t *testing.T) {
		assertSentences(t, "Spec workflow template", string(template.Data))
		for _, bullet := range strings.Split(string(template.Data), "\n- ")[1:] {
			normalized := strings.Join(strings.Fields(bullet), " ")
			if strings.Contains(normalized, lastSentence) {
				if !strings.HasPrefix(normalized, firstSentence) {
					t.Errorf("authoring bullet must open with %q, got %q", firstSentence, normalized)
				}
				return
			}
		}
		t.Fatal("missing authoring bullet scoped to Claude Code")
	})
}

func TestGuardReinstallWaitsForActivationPrerequisites(t *testing.T) {
	t.Parallel()
	catalog := mustEmbeddedCatalog(t)
	template, ok := catalog.TemplateContent("template.root.spec-workflow")
	if !ok {
		t.Fatal("missing template")
	}
	check := func(name, text string) {
		t.Helper()
		text = strings.Join(strings.Fields(text), " ")
		for _, want := range []string{"After the Baseline update, when the repository’s activation prerequisites are satisfied, run `roundfix skills install --target project`.", "Where Author Subagents are declared for Claude Code, a session writes no Authoring Artifact; the Authoring Write Guard refuses the attempt."} {
			if strings.Count(text, want) != 1 {
				t.Errorf("%s omits conditional contract %q", name, want)
			}
		}
		if strings.Contains(text, "After the Baseline update that brings this text, run") {
			t.Errorf("%s retains unconditional activation", name)
		}
	}
	check("template", string(template.Data))
	plan := buildTestPlan(t, newPlanRepository(t))
	for _, path := range []string{"AGENTS.md", "docs/agents/spec-routing.md"} {
		check(path, string(planPostimage(t, plan, path).Content))
		golden, ok := catalog.Asset("formatter-fixtures/standard-typescript-monorepo/golden/" + path)
		if !ok {
			t.Fatal("missing golden", path)
		}
		check("golden "+path, string(golden.Data))
	}
	// The routing clause is also checked directly, so a renderer cannot hide stale source.
	data, ok := catalog.Asset("modules/spec-workflow.json")
	if !ok {
		t.Fatal("missing module")
	}
	var module struct {
		Rules []struct {
			Clauses []struct{ ID, Guidance string }
		}
	}
	if err := json.Unmarshal(data.Data, &module); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, rule := range module.Rules {
		for _, clause := range rule.Clauses {
			if clause.ID == "clause.spec.open-authoring-question-02-record" {
				check(clause.ID, clause.Guidance)
				found = true
			}
		}
	}
	if !found {
		t.Fatal("missing routing clause")
	}
}
