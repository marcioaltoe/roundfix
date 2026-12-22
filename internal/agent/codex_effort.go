package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// codexSelectionState binds a complete pair to one named record and ACP thread.
// It contains no raw adapter content and is never persisted.
type codexSelectionState struct {
	record, id, model, effort, desired string
}

func explicitCodexEffort(runtime RuntimeSpec) bool {
	return strings.TrimSuffix(runtime.ID, "-custom") == "codex" && strings.TrimSpace(runtime.ReasoningEffort) != ""
}

func codexSelectionError(stage string) error {
	// Deliberately outside SelectionFailureError and BatchFailureError: submitted
	// work must never become eligible for automatic fallback or resubmission.
	return fmt.Errorf("Codex prompt selection could not be verified during %s", stage)
}

func codexPair(options []acpSelectOptionPayload) (string, string, bool) {
	if len(options) > maxCapabilityOptions {
		return "", "", false
	}
	var model, effort string
	for _, option := range options {
		if option.ID != "model" && option.ID != "reasoning_effort" {
			continue
		}
		issues := newCapabilityIssueSet()
		_, valid := projectSelectCapability(option, SelectionRetention{}, issues)
		if !valid || issues.err() != nil {
			return "", "", false
		}
		value, ok := option.CurrentValue.(string)
		if !ok || !boundedCapabilityValue(value) {
			return "", "", false
		}
		switch option.ID {
		case "model":
			if model != "" {
				return "", "", false
			}
			model = value
		case "reasoning_effort":
			if effort != "" {
				return "", "", false
			}
			effort = value
		}
	}
	return model, effort, model != "" && effort != ""
}

func (s codexSelectionState) matches(a SelectionAssignment) bool {
	return s.model == a.AdapterModel && s.effort == a.ReasoningValue
}

// codexSessionBudget excludes only the encoded top-level messages array. Every
// other byte, including keys, separators and exterior whitespace, costs budget.
func codexSessionBudget(payload []byte) error {
	if len(payload) <= maxCapabilityResponseBytes {
		return nil // The typed reader still validates the whole JSON document.
	}
	if !json.Valid(payload) {
		return newCapabilityEvidenceError(CapabilityIssueMalformedResponse)
	}
	// Validate first, then walk only offsets in the existing buffer. No key or
	// value is retained, and nesting needs only a depth counter, not a stack.
	document := bytes.TrimSpace(payload)
	historySize := 0
	if document[0] == '{' {
		fields := bytes.TrimSpace(document[1:])
		for fields[0] != '}' {
			keyEnd := codexJSONValueEnd(fields)
			key := fields[:keyEnd]
			fields = bytes.TrimSpace(fields[keyEnd:])
			fields = bytes.TrimSpace(fields[1:]) // colon
			valueEnd := codexJSONValueEnd(fields)
			if codexMessagesKey(key) {
				// Match encoding/json's last duplicate key wins behavior.
				historySize = 0
				if fields[0] == '[' {
					historySize = valueEnd
				}
			}
			fields = bytes.TrimSpace(fields[valueEnd:])
			if fields[0] == ',' {
				fields = bytes.TrimSpace(fields[1:])
			}
		}
	} else if !bytes.Equal(document, []byte("null")) {
		return newCapabilityEvidenceError(CapabilityIssueMalformedResponse)
	}
	if len(payload)-historySize > maxCapabilityResponseBytes {
		return newCapabilityEvidenceError(CapabilityIssueResponseTooLarge)
	}
	return nil
}

// codexJSONValueEnd returns the encoded value's end in already validated JSON.
func codexJSONValueEnd(value []byte) int {
	depth := 0
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '"':
			for i++; value[i] != '"'; i++ {
				if value[i] == '\\' {
					i++
				}
			}
			if depth == 0 {
				return i + 1
			}
		case '[', '{':
			depth++
		case ']', '}':
			if depth == 0 {
				return i
			}
			depth--
			if depth == 0 {
				return i + 1
			}
		case ',', ' ', '\t', '\r', '\n':
			if depth == 0 {
				return i
			}
		}
	}
	return len(value)
}

