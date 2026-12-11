---
task: task_07
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: completed
type: backend
complexity: high
---

# Task 07: Each prompt records its stage and the pre-PR review records its usage outside the Run's total

## Overview

Each prompt's Turn Usage names its stage — Task turn, repair turn, review or QA gate — in the `daemon.token_usage` event, and the pre-PR review records the usage its provider reports in its review record, which the queue's owner journals on the item's Run as `delivery.review_usage`. No row of `run_token_usage` is written for the pre-PR review, so the Run's total and the queue's token ceiling read what they read today. The renderers that print these records come in task_08. The slice is verifiable on its own through the Daemon, review and store tests.

## Requirements

1. MUST make `recordPromptUsage` write the field `stage` in the `daemon.token_usage` payload, one of `task`, `repair`, `review` and `qa`; an event without it, from an older Run, is read by its scope kind (TechSpec Data Models).
2. MUST make `roundfix review` write the usage its runner already returns (`ExecuteResult.Usage`) into its review record as `usage`, with the basis, the counts, the prompts and the reported prompts, and make the queue's owner journal it on the item's implement Run as the Run event `delivery.review_usage` with the round and the usage. No row is written to `run_token_usage` for the pre-PR review (invariant 5), so `DeliveryQueueTokenUsage` and the queue's token ceiling read what they read today (PRD Core Feature 13, ADR-0199).
3. MUST add these tests, each asserting the behavior named: `TestEachPromptRecordsItsStage` in `internal/daemon/token_usage_test.go`, the stage of each prompt; `TestReviewRecordsTheUsageItsRunnerReturns` and `TestThePrePRReviewUsageIsJournaledOnTheItemsRun` in `internal/cli/review_usage_test.go`, the review record's `usage` and the journaled `delivery.review_usage` event; and the store test `TestDeliveryQueueTokenUsageIgnoresThePrePRReviewUsage` in `internal/store/token_usage_test.go`, `DeliveryQueueTokenUsage` returns the same total before and after a pre-PR review usage is journaled. The existing `TestEachPromptRecordsItsUsageWithTheOwnerScope` and `TestDeliveryQueueTokenUsageSumsLinkedRuns` keep passing. No test is renamed or removed.
4. MUST NOT change the schema of the Run Database, write the pre-PR review to `run_token_usage`, change the queue's token ceiling or the Limits, or estimate a cost in currency. MUST NOT change a Governed Path: when a test or guide that pins the changed text is a Governed Path, the Task MUST NOT edit it; it writes a Decision Needed Line that names the path and hands back.

## Subtasks

- [ ] Name the stage of each prompt in `daemon.token_usage`.
- [ ] Record the pre-PR review usage in the review record and journal it as `delivery.review_usage`.
- [ ] Add the stage, review usage and queue total tests.

## Acceptance Criteria

- [ ] Each `daemon.token_usage` event of a new Run carries its `stage`, and an event without it is read by its scope kind.
- [ ] The review record of `roundfix review` carries the `usage` its runner returned, and the queue's owner journals it on the item's implement Run as `delivery.review_usage` with the round.
- [ ] `DeliveryQueueTokenUsage` returns the same total before and after a pre-PR review usage is journaled.

## Context

- instruction: `docs/adr/0198-a-run-counts-the-tokens-its-adapters-report-by-each-reports-own-scope.md`
- creates: `internal/cli/review_usage_test.go`
- interface: `internal/daemon/agent_session_owner.go`
- interface: `internal/daemon/token_usage_test.go`
- interface: `internal/runevent/event.go`
- interface: `internal/cli/review.go`
- interface: `internal/cli/deliver_workflow.go`
- interface: `internal/store/token_usage.go`
- interface: `internal/store/token_usage_test.go`

## Consumers

