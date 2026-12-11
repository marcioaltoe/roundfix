---
task: task_02
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: pending
type: backend
complexity: high
---

# Task 02: A retry proves handed-back work again without an Agent turn when only the environment failed its Verification

## Overview

A Verification Rerun replaces the Agent turn of a Delivery Retry when the item's last Run holds a Task, or the QA gate, whose Agent turn handed back its work and whose recorded failure is only a Verification that failed for an environment cause. The queue's owner runs that Verification again on the kept Run Worktree, through the Daemon and the Machine Verification Capacity, with no Agent turn: a pass settles the Task and the item goes on, a second environment failure parks the item under the environment Park Class, and a failure caused by the work takes today's retry with its Agent turn. The slice is verifiable on its own through the Daemon and delivery engine tests that count zero Agent prompts.

## Requirements

1. MUST record `failure_kind: "verification"` in the settled payload of `daemon.task` when `settleTask` settles a Task `failed` after its Agent turn handed back its work and its last Verification verdict failed; the field is absent otherwise, and older Runs without it read as no candidate (TechSpec Data Models).
2. MUST add the rerun candidate to the recovery workflow the delivery engine uses (`ItemRecovery`): a Task of the item's last Run is a candidate only under invariant 3 of the TechSpec — its settled-failed record carries `failure_kind: "verification"` and every failed command of its last attempt is `classification: "temporary"` or classifies `environment` through `runcause.Table.Classify` on the diagnostics the verdict names. A Run whose diagnostics are gone yields no candidate. No model reads a log (PRD Core Feature 10, ADR-0214, ADR-0492).
3. MUST add `RerunTaskVerification` to the Daemon's engine with the signature and result of the TechSpec's Interfaces. It runs the Task's Verification in the kept Run Worktree through the path `verifyTaskWithRepository` uses, which acquires the Machine Verification Capacity through `store.AcquireMachineVerification`, journals its `daemon.verification` events with `rerun: true` and the next attempt number, and settles the Task on a pass with a settlement commit. It never calls `runTaskAgent` or `repairTaskVerification` (invariant 4); the number of repair turns does not change (ADR-0490, ADR-0038).
4. MUST make the queue's owner, before it starts the Run of a retried item (`runCandidate`), ask for a rerun candidate and, for one, carry the blocker text `verification-rerun: <task>` while the rerun runs, call `RerunTaskVerification`, and on a pass carry the Task forward with the functions `CarryForward` uses and inspect the item again to choose its stage. A second environment failure parks the item with the blocker `verification-rerun-environment: <task>`, which `delivery.ClassifyPark` classes `environment`, and spends no Agent turn. A failure the work caused, or no candidate, takes the retry that exists today. `roundfix deliver retry <slug>` keeps its input and output (API Contract 2).
5. MUST hold the Core Feature 11 characterization in tests: a Verification Rerun that finds the Machine Verification Capacity held waits in arrival order, is listed as a waiter by `roundfix deliver status`, and neither fails nor parks because the capacity was held (ADR-0384). The Task also confirms, in a test, that the carry-forward accepts a settlement commit made after the Run's outcome and that Journal Retention keeps the Run while its item is queued (TechSpec Risks & Considerations, A Run that ended gains events and a commit).
6. MUST add these tests, each asserting the behavior named. Daemon tests beside `internal/daemon/decisions_needed_test.go`, with the fake Agent and verifier: `TestSettledFailedTaskRecordsTheVerificationFailureKind`, a failed Task's settlement records the kind of its Verification failure; `TestVerificationRerunSettlesAPassWithoutAnAgentPrompt`, a rerun that passes settles the Task with zero Agent prompts; `TestVerificationRerunReportsAnEnvironmentFailureAgain`, a rerun that fails by environment again reports that failure; `TestVerificationRerunNeverStartsTheAgentOrTheRepair`, no rerun starts the Agent or the Verification repair; and `TestVerificationRerunWaitsForTheMachineVerificationCapacity`, the rerun waits for the machine's verification capacity. Engine tests in `internal/delivery` with the fake recovery of `internal/delivery/retry_test.go`: `TestRetryRerunsTheVerificationOfAnEnvironmentFailure`, the pass outcome; `TestRetryParksAnEnvironmentFailureThatRepeats`, the environment-again outcome parks the item; `TestRetryTakesTheAgentTurnWhenTheWorkFailed`, the work-failure outcome; `TestRetryTakesTheAgentTurnWhenTheTaskIsNotACandidate`, the not-a-candidate outcome; `TestClassifyParkClassesAVerificationRerunEnvironmentBlockerAsEnvironment`, the Park Class of the new blocker; and `TestRetryCarriesForwardBeforeReenteringTheRun`, carry-forward runs before the Run is re-entered. Command tests in `internal/cli`: `TestARerunCandidateNeedsAnEnvironmentCauseForEveryFailedCommand`, the candidate rule over a temporary failure, an `environment` signature and a mixed verdict; `TestARunWithoutItsDiagnosticsYieldsNoRerunCandidate`, missing diagnostics yield no candidate; `TestDeliverStatusListsAVerificationRerunWaitingForCapacity`, the capacity wait in `deliver status`; and `TestARerunSettlementAfterTheRunEndedIsCarriedForward`, a settlement after the Run ended is carried forward. The existing `TestEveryOwnedSkillVersionIsRecorded` keeps passing with the raised skill version. No test is renamed or removed.
7. MUST describe the Verification Rerun, its blocker and its park in `docs/user-guide/commands/deliver.md`, the `failure_kind` field and the `rerun` field in `docs/user-guide/commands/events.md`, and both in the Roundfix skill's `deliver` and `events` references. In the skill's `SKILL.md`, raise its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys, and leave the rest of that file as it is. Run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, in that order, keeping the bytes each writes.
8. MUST write the glossary entry **Verification Rerun** in `CONTEXT.md` through the domain-modeling skill.
9. MUST NOT change the schema of the Run Database, move work between Runs, add a repair turn, make `roundfix deliver retry` run a Verification, or change how a Run slot wait parks. MUST NOT change a Governed Path the Spec's `_authorization.md` does not list. When a test or guide that pins the changed text is a Governed Path outside that list, the Task MUST NOT edit it: it writes a Decision Needed Line that names the path and hands back. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.