// Only ASCII letters (literal or Unicode-escaped) can spell the exact key.
// Compare in place so even escaped unrelated keys allocate nothing.
func codexMessagesKey(key []byte) bool {
	const name = "messages"
	const hex = "0123456789abcdef"
	i := 1 // opening quote
	for j := 0; j < len(name); j++ {
		if i >= len(key)-1 {
			return false
		}
		if key[i] == name[j] {
			i++
		} else if key[i] == '\\' && i+6 < len(key) && key[i+1] == 'u' &&
			key[i+2] == '0' && key[i+3] == '0' &&
			key[i+4] == hex[name[j]>>4] && key[i+5]|0x20 == hex[name[j]&15] {
			i += 6
		} else {
			return false
		}
	}
	return i == len(key)-1
}

func (runner *ACPXRunner) readCodexSelection(ctx context.Context, runtime RuntimeSpec, session SessionRef, env []string) (codexSelectionState, error) {
	args, err := acpxSessionCapabilityArgs(runtime, session)
	if err != nil {
		return codexSelectionState{}, err
	}
	output, err := runner.runACPXCommandOutputWithEnv(ctx, args, env)
	if err != nil {
		if ctx.Err() != nil {
			return codexSelectionState{}, ctx.Err()
		}
		return codexSelectionState{}, codexSelectionError("sessions show command")
	}
	var raw struct {
		Schema string `json:"schema"`
		Record string `json:"acpxRecordId"`
		ID     string `json:"acpSessionId"`
		ACPX   struct {
			Model   string                   `json:"current_model_id"`
			Options []acpSelectOptionPayload `json:"config_options"`
			Desired map[string]string        `json:"desired_config_options"`
		} `json:"acpx"`
	}
	payload := []byte(output)
	if codexSessionBudget(payload) != nil || json.Unmarshal(payload, &raw) != nil {
		return codexSelectionState{}, codexSelectionError("malformed sessions show")
	}
	model, effort, ok := codexPair(raw.ACPX.Options)
	if raw.Schema != "acpx.session.v1" || !boundedCapabilityID(raw.Record) || !boundedCapabilityID(raw.ID) || !ok || model != raw.ACPX.Model || !boundedCapabilityValue(raw.ACPX.Desired["reasoning_effort"]) {
		return codexSelectionState{}, codexSelectionError("sessions show identity or effective pair")
	}
	return codexSelectionState{record: raw.Record, id: raw.ID, model: model, effort: effort, desired: raw.ACPX.Desired["reasoning_effort"]}, nil
}

func (runner *ACPXRunner) saveCodexPair(ctx context.Context, runtime RuntimeSpec, session SessionRef, a SelectionAssignment, record string, env []string) (codexSelectionState, error) {
	for _, control := range []struct{ key, value string }{{"model", a.AdapterModel}, {a.ReasoningKey, a.ReasoningValue}} {
		args, err := acpxCapabilityResponseArgs(runtime, control.key, control.value, session)
		if err != nil {
			return codexSelectionState{}, err
		}
		output, err := runner.runACPXCommandOutputWithEnv(ctx, args, env)
		if err != nil {
			if ctx.Err() != nil {
				return codexSelectionState{}, ctx.Err()
			}
			return codexSelectionState{}, &SelectionRejectedError{Assignment: a, Operation: "set " + control.key, Err: &CapabilityAcquisitionError{Err: err}}
		}
		var raw struct {
			Action  string                   `json:"action"`
			Record  string                   `json:"acpxRecordId"`
			ID      string                   `json:"acpxSessionId"`
			Model   string                   `json:"modelId"`
			Key     string                   `json:"configId"`
			Value   string                   `json:"value"`
			Options []acpSelectOptionPayload `json:"configOptions"`
		}
		if len(output) > maxCapabilityResponseBytes || json.Unmarshal([]byte(output), &raw) != nil || raw.Record != record || !boundedCapabilityID(raw.ID) {
			return codexSelectionState{}, codexSelectionError("set identity")
		}
		if control.key == "model" {
			if !(raw.Action == "model_set" && raw.Model == a.AdapterModel) && !(raw.Action == "config_set" && raw.Key == "model" && raw.Value == a.AdapterModel) {
				return codexSelectionState{}, codexSelectionError("set model acknowledgement")
			}
			continue
		}
		model, effort, ok := codexPair(raw.Options)
		state := codexSelectionState{record: record, id: raw.ID, model: model, effort: effort, desired: a.ReasoningValue}
		if !ok || raw.Action != "config_set" || raw.Key != a.ReasoningKey || raw.Value != a.ReasoningValue || !state.matches(a) {
			return codexSelectionState{}, codexSelectionError("final effort response pair")
		}
		return state, nil
	}
	return codexSelectionState{}, codexSelectionError("saved pair")
}

