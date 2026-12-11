---
task: task_09
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: pending
type: backend
complexity: high
---

# Task 09: The Run report and the queue status show the Turn Usage of each stage, the pre-PR review included

## Overview

`roundfix runs show`, the Implement summary and `roundfix deliver status` print one usage line per stage before the existing total, from the `stage` that each `daemon.token_usage` event carries since task_08, a Verification Rerun as a stage with no Agent turn, and the pre-PR review on its own line after the total, from the `delivery.review_usage` event task_08 journals, outside the Run's total and the queue's token ceiling. A Run whose usage events lack a stage, or lost them to Journal Retention, prints its totals by scope kind as today. The slice is verifiable on its own through the renderer tests.

## Requirements

1. MUST print, in `roundfix runs show`, the Implement summary and `roundfix deliver status`, one line per stage in the form the totals use today, then the existing total, then the `Pre-PR review` line with reported and unreported prompts apart, as API Contract 3 states. A Verification Rerun, which task_05 journals as `daemon.verification` events with `rerun: true`, prints `Verification Rerun <task>: no Agent turn`. A prompt without a report stays unreported and is never printed as zero. When Journal Retention removed a Run's `daemon.token_usage` events, the report prints the totals by scope kind as today (PRD Core Feature 12).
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
