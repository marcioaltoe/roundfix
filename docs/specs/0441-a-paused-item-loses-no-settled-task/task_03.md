---
task: task_03
spec: 0441-a-paused-item-loses-no-settled-task
status: pending
type: backend
complexity: high
---

# Task 03: The store keeps a Hold Request and the Queue Owner honours it at the Task boundary

## Overview

A queue item gains a pending Hold Request, kept in one new column of the Run Database. Recording it also records a Stop Request for every Run of the item, a new Run of the item starts stopped, and the store refuses to advance the item past it. The Queue Owner honours it when the item's Run ends, before it starts a Run and when its stage write meets it, parking the item `held: <text>` with its settled Tasks carried, and then goes on to the next item. It is verifiable alone through the store and engine tests; task_04 gives it its command.

## Requirements

1. MUST add `delivery_queue_items.hold_reason TEXT NOT NULL DEFAULT ''` through a migration that raises the schema version by one from the version at this Task's base, as the Data Models section says, add `HoldReason` to `DeliveryQueueItem`, and add `TestMigrateAddsTheHoldReason` to `internal/store/migrate_test.go`, which opens a database at the previous version and finds the column after the migration. The migration's consumers are the migration tests of `internal/store/migrate_test.go` and `internal/store/store_test.go` (`TestOpenCreatesRunDatabaseAndAppliesMigrations` among them) and the schema version tests of `internal/cli/migrate_test.go`, `internal/cli/migrate_check_test.go` and `internal/cli/doctor_storage_test.go`; each keeps passing.
2. MUST implement API Contract 6 of the TechSpec: `RequestDeliveryQueueHold` refuses when the stored owner PID is not the given one or the stage is not `running`, and with `*DeliveryHoldPendingError` when a request is pending; otherwise, in one transaction, it writes `hold_reason` and the `stop_requested_at` that `RequestStop` writes for every Active Implement Run of the Spec on its Item Branch. `UpdateDeliveryQueueItem` never writes `hold_reason` from the item it is given: a write to `parked` clears it, a write that keeps `running` leaves it, and a write to any other stage while a request is pending writes nothing and returns `*DeliveryHoldPendingError`. `CreateRun` sets `stop_requested_at` on a new Implement Run whose Spec and local branch match an item at `running` with a pending request. Invariants 4 and 5 hold.
3. MUST implement the Hold Request half of API Contracts 3 and 4 and API Contract 8: the engine holds the item with `held: <text>` on a Stopped Run and on a Clean Run whose request is pending, reading the request again after `KeepSettledTasks`; at the head of `runCandidate` a pending request holds the item and starts no Run; when the stage write to `reviewing` returns `*DeliveryHoldPendingError`, the engine holds the item with the error's reason; a Run that ends Unresolved, Budget Exceeded or with a step error parks under its own blocker, and that park ends the request; an owner that ends without a write leaves the request for the next owner. After a hold the owner goes on to the next queued item.
4. MUST add, each in the new test file the Context declares for its package: in `internal/store`, `TestRequestDeliveryQueueHoldRecordsTheRequestAndStopsTheRun`, `TestRequestDeliveryQueueHoldRefusesAnotherOwnerAStageOrASecondRequest`, `TestUpdateDeliveryQueueItemKeepsTheHoldRule` and `TestCreateRunStartsStoppedUnderAPendingHold`; in `internal/delivery`, `TestEngineHoldsACleanRunWhoseHoldIsPending`, `TestEngineHoldsBeforeARunWhenAHoldIsPending`, `TestEngineHoldsWhenTheReviewStageMeetsAPendingHold`, `TestEngineEndsAHoldWithTheOwnBlockerOfAFailedRun`, `TestEngineGoesOnToTheNextItemAfterAHold` and `TestEngineHonoursAHoldTwiceWithoutHarm`.
5. MUST satisfy the outside-evidence row: the Hold Request follows the finalizer pattern of the Kubernetes documentation, <https://kubernetes.io/docs/concepts/overview/working-with-objects/finalizers/>, section "How finalizers work", retrieved on 2026-12-09: "Each time a finalizer condition is satisfied, the controller removes that key from the resource's `finalizers` field." A request one client records is honoured by the one owner, is cleared when it is honoured (invariant 4), survives the owner that did not honour it and is honoured a second time without harm. `TestEngineHonoursAHoldTwiceWithoutHarm` and `TestUpdateDeliveryQueueItemKeepsTheHoldRule` prove it, and the Task's Result quotes the source.
6. MUST NOT change a Governed Path, and MUST NOT let any write move an item with a pending Hold Request to a stage other than `parked`.

