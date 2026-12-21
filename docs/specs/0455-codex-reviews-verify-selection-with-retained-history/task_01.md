---
task: task_01
spec: 0455-codex-reviews-verify-selection-with-retained-history
status: pending
type: backend
complexity: medium
---

# Task 01: Verify Codex selection with retained review history

## Overview

Repair the Codex named-session response budget and exercise the two Pre-PR Review paths with existing fake ACPX subprocess fixtures.

## Requirements

1. MUST apply the budget and validation in the TechSpec's Interfaces to Codex final readback and continued-session preparation. Count every non-history byte, retain strict whole-document JSON checks and preserve the generic runtime and `set` reply limits.
2. MUST preserve the existing record, thread, model, effort, desired effort and prompt stream validations. Leave the final proof terminal on failure.
3. MUST exercise both final readback after one prompt and preparation of a continued session carrying a large valid `messages` array. Generate the array in the subprocess, assert it exceeds the prior limit, and observe the receipts and prompt counts.
4. MUST exercise malformed JSON, large non-history evidence and selection mismatch. Preserve the existing rejection controls. Demonstrate the positive regression on the old implementation before applying the fix and record the failure it reaches.
5. MUST keep raw session data out of test fixtures, diagnostics and artifacts. Use synthetic history and the published shape independently documented in the repository reference.

## Subtasks

- [ ] Reproduce the old rejection with a synthetic full session response.
- [ ] Correct the budget in the two explicit-effort Codex readers.
- [ ] Prove both receipt paths and the fail-closed controls.

## Acceptance Criteria

- [ ] A first prompt and a prompt on the same continued session produce matching receipts while the fake ACPX returns valid JSON above 1 MiB.
- [ ] An invalid response, oversized metadata and mismatched selection still fail. A final refusal posts no extra prompt.
- [ ] The diff is limited to the declared adapter and test sources. The generic snapshot parser contract and other runtimes continue to use their full-response limit.

## Context

- interface: `internal/agent/codex_effort.go`
- interface: `internal/agent/codex_effort_test.go`
- interface: `internal/agent/selection_capabilities.go`

## Consumers

None. The Task repairs the adapter's internal readback and uses the existing command, public interface and receipt formats.

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/agent -run '^TestCodexReviewSelectionWithLargeHistory$' > "$f" 2>&1 || { cat "$f"; exit 1; }; cat "$f"; grep -q -- '--- PASS: TestCodexReviewSelectionWithLargeHistory ' "$f"` — expected: the named regression and its process cases pass.

## References

- [_prd.md](./_prd.md) → Core Feature 1, Core Feature 2, Success Metric 1, Success Metric 2.
- [_techspec.md](./_techspec.md) → Interfaces and Testing Approach.
- [ACPX named session JSON](../../references/acpx-named-session-json.md).
