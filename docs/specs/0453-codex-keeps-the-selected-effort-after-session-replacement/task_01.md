---
task: task_01
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
status: pending
type: backend
complexity: high
---

# Task 01: Preserve and verify the prompted Codex selection

## Overview

Keep the model and effort together across a failed resume. Verify the thread that receives work before reporting success.

## Requirements

1. MUST implement Interfaces 1–4 together, including matching identity between the final effort response and readback on the one allowed repair, replay of the saved pair and proof tied to the prompt request.
2. MUST keep the existing fake acpx harness faithful to sessions show and JSON-RPC ordering. Simulate the observed effect of --model and silent skipping of a saved option. Assert exact arguments and control order as well as the outcome.
3. MUST add TestCodexPromptSelection covering the matrix below through the runner, with temporary state, no network and no real adapter. Keep all unrelated assertions and the existing access and cancellation contracts.

## Subtasks

- [ ] Validate the saved pair and identity for fresh and reused sessions.
- [ ] Scope the argument change and correlate the stream with the final snapshot.
- [ ] Record the effective effort and prevent retry after submission.
- [ ] Exercise the matrix in the existing process harness.

## Acceptance Criteria

- [ ] Built-in and custom Codex preserve high through replacement from low and low through replacement from high. A stable session and a second turn succeed with the actual ID and one observed receipt per prompt.
- [ ] Replay the [acpx 0.24.0 measurement](measurement.md) for Interfaces 1–3. Match the set and sessions show fields, then the strict prompt stream and final readback. Request high with the replacement explicitly starting at low. Without prompt --model, the model response still shows low and the effort response shows high on the prompted replacement ID. The test must ignore machine defaults.
- [ ] Three distinct setup IDs on one record succeed when the last response carries the full pair and matches sessions show. Split evidence across IDs and a changed record fail.
- [ ] Changed ID or selection before submission allows one repair. Further drift, absent ID or invalid evidence yields zero prompts. A successful repair yields exactly one.
- [ ] A rejected or silently skipped effort, wrong model, missing response, unrelated ID, ambiguous prompt or contradictory final snapshot cannot yield success or an applied receipt. A matching stale update cannot mask failure. Output survives and the invocation count stays one, including a parsed result with a nonzero exit.
- [ ] Empty effort, unprepared calls, disposable proof and other runtimes retain their arguments. Errors omit a sentinel placed in raw tool content. Cancellation still stops the operation.

## Context

- interface: `internal/agent/acpx_runner.go`
- interface: `internal/agent/selection_assignment.go`
- interface: `internal/agent/selection_capabilities.go`
- interface: `internal/agent/acpx_runner_test.go`
- creates: `internal/agent/codex_effort.go`
- creates: `internal/agent/codex_effort_test.go`

## Consumers

None. Existing runner and event contracts remain unchanged.

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/agent -run '^TestCodexPromptSelection$' > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -q -- '--- PASS: TestCodexPromptSelection ' "$f"` — expected: exit 0.

## References

- `_prd.md` → Goals 1 and 2, Core Feature 1, Core Feature 2, Success Metric 1, Success Metric 2
- `_techspec.md` → Build Order 1, Implementation Design, Testing Approach
- [Measured replacement](measurement.md)