func (runner *ACPXRunner) storeCodexSelection(name string, state codexSelectionState) {
	unlock := runner.lockState()
	defer unlock()
	if runner.codexSelections == nil {
		runner.codexSelections = map[string]codexSelectionState{}
	}
	runner.codexSelections[name] = state
}

func (runner *ACPXRunner) prepareCodexPrompt(ctx context.Context, req ACPXPromptRequest, env []string) (*codexPromptEvidence, error) {
	unlock := runner.lockState()
	saved, ok := runner.codexSelections[req.Session]
	a, assigned := runner.sessionSelections[req.Session]
	unlock()
	if req.Inert || !ok || !assigned || !explicitCodexEffort(req.Runtime) {
		return nil, nil
	}
	session := SessionRef{Name: req.Session, WorkDir: req.GitRoot}
	state, err := runner.readCodexSelection(ctx, req.Runtime, session, env)
	if err != nil {
		return nil, err
	}
	if state.record != saved.record {
		return nil, codexSelectionError("changed named record")
	}
	sameThread := state.id == saved.id
	if !sameThread || !state.matches(a) || state.desired != a.ReasoningValue {
		repaired, err := runner.saveCodexPair(ctx, req.Runtime, session, a, saved.record, env)
		if err != nil {
			return nil, err
		}
		state, err = runner.readCodexSelection(ctx, req.Runtime, session, env)
		if err != nil {
			return nil, err
		}
		if state.record != saved.record || state.id != repaired.id || !state.matches(a) || state.desired != a.ReasoningValue {
			return nil, codexPairMismatch("repair readback identity or pair", a, state)
		}
	}
	return &codexPromptEvidence{
		initial: state, assignment: a, liveSnapshot: sameThread && state.id == saved.id,
		pending: map[string]codexRPCRequest{}, states: map[string]codexSelectionState{state.id: state},
	}, nil
}

type codexRPCRequest struct {
	method, id        string
	generation        int
	permissionOptions map[string]bool
}

func codexPermissionOptions(data json.RawMessage, sessionID string) map[string]bool {
	var request struct {
		SessionID *string         `json:"sessionId"`
		ToolCall  json.RawMessage `json:"toolCall"`
		Options   []struct {
			ID   *string `json:"optionId"`
			Name *string `json:"name"`
			Kind *string `json:"kind"`
		} `json:"options"`
	}
	var toolCall struct {
		ID *string `json:"toolCallId"`
	}
	if json.Unmarshal(data, &request) != nil || request.SessionID == nil || *request.SessionID != sessionID || request.Options == nil ||
		json.Unmarshal(request.ToolCall, &toolCall) != nil || toolCall.ID == nil {
		return nil
	}
	offered := make(map[string]bool, len(request.Options))
	for _, option := range request.Options {
		if option.ID == nil || option.Name == nil || option.Kind == nil {
			return nil
		}
		switch *option.Kind {
		case "allow_once", "allow_always", "reject_once", "reject_always":
			offered[*option.ID] = true
		default:
			return nil
		}
	}
	return offered
}

type codexPromptEvidence struct {
	established       string
	generation        int
	initial           codexSelectionState
	assignment        SelectionAssignment
	liveSnapshot      bool
	pending           map[string]codexRPCRequest
	seen              map[string]bool
	states            map[string]codexSelectionState
	prompted          string
	requests, prompts int
	proven, result    bool
	optionError       error
	invalid           bool
}

func (proof *codexPromptEvidence) matchesThread(id string) bool {
	// An already live ACPX thread can send a prompt and acknowledge
	// configuration without another lifecycle exchange.
	return proof.established == id || proof.liveSnapshot && proof.initial.id == id
}

