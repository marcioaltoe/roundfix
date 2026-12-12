package authoringguard

import (
	"fmt"
	"strings"
	"testing"
)

func testRepository() Repository {
	return Repository{Root: "/repo", SpecRoot: "/repo/docs/specs", Authors: []Author{
		{"idea", "roundfix-idea-author"}, {"prd", "roundfix-prd-author"},
		{"techspec", "roundfix-techspec-author"}, {"tasks", "roundfix-tasks-author"},
	}}
}
func testCall(name string) Call {
	return Call{Event: "PreToolUse", Tool: "Write", Path: "docs/specs/example/" + name, Cwd: "/repo"}
}
func artifactCases() []struct{ name, phase string } {
	return []struct{ name, phase string }{
		{"_idea.md", "idea"}, {"_prd.md", "prd"}, {"_techspec.md", "techspec"}, {"_tasks.md", "tasks"}, {"task_01.md", "tasks"},
	}
}
func TestKindNamesTheFiveAuthoringArtifacts(t *testing.T) {
	for _, tt := range artifactCases() {
		t.Run(tt.name, func(t *testing.T) {
			phase, ok := Kind(tt.name)
			if !ok || phase != tt.phase {
				t.Fatalf("Kind = %q, %v", phase, ok)
			}
		})
	}
	for _, name := range []string{"_authorization.md", "qa-report.md", "task.md", "tasks.md", "_prd.md.bak", "_PRD.md", "task_01.txt"} {
		t.Run(name, func(t *testing.T) {
			if phase, ok := Kind(name); ok || phase != "" {
				t.Fatalf("Kind = %q, %v", phase, ok)
			}
		})
	}
}
func TestDecideRefusesTheSessionOnAnAuthoringArtifact(t *testing.T) {
	for _, tt := range artifactCases() {
		t.Run(tt.name, func(t *testing.T) {
			for _, tool := range []string{"Write", "Edit"} {
				c := testCall(tt.name)
				c.Tool = tool
				want := fmt.Sprintf("Refused: docs/specs/example/%s is an Authoring Artifact.\nIn this repository only an Author Subagent writes it.\nStart roundfix-%s-author and hand it the request or the exact text to record, each decision with its date and the user's words, the Spec folder and whether a person is present.\nDo not write this file with a shell command or another tool.", tt.name, tt.phase)
				if got := Decide(c, []Repository{testRepository()}); !got.Deny || got.Reason != want {
					t.Fatalf("%s: got %+v", tool, got)
				}
			}
		})
	}
}
func TestDecideLetsTheAuthorSubagentsThrough(t *testing.T) {
	for _, a := range testRepository().Authors {
		for _, tt := range artifactCases() {
			t.Run(a.Subagent+"/"+tt.name, func(t *testing.T) {
				c := testCall(tt.name)
				c.AgentType = a.Subagent
				if got := Decide(c, []Repository{testRepository()}); got != (Decision{}) {
					t.Fatalf("got %+v", got)
				}
			})
		}
	}
}
func TestDecideRefusesEveryOtherAgent(t *testing.T) {
	for _, agent := range []string{"roundfix-research", "roundfix-reader", "Explore", "fork", "roundfix-prd-author-x"} {
		t.Run(agent, func(t *testing.T) {
			c := testCall("_prd.md")
			c.AgentType = agent
			if !Decide(c, []Repository{testRepository()}).Deny {
				t.Fatal("call allowed")
			}
		})
	}
}
func TestDecideLetsOtherFilesThrough(t *testing.T) {
	cases := []struct {
		name  string
		call  Call
		repos []Repository
	}{}
	for _, name := range []string{"references/_prd.md", "_authorization.md", "qa-report.md", "../_archived/_prd.md", "../../../_prd.md"} {
		cases = append(cases, struct {
			name  string
			call  Call
			repos []Repository
		}{name, testCall(name), []Repository{testRepository()}})
	}
	for _, tt := range []struct {
		name   string
		mutate func(*Call)
	}{
		{"event", func(c *Call) { c.Event = "PostToolUse" }}, {"tool", func(c *Call) { c.Tool = "Read" }}, {"empty", func(c *Call) { c.Path = "" }},
	} {
		c := testCall("_prd.md")
		tt.mutate(&c)
		cases = append(cases, struct {
			name  string
			call  Call
			repos []Repository
		}{tt.name, c, []Repository{testRepository()}})
	}
	external := testRepository()
	external.SpecRoot = "/external/specs"
	undeclared := testRepository()
	undeclared.Authors = nil
	for i, r := range []Repository{external, undeclared} {
		cases = append(cases, struct {
			name  string
			call  Call
			repos []Repository
		}{fmt.Sprint("repository", i), testCall("_prd.md"), []Repository{r}})
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := Decide(tt.call, tt.repos); got != (Decision{}) {
				t.Fatalf("got %+v", got)
			}
		})
	}
}
func TestDecideUsesTheFirstCandidateThatGovernsTheTarget(t *testing.T) {
	sibling := testRepository()
	sibling.Root = "/sibling"
	sibling.SpecRoot = "/sibling/specs"
	sibling.Authors = []Author{{"idea", "sibling-author"}}
	session := testRepository()
	session.SpecRoot = sibling.SpecRoot
	c := testCall("_prd.md")
	c.Path = "/sibling/specs/example/_prd.md"
	got := Decide(c, []Repository{sibling, session})
	if !got.Deny || !strings.HasPrefix(got.Reason, "Refused: specs/example/_prd.md") || !strings.Contains(got.Reason, "Start sibling-author ") {
		t.Fatalf("got %+v", got)
	}
	c.AgentType = "roundfix-prd-author"
	if !Decide(c, []Repository{sibling, session}).Deny {
		t.Fatal("session author overrode sibling")
	}
	c.AgentType = "sibling-author"
	if got := Decide(c, []Repository{sibling, session}); got != (Decision{}) {
		t.Fatalf("got %+v", got)
	}
	unrelated := testRepository()
	if !Decide(testCall("_prd.md"), []Repository{sibling, unrelated}).Deny {
		t.Fatal("did not reach governing candidate")
	}
}
