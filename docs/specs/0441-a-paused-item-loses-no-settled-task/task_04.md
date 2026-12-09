---
task: task_04
spec: 0441-a-paused-item-loses-no-settled-task
status: pending
type: backend
complexity: high
---

# Task 04: A Supervisor holds a running item with roundfix deliver park and sees the pending hold

## Overview

`roundfix deliver park <slug> --reason <text>` on an item at `running` while its Queue Owner is proven running records a Hold Request, writes no stage and returns at once; `roundfix deliver status` shows the pending hold, and `roundfix deliver stop` says that the next owner start holds the item. The Roundfix skill's `deliver` reference, the user guide, the glossary and ADR-0472 describe the hold. It is verifiable alone through the command's transcript tests over task_03's store and owner.

## Requirements

1. MUST implement API Contract 7 of the TechSpec: the park keeps the refusals of Spec 0438 for a missing queue, an unknown item, an item already `parked` or `merged`, a missing reason and an owner alive with an unreadable identity (ADR-0373), with their text, order and exit code; then an item whose Hold Request is pending refuses with Surface Transcript 3 whatever the owner's state; with the owner proven running, an item at `running` gets `RequestDeliveryQueueHold` from task_03 and Surface Transcript 1, and an item at any other stage refuses with Surface Transcript 2; with no owner running the park of Spec 0438 is unchanged. The park writes no item stage while an owner is proven running (invariant 6).
2. MUST implement the `Hold:` line of API Contract 9: before the `Park:` lines, for each pending request, the line of Surface Transcript 6, or `Hold: <slug> pending: <text>; the next owner start holds the item` when no owner is proven running.
3. MUST implement the Hold Request line of API Contract 5: `roundfix deliver stop` prints Surface Transcript 5 for an item at `running` whose request is pending, after it carries as task_02 made it.
4. MUST implement API Contract 10: the usage line of `park` reads `  park    Hold one item until a retry; a running item is held when its Tasks in flight settle`.
5. MUST assert Surface Transcripts 1, 2, 3, 5 and 6 whole, every line of standard output and standard error in order and the exit code, with only each transcript's declared variations, in `TestDeliverPark0441SurfaceTranscript1`, `TestDeliverPark0441SurfaceTranscript2`, `TestDeliverPark0441SurfaceTranscript3`, `TestDeliverStop0441SurfaceTranscript5` and `TestDeliverStatus0441SurfaceTranscript6`. Surface Transcript 2 restates Surface Transcript 2 of Spec 0438: remove `TestDeliverPark0438SurfaceTranscript2` from `internal/cli/deliver_park_test.go` as a declared break.
6. MUST add, in the new test file the Context declares, `TestDeliverStatusShowsAPendingHoldWithoutAnOwner`, `TestDeliverParkRefusesAnUnreadableOwnerIdentityAsBefore` (Success Metric 6), `TestDeliverParkUsageNamesTheRunningHold` and `TestDeliverParkOfARunningItemHoldsItWithItsSettledTasks`, which drives Success Metrics 2 to 4 through `runCLI` over the store and engine: the park exits `0` with the item still at `running`, status shows the pending hold, the Run ends Stopped, the item shows `held: <text>` with its `Resume:` line, every settled Task is completed on the Item Branch, and `roundfix deliver retry <slug>` returns it with its retry count unchanged.
7. MUST describe in the canonical `deliver` reference under `.agents/skills/roundfix/references/` and in `docs/user-guide/commands/deliver.md`: the park of a running item and its refusals, the Hold Request and the `Hold:` line, the blockers of the Data Models section, the stop line of a pending hold, and that a Task waiting for a Verification Capacity when the Stop Request arrives is not settled and runs again (ADR-0384).
8. MUST raise the two version keys of `.agents/skills/roundfix/SKILL.md` to the next patch version above the one at this Task's base, run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, and keep the bytes each writes.
9. MUST add **Hold Request** and revise **Park Class** in `CONTEXT.md` through domain-modeling, citing ADR-0476: the `held` class names an item a Supervisor held, an item whose Run ended Stopped and an item whose carry was refused.
10. MUST add `amended_by: [ADR-0476]` to the frontmatter of ADR-0472 and a dated notice, `**Amended by [ADR-0476](0476-a-supervisor-holds-a-running-delivery-queue-item-at-a-task-boundary-and-a-stopped-run-parks-its-item-held.md) (2026-12-09).**`, followed by one sentence saying that a running owner now holds an item at `running` at its Task boundary and that a Stopped queue Run parks its item `held`, in the form ADR-0450 carries for ADR-0477.
11. MUST NOT change a Governed Path other than these paths of the Spec's `_authorization.md`: `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md`. That list bounds the Governed Paths and no other path; this Task also changes the ordinary paths its Context declares.
12. MUST NOT hold an item at `queued` or at a later stage while its owner runs, and MUST NOT make the park wait for the hold to take effect.

