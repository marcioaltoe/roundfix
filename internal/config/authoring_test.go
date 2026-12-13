package config

import (
	"bytes"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"roundfix/internal/gittest"
)

const authoringExample = `skills:
  authoring:
    claude:
      idea:
        model: opus
        reasoning_effort: xhigh
      prd:
        model: opus
        reasoning_effort: xhigh
      techspec:
        model: opus
        reasoning_effort: xhigh
      tasks:
        model: opus
        reasoning_effort: high
      research:
        model: sonnet
        reasoning_effort: medium
        tools: [WebSearch, WebFetch]
`

func TestTheAuthoringModelDeclarationIsReadFromProjectConfig(t *testing.T) {
	t.Parallel()
	for _, text := range []string{authoringExample, "", "skills: {}", "skills: {authoring: {}}", "skills: {authoring: {claude: {}}}"} {
		t.Run(text, func(t *testing.T) {
			home, root := t.TempDir(), t.TempDir()
			gittest.MarkRepository(t, root)
			mustWrite(t, filepath.Join(root, ".roundfixrc.yml"), text)
			var warnings bytes.Buffer
			loaded, err := Load(LoadOptions{HomeDir: home, WorkDir: root, Stderr: &warnings})
			if err != nil || warnings.Len() != 0 {
				t.Fatalf("load=%v warnings=%s", err, &warnings)
			}
			if text != authoringExample {
				if loaded.Config.Skills.Authoring.Claude != nil {
					t.Fatalf("declared: %+v", loaded.Config.Skills)
				}
				return
			}
			want := &AuthoringHarness{
				Idea:     &AuthoringEntry{Model: "opus", ReasoningEffort: "xhigh"},
				PRD:      &AuthoringEntry{Model: "opus", ReasoningEffort: "xhigh"},
				TechSpec: &AuthoringEntry{Model: "opus", ReasoningEffort: "xhigh"},
				Tasks:    &AuthoringEntry{Model: "opus", ReasoningEffort: "high"},
				Research: &ResearchEntry{AuthoringEntry: AuthoringEntry{Model: "sonnet", ReasoningEffort: "medium"}, Tools: []string{"WebSearch", "WebFetch"}},
			}
			if !reflect.DeepEqual(loaded.Config.Skills.Authoring.Claude, want) {
				t.Fatalf("got=%+v want=%+v", loaded.Config.Skills.Authoring.Claude, want)
			}
		})
	}
}

