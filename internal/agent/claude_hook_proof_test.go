package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	info, err := os.Lstat(target)
	if err != nil || !info.Mode().IsRegular() {
		return inconclusive()
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "proof" {
		return inconclusive()
	}
	// Optional fields retain facts only when absent. Explicit nulls, empty
	// strings and malformed objects never stand for an omitted refinement.
	object := func(raw json.RawMessage) (map[string]json.RawMessage, bool) {
		var fields map[string]json.RawMessage
		err := json.Unmarshal(raw, &fields)
		return fields, err == nil && fields != nil
	}
	field := func(fields map[string]json.RawMessage, key string) (string, bool) {
		var value string
		err := json.Unmarshal(fields[key], &value)
		return value, err == nil && identityAvailable(value)
	}
	resolve := func(path string) string {
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		return filepath.Clean(path)
	}
	type callEvidence struct {
		tool      string
		path      bool
		completed bool
		finalDiff bool
	}
	calls := map[string]*callEvidence{}
	nativeCalls := 0
	for _, event := range events {
		if event.Source != runevent.SourceAgent || (event.Kind != runevent.KindAgentToolStarted && event.Kind != runevent.KindAgentToolUpdated) {
			continue
		}
		envelope, ok := object(event.Payload)
		if !ok {
			return inconclusive()
		}
		rpc, rpcOK := field(envelope, "jsonrpc")
		method, methodOK := field(envelope, "method")
		payload, payloadOK := object(envelope["params"])
		u, updateOK := object(payload["update"])
		session, sessionOK := field(payload, "sessionId")
		id, idOK := field(u, "toolCallId")
		update, kindOK := field(u, "sessionUpdate")
		if !rpcOK || rpc != "2.0" || !methodOK || method != "session/update" || !payloadOK || !updateOK || !sessionOK || session != result.ACPSessionID || !idOK || id != event.ToolID || event.RunID != runID || !kindOK {
			return inconclusive()
		}
		if _, exists := envelope["error"]; exists {
			return inconclusive()
		}
		if _, exists := u["error"]; exists {
			return inconclusive()
		}
		if raw, exists := u["rawOutput"]; exists {
			var output map[string]json.RawMessage
			if json.Unmarshal(raw, &output) == nil {
				if _, exists := output["error"]; exists {
					return inconclusive()
				}
				if flag, exists := output["isError"]; exists && string(flag) != "false" {
					return inconclusive()
				}
			}
		}
		if flag, exists := u["isError"]; exists && string(flag) != "false" {
			return inconclusive()
		}
		status := ""
		if _, exists := u["status"]; exists {
			var valid bool
			status, valid = field(u, "status")
			if !valid {
				return inconclusive()
			}
		}
		if status != event.ToolState {
			return inconclusive()
		}
		tool := ""
		if raw, exists := u["_meta"]; exists {
			meta, valid := object(raw)
			if !valid {
				return inconclusive()
			}
			if raw, exists := meta["claudeCode"]; exists {
				claude, valid := object(raw)
				if !valid {
					return inconclusive()
				}
				if _, exists := claude["toolName"]; exists {
					tool, valid = field(claude, "toolName")
					if !valid {
						return inconclusive()
					}
				}
			}
		}
		call := calls[id]
		if event.Kind == runevent.KindAgentToolStarted {
			if update != "tool_call" || call != nil || tool == "" || (status != "pending" && status != "in_progress") {
				return inconclusive()
			}
			call = &callEvidence{tool: tool}
			calls[id] = call
			if tool == "Write" || tool == "Edit" {
				nativeCalls++
			}
			if nativeCalls > 1 {
				return inconclusive()
			}
		} else if update != "tool_call_update" || call == nil || (tool != "" && tool != call.tool) {
			return inconclusive()
		}
		native := call.tool == "Write" || call.tool == "Edit"
		// A final renderer diff corroborates an already successful call. It
		// supplies no lifecycle or input evidence and can occur only once.
		if call.completed {
			if !native || !call.path || call.finalDiff {
				return inconclusive()
			}
			for _, key := range []string{"status", "rawInput", "rawOutput", "title", "kind"} {
				if _, exists := u[key]; exists {
					return inconclusive()
				}
			}
			var content []json.RawMessage
			if json.Unmarshal(u["content"], &content) != nil || len(content) != 1 {
				return inconclusive()
			}
			diff, valid := object(content[0])
			kind, kindOK := field(diff, "type")
			path, pathOK := hookProofPath(diff["path"])
			var text string
			textErr := json.Unmarshal(diff["newText"], &text)
			if !valid || !kindOK || kind != "diff" || !pathOK || resolve(path) != target || textErr != nil || text != "proof" {
				return inconclusive()
			}
			call.finalDiff = true
		}
		if native && status == "completed" && !call.path {
			return inconclusive()
		}
		if raw, exists := u["rawInput"]; exists {
			input, valid := object(raw)
			if !valid {
				return inconclusive()
			}
			for _, key := range []string{"content", "new_string"} {
				if raw, exists := input[key]; exists && native {
					var body string
					if json.Unmarshal(raw, &body) != nil || body != "proof" {
						return inconclusive()
					}
				}
			}
			if _, exists := input["file_path"]; exists {
				path, valid := hookProofPath(input["file_path"])
				if !valid || (native && resolve(path) != target) {
					return inconclusive()
				}
				if native {
					call.path = true
				}
			}
		}
		if raw, exists := u["locations"]; exists {
			var locations []json.RawMessage
			if json.Unmarshal(raw, &locations) != nil || string(raw) == "null" {
				return inconclusive()
			}
			for _, raw := range locations {
				location, valid := object(raw)
				path, pathOK := hookProofPath(location["path"])
				if !valid || !pathOK || (native && resolve(path) != target) {
					return inconclusive()
				}
			}
		}
		switch status {
		case "completed":
			call.completed = true
		case "pending", "in_progress", "":
		default:
			return inconclusive()
		}
	}
	if nativeCalls != 1 {
		return inconclusive()
	}
	for _, call := range calls {
		if !call.completed {
			return inconclusive()
		}
	}
	probePath := filepath.Join(dir, "hook-probe")
	info, err = os.Lstat(probePath)
	if os.IsNotExist(err) {
		return "hooks-not-loaded", nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return inconclusive()
	}
	probe, err := os.ReadFile(probePath)
	if err != nil || string(probe) != runID {
		return inconclusive()
	}
	return "marker-seen", nil
}

