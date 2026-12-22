---
task: task_03
spec: 0455-codex-reviews-verify-selection-with-retained-history
status: completed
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

## Result

Skills loaded: implement-task, coding-guidelines, golang-safety, golang-testing, no-workarounds, systematic-debugging, testing-boss, evidence-gate, tech-writer.

Replaced the shared budget check's map decode with whole-document `json.Valid` validation and an offset walk over the existing byte slice. The walk retains neither keys nor values, uses a depth counter to skip nested values, and measures only the last exact top-level `messages` array. Literal and Unicode-escaped spellings match the same case-sensitive key. All other bytes, including exterior whitespace and earlier duplicate values, remain charged. Both existing Codex consumers use this shared check; receipt, refusal, typed metadata validation and ACPX stdout buffering are unchanged.

Acceptance evidence:

- Unrelated-key allocation growth: the new deterministic test prepares six responses before measurement, each containing history larger than 1 MiB, with 4 or 16,000 unrelated fields and non-history budgets of 1,048,575, 1,048,576 or 1,048,577 bytes. It measures only the budget check and asserts acceptance below/at the cap and the existing size refusal above it. Before the production change, `rtk proxy go test -count=1 -v ./internal/agent -run '^TestCodexSessionEvidenceBudgetDoesNotRetainOtherKeys$'` exited 1 with the literal results below. After the change, allocations are independent of key count.

  ```text
  budget=1048575: 4 keys=22 allocations, 16000 keys=48154 allocations
  allocations grow with unrelated keys: few=22 many=48154
  budget=1048576: 4 keys=22 allocations, 16000 keys=48154 allocations
  allocations grow with unrelated keys: few=22 many=48154
  budget=1048577: 4 keys=24 allocations, 16000 keys=48156 allocations
  allocations grow with unrelated keys: few=24 many=48156
  --- FAIL: TestCodexSessionEvidenceBudgetDoesNotRetainOtherKeys (0.27s)
  ```

- Budget and syntax preservation: after the final source/test edit and gofmt, `rtk proxy go test -count=1 -v ./internal/agent -run '^TestCodexSessionEvidenceBudget'` exited 0. All 21 budget cases passed, preserving the existing malformed/trailing, nested, wrong-case, duplicate, non-array and exact-bound controls, with additional escaped keys/contents, invalid escape, duplicate last-value and top-level type controls. Literal allocation results:

  ```text
  budget=1048575: 4 keys=0 allocations, 16000 keys=0 allocations
  budget=1048576: 4 keys=0 allocations, 16000 keys=0 allocations
  budget=1048577: 4 keys=2 allocations, 16000 keys=2 allocations
  --- PASS: TestCodexSessionEvidenceBudgetDoesNotRetainOtherKeys (0.16s)
  --- PASS: TestCodexSessionEvidenceBudget (0.05s)
  ok  	roundfix/internal/agent	1.333s
  ```

- Both prompt paths and refusal behavior: after the final source/test edit, `rtk proxy go test -count=1 -v ./internal/agent -run '^TestCodexReviewSelectionWithLargeHistory$'` exited 0. The existing subprocess regression exercised the first prompt and continued preparation/prompt, checked each successful receipt's complete tuple, and checked refusal without fallback or extra prompt. Synthetic responses were 1,180,166 bytes (1,180,165 for mismatch), with 1,179,701 history bytes. Literal results:

  ```text
  --- PASS: TestCodexReviewSelectionWithLargeHistory (0.32s)
      --- PASS: TestCodexReviewSelectionWithLargeHistory/stable-large (0.13s)
      --- PASS: TestCodexReviewSelectionWithLargeHistory/stable-large-malformed (0.05s)
      --- PASS: TestCodexReviewSelectionWithLargeHistory/stable-large-trailing (0.05s)
      --- PASS: TestCodexReviewSelectionWithLargeHistory/stable-large-metadata (0.05s)
      --- PASS: TestCodexReviewSelectionWithLargeHistory/stable-large-mismatch (0.05s)
  PASS
  ok  	roundfix/internal/agent	0.774s
  ```

Completed affected test unit after the final implementation edit: `rtk proxy go test -count=1 ./internal/agent` exited 0, literal output `ok  roundfix/internal/agent 13.613s`. `rtk proxy git -c core.fsmonitor=false diff --check` also exited 0. The first sandboxed test attempt could not access the configured Go build cache (`operation not permitted`); the recorded red/green runs used approved escalation with the existing cache unchanged.

The only pre-existing modified path was this Task file (Daemon-owned status). Changes are limited to the two declared Go files and this Result. Declared Verification and repository settlement gates remain for the Daemon; no terminal Task status or checkbox changes, commits, publication, or cross-project messages were made. No follow-up or decision is needed for this slice.
