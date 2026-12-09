---
task: task_02
spec: 0439-runs-finish-clean-and-fast
status: pending
type: backend
complexity: high
---

# Task 02: The Daemon records the in-Run spans of kinds 3 to 8

## Overview

The Daemon hands a Run Time Span to a recorder for every pre-work probe, Agent work turn, capacity wait, declared Verification command, repository Verification command and QA gate stage of a Run. The recorder is a new optional dependency; with none, nothing is recorded, and with one that drops everything, the Run ends exactly as before. The slice is verifiable through the existing `TaskCycle` harness with a capturing recorder.

## Requirements

1. MUST add `Dependencies.TimeLedger`, an interface with `Record(span store.TimeSpan)` as the TechSpec's Interfaces gives it; nil records nothing. `TaskCycle` creates a recorder on `TaskPlan`, beside `verificationGate` and `runBudget`, that fills the Task id, Batch and attempt of each span; the Run id, Spec slug, Repository Identity, checkout directory and Machine Label are filled by the recorder the caller binds (task_03), never resolved in this package.
2. MUST record each kind at the site the kind table of the TechSpec's System Architecture names, with the `detail` and `result` values task_01 defined: `pre_work_probe` around `probeCommandsForRun` in `verifyTaskPreWork`; `agent_work` around `runAgentSession` in `runTaskAgent` (attempt 1) and `repairTaskVerification` (attempt 2); `capacity_wait` only in the waiting branch of `acquireRunVerificationCapacity` (`run`) and `acquireMachineVerificationCapacity` (`machine`), never when the fast path acquired; `declared_verification` and `repository_verification` per command of `runVerificationAttempt`; `qa_gate` for each QA Agent Session (`agent`) and for the mechanical stage and report checks up to `settleQAVerdict` (`checks`).
3. MUST add a field to `verificationAttemptRequest` that carries the place of a repository Verification (`pre_work`, `settlement`, `qa_gate`, `integrated`), set at each of the four call sites, so the place no longer depends on the free-text `Step`.
4. MUST record, on a failed `pre_work_probe`, `declared_verification` or `repository_verification` span, the command that failed and its diagnostic signature, and the earlier Run and attempt when the Daemon marked a Repeated Failure; when computing the signature would cost the Run's goroutine a file read, pass it as `LateSignature` instead. A failed pre-work probe records the first command the probe found vacuous or could not observe and no signature, as the TechSpec's Deviations from the PRD state.
5. MUST keep the spans of one Task from overlapping: each span ends before the next span of the same Task starts.
6. MUST NOT add, skip, reorder or delay any Verification, probe, wait or Agent turn, add a Run Event kind or payload field, or change the Run Budget's accounting (ADR-0342, ADR-0008, ADR-0038).
7. MUST add the tests named in the Verification below to the `TaskCycle` harness with a capturing recorder and `Dependencies.Now`, covering a Task with a Verification repair, a QA gate and an integrated tree. `TestARunWhoseRecorderDropsEverySpanEndsAsARunThatRecords` runs the same Run with a working recorder and with one that drops every span, and asserts the same outcome, Task results and Verification verdict events (Success Metric 5).
8. Before handing back, MUST run the whole Go package `./internal/daemon` (the implement-task skill's handback rule).

## Subtasks

- [ ] Add the optional recorder dependency and the per-Task recorder on `TaskPlan`.
- [ ] Add the place field and set it at the four repository Verification sites.
- [ ] Record the six in-Run kinds at their sites, with results, commands and signatures.
- [ ] Add the harness tests for order, non-overlap, capacity waits, failures and the dropping recorder.

## Acceptance Criteria

- [ ] For a Task whose Verification fails once and is repaired, the captured spans are, in order, `pre_work_probe`, `agent_work` attempt 1, the Verification spans of attempt 1 with a failed one, `agent_work` attempt 2 and the Verification spans of attempt 2.
- [ ] A Run with a QA gate and an integrated tree records `qa_gate` spans with `agent` and `checks`, and `repository_verification` spans with `qa_gate` and `integrated`.
- [ ] No two captured spans of one Task overlap.
- [ ] A capacity wait span exists only when the capacity was not free on the fast path, and names `run` or `machine`.
- [ ] A failed Verification span carries its command and signature, and the earlier Run and attempt when it was a Repeated Failure.
- [ ] A Run with a recorder that drops every span ends with the same outcome, Task results and Verification verdict events as a Run with a working recorder.

## Context

- instruction: `docs/adr/0475-a-run-records-where-its-time-went-on-the-machine-that-ran-it-and-each-machine-reports-its-own-runs.md`
- interface: `internal/daemon/engine.go`
- interface: `internal/daemon/task_engine.go`
- interface: `internal/daemon/agent_session_owner.go`
- interface: `internal/daemon/verification_probe.go`
- creates: `internal/daemon/time_ledger.go`
- creates: `internal/daemon/time_ledger_test.go`
- interface: `internal/daemon/task_engine_test.go`

## Consumers

None. `Dependencies.TimeLedger` is a new optional field whose zero value records nothing, the place field is unexported, and no Run Event, output or persisted format changes; the whole `./internal/daemon` package still runs in the Verification below.

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/daemon > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestATaskWithARepairRecordsItsSpansInOrder TestTheQAGateAndTheIntegratedTreeRecordTheirSpans TestTheSpansOfOneTaskNeverOverlap TestACapacityWaitIsRecordedOnlyWhenTheFastPathDidNotAcquire TestAFailedVerificationSpanCarriesItsCommandSignatureAndRepeatedFailure TestARunWhoseRecorderDropsEverySpanEndsAsARunThatRecords TestANilTimeLedgerRecordsNothing; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → User Stories 1, 4 and 5, Core Features 2, 3, 4 and 10, Success Metric 5.
- `_techspec.md` → System Architecture (Recording sites, the kind table), Interfaces (`internal/daemon`), invariants 2, 5 and 6, Coverage Map (Core Features 3 and 4), Deviations from the PRD, Testing Approach (`internal/daemon`), Build Order 2.
- ADR-0475, ADR-0342, ADR-0008, ADR-0038, ADR-0136.
