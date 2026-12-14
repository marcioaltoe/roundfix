---
task: task_05
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
status: completed
type: backend
complexity: high
---

# Task 05: Correct competing outcomes and selection diagnostics

## Overview

Implement the third and final recovery for review `afa5266e` using TechSpec Interfaces 6–7. Preserve the established selection proof and prior controls while resolving competing outcomes and protecting selection rejection diagnostics.

## Requirements

1. MUST apply the complete outcome precedence in Interface 6 to prepared Codex prompts: true cancellation, including exit 130, wins; typed infrastructure exits, timeout exit 3 and permission exit 5 win over parsed results and correlated protocol or provider failures, subject only to the exact read-only exception. Preserve existing typed outcomes, diagnostics, retained work and usage, and never issue a receipt or resubmit work on failure.
2. MUST allow the exit-5 exception only for a parsed `end_turn` on a non-inert read-only request with no competing correlated protocol or provider failure. Require selection proof before the existing permission-refused success and receipt. Exercise non-read-only, inert, non-`end_turn` and both competing-failure boundaries.
3. MUST retain correlated protocol and provider failures for remaining exits even with a parsed result; retain the supported parsed exit-1 transport anomaly when no such failure competes, other nonzero and non-exit wait failure routing, and zero-exit requirements for a valid parsed result and selection proof. Preserve infrastructure exit 4, ordinary failures and cancellation.
4. MUST handle rejected `set_model` and `set_config_option` responses before a parsed prompt result with the existing failure type and routing, an observable safe selection step and numeric error code. In the prepared flow, prevent a synthetic marker in adapter response and stderr from appearing in the public error, structured protocol failure description or emitted events; do not log real response material. Preserve ordinary authentication, prompt and provider diagnostics.
5. MUST add offline hermetic top-level tests named with the `TestCodexSelectionThirdRecovery` prefix. Demonstrate timeout and permission red controls with parsed results and valid proof, and both pre-result option rejection red controls with synthetic markers in response and stderr, against `afa5266e`; demonstrate green on the correction. Cover each timeout and permission exit with competing protocol and provider failures and true cancellation against each, all exception boundaries, retained work and usage where present, exactly one submitted prompt, no retry and no receipt on every failure. The verification must not depend on historical Git state; record separate red evidence.
6. MUST run the identical earlier regression matrices and preserve all prior positive and negative controls, including the effective model and effort proof for the actually prompted replacement session, valid lifecycle and replacement, delayed option replies and rejection, read-only and parsed transport outcomes, cancellation, original failures and receipts. Confine implementation and test changes to the four existing ordinary paths in Context; change no configuration or protected path.

## Subtasks

- [ ] Implement and exercise outcome precedence and exact read-only exception boundaries.
- [ ] Sanitize both pre-result selection rejection operations across public diagnostic surfaces.
- [ ] Record independent red controls and green results with prompt, receipt, work and usage assertions.
- [ ] Preserve and run both earlier matrices and the prompted replacement selection proof.

## Acceptance Criteria

- [ ] Timeout and permission exits with parsed results and valid proof fail with their existing typed outcomes and no receipt, including separate competing protocol and provider failures; true cancellation wins in each competing case.
- [ ] Only the exact read-only `end_turn` exception can succeed after selection proof; all specified boundary and competing-failure cases fail without a receipt. Infrastructure, parsed exit-1, zero-exit, other wait and ordinary failure outcomes retain their specified behavior.
- [ ] Both pre-result selection rejections retain their failure routing, safe step and numeric code, with the synthetic response and stderr marker absent from public errors, structured protocol descriptions and emitted events. Each failure retains work and usage where present, submits one prompt, does not retry and has no receipt.
- [ ] The new red controls fail on `afa5266e` and pass on the correction; both identical earlier matrices, prompted replacement model and effort proof, and full agent package pass offline. Implementation and tests change only the four paths in Context.

## Context

- interface: `internal/agent/codex_effort.go`
- interface: `internal/agent/codex_effort_test.go`
- interface: `internal/agent/acpx_runner.go`
- interface: `internal/agent/acpx_runner_test.go`

## Consumers

None. Existing runner and event contracts remain unchanged.

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' 0; go test -count=1 -v ./internal/agent > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -qE -- '^--- PASS: TestCodexSelectionThirdRecovery[^ /]* ' "$f" || { printf '%s\n' 'Missing top-level PASS for TestCodexSelectionThirdRecovery' >&2; exit 1; }; grep -qE -- '^--- PASS: TestCodexSelectionSecondRecovery[^ /]* ' "$f" || { printf '%s\n' 'Missing top-level PASS for TestCodexSelectionSecondRecovery' >&2; exit 1; }; grep -qE -- '^--- PASS: TestCodexSelectionProofCorrection[^ /]* ' "$f" || { printf '%s\n' 'Missing top-level PASS for TestCodexSelectionProofCorrection' >&2; exit 1; }; grep -q -- '^--- PASS: TestCodexPromptSelection ' "$f" || { printf '%s\n' 'Missing top-level PASS for TestCodexPromptSelection' >&2; exit 1; }` — expected: the full agent package passes and each named prefix and exact test has an explicit top-level PASS.

## References

- `_prd.md` → Goals 1 and 2, Core Features 1 and 2, Success Metrics 1 and 2
- `_techspec.md` → Interfaces 3–7, Testing Approach, Build Order 4, API Contracts
- [Measured replacement](measurement.md)

## Result

Skills loaded: implement-task, coding-guidelines, systematic-debugging, no-workarounds, golang-error-handling, golang-testing, testing-boss, tech-writer, evidence-gate.

