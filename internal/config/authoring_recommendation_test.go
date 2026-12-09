package config

import (
	"bytes"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"roundfix/internal/gittest"
)

const recommendedAuthoringYAML = `skills:
  authoring:
    claude:
      idea:
        model: fable
        reasoning_effort: high
        fallback:
          model: opus
          reasoning_effort: high
      prd:
        model: fable
        reasoning_effort: high
        fallback:
          model: opus
          reasoning_effort: high
      techspec:
        model: fable
        reasoning_effort: high
        fallback:
          model: opus
          reasoning_effort: high
      tasks:
        model: opus
        reasoning_effort: high
        fallback:
          model: sonnet
          reasoning_effort: high
      research:
        model: sonnet
        reasoning_effort: medium
        tools: [WebSearch, WebFetch]
      reader:
        model: haiku
        reasoning_effort: low
`

func TestRecommendedAuthoringDeclarationRendersValidProjectConfig(t *testing.T) {
	t.Parallel()
	t.Run("exact_bytes", func(t *testing.T) {
		if got := RecommendedAuthoringYAML(); got != recommendedAuthoringYAML {
			t.Fatalf("rendering=%q want=%q", got, recommendedAuthoringYAML)
		}
	})
	t.Run("loads_as_project_config", func(t *testing.T) {
		home, root := t.TempDir(), t.TempDir()
		gittest.MarkRepository(t, root)
		path := filepath.Join(root, ".roundfixrc.yml")
		mustWrite(t, path, RecommendedAuthoringYAML())
		var warnings bytes.Buffer
		loaded, err := Load(LoadOptions{HomeDir: home, WorkDir: root, Stderr: &warnings})
		if err != nil || warnings.Len() != 0 {
			t.Fatalf("load=%v warnings=%s", err, &warnings)
		}
		want := RecommendedAuthoringDeclaration()
		got := loaded.Config.Skills.Authoring.Claude
		if loaded.ProjectConfigPath != path || !reflect.DeepEqual(got, &want) || !reflect.DeepEqual(got.Research.Tools, []string{"WebSearch", "WebFetch"}) {
			t.Fatalf("loaded=%+v declaration=%+v want=%+v", loaded, got, want)
		}
	})
	t.Run("returns_a_copy", func(t *testing.T) {
		want := RecommendedAuthoringDeclaration()
		changed := RecommendedAuthoringDeclaration()
		for _, entry := range []*AuthoringEntry{changed.Idea, changed.PRD, changed.TechSpec, changed.Tasks, &changed.Research.AuthoringEntry} {
			entry.Model = "changed"
			entry.ReasoningEffort = "low"
		}
		changed.Research.Tools[0] = "mcp__changed__read"
		changed.Research.Tools = append(changed.Research.Tools, "mcp__extra__read")
		if got := RecommendedAuthoringDeclaration(); !reflect.DeepEqual(got, want) {
			t.Fatalf("mutated recommendation: got=%+v want=%+v", got, want)
		}
		if got := RecommendedAuthoringYAML(); got != recommendedAuthoringYAML {
			t.Fatalf("mutated rendering=%q", got)
		}
	})
}

func TestAuthoringDeclarationDifferencesNamesEachField(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		change      func(*AuthoringHarness)
	}{
		{"equal", "", func(*AuthoringHarness) {}},
		{"model", "model", func(d *AuthoringHarness) { d.Idea.Model += "-different" }},
		{"effort", "reasoning_effort", func(d *AuthoringHarness) { d.Idea.ReasoningEffort += "-different" }},
		{"fallback", "fallback", func(d *AuthoringHarness) { d.Idea.Fallback.Model += "-different" }},
		{"missing phase", "", func(d *AuthoringHarness) { d.Idea = nil }},
		{"missing fallback", "fallback", func(d *AuthoringHarness) { d.Idea.Fallback = nil }},
		{"tools", "", func(d *AuthoringHarness) { d.Research.Tools = []string{"another-tool"} }},
		{"model case", "", func(d *AuthoringHarness) { d.Idea.Model = strings.ToUpper(d.Idea.Model) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := RecommendedAuthoringDeclaration()
			tc.change(&d)
			got := AuthoringDeclarationDifferences(d)
			if tc.name == "equal" || tc.name == "tools" || tc.name == "model case" {
				if len(got) != 0 {
					t.Fatalf("differences=%+v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Phase != "idea" || got[0].Field != tc.field {
				t.Fatalf("differences=%+v", got)
			}
		})
	}
}
