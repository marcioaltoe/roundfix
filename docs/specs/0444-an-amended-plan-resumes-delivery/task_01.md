---
task: task_01
spec: 0444-an-amended-plan-resumes-delivery
status: pending
type: backend
complexity: high
---

# Task 01: A Delivery Retry carries each Run's settled prefix, and a Fresh Retry carries nothing

## Overview

A Delivery Retry stops refusing a Run whose later settled Task a proof refuses: it carries the Tasks settled before the first refused one, names that Task with its reason, and lets it and the later Tasks run again. `roundfix deliver retry <slug> --fresh` performs a Fresh Retry that carries nothing and leaves every Run of the Spec out of every later carry of the item, through a left-out Run record in the Run Database, after it reclaims the Runs whose owner is gone. A Return Commit of Spec 0440 goes with the prefix, so a returned Task is never carried as completed. A refusal that concerns a whole Run gains a `Next:` section that names the Fresh Retry. The slice is verifiable alone through the workflow, engine and store tests, Surface Transcript 2 and the built binary.

## Requirements

1. MUST implement invariant 1 of the TechSpec on the Delivery Retry: a Run's candidates are read in the order `inspectCarryForwardsForRun` returns them; the Tasks marked ready before the first candidate with a refusal reason are carried with the provenance of Task Carry-Forward, and that Task and every later candidate not completed on the Item Branch run again. `CarryForward` of the item recovery returns the extended `CarriedRun` of the Interfaces section (`Carried`, `Returned`, `Refused` with `TaskID`, `Reason` and `AmendedBy`, `RunsAgain`).
2. MUST keep invariant 3 and the PRD's Non-Goals: the Reconcile Command's `--carry-forward`, the Implement Command's Preflight and the three queue carries Spec 0441 adds, at `roundfix deliver stop`, at a hold and before a Run (all through `KeepSettledTasks`, read through `CarryForwardRefusal`), keep `carryForwardRefusalReason` and its whole-set refusal. The prefix applies when the Delivery Retry calls the carry and to no other caller; the call states which rule applies, and no other caller reaches the prefix.
3. MUST implement invariant 4: a refusal that names no Task (a Run Worktree that is gone, a Spec Root outside the item worktree, a Run without a starting commit, a checkout that is not clean or moved, and a malformed Return Commit with no Task to cut at under requirement 18) still refuses the retry, and that refusal carries the next action of API Contract 2 through the `NextAction() string` method the Preflight printer already reads.
4. MUST implement invariant 2 and the Data Models row of `delivery_queue_left_out_runs`: an accepted retry that cut a prefix records that Run with reason `prefix`, and a Fresh Retry records with reason `fresh` every Implement Run of the Spec in the repository that `RunsToLeaveOut` returns, in the transaction of `RetryDeliveryQueueItem` through the new `RetryRecord`. The rows are deleted with their queue item. `deliveryCarryForwardRuns` and `inspectSpecCarryForwards` skip a left-out Run; the Reconcile Command reads no left-out record. `RevertDeliveryQueueItemRetry` removes the left-out Runs it names. Add the table with the idempotent migration pattern `internal/store/store.go` uses for the limit columns, and `DeliveryLeftOutRuns`.
5. MUST add `RetryOptions{Fresh bool}` to `(*Engine).Retry` and the `--fresh` flag to `roundfix deliver retry`, accepted on every path of the retry, as API Contract 2 states, and update every caller and fake of `Retry`.
6. MUST print the lines of API Contract 1 (`Carried forward from Run <id>: <tasks>`, `Not carried from Run <id>: <reason>`, `Runs again from Run <id>: <tasks>`, with `; amended by <commits>` under the rule `carryForwardAmendments` already applies) and of API Contract 2 (`Fresh Retry: left out Run <id>` or `Fresh Retry: no Run of <slug> to leave out`), list a Task carried with its Return Commit in `Carried forward` and again as `<task> (returned)` before the refused Task in `Runs again`, which is printed for it also when no proof refused a Task, and remove the five-step recovery text of the refusal the prefix replaces.
7. MUST implement the `Next:` section of API Contract 6: `Retry refused` keeps its `Reason:`, `Item:` and `No side effects:` sections byte for byte and gains a last section `Next:` only when the refusal carries a next action.
8. MUST add `--fresh` to `deliverUsage` and to the top-level synopsis where it lists the `deliver` flags, and update the tests that pin those bytes (`TestDeliverHelpReproducesSurfaceTranscriptWithoutTheLane` with `retiredLaneDeliverHelp`, and the synopsis assertion of the retry tests) as declared breaks of this Task.
9. MUST rewrite `internal/cli/deliver_retry_amendment_test.go` and `TestItemRecoveryRefusalNamesTheRunsAlreadyCarried`, which pin the whole-set refusal of the Delivery Retry this Task replaces, so they assert the prefix of invariant 1; the whole-set text stays asserted for the Reconcile Command.
10. MUST add, in the new test files the Context declares: in `internal/cli`, `TestDeliveryRetryCarriesTheSettledPrefixOfARun`, `TestDeliveryRetryRunsAgainTheRefusedTaskAndTheTasksAfterIt`, `TestDeliveryRetryRefusesARunWideRefusalWithTheFreshNextAction`, `TestDeliveryRetryLeavesACutRunOutOfTheNextRetry`, `TestDeliveryRetryCarriesAReturnCommitWithThePrefix`, `TestDeliveryRetryCutsThePrefixAtATaskWhoseReturnCommitIsMalformed`, `TestDeliveryRetryRefusesAMalformedReturnCommitWithNoTaskToCutAt`, `TestFreshRetryLeavesEveryEndedRunOut`, `TestFreshRetryLeavesOutAnActiveRunWhoseOwnerIsGone`, `TestFreshRetryLeavesOutARunStillActive`, `TestFreshRetryWithNoEndedRunSaysSo`, `TestImplementPreflightSkipsALeftOutRun`, `TestReconcileCarryForwardStillRefusesTheWholeSet`, `TestQueueCarryOfAHeldItemStillRefusesTheWholeSet`, `TestRetryRefusalWithoutANextActionKeepsItsBytes` and `TestDeliverRetry0444SurfaceTranscript2`, seeding Runs with `createDeliveryRetryRun`; in `internal/delivery`, `TestEngineRetryPassesTheFreshOption`, `TestEngineRetryRecordsTheLeftOutRuns` and `TestEngineRetryRevertRemovesTheLeftOutRuns`, with `fakeItemRecovery` and `seedParkedRetryItem`; in `internal/store`, `TestRetryDeliveryQueueItemWritesTheLeftOutRuns`, `TestRevertDeliveryQueueItemRetryRemovesTheLeftOutRuns` and `TestLeftOutRunsMigrateFromThePreviousSchema`.
11. MUST assert Surface Transcript 2 whole in `TestDeliverRetry0444SurfaceTranscript2`: every line of standard output and standard error in order and the exit code, varying in nothing but the transcript's declared variations (`<run>`, `<blocker>`, `<count and verdict>` and the `...` lines). Until task_03 lands, the `Retries of <slug>:` line is absent and the test asserts the lines this Task prints; task_03 completes it.
12. MUST add the built-binary tests `TestBuiltBinaryRetryCarriesTheSettledPrefix` (Success Metric 1: three Tasks settled in order, the second Task's Binding Text amended on the Item Branch; the retry exits `0`, carries the first Task and names the second as refused and the second and third as running again) and `TestBuiltBinaryFreshRetryThenAPlainRetryCarriesOnlyTheNewRun` (Success Metric 3), built with `testfixture.ProductBinary`, the one way a test builds the binary, with the fake `acpx` of `internal/cli/implement_test.go`. Before changing the production code, run each against the Delivery Base as a characterization and record in the Task's Result what it observed there: the retry refused with the whole-set reason, and `--fresh` refused as an unknown flag.
13. MUST prove the outside-evidence row of the graph: the prefix rule follows published behavior this Spec did not author, the Git documentation of `git cherry-pick` (<https://git-scm.com/docs/git-cherry-pick>, section DESCRIPTION, Git 2.56, retrieved 2026-12-09): "When it is not obvious how to apply a change, the following happens: 1. The current branch and HEAD pointer stay at the last commit successfully made." Record that source in the Task's Result next to `TestDeliveryRetryCarriesTheSettledPrefixOfARun`, which shows a sequence applied in order keeps the work made before the first one it cannot apply.
14. MUST give ADR-0170 `amended_by: [ADR-0284, ADR-0485]` and ADR-0284 `amended_by: [ADR-0485]`, each with a notice after the changed text that begins `Amended by ADR-0485 (2026-12-09)` and says that the Delivery Retry carries the settled prefix, as `docs/agents/docs-layout.md` gives; change no other line of either ADR.
15. MUST add **Fresh Retry** and revise **Task Carry-Forward** and **Delivery Retry** in `CONTEXT.md` through domain-modeling, citing ADR-0485: the definition line of **Task Carry-Forward** states the Delivery Retry's prefix and names the Fresh Retry, and the definition line of **Delivery Retry** names the Fresh Retry; both keep the words `never automatic`.
16. MUST describe the prefix carry, its lines, the Fresh Retry and the `Next:` section in `.agents/skills/roundfix/references/deliver.md` and in `docs/user-guide/commands/deliver.md`; run `make skills-sync`, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` to raise the `roundfix` skill version, and `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, keeping the bytes each writes.
17. MUST keep every Governed Path it changes within the grant of `_authorization.md`; the Governed Paths it changes are `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md`.
18. MUST implement invariant 12 on the Delivery Retry, with the carried prefix as the set of ADR-0483's rule: a Return Commit of the Run is cherry-picked in the order the Run Branch holds it when its Task's settlement commit is in the carried prefix or its Task is completed on the Item Branch, and is not carried when its Task is the first refused Task or a later one that is not completed on the Item Branch. A malformed Return Commit (it changes another path, or its task file blob is not `failed`) refuses the Task it names: the prefix is cut at that Task's settlement commit when the Run holds it as a candidate, and otherwise the retry is refused under invariant 4 with the Fresh Retry next action. The carry writes no Task status itself. `TestDeliveryRetryCarriesAReturnCommitWithThePrefix` asserts that the settlement commit and the Return Commit of a Task before the refused one are both on the Item Branch in the Run Branch's order, that the Task's file records `failed` there, that the Task is in `Returned` and named `(returned)` in `Runs again`, and that the Return Commit of the refused Task is not on the Item Branch. `TestDeliveryRetryCutsThePrefixAtATaskWhoseReturnCommitIsMalformed` asserts, for each of the two malformed kinds, that the Tasks settled before the named Task are carried and that the named Task and the later ones run again. `TestDeliveryRetryRefusesAMalformedReturnCommitWithNoTaskToCutAt` asserts the refusal, its `Next:` section and an unchanged Item Branch for a malformed Return Commit whose Task is completed on the Item Branch. The fixtures write the Return Commit on the Run Branch with the message form and trailers the Delivery Base gives it.
19. MUST implement the reclaim of API Contract 2 in `RunsToLeaveOut`: before a Fresh Retry lists what it leaves out, it reclaims each Active Implement Run of the Spec whose `LocalBranch` is the Item Branch and whose owner process `store.OwnerGone` proves gone, through the reclaim `CarryForward` makes since Spec 0441 and never a second implementation of it; it then returns every Implement Run of the Spec in the repository, terminal or still Active. `TestFreshRetryLeavesOutAnActiveRunWhoseOwnerIsGone` seeds such a Run with a settled Task and asserts that the Fresh Retry leaves it terminal and read as interrupted by `RunInterrupted`, names and records it, and that `KeepSettledTasks`, called afterwards as the Queue Owner calls it before a Run, carries nothing from it. `TestFreshRetryLeavesOutARunStillActive` seeds a Run whose owner is the test process and asserts that it stays Active, is named and recorded, and is not carried from by `KeepSettledTasks` after it ends.

## Subtasks

- [ ] Record the Delivery Base characterization with the two built-binary tests; write the workflow, engine and store tests and see them fail.
- [ ] Add the left-out Run table, its migration, `RetryRecord`, `DeliveryLeftOutRuns` and the revert.
- [ ] Cut each Run's candidates at the first refused one on the Delivery Retry, keep the whole-set rule for every other caller, and skip left-out Runs in the two selectors.
- [ ] Carry a Return Commit with the prefix, cut at a Task whose Return Commit is malformed, and refuse when there is no Task to cut at.
- [ ] Reclaim the Active Runs whose owner is gone before a Fresh Retry lists every Run of the Spec.
- [ ] Add `RetryOptions`, `--fresh`, the result lines and the `Next:` section; update usage and the tests that pin it.
- [ ] Write the notices of ADR-0170 and ADR-0284 and the glossary entries.
- [ ] Describe the behavior in the skill reference and the user guide; run the three records.

## Acceptance Criteria

- [ ] For every position of the first refused Task in a Run, the retry carries exactly the Tasks settled before it and runs that Task and the later ones again; a Run with no refused Task is carried whole as at the Delivery Base.
- [ ] A refusal that names no Task refuses the retry and prints `Next:` with the Fresh Retry action; a refusal without a next action keeps its bytes.
- [ ] A Fresh Retry carries nothing, names each Run it leaves out, and no later retry of the item, nor the queue's carry before a Run, nor the Implement Command's Preflight, carries from those Runs; a Run cut at a prefix stays left out.
- [ ] A Run still Active with an owner proven gone is reclaimed by the Fresh Retry and left out; a Run still Active with a live owner is left out and keeps running.
- [ ] A Task whose settlement commit is carried and whose Return Commit the Run Branch holds is `failed` on the Item Branch after the retry and runs again; a malformed Return Commit cuts the prefix at its Task, or refuses the retry when there is no Task to cut at.
- [ ] `roundfix reconcile <run> --carry-forward` and the queue carry of a held item refuse a Run with one refused Task whole, as at the Delivery Base.
- [ ] Surface Transcript 2 and the built-binary tests pass; the Delivery Base characterization is recorded.
- [ ] ADR-0170 and ADR-0284 carry ADR-0485 in `amended_by` with a dated notice.
- [ ] The glossary, the skill reference and the user guide state the prefix and the Fresh Retry, and the skill version and Behavior Surface records are current.
- [ ] No Governed Path outside the grant changes.

## Context

Builds on Spec 0441, which merges first: the queue carry selects Runs through `deliveryCarryForwardRuns` in `internal/cli/deliver_workflow.go`, reclaiming an Active Run whose owner `store.OwnerGone` proves gone and accepting a Failed Run that `RunInterrupted` reads as interrupted, at `roundfix deliver stop`, at a hold and before a Run (ADR-0477); `(*Engine).KeepSettledTasks` is a second caller of `ItemRecovery.CarryForward` and reads a refusal through the `CarryForwardRefusal` interface with `errors.As`; Spec 0441 also rewrites the **Task Carry-Forward** entry, the `deliver` reference and the `SKILL.md` pair this Task writes on. The left-out filter extends `deliveryCarryForwardRuns`. Builds on Spec 0440, which merges before Spec 0441: the Daemon writes a Return Commit on the Run Branch (subject `chore: return <task id> to its agent`, trailers `Roundfix-Spec`, `Roundfix-Returned-Task`, `Roundfix-Returned-Command` and `Roundfix-Returned-Diagnostics`, one changed path, the Task's file, recorded `failed`), and `carryForwardTaskCommits` in `internal/cli/carryforward.go` collects it and refuses a malformed one for a set carried whole (ADR-0483); its tests `TestCarryForwardCarriesAReturnCommitAfterItsSettlementCommit` and `TestCarryForwardRefusesAMalformedReturnCommit` are the model for the fixtures of requirement 18. Builds on Spec 0438: `roundfix deliver park` and the `park` line of `deliverUsage` and the top-level synopsis.

- instruction: `docs/adr/0485-a-delivery-retry-carries-the-tasks-settled-before-the-first-refused-one-and-a-fresh-retry-carries-nothing.md`
- instruction: `docs/agents/domain.md`
- instruction: `docs/agents/docs-layout.md`
- instruction: `internal/cli/deliver_recovery_test.go`
- instruction: `internal/cli/implement_test.go`
- interface: `docs/adr/0170-a-task-already-completed-on-its-target-is-nothing-to-carry.md`
- interface: `docs/adr/0284-carry-forward-binds-a-task-to-the-planning-text-it-references.md`
- interface: `internal/delivery/engine.go`
- interface: `internal/delivery/retry_test.go`
- creates: `internal/delivery/retry_fresh_test.go`
- interface: `internal/cli/deliver_workflow.go`
- interface: `internal/cli/carryforward.go`
- interface: `internal/cli/deliver.go`
- interface: `internal/cli/cli.go`
- interface: `internal/cli/deliver_retry_test.go`
- interface: `internal/cli/deliver_retry_owner_proof_test.go`
- interface: `internal/cli/deliver_retry_runs_test.go`
- interface: `internal/cli/deliver_retry_amendment_test.go`
- interface: `internal/cli/deliver_lane_removed_test.go`
- creates: `internal/cli/deliver_retry_prefix_test.go`
- creates: `internal/cli/deliver_retry_prefix_binary_unix_test.go`
- interface: `internal/store/delivery.go`
- interface: `internal/store/store.go`
- interface: `internal/store/delivery_retry_test.go`
- interface: `internal/store/delivery_retry_revert_test.go`
- creates: `internal/store/delivery_left_out_runs_test.go`
- interface: `CONTEXT.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The Delivery Retry's carry, its lines, `--fresh` and the `Retry refused` form — consumers: `./internal/cli`
- `(*Engine).Retry`, `RetryOptions`, `RetryResult` and the `ItemRecovery` methods — consumers: `./internal/delivery`, `./internal/cli`
- `RetryDeliveryQueueItem`, `RevertDeliveryQueueItemRetry` and the left-out Run table — consumers: `./internal/store`, `./internal/delivery`, `./internal/cli`
- The `deliver` reference, its mirror and the `SKILL.md` pair — consumers: `./skills`
- The user guide's `deliver` page and the Behavior Surface record — consumers: `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestDeliveryRetryCarriesTheSettledPrefixOfARun TestDeliveryRetryRunsAgainTheRefusedTaskAndTheTasksAfterIt TestDeliveryRetryRefusesARunWideRefusalWithTheFreshNextAction TestDeliveryRetryLeavesACutRunOutOfTheNextRetry TestDeliveryRetryCarriesAReturnCommitWithThePrefix TestDeliveryRetryCutsThePrefixAtATaskWhoseReturnCommitIsMalformed TestDeliveryRetryRefusesAMalformedReturnCommitWithNoTaskToCutAt TestFreshRetryLeavesEveryEndedRunOut TestFreshRetryLeavesOutAnActiveRunWhoseOwnerIsGone TestFreshRetryLeavesOutARunStillActive TestFreshRetryWithNoEndedRunSaysSo TestImplementPreflightSkipsALeftOutRun TestReconcileCarryForwardStillRefusesTheWholeSet TestQueueCarryOfAHeldItemStillRefusesTheWholeSet TestRetryRefusalWithoutANextActionKeepsItsBytes TestDeliverRetry0444SurfaceTranscript2 TestBuiltBinaryRetryCarriesTheSettledPrefix TestBuiltBinaryFreshRetryThenAPlainRetryCarriesOnlyTheNewRun; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/delivery ./internal/store > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestEngineRetryPassesTheFreshOption TestEngineRetryRecordsTheLeftOutRuns TestEngineRetryRevertRemovesTheLeftOutRuns TestRetryDeliveryQueueItemWritesTheLeftOutRuns TestRevertDeliveryQueueItemRetryRemovesTheLeftOutRuns TestLeftOutRunsMigrateFromThePreviousSchema; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -F -- '**Fresh Retry**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Fresh Retry\*\*(:| —( |$))' && grep -F -- '**Task Carry-Forward**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Task Carry-Forward\*\*(:| —( |$))' && grep -F -- '**Delivery Retry**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Delivery Retry\*\*(:| —( |$))' && grep -E '^[*][*]Task Carry-Forward[*][*]' CONTEXT.md | grep -qF 'Fresh Retry' && grep -E '^[*][*]Delivery Retry[*][*]' CONTEXT.md | grep -qF 'Fresh Retry'` — expected: exit 0.
- `grep -q 'ADR-0485' docs/adr/0170-a-task-already-completed-on-its-target-is-nothing-to-carry.md && grep -q 'ADR-0485' docs/adr/0284-carry-forward-binds-a-task-to-the-planning-text-it-references.md && grep -q '^amended_by: .*ADR-0485' docs/adr/0170-a-task-already-completed-on-its-target-is-nothing-to-carry.md && grep -q '^amended_by: .*ADR-0485' docs/adr/0284-carry-forward-binds-a-task-to-the-planning-text-it-references.md` — expected: exit 0.
- `tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'Fresh Retry' || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/deliver.md 'Fresh Retry' >&2; exit 1; }; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'Fresh Retry' || { printf 'missing phrase in %s: %s\n' docs/user-guide/commands/deliver.md 'Fresh Retry' >&2; exit 1; }; cmp -s .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md && go test -count=1 ./skills && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Goals (second), User Stories 2, 3 and 4, Core Features 1 to 5 and 17, Success Metrics 1, 3 and 8.
- `_techspec.md` → Executive Summary, Interfaces (`RetryOptions`, `CarriedRun`, `RefusedTask`, `RetryRecord`, `DeliveryLeftOutRuns`), invariants 1 to 4 and 12, Data Models (`delivery_queue_left_out_runs`), API Contracts 1, 2 and 6 (the `Next:` section), Surface Transcript 2, Coverage Map deviations a) and b), Testing Approach, Build Order 1.
- ADR-0485, ADR-0170, ADR-0284, ADR-0450, ADR-0477, ADR-0483.
