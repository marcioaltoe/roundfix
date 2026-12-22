package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"roundfix/internal/rounds"
	"roundfix/internal/runevent"
)

const fakeCodexScenario = "ROUNDFIX_FAKE_CODEX_SCENARIO"

func fakeSessionEffort(path string) string {
	content, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		var args []string
		if json.Unmarshal([]byte(lines[i]), &args) == nil && fakeACPXCommandKey(args) == "set reasoning_effort" {
			return args[len(args)-3]
		}
	}
	return "medium"
}

func codexStableStream(id string) string {
	return `{"jsonrpc":"2.0","id":10,"method":"session/resume","params":{"sessionId":"` + id + `"}}` + "\n" +
		`{"jsonrpc":"2.0","id":10,"result":{}}` + "\n" +
		`{"jsonrpc":"2.0","id":11,"method":"session/prompt","params":{"sessionId":"` + id + `"}}` + "\n" +
		`{"jsonrpc":"2.0","id":11,"result":{"stopReason":"end_turn"}}` + "\n"
}

func codexTestOptions(model, effort string) []any {
	return []any{
		map[string]any{"id": "model", "category": "model", "type": "select", "currentValue": model, "options": []any{map[string]string{"value": "gpt-6.1-sol"}, map[string]string{"value": "gpt-6.2-sol"}}},
		map[string]any{"id": "reasoning_effort", "type": "select", "currentValue": effort, "options": []any{map[string]string{"value": "low"}, map[string]string{"value": "high"}}},
	}
}

// fakeCodexScenarioOutput replays the measured command and JSON-RPC boundary.
// State is derived from the process harness invocation journal, never host config.
func fakeCodexScenarioOutput(args []string, path string) string {
	scenario := os.Getenv(fakeCodexScenario)
	if scenario == "" {
		return ""
	}
	parts := strings.Split(scenario, ",")
	effort, mode := parts[0], parts[1]
	initial := "low"
	if effort == "low" {
		initial = "high"
	}
	content, _ := os.ReadFile(path)
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(content)), "\n") {
		var call []string
		if json.Unmarshal([]byte(line), &call) == nil {
			calls = append(calls, call)
		}
	}
	sets, prompts, shows := 0, 0, 0
	for _, call := range calls {
		switch fakeACPXCommandKey(call) {
		case "set reasoning_effort":
			sets++
		case "prompt":
			prompts++
		case "sessions show":
			shows++
		}
	}
	marshal := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	command := fakeACPXCommandKey(args)
	id := "setup-effort"
	record := "measured-record"
	if command == "sessions show" {
		observed := effort
		if sets == 0 {
			observed = initial
			id = "setup-new"
		}
		if strings.HasPrefix(mode, "stable") || mode == "repair" {
			id = "setup-effort"
		} else if prompts > 0 {
			id = "replacement"
		}
		if shows >= 2 && prompts == 0 && (mode == "repair" || mode == "repair-drift") {
			id = "drift"
			observed = initial
			if sets >= 2 {
				id = "setup-effort"
				observed = effort
				if mode == "repair-drift" {
					id = "further-drift"
				}
			}
		}
		if mode == "selection-drift" && shows == 2 {
			observed = initial
		}
		if mode == "stable-pair-repair" && shows >= 4 && prompts == 1 && sets == 1 {
			observed = initial
		}
		if mode == "stable-final-record-change" && prompts == 2 {
			record = "changed-record"
		}
		if mode == "record-change" && shows >= 2 {
			record = "changed-record"
		}
		if mode == "missing-id" && shows >= 2 {
			id = ""
		}
		if (mode == "final-mismatch" || mode == "stable-large-mismatch") && prompts > 0 {
			observed = initial
		}
		response := marshal(map[string]any{"schema": "acpx.session.v1", "acpxRecordId": record, "acpSessionId": id, "acpx": map[string]any{"current_model_id": "gpt-6.1-sol", "desired_config_options": map[string]string{"reasoning_effort": effort}, "config_options": codexTestOptions("gpt-6.1-sol", observed)}})
		if strings.HasPrefix(mode, "stable-large") && prompts > 0 {
			// Synthetic full-record envelope from docs/references/acpx-named-session-json.md.
			history := `[{"role":"assistant","content":"` + strings.Repeat("synthetic history ", maxCapabilityResponseBytes/16+1) + `"}]`
			response = strings.TrimSuffix(response, "}") + `,"messages":` + history + `}`
			if err := os.WriteFile(path+".response-size", []byte(fmt.Sprintf("%d %d", len(response), len(history))), 0o600); err != nil {
				panic(err)
			}
			switch mode {
			case "stable-large-malformed":
				response = strings.TrimSuffix(response, "]}") + `,]}`
			case "stable-large-trailing":
				response += `{}`
			case "stable-large-metadata":
				response = strings.TrimSuffix(response, "}") + `,"extra":"` + strings.Repeat("x", maxCapabilityResponseBytes) + `"}`
			}
		}
		return response
	}
	if command == "set model" {
		return marshal(map[string]any{"action": "model_set", "modelId": "gpt-6.1-sol", "acpxRecordId": record, "acpxSessionId": "setup-model"})
	}
	if command == "set reasoning_effort" {
		if mode == "changed-set-record" {
			record = "changed-record"
		}
		if mode == "missing-set-id" {
			id = ""
		}
		options := codexTestOptions("gpt-6.1-sol", effort)
		if mode == "split-pair" {
			options = options[1:]
		}
		return marshal(map[string]any{"action": "config_set", "configId": "reasoning_effort", "value": effort, "acpxRecordId": record, "acpxSessionId": id, "configOptions": options})
	}
	if command != "prompt" {
		return ""
	}
	if strings.HasPrefix(mode, "stable") || mode == "repair" {
		return codexStableStream("setup-effort")
	}
	var lines []string
	rpc := func(id int, method string, params any, result any, failed bool) {
		v := map[string]any{"jsonrpc": "2.0", "id": id}
		if method != "" {
			v["method"] = method
			v["params"] = params
		} else if failed {
			v["error"] = map[string]any{"code": -1, "message": "no rollout found"}
		} else {
			v["result"] = result
		}
		lines = append(lines, marshal(v))
	}
	// Earlier unrelated state must never select the prompted ACP identity.
	lines = append(lines, marshal(map[string]any{"method": "session/update", "params": map[string]any{"sessionId": "stale", "update": map[string]any{"sessionUpdate": "config_option_update", "configOptions": codexTestOptions("gpt-6.1-sol", effort)}}}))
	rpc(1, "session/resume", map[string]string{"sessionId": "setup-effort"}, nil, false)
	rpc(1, "", nil, nil, true)
	rpc(2, "session/new", map[string]any{}, nil, false)
	replacementOptions := func(model, effort string) []any {
		options := codexTestOptions(model, effort)
		if mode == "silent-skip" {
			options[1].(map[string]any)["options"] = []any{map[string]string{"value": initial}}
		}
		return options
	}
	rpc(2, "", nil, map[string]any{"sessionId": "replacement", "configOptions": replacementOptions("gpt-6.2-sol", initial)}, false)
	rpc(3, "session/set_config_option", map[string]string{"sessionId": "replacement", "configId": "model", "value": "gpt-6.1-sol"}, nil, false)
	model := "gpt-6.1-sol"
	if mode == "wrong-model" {
		model = "gpt-6.2-sol"
	}
	rpc(3, "", nil, map[string]any{"configOptions": replacementOptions(model, initial)}, false)
	// acpx's --model branch suppresses replay of saved reasoning_effort.
	if !containsArg(args, "--model") && mode != "silent-skip" && mode != "mismatch-nonzero" && mode != "readonly-mismatch" {
		target := "replacement"
		if mode == "unrelated-id" {
			target = "other"
		}
		rpc(4, "session/set_config_option", map[string]string{"sessionId": target, "configId": "reasoning_effort", "value": effort}, nil, false)
		if mode != "missing-response" {
			rpc(4, "", nil, map[string]any{"configOptions": codexTestOptions(model, effort)}, mode == "rejected" || mode == "stale-after-rejection")
		}
	}
	if mode == "stale-after-rejection" {
		lines = append(lines, marshal(map[string]any{"method": "session/update", "params": map[string]any{"sessionId": "replacement", "update": map[string]any{"sessionUpdate": "config_option_update", "configOptions": codexTestOptions("gpt-6.1-sol", effort)}}}))
	}
	if mode != "no-prompt" {
		rpc(5, "session/prompt", map[string]string{"sessionId": "replacement"}, nil, false)
	}
	if mode == "ambiguous" {
		rpc(6, "session/prompt", map[string]string{"sessionId": "replacement"}, nil, false)
	}
	lines = append(lines, marshal(map[string]any{"method": "session/update", "params": map[string]any{"sessionId": "replacement", "update": map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]string{"type": "text", "text": "work survives"}}}}))
	lines = append(lines, marshal(map[string]any{"method": "session/update", "params": map[string]any{"sessionId": "replacement", "update": map[string]any{"sessionUpdate": "tool_call", "toolCallId": "tool", "title": "inspect", "kind": "read", "status": "completed", "rawOutput": map[string]string{"content": "sentinel-tool-content"}}}}))
	rpc(5, "", nil, map[string]any{"stopReason": "end_turn", "usage": map[string]int{"totalTokens": 42, "inputTokens": 30, "outputTokens": 12}}, false)
	return strings.Join(lines, "\n") + "\n"
}

