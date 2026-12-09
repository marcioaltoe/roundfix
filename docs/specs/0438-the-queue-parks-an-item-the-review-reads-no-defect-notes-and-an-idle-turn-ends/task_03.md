---
task: task_03
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
status: pending
type: backend
complexity: high
---

# Task 03: A Supervisor holds one queue item with deliver park, and a stop names what it interrupted

## Overview

`roundfix deliver park <slug> --reason <text>` parks one item of a stopped queue as `held: <text>` in the `held` Park Class, the owner skips it, and `roundfix deliver retry` returns it without counting a retry. `roundfix deliver stop` names each item it interrupted and how to hold it. The Roundfix skill's `deliver` reference and the user guide's `deliver` page describe the new command, the stop lines, and Task 02's idle park reason and QA decision lines.

## Requirements

1. MUST answer the adopted Backlog Entry `references/2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop.md` of 2026-12-09.
2. MUST implement API Contract 4 of the TechSpec: the command, its refusals with exit `2` and no write (invariant 3), and the store's `HoldDeliveryQueueItem`, which writes `stage: parked` and `blocker: held: <reason>` in one transaction that re-reads the item and refuses when the stored owner PID is not the one the command proved not running, keeping the retry count, branch, worktree and Run (invariant 4).
3. MUST implement API Contract 5: `BlockerHeld`, `ParkClassHeld` and its next action, `held` among the blockers whose Delivery Retry is not counted in both the engine and the store, and a retry that takes the path any other park takes from the item's state.
4. MUST implement API Contract 6: the stop lines, the `deliver` usage lines, and the top-level usage line, and update the assertion of that line in `internal/cli/deliver_retry_test.go`.
5. MUST assert each of Surface Transcripts 1 to 5 whole in its own test, every line of standard output and standard error in order and the exit code, with only the transcript's declared variations: `TestDeliverPark0438SurfaceTranscript1`, `TestDeliverPark0438SurfaceTranscript2`, `TestDeliverPark0438SurfaceTranscript3`, `TestDeliverPark0438SurfaceTranscript4` and `TestDeliverStop0438SurfaceTranscript5` of `internal/cli`, and add `TestDeliverRetryReturnsAHeldItemWithoutCountingIt` there, `TestClassifyParkNamesTheHeldClass` and `TestEngineSkipsAHeldItem` in `internal/delivery`, and `TestHoldDeliveryQueueItemKeepsTheItem` in `internal/store`, each in the new test file the Context declares for its package, covering Success Metrics 3 and 4.
6. MUST describe in the canonical `deliver` reference under `.agents/skills/roundfix/references/` and in `docs/user-guide/commands/deliver.md`: `roundfix deliver park`, the `held` Park Class and its uncounted retry, the stop lines, the park `runtime-infrastructure: <scope> was idle for 30m0s` after an Idle Turn, and the QA Report's decision lines printed for every item between its Run and its merge.
7. MUST add the surface `command deliver park` to `docs/references/skill-coverage.json` with the skill and sources of the other `deliver` commands.
8. MUST raise the two version keys of `.agents/skills/roundfix/SKILL.md` to the next patch version above the one at this Task's base, run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, and keep the bytes each writes.
9. MUST revise **Park Class** in `CONTEXT.md` through domain-modeling to name an item a Supervisor held with `roundfix deliver park`, citing ADR-0472.
10. MUST NOT change a Governed Path other than these paths of the Spec's `_authorization.md`: `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md`. That list bounds the Governed Paths and no other path; this Task also changes the ordinary paths its Context declares.
11. MUST NOT let `deliver park` write while a Queue Owner proven running is recorded or while the recorded owner is alive with an unreadable identity (ADR-0373), refusing the latter with the diagnostic and exit code Delivery Retry gives it, and MUST NOT make a stop park an item.

## Subtasks

- [ ] Write the transcript and unit tests and see them fail.
- [ ] Add the store write, the blocker, the Park Class and the uncounted retry.
- [ ] Add `deliver park`, the stop lines and both usage texts.
- [ ] Document the command, the stop lines, the idle park and the QA decision lines; add the coverage surface; raise the version; sync and record.
- [ ] Revise **Park Class** in `CONTEXT.md`.

