---
task: task_03
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: pending
type: backend
complexity: high
---

# Task 03: The Run report and the queue status show the Turn Usage of each stage, the pre-PR review included

## Overview

Each prompt's Turn Usage names its stage — Task turn, repair turn, review or QA gate — in the `daemon.token_usage` event, and the pre-PR review records the usage its provider reports in its review record, which the queue's owner journals on the item's Run as `delivery.review_usage`. `roundfix runs show`, the Implement summary and `roundfix deliver status` print one usage line per stage before the existing total, a Verification Rerun as a stage with no Agent turn, and the pre-PR review on its own line after the total, outside the Run's total and the queue's token ceiling. A new ADR amends ADR-0198 for that scope. The slice is verifiable on its own through renderer, review and store tests.

## Requirements

1. MUST make `recordPromptUsage` write the field `stage` in the `daemon.token_usage` payload, one of `task`, `repair`, `review` and `qa`; an event without it, from an older Run, is read by its scope kind (TechSpec Data Models).
2. MUST make `roundfix review` write the usage its runner already returns (`ExecuteResult.Usage`) into its review record as `usage`, with the basis, the counts, the prompts and the reported prompts, and make the queue's owner journal it on the item's implement Run as the Run event `delivery.review_usage` with the round and the usage. No row is written to `run_token_usage` for the pre-PR review (invariant 5), so `DeliveryQueueTokenUsage` and the queue's token ceiling read what they read today (PRD Core Feature 13, ADR-0199).
3. MUST print, in `roundfix runs show`, the Implement summary and `roundfix deliver status`, one line per stage in the form the totals use today, then the existing total, then the `Pre-PR review` line with reported and unreported prompts apart, as API Contract 3 states. A Verification Rerun prints `Verification Rerun <task>: no Agent turn`. A prompt without a report stays unreported and is never printed as zero. When Journal Retention removed a Run's `daemon.token_usage` events, the report prints the totals by scope kind as today (PRD Core Feature 12).
4. MUST write a new ADR at the path this Task's Context creates, `knowledge: true`, that amends ADR-0198 so that the pre-PR review records the usage its provider reports as a stage of the delivery, shown apart from the Run's total, by the maintainer's decision of 2026-12-10 (DECISÃO DE MARCIO 01a261cf); add the `Amended by` notice to ADR-0198 and the new ADR's line to `.secondbrain-export` after the line of ADR-0492. The decision changes through the lifecycle of `docs/agents/docs-layout.md`.
5. MUST add these tests, each asserting the behavior named: `TestEachPromptRecordsItsStage`, the stage of each prompt; `TestReviewRecordsTheUsageItsRunnerReturns`, the review record's `usage`; `TestThePrePRReviewUsageIsJournaledOnTheItemsRun`, the journaled `delivery.review_usage` event; `TestRunsShowPrintsOneUsageLinePerStage`, `TestImplementSummaryPrintsOneUsageLinePerStage` and `TestDeliverStatusPrintsOneUsageLinePerStageAndThePrePRReview`, the stage lines in the three renderers and the `Pre-PR review` line; `TestAVerificationRerunPrintsAStageWithNoAgentTurn`, the Verification Rerun line; `TestAnUnreportedStagePrintsUnreportedNeverZero`, the unreported form; `TestAUsageWithoutStagesPrintsTheTotalsByScopeKind`, a usage recorded before stages prints its totals by scope kind; and the store test `TestDeliveryQueueTokenUsageIgnoresThePrePRReviewUsage`, `DeliveryQueueTokenUsage` returns the same total before and after a pre-PR review usage is journaled. The existing `TestEachPromptRecordsItsUsageWithTheOwnerScope`, `TestDeliveryQueueTokenUsageSumsLinkedRuns`, `TestDeliverStatusPrintsTheUsageLine` and `TestEveryOwnedSkillVersionIsRecorded` keep passing. No test is renamed or removed.
6. MUST describe the stage lines and the `Pre-PR review` line in `docs/user-guide/commands/runs.md`, `docs/user-guide/commands/deliver.md` and `docs/user-guide/commands/review.md`, the `stage` field and the `delivery.review_usage` event in `docs/user-guide/commands/events.md`, and the same in the Roundfix skill's `runs`, `deliver`, `review` and `events` references. In the skill's `SKILL.md`, raise its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys, and leave the rest of that file as it is. Run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, in that order, keeping the bytes each writes.
7. MUST change the glossary entry **Turn Usage** in `CONTEXT.md` through the domain-modeling skill so that it names the stage of each prompt and the pre-PR review's usage, recorded apart from the Run's total, and cites the new ADR beside ADR-0198.
8. MUST NOT change the schema of the Run Database, write the pre-PR review to `run_token_usage`, change the queue's token ceiling or the Limits, or estimate a cost in currency. MUST NOT change a Governed Path the Spec's `_authorization.md` does not list. When a test or guide that pins the changed text is a Governed Path outside that list, the Task MUST NOT edit it: it writes a Decision Needed Line that names the path and hands back. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.

## Subtasks

- [ ] Name the stage of each prompt in `daemon.token_usage`.
- [ ] Record the pre-PR review usage in the review record and journal it as `delivery.review_usage`.
- [ ] Print the stage lines, the Verification Rerun line and the `Pre-PR review` line in the three renderers.
- [ ] Write the ADR that amends ADR-0198, its notice and its export line.
- [ ] Document the usage lines, raise the skill version, and change the **Turn Usage** entry.

## Acceptance Criteria