func TestCodexPromptSelection(t *testing.T) {

	t.Run("argument scope", func(t *testing.T) {
		for _, mode := range []string{"empty effort", "unprepared", "inert", "other runtime", "disposable"} {
			t.Run(mode, func(t *testing.T) {
				h := newFakeACPXHarness(t)
				runtime := RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: "high"}
				req := ExecuteRequest{Runtime: runtime, Session: SessionRef{Name: "scope-session"}, GitRoot: h.gitRoot, Access: SessionAccessReadWrite, Prompt: "prompt"}
				var err error
				switch mode {
				case "disposable":
					h.setEnv(fakeACPXStdoutCall, mustJSONForTest(t, map[string]string{"sessions show": sessionCapabilitySnapshotFixture(t, runtime.Model, []string{runtime.Model}, "reasoning_effort", "low", []string{"low", "high"})}))
					_, err = h.runner.ProveExactSelection(context.Background(), ProbeRequest{Runtime: runtime, WorkDir: h.gitRoot})
				case "unprepared", "inert":
					_, err = h.runner.RunPrompt(context.Background(), ACPXPromptRequest{ExecuteRequest: req, Session: req.Session.Name, Inert: mode == "inert"}, runevent.Discard)
				case "empty effort":
					req.Runtime.ReasoningEffort = ""
					h.setEnv(fakeACPXStdoutCall, mustJSONForTest(t, map[string]string{"sessions show": sessionCapabilitySnapshotFixture(t, runtime.Model, []string{runtime.Model}, "", "", nil)}))
					_, err = h.runner.Run(context.Background(), req, runevent.Discard)
				case "other runtime":
					req.Runtime = RuntimeSpec{ID: "claude", Protocol: ProtocolACP, Model: "opus-test", ReasoningEffort: "high"}
					_, err = h.runner.Run(context.Background(), req, runevent.Discard)
				}
				if err != nil {
					t.Fatal(err)
				}
				prompts := 0
				for _, args := range readJSONInvocations(t, h.invocationsPath) {
					if fakeACPXCommandKey(args) == "prompt" {
						prompts++
						if invocationValue(args, "--model") != req.Runtime.Model {
							t.Fatalf("lost model argument: %v", args)
						}
					}
				}
				if mode == "disposable" && prompts != 0 || mode != "disposable" && prompts != 1 {
					t.Fatalf("prompts=%d", prompts)
				}
			})
		}
	})
	t.Run("measured explicit model suppresses effort replay", func(t *testing.T) {
		h := newFakeACPXHarness(t)
		h.setEnv(fakeCodexScenario, "high,replacement")
		runtime := RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: "high"}
		req := ExecuteRequest{Runtime: runtime, Session: SessionRef{Name: "measurement-control"}, GitRoot: h.gitRoot, Access: SessionAccessReadWrite, Prompt: "prompt"}
		if err := h.runner.PrepareSession(context.Background(), req, runevent.Discard); err != nil {
			t.Fatal(err)
		}
		unprepared := &ACPXRunner{Command: h.runner.Command, Environment: h.runner.Environment, codexSpawn: codexSpawnDependencies{goos: "linux"}}
		result, err := unprepared.RunPrompt(context.Background(), ACPXPromptRequest{ExecuteRequest: req, Session: req.Session.Name}, runevent.Discard)
		// The unprepared path retains its existing contract, including --model.
		// Its raw stream exposes the measured loss of replay, independently of the guard.
		if err == nil {
			t.Fatal("failed resume must retain the unprepared error contract")
		}
		if strings.Contains(result.Output, `"configId":"reasoning_effort"`) || !strings.Contains(result.Output, `"currentValue":"low"`) {
			t.Fatal("explicit model did not reproduce skipped effort replay")
		}
		calls := readJSONInvocations(t, h.invocationsPath)
		args := calls[len(calls)-1]
		if fakeACPXCommandKey(args) != "prompt" || invocationValue(args, "--model") != runtime.Model {
			t.Fatal(args)
		}
	})
	for _, custom := range []bool{false, true} {
		for _, effort := range []string{"high", "low"} {
			for _, mode := range []string{"replacement", "stable", "repair", "repair-drift", "split-pair", "record-change", "missing-id", "silent-skip", "wrong-model", "missing-response", "unrelated-id", "ambiguous", "rejected", "final-mismatch", "nonzero", "stale-after-rejection", "changed-set-record", "missing-set-id", "selection-drift", "no-prompt", "mismatch-nonzero", "readonly-mismatch", "readonly"} {
				name := mode + "/" + effort
				if custom {
					name += "/custom"
				}
				t.Run(name, func(t *testing.T) {
					h := newFakeACPXHarness(t)
					h.setEnv(fakeCodexScenario, effort+","+mode)
					runtime := RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: effort}
					if custom {
						runtime.ID = "codex-custom"
						runtime.Protocol = ProtocolStdio
						runtime.Command = h.adapterDir + "/codex-acp"
					}
					if mode == "readonly" || mode == "readonly-mismatch" {
						h.setEnv(fakeACPXExitBy, mustJSONForTest(t, map[string]int{"prompt": 5}))
					}
					if mode == "nonzero" || mode == "mismatch-nonzero" {
						h.setEnv(fakeACPXExitBy, mustJSONForTest(t, map[string]int{"prompt": 1}))
					}
					sink := newCaptureSink("")
					var result ExecuteResult
					var err error
					if mode == "readonly" || mode == "readonly-mismatch" {
						result, err = h.runner.Run(context.Background(), ExecuteRequest{Runtime: runtime, Session: SessionRef{Name: "roundfix-selection"}, GitRoot: h.gitRoot, Access: SessionAccessReadOnly, Prompt: "prompt", RunID: "run-acpx", Batch: rounds.Batch{Number: 7}}, sink)
					} else {
						result, err = h.runWithSink(context.Background(), runtime, "roundfix-selection", sink)
					}
					success := mode == "replacement" || mode == "stable" || mode == "repair" || mode == "nonzero" || mode == "readonly" || mode == "selection-drift"
					if (err == nil) != success {
						t.Fatalf("success=%v result=%+v error=%v", success, result, err)
					}
					if err != nil && strings.Contains(err.Error(), "sentinel-tool-content") {
						t.Fatalf("raw content in error: %v", err)
					}
					invocations := readJSONInvocations(t, h.invocationsPath)
					if success {
						keys := []string{}
						for _, args := range invocations {
							keys = append(keys, fakeACPXCommandKey(args))
						}
						wantKeys := []string{"sessions ensure", "sessions show", "set model", "set reasoning_effort", "sessions show"}
						if mode == "repair" || mode == "selection-drift" {
							wantKeys = append(wantKeys, "set model", "set reasoning_effort", "sessions show")
						}
						wantKeys = append(wantKeys, "prompt", "sessions show")
						if strings.Join(keys, "|") != strings.Join(wantKeys, "|") {
							t.Fatalf("control order=%v want=%v", keys, wantKeys)
						}
					}
					count := 0
					for _, args := range invocations {
						if fakeACPXCommandKey(args) == "prompt" {
							count++
							if containsArg(args, "--model") {
								t.Fatalf("prompt carries model: %v", args)
							}
							wantArgs := []string{"--cwd", h.gitRoot, "--format", "json", "--json-strict"}
							if mode == "readonly" || mode == "readonly-mismatch" {
								wantArgs = append(wantArgs, "--approve-reads", "--non-interactive-permissions", "deny")
							} else {
								wantArgs = append(wantArgs, "--approve-all")
							}
							if custom {
								wantArgs = append(wantArgs, "--agent", runtime.Command)
							} else {
								wantArgs = append(wantArgs, "codex")
							}
							wantArgs = append(wantArgs, "prompt", "-s", "roundfix-selection", "-f", "-")
							if !reflect.DeepEqual(args, wantArgs) {
								t.Fatalf("prompt args=%v want=%v", args, wantArgs)
							}
						}
					}
					preFailure := mode == "repair-drift" || mode == "split-pair" || mode == "record-change" || mode == "missing-id" || mode == "changed-set-record" || mode == "missing-set-id"
					want := 1
					if preFailure {
						want = 0
					}
					if count != want {
						t.Fatalf("prompts=%d want=%d calls=%v", count, want, invocations)
					}
					receipts := 0
					for _, event := range sink.Events() {
						if event.Kind == runevent.KindAgentSelectionReceipt {
							receipts++
							if !strings.Contains(string(event.Payload), `"reasoning_effort":"`+effort+`"`) {
								t.Fatal(string(event.Payload))
							}
						}
					}
					if mode == "readonly" && !result.PermissionRefused {
						t.Fatal("missing read-only refusal result")
					}
					if success && receipts != 1 || !success && receipts != 0 {
						t.Fatalf("receipts=%d", receipts)
					}
					if count > 0 && !success {
						var selection *SelectionFailureError
						var batch *BatchFailureError
						if errors.As(err, &selection) || errors.As(err, &batch) {
							t.Fatalf("submitted work became retry eligible: %T %v", err, err)
						}
						if result.Usage.TotalTokens != 42 {
							t.Fatalf("lost usage: %+v", result.Usage)
						}
					}
					if count > 0 && !success && !strings.Contains(result.Output, "work survives") {
						t.Fatal("lost work output")
					}
					if success {
						expected := "replacement"
						if mode == "stable" || mode == "repair" {
							expected = "setup-effort"
						}
						if result.ACPSessionID != expected {
							t.Fatalf("session=%s", result.ACPSessionID)
						}
						if mode == "stable" {
							if _, err := h.runWithSink(context.Background(), runtime, "roundfix-selection", sink); err != nil {
								t.Fatal(err)
							}
							count := 0
							for _, event := range sink.Events() {
								if event.Kind == runevent.KindAgentSelectionReceipt {
									count++
								}
							}
							if count != 2 {
								t.Fatalf("second turn receipts=%d", count)
							}
						}
					}
				})
			}
		}
	}
}

