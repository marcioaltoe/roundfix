---
task: task_03
spec: 0439-runs-finish-clean-and-fast
status: pending
type: backend
complexity: high
---

# Task 03: A Run's start records its origin, its Run Slot Wait and its profile proofs

## Overview

A Delivery Retry records on its item when it happened and one more retry, counted against the retry limit or not; the queue owner times each Run Slot Wait and tells its `roundfix implement` child how the Run was started, read from that record and never from the item's retry count; `roundfix implement` times its profile proofs, writes the ledger header after `CreateRun` so earlier Run-less spans are adopted, and binds the Daemon's recorder of task_02 to the Run. After this Task an Implement Run started by any path leaves a full ledger.

## Requirements

1. MUST add `delivery.RunOrigin` with its method `StartedBy` and change `CandidateRunner.RunSpec` to `RunSpec(ctx, gitRoot, specSlug string, origin RunOrigin)` as the TechSpec's Interfaces gives them, and adapt every implementation and fake: the production runner in `internal/cli/deliver_workflow.go` and the fakes of `internal/delivery` and `internal/cli` named in the Context.
2. MUST record one `run_slot_wait` span per wait in `waitRunSlot`, with the result `slot_acquired`, `expired`, `queue_deadline` or `stopped`, through a recorder the delivery engine receives as a dependency, bound by `internal/cli` to the queue's Spec, repository and Machine Label; a wait that ends with no Run stays Run-less with its result.
3. MUST add `RetriesTotal` and `RetriedAt` to `store.DeliveryQueueItem`, read from the columns task_01 added, and make `RetryDeliveryQueueItem` set `retried_at` from the store's clock and add one to `retries_total` in the statement that already moves the item, for every Delivery Retry it writes, counted against the retry limit or not; `RevertDeliveryQueueItemRetry` restores both from the item as it was before the retry (TechSpec invariant 13). `retry_count`, the retry limit, `UpdateDeliveryQueueItem`, `RecordDeliveryQueueItemMerged` and what `roundfix deliver status` prints in either format stay as they are.
4. MUST pass, on every `RunSpec` call of a start attempt, the call after a Run Slot Wait included, a `RunOrigin` whose `RetriedAt` and `DeliveryRetries` hold the item's `RetriedAt` and `RetriesTotal` and whose `AttemptAt` holds the start attempt time (TechSpec invariant 14), and implement `RunOrigin.StartedBy` by TechSpec invariant 12: `delivery_retry` when the item has a Delivery Retry and no Implement Run of the Spec was created at or after that retry's instant, else `delivery_queue`.
5. MUST put `ROUNDFIX_RUN_START` in the environment of the `roundfix implement` child, through `deliveryCommandEnvironment`, holding the origin, the Delivery Retry count and the start attempt time, separated by single spaces. The origin is `RunOrigin.StartedBy` called with the creation time of the Spec's latest Implement Run, which the runner already reads before it starts the child, and the count is the item's `retries_total`. MUST NOT read the item's `retry_count` for either. In the child, an absent or malformed value means a direct start with the child's own start time.
6. MUST record a `profile_proof` span for each `proveProfileSelectionWithRetry` call, retry waits included, with the profile selection as `detail` and `passed` or `failed`; a refused or failed start leaves those spans Run-less with the Spec, the repository and the start attempt time, and opens the Run Database for them on a best-effort basis whose error is ignored.
7. MUST, in `roundfix implement`, resolve the Repository Identity with `baseline.InspectRepositoryIdentity` beside the profile proofs and join it before `CreateRun`, write the ledger header with `Begin` after `CreateRun`, bind the Daemon's `Dependencies.TimeLedger` to the Run, and `Close` the writer after the Run's terminal state is written. When the identity cannot be resolved, that process records nothing. The queue owner owns its own writer and closes it when it stops.
8. MUST read the Machine Label once per process with `config.MachineLabel` and copy it into each row.
9. MUST NOT change what a Run, a queue, a Delivery Retry or a profile proof does beyond the record of Requirement 3: no wait, proof, stage a retry returns its item to, retry limit or exit status changes, and no ledger error reaches a command (ADR-0398, ADR-0298, ADR-0450).
10. MUST add the tests named in the Verification below. In `internal/store`: a Delivery Retry from a counted park and from a `runtime-infrastructure`, a `disk-full` and a `held` park (the `held` park is on the Delivery Base, because this Spec requires Spec 0438) each sets the instant and adds one to the total, a reverted retry restores both, and an item update keeps both; the existing `TestTheStoreDoesNotCountADiskFullRetry` still passes, because `retry_count` keeps its rule. In `internal/delivery`, with the fake clock and sleeper: one test per way a Run Slot Wait ends; the `RunOrigin` the runner receives for a first start, for a start after a counted retry, for a start after an uncounted retry and for the call after a Run Slot Wait; and a table over `RunOrigin.StartedBy` with no retry, a retry with no Implement Run, a retry later than the latest Implement Run and a retry earlier than it. In `internal/cli`: the header with the origin read from the environment, a malformed value read as a direct start, the Run-less proofs of a refused start, the child environment of the queue owner, the recorder bound to the Run, and two tests over a seeded Run Database that read the child's environment: the first Run after an uncounted Delivery Retry, with `retry_count` at zero, receives `delivery_retry` and a count of one, and the Run a resuming owner starts for an item whose Delivery Retry an Implement Run already followed, with `retry_count` above zero, receives `delivery_queue`.
11. Before handing back, MUST run whole the Go packages `./internal/store`, `./internal/delivery` and `./internal/cli` (the implement-task skill's handback rule).

## Subtasks

- [ ] Make a Delivery Retry record its instant and its total on the item, and the revert restore them.
- [ ] Add `RunOrigin` with `StartedBy`, change `RunSpec` and adapt the runner and every fake.
- [ ] Time the Run Slot Wait in the queue owner and pass `ROUNDFIX_RUN_START` to the child.
- [ ] Time the profile proofs and keep a refused start's proofs Run-less.
- [ ] Write the ledger header after `CreateRun`, bind the Daemon recorder and close the writer.
- [ ] Add the store, delivery and implement tests.

## Acceptance Criteria

- [ ] Each of the four ways a Run Slot Wait ends records one span with that result.
- [ ] A Delivery Retry from a counted park and from a `runtime-infrastructure`, a `disk-full` and a `held` park each sets `retried_at` and adds one to `retries_total`; a reverted retry leaves both as they were; an engine write of the item keeps them.
- [ ] The child of the first Run after a Delivery Retry receives `delivery_retry` with the item's `retries_total`, also when the item's `retry_count` is zero, and writes them into `run_time_ledgers`.
- [ ] An item's first start with no retry, and a start of an item whose latest Delivery Retry an Implement Run already followed, receive `delivery_queue`, also when the item's `retry_count` is above zero.
- [ ] A Run started directly records `direct`, and so does a child with an absent or malformed `ROUNDFIX_RUN_START`.
- [ ] Profile proof spans written before the Run exists are adopted by its ledger; those of a refused start stay Run-less with result `failed`.
- [ ] The Daemon's spans of a started Run carry its Run id, Spec, Repository Identity, checkout directory and Machine Label.

## Context

- instruction: `docs/adr/0475-a-run-records-where-its-time-went-on-the-machine-that-ran-it-and-each-machine-reports-its-own-runs.md`
- instruction: `docs/adr/0450-a-delivery-retry-ends-with-a-live-queue-owner-and-status-reports-a-queue-nobody-advances.md`
- instruction: `internal/baseline/repository.go`
- interface: `internal/store/delivery.go`
- creates: `internal/store/delivery_retry_record_test.go`
- interface: `internal/delivery/engine.go`
- interface: `internal/delivery/engine_test.go`
- interface: `internal/delivery/low_disk_warning_test.go`
- interface: `internal/delivery/review_slots_test.go`
- interface: `internal/delivery/run_slot_wait_test.go`
- creates: `internal/delivery/run_origin_test.go`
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
- `store.DeliveryQueueItem`, `RetryDeliveryQueueItem` and `RevertDeliveryQueueItemRetry` — consumers: `./internal/store`, `./internal/delivery`, `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/store > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestEveryDeliveryRetryRecordsItsInstantAndAddsToTheTotal TestARevertedDeliveryRetryRestoresItsRecord TestAnItemUpdateKeepsTheDeliveryRetryRecord TestTheStoreDoesNotCountADiskFullRetry; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/delivery > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestEveryWayARunSlotWaitEndsRecordsOneSpan TestTheRunnerReceivesTheRunOriginOfTheItem TestTheOriginIsADeliveryRetryUntilAnImplementRunFollowsTheRetry TestARunSlotWaitParksAsTodayAtItsDeadline; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestImplementWritesTheLedgerHeaderWithTheOriginFromTheEnvironment TestImplementReadsAMalformedRunStartAsADirectStart TestARefusedStartKeepsItsProfileProofsAsRunlessSpans TestTheQueueOwnerPassesTheRunStartToItsChild TestAnUncountedDeliveryRetryStartsADeliveryRetryRun TestAResumedItemStartsADeliveryQueueRunAfterItsRetryWasFollowed TestTheDaemonRecorderIsBoundToTheRun; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → User Stories 1 and 3, Core Features 2, 5, 6, 7, 8 and 10, Goal 1.
- `_techspec.md` → System Architecture (Recording sites), Interfaces (`internal/delivery`, `internal/store/delivery.go`, `internal/config`) and invariants 12 to 14, Data Models (adoption, `delivery_queue_items`, `ROUNDFIX_RUN_START`), Integration Points, Testing Approach (`internal/delivery`, `internal/cli`), Build Order 3, Risks (an old queue owner, a failed profile proof, an item retried before this Spec), Decisions (the plan review of 2026-12-09).
- ADR-0475, ADR-0398, ADR-0298, ADR-0421, ADR-0450.
- Delegated Decision of 2026-12-09: What becomes of a Run Slot Wait or a profile proof that ends with no Run?
