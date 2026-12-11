---
task: task_05
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: pending
type: backend
complexity: high
---

# Task 05: A retry proves handed-back work again without an Agent turn when only the environment failed its Verification

## Overview

A Verification Rerun replaces the Agent turn of a Delivery Retry when the item's last Run holds a Task, or the QA gate, whose Agent turn handed back its work and whose recorded failure is only a Verification that failed for an environment cause. The recovery workflow finds that candidate from the `failure_kind` the Daemon records since task_04 and from the Run's diagnostics, and the queue's owner, before it starts the Run of a retried item, calls the Daemon's `RerunTaskVerification`: a pass carries the Task forward and the item goes on, a second environment failure parks the item under the environment Park Class, and a failure caused by the work takes today's retry with its Agent turn. The slice is verifiable on its own through the delivery engine and command tests that count zero Agent prompts.

## Requirements

1. MUST add the rerun candidate to the recovery workflow the delivery engine uses (`ItemRecovery`): a Task of the item's last Run is a candidate only under invariant 3 of the TechSpec — its settled-failed record carries `failure_kind: "verification"`, which task_04 records, and every failed command of its last attempt is `classification: "temporary"` or classifies `environment` through `runcause.Table.Classify` on the diagnostics the verdict names. A Run whose diagnostics are gone yields no candidate. No model reads a log (PRD Core Feature 10, ADR-0214, ADR-0492).
2. MUST make the queue's owner, before it starts the Run of a retried item (`runCandidate`), ask for a rerun candidate and, for one, carry the blocker text `verification-rerun: <task>` while the rerun runs, call `RerunTaskVerification`, which task_04 adds in `internal/daemon/verification_rerun.go`, and on a pass carry the Task forward with the functions `CarryForward` uses and inspect the item again to choose its stage. A second environment failure parks the item with the blocker `verification-rerun-environment: <task>`, which `delivery.ClassifyPark` classes `environment`, and spends no Agent turn. A failure the work caused, or no candidate, takes the retry that exists today. `roundfix deliver retry <slug>` keeps its input and output (API Contract 2).
3. MUST hold the queue's part of the Core Feature 11 characterization in tests: a Verification Rerun that waits for the Machine Verification Capacity is listed as a waiter by `roundfix deliver status`, and the item neither fails nor parks because the capacity was held (ADR-0384). The Task also confirms, in a test, that the carry-forward accepts a settlement commit made after the Run's outcome and that Journal Retention keeps the Run while its item is queued (TechSpec Risks & Considerations, A Run that ended gains events and a commit).
4. MUST add these tests, each asserting the behavior named. Engine tests in `internal/delivery/verification_rerun_test.go` with the fake recovery of `internal/delivery/retry_test.go`: `TestRetryRerunsTheVerificationOfAnEnvironmentFailure`, the pass outcome; `TestRetryParksAnEnvironmentFailureThatRepeats`, the environment-again outcome parks the item; `TestRetryTakesTheAgentTurnWhenTheWorkFailed`, the work-failure outcome; `TestRetryTakesTheAgentTurnWhenTheTaskIsNotACandidate`, the not-a-candidate outcome; `TestClassifyParkClassesAVerificationRerunEnvironmentBlockerAsEnvironment`, the Park Class of the new blocker; and `TestRetryCarriesForwardBeforeReenteringTheRun`, carry-forward runs before the Run is re-entered. Command tests in `internal/cli/deliver_verification_rerun_test.go`: `TestARerunCandidateNeedsAnEnvironmentCauseForEveryFailedCommand`, the candidate rule over a temporary failure, an `environment` signature and a mixed verdict; `TestARunWithoutItsDiagnosticsYieldsNoRerunCandidate`, missing diagnostics yield no candidate; `TestDeliverStatusListsAVerificationRerunWaitingForCapacity`, the capacity wait in `deliver status`; and `TestARerunSettlementAfterTheRunEndedIsCarriedForward`, a settlement after the Run ended is carried forward. No test is renamed or removed.
5. MUST NOT change the schema of the Run Database, move work between Runs, add a repair turn, make `roundfix deliver retry` run a Verification, or change how a Run slot wait parks. MUST NOT change a Governed Path: when a test or guide that pins the changed text is a Governed Path, the Task MUST NOT edit it; it writes a Decision Needed Line that names the path and hands back.

## Subtasks

- [ ] Add the rerun candidate to the recovery workflow.
- [ ] Run the rerun from the queue's owner, carry the Task forward, and park a repeated environment failure.
- [ ] Add the engine, candidate, Park Class and capacity tests.

## Acceptance Criteria

- [ ] A retried item whose only failure is a Verification failed for an environment cause settles that Task on a passing rerun with zero Agent prompts, and the Run's events show the rerun with `rerun: true`.
- [ ] A second environment failure parks the item with `verification-rerun-environment: <task>`, Park Class `environment`, and zero Agent prompts.
- [ ] A failure caused by the work, a Task without `failure_kind`, and a Run without its diagnostics each take today's retry with its Agent turn.
- [ ] A Verification Rerun that waits for the Machine Verification Capacity is listed as a waiter and neither fails nor parks for the wait.

## Context

- instruction: `docs/adr/0492-a-retry-proves-handed-back-work-again-without-an-agent-turn-when-only-the-environment-failed-its-verification.md`
- instruction: `internal/runcause/classify.go`
- creates: `internal/delivery/verification_rerun_test.go`
- creates: `internal/cli/deliver_verification_rerun_test.go`
- interface: `internal/delivery/engine.go`
- interface: `internal/delivery/park_class.go`
- interface: `internal/delivery/retry_test.go`
- interface: `internal/cli/deliver_workflow.go`
- interface: `internal/cli/deliver.go`

## Consumers

- The `ItemRecovery` interface, the retry stage choice and the Park Class of the new blocker — consumers: `./internal/delivery`, `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/delivery > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestRetryRerunsTheVerificationOfAnEnvironmentFailure TestRetryParksAnEnvironmentFailureThatRepeats TestRetryTakesTheAgentTurnWhenTheWorkFailed TestRetryTakesTheAgentTurnWhenTheTaskIsNotACandidate TestClassifyParkClassesAVerificationRerunEnvironmentBlockerAsEnvironment TestRetryCarriesForwardBeforeReenteringTheRun; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestARerunCandidateNeedsAnEnvironmentCauseForEveryFailedCommand TestARunWithoutItsDiagnosticsYieldsNoRerunCandidate TestDeliverStatusListsAVerificationRerunWaitingForCapacity TestARerunSettlementAfterTheRunEndedIsCarriedForward; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Goals (fourth), User Story 5, Core Feature 9, Core Feature 10, Core Feature 11, User Experience (Retry), Success Metric 4, Success Metric 5, Decisions (2026-12-10, Build Order 2 and Success Metric 5 stay, DECISÃO DE MARCIO 01a261e1).
- `_techspec.md` → System Architecture 2, Interfaces (`RerunTaskVerification`, invariant 3), Data Models, API Contract 2, Coverage Map, Testing Approach (Verification Rerun), Build Order 2, Risks & Considerations (Baseline of Success Metric 5, Run slot wait, A Run that ended gains events and a commit), Decisions.
- ADR-0492, ADR-0214, ADR-0056, ADR-0384.