func TestCodexPromptSelectionCorrelatesPermissionReplies(t *testing.T) {
	t.Parallel()
	// ACPX 0.26.0 emits both directions, and Codex can use the prompt ID
	// for a request of its own. Replaying the collision needs no provider.
	const session = "setup-effort"
	const prompt = `{"id":4,"method":"session/prompt","params":{"sessionId":"setup-effort"}}` + "\n"
	const completion = `{"id":4,"result":{"stopReason":"end_turn","usage":{"totalTokens":42,"inputTokens":30,"outputTokens":12}}}` + "\n"
	const permission = `{"id":4,"method":"session/request_permission","params":{"sessionId":"setup-effort","toolCall":{"toolCallId":"test-tool"},"options":[{"optionId":"allow","name":"Allow","kind":"allow_once"}]}}` + "\n"
	const permissionWithoutOptions = `{"id":4,"method":"session/request_permission","params":{"sessionId":"setup-effort","toolCall":{"toolCallId":"test-tool"}}}` + "\n"
	const selected = `{"id":4,"result":{"outcome":{"outcome":"selected","optionId":"allow"}}}` + "\n"
	const cancelled = `{"id":4,"result":{"outcome":{"outcome":"cancelled"}}}` + "\n"
	const work = `{"method":"session/update","params":{"sessionId":"setup-effort","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"retained work"}}}}` + "\n"
	prefix, _, _ := strings.Cut(codexStableStream(session), `{"jsonrpc":"2.0","id":11,"method":"session/prompt"`)
	opaqueOption := `" ` + strings.Repeat("any option ID ", 6) + `"`
	permissionWithOpaqueOption := strings.Replace(permission, `"allow"`, opaqueOption, 1)
	selectedOpaqueOption := strings.Replace(selected, `"allow"`, opaqueOption, 1)
	for _, tc := range []struct {
		name      string
		reply     string
		success   bool
		promptErr string
	}{
		{name: "selected", reply: permission + selected + completion, success: true},
		{name: "selected opaque option ID", reply: permissionWithOpaqueOption + selectedOpaqueOption + completion, success: true},
		{name: "cancelled", reply: permission + cancelled + completion, success: true},
		{name: "without a permission request", reply: selected + completion},
		{name: "different session", reply: strings.Replace(permission, session, "another-session", 1) + selected + completion},
		{name: "missing tool call", reply: strings.Replace(permission, `"toolCall":{"toolCallId":"test-tool"},`, "", 1) + selected + completion},
		{name: "missing options", reply: permissionWithoutOptions + cancelled + completion},
		{name: "selected option not offered", reply: permission + strings.Replace(selected, `"allow"`, `"unoffered"`, 1) + completion},
		{name: "invalid option kind", reply: strings.Replace(permission, `"allow_once"`, `"unsupported_kind"`, 1) + selected + completion},
		{name: "null option kind", reply: strings.Replace(permission, `"kind":"allow_once"`, `"kind":"allow_once","kind":null`, 1) + selected + completion},
		{name: "malformed permission reply", reply: permission + strings.Replace(selected, `"optionId":"allow"`, `"optionId":null`, 1) + completion},
		{name: "second permission-shaped response", reply: permission + selected + selected + completion},
		{name: "without a prompt completion", reply: permission + selected},
		{name: "unanswered permission request", reply: permission + completion},
		{name: "mixed permission and prompt result", reply: permission + strings.Replace(selected, `"result":{`, `"result":{"stopReason":"end_turn",`, 1)},
		{name: "genuine prompt error", reply: permission + selected + `{"id":4,"error":{"code":-1,"message":"original prompt diagnostic"}}` + "\n", promptErr: "original prompt diagnostic"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newFakeACPXHarness(t)
			h.setEnv(fakeCodexScenario, "high,stable")
			h.setEnv(fakeACPXStdoutBy, mustJSONForTest(t, map[string]string{"prompt": prefix + prompt + work + tc.reply}))
			runtime := RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: "high"}
			req := ExecuteRequest{Runtime: runtime, Session: SessionRef{Name: "permission-collision"}, GitRoot: h.gitRoot, Access: SessionAccessReadWrite, Prompt: "one work prompt"}
			sink := newCaptureSink("")
			result, err := h.runner.Run(context.Background(), req, sink)
			if (err == nil) != tc.success {
				t.Fatalf("success=%v error=%v", tc.success, err)
			}
			if tc.success && (result.ACPSessionID != session || result.Usage.TotalTokens != 42 || !strings.Contains(result.Output, "retained work")) {
				t.Errorf("lost prompt identity, usage, or work: %+v", result)
			}
			if tc.promptErr != "" {
				var failure *BatchFailureError
				if !errors.As(err, &failure) || !strings.Contains(err.Error(), tc.promptErr) {
					t.Errorf("lost prompt error: %v", err)
				}
			}
			assertCodexThirdRecoverySubmission(t, h, sink, req.Prompt, tc.success)
		})
	}
}

func TestCodexSelectionProvesSecondPromptOnLiveSession(t *testing.T) {
	t.Parallel()
	const session = "setup-effort"
	const model = "gpt-6.1-sol"
	const cold = `{"id":1,"method":"session/resume","params":{"sessionId":"setup-effort"}}` + "\n"
	const failedResume = cold + `{"id":1,"error":{"code":-1,"message":"resume failed"}}` + "\n"
	const replacedSession = `{"id":1,"method":"session/new","params":{}}` + "\n" +
		`{"id":1,"result":{"sessionId":"setup-effort"}}` + "\n"
	const config = `{"id":2,"method":"session/set_config_option","params":{"sessionId":"setup-effort","configId":"reasoning_effort","value":"high"}}` + "\n"
	configAck := `{"id":2,"result":{"configOptions":` + mustJSONForTest(t, codexTestOptions(model, "high")) + `}}` + "\n"
	for _, tc := range []struct {
		name          string
		access        SessionAccess
		effort        string
		promptID      int
		promptSession string
		prior         string
		during        string
		modelDrift    string
		effortDrift   string
		mode          string
		want          bool
	}{
		{name: "review round two", access: SessionAccessReadOnly, effort: "low", promptID: 8, promptSession: session, want: true},
		{name: "verification feedback", access: SessionAccessReadWrite, effort: "high", promptID: 5, promptSession: session, want: true},
		{name: "pair repaired on same thread", access: SessionAccessReadWrite, effort: "high", promptID: 5, promptSession: session, mode: "stable-pair-repair", want: true},
		{name: "pair confirmed in stream", access: SessionAccessReadWrite, effort: "high", promptID: 5, promptSession: session, prior: config + configAck, want: true},
		{name: "incomplete pair in stream", access: SessionAccessReadWrite, effort: "high", promptID: 5, promptSession: session, prior: config + `{"id":2,"result":{}}` + "\n"},
		{name: "final record diverges", access: SessionAccessReadWrite, effort: "high", promptID: 5, promptSession: session, mode: "stable-final-record-change"},
		{name: "different thread", access: SessionAccessReadWrite, effort: "high", promptID: 5, promptSession: "other-thread"},
		{name: "model drift", access: SessionAccessReadWrite, effort: "high", promptID: 5, promptSession: session, modelDrift: "gpt-6.2-sol", effortDrift: "high"},
		{name: "effort drift", access: SessionAccessReadWrite, effort: "high", promptID: 5, promptSession: session, modelDrift: model, effortDrift: "low"},
		{name: "failed resume", access: SessionAccessReadWrite, effort: "high", promptID: 5, promptSession: session, prior: failedResume},
		{name: "resume pending at completion", access: SessionAccessReadWrite, effort: "high", promptID: 5, promptSession: session, during: cold},
		{name: "reused identity after new", access: SessionAccessReadWrite, effort: "high", promptID: 5, promptSession: session, prior: replacedSession},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newFakeACPXHarness(t)
			mode := tc.mode
			if mode == "" {
				mode = "stable"
			}
			h.setEnv(fakeCodexScenario, tc.effort+","+mode)
			ctx := context.Background()
			req := ExecuteRequest{
				Runtime: RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: model, ReasoningEffort: tc.effort},
				Session: SessionRef{Name: "live-codex"}, GitRoot: h.gitRoot, Access: tc.access, Prompt: "first turn",
			}
			if first, err := h.runner.Run(ctx, req, newCaptureSink("")); err != nil || first.ACPSessionID != session {
				t.Fatalf("first turn: session=%q error=%v", first.ACPSessionID, err)
			}
			// A new review invocation prepares the named session again, while
			// Verification Feedback reuses the prepared runner. ACPX stays alive.
			if tc.access == SessionAccessReadOnly {
				h.runner.clearSessionState(req.Session.Name)
				if err := h.runner.PrepareSession(ctx, req, newCaptureSink("")); err != nil {
					t.Fatalf("prepare second review: %v", err)
				}
			}
			request := fmt.Sprintf(`{"id":%d,"method":"session/prompt","params":{"sessionId":%q}}`+"\n", tc.promptID, tc.promptSession)
			update := ""
			if tc.modelDrift != "" {
				update = acpxUpdateLine(`{"sessionId":"setup-effort","update":{"sessionUpdate":"config_option_update","configOptions":` +
					mustJSONForTest(t, codexTestOptions(tc.modelDrift, tc.effortDrift)) + `}}`)
			}
			done := fmt.Sprintf(`{"id":%d,"result":{"stopReason":"end_turn","usage":{"totalTokens":42,"inputTokens":30,"outputTokens":12}}}`+"\n", tc.promptID)
			h.setEnv(fakeACPXStdoutBy, mustJSONForTest(t, map[string]string{"prompt": tc.prior + request + tc.during + update + done}))
			req.Prompt = "second turn"
			sink := newCaptureSink("")
			result, err := h.runner.RunPrepared(ctx, req, sink)
			if (err == nil) != tc.want {
				t.Fatalf("second turn: success=%v error=%v", tc.want, err)
			}
			if tc.want && (result.ACPSessionID != session || result.Usage.TotalTokens != 42) {
				t.Fatalf("second turn lost its session or usage: %+v", result)
			}
			if submitted := readJSONStrings(t, h.promptsPath); !reflect.DeepEqual(submitted, []string{"first turn", "second turn"}) {
				t.Fatalf("submitted prompts=%q", submitted)
			}
			receipts := 0
			for _, event := range sink.Events() {
				if event.Kind == runevent.KindAgentSelectionReceipt {
					receipts++
					if !strings.Contains(string(event.Payload), `"reasoning_effort":"`+tc.effort+`"`) {
						t.Fatalf("unexpected receipt: %s", event.Payload)
					}
				}
			}
			if tc.want && receipts != 1 || !tc.want && receipts != 0 {
				t.Fatalf("selection receipts on second turn=%d", receipts)
			}
		})
	}
}