## Subtasks

- [ ] Record `failure_kind` at settlement.
- [ ] Add the rerun candidate to the recovery workflow and `RerunTaskVerification` to the Daemon.
- [ ] Run the rerun from the queue's owner, carry the Task forward, and park a repeated environment failure.
- [ ] Add the Daemon, engine, candidate, Park Class and capacity tests.
- [ ] Document the Verification Rerun in the user guide and the skill's `deliver` and `events` references, raise the skill version, and write the glossary entry.

## Acceptance Criteria

- [ ] A retried item whose only failure is a Verification failed for an environment cause settles that Task on a passing rerun with zero Agent prompts, and the Run's events show the rerun with `rerun: true`.
- [ ] A second environment failure parks the item with `verification-rerun-environment: <task>`, Park Class `environment`, and zero Agent prompts.
- [ ] A failure caused by the work, a Task without `failure_kind`, and a Run without its diagnostics each take today's retry with its Agent turn.
- [ ] A Verification Rerun that waits for the Machine Verification Capacity is listed as a waiter and neither fails nor parks for the wait.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the Roundfix skill's `SKILL.md` pair and its `deliver` and `events` references.

## Context

- instruction: `docs/adr/0492-a-retry-proves-handed-back-work-again-without-an-agent-turn-when-only-the-environment-failed-its-verification.md`
- instruction: `internal/runcause/classify.go`
- instruction: `internal/store/machine_verification.go`
- creates: `internal/daemon/verification_rerun.go`
- creates: `internal/daemon/verification_rerun_test.go`
- creates: `internal/delivery/verification_rerun_test.go`
- creates: `internal/cli/deliver_verification_rerun_test.go`
- interface: `internal/daemon/task_engine.go`
- interface: `internal/daemon/decisions_needed_test.go`
- interface: `internal/delivery/engine.go`
- interface: `internal/delivery/park_class.go`
- interface: `internal/delivery/retry_test.go`
- interface: `internal/cli/deliver_workflow.go`
- interface: `internal/cli/deliver.go`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/user-guide/commands/events.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/references/events.md`
- interface: `skills/roundfix/references/events.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`
- interface: `CONTEXT.md`

## Consumers

- The settled payload of `daemon.task` and the `daemon.verification` payload — consumers: `./internal/daemon`, `./internal/cli`
- The `ItemRecovery` interface, the retry stage choice and the Park Class of the new blocker — consumers: `./internal/delivery`, `./internal/cli`
- The Roundfix skill text, its version record, the surface record and the skill coverage map — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/daemon > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestSettledFailedTaskRecordsTheVerificationFailureKind TestVerificationRerunSettlesAPassWithoutAnAgentPrompt TestVerificationRerunReportsAnEnvironmentFailureAgain TestVerificationRerunNeverStartsTheAgentOrTheRepair TestVerificationRerunWaitsForTheMachineVerificationCapacity; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/delivery > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestRetryRerunsTheVerificationOfAnEnvironmentFailure TestRetryParksAnEnvironmentFailureThatRepeats TestRetryTakesTheAgentTurnWhenTheWorkFailed TestRetryTakesTheAgentTurnWhenTheTaskIsNotACandidate TestClassifyParkClassesAVerificationRerunEnvironmentBlockerAsEnvironment TestRetryCarriesForwardBeforeReenteringTheRun; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestARerunCandidateNeedsAnEnvironmentCauseForEveryFailedCommand TestARunWithoutItsDiagnosticsYieldsNoRerunCandidate TestDeliverStatusListsAVerificationRerunWaitingForCapacity TestARerunSettlementAfterTheRunEndedIsCarriedForward; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `for p in docs/user-guide/commands/deliver.md skills/roundfix/references/deliver.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "verification-rerun-environment" || { printf 'missing phrase in %s: %s\n' "$p" "verification-rerun-environment" >&2; exit 1; }; done; for p in docs/user-guide/commands/events.md skills/roundfix/references/events.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "failure_kind" || { printf 'missing phrase in %s: %s\n' "$p" "failure_kind" >&2; exit 1; }; done; cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md && cmp .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md && cmp .agents/skills/roundfix/references/events.md skills/roundfix/references/events.md` — expected: exit 0.
- `grep -F -- '**Verification Rerun**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Verification Rerun\*\*(:| —( |$))'` — expected: exit 0.
- `tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/events.md | grep -qF -- "failure_kind" || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/events.md "failure_kind" >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Goals (fourth), User Story 5, Core Feature 9, Core Feature 10, Core Feature 11, User Experience (Retry), Success Metric 4, Success Metric 5, Glossary (**Verification Rerun**), Decisions (2026-12-10, Build Order 2 and Success Metric 5 stay, DECISÃO DE MARCIO 01a261e1).
- `_techspec.md` → System Architecture 2, Interfaces (`RerunTaskVerification`, invariants 3 and 4), Data Models, API Contract 2, Coverage Map, Testing Approach (Verification Rerun), Build Order 2, Risks & Considerations (Baseline of Success Metric 5, Run slot wait, A Run that ended gains events and a commit), Decisions.
- ADR-0492, ADR-0214, ADR-0490, ADR-0038, ADR-0056, ADR-0384.
