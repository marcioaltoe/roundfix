---
task: task_03
spec: 0444-an-amended-plan-resumes-delivery
status: pending
type: backend
complexity: high
---

# Task 03: A retry after progress is not counted, and roundfix deliver limits sets the retry limit

## Overview

A Delivery Retry decides once whether it is counted, before the limit check: a retry whose item's Run settled a Task for the first time since the item's progress instant is not counted, the uncounted park classes stay uncounted and win, and every accepted retry says whether it was counted with the count and the limit. A retry refused at the limit names `roundfix deliver limits --max-retries <n>`, a new command that writes the queue's retry limit and nothing else, with or without a Queue Owner. The slice is verifiable alone through the engine, store and command tests, Surface Transcripts 5 to 7 and the built binary.

## Requirements

1. MUST implement invariants 9 and 10: the engine computes one `RetryCount` decision before the limit check and passes it to the store, which keeps its own limit check on the same decision in its transaction. A retry is uncounted for progress when a Run of the item completed after `progress_since_unix` and settled a Task that no Run of the item created before it had settled, read from the Run journals `loadReconcileTaskCoverage` already replays; every accepted retry that reaches the store write sets `progress_since_unix` to its own instant. The limit refuses only a retry that would be counted.
2. MUST keep the uncounted retries of the Delivery Base, applied before the progress decision, with the park class winning over progress: `runtime-infrastructure` (ADR-0245), `disk-full` (ADR-0370), a merge made outside the queue, still recorded before any count (ADR-0237), and the `held` Park Class of Spec 0438 (ADR-0472).
3. MUST add `delivery_queue_items.progress_since_unix INTEGER NOT NULL DEFAULT 0`, scanned into the `ProgressSince` field of `DeliveryQueueItem`, set when the queue is created and at every accepted retry, with the idempotent migration pattern of the limit columns; `RetryRecord` gains `ProgressUncounted`, and `RevertDeliveryQueueItemRetry` restores `before.ProgressSince`.
4. MUST implement API Contract 5: every accepted retry ends its own lines with `Retries of <slug>: <count> of <limit>; this retry was counted` or `…; this retry was not counted: <reason>`, with `<count> with no limit` when the queue has none, and the reasons `the item was parked <class>`, `the merge was made outside the queue` and `Run <id> settled <n> Task(s) for the first time`.
5. MUST implement API Contract 6 for the limit: the refusal at the retry limit keeps its reason and gains the `Next:` section `raise the limit with roundfix deliver limits --max-retries <n>, then run roundfix deliver retry <slug>`.
6. MUST implement API Contract 7 and invariant 11: `roundfix deliver limits --max-retries <n>` with `n` at least `1` and a Delivery Queue writes `delivery_queues.max_retries` through `SetDeliveryQueueMaxRetries`, prints `Retries per item: <previous|none> -> <n>` and exits `0`, with or without a Queue Owner and without stopping one; a missing flag, a value below `1`, a positional argument and a repository without a Delivery Queue refuse in the Preflight form with exit `2` and write nothing. Add the command to `runDeliverCommand`, `deliverUsage` and the top-level synopsis, and update the tests that pin those bytes (`TestDeliverHelpReproducesSurfaceTranscriptWithoutTheLane` with `retiredLaneDeliverHelp`, and the synopsis assertion of the retry tests) as declared breaks of this Task.
7. MUST complete the `Retries of <slug>:` line in the transcript tests of task_01 and task_02 (`TestDeliverRetry0444SurfaceTranscript1` to `TestDeliverRetry0444SurfaceTranscript4`) so each asserts its transcript whole.
8. MUST add, in the new test files the Context declares: in `internal/store`, `TestSetDeliveryQueueMaxRetriesWritesOnlyTheLimit`, `TestSetDeliveryQueueMaxRetriesWithoutAQueueRefuses`, `TestRetryDeliveryQueueItemLeavesAnUncountedRetryUncounted`, `TestProgressSinceMigratesFromThePreviousSchema` and `TestRevertDeliveryQueueItemRetryRestoresTheProgressInstant`; in `internal/delivery`, `TestEngineRetryAfterProgressIsNotCounted`, `TestEngineRetryWithoutProgressIsCounted`, `TestEngineParkClassWinsOverProgress` and `TestEngineLimitRefusesOnlyACountedRetry`; in `internal/cli`, `TestRetryProgressReadsTheRunJournals`, `TestDeliverLimitsRefusesWithoutWriting`, `TestDeliverLimitsLeavesTheQueueOwnerRunning`, `TestDeliverRetry0444SurfaceTranscript5`, `TestDeliverLimits0444SurfaceTranscript6` and `TestDeliverLimits0444SurfaceTranscript7`, each transcript test asserting every line of standard output and standard error in order and the exit code varying in nothing but the declared variations.
9. MUST add the built-binary tests `TestBuiltBinaryRetryCountFollowsProgress` (Success Metric 6), `TestBuiltBinaryDeliverLimitsRaisesTheLimitOfARunningQueue` (Success Metric 7, with a proven running Queue Owner and with none) and `TestBuiltBinaryUncountedParkClassesStayUncounted` (Success Metric 8, first clause), built with `testfixture.ProductBinary`, the one way a test builds the binary. Before changing the production code, run each against the Delivery Base as a characterization and record in the Task's Result what it observed there, including `roundfix deliver limits` refused as an unknown command.
10. MUST add the surface `command deliver limits` to `docs/references/skill-coverage.json` with the skill file and sources of `command deliver retry`, and revise **Delivery Queue Limit** and **Delivery Queue** in `CONTEXT.md` through domain-modeling, citing ADR-0487: each definition line names `roundfix deliver limits`, and the counting rule is stated under **Delivery Queue Limit**.
11. MUST describe the count line, the progress rule and `roundfix deliver limits` in `.agents/skills/roundfix/references/deliver.md` and in `docs/user-guide/commands/deliver.md`; run `make skills-sync`, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` and `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, keeping the bytes each writes.
12. MUST NOT make the deadline or the Queue Token Ceiling settable (ADR-0199), reset a retry count, or let `deliver limits` write `0`.
13. MUST keep every Governed Path it changes within the grant of `_authorization.md`; the Governed Paths it changes are `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md`.