// These traces are standalone protocol fixtures; no historical checkout is needed.
func codexCorrectionTraces(t *testing.T) map[string]string {
	t.Helper()
	pair := mustJSONForTest(t, codexTestOptions("gpt-6.1-sol", "high"))
	resume := `{"id":1,"method":"session/resume","params":{"sessionId":"setup-effort"}}` + "\n" + `{"id":1,"result":{}}` + "\n"
	newSession := `{"id":2,"method":"session/new","params":{}}` + "\n" + `{"id":2,"result":{"sessionId":"replacement"}}` + "\n"
	optionRequest := `{"id":3,"method":"session/set_config_option","params":{"sessionId":"replacement","configId":"reasoning_effort","value":"high"}}` + "\n"
	optionReply := `{"id":3,"result":{"configOptions":` + pair + `}}` + "\n"
	prompt := `{"id":4,"method":"session/prompt","params":{"sessionId":"replacement"}}` + "\n"
	result := `{"id":4,"result":{"stopReason":"end_turn","usage":{"totalTokens":42,"inputTokens":30,"outputTokens":12}}}` + "\n"
	work := acpxUpdateLine(`{"sessionId":"replacement","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"retained work"}}}`)
	good := resume + newSession + optionRequest + optionReply + prompt + work + result
	return map[string]string{
		"fresh":                  good,
		"malformed-new":          strings.Replace(good, `"method":"session/new","params":{}`, `"method":"session/new","params":{"cwd":42}`, 1),
		"null-resume":            strings.Replace(codexStableStream("setup-effort"), `"result":{}`, `"result":null`, 1),
		"malformed-reply":        strings.Replace(good, `"id":3,"result":{"configOptions":`, `"id":3,"result":{"sessionId":42,"configOptions":`, 1),
		"provider":               strings.Replace(good, prompt, prompt+strings.ReplaceAll(providerSystemStatus, "fake-thread-0268", "replacement"), 1),
		"error-then-result":      strings.Replace(good, result, `{"id":4,"error":{"code":-1,"message":"correlated prompt diagnostic"}}`+"\n"+result, 1),
		"stable":                 codexStableStream("setup-effort"),
		"load":                   strings.ReplaceAll(codexStableStream("setup-effort"), "session/resume", "session/load"),
		"unknown":                optionRequest + optionReply + prompt + work + result,
		"before-establishment":   optionRequest + newSession + optionReply + prompt + work + result,
		"delayed":                resume + newSession + optionRequest + strings.ReplaceAll(newSession, `"id":2`, `"id":8`) + optionReply + prompt + work + result,
		"malformed-option":       resume + newSession + strings.Replace(optionRequest, `"configId":"reasoning_effort"`, `"configId":42`, 1) + optionReply + prompt + work + result,
		"malformed-prompt":       strings.Replace(good, `"method":"session/prompt","params":{"sessionId":"replacement"}`, `"method":"session/prompt","params":{"sessionId":"replacement","prompt":42}`, 1),
		"malformed-resume":       strings.Replace(resume, `"sessionId":"setup-effort"`, `"sessionId":"setup-effort","cwd":42`, 1) + strings.TrimPrefix(codexStableStream("setup-effort"), resume),
		"unrelated":              resume + newSession + optionRequest + optionReply + `{"method":"other/notification","params":{"arbitrary":42}}` + "\n" + prompt + work + result,
		"prompt-error":           strings.Replace(good, result, `{"id":4,"error":{"code":-1,"message":"correlated prompt diagnostic"}}`+"\n", 1),
		"malformed-resume-error": `{"id":1,"method":"session/resume","params":{"sessionId":"setup-effort","cwd":42}}` + "\n" + `{"id":1,"error":{"code":-1,"message":"malformed resume diagnostic"}}` + "\n" + strings.TrimPrefix(good, resume),
	}
}

func TestCodexSelectionProofCorrectionObserver(t *testing.T) {
	t.Parallel()
	for name, trace := range codexCorrectionTraces(t) {
		t.Run(name, func(t *testing.T) {
			initial := codexSelectionState{id: "setup-effort", model: "gpt-6.1-sol", effort: "high"}
			proof := &codexPromptEvidence{initial: initial, assignment: SelectionAssignment{AdapterModel: initial.model, ReasoningValue: initial.effort}, pending: map[string]codexRPCRequest{}, states: map[string]codexSelectionState{initial.id: initial}}
			for _, line := range strings.Split(strings.TrimSpace(trace), "\n") {
				var message acpxJSONRPCMessage
				if err := json.Unmarshal([]byte(line), &message); err != nil {
					t.Fatal(err)
				}
				proof.observe(message)
			}
			want := name == "fresh" || name == "stable" || name == "load" || name == "unrelated" || name == "provider"
			if proof.streamProven() != want {
				t.Fatalf("proof=%v want=%v", proof.streamProven(), want)
			}
		})
	}
}

func TestCodexSelectionProofCorrectionProcess(t *testing.T) {
	t.Parallel()
	traces := codexCorrectionTraces(t)
	for _, name := range []string{"fresh", "stable", "load", "unknown", "before-establishment", "delayed", "malformed-option", "malformed-prompt", "malformed-resume", "malformed-new", "null-resume", "malformed-reply", "unrelated", "provider", "provider-nonzero", "prompt-error", "error-then-result", "error-then-result-nonzero", "malformed-resume-error", "authentication", "process", "cancel", "nonzero", "readonly", "nonzero-invalid", "readonly-invalid"} {
		t.Run(name, func(t *testing.T) {
			h := newFakeACPXHarness(t)
			mode, trace, code := "replacement", traces[name], 0
			if name == "stable" || name == "load" || name == "malformed-resume" || name == "null-resume" {
				mode = "stable"
			}
			switch name {
			case "provider-nonzero":
				trace = traces["provider"]
				code = 1
			case "error-then-result-nonzero":
				trace = traces["error-then-result"]
				code = 1
			case "authentication", "process", "cancel":
				trace = "{}\n"
				code = map[string]int{"authentication": 2, "process": 4, "cancel": 130}[name]
			case "nonzero", "readonly":
				trace = traces["fresh"]
				code = 1
				if name == "readonly" {
					code = 5
				}
			case "nonzero-invalid", "readonly-invalid":
				trace = traces["delayed"]
				code = 1
				if name == "readonly-invalid" {
					code = 5
				}
			}
			h.setEnv(fakeCodexScenario, "high,"+mode)
			h.setEnv(fakeACPXStdoutBy, mustJSONForTest(t, map[string]string{"prompt": trace}))
			h.setEnv(fakeACPXExitBy, mustJSONForTest(t, map[string]int{"prompt": code}))
			h.setEnv(fakeACPXStderrBy, mustJSONForTest(t, map[string]string{"prompt": "original diagnostic"}))
			runtime := RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: "high"}
			req := ExecuteRequest{Runtime: runtime, Session: SessionRef{Name: "correction"}, GitRoot: h.gitRoot, Access: SessionAccessReadWrite, Prompt: "one work prompt"}
			if strings.HasPrefix(name, "readonly") {
				req.Access = SessionAccessReadOnly
			}
			sink := newCaptureSink("")
			result, err := h.runner.Run(context.Background(), req, sink)
			want := name == "fresh" || name == "stable" || name == "load" || name == "unrelated" || name == "nonzero" || name == "readonly"
			if (err == nil) != want {
				t.Fatalf("success=%v error=%v result=%+v", want, err, result)
			}
			if name == "authentication" || name == "process" {
				var original *InfrastructureError
				if !errors.As(err, &original) || original.ExitCode != code || !strings.Contains(err.Error(), "original diagnostic") {
					t.Fatalf("lost process error: %T %v", err, err)
				}
			}
			if name == "prompt-error" || name == "malformed-resume-error" || strings.HasPrefix(name, "error-then-result") {
				var original *BatchFailureError
				if !errors.As(err, &original) || !strings.Contains(err.Error(), "diagnostic") {
					t.Fatalf("lost protocol error: %T %v", err, err)
				}
			}
			if strings.HasPrefix(name, "provider") {
				var original *BatchFailureError
				if !errors.As(err, &original) || original.Reason != ProviderSystemErrorReason {
					t.Fatalf("lost provider failure: %v", err)
				}
			}
			if name == "cancel" {
				var stopped StopError
				if !errors.As(err, &stopped) || !errors.Is(err, context.Canceled) {
					t.Fatalf("lost cancellation: %v", err)
				}
			}
			if name == "nonzero" && result.TransportAnomaly == "" {
				t.Fatal("lost transport anomaly")
			}
			if name == "readonly" && !result.PermissionRefused {
				t.Fatal("lost read-only outcome")
			}
			if strings.Contains(trace, "retained work") && (!strings.Contains(result.Output, "retained work") || result.Usage.TotalTokens != 42 && name != "prompt-error") {
				t.Fatalf("lost work/usage: %+v", result)
			}
			prompts, receipts := 0, 0
			for _, args := range readJSONInvocations(t, h.invocationsPath) {
				if fakeACPXCommandKey(args) == "prompt" {
					prompts++
				}
			}
			if submitted := readJSONStrings(t, h.promptsPath); !reflect.DeepEqual(submitted, []string{req.Prompt}) {
				t.Fatalf("submitted prompts=%q", submitted)
			}
			if !want && name != "authentication" && name != "process" && name != "cancel" && name != "prompt-error" && name != "malformed-resume-error" && !strings.HasPrefix(name, "provider") && !strings.HasPrefix(name, "error-then-result") {
				var selection *SelectionFailureError
				var batch *BatchFailureError
				if errors.As(err, &selection) || errors.As(err, &batch) {
					t.Fatalf("proof failure became retry eligible: %v", err)
				}
			}
			for _, event := range sink.Events() {
				if event.Kind == runevent.KindAgentSelectionReceipt {
					receipts++
					if !strings.Contains(string(event.Payload), `"reasoning_effort":"high"`) {
						t.Fatal(string(event.Payload))
					}
				}
			}
			if prompts != 1 || want && receipts != 1 || !want && receipts != 0 {
				t.Fatalf("prompts=%d receipts=%d", prompts, receipts)
			}
			if want {
				id := "replacement"
				if mode == "stable" {
					id = "setup-effort"
				}
				if result.ACPSessionID != id {
					t.Fatalf("session=%q want=%q", result.ACPSessionID, id)
				}
			}
		})
	}
}