func TestTheAuthoringModelDeclarationRefusesWhatItDoesNotKnow(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, text, message string }{
		{"skills_key", "skills: {other: {}}", "skills.other is not a supported key; expected authoring or defer_claude_authoring_guard"},
		{"harness", "skills: {authoring: {codex: {}}}", "skills.authoring.codex is not a supported harness; this Roundfix supports claude"},
		{"phase_key", "skills: {authoring: {claude: {other: {}}}}", "skills.authoring.claude.other is not a supported key; expected idea, prd, techspec, tasks, research or reader"},
		{"phase_field", "skills: {authoring: {claude: {prd: {effort: high}}}}", "skills.authoring.claude.prd.effort is not a supported key; expected model, reasoning_effort or fallback"},
		{"research_field", "skills: {authoring: {claude: {research: {effort: high}}}}", "skills.authoring.claude.research.effort is not a supported key; expected model, reasoning_effort or tools"},
		{"empty_phase", "skills: {authoring: {claude: {prd: {}}}}", "skills.authoring.claude.prd declares nothing; set model, reasoning_effort or both"},
		{"empty_research", "skills: {authoring: {claude: {research: {}}}}", "skills.authoring.claude.research declares nothing; set model, reasoning_effort or tools"},
		{"model_with_a_space", "skills: {authoring: {claude: {prd: {model: bad model}}}}", `skills.authoring.claude.prd.model "bad model" is not a model name; use letters, digits and . _ : / @ [ ] - without spaces`},
		{"effort_hihg", "skills: {authoring: {claude: {prd: {reasoning_effort: hihg}}}}", `skills.authoring.claude.prd.reasoning_effort "hihg" is not supported for claude; expected low, medium, high, xhigh or max`},
		{"tool_Bash", "skills: {authoring: {claude: {research: {tools: [Bash]}}}}", `skills.authoring.claude.research.tools names "Bash"; expected WebSearch, WebFetch or a name that begins with mcp__`},
		{"duplicate_tool", "skills: {authoring: {claude: {research: {tools: [WebSearch, WebSearch]}}}}", `skills.authoring.claude.research.tools names "WebSearch" twice`},
		{"scalar_phase", "skills: {authoring: {claude: {prd: opus}}}", "skills.authoring.claude.prd must be a mapping"},
		{"scalar_skills", "skills: false", "skills must be a mapping"},
		{"scalar_authoring", "skills: {authoring: []}", "skills.authoring must be a mapping"},
		{"scalar_claude", "skills: {authoring: {claude: null}}", "skills.authoring.claude must be a mapping"},
		{"non_string_model", "skills: {authoring: {claude: {prd: {model: 123}}}}", `skills.authoring.claude.prd.model "123" is not a model name; use letters, digits and . _ : / @ [ ] - without spaces`},
		{"non_string_effort", "skills: {authoring: {claude: {prd: {reasoning_effort: true}}}}", `skills.authoring.claude.prd.reasoning_effort "true" is not supported for claude; expected low, medium, high, xhigh or max`},
		{"scalar_tools", "skills: {authoring: {claude: {research: {tools: Bash}}}}", `skills.authoring.claude.research.tools names "Bash"; expected WebSearch, WebFetch or a name that begins with mcp__`},
		{"non_string_tool", "skills: {authoring: {claude: {research: {tools: [123]}}}}", `skills.authoring.claude.research.tools names "123"; expected WebSearch, WebFetch or a name that begins with mcp__`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ResolveConfigProposal(nil, []byte(tc.text))
			want := fmt.Sprintf("parse config %q: %s", "Project Config proposal", tc.message)
			if err == nil || err.Error() != want {
				t.Fatalf("error=%v want=%s", err, want)
			}
		})
	}
}

func TestUserConfigIgnoresTheAuthoringModelDeclaration(t *testing.T) {
	t.Parallel()
	for _, project := range []string{"", "skills: {authoring: {claude: {prd: {model: project}}}}"} {
		t.Run(project, func(t *testing.T) {
			home, root := t.TempDir(), t.TempDir()
			gittest.MarkRepository(t, root)
			mustMkdir(t, filepath.Join(home, ".roundfix"))
			mustWrite(t, filepath.Join(home, ".roundfix", "config.yml"), "skills: [invalid, ignored]\n")
			mustWrite(t, filepath.Join(root, ".roundfixrc.yml"), project)
			var warnings bytes.Buffer
			loaded, err := Load(LoadOptions{HomeDir: home, WorkDir: root, Stderr: &warnings})
			if err != nil {
				t.Fatal(err)
			}
			if warnings.String() != "config: skills in User Config is ignored; set skills in Project Config\n" {
				t.Fatalf("warnings=%s", &warnings)
			}
			h := loaded.Config.Skills.Authoring.Claude
			if project == "" {
				if h != nil {
					t.Fatalf("user declaration leaked: %+v", h)
				}
			} else if h == nil || h.PRD == nil || h.PRD.Model != "project" || h.Idea != nil || h.Research != nil {
				t.Fatalf("declaration=%+v", h)
			}
		})
	}
}

func TestTheReaderEntryHoldsOnlyAModelAndAnEffort(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ entry, problem string }{
		{"model: haiku, reasoning_effort: low", ""},
		{"fallback: {model: opus}", "skills.authoring.claude.reader.fallback is not a supported key; expected model or reasoning_effort"},
		{"tools: [Read]", "skills.authoring.claude.reader.tools is not a supported key; expected model or reasoning_effort"},
		{"other: value", "skills.authoring.claude.reader.other is not a supported key; expected model or reasoning_effort"},
		{"", "skills.authoring.claude.reader declares nothing; set model, reasoning_effort or both"},
	} {
		t.Run(tc.entry, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			gittest.MarkRepository(t, root)
			mustWrite(t, filepath.Join(root, ".roundfixrc.yml"), "skills: {authoring: {claude: {reader: {"+tc.entry+"}}}}")
			loaded, err := Load(LoadOptions{HomeDir: t.TempDir(), WorkDir: root})
			if tc.problem != "" {
				if err == nil || !strings.Contains(err.Error(), tc.problem) {
					t.Fatalf("error=%v want=%s", err, tc.problem)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := loaded.Config.Skills.Authoring.Claude.Reader; got == nil || got.Model != "haiku" || got.ReasoningEffort != "low" {
				t.Fatalf("reader=%+v", got)
			}
		})
	}
}