## Subtasks

- [ ] Write the transcript and command tests and see them fail.
- [ ] Add the park of a running item, its refusals and the usage line.
- [ ] Add the `Hold:` lines and the stop line of a pending hold.
- [ ] Document the hold; raise the version; sync and record.
- [ ] Add **Hold Request**, revise **Park Class** and add the notice to ADR-0472.

## Acceptance Criteria

- [ ] With a running owner, the park of an item at `running` exits `0`, writes no stage and records the request; the park of an item at any other stage, a second park and the park under an unreadable owner identity exit `2` and write nothing.
- [ ] Status shows each pending request until the hold takes effect or ends, and then the item as `held: <text>` with its `Resume:` line.
- [ ] A stop with a pending request prints that the next owner start holds the item.
- [ ] The reference, its mirror and the guide describe the hold; the version record and the Behavior Surface record are current; the glossary and ADR-0472 carry the change.

## Context

Builds on Spec 0438, which merges first: `roundfix deliver park` and its refusals, the `Interrupted` stop lines and the usage in `internal/cli/deliver.go` and `internal/cli/cli.go`, `TestDeliverPark0438SurfaceTranscript2` in `internal/cli/deliver_park_test.go`, `ParkClassHeld` and its next action, and ADR-0472.

- instruction: `docs/adr/0476-a-supervisor-holds-a-running-delivery-queue-item-at-a-task-boundary-and-a-stopped-run-parks-its-item-held.md`
- instruction: `docs/agents/cli.md`
- instruction: `docs/agents/domain.md`
- interface: `docs/adr/0472-a-supervisor-holds-one-delivery-queue-item-while-no-owner-runs-and-a-stop-names-the-items-it-interrupted.md`
- interface: `internal/cli/deliver.go`
- interface: `internal/cli/cli.go`
- interface: `internal/cli/deliver_test.go`
- interface: `internal/cli/deliver_park_test.go`
- creates: `internal/cli/deliver_hold_request_test.go`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The output of `roundfix deliver park`, `roundfix deliver stop`, `roundfix deliver status` and the `deliver` usage — consumers: `./internal/cli`
- The Roundfix skill text, its version record and the Behavior Surface record — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestDeliverPark0441SurfaceTranscript1 TestDeliverPark0441SurfaceTranscript2 TestDeliverPark0441SurfaceTranscript3 TestDeliverStop0441SurfaceTranscript5 TestDeliverStatus0441SurfaceTranscript6 TestDeliverStatusShowsAPendingHoldWithoutAnOwner TestDeliverParkRefusesAnUnreadableOwnerIdentityAsBefore TestDeliverParkUsageNamesTheRunningHold TestDeliverParkOfARunningItemHoldsItWithItsSettledTasks; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `cmp .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md || exit 1; cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md || exit 1; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'Hold Request' || exit 1; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'Hold Request' || exit 1; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'Verification Capacity' || exit 1; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'Verification Capacity' || exit 1; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'held: stopped by a Stop Request' || exit 1; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'held: stopped by a Stop Request' || exit 1; go test -count=1 ./skills && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.
- `grep -F -- '**Hold Request**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Hold Request\*\*(:| —( |$))' && grep -F -- '**Park Class**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Park Class\*\*(:| —( |$))' && grep -A1 -E '^[*][*]Park Class[*][*]' CONTEXT.md | grep -q 'Hold Request' && grep -q '^amended_by: .ADR-0476.' docs/adr/0472-a-supervisor-holds-one-delivery-queue-item-while-no-owner-runs-and-a-stop-names-the-items-it-interrupted.md && tr -s '[:space:]' ' ' < docs/adr/0472-a-supervisor-holds-one-delivery-queue-item-while-no-owner-runs-and-a-stop-names-the-items-it-interrupted.md | grep -qF -- '**Amended by [ADR-0476]'` — expected: exit 0.

## References

- `_prd.md` → Goals (second and fifth), User Stories 1, 2 and 4, Core Features 2, 5, 6, 9, 13 and 14, Success Metrics 2, 3, 4, 6 and 12.
- `_techspec.md` → API Contracts 5, 7, 9 and 10, Surface Transcripts 1, 2, 3, 5 and 6, Data Models (blockers), invariant 6, Testing Approach (declared breaks), Glossary and records, Build Order 4.
- ADR-0476, ADR-0472, ADR-0373, ADR-0384.
