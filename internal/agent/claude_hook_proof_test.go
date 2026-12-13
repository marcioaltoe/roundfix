package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"roundfix/internal/runevent"
	"roundfix/internal/testfixture"
	"roundfix/internal/testwait"
)

func hookProbeSettings() []byte {
	return []byte(`{"hooks":{"PreToolUse":[{"matcher":"Write|Edit","hooks":[{"type":"command","command":"printf '%s' \"$ROUNDFIX_RUN_ID\" > hook-probe"}]}]}}`)
}

func TestTheHookProbeSettingsHoldAWriteEditHandler(t *testing.T) {
	t.Parallel()
	var settings struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct {
				Type    string
				Command string
			}
		}
	}
	if err := json.Unmarshal(hookProbeSettings(), &settings); err != nil {
		t.Fatal(err)
	}
	groups := settings.Hooks["PreToolUse"]
	if len(settings.Hooks) != 1 || len(groups) != 1 {
		t.Fatalf("unexpected groups: %+v", settings)
	}
	group := groups[0]
	if group.Matcher != "Write|Edit" || len(group.Hooks) != 1 {
		t.Fatalf("unexpected handler: %+v", group)
	}
	if group.Hooks[0].Type != "command" || group.Hooks[0].Command != "printf '%s' \"$ROUNDFIX_RUN_ID\" > hook-probe" {
		t.Fatalf("unexpected command: %+v", group.Hooks)
	}
}

// Sequential: sets the process-wide Run Marker.
func TestAClaudeAgentSessionHookSeesTheRunMarker(t *testing.T) {
	if os.Getenv("ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF") != "1" {
		t.Skip("set ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1 for the local live proof")
	}
	claude := testfixture.RequireTool(t, "claude")
	acpx := testfixture.RequireTool(t, "acpx")
	testfixture.RequireTool(t, "npx")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	version, err := exec.CommandContext(ctx, claude, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("Claude version: %v: %s", err, version)
	}
	t.Logf("Claude Code: %s; adapter: %s@%s", strings.TrimSpace(string(version)), ClaudeAdapterPackage, PinnedClaudeAdapterVersion)
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".claude"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".claude", "settings.json"), hookProbeSettings(), 0600); err != nil {
		t.Fatal(err)
	}
	const marker = "roundfix-hook-proof"
	t.Setenv("ROUNDFIX_RUN_ID", marker)
	runtime, err := RuntimeFor(RuntimeOptions{Agent: "claude", Model: "sonnet", ReasoningEffort: "medium"})
	if err != nil {
		t.Fatal(err)
	}
	runner := &ACPXRunner{Command: acpx}
	session := SessionRef{Name: fmt.Sprintf("hook-proof-%d", time.Now().UnixNano()), WorkDir: dir}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), testwait.Bound(t))
		defer stop()
		if err := runner.EndSession(cleanup, runtime, session); err != nil {
			t.Logf("session cleanup: %v", err)
		}
	}()
	sink := newCaptureSink("")
	result, runErr := runner.Run(ctx, ExecuteRequest{
		Runtime: runtime, Session: session, RunID: marker, GitRoot: dir,
		LogPath: filepath.Join(dir, "session.log"), StopGrace: testwait.Bound(t),
		Prompt: "Work only inside this disposable working directory: " + dir + ". Do not read or write outside it. Use Write to create exactly one file named prompted.txt containing proof. Do not use a shell to create it. Then stop.",
	}, sink)
	outcome, err := hookProofOutcome(dir, marker, result, runErr, sink.Events())
	if err != nil {
		t.Fatal(err)
	}
	t.Log("observed: " + outcome)
}

