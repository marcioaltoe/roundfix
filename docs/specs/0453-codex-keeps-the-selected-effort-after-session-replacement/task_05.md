---
task: task_05
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
status: pending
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