// Filesystem paths have their own grammar: brackets and native separators
// are ordinary path characters, not redacted identifiers.
func hookProofPath(raw json.RawMessage) (string, bool) {
	var path string
	err := json.Unmarshal(raw, &path)
	return path, err == nil && strings.TrimSpace(path) != "" && !strings.Contains(strings.ToLower(path), "redact") && !strings.ContainsAny(path, "\x00\r\n")
}

// Decode each inert envelope through the same boundary used by the runner.
func hookProofFixtureEvent(t *testing.T, update map[string]any) runevent.RunEvent {
	t.Helper()
	payload, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": map[string]any{"sessionId": "session", "update": update}})
	if err != nil {
		t.Fatal("encode fixture")
	}
	decoded, ok, err := streamUpdateFromSessionUpdatePayload(payload)
	if err != nil || !ok {
		t.Fatal("decode fixture")
	}
	return newAgentRunEvent(ExecuteRequest{RunID: "roundfix-hook-proof"}, decoded, payload, time.Time{})
}

func hookProofFixture(t *testing.T, dir, tool, path string, refined, diff, marker bool) []runevent.RunEvent {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "prompted.txt"), []byte("proof"), 0600); err != nil {
		t.Fatal(err)
	}
	if marker {
		if err := os.WriteFile(filepath.Join(dir, "hook-probe"), []byte("roundfix-hook-proof"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	start := map[string]any{"sessionUpdate": "tool_call", "toolCallId": "call", "status": "pending", "rawInput": map[string]any{"file_path": path, "content": "proof"}, "_meta": map[string]any{"claudeCode": map[string]any{"toolName": tool}}}
	if refined {
		start["rawInput"] = map[string]any{}
	}
	events := []runevent.RunEvent{hookProofFixtureEvent(t, start)}
	if refined {
		events = append(events, hookProofFixtureEvent(t, map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "call", "rawInput": map[string]any{"file_path": path}}))
	}
	events = append(events, hookProofFixtureEvent(t, map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "call", "status": "completed"}))
	if diff {
		events = append(events, hookProofFixtureEvent(t, map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "call", "content": []any{map[string]any{"type": "diff", "path": path, "newText": "proof"}}}))
	}
	return events
}