- [ ] Every prompt of a Run appears in exactly one stage line, as reported or unreported, and the stage lines sum to the existing total.
- [ ] A Verification Rerun prints `Verification Rerun <task>: no Agent turn` and adds nothing to the total.
- [ ] The pre-PR review usage prints on its own `Pre-PR review` line after the total, and `DeliveryQueueTokenUsage` returns the same total before and after it is journaled.
- [ ] A Run whose `daemon.token_usage` events lack `stage`, or were removed by Journal Retention, prints its totals by scope kind as today.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the Roundfix skill's `SKILL.md` pair and its `runs`, `deliver`, `review` and `events` references.

## Context

- instruction: `docs/agents/docs-layout.md`
- creates: `docs/adr/0493-the-pre-pr-review-records-the-token-usage-its-provider-reports-outside-the-runs-total.md`
- creates: `internal/cli/token_usage_stage_test.go`
- interface: `docs/adr/0198-a-run-counts-the-tokens-its-adapters-report-by-each-reports-own-scope.md`
- interface: `.secondbrain-export`
- interface: `internal/daemon/agent_session_owner.go`
- interface: `internal/daemon/token_usage_test.go`
- interface: `internal/runevent/event.go`
- interface: `internal/cli/token_usage_render.go`
- interface: `internal/cli/review.go`
- interface: `internal/cli/runs_show.go`
- interface: `internal/cli/runs_show_test.go`
- interface: `internal/cli/implement.go`
- interface: `internal/cli/deliver.go`
- interface: `internal/cli/deliver_workflow.go`
- interface: `internal/cli/deliver_usage_test.go`
- interface: `internal/store/token_usage.go`
- interface: `internal/store/token_usage_test.go`
- interface: `docs/user-guide/commands/runs.md`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/user-guide/commands/review.md`
- interface: `docs/user-guide/commands/events.md`
- interface: `.agents/skills/roundfix/references/runs.md`
- interface: `skills/roundfix/references/runs.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/references/review.md`
- interface: `skills/roundfix/references/review.md`
- interface: `.agents/skills/roundfix/references/events.md`
- interface: `skills/roundfix/references/events.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`
- interface: `CONTEXT.md`

## Consumers

- The `daemon.token_usage` payload and the usage lines of `roundfix runs show`, the Implement summary and `roundfix deliver status` — consumers: `./internal/daemon`, `./internal/cli`
- The review record of `roundfix review` and the `delivery.review_usage` event — consumers: `./internal/cli`
- The token totals the queue's ceiling reads — consumers: `./internal/store`
- The Roundfix skill text, its version record, the surface record, the skill coverage map and the knowledge export — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/daemon ./internal/store > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestEachPromptRecordsItsStage TestEachPromptRecordsItsUsageWithTheOwnerScope TestDeliveryQueueTokenUsageIgnoresThePrePRReviewUsage TestDeliveryQueueTokenUsageSumsLinkedRuns; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestRunsShowPrintsOneUsageLinePerStage TestImplementSummaryPrintsOneUsageLinePerStage TestDeliverStatusPrintsOneUsageLinePerStageAndThePrePRReview TestAVerificationRerunPrintsAStageWithNoAgentTurn TestAnUnreportedStagePrintsUnreportedNeverZero TestAUsageWithoutStagesPrintsTheTotalsByScopeKind TestReviewRecordsTheUsageItsRunnerReturns TestThePrePRReviewUsageIsJournaledOnTheItemsRun TestDeliverStatusPrintsTheUsageLine; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `for p in docs/user-guide/commands/runs.md docs/user-guide/commands/deliver.md docs/user-guide/commands/review.md skills/roundfix/references/runs.md skills/roundfix/references/deliver.md skills/roundfix/references/review.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "Pre-PR review" || { printf 'missing phrase in %s: %s\n' "$p" "Pre-PR review" >&2; exit 1; }; done; for p in docs/user-guide/commands/events.md skills/roundfix/references/events.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "delivery.review_usage" || { printf 'missing phrase in %s: %s\n' "$p" "delivery.review_usage" >&2; exit 1; }; done; for p in SKILL.md references/runs.md references/deliver.md references/review.md references/events.md; do cmp ".agents/skills/roundfix/$p" "skills/roundfix/$p" || exit 1; done` — expected: exit 0.
- `a=docs/adr/0493-the-pre-pr-review-records-the-token-usage-its-provider-reports-outside-the-runs-total.md; test -f "$a" && grep -q '^knowledge: true' "$a" && grep -qxF -- "$a" .secondbrain-export && grep -qF -- "0493-the-pre-pr-review-records-the-token-usage-its-provider-reports-outside-the-runs-total.md" docs/adr/0198-a-run-counts-the-tokens-its-adapters-report-by-each-reports-own-scope.md && grep -F -- '**Turn Usage**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Turn Usage\*\*(:| —( |$))' && grep -qF -- "0493-the-pre-pr-review-records-the-token-usage-its-provider-reports-outside-the-runs-total.md" CONTEXT.md` — expected: exit 0.
- `tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/runs.md | grep -qF -- "Pre-PR review" || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/runs.md "Pre-PR review" >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Goals (fifth), User Story 6, Core Feature 12, Core Feature 13, Core Feature 14, User Experience (Reports), Success Metric 6, Glossary (**Turn Usage**), Decisions (2026-12-10, the pre-PR review records its token usage).
- `_techspec.md` → System Architecture 3, Interfaces (invariant 5), Data Models, API Contract 3, Coverage Map, Testing Approach (Turn Usage), Build Order 3, ADR Alternatives (ADR-0198, ADR-0199), Risks & Considerations (Stage lines need events), Decisions.
- ADR-0198, ADR-0199.
