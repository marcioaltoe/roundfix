package agent

import (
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
	if len(output) > maxCapabilityResponseBytes || json.Unmarshal([]byte(output), &raw) != nil {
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
	if state.id != saved.id || !state.matches(a) || state.desired != a.ReasoningValue {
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
	return &codexPromptEvidence{initial: state, assignment: a, pending: map[string]codexRPCRequest{}, states: map[string]codexSelectionState{state.id: state}}, nil
}

type codexRPCRequest struct{ method, id string }

type codexPromptEvidence struct {
	initial           codexSelectionState
	assignment        SelectionAssignment
	pending           map[string]codexRPCRequest
	seen              map[string]bool
	states            map[string]codexSelectionState
	prompted          string
	requests, prompts int
	proven, result    bool
	invalid           bool
}

func (proof *codexPromptEvidence) observe(m acpxJSONRPCMessage) {
	if proof == nil {
		return
	}
	var params struct {
		ID     string `json:"sessionId"`
		Update struct {
			Kind    string                   `json:"sessionUpdate"`
			Options []acpSelectOptionPayload `json:"configOptions"`
		} `json:"update"`
	}
	_ = json.Unmarshal(m.Params, &params)
	key := string(m.ID)
	if m.Method == "session/update" {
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
		case "session/new", "session/resume", "session/load", "session/set_config_option", "session/set_model", "session/prompt":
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
			proof.pending[key] = codexRPCRequest{method: m.Method, id: params.ID}
			if m.Method == "session/set_config_option" || m.Method == "session/set_model" {
				delete(proof.states, params.ID)
			}
			if m.Method == "session/prompt" {
				proof.prompts++
				proof.prompted = params.ID
				state, ok := proof.states[params.ID]
				proof.proven = ok && state.matches(proof.assignment) && boundedCapabilityID(params.ID) && len(proof.pending) == 1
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
	delete(proof.pending, key)
	if request.method == "session/prompt" {
		var result struct {
			Stop string `json:"stopReason"`
		}
		proof.result = m.Error == nil && json.Unmarshal(m.Result, &result) == nil && result.Stop != ""
		return
	}
	if m.Error != nil {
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
	if json.Unmarshal(m.Result, &result) != nil {
		delete(proof.states, request.id)
		return
	}
	id := request.id
	if request.method == "session/new" {
		id = result.ID
		clear(proof.states)
	} else if result.ID != "" && result.ID != id {
		proof.invalid = true
		return
	}
	if !boundedCapabilityID(id) {
		proof.invalid = true
		return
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
		return codexSelectionError("prompt stream identity or effective pair")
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
	return fmt.Errorf("%w: requested model %q effort %q, observed model %q effort %q", codexSelectionError(stage), assignment.AdapterModel, assignment.ReasoningValue, state.model, state.effort)
}
