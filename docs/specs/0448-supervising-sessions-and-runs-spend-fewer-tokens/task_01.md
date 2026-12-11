---
task: task_01
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: pending
type: backend
complexity: high
---

# Task 01: A Queue Wait blocks on the Delivery Queue and returns each decision event once

## Overview

`roundfix deliver wait` is the Queue Wait: one command that blocks on the repository's Delivery Queue, prints nothing while it waits, and returns only when an item was parked or merged, a Decision Needed Line was journaled for an item, the queue holds a Pending Question, the queue ended or its owner is gone. It compares the queue with the last state it reported, kept in a state file per repository under one lock, so no event is lost and none is repeated, and a wait the harness ends early records nothing. The slice is demoable on its own: a Supervisor starts a queue, runs the command in the background and wakes only on a decision.

## Requirements

1. MUST add `DiffQueueWait` with the types and signature of the TechSpec's Interfaces (`WaitEventKind`, `WaitEvent`, `WaitMark`, `WaitSnapshot`). It returns one event per item that newly reached `parked` or `merged`, one per Decision Needed Line journaled after the item's `DecisionCursor` on the item's current Run, and one for a Pending Question that differs from the snapshot's, with the Park Class from `ClassifyPark` and the question from `PendingQuestionFor`. Task progress, a stage change that is neither park nor merge, and a wait for a Run slot or the Machine Verification Capacity yield no event (PRD Core Features 1 and 2, ADR-0491).
2. MUST add `DecisionLine` with the fields of the TechSpec's Interfaces, and change the decision reader of `roundfix deliver status` to return `[]DecisionLine`, which a renderer turns into the status lines; the text `roundfix deliver status` prints stays byte-identical.
3. MUST add the `wait` subcommand to `roundfix deliver`, beside `runDeliverStatus`, with the input, the text lines, the `--json` object and the exit codes of API Contract 1. It reads the queue with the store methods `deliver status` uses, the decision lines with `deliveryDecisionLines` and the owner with the check behind `deliveryOwnerLine`, and polls as `roundfix events --follow` does: the store's data version, then the `attachSleep` dependency, every 2 seconds. It prints nothing while it waits (PRD Core Feature 3).
4. MUST return at once with an event that happened after the last one a Queue Wait reported, with `Queue: ended` when the queue has ended, with `Queue: owner-gone` when the queue's owner is no longer running, and with `Queue: none` and exit 0 when the repository has no Delivery Queue (Surface Transcript 1). Invariant 1 of the TechSpec holds: a Queue Wait blocks only while the queue has a live owner and the comparison yields no event.
5. MUST keep the state file at `<home>/.roundfix/queue-wait/<repository key>.json` with a `.lock` sibling, following the pattern of the Update Check cache (`update-check.json`): the snapshot is written to a temporary file and renamed. The comparison, the output and the write happen under the one lock, and the file is written after the output was written, never before it (invariant 2), so two concurrent waits report each event once and a wait interrupted before its output exits 130 and records nothing (PRD Core Feature 4).
6. MUST add `roundfix deliver wait [--json]` to the `deliver` usage text, and print a usage error in the form of Surface Transcript 2 with exit 2.
7. MUST add these tests, each asserting the behavior named. In `internal/delivery/wait_test.go`, table tests of `DiffQueueWait`: `TestDiffQueueWaitReportsEachDecisionEventOnce`, one event for each of a park, a merge, a Decision Needed Line and a Pending Question; and `TestDiffQueueWaitIgnoresProgressStageChangesAndCapacityWaits`, no event for task progress, a stage change that is not a park, or a capacity wait. In `internal/cli/deliver_wait_test.go`, one test per Surface Transcript that asserts every line of standard output and standard error, in order, and the exit code: `TestDeliverWaitReproducesSurfaceTranscriptNoQueue` and `TestDeliverWaitReproducesSurfaceTranscriptUsageError`; then command tests on the seam of `internal/cli/deliver_owner_status_test.go` (a store in a temporary home, `updateCommandDependenciesForTest` with the fake owner processes and `attachSleep`): `TestDeliverWaitBlocksUntilAnItemParks`, the wait keeps blocking until an item parks and then prints its Decision Line; `TestDeliverWaitReportsAnEventOnlyOnce`, a second wait does not repeat the event the first reported; `TestDeliverWaitInterruptedExits130AndRecordsNothing`, an interrupt exits 130 and leaves the state file unchanged; `TestDeliverWaitConcurrentWaitsReportEachEventOnce`, two concurrent waits together report each event once; `TestDeliverWaitReportsAnEndedQueueAndAGoneOwner`, the ended and owner-gone outcomes; `TestDeliverWaitPrintsTheJSONForm`, the JSON form of an event; and `TestDeliverWaitPrintsNothingWhileItWaits`, no output before an event. The existing `TestDeliverLaneReproducesSurfaceTranscriptUnknownCommand` keeps passing with the full copy of the `deliver` usage pinned in `internal/cli/deliver_lane_removed_test.go` taking the new line, and the existing `TestEveryOwnedSkillVersionIsRecorded` keeps passing with the raised skill version. No test is renamed or removed.
8. MUST describe the Queue Wait, its lines, its JSON form with its schema name and its exit codes in `docs/user-guide/commands/deliver.md` and name it in `docs/user-guide/commands.md`, and describe it in the Roundfix skill's `deliver` reference. In the skill's `SKILL.md`, raise its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys, and leave the rest of that file as it is. Run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, in that order, keeping the bytes each writes.
9. MUST write the glossary entry **Queue Wait** in `CONTEXT.md` through the domain-modeling skill.
10. MUST NOT change the schema of the Run Database, add a table or a column, journal a queue event, or change what `roundfix deliver status` prints. MUST NOT change a Governed Path the Spec's `_authorization.md` does not list. When a test or guide that pins the changed text is a Governed Path outside that list, the Task MUST NOT edit it: it writes a Decision Needed Line that names the path and hands back. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.