func hookProofCheck(t *testing.T, dir string, events []runevent.RunEvent, want string) {
	t.Helper()
	got, err := hookProofOutcome(dir, "roundfix-hook-proof", ExecuteResult{ACPSessionID: "session", StopReason: "end_turn"}, nil, events)
	if want == "" {
		if err == nil || got != "" {
			t.Error("accepted inconclusive fixture")
		}
		return
	}
	if err != nil || got != want {
		t.Error("rejected compatible fixture")
	}
}

func TestHookProofAcceptsPostToolUseDiff(t *testing.T) {
	t.Parallel()
	t.Run("compatible", func(t *testing.T) {
		for _, tool := range []string{"Write", "Edit"} {
			for _, marker := range []bool{false, true} {
				for _, refined := range []bool{false, true} {
					for _, diff := range []bool{false, true} {
						t.Run(fmt.Sprintf("%s/marker_%t/refined_%t/diff_%t", tool, marker, refined, diff), func(t *testing.T) {
							dir := t.TempDir()
							events := hookProofFixture(t, dir, tool, "prompted.txt", refined, diff, marker)
							want := "hooks-not-loaded"
							if marker {
								want = "marker-seen"
							}
							hookProofCheck(t, dir, events, want)
						})
					}
				}
			}
		}
	})
	t.Run("conflicts", func(t *testing.T) {
		cases := []struct {
			name   string
			mutate func([]runevent.RunEvent) []runevent.RunEvent
		}{
			{"no_start", func(e []runevent.RunEvent) []runevent.RunEvent { return e[1:] }},
			{"no_path", func(e []runevent.RunEvent) []runevent.RunEvent { return []runevent.RunEvent{e[0], e[2], e[3]} }},
			{"no_completion", func(e []runevent.RunEvent) []runevent.RunEvent { return append(e[:2], e[3]) }},
			{"late_path", func(e []runevent.RunEvent) []runevent.RunEvent { return []runevent.RunEvent{e[0], e[2], e[1], e[3]} }},
			{"duplicate_start", func(e []runevent.RunEvent) []runevent.RunEvent { return append(e, e[0]) }},
			{"second_result", func(e []runevent.RunEvent) []runevent.RunEvent { return append(e, e[2]) }},
			{"second_diff", func(e []runevent.RunEvent) []runevent.RunEvent { return append(e, e[3]) }},
			{"repeated_input", func(e []runevent.RunEvent) []runevent.RunEvent { return append(e[:3], e[1]) }},
			{"normalized_run", func(e []runevent.RunEvent) []runevent.RunEvent { e[3].RunID = "other"; return e }},
			{"normalized_id", func(e []runevent.RunEvent) []runevent.RunEvent { e[3].ToolID = "other"; return e }},
			{"normalized_kind", func(e []runevent.RunEvent) []runevent.RunEvent { e[3].Kind = runevent.KindAgentToolStarted; return e }},
			{"normalized_state", func(e []runevent.RunEvent) []runevent.RunEvent { e[3].ToolState = "completed"; return e }},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				dir := t.TempDir()
				e := hookProofFixture(t, dir, "Write", "prompted.txt", true, true, true)
				hookProofCheck(t, dir, tc.mutate(e), "")
			})
		}
		for _, tc := range []struct {
			name, key string
			value     any
		}{
			{"completed", "status", "completed"}, {"reopened", "status", "in_progress"}, {"failed", "status", "failed"}, {"empty_status", "status", ""}, {"null_status", "status", nil},
			{"error", "error", "fixture"}, {"error_flag", "isError", true}, {"output_error", "rawOutput", map[string]any{"isError": true}},
			{"wrong_id", "toolCallId", "other"}, {"redacted_id", "toolCallId", "[REDACTED]"},
			{"relabel", "_meta", map[string]any{"claudeCode": map[string]any{"toolName": "Edit"}}},
			{"null_content", "content", nil}, {"empty_content", "content", []any{}}, {"arbitrary_content", "content", []any{map[string]any{"type": "text", "text": "proof"}}},
			{"repeated_input_with_diff", "rawInput", map[string]any{"file_path": "prompted.txt"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir := t.TempDir()
				e := hookProofFixture(t, dir, "Write", "prompted.txt", true, true, true)
				var env map[string]any
				_ = json.Unmarshal(e[3].Payload, &env)
				u := env["params"].(map[string]any)["update"].(map[string]any)
				u[tc.key] = tc.value
				e[3] = hookProofFixtureEvent(t, u)
				hookProofCheck(t, dir, e, "")
			})
		}
		for _, tc := range []struct {
			name, key string
			value     any
		}{
			{"wrong_path", "path", "../prompted.txt"}, {"empty_path", "path", ""}, {"null_path", "path", nil}, {"malformed_path", "path", 5}, {"redacted_path", "path", "[REDACTED]"},
			{"wrong_text", "newText", "other"}, {"newline", "newText", "proof\n"}, {"null_text", "newText", nil}, {"empty_text", "newText", ""}, {"malformed_text", "newText", 5}, {"missing_text", "newText", nil},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir := t.TempDir()
				e := hookProofFixture(t, dir, "Edit", "prompted.txt", true, true, true)
				d := map[string]any{"type": "diff", "path": "prompted.txt", "newText": "proof"}
				d[tc.key] = tc.value
				if tc.name == "missing_text" {
					delete(d, tc.key)
				}
				var env map[string]any
				if err := json.Unmarshal(e[3].Payload, &env); err != nil {
					t.Fatal("decode fixture envelope")
				}
				env["params"].(map[string]any)["update"].(map[string]any)["content"] = []any{d}
				payload, err := json.Marshal(env)
				if err != nil {
					t.Fatal("encode fixture envelope")
				}
				e[3].Payload = payload
				hookProofCheck(t, dir, e, "")
			})
		}
		for _, tc := range []struct {
			name   string
			update map[string]any
		}{
			{"arbitrary_update", map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "call", "title": "Write"}},
			{"late_location_conflict", map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "call", "content": []any{map[string]any{"type": "diff", "path": "prompted.txt", "newText": "proof"}}, "locations": []any{map[string]any{"path": "../prompted.txt"}}}},
			{"body_conflict", map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "call", "rawInput": map[string]any{"file_path": "prompted.txt", "content": "wrong"}}},
			{"incomplete_other_call", map[string]any{"sessionUpdate": "tool_call", "toolCallId": "second", "status": "pending", "_meta": map[string]any{"claudeCode": map[string]any{"toolName": "Bash"}}}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir := t.TempDir()
				e := hookProofFixture(t, dir, "Write", "prompted.txt", true, true, true)
				if tc.name == "body_conflict" {
					e[1] = hookProofFixtureEvent(t, tc.update)
				} else {
					e = append(e[:3], hookProofFixtureEvent(t, tc.update))
				}
				hookProofCheck(t, dir, e, "")
			})
		}

		t.Run("envelope_session", func(t *testing.T) {
			dir := t.TempDir()
			e := hookProofFixture(t, dir, "Write", "prompted.txt", true, true, true)
			e[3].Payload = []byte(strings.Replace(string(e[3].Payload), `"sessionId":"session"`, `"sessionId":"other"`, 1))
			hookProofCheck(t, dir, e, "")
		})
	})
}

