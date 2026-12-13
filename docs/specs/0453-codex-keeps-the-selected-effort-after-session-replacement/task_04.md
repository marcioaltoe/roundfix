---
task: task_04
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
status: pending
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
