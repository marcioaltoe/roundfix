---
task: task_02
spec: 0444-an-amended-plan-resumes-delivery
status: pending
type: backend
complexity: high
---

# Task 02: A Delivery Retry brings the Spec's plan with a Plan Sync and checks an amended plan before the Run

## Overview

On the Implement path, a Delivery Retry refreshes the default branch and, when it changed the item's Spec folder, merges it into the Item Branch: a Plan Sync. It then reads the plan change since the item's last Run, names each Plan Amendment commit and whether a Correction covers it, and runs Delivery Revalidation before the Run when the plan changed. A refused retry that made a Plan Sync restores the Item Branch to the head it read. `roundfix deliver status` shows a line for a parked item whose Item Branch is behind the Spec's plan. The slice is verifiable alone through the workflow and engine tests, Surface Transcripts 1, 3, 4 and 8 and the built binary.

## Requirements

1. MUST implement the order of the Implement path in the TechSpec's flowchart for the steps this Task owns: after the count decision and the limit check that exist today, the Plan Sync, then the plan change read, then Delivery Revalidation when invariant 7 calls for it, then the carry of task_01. On a Fresh Retry the read of `RunsToLeaveOut` stays where task_01 put it, after the limit check and before the Plan Sync, as invariant 13 states, and `TestEngineRetryRunsTheImplementPathInOrder` asserts that place with the flag. `ItemRecovery` gains `PlanSync`, `PlanChange` and `RestoreItemBranch`, and keeps `RunsToLeaveOut` as task_01 added it, with the `PlanSync` and `PlanChange` types of the Interfaces section; `RetryResult` gains the fields the printers read.
2. MUST implement invariant 5: the Plan Sync fetches the default branch with the remote `ResolveConflict` uses and merges only when `rev-list <item head>..<fetched default head> -- <Spec folder>` is not empty, on a clean item worktree (a worktree that is not clean refuses before the merge), reusing the merge `ResolveConflict` makes with its derived-path regeneration and abort; its commit carries the `Roundfix-Delivery: derived-merge` trailer. It merges and never rebases (ADR-0192), counts as no Base Update (ADR-0435) and is no Correction Sign (ADR-0422).
3. MUST implement API Contract 3: an accepted retry that merged prints `Plan Sync: merged <default branch> at <commit> into <item branch>`; a conflict outside the declared derived paths refuses with the reason `Plan Sync conflict: <paths>` and the next action a `pull-request-conflict` park gives today.
4. MUST implement invariant 6 and the TechSpec's Risks: a retry that made a Plan Sync and is then refused (at the conflict, at Delivery Revalidation, or at the carry) leaves the Item Branch at the head it read before the Plan Sync, with no merge in progress, by one `git reset --hard` to that head, only after the retry proved the worktree clean and only when that retry made the merge. A refusal without a Plan Sync restores nothing. One test removes each of the three conditions and shows the reset no longer happens.
5. MUST implement invariants 7 and 8 and API Contract 4: Delivery Revalidation runs on the Implement path when the item has no Run, when the Plan Sync merged, or when a commit without a `Roundfix-Task` trailer changed the Spec folder since the starting commit of the item's last Run (an unreadable last Run counts as changed), and prints `Revalidated the plan of <slug> before the Run.`; findings refuse with `revalidation failed: <codes>` and the next action of API Contract 4, the merge-first form when the Plan Sync brought the failing plan. Each Plan Amendment commit (a non-merge commit of that range, not reachable from the default branch, without a `Roundfix-Task` trailer, changing `_prd.md`, `_techspec.md`, `_tasks.md` or a task file) prints one `Plan Amendment:` line: the `C<n>` name of the Correction that covers it, read through the `Standing` and `Undeclared` readers of the correction package, or the uncovered form of Surface Transcript 1 naming `roundfix corrections declare` with `--class plan`. The retry declares nothing and refuses nothing for a missing Correction (ADR-0417).
6. MUST implement API Contract 8: for each parked item with an Item Branch and an active Spec folder, when `rev-list refs/heads/<item branch>..<default head> -- <Spec folder>` is not empty, `roundfix deliver status` prints the plan line of Surface Transcript 8 before the item's `Park:` line, reading the default branch through `correctionDefaultHead` and fetching nothing.
7. MUST add, in the new test files the Context declares: in `internal/cli`, `TestPlanSyncMergesWhenTheDefaultBranchChangedTheSpecFolder`, `TestPlanSyncMergesNothingWhenOnlyOtherPathsMoved`, `TestPlanSyncRefusesADirtyItemWorktree`, `TestPlanSyncConflictNamesThePaths`, `TestPlanSyncCommitCarriesTheDerivedMergeTrailer`, `TestPlanChangeNamesThePlanAmendmentCommits`, `TestPlanAmendmentCoveredByACorrectionIsNamedCovered`, `TestDeliverStatusPlanLineReadsOnlyTheLocalDefaultBranch`, `TestDeliverRetry0444SurfaceTranscript1`, `TestDeliverRetry0444SurfaceTranscript3`, `TestDeliverRetry0444SurfaceTranscript4` and `TestDeliverStatus0444SurfaceTranscript8`, with `newConflictFixture` and `createDeliveryRetryRun`; in `internal/delivery`, `TestEngineRetryRunsTheImplementPathInOrder`, `TestEngineRetryRevalidatesWhenThePlanChanged`, `TestEngineRetryDoesNotRevalidateAnUnchangedPlan`, `TestEngineRetryRestoresTheItemBranchAfterARefusalFollowingAPlanSync` and `TestEngineRetryRestoresOnlyUnderAllThreeConditions`.
8. MUST assert Surface Transcripts 1, 3, 4 and 8 whole, each in its named test: every line of standard output and standard error in order and the exit code, varying in nothing but the transcript's declared variations. Until task_03 lands, the `Retries of <slug>:` line is absent and the tests assert the lines this Task prints; task_03 completes them.
9. MUST add the built-binary tests `TestBuiltBinaryRetryBringsThePlanFixFromTheDefaultBranch` (Success Metric 4) and `TestBuiltBinaryRefusedPlanSyncRestoresTheItemBranch` (Success Metric 5, both refusals), and `TestBuiltBinaryRetryRevalidatesTheAmendedPlan` (Success Metric 2), built with `testfixture.ProductBinary`, the one way a test builds the binary with the fake `acpx` of `internal/cli/implement_test.go`. Before changing the production code, run each against the Delivery Base as a characterization and record in the Task's Result what it observed there.
10. MUST give ADR-0367 `amended_by: [ADR-0486]` and a notice after the changed text that begins `Amended by ADR-0486 (2026-12-09)` and says that Delivery Revalidation also runs on the retry of an item that has run when its plan changed; change no other line.
11. MUST add **Plan Sync** and **Plan Amendment** and revise **Delivery Revalidation** and **Delivery Retry** in `CONTEXT.md` through domain-modeling, citing ADR-0486: the definition line of **Delivery Revalidation** names the Plan Amendment, and the definition line of **Delivery Retry** names the Plan Sync.
12. MUST describe the Plan Sync, the Plan Amendment lines, the revalidation before the Run, the restore and the status line in `.agents/skills/roundfix/references/deliver.md` and in `docs/user-guide/commands/deliver.md`; run `make skills-sync`, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` and `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, keeping the bytes each writes.
13. MUST keep every Governed Path it changes within the grant of `_authorization.md`; the Governed Paths it changes are `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md`.