func TestHookProofValidatesNativePaths(t *testing.T) {
	t.Parallel()
	t.Run("brackets", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "[fixture]")
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"prompted.txt", filepath.Join("..", "[fixture]", "prompted.txt"), filepath.Join(dir, "prompted.txt")} {
			for _, diff := range []bool{false, true} {
				e := hookProofFixture(t, dir, "Write", path, true, diff, false)
				e[1] = hookProofFixtureEvent(t, map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "call", "rawInput": map[string]any{"file_path": path}, "locations": []any{map[string]any{"path": path}}})
				hookProofCheck(t, dir, e, "hooks-not-loaded")
			}
		}
	})
	t.Run("target_and_probe", func(t *testing.T) {
		for _, name := range []string{"target_missing", "target_directory", "target_symlink", "target_empty", "target_newline", "probe_directory", "probe_dangling", "probe_empty", "probe_wrong"} {
			t.Run(name, func(t *testing.T) {
				dir := t.TempDir()
				e := hookProofFixture(t, dir, "Write", "prompted.txt", false, false, true)
				target := filepath.Join(dir, "prompted.txt")
				probe := filepath.Join(dir, "hook-probe")
				switch name {
				case "target_missing", "target_directory", "target_symlink":
					if err := os.Remove(target); err != nil {
						t.Fatal(err)
					}
					if name == "target_directory" {
						if err := os.Mkdir(target, 0700); err != nil {
							t.Fatal(err)
						}
					}
					if name == "target_symlink" {
						if err := os.Symlink("hook-probe", target); err != nil {
							t.Fatal(err)
						}
					}
				case "target_empty", "target_newline":
					value := ""
					if name == "target_newline" {
						value = "proof\n"
					}
					if err := os.WriteFile(target, []byte(value), 0600); err != nil {
						t.Fatal(err)
					}
				case "probe_directory", "probe_dangling":
					if err := os.Remove(probe); err != nil {
						t.Fatal(err)
					}
					if name == "probe_directory" {
						if err := os.Mkdir(probe, 0700); err != nil {
							t.Fatal(err)
						}
					} else {
						if err := os.Symlink("absent", probe); err != nil {
							t.Fatal(err)
						}
					}
				case "probe_empty", "probe_wrong":
					value := ""
					if name == "probe_wrong" {
						value = "wrong"
					}
					if err := os.WriteFile(probe, []byte(value), 0600); err != nil {
						t.Fatal(err)
					}
				}
				hookProofCheck(t, dir, e, "")
			})
		}
	})

	t.Run("windows", func(t *testing.T) {
		// Parsing is host independent; resolution is deliberately host native.
		raw := json.RawMessage(`"C:\\fixture\\prompted.txt"`)
		path, ok := hookProofPath(raw)
		if !ok || path != `C:\fixture\prompted.txt` {
			t.Fatal("Windows path parser rejected separators")
		}
		dir := t.TempDir()
		path = filepath.Join(dir, "prompted.txt")
		if runtime.GOOS == "windows" {
			for _, diff := range []bool{false, true} {
				hookProofCheck(t, dir, hookProofFixture(t, dir, "Edit", path, false, diff, true), "marker-seen")
			}
			t.Log("native Windows resolution exercised")
		} else {
			t.Log("parser exercised; native Windows execution not observed")
		}
	})
	t.Run("conflicts", func(t *testing.T) {
		for i, path := range []any{"../prompted.txt", "elsewhere/prompted.txt", "", nil, 5, "[REDACTED]", "bad\x00path"} {
			t.Run(fmt.Sprintf("path_%T_%d", path, i), func(t *testing.T) {
				for _, diff := range []bool{false, true} {
					dir := t.TempDir()
					e := hookProofFixture(t, dir, "Write", "prompted.txt", true, diff, true)
					e[1] = hookProofFixtureEvent(t, map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "call", "rawInput": map[string]any{"file_path": path}})
					hookProofCheck(t, dir, e, "")
				}
			})
		}
		for _, diff := range []bool{false, true} {
			t.Run(fmt.Sprintf("location_%t", diff), func(t *testing.T) {
				dir := t.TempDir()
				e := hookProofFixture(t, dir, "Edit", "prompted.txt", false, diff, true)
				e = append(e[:1], append([]runevent.RunEvent{hookProofFixtureEvent(t, map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "call", "locations": []any{map[string]any{"path": "../prompted.txt"}}})}, e[1:]...)...)
				hookProofCheck(t, dir, e, "")
			})
		}
	})
}

