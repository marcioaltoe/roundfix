---
task: task_03
spec: 0455-codex-reviews-verify-selection-with-retained-history
status: pending
type: backend
complexity: medium
---

# Task 03: Bound the memory used to find history

## Overview

Pre-PR Review finding F1 at `60773ea2` identified a map allocation per distinct top-level key in the oversized-session budget check. A response can consume that memory before the cap rejects it. Correct the shared budget check used by both Codex readback paths.

## Requirements

1. MUST examine the JSON in the existing byte slice, without materializing a map or slice of unrelated keys or making another complete copy of the message history. Use the standard library's whole-document validation with a bounded-memory walk of the top-level fields if needed. The existing ACPX process still buffers its stdout.
2. MUST retain the exact top-level `messages` array exclusion and the 1 MiB cap on every other byte. Preserve the malformed/trailing JSON, nested, wrong-case, duplicate, non-array, exact bound, and one-byte-over controls already present. Quote and escape handling must allow valid JSON. Do not change the receipt or refusal behavior.
3. MUST add `TestCodexSessionEvidenceBudgetDoesNotRetainOtherKeys`. Prepare deterministic synthetic JSON outside the measurement and compare the budget check's allocations for large responses with few and many unrelated fields. Prove the old implementation allocates per key and that the corrected implementation holds the allocation count independent of those keys. Prove correct acceptance near the cap and refusal above it with history present.
4. MUST run the existing process regression as a focused check after the final edit and record the literal results and the old failure in `## Result`.

## Subtasks

- [ ] Reproduce the allocation growth in the old implementation.
- [ ] Read the history array's encoded length without retaining unrelated keys.
- [ ] Verify the allocation control and existing session budget and prompt regressions.

## Acceptance Criteria

- [ ] Unrelated keys no longer cause allocations that scale with their count during the budget check.
- [ ] Large valid history still permits both Codex prompt paths, and the exact byte cap and malformed or mismatched refusal controls still hold.

## Context

- interface: `internal/agent/codex_effort.go`
- interface: `internal/agent/codex_effort_test.go`

## Consumers

None. The correction changes a private response-budget implementation and preserves its observable contract.

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/agent -run '^(TestCodexSessionEvidenceBudgetDoesNotRetainOtherKeys|TestCodexSessionEvidenceBudget|TestCodexReviewSelectionWithLargeHistory)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; cat "$f"; for t in TestCodexSessionEvidenceBudgetDoesNotRetainOtherKeys TestCodexSessionEvidenceBudget TestCodexReviewSelectionWithLargeHistory; do grep -q -- "--- PASS: $t " "$f" || exit 1; done` — expected: all three named tests pass.

## References

- [_prd.md](./_prd.md) → Core Feature 2 and Success Metric 2.
- [_techspec.md](./_techspec.md) → Interfaces and Build Order.
