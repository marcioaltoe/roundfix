---
task: task_04
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: completed
type: backend
complexity: high
---

# Task 04: The Daemon records why a Task failed and proves its Verification again without an Agent turn

## Overview

The Daemon is where a Verification Rerun starts and ends. Its Task settlement records `failure_kind: "verification"` when a Task's Agent turn handed back its work and its Verification failed, and a new entry of its engine, `RerunTaskVerification`, runs that Task's Verification again in the kept Run Worktree, through the Machine Verification Capacity, with no Agent turn and no repair: a pass settles the Task with a settlement commit, and a failure reports whether every failed command had an environment cause. The queue's owner calls the entry in task_05. The slice is verifiable on its own through the Daemon tests that count zero Agent prompts.

## Requirements

1. MUST record `failure_kind: "verification"` in the settled payload of `daemon.task` when `settleTask` settles a Task `failed` after its Agent turn handed back its work and its last Verification verdict failed; the field is absent otherwise, and older Runs without it read as no candidate (TechSpec Data Models).
2. MUST add `RerunTaskVerification` to the Daemon's engine with the signature and result of the TechSpec's Interfaces, in `internal/daemon/verification_rerun.go`. It runs the Task's Verification in the kept Run Worktree through the path `verifyTaskWithRepository` uses, which acquires the Machine Verification Capacity through `store.AcquireMachineVerification`, journals its `daemon.verification` events with `rerun: true` and the next attempt number, and settles the Task on a pass with a settlement commit. Its `Environment` result is true when every failed command of the rerun is `classification: "temporary"` or classifies `environment` through `runcause.Table.Classify`. It never calls `runTaskAgent` or `repairTaskVerification` (invariant 4); the number of repair turns does not change (ADR-0490, ADR-0038).
3. MUST hold in a test the Daemon's part of the Core Feature 11 characterization: a Verification Rerun that finds the Machine Verification Capacity held waits in arrival order and neither fails nor ends because the capacity was held (ADR-0384).
4. MUST add these Daemon tests beside `internal/daemon/decisions_needed_test.go`, in `internal/daemon/verification_rerun_test.go`, with the fake Agent and verifier, each asserting the behavior named: `TestSettledFailedTaskRecordsTheVerificationFailureKind`, a failed Task's settlement records the kind of its Verification failure; `TestVerificationRerunSettlesAPassWithoutAnAgentPrompt`, a rerun that passes settles the Task with zero Agent prompts; `TestVerificationRerunReportsAnEnvironmentFailureAgain`, a rerun that fails by environment again reports that failure; `TestVerificationRerunNeverStartsTheAgentOrTheRepair`, no rerun starts the Agent or the Verification repair; and `TestVerificationRerunWaitsForTheMachineVerificationCapacity`, the rerun waits for the machine's verification capacity. No test is renamed or removed.
5. MUST NOT change the schema of the Run Database, move work between Runs, or add a repair turn. MUST NOT change a Governed Path: when a test or guide that pins the changed text is a Governed Path, the Task MUST NOT edit it; it writes a Decision Needed Line that names the path and hands back.

## Subtasks

- [ ] Record `failure_kind` at settlement.
- [ ] Add `RerunTaskVerification` to the Daemon.
- [ ] Add the Daemon tests, the capacity wait included.

## Acceptance Criteria

- [ ] A Task settled `failed` after its Agent turn handed back its work and its Verification failed carries `failure_kind: "verification"`; any other settlement carries no `failure_kind`.
- [ ] `RerunTaskVerification` settles a passing Task with a settlement commit and zero Agent prompts, and its `daemon.verification` events carry `rerun: true` and the next attempt number.
- [ ] A rerun that fails by environment again reports `Environment` true, starts no Agent turn and no repair, and a rerun that finds the Machine Verification Capacity held waits for it and neither fails nor ends for the wait.

## Context

- instruction: `docs/adr/0492-a-retry-proves-handed-back-work-again-without-an-agent-turn-when-only-the-environment-failed-its-verification.md`
- instruction: `internal/runcause/classify.go`
- instruction: `internal/store/machine_verification.go`
- creates: `internal/daemon/verification_rerun.go`
- creates: `internal/daemon/verification_rerun_test.go`
- interface: `internal/daemon/task_engine.go`
- interface: `internal/daemon/decisions_needed_test.go`

## Consumers

- The settled payload of `daemon.task`, the `daemon.verification` payload and `RerunTaskVerification` — consumers: `./internal/daemon`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/daemon > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestSettledFailedTaskRecordsTheVerificationFailureKind TestVerificationRerunSettlesAPassWithoutAnAgentPrompt TestVerificationRerunReportsAnEnvironmentFailureAgain TestVerificationRerunNeverStartsTheAgentOrTheRepair TestVerificationRerunWaitsForTheMachineVerificationCapacity; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Goals (fourth), User Story 5, Core Feature 9, Core Feature 10, Core Feature 11, Success Metric 5, Decisions (2026-12-10, Build Order 2 and Success Metric 5 stay, DECISÃO DE MARCIO 01a261e1).
- `_techspec.md` → System Architecture 2, Interfaces (`RerunTaskVerification`, invariant 4), Data Models, Testing Approach (Verification Rerun), Build Order 2, Decisions.
- ADR-0492, ADR-0214, ADR-0490, ADR-0038, ADR-0384.

