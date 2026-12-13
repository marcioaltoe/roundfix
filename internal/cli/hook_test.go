package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"roundfix/internal/config"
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

func TestHookStopsAtTheGoverningRepository(t *testing.T) {
	t.Parallel()
	for _, agent := range []string{"", "roundfix-prd-author"} {
		t.Run(agent, func(t *testing.T) {
			session := hookFixture(t, "skills: [")
			t.Run("target", func(t *testing.T) {
				target := hookFixture(t, authoringCommandFixture)
				path := "docs/specs/example/_prd.md"
				got := hookCall(t, session, hookBody(session, agent, "PreToolUse", filepath.Join(target, path)), "", session, nil)
				want := ""
				if agent == "" {
					want = hookRefusal(path)
				}
				if got != want {
					t.Fatalf("got %q want %q", got, want)
				}
				updateCommandDependenciesForTest(t, func(d *commandDependencies) {
					d.getenv = func(key string) string {
						if key == "CLAUDE_PROJECT_DIR" {
							t.Fatal("lower-priority session candidate consulted")
						}
						return ""
					}
				})
				var out, diagnostic bytes.Buffer
				if code := runCLI(t, []string{"hook", "authoring-write"}, &out, &diagnostic); code != 0 || diagnostic.Len() != 0 || out.String() != want {
					t.Fatalf("exit=%d stdout=%q stderr=%q", code, out.String(), diagnostic.String())
				}
			})
		})
	}
}

func TestHookComparesResolvedSpecFolders(t *testing.T) {
	t.Parallel()
	root := hookFixture(t, authoringCommandFixture)
	specs := filepath.Join(root, "docs/specs")
	if err := os.MkdirAll(specs, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(specs, filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"alias/example/_prd.md", "docs/specs/example/_prd.md"} {
		got := hookCall(t, root, hookBody(root, "", "PreToolUse", path), "", "", nil)
		if got != hookRefusal("docs/specs/example/_prd.md") {
			t.Fatalf("%s: %q", path, got)
		}
	}
	for _, path := range []string{"alias/_archived/_prd.md", "alias/example/references/_prd.md", "elsewhere/example/_prd.md"} {
		if got := hookCall(t, root, hookBody(root, "", "PreToolUse", path), "", "", nil); got != "" {
			t.Fatal(got)
		}
	}
}

func TestHookUsesTheSessionOnlyWhenNeeded(t *testing.T) {
	t.Parallel()
	root := hookFixture(t, authoringCommandFixture)
	external := t.TempDir()
	writeAuthoringCommandFile(t, root, ".roundfixrc.yml", authoringCommandFixture+"\nspecs:\n  root: "+strconv.Quote(external)+"\n")
	path := filepath.Join(external, "example/_prd.md")
	rel, err := filepath.Rel(config.CanonicalizeResolvedPath(root), config.CanonicalizeResolvedPath(path))
	if err != nil {
		t.Fatal(err)
	}
	got := hookCall(t, root, hookBody(root, "", "PreToolUse", path), "", root, nil)
	if got != hookRefusal(filepath.ToSlash(rel)) {
		t.Fatalf("fallback got %q", got)
	}
	writeAuthoringCommandFile(t, root, ".roundfixrc.yml", "skills: [")
	if got := hookCall(t, root, hookBody(root, "", "PreToolUse", path), "", root, nil); got != "" {
		t.Fatal(got)
	}
	if got := hookCall(t, root, hookBody(root, "", "PreToolUse", path), "", external, nil); got != "" {
		t.Fatal(got)
	}
}

func TestHookCanonicalizesExternalSpecRootAliases(t *testing.T) {
	t.Parallel()
	t.Run("macos_alias", func(t *testing.T) {
		root := hookFixture(t, authoringCommandFixture)
		base := t.TempDir()
		physical := filepath.Join(base, "private", "var")
		if err := os.MkdirAll(physical, 0755); err != nil {
			t.Fatal(err)
		}
		logical := filepath.Join(base, "var")
		if err := os.Symlink(physical, logical); err != nil {
			t.Fatal(err)
		}
		checkout := filepath.Join(physical, "checkout")
		if err := os.Rename(root, checkout); err != nil {
			t.Fatal(err)
		}
		external := filepath.Join(physical, "specs")
		if err := os.Mkdir(external, 0755); err != nil {
			t.Fatal(err)
		}
		writeAuthoringCommandFile(t, checkout, ".roundfixrc.yml", authoringCommandFixture+"\nspecs:\n  root: "+strconv.Quote(filepath.Join(logical, "specs"))+"\n")
		for _, present := range []bool{false, true} {
			if present {
				if err := os.Mkdir(filepath.Join(external, "example"), 0755); err != nil {
					t.Fatal(err)
				}
			}
			for _, session := range []string{checkout, filepath.Join(logical, "checkout")} {
				for _, project := range []string{"", session} {
					for _, target := range []string{filepath.Join(external, "example/_prd.md"), filepath.Join(logical, "specs/example/_prd.md")} {
						got := hookCall(t, session, hookBody(session, "", "PreToolUse", target), "", project, nil)
						if want := hookRefusal("../specs/example/_prd.md"); got != want {
							t.Fatalf("session=%s project=%s present=%v got %q want %q", session, project, present, got, want)
						}
						if got := hookCall(t, session, hookBody(session, "roundfix-prd-author", "PreToolUse", target), "", project, nil); got != "" {
							t.Fatal(got)
						}
					}
				}
			}
		}
		if err := os.RemoveAll(external); err != nil {
			t.Fatal(err)
		}
		if got := hookCall(t, checkout, hookBody(checkout, "", "PreToolUse", filepath.Join(logical, "specs/example/_prd.md")), "", checkout, nil); got != "" {
			t.Fatal(got)
		}
	})
}