func (proof *codexPromptEvidence) observe(m acpxJSONRPCMessage) {
	if proof == nil {
		return
	}
	var params struct {
		ID       string `json:"sessionId"`
		CWD      string `json:"cwd"`
		ConfigID string `json:"configId"`
		Value    string `json:"value"`
		ModelID  string `json:"modelId"`
		Prompt   []struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			MimeType string `json:"mimeType"`
			Data     string `json:"data"`
		} `json:"prompt"`
		Update struct {
			Kind    string                   `json:"sessionUpdate"`
			Options []acpSelectOptionPayload `json:"configOptions"`
		} `json:"update"`
	}
	key := string(m.ID)
	if m.Method == "session/update" {
		if json.Unmarshal(m.Params, &params) != nil {
			proof.invalid = true
			return
		}
		if params.Update.Kind == "config_option_update" {
			model, effort, ok := codexPair(params.Update.Options)
			if state, exists := proof.states[params.ID]; exists && (!ok || state.model != model || state.effort != effort) {
				delete(proof.states, params.ID)
			}
			if proof.prompts > 0 && params.ID == proof.prompted && (!ok || model != proof.assignment.AdapterModel || effort != proof.assignment.ReasoningValue) {
				proof.invalid = true
			}
		}
		return
	}
	if m.Method != "" {
		switch m.Method {
		case "session/request_permission":
			// ACPX flattens both directions. An adapter permission request
			// can use the same ID as the pending client prompt.
			if request, ok := proof.pending[key]; ok && request.method == "session/prompt" && request.permissionOptions == nil {
				request.permissionOptions = codexPermissionOptions(m.Params, request.id)
				proof.pending[key] = request
			}
		case "session/new", "session/resume", "session/load", "session/set_config_option", "session/set_model", "session/prompt":
			switch m.Method {
			case "session/new", "session/resume", "session/load":
				// Once ACPX attempts a lifecycle change, only the stream
				// can establish the thread. This also covers a failed resume.
				if proof.liveSnapshot && proof.prompts > 0 {
					proof.invalid = true
				}
				proof.liveSnapshot = false
			}
			// Do not retain partially decoded identities: a malformed resume
			// must not suppress its correlated error in readPromptStream.
			if json.Unmarshal(m.Params, &params) != nil || strings.TrimSpace(string(m.Params)) == "null" ||
				(m.Method != "session/new" && !boundedCapabilityID(params.ID)) {
				proof.invalid = true
				return
			}
			if m.Method == "session/set_config_option" && (!boundedCapabilityID(params.ConfigID) || !boundedCapabilityValue(params.Value)) ||
				m.Method == "session/set_model" && !boundedCapabilityID(params.ModelID) {
				proof.invalid = true
				return
			}
			proof.requests++
			if key == "" || key == "null" || len(key) > maxCapabilityIDBytes || len(proof.pending) >= 64 || proof.requests > 128 || len(proof.states) > 16 {
				proof.invalid = true
				return
			}
			if proof.seen[key] {
				proof.invalid = true
				return
			}
			if proof.seen == nil {
				proof.seen = map[string]bool{}
			}
			proof.seen[key] = true
			proof.pending[key] = codexRPCRequest{method: m.Method, id: params.ID, generation: proof.generation}
			if m.Method == "session/set_config_option" || m.Method == "session/set_model" {
				if proof.prompts > 0 {
					proof.invalid = true
				}
				delete(proof.states, params.ID)
			}
			if m.Method == "session/prompt" {
				proof.prompts++
				proof.prompted = params.ID
				state, ok := proof.states[params.ID]
				proof.proven = proof.matchesThread(params.ID) && ok && state.matches(proof.assignment) && boundedCapabilityID(params.ID) && len(proof.pending) == 1
				if proof.prompts != 1 {
					proof.invalid = true
				}
			}
		}
		return
	}
	request, ok := proof.pending[key]
	if !ok {
		return
	}
	if request.method == "session/prompt" {
		var result struct {
			Stop    json.RawMessage `json:"stopReason"`
			Outcome json.RawMessage `json:"outcome"`
		}
		valid := m.Error == nil && json.Unmarshal(m.Result, &result) == nil
		if valid && request.permissionOptions != nil && len(result.Stop) == 0 {
			var outcome struct {
				Kind     *string `json:"outcome"`
				OptionID *string `json:"optionId"`
			}
			if json.Unmarshal(result.Outcome, &outcome) == nil && outcome.Kind != nil &&
				(*outcome.Kind == "cancelled" || *outcome.Kind == "selected" && outcome.OptionID != nil && request.permissionOptions[*outcome.OptionID]) {
				request.permissionOptions = nil
				proof.pending[key] = request
				return
			}
		}
		delete(proof.pending, key)
		var stop string
		proof.result = valid && request.permissionOptions == nil && len(result.Outcome) == 0 &&
			json.Unmarshal(result.Stop, &stop) == nil && stop != "" && request.generation == proof.generation
		return
	}
	delete(proof.pending, key)
	// Lifecycle replies cannot reopen a generation superseded since their
	// request was sent, even when the returned session ID is reused.
	switch request.method {
	case "session/new", "session/resume", "session/load":
		if request.generation != proof.generation {
			proof.invalid = true
			return
		}
	}
	if m.Error != nil {
		if request.method == "session/set_config_option" || request.method == "session/set_model" {
			proof.optionError = fmt.Errorf("acpx selection rejection at %s JSON-RPC code %d", request.method, m.Error.Code)
		}
		if request.method != "session/resume" && request.method != "session/load" {
			proof.invalid = true
		}
		delete(proof.states, request.id)
		return
	}
	var result struct {
		ID      string                   `json:"sessionId"`
		Options []acpSelectOptionPayload `json:"configOptions"`
	}
	if json.Unmarshal(m.Result, &result) != nil || strings.TrimSpace(string(m.Result)) == "null" {
		proof.invalid = true
		delete(proof.states, request.id)
		return
	}
	id := request.id
	if request.method == "session/new" {
		id = result.ID
	} else if result.ID != "" && result.ID != id {
		proof.invalid = true
		return
	}
	if !boundedCapabilityID(id) {
		proof.invalid = true
		return
	}
	switch request.method {
	case "session/new", "session/resume", "session/load":
		// Every eligible acknowledgement starts a generation, even when new reuses
		// an ID. Only the first successful resume/load can reuse the live
		// snapshot; subsequent lifecycle changes require fresh pair evidence.
		stable := proof.generation == 0 && request.method != "session/new" && id == proof.initial.id
		proof.generation++
		proof.established = id
		if !stable {
			clear(proof.states)
		}
		if proof.prompts > 0 {
			proof.invalid = true
		}
	default:
		if !proof.matchesThread(id) || request.generation != proof.generation {
			proof.invalid = true
			return
		}
	}
	if result.Options != nil {
		model, effort, ok := codexPair(result.Options)
		if !ok {
			delete(proof.states, id)
			return
		}
		proof.states[id] = codexSelectionState{id: id, model: model, effort: effort}
	}
}