## Result

Skills loaded: implement-task, coding-guidelines, golang-concurrency, golang-context, golang-error-handling, golang-structs-interfaces, golang-testing, testing-boss, tech-writer, evidence-gate, systematic-debugging, no-workarounds.

Implemented the Daemon slice for verification-only reruns on kept Run Worktrees. Task status remains Daemon-owned.

- Settlement records `failure_kind: "verification"` only when the Agent handed back work and the terminal Verification failed. Agent failures and completed settlements omit the field. `TestSettledFailedTaskRecordsTheVerificationFailureKind` exercises the normal Task cycle with a repeated temporary failure and checks ordinary failed/completed settlements for absence.
- `RerunTaskVerification` loads the kept Run and Task, chooses the next journaled attempt number, reuses `verifyTaskWithRepository` for declared and repository Verification, and marks its Verification events `rerun: true`. A pass commits the kept work and settled Task through the existing staging, authorization and secret-scan paths, returning the settlement commit. The Run's terminal outcome stays unchanged. `TestVerificationRerunSettlesAPassWithoutAnAgentPrompt` checks the commit contents, both commands, attempt 3 after recorded attempt 2, event fields, unchanged Run outcome and zero Agent prompts.
- Failed reruns report `Environment` only when every failed command is temporary or its kept diagnostic classifies as `environment` through the existing signatures. `TestVerificationRerunReportsAnEnvironmentFailureAgain` covers one environment failure, multiple environment failures, and mixed environment/work failures. `TestVerificationRerunNeverStartsTheAgentOrTheRepair` covers deterministic and temporary failures with zero Agent prompts and no additional Verification retry or repair turn.
- `TestVerificationRerunWaitsForTheMachineVerificationCapacity` holds real machine capacity in a temporary home, observes the rerun's waiting entry, queues a later arrival, and proves the rerun acquires first and eventually passes without an Agent prompt.

Focused checks:

- `go test ./internal/daemon -run '^TestSettlementJournalsEachDecisionNeeded$' -count=1` — passed; existing ordinary settlement payload remains unchanged.
- `go test ./internal/daemon -run 'TestVerificationRerun|TestSettledFailedTaskRecords' -count=1` — passed during implementation, including the real capacity ordering test.
- `GOCACHE=/tmp/roundfix-task04-go-cache go test ./internal/daemon -count=1` — passed after the final test edit (`ok roundfix/internal/daemon 40.889s`), covering the whole changed test unit and all five required tests, including mixed-failure classification. The initial whole-package invocation using the default cache could not start because `/home/dev/.cache/go-build` was read-only; the temporary writable cache required no repository configuration change.
- `git diff --check` — passed.

No Run Database schema, Governed Path, Task Graph or other Task file was changed. The prescribed Verification wrapper and repository gates were left to the Daemon. Candidate eligibility and Delivery Queue integration remain task_05's slice; this entry documents that its caller owns eligibility.

### Verification Feedback repair — 2026-12-11

The repository Verification diagnostic identified four new rerun tests missing the required first-statement `t.Parallel()`. Their fixture changed the process-wide home environment, preventing safe parallel execution. Added `Dependencies.HomeDir` for the kept-Run configuration loader and its machine-capacity home, and supplied a separate temporary home through that dependency in each fixture. Removed the fixture's environment mutations and added `t.Parallel()` to all four tests. The existing parallel-test contract and sequential-test ceiling remain unchanged. A caller using an explicit configuration home can now pass it through `Dependencies.HomeDir`; an empty value retains normal home resolution.

Fresh checks after the repair's last implementation/test edit:

- `GOCACHE=/tmp/roundfix-task04-go-cache go test ./internal/daemon -run 'TestVerificationRerun|TestSettledFailedTaskRecords' -count=1` — passed (`1.353s`).
- `GOCACHE=/tmp/roundfix-task04-go-cache go test ./internal/daemon -count=1` — passed (`44.180s`), exercising the entire implementation test unit, including all five acceptance tests with the four rerun tests running in parallel.
- `GOCACHE=/tmp/roundfix-task04-go-cache go test -tags=docscontract ./internal/testfixture -count=1` — passed (`17.905s`), exercising the entire package containing the reported failing parallel-test contract.
- `git diff --check` — passed.

The configured repository Verification and declared Task Verification were not rerun by the Agent. Task status remains unchanged for Daemon settlement.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/daemon/engine.go`

## Carry-forward provenance

- Source Run: `run_20261211T165013Z_06d55148be1da3f8`
- Source commit: `3009d9178bd817eba438e46b646ce8f0ec398c5d`