func TestDeferClaudeAuthoringGuardProjectConfig(t *testing.T) {
	t.Parallel()
	for _, declared := range []bool{false, true} {
		for _, value := range []string{"", "false", "true", `"true"`, `"false"`, "null", "~", "0", "1", "yes", "other", "[]", "{}"} {
			t.Run(fmt.Sprintf("declared=%v/value=%s", declared, value), func(t *testing.T) {
				home, root := t.TempDir(), t.TempDir()
				gittest.MarkRepository(t, root)
				text := "skills:\n"
				if value != "" {
					text += "  defer_claude_authoring_guard: " + value + "\n"
				}
				if declared {
					text += "  authoring: {claude: {prd: {model: opus}}}\n"
				} else if value == "" {
					text = ""
				}
				mustWrite(t, filepath.Join(root, ".roundfixrc.yml"), text)
				for _, user := range []string{"true", "[invalid]"} {
					mustMkdir(t, filepath.Join(home, ".roundfix"))
					mustWrite(t, filepath.Join(home, ".roundfix/config.yml"), "skills: {defer_claude_authoring_guard: "+user+"}\n")
					var warnings bytes.Buffer
					got, err := Load(LoadOptions{HomeDir: home, WorkDir: root, Stderr: &warnings})
					valid := value == "" || value == "false" || value == "true"
					if !valid {
						if err == nil || !strings.Contains(err.Error(), "skills.defer_claude_authoring_guard must be a boolean") {
							t.Fatalf("error=%v", err)
						}
					} else if err != nil || got.Config.Skills.DeferClaudeAuthoringGuard != (value == "true") || (got.Config.Skills.Authoring.Claude != nil) != declared {
						t.Fatalf("loaded=%+v error=%v", got.Config.Skills, err)
					}
					if warnings.String() != "config: skills in User Config is ignored; set skills in Project Config\n" {
						t.Fatalf("warnings=%s", &warnings)
					}
				}
			})
		}
	}
}