Implemented the assigned outcome and diagnostic correction. Task status remains Daemon-owned. The task record already differed from HEAD at entry; no existing frontmatter or checklist was changed by this implementation.

- Acceptance criterion 1: prepared prompts resolve cancellation first, then typed infrastructure, timeout and permission exits, before parsed results or competing stream failures. `TestCodexSelectionThirdRecoveryOutcomes` exercises 48 combinations of exits 0/1/2/3/4/5/7/130, clean/protocol/provider streams, and read-write/read-only access. Failure assertions check original typed exits and diagnostics, retained work and 42 tokens, exactly one submitted prompt and zero receipts. `TestCodexSelectionThirdRecoveryContextCancellation` adds six event-triggered context cancellations after parsed results, against exits 3 and 5 with each competing stream outcome; cancellation retains work and usage and emits no receipt.
- Acceptance criterion 2: exit 5 can succeed only for non-inert read-only `end_turn` without competing stream failure. The existing permission-refused status and result now follow successful selection verification. `TestCodexSelectionThirdRecoveryPermissionBoundaries` rejects non-`end_turn`, inert, missing-result and invalid-proof cases; the outcome matrix covers read-write and both competing-failure boundaries, permitted exit-1 transport anomalies, zero-exit success and stream failures, infrastructure and ordinary failures. Earlier proof matrices retain zero-exit missing/malformed proof coverage. Inspection confirms non-exit wait errors still use `wait for acpx prompt: %w`; no test-only wait hook was introduced.
- Acceptance criterion 3: correlated selection rejection responses are replaced with safe operation and numeric-code context before protocol collection, stdout capture, logging or event handling. Pre-result rejection stderr is replaced with that same safe context. Existing batch versus no-output selection failure routing is retained. `TestCodexSelectionThirdRecoveryRejections` covers both operations, exits 0 and 1, and work present/absent (eight cases), asserting safe step and code -32001, marker absence in public errors, protocol descriptions, event payloads and Agent logs, retained work and usage, one submitted prompt, no retry and no receipt. Ordinary authentication, prompt and provider diagnostics remain covered by the unchanged earlier matrices.
- Acceptance criterion 4: tests use existing offline fake-acpx fixtures and contain no historical Git dependency. Earlier `TestCodexSelectionProofCorrection*`, `TestCodexSelectionSecondRecovery*` and `TestCodexPromptSelection` tests were left unchanged, including their prompted replacement model/effort and receipt controls. Implementation/test mutations are confined to `internal/agent/acpx_runner.go`, `internal/agent/codex_effort.go` and `internal/agent/codex_effort_test.go`; the fourth allowed path needed no edit. No configuration or protected path changed.

Separate red evidence (2026-12-14):

- Before production edits, `git diff afa5266e -- internal/agent/acpx_runner.go internal/agent/codex_effort.go` was empty. `go test ./internal/agent -run '^TestCodexSelectionThirdRecovery' -count=1` exited 1: clean parsed timeout and read-write permission results returned nil and emitted a receipt; protocol/provider competitors replaced timeout/permission classification; both option rejections exposed the synthetic marker. Output: `/tmp/task05-red.log`.
- Independently exported both production files from `afa5266e` with `git show` into `/tmp/task05-red-runner.go` and `/tmp/task05-red-effort.go`. `/tmp/task05-red-overlay.json` maps only their absolute production paths to these files, retaining the new tests from this worktree. `go test -overlay /tmp/task05-red-overlay.json ./internal/agent -run '^TestCodexSelectionThirdRecovery(Outcomes|Rejections)$' -count=1` exited 1, independently reproducing the timeout, permission and both rejection defects. Output: `/tmp/task05-reviewed-red.log`.
- The first added exit-zero/no-output rejection fixture inadvertently contained an empty protocol line; the whole-package check exposed that unrelated parse error. Removed that line from the fixture. With the final fixture, `go test -overlay /tmp/task05-red-overlay.json ./internal/agent -run '^TestCodexSelectionThirdRecoveryRejections$' -count=1` still exited 1 for both operations at exits 0 and 1: public diagnostics and logs exposed the marker, and safe structured context was absent or exposed the marker. Output: `/tmp/task05-reviewed-rejections-red.log`. This separate replay uses historical source only for red evidence; normal tests do not access Git.

Green implementation checks:

- `go test ./internal/agent -run '^TestCodexSelectionThirdRecovery' -count=1`: passed after outcome, cancellation and diagnostic correction (`/tmp/task05-third-final.log`).
- `go test ./internal/agent -run '^TestCodexSelection(ThirdRecovery|SecondRecovery|ProofCorrection)|^TestCodexPromptSelection$' -count=1`: passed, including both identical earlier matrices and the original prompted-session selection matrix (`/tmp/task05-matrices.log`).
- `go test ./internal/agent -run '^TestCodexSelectionThirdRecoveryRejections$' -count=1`: passed with all eight final rejection fixtures (`/tmp/task05-rejections-final.log`).
- Final whole affected test unit, after the last source/test edit: `go test ./internal/agent -count=1`: passed, `ok roundfix/internal/agent 25.312s` (`/tmp/task05-package-final.log`). This includes every new and earlier test without a name filter.
- `gofmt` applied to the three changed Go files; `git diff --check`: passed. Go checks required sandbox escalation to use the existing build cache; no cache configuration was changed. The first sandboxed attempt failed on the read-only cache before executing tests.

The declared Verification command and repository Verification were not run; the Daemon owns those checks and settlement. No commit, push, pull request or cross-project message was made. No decision or follow-up outside this slice is required.