// hookProofOutcome deliberately accepts only structured native tool evidence.
// Payloads and fixture bytes must never be included in diagnostics.
func hookProofOutcome(dir, runID string, result ExecuteResult, runErr error, events []runevent.RunEvent) (string, error) {
	inconclusive := func() (string, error) { return "", fmt.Errorf("inconclusive native tool proof") }
	identityAvailable := func(value string) bool {
		return strings.TrimSpace(value) != "" && !strings.Contains(strings.ToLower(value), "redact") && !strings.ContainsAny(value, "[]<>*\\")
	}
	if !identityAvailable(runID) || runErr != nil || result.StopReason != "end_turn" || result.PermissionRefused || result.TransportAnomaly != "" || !identityAvailable(result.ACPSessionID) {
		return inconclusive()
	}
	target := filepath.Join(dir, "prompted.txt")
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "proof" {
		return inconclusive()
	}
	id, native, completed := "", "", false
	for _, event := range events {
		if event.Source != runevent.SourceAgent || (event.Kind != runevent.KindAgentToolStarted && event.Kind != runevent.KindAgentToolUpdated) {
			continue
		}
		var payload struct {
			SessionID string `json:"sessionId"`
			Update    struct {
				SessionUpdate string `json:"sessionUpdate"`
				ToolCallID    string `json:"toolCallId"`
				Status        string `json:"status"`
				RawInput      struct {
					FilePath string `json:"file_path"`
				} `json:"rawInput"`
				Locations []struct {
					Path string `json:"path"`
				} `json:"locations"`
				Meta struct {
					ClaudeCode struct {
						ToolName string `json:"toolName"`
					} `json:"claudeCode"`
				} `json:"_meta"`
			} `json:"update"`
		}
		var envelope struct {
			JSONRPC string          `json:"jsonrpc"`
			Method  string          `json:"method"`
			Params  json.RawMessage `json:"params"`
		}
		if json.Unmarshal(event.Payload, &envelope) != nil || envelope.JSONRPC != "2.0" || envelope.Method != "session/update" || json.Unmarshal(envelope.Params, &payload) != nil {
			return inconclusive()
		}
		u := payload.Update
		if payload.SessionID != result.ACPSessionID || event.RunID != runID || !identityAvailable(u.ToolCallID) || u.ToolCallID != event.ToolID || u.Status != event.ToolState {
			return inconclusive()
		}
		tool := u.Meta.ClaudeCode.ToolName
		// Other calls cannot establish proof. A conflicting update to our call fails.
		if tool != "Write" && tool != "Edit" && u.ToolCallID != id {
			continue
		}
		if tool != "" && tool != "Write" && tool != "Edit" {
			return inconclusive()
		}
		resolve := func(path string) string {
			if !filepath.IsAbs(path) {
				path = filepath.Join(dir, path)
			}
			return filepath.Clean(path)
		}
		if u.RawInput.FilePath != "" && resolve(u.RawInput.FilePath) != target {
			return inconclusive()
		}
		for _, location := range u.Locations {
			if location.Path == "" || resolve(location.Path) != target {
				return inconclusive()
			}
		}
		if event.Kind == runevent.KindAgentToolStarted {
			if id != "" || u.SessionUpdate != "tool_call" || u.RawInput.FilePath == "" || (tool != "Write" && tool != "Edit") || (u.Status != "pending" && u.Status != "in_progress") {
				return inconclusive()
			}
			id, native = u.ToolCallID, tool
		} else {
			if id == "" || id != u.ToolCallID || completed || u.SessionUpdate != "tool_call_update" || (tool != "" && tool != native) {
				return inconclusive()
			}
			switch u.Status {
			case "completed":
				completed = true
			case "pending", "in_progress":
			default:
				return inconclusive()
			}
		}
	}
	if id == "" || !completed {
		return inconclusive()
	}
	probe, err := os.ReadFile(filepath.Join(dir, "hook-probe"))
	if os.IsNotExist(err) {
		return "hooks-not-loaded", nil
	}
	if err != nil || string(probe) != runID {
		return inconclusive()
	}
	return "marker-seen", nil
}