const codexRejectionMarker = "synthetic-private-rejection-marker"

func codexSecondRecoveryTraces(t *testing.T) map[string]string {
	t.Helper()
	traces := codexCorrectionTraces(t)
	pair := mustJSONForTest(t, codexTestOptions("gpt-6.1-sol", "high"))
	newRequest := `{"id":2,"method":"session/new","params":{}}` + "\n"
	for _, method := range []string{"new", "resume", "load"} {
		for _, id := range []string{"replacement", "superseded"} {
			request := `{"id":9,"method":"session/` + method + `","params":{"sessionId":"` + id + `"}}` + "\n"
			reply := `{"id":9,"result":{"sessionId":"` + id + `","configOptions":` + pair + `}}` + "\n"
			trace := strings.Replace(traces["fresh"], newRequest, request+newRequest, 1)
			prompt := `{"id":4,"method":"session/prompt"`
			index := strings.Index(trace, prompt)
			trace = trace[:index] + reply + strings.ReplaceAll(trace[index:], "replacement", id)
			traces["stale-"+method+"-"+id] = trace
		}
	}
	for _, method := range []string{"set_config_option", "set_model"} {
		trace := traces["fresh"]
		if method == "set_model" {
			trace = strings.Replace(trace, `"method":"session/set_config_option","params":{"sessionId":"replacement","configId":"reasoning_effort","value":"high"}`, `"method":"session/set_model","params":{"sessionId":"replacement","modelId":"gpt-6.1-sol"}`, 1)
		}
		reply := `{"id":3,"result":{"configOptions":` + pair + `}}` + "\n"
		rejection := `{"id":3,"error":{"code":-32001,"message":"` + codexRejectionMarker + `"}}` + "\n"
		// Rejection arrives after the prompt result; later success cannot erase it.
		traces["rejection-"+method] = strings.Replace(trace, reply, "", 1) + rejection
	}
	return traces
}

func TestCodexSelectionSecondRecoveryObserver(t *testing.T) {
	t.Parallel()
	for name, trace := range codexSecondRecoveryTraces(t) {
		if !strings.HasPrefix(name, "stale-") {
			continue
		}
		t.Run(name, func(t *testing.T) {
			initial := codexSelectionState{id: "setup-effort", model: "gpt-6.1-sol", effort: "high"}
			proof := &codexPromptEvidence{initial: initial, assignment: SelectionAssignment{AdapterModel: initial.model, ReasoningValue: initial.effort}, pending: map[string]codexRPCRequest{}, states: map[string]codexSelectionState{initial.id: initial}}
			for _, line := range strings.Split(strings.TrimSpace(trace), "\n") {
				var message acpxJSONRPCMessage
				if err := json.Unmarshal([]byte(line), &message); err != nil {
					t.Fatal(err)
				}
				id, generation := proof.established, proof.generation
				proof.observe(message)
				if string(message.ID) == "9" && message.Method == "" && (proof.established != id || proof.generation != generation) {
					t.Errorf("stale acknowledgement changed identity/generation: %q/%d -> %q/%d", id, generation, proof.established, proof.generation)
				}
			}
			if proof.streamProven() {
				t.Fatal("stale lifecycle acknowledgement proved prompt selection")
			}
		})
	}
}

func TestCodexSelectionSecondRecoveryProcess(t *testing.T) {
	t.Parallel()
	traces := codexSecondRecoveryTraces(t)
	for _, name := range []string{"stale-new-replacement", "stale-resume-replacement", "stale-load-replacement", "infrastructure-protocol", "infrastructure-provider", "infrastructure-parsed", "cancel-protocol", "cancel-provider", "rejection-set_config_option", "rejection-set_model"} {
		t.Run(name, func(t *testing.T) {
			h := newFakeACPXHarness(t)
			trace, code := traces[name], 0
			switch name {
			case "infrastructure-protocol", "cancel-protocol":
				trace, code = traces["error-then-result"], 4
			case "infrastructure-provider", "cancel-provider":
				trace, code = traces["provider"], 4
			case "infrastructure-parsed":
				trace, code = traces["fresh"], 4
			}
			if strings.HasPrefix(name, "cancel-") {
				code = 130
			}
			h.setEnv(fakeCodexScenario, "high,replacement")
			h.setEnv(fakeACPXStdoutBy, mustJSONForTest(t, map[string]string{"prompt": trace}))
			h.setEnv(fakeACPXExitBy, mustJSONForTest(t, map[string]int{"prompt": code}))
			h.setEnv(fakeACPXStderrBy, mustJSONForTest(t, map[string]string{"prompt": "original infrastructure diagnostic"}))
			runtime := RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: "high"}
			req := ExecuteRequest{Runtime: runtime, Session: SessionRef{Name: "second-recovery"}, GitRoot: h.gitRoot, Access: SessionAccessReadWrite, Prompt: "one submitted prompt"}
			sink := newCaptureSink("")
			result, err := h.runner.Run(context.Background(), req, sink)
			if err == nil {
				t.Error("failure was accepted")
			} else if strings.HasPrefix(name, "infrastructure-") {
				var infrastructure *InfrastructureError
				if !errors.As(err, &infrastructure) || infrastructure.ExitCode != code || !strings.Contains(err.Error(), "original infrastructure diagnostic") {
					t.Errorf("lost typed infrastructure failure: %T %v", err, err)
				}
			} else if strings.HasPrefix(name, "cancel-") {
				var stopped StopError
				if !errors.As(err, &stopped) || !errors.Is(err, context.Canceled) {
					t.Errorf("lost cancellation: %v", err)
				}
			} else {
				var selection *SelectionFailureError
				var batch *BatchFailureError
				if errors.As(err, &selection) || errors.As(err, &batch) {
					t.Errorf("submitted failure became retry eligible: %v", err)
				}
				if strings.HasPrefix(name, "rejection-") {
					for _, context := range []string{"prompt stream", "gpt-6.1-sol", "high", "-32001"} {
						if !strings.Contains(err.Error(), context) {
							t.Errorf("missing rejection context %q: %v", context, err)
						}
					}
					if strings.Contains(err.Error(), codexRejectionMarker) {
						t.Errorf("raw rejection text exposed: %v", err)
					}
				}
			}
			if !strings.Contains(result.Output, "retained work") || result.Usage.TotalTokens != 42 {
				t.Errorf("lost work/usage: %+v", result)
			}
			prompts := 0
			for _, args := range readJSONInvocations(t, h.invocationsPath) {
				if fakeACPXCommandKey(args) == "prompt" {
					prompts++
				}
			}
			if prompts != 1 || !reflect.DeepEqual(readJSONStrings(t, h.promptsPath), []string{req.Prompt}) {
				t.Errorf("work repeated: prompts=%d", prompts)
			}
			for _, event := range sink.Events() {
				if event.Kind == runevent.KindAgentSelectionReceipt {
					t.Errorf("failure emitted receipt: %s", event.Payload)
					if strings.Contains(string(event.Payload), codexRejectionMarker) {
						t.Error("receipt exposed rejection marker")
					}
				}
			}
		})
	}
}

