---
task: task_01
spec: 0441-a-paused-item-loses-no-settled-task
status: pending
type: backend
complexity: high
---

# Task 01: The Queue Owner keeps what an interrupted or stopped Run settled

## Overview

The queue's Task Carry-Forward learns to reclaim an Active Run of the item whose owner process is proven gone and to accept the resulting Interrupted Run. The Delivery Engine gains `KeepSettledTasks`, reads a Stopped Run as a hold instead of a Clean Run, parks the item `held` with its settled Tasks carried onto the Item Branch, and carries before it starts a Run, so `roundfix deliver resume` after a kill or a dead owner goes on at the first Task that is not settled. Every one of these carries keeps the Return Commit rule of ADR-0483, and the queue carry repeats over a returned Task. It is verifiable alone through the engine and carry tests and the built binary.

## Requirements

1. MUST implement API Contract 1 of the TechSpec: before it selects Runs, the queue carry reclaims each Active Implement Run of the Spec whose local branch is the Item Branch and whose owner process `store.OwnerGone` proves gone, as `reclaimOrphanedActiveRun` does, and then accepts a Failed Run when the new store reader `RunInterrupted` is true, beside the QA-Only Failed Run, removing none of its Task evidence. A Run whose owner is alive, or alive with an unreadable identity (ADR-0373), stays Active and is not carried from.
2. MUST keep invariants 1 and 2: a Task is carried only with a settled-completed event, a passing Verification verdict, exactly one settlement commit and unmoved declared inputs; the Task in flight never is; the whole-set refusal, the skip of a Run whose settled Tasks are all completed on the item and the provenance are unchanged (ADR-0170, ADR-0284). A Failed Run without the reclamation event is refused exactly as on the Delivery Base, and the accepted outcomes of the Reconcile Command and the Implement Command's Preflight (`CarryForwardAcceptedOutcomes`) are unchanged.
3. MUST add `RunInterrupted` to the store, as the Interfaces section declares it: true for a Failed Run whose outcome event is the reclamation `ReclaimOrphanedRun` writes with the gone owner's `owner_pid`, false otherwise; no Run column is added.
4. MUST implement API Contract 2: the Run result returns `RunOutcomeStopped`, with the Run's id and no candidate, when the child exits `0` and the Run that call created has the state `stopped`; an exit `0` with no new Run, or with a new Run in another state, stays Clean. Update `TestDeliveryRunResultMapsACleanExit` only if its fixture Run is `stopped`, as a declared break that moves to API Contract 2, and add `TestDeliveryRunResultMapsAStoppedRun` beside it.
5. MUST implement API Contract 3 for a Run that ends Stopped: the engine calls `KeepSettledTasks`, parks the item with the blocker `held: stopped by a Stop Request`, appends `; carry-forward refused: <reason>` when the carry is refused, and records no candidate. The refusal reaches the engine through the `CarryForwardRefusal` interface read with `errors.As`. The Hold Request half of API Contract 3 belongs to task_03.
6. MUST implement API Contract 4 without its Hold Request half: at the head of `runCandidate`, before the Run starts, the engine calls `KeepSettledTasks`; a refused set parks the item as `held: carry-forward refused: <reason>` and starts no Run (invariant 3); any other error returns as a step error does today.
7. MUST add, each in the new test file the Context declares for its package: in `internal/cli`, `TestQueueCarryReclaimsAnActiveRunWhoseOwnerIsGone`, `TestQueueCarryLeavesARunWhoseOwnerIsAliveActive`, `TestQueueCarryRefusesAFailedRunWithoutTheReclamationEvent`, `TestQueueCarryNeverCarriesTheTaskInFlight`, `TestQueueCarryRefusedLeavesTheItemBranchAndTheRunWorktree`, `TestDeliveryRetryCarriesFromAnInterruptedRun` and `TestReconcileCarryForwardRefusesAnInterruptedRun`, seeding Runs with `createDeliveryRetryRun`; in `internal/delivery`, `TestEngineHoldsAnItemWhoseRunStopped`, `TestEngineHoldAppendsARefusedCarry`, `TestEngineCarriesBeforeItStartsARun` and `TestEngineParksWhenTheCarryBeforeARunIsRefused`, with `newTestDeliveryEngine` and `fakeDeliveryWorkflow`; in `internal/store`, `TestRunInterruptedReadsTheReclamationEvent`.
8. MUST add the built-binary tests `TestBuiltBinaryParksAQueueItemWhoseRunStopped` (Success Metric 1) and `TestBuiltBinaryResumeCarriesAfterTheOwnerTreeIsKilled` (Success Metric 10, first sentence) with `testfixture.ProductBinary` and the fake `acpx` of `internal/cli/implement_test.go`. Before changing the production code, run each against the Delivery Base as a characterization and record in the Task's Result what it observed there: the item reaching `reviewing`, and the resumed Run executing the settled Task again.
9. MUST revise **Task Carry-Forward** and add **Interrupted Run** in `CONTEXT.md` through domain-modeling, citing ADR-0477: the definition names the four moments the queue reaches the act (a Delivery Retry, `roundfix deliver stop`, a `held` park and the start of a queue item's Run), accepts an Interrupted Run inside a Delivery Queue only, and keeps the words `it is never automatic` and the whole-set refusal. It keeps what Spec 0440 B wrote there about the Return Commit (ADR-0483) and says that the queue's carry finds nothing to carry in a returned Task the Item Branch already holds.
10. MUST describe in `docs/user-guide/commands/deliver.md` that a queue Run that ends Stopped parks its item `held: stopped by a Stop Request` instead of reaching the pre-PR review, the blockers that carry a refused carry, and that the Queue Owner carries the settled Tasks of an Interrupted Run before it starts a Run, so `roundfix deliver resume` goes on at the first Task that is not settled; then run `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` and keep the bytes it writes. The deliver reference follows in task_02.
11. MUST NOT change a Governed Path, and MUST NOT change the outcomes the Reconcile Command or the Implement Command's Preflight accept.
12. MUST keep, in every carry this Task adds, the Return Commit rule of ADR-0483 that Spec 0440 B delivers in `carryForwardTaskCommits`, as API Contract 1 and invariant 1 say: the carry from an Interrupted Run, the carry at the hold of a Stopped Run and the carry before a Run go through `inspectCarryForwards`, carry a Return Commit after its Task's settlement commit, leave the returned Task recorded `failed` on the Item Branch and write no status; a malformed Return Commit refuses the whole set, and the refusal reaches the `held` blocker as any refusal does. MUST make the queue carry repeat over a returned Task: a Task whose file on the Item Branch records `failed` and whose `## Carry-forward provenance` names the Run and the settlement commit under inspection is nothing to stage, prove or carry, and the skip of a Run counts it with the Tasks completed on the item (invariant 3). The carry of the Reconcile Command keeps the behaviour it has at this Task's base. When the carry rule at this Task's base already makes a second carry change nothing and refuse nothing, add only the tests of Requirement 13 and say so in the Result.
13. MUST add to `internal/cli/deliver_interrupted_run_test.go` three tests that seed on the Run Branch a Return Commit as ADR-0483 describes it: one commit that changes only the returned Task's file from `completed` to `failed` and carries the trailers `Roundfix-Spec`, `Roundfix-Returned-Task`, `Roundfix-Returned-Command` and `Roundfix-Returned-Diagnostics` without `Roundfix-Task`. `TestQueueCarryCarriesAReturnCommitFromAnInterruptedRun`: the Item Branch then holds the settlement commit and the Return Commit in branch order and records the Task `failed`. `TestQueueCarryRepeatsOverAReturnedTaskWithoutHarm`: a second carry from the same Run, as the carry before a Run makes after a stop or a Delivery Retry, leaves the head of the Item Branch where it was and refuses nothing. `TestQueueCarryOfAStoppedRunLeavesAnEarlierReturnedTaskAsWorkToAttempt`: an Unresolved Run's returned Task was carried, a later Run of the item ends Stopped with that Task in flight, and the carry at the hold changes nothing, refuses nothing and leaves the Task `failed`.

## Subtasks

- [ ] Write the carry, engine and store tests and the two built-binary tests; record the Delivery Base characterization; see the tests fail.
- [ ] Add `RunInterrupted` and the reclamation in the queue carry.
- [ ] Read a Stopped Run in the Run result.
- [ ] Add `KeepSettledTasks`, the hold of a Stopped Run and the carry before a Run to the engine.
- [ ] Keep the Return Commit rule in every carry and make the queue carry repeat over a returned Task.
- [ ] Revise **Task Carry-Forward** and add **Interrupted Run** in `CONTEXT.md`.
- [ ] Describe the Stopped Run's hold and the carry before a Run in the guide; record the Behavior Surface record.

## Acceptance Criteria

- [ ] For every Run of the item, the queue carry reclaims and carries from it exactly when its owner process is proven gone; a live owner or an unreadable identity leaves the Run Active and uncarried.
- [ ] A queue Run that ends Stopped never reaches `reviewing`: the item parks `held: stopped by a Stop Request` with its settled Tasks on the Item Branch, through the engine test and the built binary.
- [ ] After the owner's process tree is killed, `roundfix deliver resume` carries the settled Task and the new Run starts at the next Task; a retry of the item parked by `roundfix deliver park` carries the same Task.
- [ ] A refused carry, before a Run or at a hold, leaves the Item Branch and the Run Worktree as they were and puts the reason in the `held` blocker; no Run starts.
- [ ] `roundfix reconcile <run> --carry-forward` on an Interrupted Run refuses as on the Delivery Base.
- [ ] For every carry this Task adds, a Run that returned a Task leaves that Task recorded `failed` on the Item Branch with its settlement commit and its Return Commit, and a second carry from the same Run changes nothing and refuses nothing.
- [ ] The glossary defines **Interrupted Run** and the revised **Task Carry-Forward**.
- [ ] The guide describes the Stopped Run's hold and the carry before a Run, and the Behavior Surface record is current.

## Context

Builds on Spec 0438, which merges first: `BlockerHeld` in `internal/delivery/engine.go`, `ParkClassHeld` and its next action in `internal/delivery/park_class.go`, `HoldDeliveryQueueItem` in `internal/store/delivery.go` with `held` among the uncounted retry prefixes, and `roundfix deliver park` for an item of a stopped queue.

- instruction: `docs/adr/0477-the-delivery-queue-carries-the-settled-tasks-of-an-interrupted-run-at-a-stop-at-a-hold-and-before-a-run.md`
- instruction: `docs/adr/0476-a-supervisor-holds-a-running-delivery-queue-item-at-a-task-boundary-and-a-stopped-run-parks-its-item-held.md`
- instruction: `docs/adr/0450-a-delivery-retry-ends-with-a-live-queue-owner-and-status-reports-a-queue-nobody-advances.md`
- instruction: `docs/adr/0483-a-returned-task-is-recorded-by-a-return-commit-that-task-carry-forward-carries.md`
- instruction: `docs/agents/domain.md`
- instruction: `.agents/skills/roundfix/references/deliver.md`
- instruction: `internal/cli/cli.go`
- instruction: `internal/store/process.go`
- instruction: `internal/worktree/worktree.go`
- instruction: `internal/cli/implement_test.go`
- instruction: `internal/cli/deliver_retry_runs_test.go`
- interface: `internal/cli/deliver_workflow.go`
- interface: `internal/cli/carryforward.go`
- interface: `internal/cli/deliver_budget_park_test.go`
- creates: `internal/cli/deliver_interrupted_run_test.go`
- creates: `internal/cli/deliver_interrupted_run_binary_unix_test.go`
- interface: `internal/delivery/engine.go`
- interface: `internal/delivery/engine_test.go`
- interface: `internal/delivery/retry_test.go`
- creates: `internal/delivery/stopped_run_hold_test.go`
- interface: `internal/store/store.go`
- creates: `internal/store/run_interrupted_unix_test.go`
- interface: `CONTEXT.md`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The queue carry's accepted Runs, its reclamation and its provenance — consumers: `./internal/cli`
- The Delivery Engine's Run outcomes, `KeepSettledTasks` and the `held` blockers — consumers: `./internal/delivery`, `./internal/cli`
- The store's reading of a reclaimed Run — consumers: `./internal/store`
- The user guide's `deliver` page and the Behavior Surface record — consumers: `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestQueueCarryReclaimsAnActiveRunWhoseOwnerIsGone TestQueueCarryLeavesARunWhoseOwnerIsAliveActive TestQueueCarryRefusesAFailedRunWithoutTheReclamationEvent TestQueueCarryNeverCarriesTheTaskInFlight TestQueueCarryRefusedLeavesTheItemBranchAndTheRunWorktree TestDeliveryRetryCarriesFromAnInterruptedRun TestReconcileCarryForwardRefusesAnInterruptedRun TestQueueCarryCarriesAReturnCommitFromAnInterruptedRun TestQueueCarryRepeatsOverAReturnedTaskWithoutHarm TestQueueCarryOfAStoppedRunLeavesAnEarlierReturnedTaskAsWorkToAttempt TestDeliveryRunResultMapsAStoppedRun TestBuiltBinaryParksAQueueItemWhoseRunStopped TestBuiltBinaryResumeCarriesAfterTheOwnerTreeIsKilled; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/delivery ./internal/store > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestEngineHoldsAnItemWhoseRunStopped TestEngineHoldAppendsARefusedCarry TestEngineCarriesBeforeItStartsARun TestEngineParksWhenTheCarryBeforeARunIsRefused TestRunInterruptedReadsTheReclamationEvent; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -F -- '**Interrupted Run**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Interrupted Run\*\*(:| —( |$))' && grep -F -- '**Task Carry-Forward**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Task Carry-Forward\*\*(:| —( |$))' && grep -A1 -E '^[*][*]Task Carry-Forward[*][*]' CONTEXT.md | grep -q 'Interrupted Run' && grep -A1 -E '^[*][*]Task Carry-Forward[*][*]' CONTEXT.md | grep -q 'Return Commit'` — expected: exit 0.
- `tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'held: stopped by a Stop Request' || exit 1; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'Interrupted Run' || exit 1; go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Goals (first, third and fifth), User Stories 3, 5 and 7, Core Features 1, 7, 8, 11 and 12, Success Metrics 1, 7, 10, 11 and 13.
- `_techspec.md` → API Contracts 1 to 4, Interfaces (`RunOutcomeStopped`, `KeepSettledTasks`, `CarryForwardRefusal`, `RunInterrupted`), Data Models (blockers, Run), invariants 1 to 3, Testing Approach, Build Order 1.
- ADR-0477, ADR-0476, ADR-0450, ADR-0373, ADR-0170, ADR-0284, ADR-0022, ADR-0483.
