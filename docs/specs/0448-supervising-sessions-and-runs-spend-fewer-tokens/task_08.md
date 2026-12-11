---
task: task_08
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: completed
type: backend
complexity: high
---

# Task 08: The Run report and the queue status show the Turn Usage of each stage, the pre-PR review included

## Overview

`roundfix runs show`, the Implement summary and `roundfix deliver status` print one usage line per stage before the existing total, from the `stage` that each `daemon.token_usage` event carries since task_07, a Verification Rerun as a stage with no Agent turn, and the pre-PR review on its own line after the total, from the `delivery.review_usage` event task_07 journals, outside the Run's total and the queue's token ceiling. A Run whose usage events lack a stage, or lost them to Journal Retention, prints its totals by scope kind as today. The slice is verifiable on its own through the renderer tests.

## Requirements

1. MUST print, in `roundfix runs show`, the Implement summary and `roundfix deliver status`, one line per stage in the form the totals use today, then the existing total, then the `Pre-PR review` line with reported and unreported prompts apart, as API Contract 3 states. A Verification Rerun, which task_04 journals as `daemon.verification` events with `rerun: true`, prints `Verification Rerun <task>: no Agent turn`. A prompt without a report stays unreported and is never printed as zero. When Journal Retention removed a Run's `daemon.token_usage` events, the report prints the totals by scope kind as today (PRD Core Feature 12).
2. MUST add these tests in `internal/cli/token_usage_stage_test.go`, each asserting the behavior named: `TestRunsShowPrintsOneUsageLinePerStage`, `TestImplementSummaryPrintsOneUsageLinePerStage` and `TestDeliverStatusPrintsOneUsageLinePerStageAndThePrePRReview`, the stage lines in the three renderers and the `Pre-PR review` line; `TestAVerificationRerunPrintsAStageWithNoAgentTurn`, the Verification Rerun line; `TestAnUnreportedStagePrintsUnreportedNeverZero`, the unreported form; and `TestAUsageWithoutStagesPrintsTheTotalsByScopeKind`, a usage recorded before stages prints its totals by scope kind. The existing `TestDeliverStatusPrintsTheUsageLine` keeps passing. No test is renamed or removed.
3. MUST NOT change the schema of the Run Database, change the queue's token ceiling or the Limits, or estimate a cost in currency. MUST NOT change a Governed Path: when a test or guide that pins the changed text is a Governed Path, the Task MUST NOT edit it; it writes a Decision Needed Line that names the path and hands back.

## Subtasks

- [ ] Print the stage lines, the Verification Rerun line and the `Pre-PR review` line in the three renderers.
- [ ] Add the renderer tests.

## Acceptance Criteria

- [ ] Every prompt of a Run appears in exactly one stage line, as reported or unreported, and the stage lines sum to the existing total.
- [ ] A Verification Rerun prints `Verification Rerun <task>: no Agent turn` and adds nothing to the total.
- [ ] The pre-PR review usage prints on its own `Pre-PR review` line after the total.
- [ ] A Run whose `daemon.token_usage` events lack `stage`, or were removed by Journal Retention, prints its totals by scope kind as today.

## Context

- instruction: `internal/runevent/event.go`
- creates: `internal/cli/token_usage_stage_test.go`
- interface: `internal/cli/token_usage_render.go`
- interface: `internal/cli/runs_show.go`
- interface: `internal/cli/runs_show_test.go`
- interface: `internal/cli/implement.go`
- interface: `internal/cli/deliver.go`
- interface: `internal/cli/deliver_usage_test.go`

## Consumers