// These controls replay the reviewed boundary offline and never inspect Git.
func TestCodexSelectionThirdRecoveryOutcomes(t *testing.T) {
	t.Parallel()
	traces := codexCorrectionTraces(t)
	for _, code := range []int{0, 1, 2, 3, 4, 5, 7, 130} {
		for _, competing := range []string{"fresh", "error-then-result", "provider"} {
			for _, readonly := range []bool{false, true} {
				name := fmt.Sprintf("exit-%d/%s/readonly-%v", code, competing, readonly)
				t.Run(name, func(t *testing.T) {
					h := newFakeACPXHarness(t)
					h.setEnv(fakeCodexScenario, "high,replacement")
					h.setEnv(fakeACPXStdoutBy, mustJSONForTest(t, map[string]string{"prompt": traces[competing]}))
					h.setEnv(fakeACPXExitBy, mustJSONForTest(t, map[string]int{"prompt": code}))
					h.setEnv(fakeACPXStderrBy, mustJSONForTest(t, map[string]string{"prompt": "original process diagnostic"}))
					req := ExecuteRequest{Runtime: RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: "high"}, Session: SessionRef{Name: "third-recovery"}, GitRoot: h.gitRoot, Prompt: "one submitted prompt", Access: SessionAccessReadWrite}
					if readonly {
						req.Access = SessionAccessReadOnly
					}
					sink := newCaptureSink("")
					result, err := h.runner.Run(context.Background(), req, sink)
					success := competing == "fresh" && (code == 0 || code == 1 || code == 5 && readonly)
					var terminal *TerminalPromptError
					if errors.As(err, &terminal) {
						t.Errorf("ordinary parsed-result failure marked terminal: %v", err)
					}
					if (err == nil) != success {
						t.Errorf("success=%v got %T %v", success, err, err)
					}
					if !success {
						switch code {
						case 130:
							var stopped StopError
							if !errors.As(err, &stopped) || !errors.Is(err, context.Canceled) {
								t.Errorf("lost cancellation: %v", err)
							}
						case 2, 4, 7:
							var infrastructure *InfrastructureError
							if !errors.As(err, &infrastructure) || infrastructure.ExitCode != code || !strings.Contains(err.Error(), "original process diagnostic") {
								t.Errorf("lost infrastructure: %v", err)
							}
						case 3, 5:
							var batch *BatchFailureError
							if !errors.As(err, &batch) || batch.ExitCode != code || !strings.Contains(err.Error(), "original process diagnostic") {
								t.Errorf("lost typed exit: %v", err)
							}
						default:
							var batch *BatchFailureError
							if !errors.As(err, &batch) {
								t.Errorf("lost stream failure: %v", err)
							} else if competing == "provider" && batch.Reason != ProviderSystemErrorReason {
								t.Errorf("lost provider: %v", err)
							} else if competing == "error-then-result" && !strings.Contains(err.Error(), "correlated prompt diagnostic") {
								t.Errorf("lost protocol: %v", err)
							}
						}
					}
					if success && (result.ACPSessionID != "replacement" || code == 1 && result.TransportAnomaly == "" || code == 5 && !result.PermissionRefused) {
						t.Errorf("lost success outcome: %+v", result)
					}
					if !strings.Contains(result.Output, "retained work") || result.Usage.TotalTokens != 42 {
						t.Errorf("lost work/usage: %+v", result)
					}
					assertCodexThirdRecoverySubmission(t, h, sink, req.Prompt, success)
				})
			}
		}
	}
}

func assertCodexThirdRecoverySubmission(t *testing.T, h *fakeACPXHarness, sink *captureSink, prompt string, success bool) {
	t.Helper()
	prompts, receipts := 0, 0
	for _, args := range readJSONInvocations(t, h.invocationsPath) {
		if fakeACPXCommandKey(args) == "prompt" {
			prompts++
		}
	}
	if prompts != 1 || !reflect.DeepEqual(readJSONStrings(t, h.promptsPath), []string{prompt}) {
		t.Errorf("work repeated: prompts=%d", prompts)
	}
	for _, event := range sink.Events() {
		if event.Kind == runevent.KindAgentSelectionReceipt {
			receipts++
			if !strings.Contains(string(event.Payload), `"reasoning_effort":"high"`) {
				t.Error(string(event.Payload))
			}
		}
	}
	want := 0
	if success {
		want = 1
	}
	if receipts != want {
		t.Errorf("receipts=%d want=%d", receipts, want)
	}
}

func TestCodexSelectionThirdRecoveryRejections(t *testing.T) {
	t.Parallel()
	const independentMarker = "synthetic-independent-protocol-marker"
	for _, method := range []string{"set_model", "set_config_option"} {
		for _, outcome := range []struct {
			code         int
			earlierError bool
		}{{code: 0}, {code: 1}, {code: 3}, {code: 5}, {code: 3, earlierError: true}, {code: 5, earlierError: true}} {
			code := outcome.code
			for _, work := range []bool{false, true} {
				name := fmt.Sprintf("%s/exit-%d/work-%v", method, code, work)
				if outcome.earlierError {
					name += "/earlier-error"
				}
				t.Run(name, func(t *testing.T) {
					h := newFakeACPXHarness(t)
					trace := codexSecondRecoveryTraces(t)["rejection-"+method]
					trace = trace[:strings.Index(trace, `{"id":4,"result"`)] + `{"id":3,"error":{"code":-32001,"message":"` + codexRejectionMarker + `"}}` + "\n"
					if outcome.earlierError {
						trace = `{"id":99,"method":"authenticate","params":{}}` + "\n" + `{"id":99,"error":{"code":-32603,"message":"` + independentMarker + `","data":{"details":"` + LostRolloutPhrase + ` ` + independentMarker + `"}}}` + "\n" + trace
					}
					if !work {
						lines := strings.Split(trace, "\n")
						kept := lines[:0]
						for _, line := range lines {
							if !strings.Contains(line, "retained work") {
								kept = append(kept, line)
							}
						}
						trace = strings.Join(kept, "\n")
					}
					// Usage can precede the missing result and must survive the rejection.
					trace += acpxUpdateLine(`{"sessionId":"replacement","update":{"sessionUpdate":"usage_update","used":42,"size":100}}`)
					h.setEnv(fakeCodexScenario, "high,replacement")
					h.setEnv(fakeACPXStdoutBy, mustJSONForTest(t, map[string]string{"prompt": trace}))
					h.setEnv(fakeACPXExitBy, mustJSONForTest(t, map[string]int{"prompt": code}))
					h.setEnv(fakeACPXStderrBy, mustJSONForTest(t, map[string]string{"prompt": codexRejectionMarker}))
					req := ExecuteRequest{Runtime: RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: "high"}, Session: SessionRef{Name: "rejection"}, GitRoot: h.gitRoot, LogPath: filepath.Join(t.TempDir(), "agent.log"), Prompt: "one submitted prompt", Access: SessionAccessReadWrite}
					sink := newCaptureSink("")
					result, err := h.runner.Run(context.Background(), req, sink)
					if err == nil {
						t.Fatal("rejection accepted")
					}
					var batch *BatchFailureError
					var selection *SelectionFailureError
					if work && !errors.As(err, &batch) || !work && !errors.As(err, &selection) {
						t.Errorf("changed routing: %T %v", err, err)
					}
					if batch != nil && batch.ExitCode != code {
						t.Errorf("changed process exit: got %d want %d", batch.ExitCode, code)
					}
					var terminal *TerminalPromptError
					if errors.As(err, &terminal) != (code == 3 || code == 5) {
						t.Errorf("terminal metadata changed routing for exit %d: %v", code, err)
					}
					description, ok := DescribeProtocolFailure(err)
					if !ok || !strings.Contains(description.Step, method) || !strings.Contains(description.Message, "-32001") {
						t.Errorf("missing safe context: %+v / %v", description, err)
					}
					protocol := protocolFailureInChain(err)
					wantProtocol := ProtocolFailure{Step: "session/" + method, Code: -32001, Message: fmt.Sprintf("acpx selection rejection at session/%s JSON-RPC code -32001", method), PromptSent: true}
					if protocol == nil || *protocol != wantProtocol {
						t.Errorf("unexpected rejection diagnostic: %+v want %+v", protocol, wantProtocol)
					}
					if strings.Contains(err.Error(), independentMarker) || strings.Contains(fmt.Sprintf("%+v", description), independentMarker) {
						t.Errorf("independent marker exposed: %v / %+v", err, description)
					}
					if strings.Contains(err.Error(), codexRejectionMarker) || strings.Contains(fmt.Sprintf("%+v", description), codexRejectionMarker) {
						t.Errorf("private marker exposed: %v / %+v", err, description)
					}
					for _, event := range sink.Events() {
						if strings.Contains(string(event.Payload), codexRejectionMarker) {
							t.Errorf("event exposed marker: %s", event.Payload)
						}
					}
					if result.Usage.TotalTokens != 42 {
						t.Errorf("lost usage: %+v", result.Usage)
					}
					if work && !strings.Contains(result.Output, "retained work") {
						t.Error("lost work")
					}
					log, readErr := os.ReadFile(req.LogPath)
					if readErr != nil {
						t.Fatal(readErr)
					}
					if strings.Contains(string(log), codexRejectionMarker) {
						t.Error("log exposed marker")
					}
					assertCodexThirdRecoverySubmission(t, h, sink, req.Prompt, false)
				})
			}
		}
	}
}