## Subtasks

- [ ] Record the Delivery Base characterization with the three built-binary tests; write the store, engine and command tests and see them fail.
- [ ] Add the progress instant with its migration and revert, and the one count decision shared by engine and store.
- [ ] Print the count line and the `Next:` section at the limit; complete the earlier transcript tests.
- [ ] Add `roundfix deliver limits` with its store write, usage and synopsis.
- [ ] Add the coverage surface and the glossary entries; describe the behavior in the skill reference and the user guide; run the three records.

## Acceptance Criteria

- [ ] A retry after a Run that settled a Task for the first time is not counted and says so with the Run and the number; a retry after a Run that settled nothing new is counted; each uncounted park class stays uncounted and wins over progress.
- [ ] The limit refuses only a counted retry, and its refusal names `roundfix deliver limits --max-retries <n>`.
- [ ] `roundfix deliver limits --max-retries <n>` changes only `delivery_queues.max_retries`, keeps a running Queue Owner running, and each refusal exits `2` and writes nothing.
- [ ] A revert restores the progress instant; a database of the previous schema migrates.
- [ ] Surface Transcripts 1 to 7 are asserted whole, and the built-binary tests pass; the Delivery Base characterization is recorded.
- [ ] The Skill Coverage Map holds `command deliver limits`; the glossary, the skill reference and the user guide are current, with the skill version and Behavior Surface records.
- [ ] No Governed Path outside the grant changes.

## Context

Builds on Spec 0438, which merges first: the `held` Park Class (`BlockerHeld` in `internal/delivery/engine.go`, `ParkClassHeld` in `internal/delivery/park_class.go`) joins the uncounted retries at the two count sites this Task changes, the engine's limit check and the increment of `RetryDeliveryQueueItem` in `internal/store/delivery.go`; `HoldDeliveryQueueItem` parks an item `held`; `park` is in `deliverUsage` and the top-level synopsis. Builds on Spec 0441: the Queue Owner's carry before a Run and at a hold, whose settled Tasks a later Run's journal reads as settled before it. Builds on task_01 and task_02: `RetryRecord`, the retry lines and the transcript tests this Task completes.