func (proof *codexPromptEvidence) streamProven() bool {
	return !proof.invalid && proof.prompts == 1 && proof.proven && proof.result
}

func (runner *ACPXRunner) verifyCodexPrompt(ctx context.Context, req ACPXPromptRequest, env []string, proof *codexPromptEvidence) error {
	if !proof.streamProven() {
		failure := codexPairMismatch("prompt stream identity or effective pair", proof.assignment, proof.states[proof.prompted])
		if proof.optionError != nil {
			return fmt.Errorf("%w: %v", failure, proof.optionError)
		}
		return failure
	}
	final, err := runner.readCodexSelection(ctx, req.Runtime, SessionRef{Name: req.Session, WorkDir: req.GitRoot}, env)
	if err != nil {
		return err
	}
	if final.record != proof.initial.record || final.id != proof.prompted || !final.matches(proof.assignment) || final.desired != proof.assignment.ReasoningValue {
		return codexPairMismatch("final sessions show identity or effective pair", proof.assignment, final)
	}
	runner.storeCodexSelection(req.Session, final)
	return nil
}

func codexPairMismatch(stage string, assignment SelectionAssignment, state codexSelectionState) error {
	return fmt.Errorf("%w: requested model %q effort %q, observed model %q effort %q", codexSelectionError(stage), codexDiagnosticValue(assignment.AdapterModel), codexDiagnosticValue(assignment.ReasoningValue), codexDiagnosticValue(state.model), codexDiagnosticValue(state.effort))
}

// Diagnostic context must come only from validated selection fields.
func codexDiagnosticValue(value string) string {
	if !boundedCapabilityValue(value) {
		return "missing or invalid"
	}
	return value
}