## Subtasks

- [ ] Write the migration, store and engine tests and see them fail.
- [ ] Add the column, its migration and `HoldReason`.
- [ ] Add `RequestDeliveryQueueHold`, `DeliveryHoldPendingError`, the hold rule of `UpdateDeliveryQueueItem` and the stopped start in `CreateRun`.
- [ ] Make the engine honour a pending request after a Run, before a Run and at the review stage write.

## Acceptance Criteria

- [ ] A database at the previous schema version gains `hold_reason` on open, and every existing migration and schema version test still passes.
- [ ] While a Hold Request is pending, every Run of the item has a Stop Request, and no write moves the item to a stage other than `parked`; a park clears the request.
- [ ] Whatever ends the item's Run, the owner either holds the item as `held: <text>` with the settled Tasks carried or parks it under the Run's own blocker, and then starts the next queued item.
- [ ] A request left by an owner that stopped is honoured by the next owner before any Run starts.
- [ ] Outside-evidence row: the hold is cleared when honoured and honouring it twice does no harm, as the Kubernetes finalizer passage quoted in Requirement 5 describes; the Result records that source.

## Context

Builds on Spec 0438, which merges first: `HoldDeliveryQueueItem` in `internal/store/delivery.go` with `held` among the uncounted retry prefixes, `BlockerHeld` in `internal/delivery/engine.go` and `ParkClassHeld` in `internal/delivery/park_class.go`.

- instruction: `docs/adr/0476-a-supervisor-holds-a-running-delivery-queue-item-at-a-task-boundary-and-a-stopped-run-parks-its-item-held.md`
- instruction: `docs/adr/0022-stop-requests-travel-through-the-run-database.md`
- instruction: `docs/agents/domain.md`
- interface: `internal/store/store.go`
- interface: `internal/store/delivery.go`
- interface: `internal/store/migrate_test.go`
- creates: `internal/store/delivery_hold_request_test.go`
- interface: `internal/delivery/engine.go`
- interface: `internal/delivery/engine_test.go`
- interface: `internal/delivery/retry_test.go`
- creates: `internal/delivery/hold_request_test.go`

## Consumers

- The Run Database schema and its migration adding `hold_reason` — consumers: `./internal/store`, `./internal/cli`
- The Delivery Queue item record and its stage writes — consumers: `./internal/store`, `./internal/delivery`, `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/store ./internal/delivery > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestMigrateAddsTheHoldReason TestRequestDeliveryQueueHoldRecordsTheRequestAndStopsTheRun TestRequestDeliveryQueueHoldRefusesAnotherOwnerAStageOrASecondRequest TestUpdateDeliveryQueueItemKeepsTheHoldRule TestCreateRunStartsStoppedUnderAPendingHold TestEngineHoldsACleanRunWhoseHoldIsPending TestEngineHoldsBeforeARunWhenAHoldIsPending TestEngineHoldsWhenTheReviewStageMeetsAPendingHold TestEngineEndsAHoldWithTheOwnBlockerOfAFailedRun TestEngineGoesOnToTheNextItemAfterAHold TestEngineHonoursAHoldTwiceWithoutHarm; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -q 'hold_reason' internal/store/store.go && go test -count=1 ./internal/cli` — expected: exit 0.

## References

- `_prd.md` → Goals (second), User Stories 1 and 2, Core Features 3 and 4, Success Metrics 2 and 5.
- `_techspec.md` → API Contracts 3, 4, 6 and 8, Interfaces (`RequestDeliveryQueueHold`, `DeliveryHoldPendingError`), Data Models (queue item), invariants 4 and 5, Testing Approach, Integration Points (the finalizer source), Build Order 3.
- ADR-0476, ADR-0022, ADR-0384.