- instruction: `docs/adr/0487-a-delivery-retry-after-progress-is-not-counted-and-the-retry-limit-of-a-queue-in-delivery-can-be-set.md`
- instruction: `docs/agents/domain.md`
- instruction: `docs/agents/cli.md`
- instruction: `internal/cli/implement_test.go`
- interface: `internal/delivery/engine.go`
- interface: `internal/delivery/retry_test.go`
- creates: `internal/delivery/retry_count_test.go`
- interface: `internal/store/delivery.go`
- interface: `internal/store/store.go`
- interface: `internal/store/delivery_limits_test.go`
- creates: `internal/store/delivery_progress_test.go`
- interface: `internal/cli/deliver.go`
- interface: `internal/cli/cli.go`
- interface: `internal/cli/deliver_retry_test.go`
- interface: `internal/cli/deliver_lane_removed_test.go`
- creates: `internal/cli/deliver_limits_test.go`
- creates: `internal/cli/deliver_retry_count_binary_unix_test.go`
- interface: `CONTEXT.md`
- interface: `docs/references/skill-coverage.json`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The retry count line, the limit refusal, `roundfix deliver limits` and the `deliver` usage — consumers: `./internal/cli`
- `(*Engine).Retry` and `RetryCount` — consumers: `./internal/delivery`, `./internal/cli`
- `RetryDeliveryQueueItem`, `RevertDeliveryQueueItemRetry`, `SetDeliveryQueueMaxRetries` and the `progress_since_unix` column — consumers: `./internal/store`, `./internal/delivery`, `./internal/cli`
- The `deliver` reference, its mirror and the `SKILL.md` pair — consumers: `./skills`
- The Skill Coverage Map, the user guide's `deliver` page and the Behavior Surface record — consumers: `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestRetryProgressReadsTheRunJournals TestDeliverLimitsRefusesWithoutWriting TestDeliverLimitsLeavesTheQueueOwnerRunning TestDeliverRetry0444SurfaceTranscript1 TestDeliverRetry0444SurfaceTranscript2 TestDeliverRetry0444SurfaceTranscript3 TestDeliverRetry0444SurfaceTranscript4 TestDeliverRetry0444SurfaceTranscript5 TestDeliverLimits0444SurfaceTranscript6 TestDeliverLimits0444SurfaceTranscript7 TestBuiltBinaryRetryCountFollowsProgress TestBuiltBinaryDeliverLimitsRaisesTheLimitOfARunningQueue TestBuiltBinaryUncountedParkClassesStayUncounted; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/delivery ./internal/store > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestEngineRetryAfterProgressIsNotCounted TestEngineRetryWithoutProgressIsCounted TestEngineParkClassWinsOverProgress TestEngineLimitRefusesOnlyACountedRetry TestSetDeliveryQueueMaxRetriesWritesOnlyTheLimit TestSetDeliveryQueueMaxRetriesWithoutAQueueRefuses TestRetryDeliveryQueueItemLeavesAnUncountedRetryUncounted TestProgressSinceMigratesFromThePreviousSchema TestRevertDeliveryQueueItemRetryRestoresTheProgressInstant; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -F -- '**Delivery Queue Limit**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Delivery Queue Limit\*\*(:| —( |$))' && grep -F -- '**Delivery Queue**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Delivery Queue\*\*(:| —( |$))' && grep -E '^[*][*]Delivery Queue Limit[*][*]' CONTEXT.md | grep -qF 'deliver limits' && grep -E '^[*][*]Delivery Queue[*][*]' CONTEXT.md | grep -qF 'deliver limits'` — expected: exit 0.
- `grep -qF -- '"command deliver limits"' docs/references/skill-coverage.json || exit 1; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'deliver limits' || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/deliver.md 'deliver limits' >&2; exit 1; }; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'deliver limits' || { printf 'missing phrase in %s: %s\n' docs/user-guide/commands/deliver.md 'deliver limits' >&2; exit 1; }; cmp -s .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md && go test -count=1 ./skills && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Goals (fourth and fifth), User Stories 7 and 8, Core Features 13 to 16 and 19, Success Metrics 6, 7 and 8.
- `_techspec.md` → Interfaces (`RetryCount`, `RetryRecord`, `SetDeliveryQueueMaxRetries`), invariants 9 to 11, Data Models (`progress_since_unix`), API Contracts 5, 6 and 7, Surface Transcripts 5, 6 and 7, Risks & Considerations, Testing Approach, Build Order 3.
- ADR-0487, ADR-0199, ADR-0245, ADR-0370, ADR-0237, ADR-0472, ADR-0450.
