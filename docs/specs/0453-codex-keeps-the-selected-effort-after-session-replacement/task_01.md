---
task: task_01
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
status: completed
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

## Result

Implemented the live Codex pair guard and the process-harness regression matrix. Task status remains Daemon-owned.

Skills loaded: implement-task, coding-guidelines, systematic-debugging, no-workarounds, golang-error-handling, golang-structs-interfaces, golang-context, golang-concurrency, golang-testing, testing-boss, evidence-gate, tech-writer.

- Live setup explicitly saves model before effort. The final effort response must carry the complete advertised effective pair and the same named-record identity. Session snapshots retain bounded identity fields; other selection/proof paths retain their existing behavior.
- Each prepared work prompt reads the named session after access setup. One model-then-effort repair is allowed for identity or selection drift, followed by a readback matching the final effort response's ID. Missing identity, changed record and persistent drift stop before submission.
- Only a verified prepared Codex pair omits prompt `--model`. Invocation-local JSON-RPC evidence correlates responses with requests and the actual prompt ID, invalidates superseded or conflicting state, and requires replacement evidence before submission. A final snapshot must independently agree. Successful returns, including parsed nonzero exits and read-only refusals, publish one observed receipt and return the prompted ID.
- Missing or contradictory evidence after submission returns a terminal error outside the retry-eligible selection and batch error types. Work output and usage survive. Raw tool content is excluded from diagnostics.

Acceptance evidence from `TestCodexPromptSelection` in the whole-package run:

1. Both high-from-low and low-from-high replacements exercise built-in and custom Codex. Stable sessions run a second turn and assert the actual ID and two receipts for two prompts.
2. The offline acpx 0.24.0 replay starts the replacement explicitly at the opposite effort, emits the model response with that starting effort, then the effort response with the requested pair before prompting the replacement. The explicit-model control reproduces suppressed effort replay. Exact prompt arguments and successful control order are asserted; no real adapter or network is used.
3. Setup uses distinct initial, model-set and effort-set IDs on one record. Split-pair evidence, a changed set record and a missing set ID are refused.
4. Changed pre-send identity and selection each receive one repair and exactly one prompt. Further identity drift, absent identity and changed record yield zero prompts.
5. Rejected or silently skipped effort, wrong model, missing response, unrelated ID, ambiguous or absent prompt, stale matching updates and contradictory final snapshots yield no applied receipt. Post-send failures retain output and 42 usage tokens, remain outside retry-eligible errors, and have exactly one process prompt invocation. Parsed nonzero exits and read-only permission outcomes are covered in both successful and mismatched cases.
6. Argument-scope cases exercise empty effort, unprepared calls, inert prompts, disposable proof and another runtime. The package's existing cancellation, access and spawn tests also run. A sentinel in raw tool output is absent from every reported matrix error.

Focused checks:

- Initial focused check hit the sandbox's read-only default Go cache; subsequent checks used `GOCACHE=/tmp/roundfix-go-cache` without changing repository configuration.
- `GOCACHE=/tmp/roundfix-go-cache go test ./internal/agent -run '^TestCodexPromptSelection/'`: exercised the regression matrix during implementation; its initial failures exposed failed-resume handling and fixture identity gaps, which were repaired.
- Final test-unit check after the last implementation/test edit: `GOCACHE=/tmp/roundfix-go-cache go test ./internal/agent` — exit 0, `ok roundfix/internal/agent 21.083s`. This includes the full matrix and all existing package tests.
- `git diff --check` — exit 0.
- Declared Task Verification and repository Verification were not run; the Daemon owns them.

Additional ordinary path: `internal/agent/full_access_mode_test.go`. Its snapshot helper now preserves identity and desired-option fields, and its access-call assertions require the initial, pre-prompt and final Codex readbacks. Existing access-mode assertions remain intact.

No cross-project messages, commits, pushes, Task Graph edits or other Task edits were made.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/agent/full_access_mode_test.go`