## Acceptance Criteria

- [ ] On a stopped queue, `roundfix deliver park` holds a `running` item; status shows it in the `held` class; the owner skips it; `roundfix deliver retry` returns it with its retry count unchanged.
- [ ] The park is refused, with no write, while a live owner holds the queue, without `--reason`, and for an item already parked or merged.
- [ ] `roundfix deliver stop` names each item it left between `queued` and `merged`.
- [ ] The reference, its mirror, the guide and the coverage map describe the command; the version record and the Behavior Surface record are current.

## Context

- instruction: `docs/adr/0472-a-supervisor-holds-one-delivery-queue-item-while-no-owner-runs-and-a-stop-names-the-items-it-interrupted.md`
- instruction: `docs/adr/0395-a-queue-item-stops-only-for-its-own-work.md`
- instruction: `docs/adr/0450-a-delivery-retry-ends-with-a-live-queue-owner-and-status-reports-a-queue-nobody-advances.md`
- instruction: `docs/agents/cli.md`
- instruction: `docs/agents/domain.md`
- interface: `internal/store/delivery.go`
- creates: `internal/store/delivery_hold_test.go`
- interface: `internal/delivery/engine.go`
- interface: `internal/delivery/park_class.go`
- interface: `internal/delivery/park_class_test.go`
- creates: `internal/delivery/held_park_test.go`
- interface: `internal/cli/deliver.go`
- interface: `internal/cli/cli.go`
- interface: `internal/cli/deliver_retry_test.go`
- creates: `internal/cli/deliver_park_test.go`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/references/skill-coverage.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The Delivery Queue item record and its retry count — consumers: `./internal/store`, `./internal/delivery`
- The Park Class and its next action, read by status and the follow-up views — consumers: `./internal/delivery`, `./internal/cli`
- The output of `roundfix deliver park`, `roundfix deliver stop`, `roundfix deliver status` and both usage texts — consumers: `./internal/cli`
- The Roundfix skill text, its version record, the Skill Coverage Map and the Behavior Surface record — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestDeliverPark0438SurfaceTranscript1 TestDeliverPark0438SurfaceTranscript2 TestDeliverPark0438SurfaceTranscript3 TestDeliverPark0438SurfaceTranscript4 TestDeliverStop0438SurfaceTranscript5 TestDeliverRetryReturnsAHeldItemWithoutCountingIt; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/delivery ./internal/store > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestClassifyParkNamesTheHeldClass TestEngineSkipsAHeldItem TestHoldDeliveryQueueItemKeepsTheItem; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `cmp .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md || exit 1; cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md || exit 1; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'roundfix deliver park' || exit 1; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'roundfix deliver park' || exit 1; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'was idle for 30m0s' || exit 1; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'was idle for 30m0s' || exit 1; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'QA Report' || exit 1; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'QA Report' || exit 1; grep -qF -- 'held' .agents/skills/roundfix/references/deliver.md || exit 1; grep -qF -- 'held' docs/user-guide/commands/deliver.md || exit 1; grep -qF '"command deliver park"' docs/references/skill-coverage.json && grep -qF '"command deliver park"' docs/references/behavior-surfaces.json && go test -count=1 ./skills && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.
- `grep -F -- '**Park Class**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Park Class\*\*(:| —( |$))' && grep -A1 -E '^[*][*]Park.Class[*][*]:' CONTEXT.md | grep -q 'deliver park'` — expected: exit 0.

## References

- `_prd.md` → Goals (second), Core Features 4, 5, 6 and 9, Success Metrics 3 and 4.
- `_techspec.md` → API Contracts 4, 5 and 6, Surface Transcripts 1, 2, 3, 4 and 5, Interfaces (`HoldDeliveryQueueItem`), Data Models (Delivery Queue item), invariants 3 and 4, Testing Approach, Build Order 3.
- `references/2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop.md`.
- ADR-0472, ADR-0395, ADR-0450, ADR-0279, ADR-0365.
