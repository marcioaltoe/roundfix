---
task: task_01
spec: 0455-codex-reviews-verify-selection-with-retained-history
status: completed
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

## Result

Skills loaded: implement-task, coding-guidelines, golang-error-handling, golang-safety, golang-structs-interfaces, golang-testing, testing-boss, no-workarounds, systematic-debugging, tech-writer, evidence-gate.

Implemented the Codex explicit-effort session budget in both final readback and capability observation during continued-session preparation. The private size-only JSON reader excludes only the encoded top-level `messages` array; keys, separators, exterior whitespace and every other value remain charged against the existing 1 MiB cap. It retains no message contents. Typed metadata decoding and all existing identity, model, effective effort, desired effort and prompt-stream checks remain in place. The generic exported snapshot parser, other runtime paths and full-size `set` reply checks retain their limits.

Acceptance evidence:

- First and continued review: `TestCodexReviewSelectionWithLargeHistory/stable-large` generates its history inside the fake ACPX subprocess using the independently documented `acpx.session.v1` envelope in `docs/references/acpx-named-session-json.md`. Its response is 1,180,166 bytes, including a 1,179,701-byte encoded history array, with both sizes asserted above the prior cap. It checks the complete receipt tuple on each turn, the same ACP thread, exactly two submitted prompt bodies and exactly two prompt subprocess calls. Between turns it clears runner state and prepares the retained named session again, exercising capability observation before the continued prompt.
- Refusals: process cases reject malformed history, trailing JSON, oversized non-history metadata and valid selection evidence whose effective effort differs from the assignment. Each requires the intended refusal stage, zero receipts, exactly one submitted prompt and one prompt subprocess call, and an error outside both retry/fallback-eligible error types. The mismatch fixture initially duplicated advertised model options, reaching typed validation too early; it was corrected to advertise a valid pair with divergent effort and now reaches `final sessions show` comparison.
- Budget isolation: `TestCodexSessionEvidenceBudget` covers the exact non-history boundary and one byte over, metadata before/after history, string/object pseudo-history, nested and differently cased keys, duplicate fields, malformed arrays and trailing documents. It also checks that both generic parsers still reject full responses above the cap. Process controls confirm the unchanged full-response limit for OpenCode and Codex without explicit effort. Existing rejection controls were preserved and exercised in the full package run.
- Scope and privacy: implementation changes are confined to `internal/agent/codex_effort.go`, `internal/agent/codex_effort_test.go` and `internal/agent/selection_capabilities.go`, plus this required Result record. All generated history is synthetic; the fixture's measurement sidecar contains only byte counts. No real session records, private cache reads or cross-project messages were used. The Task status was already `in_progress` on entry and was left unchanged.

Commands and outcomes:

- Before the production fix: `rtk proxy go test -count=1 ./internal/agent -run '^TestCodexReviewSelectionWithLargeHistory$/^stable-large$'` exited 1 after generating the large synthetic response and reaching `Codex prompt selection could not be verified during malformed sessions show` on the first review's final readback. This was the requested old-implementation regression signal.
- After the initial fix: `rtk proxy go test -count=1 ./internal/agent -run '^TestCodexReviewSelectionWithLargeHistory$/'` exited 0. Subsequent stronger refusal-stage assertions exposed the invalid mismatch fixture described above; the first full-package run exited 1 on that assertion, and the fixture was corrected without weakening validation.
- After the last implementation/test edit: `rtk proxy go test -count=1 ./internal/agent` exited 0 (`ok roundfix/internal/agent`, 14.010s). This is the complete affected Go test unit, including the new regression and existing controls.
- `rtk proxy gofmt -w internal/agent/codex_effort.go internal/agent/codex_effort_test.go internal/agent/selection_capabilities.go` applied formatting; the final test-only edit was formatted again before the successful package run.
- The first sandboxed test invocation could not access the existing external Go cache and ran no tests. Subsequent test commands used approved escalation; only their completed outcomes above count as test evidence.

The authored Verification shell command and repository Verification remain reserved for the Daemon and were not executed. No terminal Task verdict is claimed.
