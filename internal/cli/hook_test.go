package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func hookFixture(t *testing.T, configText string) string {
	t.Helper()
	_, root := withCLIWorkspace(t)
	writeAuthoringCommandFile(t, root, ".roundfixrc.yml", configText)
	return root
}

func hookCall(t *testing.T, root, body, marker, project string, input io.Reader) string {
	t.Helper()
	setCommandWorkDirForTest(t, root)
	updateCommandDependenciesForTest(t, func(d *commandDependencies) {
		d.getenv = func(key string) string {
			switch key {
			case "ROUNDFIX_RUN_ID":
				return marker
			case "CLAUDE_PROJECT_DIR":
				return project
			}
			return ""
		}
		d.hookInput = func() io.Reader {
			if input != nil {
				return input
			}
			return strings.NewReader(body)
		}
	})
	var out, err bytes.Buffer
	code := runCLI(t, []string{"hook", "authoring-write"}, &out, &err)
	if code != 0 || err.Len() != 0 {
		t.Fatalf("exit=%d stderr=%q", code, err.String())
	}
	return out.String()
}

func hookBody(root, agent, event, path string) string {
	return fmt.Sprintf(`{"hook_event_name":%q,"tool_name":"Edit","cwd":%q,"agent_type":%q,"tool_input":{"file_path":%q}}`, event, root, agent, path)
}

func hookRefusal(path string) string {
	reason := fmt.Sprintf("Refused: %s is an Authoring Artifact.\nIn this repository only an Author Subagent writes it.\nStart roundfix-prd-author and hand it the request or the exact text to record, each decision with its date and the user's words, the Spec folder and whether a person is present.\nDo not write this file with a shell command or another tool.", path)
	b, _ := json.Marshal(reason)
	return `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":` + string(b) + "}}\n"
}

func TestHookAuthoringWriteRefusesTheSessionOnAnAuthoringArtifact(t *testing.T) {
	t.Parallel()
	root := hookFixture(t, authoringCommandFixture)
	// This path belongs to the temporary fixture, never the active Spec.
	path := filepath.ToSlash(filepath.Join("docs", "specs", "0450-spec-artifacts-are-written-by-their-author-subagent", "_prd.md"))
	got := hookCall(t, root, hookBody(root, "", "PreToolUse", path), "", "", nil)
	if got != hookRefusal(path) {
		t.Fatalf("got %q want %q", got, hookRefusal(path))
	}
}
func TestHookAuthoringWriteLetsAnAuthorSubagentThrough(t *testing.T) {
	t.Parallel()
	root := hookFixture(t, strings.ReplaceAll(authoringCommandFixture, "prd:", "tasks:"))
	if got := hookCall(t, root, hookBody(root, "roundfix-tasks-author", "PreToolUse", "docs/specs/example/_prd.md"), "", "", nil); got != "" {
		t.Fatal(got)
	}
}

type hookUnreadable struct{}

func (hookUnreadable) Read([]byte) (int, error) { panic("stdin read under Run Marker") }
func TestHookAuthoringWriteLetsARunThrough(t *testing.T) {
	t.Parallel()
	root := hookFixture(t, authoringCommandFixture)
	if got := hookCall(t, root, "", "run-1", "", hookUnreadable{}); got != "" {
		t.Fatal(got)
	}
}
func TestHookAuthoringWriteLetsEveryOtherCallThrough(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, config, event, path, body string }{
		{"malformed", authoringCommandFixture, "PreToolUse", "docs/specs/example/_prd.md", "{"},
		{"event", authoringCommandFixture, "PostToolUse", "docs/specs/example/_prd.md", ""},
		{"artifact", authoringCommandFixture, "PreToolUse", "docs/specs/example/notes.md", ""},
		{"undeclared", "{}", "PreToolUse", "docs/specs/example/_prd.md", ""},
		{"invalid", "skills: [", "PreToolUse", "docs/specs/example/_prd.md", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := hookFixture(t, tc.config)
			body := tc.body
			if body == "" {
				body = hookBody(root, "", tc.event, tc.path)
			}
			if got := hookCall(t, root, body, "", "", nil); got != "" {
				t.Fatal(got)
			}
		})
	}
}
func TestHookAuthoringWriteDecidesForASiblingCheckout(t *testing.T) {
	t.Parallel()
	t.Run("sibling", func(t *testing.T) {
		session := hookFixture(t, "{}")
		t.Run("target", func(t *testing.T) {
			target := hookFixture(t, authoringCommandFixture)
			path := "docs/specs/example/_prd.md"
			got := hookCall(t, session, hookBody(session, "", "PreToolUse", filepath.Join(target, path)), "", session, nil)
			if got != hookRefusal(path) {
				t.Fatalf("got %q want %q", got, hookRefusal(path))
			}
		})
	})
}