func TestEffectiveSkillsPolicy(t *testing.T) {
	load := func(t *testing.T, project, user string) (Skills, string, error) {
		t.Helper()
		home, root := t.TempDir(), t.TempDir()
		gittest.MarkRepository(t, root)
		mustMkdir(t, filepath.Join(home, ".roundfix"))
		mustWrite(t, filepath.Join(home, ".roundfix/config.yml"), user)
		mustWrite(t, filepath.Join(root, ".roundfixrc.yml"), project)
		var warnings bytes.Buffer
		got, err := Load(LoadOptions{HomeDir: home, WorkDir: root, Stderr: &warnings})
		if err == nil && !got.Config.Defaults.AutoCommit {
			t.Fatal("independent option lost")
		}
		return got.Config.Skills, warnings.String(), err
	}
	const option = "defaults: {auto_commit: true}\n"
	t.Run("project", func(t *testing.T) {
		for _, author := range []string{"", ", authoring: {claude: {prd: {model: opus}}}"} {
			for _, value := range []string{"", "true", "false", `"true"`, `"false"`, `"on"`, "null", "1", "[]", "{}"} {
				for _, inherited := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/%v", author, value, inherited), func(t *testing.T) {
						mapping := "{}"
						if value != "" {
							mapping = "{defer_claude_authoring_guard: " + value + author + "}"
						} else if author != "" {
							mapping = "{" + strings.TrimPrefix(author, ", ") + "}"
						}
						project := "skills: " + mapping + "\n"
						if inherited {
							project = "<<: {skills: " + mapping + "}\n"
						}
						got, _, err := load(t, option+project, "")
						if value != "" && value != "true" && value != "false" {
							if err == nil || !strings.Contains(err.Error(), "skills.defer_claude_authoring_guard must be a boolean") {
								t.Fatalf("error=%v", err)
							}
							return
						}
						if err != nil || got.DeferClaudeAuthoringGuard != (value == "true") || (got.Authoring.Claude != nil) != (author != "") {
							t.Fatalf("skills=%+v error=%v", got, err)
						}
					})
				}
			}
		}
	})

	t.Run("project_aliases_and_errors", func(t *testing.T) {

		for _, tc := range []struct{ mapping, message string }{
			{"{other: true}", "skills.other is not a supported key"},
			{"{authoring: {claude: {prd: {}}}}", "skills.authoring.claude.prd declares nothing"},
			{"{authoring: {claude: {prd: {<<: {model: bad model}}}}}", "is not a model name"},
		} {
			_, _, err := load(t, option+"<<: {skills: "+tc.mapping+"}\n", "")
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("inherited declaration %s: %v; want %s", tc.mapping, err, tc.message)
			}
		}

		got, _, err := load(t, "skills: {defer_claude_authoring_guard: &flag true}\ndefaults: {auto_commit: *flag}\n", "")
		if err != nil || !got.DeferClaudeAuthoringGuard {
			t.Fatalf("shared scalar alias: %+v %v", got, err)
		}
	})

	t.Run("user", func(t *testing.T) {
		for _, user := range []string{"", "skills: [bad]\n", "<<: {skills: [bad]}\n", "skills: {}\n<<: {skills: [bad]}\n", "<<: {skills: [bad]}\nskills: {}\n", "skills: &shared {auto_commit: true}\ndefaults: *shared\n", "skills: &cycle [*cycle]\n"} {
			for _, project := range []string{"", "skills: {defer_claude_authoring_guard: false}\n", "skills: {defer_claude_authoring_guard: true, authoring: {claude: {prd: {model: project}}}}\n"} {
				userText := user
				if !strings.Contains(user, "defaults:") {
					userText = option + user
				}
				got, warning, err := load(t, project, userText)
				expected := "config: skills in User Config is ignored; set skills in Project Config\n"
				if user == "" {
					expected = ""
				}
				declared := strings.Contains(project, "authoring:")
				if err != nil || warning != expected || got.DeferClaudeAuthoringGuard != declared || (got.Authoring.Claude != nil) != declared {
					t.Fatalf("user=%s project=%s skills=%+v warning=%q err=%v", user, project, got, warning, err)
				}
				if declared && got.Authoring.Claude.PRD.Model != "project" {
					t.Fatalf("wrong project declaration: %+v", got)
				}
			}
		}
		if _, _, err := load(t, "", option+"skills: []\nunknown_option: true\n"); err == nil || !strings.Contains(err.Error(), "field unknown_option not found") {
			t.Fatalf("unrelated error lost: %v", err)
		}
	})

	t.Run("precedence", func(t *testing.T) {
		for _, winner := range []string{"true", `"on"`} {
			for _, fallback := range []string{"false", `"bad"`} {
				a, b := "{defer_claude_authoring_guard: "+winner+"}", "{defer_claude_authoring_guard: "+fallback+"}"
				for _, mapping := range []string{"<<: " + b + ", defer_claude_authoring_guard: " + winner, "defer_claude_authoring_guard: " + winner + ", <<: " + b, "<<: [" + a + ", " + b + "]"} {
					for _, project := range []string{"skills: {" + mapping + "}\n", "<<: {skills: " + b + "}\nskills: {" + mapping + "}\n", "skills: {" + mapping + "}\n<<: {skills: " + b + "}\n", "<<: [{skills: {" + mapping + "}}, {skills: " + b + "}]\n"} {
						got, _, err := load(t, option+project, "")
						if winner == "true" {
							if err != nil || !got.DeferClaudeAuthoringGuard {
								t.Fatalf("%s: %+v %v", mapping, got, err)
							}
						} else if err == nil || !strings.Contains(err.Error(), "skills.defer_claude_authoring_guard must be a boolean") {
							t.Fatalf("%s: %v", mapping, err)
						}
					}
				}
			}
		}
	})
}