func TestCodexSelectionThirdRecoveryPermissionBoundaries(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"not-end-turn", "invalid-proof", "inert", "missing-result"} {
		t.Run(name, func(t *testing.T) {
			h := newFakeACPXHarness(t)
			traces := codexCorrectionTraces(t)
			trace := traces["fresh"]
			switch name {
			case "not-end-turn":
				trace = strings.ReplaceAll(trace, `"stopReason":"end_turn"`, `"stopReason":"max_tokens"`)
			case "invalid-proof":
				trace = traces["delayed"]
			case "missing-result":
				trace = trace[:strings.Index(trace, `{"id":4,"result"`)]
			}
			h.setEnv(fakeCodexScenario, "high,replacement")
			h.setEnv(fakeACPXStdoutBy, mustJSONForTest(t, map[string]string{"prompt": trace}))
			h.setEnv(fakeACPXExitBy, mustJSONForTest(t, map[string]int{"prompt": 5}))
			req := ExecuteRequest{Runtime: RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: "high"}, Session: SessionRef{Name: "boundary"}, GitRoot: h.gitRoot, Prompt: "one submitted prompt", Access: SessionAccessReadOnly}
			sink := newCaptureSink("")
			var result ExecuteResult
			var err error
			if name == "inert" {
				result, err = h.runner.RunPrompt(context.Background(), ACPXPromptRequest{ExecuteRequest: req, Session: req.Session.Name, Inert: true}, sink)
			} else {
				result, err = h.runner.Run(context.Background(), req, sink)
			}
			if err == nil {
				t.Error("permission boundary accepted")
			}
			if !strings.Contains(result.Output, "retained work") {
				t.Error("lost work")
			}
			assertCodexThirdRecoverySubmission(t, h, sink, req.Prompt, false)
		})
	}
}

func TestTerminalPromptErrorPreservesFailureChain(t *testing.T) {
	t.Parallel()
	cause := errors.New("original cause")
	for _, failure := range []error{
		&BatchFailureError{ExitCode: 3, Err: cause},
		&SelectionFailureError{Runtime: "codex", Err: cause},
	} {
		t.Run(fmt.Sprintf("%T", failure), func(t *testing.T) {
			terminal := &TerminalPromptError{Err: failure}
			wrapped := fmt.Errorf("outer: %w", errors.Join(terminal, context.Canceled))
			var found *TerminalPromptError
			var batch *BatchFailureError
			var selection *SelectionFailureError
			if !errors.As(wrapped, &found) || found != terminal || !errors.Is(wrapped, failure) || !errors.Is(wrapped, cause) || !errors.Is(wrapped, context.Canceled) || terminal.Error() != failure.Error() {
				t.Fatalf("lost original chain: %v", wrapped)
			}
			if errors.As(wrapped, &batch) != errors.As(failure, &batch) || errors.As(wrapped, &selection) != errors.As(failure, &selection) {
				t.Fatalf("changed typed precedence: %v", wrapped)
			}
		})
	}
}

func TestCodexTerminalOptionRejectionPromptFact(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"set_model", "set_config_option"} {
		for _, code := range []int{3, 5} {
			for _, work := range []bool{false, true} {
				for _, sessionAt := range []string{"absent", "early", "late"} {
					for _, promptAt := range []string{"absent", "early", "late"} {
						t.Run(fmt.Sprintf("%s/exit-%d/work-%v/session-%s/prompt-%s", method, code, work, sessionAt, promptAt), func(t *testing.T) {
							h := newFakeACPXHarness(t)
							parts := map[string]string{}
							parts[sessionAt] += `{"id":2,"method":"session/new","params":{}}` + "\n" + `{"id":2,"result":{"sessionId":"replacement"}}` + "\n"
							parts[promptAt] += `{"id":4,"method":"session/prompt","params":{"sessionId":"replacement"}}` + "\n"
							params := `{"sessionId":"replacement","configId":"reasoning_effort","value":"high"}`
							if method == "set_model" {
								params = `{"sessionId":"replacement","modelId":"gpt-6.1-sol"}`
							}
							trace := parts["early"] + `{"id":3,"method":"session/` + method + `","params":` + params + `}` + "\n" + `{"id":3,"error":{"code":-32001,"message":"` + codexRejectionMarker + `","data":{"private":"` + codexRejectionMarker + `"}}}` + "\n" + parts["late"]
							if work {
								trace += acpxUpdateLine(`{"sessionId":"replacement","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"retained work"}}}`)
							}
							trace += acpxUpdateLine(`{"sessionId":"replacement","update":{"sessionUpdate":"usage_update","used":42,"size":100}}`)
							h.setEnv(fakeCodexScenario, "high,replacement")
							h.setEnv(fakeACPXStdoutBy, mustJSONForTest(t, map[string]string{"prompt": trace}))
							h.setEnv(fakeACPXExitBy, mustJSONForTest(t, map[string]int{"prompt": code}))
							h.setEnv(fakeACPXStderrBy, mustJSONForTest(t, map[string]string{"prompt": codexRejectionMarker}))
							req := ExecuteRequest{Runtime: RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: "high"}, Session: SessionRef{Name: "terminal-rejection"}, GitRoot: h.gitRoot, LogPath: filepath.Join(t.TempDir(), "agent.log"), Prompt: "one submitted prompt", Access: SessionAccessReadOnly}
							sink := newCaptureSink("")
							result, err := h.runner.Run(context.Background(), req, sink)
							var terminal *TerminalPromptError
							if !errors.As(err, &terminal) || !errors.Is(fmt.Errorf("outer: %w", err), terminal.Err) {
								t.Fatalf("lost terminal metadata or wrapped failure: %T %v", err, err)
							}
							var batch *BatchFailureError
							var selection *SelectionFailureError
							if work && (!errors.As(err, &batch) || batch.ExitCode != code) || !work && !errors.As(err, &selection) {
								t.Fatalf("lost typed precedence: %T %v", err, err)
							}
							protocol := protocolFailureInChain(err)
							want := ProtocolFailure{Step: "session/" + method, Code: -32001, Message: fmt.Sprintf("acpx selection rejection at session/%s JSON-RPC code -32001", method), PromptSent: promptAt != "absent"}
							if protocol == nil || *protocol != want {
								t.Errorf("protocol=%+v want=%+v", protocol, want)
							}
							if result.Usage.TotalTokens != 42 || work && !strings.Contains(result.Message, "retained work") || result.PermissionRefused {
								t.Errorf("lost work/usage or accepted permission refusal: %+v", result)
							}
							log, readErr := os.ReadFile(req.LogPath)
							if readErr != nil {
								t.Fatal(readErr)
							}
							if strings.Contains(err.Error()+result.Output+string(log), codexRejectionMarker) {
								t.Error("private diagnostic exposed")
							}
							permissions := 0
							for _, event := range sink.Events() {
								if strings.Contains(string(event.Payload), codexRejectionMarker) {
									t.Error("private event exposed")
								}
								if strings.Contains(string(event.Payload), acpxPermissionDeniedStatus) {
									permissions++
								}
							}
							wantPermissions := 0
							if code == 5 {
								wantPermissions = 1
							}
							if permissions != wantPermissions {
								t.Errorf("permission statuses=%d exit=%d", permissions, code)
							}
							assertCodexThirdRecoverySubmission(t, h, sink, req.Prompt, false)
						})
					}
				}
			}
		}
	}
}

type codexThirdRecoveryCancelSink struct {
	*captureSink
	cancel context.CancelFunc
}

func (sink codexThirdRecoveryCancelSink) Publish(ctx context.Context, event runevent.RunEvent) error {
	err := sink.captureSink.Publish(ctx, event)
	if strings.Contains(string(event.Payload), "cancel after parsed result") {
		sink.cancel()
	}
	return err
}

func TestCodexSelectionThirdRecoveryContextCancellation(t *testing.T) {
	t.Parallel()
	for _, code := range []int{3, 5} {
		for _, competing := range []string{"fresh", "error-then-result", "provider"} {
			t.Run(fmt.Sprintf("exit-%d/%s", code, competing), func(t *testing.T) {
				h := newFakeACPXHarness(t)
				trace := codexCorrectionTraces(t)[competing] + acpxUpdateLine(`{"sessionId":"replacement","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"cancel after parsed result"}}}`)
				h.setEnv(fakeCodexScenario, "high,replacement")
				h.setEnv(fakeACPXStdoutBy, mustJSONForTest(t, map[string]string{"prompt": trace}))
				h.setEnv(fakeACPXExitBy, mustJSONForTest(t, map[string]int{"prompt": code}))
				req := ExecuteRequest{Runtime: RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: "high"}, Session: SessionRef{Name: "cancel"}, GitRoot: h.gitRoot, Prompt: "one submitted prompt", Access: SessionAccessReadOnly}
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				sink := newCaptureSink("")
				result, err := h.runner.Run(ctx, req, codexThirdRecoveryCancelSink{captureSink: sink, cancel: cancel})
				var stopped StopError
				if !errors.As(err, &stopped) || !errors.Is(err, context.Canceled) {
					t.Errorf("cancellation lost to exit %d: %T %v", code, err, err)
				}
				if !strings.Contains(result.Output, "retained work") || result.Usage.TotalTokens != 42 {
					t.Errorf("lost work/usage: %+v", result)
				}
				assertCodexThirdRecoverySubmission(t, h, sink, req.Prompt, false)
			})
		}
	}
}