- The usage lines of `roundfix runs show`, the Implement summary and `roundfix deliver status` — consumers: `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestRunsShowPrintsOneUsageLinePerStage TestImplementSummaryPrintsOneUsageLinePerStage TestDeliverStatusPrintsOneUsageLinePerStageAndThePrePRReview TestAVerificationRerunPrintsAStageWithNoAgentTurn TestAnUnreportedStagePrintsUnreportedNeverZero TestAUsageWithoutStagesPrintsTheTotalsByScopeKind TestDeliverStatusPrintsTheUsageLine; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Goals (fifth), User Story 6, Core Feature 12, User Experience (Reports), Success Metric 6.
- `_techspec.md` → System Architecture 3, Data Models, API Contract 3, Coverage Map, Testing Approach (Turn Usage), Build Order 3, Risks & Considerations (Stage lines need events), Decisions.
- ADR-0198, ADR-0199.

## Result

Skills loaded: implement-task, brainstorming, coding-guidelines, golang-cli, golang-error-handling, golang-structs-interfaces, golang-safety, golang-testing, testing-boss, tech-writer, evidence-gate, systematic-debugging, no-workarounds.

Implemented the three text renderers' stage breakdown from retained usage events. The projection reuses the store's token accumulator and checks prompt counts, reported counts and token sums against durable totals before displaying stages. Older or incomplete journals retain the previous scope report in `runs show` and the existing totals in summaries. The JSON report and Run Database schema are unchanged.

- Prompt partition: the six required tests in `internal/cli/token_usage_stage_test.go` passed in the focused renderer run (`go test ./internal/cli -run 'Test(RunsShowPrintsOneUsageLinePerStage|ImplementSummaryPrintsOneUsageLinePerStage|DeliverStatusPrintsOneUsageLinePerStageAndThePrePRReview|AVerificationRerunPrintsAStageWithNoAgentTurn|AnUnreportedStagePrintsUnreportedNeverZero|AUsageWithoutStagesPrintsTheTotalsByScopeKind)$' -count=1`, exit 0). Task, repair, review and QA lines account for four reported prompts and one unreported prompt, totaling 110 tokens; Task groups two prompts on one line.
- Verification Rerun: the required rerun test exercises all three renderers and deduplicates the two lifecycle events into `Verification Rerun task_01: no Agent turn`; the total stays 110 tokens from four of five prompts.
- Pre-PR review: each renderer places review usage after the total and states the unreported prompt count. Review rounds aggregate separately. `TestStageUsageAccountsForReviewRoundsAndQueueRetries` passed in the additional focused compatibility run, alongside the existing usage-line test and the Run/Implement summary and QA matrix tests (exit 0). A replaced queue Run retains its stage usage: the queue total is 117 tokens across two Runs while the review stays separately reported as 900 tokens from one of three prompts, two unreported.
- Legacy/retention fallback: the required fallback test prunes the journal using the real retention API, then covers both absent events and a historical event without `stage`, asserting the original scope lines and durable total.

Existing tests pinning the intentionally changed text keep their names and other behavioral assertions; their expected summaries now include the stage lines. Read-only store helpers were added in `internal/store/token_usage_stage.go` to reuse aggregation and enumerate all linked queue Runs, including earlier retries. No Governed Path was changed. Documentation and skill guidance remain task_09's slice.

Focused-check environment: the first sandboxed test invocation could not write the existing Go build cache (`read-only file system`). The same focused check succeeded with approved execution using that cache; no cache configuration was changed.

A first whole-unit run exposed the expected old transcript failures, including the queue token-ceiling transcript, whose expectation now includes the Run header and stage line. Its suite guard also correctly rejected edits made while that run was active; subsequent evidence must come from a run with no concurrent worktree edits. The macOS compile `GOOS=darwin go build ./internal/cli ./internal/store` exited 0.

Whole-unit check: final `go test ./internal/cli ./internal/store` exited 0 after the last implementation/test edit, with `ok roundfix/internal/cli 345.351s` and `ok roundfix/internal/store (cached)`. No worktree edits occurred during that run. This whole-unit result covers all six required renderer tests and the unchanged `TestDeliverStatusPrintsTheUsageLine`. The last focused run also exited 0 for those six tests, `TestStageUsageAccountsForReviewRoundsAndQueueRetries`, `TestImplementTokenSummaryCoversSetupIntegrationAndPush`, `TestDeliverStatusPrintsTheTokenCeilingQuestion` and `TestDeliverStatusPrintsTheUsageLine`; the successful-push assertion was adjusted to keep checking its position immediately after the existing total. `git diff --check` exited 0. Declared Task Verification and repository Verification are reserved for the Daemon. Task status was left under Daemon ownership; no commit, push or pull request was made.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/cli/deliver_quaestor_built_binary_test.go`
- `internal/cli/deliver_token_ceiling_test.go`
- `internal/cli/implement_test.go`
- `internal/cli/implement_tokens_test.go`
- `internal/cli/implement_unix_test.go`
- `internal/cli/shared_cache_trim_test.go`
- `internal/store/token_usage_stage.go`

## Carry-forward provenance

- Source Run: `run_20261211T165013Z_06d55148be1da3f8`
- Source commit: `d12592a823a38d63838d6f6a5a410b7753a2dd38`
