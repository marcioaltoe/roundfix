---
task: task_04
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
status: completed
type: backend
complexity: high
---

# Task 04: Correct stale lifecycle and failure handling

## Overview

Correct the three round-2 findings at review `2536ece6` together, using Interfaces 3–5 and the second-recovery controls in the amended TechSpec. Keep the established implementation and prior evidence intact while proving the correction at observer and process boundaries.

## Requirements

1. MUST enforce lifecycle request generation eligibility: a delayed acknowledgement from a superseded generation cannot switch the established identity or advance its generation, including reused IDs. Matching later readback cannot repair the stale response or yield an applied receipt.
2. MUST give typed infrastructure exit failure precedence when a parsed prompt result competes with a protocol stream error or provider error, including exit 4. Preserve cancellation precedence, useful original normal process, protocol and provider errors, the legitimate parsed nonzero transport outcome, and the supported read-only outcome.
3. MUST report selection rejection with its stage, validated bounded selection context and typed error code; never expose adapter-supplied raw rejection text. A synthetic marker in that text must be absent from the public error and receipt while the rejection remains observable.
4. MUST add offline hermetic top-level tests named with the `TestCodexSelectionSecondRecovery` prefix. Demonstrate the three negative controls on source `0b4098be` and their success after correction, including separate competing protocol and provider errors. Assert one submitted prompt, no re-prompt and no receipt for each failure. Preserve all prior positive and negative controls, including valid resume/load, stable identity, fresh replacement, delayed option rejection, parsed nonzero and read-only outcomes, cancellation, original failures, selection and receipts.
5. MUST confine implementation and test changes to the four existing ordinary paths in Context. No new exposed contract, protected path, configuration change, live service, credential or host configuration is needed. The task's verification runs from the checkout without historical Git state; record the separate red-control evidence against `0b4098be` without making that history a test dependency.

## Subtasks

- [ ] Correct lifecycle generation eligibility and exercise stale acknowledgements.
- [ ] Correct infrastructure failure precedence and exercise both competing errors.
- [ ] Bound selection rejection diagnostics and exercise the synthetic marker.
- [ ] Preserve and exercise prior controls and record red-to-green evidence.

## Acceptance Criteria

- [ ] A stale lifecycle response cannot change established identity or produce a receipt, even with apparently matching readback; valid lifecycle and replacement controls continue to pass.
- [ ] A parsed result with exit 4 and either a competing protocol or provider failure returns the typed infrastructure failure without a receipt; cancellation, legitimate parsed transport and read-only outcomes and original useful errors remain intact.
- [ ] Selection rejection exposes typed code and safe bounded context, and neither public error nor receipt contains the synthetic raw rejection marker. Every failed proof or error submits one prompt, does not repeat it and emits no receipt.
- [ ] The three controls demonstrate failure on `0b4098be` and pass after correction; previous correction tests, prompt selection matrix and full agent package pass offline.

## Context

- interface: `internal/agent/codex_effort.go`
- interface: `internal/agent/codex_effort_test.go`
- interface: `internal/agent/acpx_runner.go`
- interface: `internal/agent/acpx_runner_test.go`

## Consumers

None. Existing runner and event contracts remain unchanged.

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' 0; go test -count=1 -v ./internal/agent > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -qE -- '^--- PASS: TestCodexSelectionSecondRecovery[^ /]* ' "$f" || { printf '%s\n' 'Missing top-level PASS for TestCodexSelectionSecondRecovery' >&2; exit 1; }; grep -qE -- '^--- PASS: TestCodexSelectionProofCorrection[^ /]* ' "$f" || { printf '%s\n' 'Missing top-level PASS for TestCodexSelectionProofCorrection' >&2; exit 1; }; grep -q -- '^--- PASS: TestCodexPromptSelection ' "$f" || { printf '%s\n' 'Missing top-level PASS for TestCodexPromptSelection' >&2; exit 1; }` — expected: the full agent package passes and each named test or prefix has an explicit top-level PASS.

## References

- `_prd.md` → Goals 1 and 2, Core Features 1 and 2, Success Metrics 1 and 2
- `_techspec.md` → Interfaces 3–5, Testing Approach, Build Order 3, API Contracts
- [Measured replacement](measurement.md)

## Result

Skills loaded: implement-task, coding-guidelines, systematic-debugging, no-workarounds, golang-error-handling, golang-testing, testing-boss, tech-writer, evidence-gate.