## Subtasks

- [ ] Record the Delivery Base characterization with the three built-binary tests; write the workflow and engine tests and see them fail.
- [ ] Add the Plan Sync behind its gate, with the restore of a refused retry.
- [ ] Add the plan change read with the Plan Amendment set and the Correction lookup.
- [ ] Run Delivery Revalidation on the Implement path under invariant 7 and print the lines.
- [ ] Add the status plan line.
- [ ] Write the notice of ADR-0367, the glossary entries, the skill reference and the user guide; run the three records.

## Acceptance Criteria

- [ ] For a default branch that changed the Spec folder the retry merges with the derived-merge trailer and names it; for one that changed only other paths it merges nothing.
- [ ] Every refusal after a Plan Sync leaves the Item Branch at its earlier head with no merge in progress, and the item's stage, blocker and retry count unchanged; a refusal without a Plan Sync restores nothing.
- [ ] Delivery Revalidation runs before the Run exactly when invariant 7 says so, and its findings refuse with the codes and the right next action.
- [ ] Each Plan Amendment commit is named, covered or uncovered, and a missing Correction refuses nothing.
- [ ] The status plan line appears for a parked item whose Item Branch lacks the default branch's Spec folder commits, and not otherwise, without a fetch.
- [ ] Surface Transcripts 1, 3, 4 and 8 and the built-binary tests pass; the Delivery Base characterization is recorded.
- [ ] ADR-0367 carries ADR-0486 in `amended_by` with a dated notice; the glossary, the skill reference and the user guide are current, with the skill version and Behavior Surface records.
- [ ] No Governed Path outside the grant changes.

## Context

Builds on Spec 0441, which merges first: `deliver status` prints its `Hold:` and `Resume:` lines for an item, and the plan line goes before the item's `Park:` line beside them; `runCandidate` carries before the Run through `KeepSettledTasks`, which the Plan Sync does not reach. Builds on Spec 0438: the `held` Park Class, whose retry takes the same Implement path. Builds on task_01: the extended `CarryForward`, `RetryOptions` and the `Next:` section.

