---
task: task_01
spec: 0447-the-repository-verification-runs-after-a-declared-verification-failure
status: completed
type: backend
complexity: medium
---

# Task 01: The repository Verification runs after a declared failure and the repair names the origin

## Overview

When a declared Verification command fails on a Task that is not independent, the Daemon still runs the repository Verification of that attempt, and the one repair prompt names each failure's origin. ADR-0159 gains the notice of its amendment by ADR-0490.

## Requirements

1. MUST answer the adopted Backlog Entry `references/2026-12-10-a-task-repair-turn-does-not-run-the-repository-verification-before-handback.md` and its addendum.
2. MUST implement API Contract 1 of the TechSpec: add the field `RepositoryCommand string` to `verificationAttemptRequest` in `internal/daemon/engine.go`; in `runVerificationAttempt`, after a non-temporary failure of a command other than `RepositoryCommand` when `Independent` is false, skip every later command except `RepositoryCommand`, and run it with the output path `verificationCommandOutputPath` gives its index. A failure of `RepositoryCommand`, and a temporary failure of any command, end the command loop as today.
3. MUST pass, from `executeTask` in `internal/daemon/task_engine.go`, its `requiredRepositoryVerification` to `verifyTask` on both attempts, and set `RepositoryCommand` from it there. No other caller of `runVerificationAttempt` sets the field.
4. MUST implement API Contract 2: add `Origin string` to `VerificationFailureFeedback` in `internal/agent/agent.go`, set it in `repairTaskVerification` to `declared Verification` for a command the Task declares, `repository Verification` for the required repository command the Task does not declare, and empty otherwise; `BuildVerificationRepairPrompt` writes `Origin: <origin>` on the line after `Failed command:` when the origin is not empty.
5. MUST add, in the new file `internal/daemon/repository_verification_after_a_declared_failure_test.go`, using the fixture of `internal/daemon/settlement_repository_verification_test.go`:
   - `TestADeclaredFailureStillRunsTheRepositoryVerification`: the declared check and the repository check both fail on attempt 1 and pass on attempt 2; the verifier's commands are the declared check, the repository check, the declared check and the repository check; the repair prompt holds both `Failed command:` lines with `Origin: declared Verification` and `Origin: repository Verification`; the Task completes with one Agent repair.
   - `TestATemporaryDeclaredFailureSkipsTheRepositoryVerification`: a temporary failure of the declared check on attempt 1 does not run the repository check before the exclusive retry.
6. MUST add `TestBuildVerificationRepairPromptNamesTheOrigin` in `internal/agent/agent_test.go`: the `Origin:` line follows `Failed command:` for a failure with an origin and is absent for one without.
7. MUST change the expected commands of `TestSettlementChecksRunAfterAFailedCommand` in `internal/daemon/settlement_checks_test.go` to the declared check, the fixture's repository command, the declared check and the repository command. This is the Spec's declared break; its other assertions stay.
8. MUST NOT change `TestIndependentVerificationHandsEveryFailureToRepair`, `TestIndependentVerificationKeepsCollectedFailuresBesideUnknownCause` or any test of `internal/daemon/settlement_repository_verification_test.go` (invariants 1 and 2).
9. MUST add `amended_by: [ADR-0490]` to ADR-0159's front matter, set its `updated_at`, and append after its `## References` section a dated notice: a bold "Amended by" link to ADR-0490 with the date 2026-12-10, then one or two sentences saying that the repository Verification at settlement now runs after a declared failure.
10. MUST NOT change a skill file, a user guide page, a Governed Path, Spec 0433 or Specs 0438 to 0440.

## Subtasks

- [ ] Write the new tests and see them fail on the current code.
- [ ] Add `RepositoryCommand` and the skip rule to the attempt loop; pass the command from `executeTask`.
- [ ] Add the origin to the feedback and the prompt; change the declared test.
- [ ] Write ADR-0159's notice.

## Acceptance Criteria

- [ ] A declared failure and a repository failure on attempt 1 reach the one repair together, each with its origin.
- [ ] A temporary failure and an independent Task behave as before.
- [ ] The declared break is the only changed existing test.
- [ ] ADR-0159 names ADR-0490.

## Context

- instruction: `docs/adr/0490-the-repository-verification-at-settlement-runs-after-a-declared-verification-failure.md`
- interface: `docs/adr/0159-verification-runs-past-a-failure-only-when-declared-independent.md`
- interface: `internal/daemon/engine.go`
- interface: `internal/daemon/task_engine.go`
- interface: `internal/agent/agent.go`
- interface: `internal/agent/agent_test.go`
- interface: `internal/daemon/settlement_checks_test.go`
- instruction: `internal/daemon/settlement_repository_verification_test.go`
- creates: `internal/daemon/repository_verification_after_a_declared_failure_test.go`

