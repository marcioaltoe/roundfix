package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"roundfix/internal/judge"
	"roundfix/internal/runevent"
)

func TestAgentSessionsReceiveThePhysicalWorkDir(t *testing.T) {
	t.Parallel()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	physical := filepath.Join(root, "worktrees", "session")
	if err := os.MkdirAll(physical, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "linked-worktrees")
	if err := os.Symlink(filepath.Dir(physical), link); err != nil {
		t.Fatal(err)
	}
	assertSessionWorkDirCommands(t, filepath.Join(link, "session"), physical)
}

func TestAWorkDirWithoutASymlinkIsUnchanged(t *testing.T) {
	t.Parallel()
	physical, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	assertSessionWorkDirCommands(t, physical, physical)
}

func assertSessionWorkDirCommands(t *testing.T, path, want string) {
	t.Helper()
	runtime := RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-5.5"}
	session := SessionRef{Name: "roundfix-review", WorkDir: path}
	req := ACPXPromptRequest{ExecuteRequest: ExecuteRequest{Runtime: runtime, GitRoot: path, Access: SessionAccessReadOnly}, Session: session.Name}
	cases := []struct {
		name  string
		build func() ([]string, error)
	}{
		{"prompt", func() ([]string, error) { return acpxPromptArgs(req) }},
		{"ensure", func() ([]string, error) { return acpxEnsureArgs(runtime, session.Name, path) }},
		{"close", func() ([]string, error) { return acpxCloseArgs(runtime, session.Name, path) }},
		{"cancel", func() ([]string, error) { return acpxCancelArgs(runtime, session.Name, path) }},
		{"mode", func() ([]string, error) { return acpxSetModeArgs(runtime, "full-access", session.Name, path) }},
		{"config", func() ([]string, error) {
			return acpxSetConfigArgs(runtime, "model", runtime.Model, session.Name, path)
		}},
		{"list", func() ([]string, error) { return acpxListSessionsArgs(runtime, path) }},
		{"sealed ensure", func() ([]string, error) { return SealedEnsureArguments(runtime, session.Name, path) }},
		{"sealed prompt", func() ([]string, error) { return SealedPromptArguments(runtime, session.Name, path) }},
		{"capability snapshot", func() ([]string, error) { return acpxSessionCapabilityArgs(runtime, session) }},
		{"capability response", func() ([]string, error) { return acpxCapabilityResponseArgs(runtime, "model", runtime.Model, session) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args, err := tc.build()
			if err != nil {
				t.Fatal(err)
			}
			if len(args) < 2 || args[0] != "--cwd" || args[1] != want {
				t.Fatalf("arguments = %#v, want --cwd %q", args, want)
			}
		})
	}
	command, err := (&ACPXRunner{Environment: []string{}}).promptCommand(req, nil)
	if err != nil {
		t.Fatal(err)
	}
	if command.Dir != want {
		t.Errorf("prompt directory = %q, want %q", command.Dir, want)
	}
	if !slices.Equal(command.Args[1:3], []string{"--cwd", want}) {
		t.Errorf("prompt process args = %#v", command.Args)
	}
	if req.GitRoot != path || session.WorkDir != path {
		t.Fatal("recorded directory spelling changed")
	}
}

func TestEveryAgentSessionCarriesTheRunMarker(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"review", "run", "sealed", "capability"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			h := newFakeACPXHarness(t)
			path := filepath.Join(h.gitRoot, "markers.jsonl")
			h.setEnv(fakeJudgeEnvironmentPath, path)
			h.setEnv(judge.RunMarkerVariable, "inherited-marker")
			sessionName := "roundfix-" + kind
			want := sessionName
			runtime := RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-5.5", ReasoningEffort: "xhigh"}
			if kind == "capability" {
				h.setEnv(fakeACPXStdoutCall, mustJSONForTest(t, map[string]string{
					"set model value=gpt-5.5": `{"action":"model_set","modelId":"gpt-5.5","resumed":false}`,
					"sessions show":           sessionCapabilitySnapshotFixture(t, "gpt-5.5", []string{"gpt-5.5"}, "", "", nil),
				}))
				if _, err := h.runner.AcquireSelectionCapabilities(t.Context(), CapabilityAcquisitionRequest{
					Runtime: runtime, Session: SessionRef{Name: sessionName, WorkDir: h.gitRoot},
					ConfigID: "model", Value: "gpt-5.5", Adapter: AdapterEvidence{Command: "adapter"},
				}); err != nil {
					t.Fatal(err)
				}
			} else if kind == "sealed" {
				h.setEnv(fakeACPXStdoutCall, sealedSelectionFixtures(t, runtime.Model, runtime.ReasoningEffort))
				h.setEnv(fakeACPXStdoutBy, mustJSONForTest(t, map[string]string{"prompt": acpxUpdateLine(`{"sessionId":"sealed","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"ok"}}}`) + acpxPromptResponseLine("end_turn")}))
				if _, err := h.runner.RunSealedPrompt(t.Context(), SealedPromptRequest{Runtime: runtime, WorkDir: newPrivateEmptyDirectory(t), Input: []byte("prompt")}); err != nil {
					t.Fatal(err)
				}
				for _, args := range readJSONInvocations(t, h.invocationsPath) {
					if fakeACPXCommandKey(args) == "sessions ensure" {
						want = args[len(args)-1]
						break
					}
				}
				if !strings.HasPrefix(want, sealedSessionPrefix) {
					t.Fatalf("missing sealed session name: %q", want)
				}
			} else {
				req := ExecuteRequest{Runtime: runtime, GitRoot: h.gitRoot, Access: SessionAccessReadOnly, Prompt: "prompt", Session: SessionRef{Name: sessionName, WorkDir: h.gitRoot}}
				if kind == "run" {
					req.RunID = "run-marker-fixture"
					want = req.RunID
				}
				if _, err := h.runner.RunPrompt(t.Context(), ACPXPromptRequest{ExecuteRequest: req, Session: sessionName}, runevent.Discard); err != nil {
					t.Fatal(err)
				}
			}
			rows := strings.Split(strings.TrimSpace(readFile(t, path)), "\n")
			for _, line := range rows {
				var row fakeJudgeEnvironment
				if err := json.Unmarshal([]byte(line), &row); err != nil {
					t.Fatal(err)
				}
				if row.RunID != want {
					t.Errorf("%s marker = %q, want %q", row.Command, row.RunID, want)
				}
			}
			if got := environmentValue(h.runner.Environment, judge.RunMarkerVariable); got != "inherited-marker" {
				t.Errorf("base marker changed to %q", got)
			}
		})
	}
}

func TestSessionWorkDirFallsBackToTheTrimmedPath(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "missing", "session")
	if got := sessionWorkDir("  " + missing + "  "); got != missing {
		t.Errorf("missing directory = %q, want %q", got, missing)
	}
	if got := sessionWorkDir("  "); got != "" {
		t.Errorf("empty directory = %q", got)
	}
}

// Physical fixtures keep exact command assertions independent of the host's
// temporary-directory aliases; linked-path cases create their own symlink.
func physicalSessionTestDir(t *testing.T) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return path
}