- instruction: `docs/adr/0486-a-plan-amendment-rides-on-the-item-branch-and-a-delivery-retry-checks-the-amended-plan-before-the-run.md`
- instruction: `docs/agents/domain.md`
- instruction: `docs/agents/docs-layout.md`
- instruction: `internal/cli/correction_signs.go`
- instruction: `internal/cli/deliver_conflict_test.go`
- instruction: `internal/cli/deliver_retry_runs_test.go`
- instruction: `internal/cli/implement_test.go`
- interface: `docs/adr/0367-a-numbered-file-collision-with-an-earlier-queue-item-parks-before-the-run.md`
- interface: `internal/delivery/engine.go`
- interface: `internal/delivery/retry_test.go`
- creates: `internal/delivery/retry_plan_sync_test.go`
- interface: `internal/cli/deliver_workflow.go`
- interface: `internal/cli/deliver.go`
- interface: `internal/cli/deliver_revalidate.go`
- interface: `internal/cli/deliver_retry_test.go`
- creates: `internal/cli/deliver_plan_sync_test.go`
- creates: `internal/cli/deliver_plan_sync_binary_unix_test.go`
- interface: `CONTEXT.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The Delivery Retry's Implement path, its lines, its refusals and the status plan line — consumers: `./internal/cli`
- `(*Engine).Retry`, `RetryResult` and the `ItemRecovery` methods — consumers: `./internal/delivery`, `./internal/cli`
- The `deliver` reference, its mirror and the `SKILL.md` pair — consumers: `./skills`
- The user guide's `deliver` page and the Behavior Surface record — consumers: `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestPlanSyncMergesWhenTheDefaultBranchChangedTheSpecFolder TestPlanSyncMergesNothingWhenOnlyOtherPathsMoved TestPlanSyncRefusesADirtyItemWorktree TestPlanSyncConflictNamesThePaths TestPlanSyncCommitCarriesTheDerivedMergeTrailer TestPlanChangeNamesThePlanAmendmentCommits TestPlanAmendmentCoveredByACorrectionIsNamedCovered TestDeliverStatusPlanLineReadsOnlyTheLocalDefaultBranch TestDeliverRetry0444SurfaceTranscript1 TestDeliverRetry0444SurfaceTranscript3 TestDeliverRetry0444SurfaceTranscript4 TestDeliverStatus0444SurfaceTranscript8 TestBuiltBinaryRetryBringsThePlanFixFromTheDefaultBranch TestBuiltBinaryRefusedPlanSyncRestoresTheItemBranch TestBuiltBinaryRetryRevalidatesTheAmendedPlan; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/delivery > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestEngineRetryRunsTheImplementPathInOrder TestEngineRetryRevalidatesWhenThePlanChanged TestEngineRetryDoesNotRevalidateAnUnchangedPlan TestEngineRetryRestoresTheItemBranchAfterARefusalFollowingAPlanSync TestEngineRetryRestoresOnlyUnderAllThreeConditions; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -F -- '**Plan Sync**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Plan Sync\*\*(:| —( |$))' && grep -F -- '**Plan Amendment**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Plan Amendment\*\*(:| —( |$))' && grep -F -- '**Delivery Revalidation**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Delivery Revalidation\*\*(:| —( |$))' && grep -E '^[*][*]Delivery Revalidation[*][*]' CONTEXT.md | grep -qF 'Plan Amendment' && grep -E '^[*][*]Delivery Retry[*][*]' CONTEXT.md | grep -qF 'Plan Sync'` — expected: exit 0.
- `grep -q '^amended_by: .*ADR-0486' docs/adr/0367-a-numbered-file-collision-with-an-earlier-queue-item-parks-before-the-run.md || exit 1; tr -s '[:space:]' ' ' < docs/adr/0367-a-numbered-file-collision-with-an-earlier-queue-item-parks-before-the-run.md | grep -qF -- 'Amended by ADR-0486' || { printf 'missing phrase in %s: %s\n' docs/adr/0367-a-numbered-file-collision-with-an-earlier-queue-item-parks-before-the-run.md 'Amended by ADR-0486' >&2; exit 1; }` — expected: exit 0.
- `tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'Plan Sync' || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/deliver.md 'Plan Sync' >&2; exit 1; }; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'Plan Amendment' || { printf 'missing phrase in %s: %s\n' docs/user-guide/commands/deliver.md 'Plan Amendment' >&2; exit 1; }; cmp -s .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md && go test -count=1 ./skills && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Goals (first and third), User Stories 1, 3, 5 and 6, Core Features 6 to 12 and 17, Success Metrics 2, 4 and 5.
- `_techspec.md` → the Implement path flowchart, Interfaces (`PlanSync`, `PlanChange`, `RestoreItemBranch`), invariants 5 to 8, API Contracts 3, 4 and 8, Surface Transcripts 1, 3, 4 and 8, Coverage Map deviation c), Integration Points, Risks & Considerations, Testing Approach, Build Order 2.
- ADR-0486, ADR-0367, ADR-0192, ADR-0435, ADR-0422, ADR-0417, ADR-0423, ADR-0424, ADR-0450.