## Subtasks

- [ ] Add `DiffQueueWait` and its table tests.
- [ ] Add the `deliver wait` subcommand with its state file, lock, text and JSON output and exit codes.
- [ ] Add the transcript and command tests, and give the pinned usage copy the new line.
- [ ] Document the Queue Wait in the user guide and the skill's `deliver` reference, raise the skill version, and record the skill and coverage records.
- [ ] Write the **Queue Wait** glossary entry.

## Acceptance Criteria

- [ ] For every event kind of API Contract 1, a Queue Wait that starts before the event returns after it with one `Event:` line, the `Queue:` line and one `Item:` line per item not merged, and a second Queue Wait does not print that event again.
- [ ] Task progress, a stage change that is neither park nor merge, and a capacity wait leave a Queue Wait blocked and silent.
- [ ] A repository without a Delivery Queue reproduces Surface Transcript 1, and `roundfix deliver wait --bogus` reproduces Surface Transcript 2.
- [ ] A Queue Wait interrupted before its output exits 130, and the next Queue Wait reports the event the interrupted one did not print. The value 130 is the status a POSIX shell gives a command ended by SIGINT, signal 2: the GNU Bash Reference Manual, section 3.7.5 "Exit Status", states "When a command terminates on a fatal signal whose number is N, Bash uses the value 128+N as the exit status."
- [ ] Two concurrent Queue Waits report each event once between them.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the Roundfix skill's `SKILL.md` pair and its `deliver` reference.

## Context

- instruction: `docs/adr/0491-a-supervisor-waits-on-a-delivery-queue-with-one-command-that-reports-each-decision-once.md`
- instruction: `internal/cli/update_check.go`
- instruction: `internal/cli/attach.go`
- instruction: `internal/delivery/park_class.go`
- instruction: `internal/delivery/question.go`
- interface: `internal/cli/deliver_decision_lines.go`
- interface: `internal/cli/deliver_decision_lines_test.go`
- creates: `internal/delivery/wait.go`
- creates: `internal/delivery/wait_test.go`
- creates: `internal/cli/deliver_wait.go`
- creates: `internal/cli/deliver_wait_test.go`
- interface: `internal/cli/deliver.go`
- interface: `internal/cli/deliver_lane_removed_test.go`
- interface: `internal/cli/deliver_owner_status_test.go`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/user-guide/commands.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`
- interface: `CONTEXT.md`

## Consumers

- The `deliver` usage text and the output of `roundfix deliver wait` — consumers: `./internal/cli`
- The comparison of a Delivery Queue with the last reported state — consumers: `./internal/delivery`
- The Roundfix skill text, its version record, the surface record and the skill coverage map — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/delivery > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestDiffQueueWaitReportsEachDecisionEventOnce TestDiffQueueWaitIgnoresProgressStageChangesAndCapacityWaits; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestDeliverWaitReproducesSurfaceTranscriptNoQueue TestDeliverWaitReproducesSurfaceTranscriptUsageError TestDeliverWaitBlocksUntilAnItemParks TestDeliverWaitReportsAnEventOnlyOnce TestDeliverWaitInterruptedExits130AndRecordsNothing TestDeliverWaitConcurrentWaitsReportEachEventOnce TestDeliverWaitReportsAnEndedQueueAndAGoneOwner TestDeliverWaitPrintsTheJSONForm TestDeliverWaitPrintsNothingWhileItWaits TestDeliverLaneReproducesSurfaceTranscriptUnknownCommand; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `for p in docs/user-guide/commands/deliver.md docs/user-guide/commands.md skills/roundfix/references/deliver.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "roundfix deliver wait" || { printf 'missing phrase in %s: %s\n' "$p" "roundfix deliver wait" >&2; exit 1; }; done; cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md && cmp .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md` — expected: exit 0.
- `grep -F -- '**Queue Wait**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Queue Wait\*\*(:| —( |$))'` — expected: exit 0.
- `tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- "roundfix-deliver-wait/v1" || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/deliver.md "roundfix-deliver-wait/v1" >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Goals (first), User Stories 1 and 2, Core Feature 1, Core Feature 2, Core Feature 3, Core Feature 4, User Experience (Waiting on a queue), Success Metric 1, Glossary (**Queue Wait**).
- `_techspec.md` → System Architecture 1, Interfaces (`DiffQueueWait`, invariants 1 and 2), Data Models (Queue Wait state file), API Contract 1, Surface Transcript 1, Surface Transcript 2, Coverage Map, Testing Approach (Queue Wait), Build Order 1, Risks & Considerations (Undone changes), Decisions.
- ADR-0491, ADR-0414, ADR-0384.