Implemented the bounded correction for review `2536ece6`. Task status remains Daemon-owned. The only pre-existing changed path was this Task file; its existing status change was preserved. Implementation and tests change only `internal/agent/codex_effort.go`, `internal/agent/acpx_runner.go`, and `internal/agent/codex_effort_test.go`. No public contract, configuration, protected path, other Task, or Task Graph was changed.

Acceptance evidence:

- Lifecycle eligibility: before processing a lifecycle response, require its request generation to equal the current generation. A stale response invalidates proof without changing established identity, advancing generation, or restoring pair evidence. `TestCodexSelectionSecondRecoveryObserver` exercises delayed new/resume/load acknowledgements with both reused and superseded IDs, explicitly checking identity and generation at the response boundary. `TestCodexSelectionSecondRecoveryProcess` exercises all three reused-ID variants with apparently matching final readback available from the process fixture; each returns an error without a receipt.
- Failure precedence: prepared Codex prompts classify infrastructure exits before competing parsed protocol/provider failures, after cancellation handling. Separate process controls for exit 4 with protocol failure, provider failure, and a parsed result alone assert `InfrastructureError`, exit code and original stderr. Additional controls preserve cancellation precedence over each competing error. Prior correction controls retain normal process/authentication errors, original protocol/provider failures, parsed exit-1 transport anomalies, and read-only outcomes.
- Rejection diagnostics: retain only the decoded integer JSON-RPC error code, with the proof stage and validated bounded requested/observed selection fields; omit adapter message text. Separate late set_config_option and set_model rejection controls assert stage, model, effort and code -32001, and absence of `synthetic-private-rejection-marker` from the public error. Every process failure asserts exactly one command and exactly one submitted prompt, retained work and usage, and zero applied receipts; selection proof failures remain outside automatic retry classifications.
- Prior controls: the existing `TestCodexSelectionProofCorrectionObserver`, `TestCodexSelectionProofCorrectionProcess`, and `TestCodexPromptSelection` remain unchanged and were exercised along with the new controls. They cover stable identity, valid resume/load, fresh replacement, delayed option replies/rejections, effective selection, receipts, cancellation and original failure outcomes.

Separate red-control evidence, 2026-12-14:

- Source: `0b4098be9caf72252fefce751a4972c818be3930` (`git rev-parse 0b4098be`). Extracted that revision's `internal/agent/codex_effort.go` and `internal/agent/acpx_runner.go` with `git show` into `/tmp/codex-second-red-l1i1qbt3/`, then mapped only those production files through a Go overlay. The checkout's new regression tests and existing process fixtures were used unchanged. No historical Git lookup is performed by any test.
- Command: `go test -overlay /tmp/codex-second-red-l1i1qbt3/overlay.json -count=1 -run '^TestCodexSelectionSecondRecovery' -v ./internal/agent` — exited 1 as expected; output captured at `/tmp/codex-second-red-l1i1qbt3/red.log`.
- All six stale lifecycle observer controls failed: generation advanced from 2 to 3, and superseded-ID cases also switched established identity. All three reused-ID process controls incorrectly accepted the failure and emitted an applied receipt despite stale acknowledgement evidence and matching readback.
- Exit 4 with a competing protocol error returned `BatchFailureError` with the protocol diagnostic; exit 4 with a competing provider error returned `BatchFailureError` with the provider failure. Exit 4 with only a parsed result incorrectly succeeded and emitted a receipt. The two cancellation controls already passed on the source.
- Both late selection rejection controls failed because the public error contained the synthetic raw marker alongside code -32001.

Checks against the correction:

- `go test -count=1 -run '^TestCodexSelectionSecondRecovery|^TestCodexSelectionProofCorrection|^TestCodexPromptSelection$' ./internal/agent` — exit 0, package passed (19.358s).
- Final whole affected test unit: `go test -count=1 ./internal/agent` — exit 0, package passed (21.063s), after the last implementation/test edit.
- `git diff --check` — exit 0.
- The first sandboxed red-control attempt could not write the existing Go cache. Test runs then used approved access to that cache; no cache environment override or host configuration change was made. All behavior was exercised offline through the existing local process harness, without services or credentials.

The Task's declared Verification command and repository gates were not run; the Daemon owns those checks and settlement. No commit, push, pull request, or cross-project message was made. No decision or follow-up is needed for this slice.