// TestCodexReviewSelectionWithLargeHistory exercises the subprocess boundary,
// including fresh preparation of the retained named session for review round two.
func TestCodexReviewSelectionWithLargeHistory(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"stable-large", "stable-large-malformed", "stable-large-trailing", "stable-large-metadata", "stable-large-mismatch"} {
		t.Run(mode, func(t *testing.T) {
			h := newFakeACPXHarness(t)
			h.setEnv(fakeCodexScenario, "high,"+mode)
			req := ExecuteRequest{Runtime: RuntimeSpec{ID: "codex", Protocol: ProtocolACP, Model: "gpt-6.1-sol", ReasoningEffort: "high"}, Session: SessionRef{Name: "large-review"}, GitRoot: h.gitRoot, Access: SessionAccessReadOnly, Prompt: "first review"}
			sink := newCaptureSink("")
			result, err := h.runner.Run(context.Background(), req, sink)
			size, readErr := os.ReadFile(h.invocationsPath + ".response-size")
			if readErr != nil {
				t.Fatal(readErr)
			}
			var total, history int
			if _, scanErr := fmt.Sscanf(string(size), "%d %d", &total, &history); scanErr != nil {
				t.Fatal(scanErr)
			}
			if total <= maxCapabilityResponseBytes || history <= maxCapabilityResponseBytes {
				t.Fatalf("fixture too small: response=%d history=%d", total, history)
			}
			t.Logf("synthetic response=%d history=%d bytes", total, history)
			want := mode == "stable-large"
			if (err == nil) != want {
				t.Fatalf("first review: success=%v error=%v", want, err)
			}
			checkReceipt := func(sink *captureSink, wantCount int) {
				t.Helper()
				count := 0
				for _, event := range sink.Events() {
					if event.Kind != runevent.KindAgentSelectionReceipt {
						continue
					}
					count++
					var receipt runevent.SelectionReceiptPayload
					if err := json.Unmarshal(event.Payload, &receipt); err != nil {
						t.Fatal(err)
					}
					if receipt != (runevent.SelectionReceiptPayload{Event: runevent.SelectionReceiptEventApplied, Session: req.Session.Name, Runtime: "codex", Model: req.Runtime.Model, RequestedReasoningEffort: "high", ReasoningEffort: "high", Status: runevent.SelectionReceiptStatusApplied}) {
						t.Fatalf("wrong receipt: %+v", receipt)
					}
				}
				if count != wantCount {
					t.Fatalf("receipts=%d want=%d", count, wantCount)
				}
			}
			if want {
				if result.ACPSessionID != "setup-effort" {
					t.Fatalf("session=%q", result.ACPSessionID)
				}
				checkReceipt(sink, 1)
				h.runner.clearSessionState(req.Session.Name)
				if err := h.runner.PrepareSession(context.Background(), req, newCaptureSink("")); err != nil {
					t.Fatalf("continued preparation: %v", err)
				}
				sink = newCaptureSink("")
				req.Prompt = "continued review"
				result, err = h.runner.RunPrepared(context.Background(), req, sink)
				if err != nil || result.ACPSessionID != "setup-effort" {
					t.Fatalf("continued review: session=%q error=%v", result.ACPSessionID, err)
				}
				checkReceipt(sink, 1)
				for _, runtime := range []RuntimeSpec{{ID: "opencode", Protocol: ProtocolACP, Model: req.Runtime.Model, ReasoningEffort: "high"}, {ID: "codex", Protocol: ProtocolACP, Model: req.Runtime.Model}} {
					_, err := h.runner.observeSelectionCapabilities(context.Background(), runtime, SessionRef{Name: req.Session.Name, WorkDir: h.gitRoot}, AdapterEvidence{Command: "adapter"}, nil)
					if err == nil || !strings.Contains(err.Error(), string(CapabilityIssueResponseTooLarge)) {
						t.Fatalf("runtime %q effort %q lost full-response limit: %v", runtime.ID, runtime.ReasoningEffort, err)
					}
				}
			} else {
				stage := "malformed sessions show"
				if mode == "stable-large-mismatch" {
					stage = "final sessions show"
				}
				if !strings.Contains(err.Error(), stage) {
					t.Fatalf("unexpected final refusal: %v", err)
				}
				checkReceipt(sink, 0)
				var selection *SelectionFailureError
				var batch *BatchFailureError
				if errors.As(err, &selection) || errors.As(err, &batch) {
					t.Fatalf("final refusal eligible for retry: %T", err)
				}
			}
			prompts := readJSONStrings(t, h.promptsPath)
			expected := []string{"first review"}
			if want {
				expected = append(expected, "continued review")
			}
			if !reflect.DeepEqual(prompts, expected) {
				t.Fatalf("prompts=%q want=%q", prompts, expected)
			}
			promptCalls := 0
			for _, args := range readJSONInvocations(t, h.invocationsPath) {
				if fakeACPXCommandKey(args) == "prompt" {
					promptCalls++
				}
			}
			if promptCalls != len(expected) {
				t.Fatalf("prompt calls=%d want=%d", promptCalls, len(expected))
			}
		})
	}
}

// Sequential: testing.AllocsPerRun changes process-wide GOMAXPROCS.
func TestCodexSessionEvidenceBudgetDoesNotRetainOtherKeys(t *testing.T) {
	history := `["` + strings.Repeat("h", maxCapabilityResponseBytes) + `"]`
	build := func(keys, budget int) []byte {
		var response strings.Builder
		response.WriteString(`{"messages":`)
		response.WriteString(history)
		for i := 0; i < keys; i++ {
			fmt.Fprintf(&response, `,"field%05d\u0061":{"nested":["quote\" slash\\",null]}`, i)
		}
		response.WriteByte('}')
		padding := budget - (response.Len() - len(history))
		if padding < 0 {
			t.Fatal("fixture metadata exceeds requested budget")
		}
		response.WriteString(strings.Repeat(" ", padding))
		return []byte(response.String())
	}
	// Build every deterministic input before measuring the budget check alone.
	type fixture struct {
		budget    int
		few, many []byte
	}
	var fixtures []fixture
	for _, budget := range []int{maxCapabilityResponseBytes - 1, maxCapabilityResponseBytes, maxCapabilityResponseBytes + 1} {
		fixtures = append(fixtures, fixture{budget, build(4, budget), build(16000, budget)})
	}
	for _, fixture := range fixtures {
		measure := func(payload []byte) float64 {
			var err error
			allocs := testing.AllocsPerRun(5, func() { err = codexSessionBudget(payload) })
			if fixture.budget <= maxCapabilityResponseBytes {
				if err != nil {
					t.Fatalf("budget=%d: %v", fixture.budget, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), string(CapabilityIssueResponseTooLarge)) {
				t.Fatalf("budget=%d: expected size refusal, got %v", fixture.budget, err)
			}
			return allocs
		}
		few, many := measure(fixture.few), measure(fixture.many)
		t.Logf("budget=%d: 4 keys=%.0f allocations, 16000 keys=%.0f allocations", fixture.budget, few, many)
		if many > few+1 {
			t.Errorf("allocations grow with unrelated keys: few=%.0f many=%.0f", few, many)
		}
	}
}

func TestCodexSessionEvidenceBudget(t *testing.T) {
	t.Parallel()
	history := `["` + strings.Repeat("h", maxCapabilityResponseBytes) + `"]`
	envelope := `{"messages":` + history + `}`
	for _, tc := range []struct {
		name, payload string
		want          bool
	}{
		{"array", envelope, true},
		{"escaped exact history key", `{"\u006d\u0065\u0073\u0073\u0061\u0067\u0065\u0073":` + history + `}`, true},
		{"escaped wrong-case history key", `{"m\u0045ssages":` + history + `}`, false},
		{"escaped history contents", `{"before":{"text":"\"}],[\\","array":[true,false,null,1.2]},"messages":["\"\\\u0061` + strings.Repeat("h", maxCapabilityResponseBytes) + `"],"after":42}`, true},
		{"quoted unrelated key", `{"mess\"ages":` + history + `}`, false},
		{"exact non-history budget", envelope + strings.Repeat(" ", maxCapabilityResponseBytes-len(`{"messages":}`)), true},
		{"one exterior byte over", envelope + strings.Repeat(" ", maxCapabilityResponseBytes-len(`{"messages":}`)+1), false},
		{"metadata before history", `{"extra":"` + strings.Repeat("m", maxCapabilityResponseBytes) + `","messages":` + history + `}`, false},
		{"metadata after history", `{"messages":` + history + `,"extra":"` + strings.Repeat("m", maxCapabilityResponseBytes) + `"}`, false},
		{"string is not history", `{"messages":"` + strings.Repeat("h", maxCapabilityResponseBytes) + `"}`, false},
		{"object is not history", `{"messages":{"text":"` + strings.Repeat("h", maxCapabilityResponseBytes) + `"}}`, false},
		{"nested history", `{"nested":` + envelope + `}`, false},
		{"case-sensitive history key", `{"Messages":` + history + `}`, false},
		{"duplicate history counts earlier bytes", `{"messages":` + history + `,"messages":[]}`, false},
		{"duplicate history last array", `{"messages":[],"mess\u0061ges":` + history + `}`, true},
		{"duplicate history last non-array", `{"messages":` + history + `,"messages":null}`, false},
		{"malformed array", `{"messages":` + history[:len(history)-1] + `,]}`, false},
		{"malformed string escape", `{"messages":["\q` + strings.Repeat("h", maxCapabilityResponseBytes) + `"]}`, false},
		{"top-level array", `[` + history + `]`, false},
		{"top-level null", `null` + strings.Repeat(" ", maxCapabilityResponseBytes), false},
		{"trailing document", envelope + `{}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := codexSessionBudget([]byte(tc.payload)); (err == nil) != tc.want {
				t.Fatalf("budget accepted=%v want=%v error=%v", err == nil, tc.want, err)
			}
		})
	}
	adapter := AdapterEvidence{Command: "adapter"}
	for _, parse := range []func([]byte, AdapterEvidence, SelectionRetention) (SelectionCapabilities, error){ParseSessionCapabilitySnapshot, ParseSessionConfigOptions} {
		_, err := parse([]byte(envelope), adapter, SelectionRetention{})
		if err == nil || !strings.Contains(err.Error(), string(CapabilityIssueResponseTooLarge)) {
			t.Fatalf("generic full-response limit changed: %v", err)
		}
	}
}