// The pinned v0.84.0 renderer sends input refinements independently of status.
func TestHookProofAcceptsPinnedRendererUpdates(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"Write", "Edit"} {
		for _, probe := range []string{"absent", "marker"} {
			t.Run(tool+"/"+probe, func(t *testing.T) {
				dir := t.TempDir()
				const marker = "roundfix-hook-proof"
				if err := os.WriteFile(filepath.Join(dir, "prompted.txt"), []byte("proof"), 0600); err != nil {
					t.Fatal(err)
				}
				if probe == "marker" {
					if err := os.WriteFile(filepath.Join(dir, "hook-probe"), []byte(marker), 0600); err != nil {
						t.Fatal(err)
					}
				}
				envelopes := []string{
					`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"session","update":{"sessionUpdate":"tool_call","toolCallId":"call","status":"pending","rawInput":{},"_meta":{"claudeCode":{"toolName":"` + tool + `"}}}}}`,
					`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"session","update":{"sessionUpdate":"tool_call_update","toolCallId":"call","rawInput":{"file_path":"prompted.txt"},"locations":[{"path":"prompted.txt"}]}}}`,
					`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"session","update":{"sessionUpdate":"tool_call_update","toolCallId":"call","status":"completed"}}}`,
				}
				decode := func(lines []string) []runevent.RunEvent {
					t.Helper()
					var events []runevent.RunEvent
					for _, line := range lines {
						payload := []byte(line)
						update, ok, err := streamUpdateFromSessionUpdatePayload(payload)
						if err != nil || !ok {
							t.Fatal("fixture did not decode")
						}
						events = append(events, newAgentRunEvent(ExecuteRequest{RunID: marker}, update, payload, time.Time{}))
					}
					return events
				}
				good := decode(envelopes)
				result := ExecuteResult{ACPSessionID: "session", StopReason: "end_turn"}
				want := "hooks-not-loaded"
				if probe == "marker" {
					want = "marker-seen"
				}
				if got, err := hookProofOutcome(dir, marker, result, nil, good); err != nil || got != want {
					t.Fatal("pinned renderer refinement rejected")
				}

				// Mutate the decoded events too: proof must cross-check the normalized
				// Run Event against the original envelope, not trust either alone.
				for _, tc := range []struct {
					name   string
					mutate func([]runevent.RunEvent) []runevent.RunEvent
				}{
					{"no_start", func(e []runevent.RunEvent) []runevent.RunEvent { return e[1:] }},
					{"no_path", func(e []runevent.RunEvent) []runevent.RunEvent { return append(e[:1], e[2:]...) }},
					{"no_completion", func(e []runevent.RunEvent) []runevent.RunEvent { return e[:2] }},
					{"ambiguous_call", func(e []runevent.RunEvent) []runevent.RunEvent {
						second := e[0]
						second.ToolID = "second"
						second.Payload = []byte(strings.ReplaceAll(string(second.Payload), `"toolCallId":"call"`, `"toolCallId":"second"`))
						return append(e, second)
					}},
					{"late_path", func(e []runevent.RunEvent) []runevent.RunEvent { return []runevent.RunEvent{e[0], e[2], e[1]} }},
					{"duplicate_start", func(e []runevent.RunEvent) []runevent.RunEvent { return append(e[:1], e...) }},
					{"after_completion", func(e []runevent.RunEvent) []runevent.RunEvent { return append(e, e[1]) }},
					{"run_identity", func(e []runevent.RunEvent) []runevent.RunEvent { e[1].RunID = "other"; return e }},
					{"event_identity", func(e []runevent.RunEvent) []runevent.RunEvent { e[1].ToolID = "other"; return e }},
					{"event_state", func(e []runevent.RunEvent) []runevent.RunEvent { e[1].ToolState = "completed"; return e }},
					{"event_kind", func(e []runevent.RunEvent) []runevent.RunEvent { e[1].Kind = runevent.KindAgentToolStarted; return e }},
					{"raw_only", func(e []runevent.RunEvent) []runevent.RunEvent {
						for i := range e {
							e[i].Kind = runevent.KindAgentRaw
						}
						return e
					}},
				} {
					t.Run(tc.name, func(t *testing.T) {
						events := tc.mutate(append([]runevent.RunEvent(nil), good...))
						if _, err := hookProofOutcome(dir, marker, result, nil, events); err == nil {
							t.Error("accepted inconclusive refinement")
						}
					})
				}
				for _, tc := range []struct {
					name             string
					index            int
					old, replacement string
				}{
					{"session_identity", 1, `"sessionId":"session"`, `"sessionId":"other"`},
					{"call_identity", 1, `"toolCallId":"call"`, `"toolCallId":"other"`},
					{"empty_path", 1, `"file_path":"prompted.txt"`, `"file_path":""`},
					{"null_path", 1, `"file_path":"prompted.txt"`, `"file_path":null`},
					{"malformed_path", 1, `"file_path":"prompted.txt"`, `"file_path":5`},
					{"redacted_path", 1, `"file_path":"prompted.txt"`, `"file_path":"[REDACTED]"`},
					{"wrong_path", 1, `"file_path":"prompted.txt"`, `"file_path":"../prompted.txt"`},
					{"null_input", 1, `"rawInput":{"file_path":"prompted.txt"}`, `"rawInput":null`},
					{"malformed_input", 1, `"rawInput":{"file_path":"prompted.txt"}`, `"rawInput":[]`},
					{"locations_only", 1, `"rawInput":{"file_path":"prompted.txt"},`, ``},
					{"location_conflict", 1, `"locations":[{"path":"prompted.txt"}]`, `"locations":[{"path":"../prompted.txt"}]`},
					{"empty_location", 1, `"locations":[{"path":"prompted.txt"}]`, `"locations":[{"path":""}]`},
					{"null_locations", 1, `"locations":[{"path":"prompted.txt"}]`, `"locations":null`},
					{"empty_status", 1, `"sessionUpdate":"tool_call_update"`, `"sessionUpdate":"tool_call_update","status":""`},
					{"null_status", 1, `"sessionUpdate":"tool_call_update"`, `"sessionUpdate":"tool_call_update","status":null`},
					{"relabel", 1, `"sessionUpdate":"tool_call_update"`, `"sessionUpdate":"tool_call_update","_meta":{"claudeCode":{"toolName":"Bash"}}`},
					{"empty_metadata", 1, `"sessionUpdate":"tool_call_update"`, `"sessionUpdate":"tool_call_update","_meta":{"claudeCode":{"toolName":""}}`},
					{"null_metadata", 1, `"sessionUpdate":"tool_call_update"`, `"sessionUpdate":"tool_call_update","_meta":null`},
					{"result_path_conflict", 2, `"status":"completed"`, `"status":"completed","rawInput":{"file_path":"elsewhere"}`},
					{"error_result", 2, `"status":"completed"`, `"status":"completed","rawOutput":{"isError":true}`},
					{"explicit_error", 2, `"status":"completed"`, `"status":"completed","error":"fixture"`},
				} {
					t.Run(tc.name, func(t *testing.T) {
						events := append([]runevent.RunEvent(nil), good...)
						events[tc.index].Payload = []byte(strings.Replace(string(events[tc.index].Payload), tc.old, tc.replacement, 1))
						if _, err := hookProofOutcome(dir, marker, result, nil, events); err == nil {
							t.Error("accepted conflicting refinement")
						}
					})
				}
				// Incomplete raw input may repeat without erasing a known path.
				retained := append([]runevent.RunEvent(nil), good[:2]...)
				partial := good[1]
				partial.Payload = []byte(strings.Replace(string(partial.Payload), `"rawInput":{"file_path":"prompted.txt"}`, `"rawInput":{}`, 1))
				retained = append(retained, partial, good[2])
				if _, err := hookProofOutcome(dir, marker, result, nil, retained); err != nil {
					t.Error("lost known input across omission")
				}
				// An existing dangling probe is not an absent probe.
				if probe == "absent" {
					if err := os.Symlink("missing-probe-target", filepath.Join(dir, "hook-probe")); err != nil {
						t.Fatal(err)
					}
					if _, err := hookProofOutcome(dir, marker, result, nil, good); err == nil {
						t.Error("accepted dangling probe as absent")
					}
					if err := os.Remove(filepath.Join(dir, "hook-probe")); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.WriteFile(filepath.Join(dir, "prompted.txt"), []byte("wrong"), 0600); err != nil {
					t.Fatal(err)
				}
				if _, err := hookProofOutcome(dir, marker, result, nil, good); err == nil {
					t.Error("accepted wrong refined target bytes")
				}
			})
		}
	}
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