- The `daemon.token_usage` payload — consumers: `./internal/daemon`, `./internal/cli`
- The review record of `roundfix review` and the `delivery.review_usage` event — consumers: `./internal/cli`
- The token totals the queue's ceiling reads — consumers: `./internal/store`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/daemon ./internal/store > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestEachPromptRecordsItsStage TestEachPromptRecordsItsUsageWithTheOwnerScope TestDeliveryQueueTokenUsageIgnoresThePrePRReviewUsage TestDeliveryQueueTokenUsageSumsLinkedRuns; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestReviewRecordsTheUsageItsRunnerReturns TestThePrePRReviewUsageIsJournaledOnTheItemsRun; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Goals (fifth), User Story 6, Core Feature 12, Core Feature 13, Decisions (2026-12-10, the pre-PR review records its token usage).
- `_techspec.md` → System Architecture 3, Interfaces (invariant 5), Data Models, Testing Approach (Turn Usage), Build Order 3, ADR Alternatives (ADR-0198, ADR-0199), Decisions.
- ADR-0198, ADR-0199.

## Result

Skills loaded: implement-task, coding-guidelines, agentic-cli-design, golang-cli, golang-error-handling, golang-structs-interfaces, golang-testing, testing-boss, systematic-debugging, tech-writer, evidence-gate.

- Prompt stages: added journal-only stage metadata to prompt usage. Task, review and QA scopes supply defaults; Verification Feedback and QA evidence repair prompts explicitly record `repair`. `runevent.TokenUsageStage` resolves legacy events without a stage by scope kind. Coverage: `TestEachPromptRecordsItsStage`, `TestVerificationFeedbackRecordsRepairStage`, and `TestTokenUsageStageReadsLegacyScopes`.
- Review usage: the prompt callback aggregates the provider's basis, token counts, readings, prompts and reported prompts into the persisted review record's `usage`. Unreported counts remain absent, and segmented/fallback prompts accumulate rather than retaining only the last result. The queue owner appends `delivery.review_usage` to the item's implement Run, with the review round; reused review evidence adds no event. Coverage: `TestReviewRecordsTheUsageItsRunnerReturns`, `TestThePrePRReviewUsageIsJournaledOnTheItemsRun`, and `TestReviewUsageKeepsReportedAndUnreportedPromptsApart`.
- Queue totals: pre-PR review usage is written only as a Run event. No schema, usage-row insert, token-ceiling calculation or Limits changed. `TestDeliveryQueueTokenUsageIgnoresThePrePRReviewUsage` compares the full queue usage report before and after journaling review usage, including an unreported implementation prompt.
- Baseline inspection: the initial worktree had only this Task's Daemon-owned status change. The existing prompt event payload lacked stage metadata and the review record had no usage field. That status change is preserved.
- Focused loop: the new daemon and store assertions passed. The CLI fixture initially stopped intentionally with exit 7; a dedicated compiled child now returns review JSON. A subsequent fixture failure exposed that its command context captured environment overrides before the JSON was set; the review now receives a fresh context. The default Go cache also reported a read-only filesystem, so subsequent checks use a writable cache under `/tmp`.
- Whole-package evidence: `GOCACHE=/tmp/roundfix-task07-go-build go test ./internal/cli ./internal/daemon ./internal/store ./internal/runevent ./internal/agent` reported successful daemon (72.608s), store, runevent and agent package results. Its CLI result was blocked by suiteguard because this Agent appended this Result while the suite was active; the isolated forge flow itself passed, then its guard correctly detected the Task-file mutation. No product change was made for that failure.
- Final CLI check: `GOCACHE=/tmp/roundfix-task07-go-build go test ./internal/cli` exited 0 (331.123s) with the worktree held stable throughout. The whole package exercised the required review-record and journal tests. The whole daemon package exercised the stage and real Verification Feedback tests; the whole store package retained both the new unchanged-total test and the existing linked-Run sum test. All five affected test units have successful whole-package results after the last implementation/test edit. Logs: `/tmp/task07-packages-final.log` and `/tmp/task07-cli-stable.log`.
- `git diff --check`: exit 0.
- Scope: rendering and guidance remain for task_08. No Governed Path, Task Graph or other Task file was changed. No commit, push or pull request was attempted. The declared Verification commands and repository gates remain for the Daemon.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/agent/agent.go`
- `internal/cli/review_usage.go`
- `internal/daemon/engine.go`
- `internal/daemon/task_engine.go`
- `internal/runevent/token_usage_stage_test.go`

## Carry-forward provenance

- Source Run: `run_20261211T165013Z_06d55148be1da3f8`
- Source commit: `37768d02d80af86b2b8e48cfb1ec03e42157bc87`