## Consumers

- The attempt loop and the repair prompt — consumers: `./internal/daemon`, `./internal/agent`

## Verification

- `f="$(mktemp)"; go test -count=1 -v -run '^(TestADeclaredFailureStillRunsTheRepositoryVerification|TestATemporaryDeclaredFailureSkipsTheRepositoryVerification|TestSettlementChecksRunAfterAFailedCommand|TestRepositoryVerificationFailureAtSettlementReturnsFeedback|TestTaskDeclaringRepositoryVerificationRunsItOnce|TestIndependentVerificationHandsEveryFailureToRepair)$' ./internal/daemon > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestADeclaredFailureStillRunsTheRepositoryVerification TestATemporaryDeclaredFailureSkipsTheRepositoryVerification TestSettlementChecksRunAfterAFailedCommand TestRepositoryVerificationFailureAtSettlementReturnsFeedback TestTaskDeclaringRepositoryVerificationRunsItOnce TestIndependentVerificationHandsEveryFailureToRepair; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v -run '^TestBuildVerificationRepairPromptNamesTheOrigin$' ./internal/agent > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; grep -q -- "--- PASS: TestBuildVerificationRepairPromptNamesTheOrigin " "$f"` — expected: exit 0.
- `grep -qF 'ADR-0490' docs/adr/0159-verification-runs-past-a-failure-only-when-declared-independent.md` — expected: exit 0.

## References

- `_prd.md` → Goals, Core Features 1, 2 and 3, Success Metrics 1 and 2, Rule challenges.
- `_techspec.md` → API Contracts 1, 2 and 3, Invariants 1 to 3, Testing Approach, Build Order 1.
- `references/2026-12-10-a-task-repair-turn-does-not-run-the-repository-verification-before-handback.md`.
- ADR-0490, ADR-0159, ADR-0038, ADR-0342.

## Result

Skills loaded: implement-task, coding-guidelines, golang-testing, golang-structs-interfaces, no-workarounds, systematic-debugging, tech-writer, testing-boss, evidence-gate.

Implemented the repository-command exception to ordered Verification: deterministic declared failures skip intervening commands and reach the repository command, retaining indexed diagnostics. Both settlement attempts carry the required command through a repository-aware helper; the existing verifyTask entry point preserves callers without a required command. Temporary failures still stop the loop. Repair feedback labels declared and repository failures, with declared membership taking precedence. ADR-0159 records ADR-0490 and its dated amendment.

Acceptance evidence:
- Combined failures and one repair: TestADeclaredFailureStillRunsTheRepositoryVerification passes in the daemon package, checking command order and both origin lines.
- Temporary and independent behavior: TestATemporaryDeclaredFailureSkipsTheRepositoryVerification passes; the whole daemon package passes, including unchanged independent tests.
- Existing-test scope: only TestSettlementChecksRunAfterAFailedCommand's command expectation changed. The repository settlement fixture tests are unchanged.
- ADR amendment: inspected amended_by, updated_at and dated ADR-0490 link in ADR-0159; git diff --check exits 0.

Focused checks: GOCACHE=/tmp/roundfix-task-cache go test ./internal/agent passed (8.828s); the whole daemon package passed (40.260s). The default-cache check was blocked by a read-only cache; rerunning with a writable cache resolved it. The first prompt test run exposed a missing diagnostic path in the new fixture, corrected before the final whole agent-package run. The new tests were not run before production edits, so no pre-implementation red-test evidence is claimed. Declared Verification and selected repository Verification were not run; settlement remains Daemon-owned. Task status was preserved as received.

### Verification Feedback repair — attempt 1

Inspected the Daemon's diagnostic artifact. The parallel-test contract identified the two new daemon tests as missing first-statement `t.Parallel()`. Added it to both tests; their fixtures are isolated and no shared state requires sequential execution. No production behavior or existing test assertion changed in this repair.

After the last implementation edit, `GOCACHE=/tmp/roundfix-task-cache go test ./internal/daemon ./internal/testfixture` exited 0 for both whole packages, covering the new regressions and the repository parallel-test contract. `git diff --check` exited 0. Did not rerun declared Verification or configured repository Verification; the Daemon owns the next sequence and Task status.
