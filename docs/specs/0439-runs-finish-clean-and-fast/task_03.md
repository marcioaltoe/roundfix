---
task: task_03
spec: 0439-runs-finish-clean-and-fast
status: pending
type: backend
complexity: high
---

# Task 03: A Run's start records its origin, its Run Slot Wait and its profile proofs

## Overview

The queue owner times each Run Slot Wait and tells its `roundfix implement` child how the Run was started; `roundfix implement` times its profile proofs, writes the ledger header after `CreateRun` so earlier Run-less spans are adopted, and binds the Daemon's recorder of task_02 to the Run. After this Task an Implement Run started by any path leaves a full ledger.

## Requirements

1. MUST add `delivery.RunOrigin` and change `CandidateRunner.RunSpec` to `RunSpec(ctx, gitRoot, specSlug string, origin RunOrigin)` as the TechSpec's Interfaces gives them, and adapt every implementation and fake: the production runner in `internal/cli/deliver_workflow.go` and the fakes of `internal/delivery` and `internal/cli` named in the Context.
2. MUST record one `run_slot_wait` span per wait in `waitRunSlot`, with the result `slot_acquired`, `expired`, `queue_deadline` or `stopped`, through a recorder the delivery engine receives as a dependency, bound by `internal/cli` to the queue's Spec, repository and Machine Label; a wait that ends with no Run stays Run-less with its result.
3. MUST put `ROUNDFIX_RUN_START` in the environment of the `roundfix implement` child, through `deliveryCommandEnvironment`, holding the origin (`delivery_queue`, or `delivery_retry` when the item's retry count is above zero), the Delivery Retry count and the start attempt time, separated by single spaces. In the child, an absent or malformed value means a direct start with the child's own start time.
4. MUST record a `profile_proof` span for each `proveProfileSelectionWithRetry` call, retry waits included, with the profile selection as `detail` and `passed` or `failed`; a refused or failed start leaves those spans Run-less with the Spec, the repository and the start attempt time, and opens the Run Database for them on a best-effort basis whose error is ignored.
5. MUST, in `roundfix implement`, resolve the Repository Identity with `baseline.InspectRepositoryIdentity` beside the profile proofs and join it before `CreateRun`, write the ledger header with `Begin` after `CreateRun`, bind the Daemon's `Dependencies.TimeLedger` to the Run, and `Close` the writer after the Run's terminal state is written. When the identity cannot be resolved, that process records nothing. The queue owner owns its own writer and closes it when it stops.
6. MUST read the Machine Label once per process with `config.MachineLabel` and copy it into each row.
7. MUST NOT change what a Run, a queue or a profile proof does: no wait, proof, retry or exit status changes, and no ledger error reaches a command (ADR-0398, ADR-0298).
8. MUST add the tests named in the Verification below: in `internal/delivery` with the fake clock and sleeper, one test per way a Run Slot Wait ends and one for the `RunOrigin` passed to the runner; in `internal/cli`, the header with the origin read from the environment, a malformed value read as a direct start, the Run-less proofs of a refused start, the child environment of the queue owner and the recorder bound to the Run.
9. Before handing back, MUST run whole the Go packages `./internal/delivery` and `./internal/cli` (the implement-task skill's handback rule).

## Subtasks

- [ ] Add `RunOrigin`, change `RunSpec` and adapt the runner and every fake.
- [ ] Time the Run Slot Wait in the queue owner and pass `ROUNDFIX_RUN_START` to the child.
- [ ] Time the profile proofs and keep a refused start's proofs Run-less.
- [ ] Write the ledger header after `CreateRun`, bind the Daemon recorder and close the writer.
- [ ] Add the delivery and implement tests.

## Acceptance Criteria

- [ ] Each of the four ways a Run Slot Wait ends records one span with that result.
- [ ] The runner receives `delivery_queue` for an item's first start and `delivery_retry` with the count for a retry; the child writes them into `run_time_ledgers`.
- [ ] A Run started directly records `direct`, and so does a child with an absent or malformed `ROUNDFIX_RUN_START`.
- [ ] Profile proof spans written before the Run exists are adopted by its ledger; those of a refused start stay Run-less with result `failed`.
- [ ] The Daemon's spans of a started Run carry its Run id, Spec, Repository Identity, checkout directory and Machine Label.

## Context

- instruction: `docs/adr/0475-a-run-records-where-its-time-went-on-the-machine-that-ran-it-and-each-machine-reports-its-own-runs.md`
- instruction: `internal/baseline/repository.go`
- interface: `internal/delivery/engine.go`
- interface: `internal/delivery/engine_test.go`
- interface: `internal/delivery/low_disk_warning_test.go`
- interface: `internal/delivery/review_slots_test.go`
- interface: `internal/delivery/run_slot_wait_test.go`
- interface: `internal/cli/deliver_workflow.go`
- interface: `internal/cli/deliver.go`
- interface: `internal/cli/implement.go`
- interface: `internal/cli/profile_preflight.go`
- interface: `internal/cli/profiles_validate.go`
- interface: `internal/cli/deliver_test.go`
- interface: `internal/cli/deliver_recovery_test.go`
- interface: `internal/cli/deliver_item_binary_test.go`
- interface: `internal/cli/deliver_run_slot_wait_test.go`
- creates: `internal/cli/time_ledger.go`
- creates: `internal/cli/implement_time_ledger_test.go`

## Consumers

- `CandidateRunner.RunSpec` and its `RunOrigin` argument — consumers: `./internal/delivery`, `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/delivery > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestEveryWayARunSlotWaitEndsRecordsOneSpan TestTheRunnerReceivesTheRunOriginOfTheItem TestARunSlotWaitParksAsTodayAtItsDeadline; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestImplementWritesTheLedgerHeaderWithTheOriginFromTheEnvironment TestImplementReadsAMalformedRunStartAsADirectStart TestARefusedStartKeepsItsProfileProofsAsRunlessSpans TestTheQueueOwnerPassesTheRunStartToItsChild TestTheDaemonRecorderIsBoundToTheRun; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → User Stories 1 and 3, Core Features 2, 5, 6, 7, 8 and 10, Goal 1.
- `_techspec.md` → System Architecture (Recording sites), Interfaces (`internal/delivery`, `internal/config`), Data Models (adoption, `ROUNDFIX_RUN_START`), Integration Points, Testing Approach (`internal/delivery`, `internal/cli`), Build Order 3, Risks (an old queue owner, a failed profile proof).
- ADR-0475, ADR-0398, ADR-0298, ADR-0421.
- Delegated Decision of 2026-12-09: What becomes of a Run Slot Wait or a profile proof that ends with no Run?