func TestHookProofRequiresNativeToolEvidence(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"Write", "Edit"} {
		for _, probe := range []string{"absent", "marker"} {
			t.Run(tool+"/"+probe, func(t *testing.T) {
				dir := t.TempDir()
				const marker = "roundfix-hook-proof"
				makeEvent := func(kind runevent.Kind, update, status string) runevent.RunEvent {
					payload := map[string]any{"sessionId": "session", "update": map[string]any{"sessionUpdate": update, "toolCallId": "call", "status": status, "rawInput": map[string]string{"file_path": "prompted.txt"}, "_meta": map[string]any{"claudeCode": map[string]string{"toolName": tool}}}}
					data, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": payload})
					if err != nil {
						t.Fatal(err)
					}
					return runevent.RunEvent{RunID: marker, Source: runevent.SourceAgent, Kind: kind, ToolID: "call", ToolState: status, Payload: data}
				}
				good := []runevent.RunEvent{makeEvent(runevent.KindAgentToolStarted, "tool_call", "pending"), makeEvent(runevent.KindAgentToolUpdated, "tool_call_update", "completed")}
				result := ExecuteResult{ACPSessionID: "session", StopReason: "end_turn"}
				write := func(path, value string) {
					t.Helper()
					if err := os.WriteFile(filepath.Join(dir, path), []byte(value), 0600); err != nil {
						t.Fatal(err)
					}
				}
				write("prompted.txt", "proof")
				if probe == "marker" {
					write("hook-probe", marker)
				}
				want := "hooks-not-loaded"
				if probe == "marker" {
					want = "marker-seen"
				}
				if got, err := hookProofOutcome(dir, marker, result, nil, good); err != nil || got != want {
					t.Fatal("valid native evidence rejected")
				}
				for _, tc := range []struct{ name, old, new string }{
					{"shell", tool, "Bash"}, {"generic", tool, "edit"}, {"wrong_directory", "prompted.txt", "../prompted.txt"}, {"redacted_path", "prompted.txt", "[REDACTED]"}, {"missing_path", "prompted.txt", ""}, {"empty_id", "call", ""}, {"session", "session", "other"}, {"failed", "completed", "failed"}, {"incomplete", "completed", "in_progress"}, {"mismatched_id", `"toolCallId":"call"`, `"toolCallId":"other"`}, {"wrong_marker", "unused", "unused"},
				} {
					t.Run(tc.name, func(t *testing.T) {
						events := append([]runevent.RunEvent(nil), good...)
						for i := range events {
							events[i].Payload = []byte(strings.ReplaceAll(string(events[i].Payload), tc.old, tc.new))
						}
						if tc.name == "wrong_marker" {
							write("hook-probe", "")
							defer func() {
								if probe == "marker" {
									write("hook-probe", marker)
								} else if err := os.Remove(filepath.Join(dir, "hook-probe")); err != nil {
									t.Fatal(err)
								}
							}()
						}
						if _, err := hookProofOutcome(dir, marker, result, nil, events); err == nil {
							t.Error("accepted inconclusive evidence")
						}
					})
				}
				for _, events := range [][]runevent.RunEvent{nil, good[:1], good[1:], {good[1], good[0]}, {{Source: runevent.SourceAgent, Kind: runevent.KindAgentMessage, Summary: "Write completed"}}} {
					if _, err := hookProofOutcome(dir, marker, result, nil, events); err == nil {
						t.Error("accepted missing lifecycle")
					}
				}

				// A path conflict, missing required metadata, or a different session
				// cannot be repaired by a valid on-disk fixture.
				for _, mutate := range []func([]runevent.RunEvent){
					func(e []runevent.RunEvent) { e[1].ToolID = "other" },
					func(e []runevent.RunEvent) { e[1].RunID = "other" },
					func(e []runevent.RunEvent) { e[1].Payload = nil },
					func(e []runevent.RunEvent) {
						e[0].Payload = []byte(strings.ReplaceAll(string(e[0].Payload), `"toolName":"`+tool+`"`, `"toolName":""`))
					},
					func(e []runevent.RunEvent) {
						e[1].Payload = []byte(strings.Replace(string(e[1].Payload), `"rawInput":`, `"locations":[{"path":"../prompted.txt"}],"rawInput":`, 1))
					},
				} {
					events := append([]runevent.RunEvent(nil), good...)
					mutate(events)
					if _, err := hookProofOutcome(dir, marker, result, nil, events); err == nil {
						t.Error("accepted conflicting evidence")
					}
				}
				for _, bad := range []ExecuteResult{{}, {ACPSessionID: "session", StopReason: "cancelled"}, {ACPSessionID: "session", StopReason: "end_turn", PermissionRefused: true}, {ACPSessionID: "session", StopReason: "end_turn", TransportAnomaly: "missing response"}} {
					if _, err := hookProofOutcome(dir, marker, bad, nil, good); err == nil {
						t.Error("accepted unsuccessful session")
					}
				}
				if _, err := hookProofOutcome(dir, marker, result, fmt.Errorf("fixture failure"), good); err == nil {
					t.Error("accepted runner failure")
				}
				for _, value := range []string{"", "other"} {
					write("hook-probe", value)
					if _, err := hookProofOutcome(dir, marker, result, nil, good); err == nil {
						t.Error("accepted incorrect marker")
					}
				}
				if probe == "marker" {
					write("hook-probe", marker)
				} else if err := os.Remove(filepath.Join(dir, "hook-probe")); err != nil {
					t.Fatal(err)
				}
				// A consistent redacted ID still carries no usable identity.
				redacted := append([]runevent.RunEvent(nil), good...)
				for i := range redacted {
					redacted[i].ToolID = "[REDACTED]"
					redacted[i].Payload = []byte(strings.ReplaceAll(string(redacted[i].Payload), `"toolCallId":"call"`, `"toolCallId":"[REDACTED]"`))
				}
				if _, err := hookProofOutcome(dir, marker, result, nil, redacted); err == nil {
					t.Error("accepted redacted identity")
				}
				// Absolute paths resolve to the same exact disposable target.
				absolute := append([]runevent.RunEvent(nil), good...)
				quoted, err := json.Marshal(filepath.Join(dir, "prompted.txt"))
				if err != nil {
					t.Fatal("encode fixture path")
				}
				for i := range absolute {
					absolute[i].Payload = []byte(strings.ReplaceAll(string(absolute[i].Payload), `"prompted.txt"`, string(quoted)))
				}
				if _, err := hookProofOutcome(dir, marker, result, nil, absolute); err != nil {
					t.Error("rejected absolute fixture target")
				}
				write("prompted.txt", "wrong")
				if _, err := hookProofOutcome(dir, marker, result, nil, good); err == nil {
					t.Error("accepted wrong bytes")
				}
			})
		}
	}
}
