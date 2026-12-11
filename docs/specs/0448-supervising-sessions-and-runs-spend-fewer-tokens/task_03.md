---
task: task_03
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: pending
type: backend
complexity: high
---

# Task 03: `roundfix deliver wait` blocks on the Delivery Queue and returns each decision event once

## Overview

`roundfix deliver wait` is the Queue Wait: one command that blocks on the repository's Delivery Queue, prints nothing while it waits, and returns only when an item was parked or merged, a Decision Needed Line was journaled for an item, the queue holds a Pending Question, the queue ended or its owner is gone. It compares the queue with the last state it reported through `DiffQueueWait`, which task_01 adds, reading the `DecisionLine` values that the decision reader of `roundfix deliver status` returns since task_02, and keeps that state in a file per repository under one lock, so no event is lost and none is repeated, and a wait the harness ends early records nothing. The user guide, the Roundfix skill's `deliver` reference and the **Queue Wait** entry of `CONTEXT.md` describe the command in the same turn, the skill's version rises, and the version record, the surface record and the Skill Coverage Map take the new command, because the repository gate requires every command of the root help to be named in the Roundfix skill (`TestEveryCommandIsNamedInTheRoundfixSkill`). The slice is demoable on its own: a Supervisor starts a queue, runs the command in the background and wakes only on a decision.

## Requirements

1. MUST add the `wait` subcommand to `roundfix deliver`, beside `runDeliverStatus`, with the input, the text lines, the `--json` object and the exit codes of API Contract 1. It reads the queue with the store methods `deliver status` uses, the decision lines with `deliveryDecisionLines`, which returns `[]delivery.DecisionLine` since task_02, and the owner with the check behind `deliveryOwnerLine`, compares them with `delivery.DiffQueueWait`, and polls as `roundfix events --follow` does: the store's data version, then the `attachSleep` dependency, every 2 seconds. It prints nothing while it waits (PRD Core Feature 3).
2. MUST return at once with an event that happened after the last one a Queue Wait reported, with `Queue: ended` when the queue has ended, with `Queue: owner-gone` when the queue's owner is no longer running, and with `Queue: none` and exit 0 when the repository has no Delivery Queue (Surface Transcript 1). Invariant 1 of the TechSpec holds: a Queue Wait blocks only while the queue has a live owner and the comparison yields no event.
3. MUST keep the state file at `<home>/.roundfix/queue-wait/<repository key>.json` with a `.lock` sibling, following the pattern of the Update Check cache (`update-check.json`): the `WaitSnapshot` is written to a temporary file and renamed. The comparison, the output and the write happen under the one lock, and the file is written after the output was written, never before it (invariant 2), so two concurrent waits report each event once and a wait interrupted before its output exits 130 and records nothing (PRD Core Feature 4).
4. MUST add `roundfix deliver wait [--json]` to the `deliver` usage text, and print a usage error in the form of Surface Transcript 2 with exit 2.
5. MUST add these tests in `internal/cli/deliver_wait_test.go`, each asserting the behavior named. One test per Surface Transcript that asserts every line of standard output and standard error, in order, and the exit code: `TestDeliverWaitReproducesSurfaceTranscriptNoQueue` and `TestDeliverWaitReproducesSurfaceTranscriptUsageError`; then command tests on the seam of `internal/cli/deliver_owner_status_test.go` (a store in a temporary home, `updateCommandDependenciesForTest` with the fake owner processes and `attachSleep`): `TestDeliverWaitBlocksUntilAnItemParks`, the wait keeps blocking until an item parks and then prints its Decision Line; `TestDeliverWaitReportsAnEventOnlyOnce`, a second wait does not repeat the event the first reported; `TestDeliverWaitInterruptedExits130AndRecordsNothing`, an interrupt exits 130 and leaves the state file unchanged; `TestDeliverWaitConcurrentWaitsReportEachEventOnce`, two concurrent waits together report each event once; `TestDeliverWaitReportsAnEndedQueueAndAGoneOwner`, the ended and owner-gone outcomes; `TestDeliverWaitPrintsTheJSONForm`, the JSON form of an event; and `TestDeliverWaitPrintsNothingWhileItWaits`, no output before an event. The existing `TestDeliverLaneReproducesSurfaceTranscriptUnknownCommand` keeps passing with the full copy of the `deliver` usage pinned in `internal/cli/deliver_lane_removed_test.go` taking the new line. No test is renamed or removed.
6. MUST describe the Queue Wait, its lines, its JSON form with its schema name `roundfix-deliver-wait/v1` and its exit codes, as API Contract 1 states them and the command prints them, in `docs/user-guide/commands/deliver.md` and in the Roundfix skill's `deliver` reference, `.agents/skills/roundfix/references/deliver.md`, and name `roundfix deliver wait` in `docs/user-guide/commands.md`. Add the entry of the new command surface `command deliver wait` to the Skill Coverage Map, `docs/references/skill-coverage.json`, with the Roundfix skill's `deliver` reference as its skill.
7. MUST raise, in the skill's `SKILL.md`, its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys, and leave the rest of that file as it is. Then run `make skills-sync`, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` and `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, in that order, keeping the bytes each writes, so the existing `TestEveryOwnedSkillVersionIsRecorded`, `TestTheSkillCoverageMapIsCurrent`, `TestEveryCommandIsNamedInTheRoundfixSkill` and `TestAnUndocumentedCommandIsReported` keep passing with the new command.
8. MUST write the glossary entry **Queue Wait** in `CONTEXT.md` through the domain-modeling skill.
9. MUST NOT change the schema of the Run Database, add a table or a column, journal a queue event, or change what `roundfix deliver status` prints. MUST NOT change a Governed Path the Spec's `_authorization.md` does not list. When a test or guide that pins the changed text is a Governed Path outside that list, the Task MUST NOT edit it: it writes a Decision Needed Line that names the path and hands back. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.

## Subtasks

- [ ] Add the `deliver wait` subcommand with its state file, lock, text and JSON output and exit codes.
- [ ] Add the transcript and command tests, and give the pinned usage copy the new line.
- [ ] Document the Queue Wait in the user guide and the skill's `deliver` reference, and add its Skill Coverage Map entry.
- [ ] Raise the skill version, and record the mirror, the version record and the surface record.
- [ ] Write the **Queue Wait** glossary entry.

## Acceptance Criteria

- [ ] For every event kind of API Contract 1, a Queue Wait that starts before the event returns after it with one `Event:` line, the `Queue:` line and one `Item:` line per item not merged, and a second Queue Wait does not print that event again.
- [ ] A repository without a Delivery Queue reproduces Surface Transcript 1, and `roundfix deliver wait --bogus` reproduces Surface Transcript 2.
- [ ] A Queue Wait interrupted before its output exits 130, and the next Queue Wait reports the event the interrupted one did not print. The value 130 is the status a POSIX shell gives a command ended by SIGINT, signal 2: the GNU Bash Reference Manual, section 3.7.5 "Exit Status", states "When a command terminates on a fatal signal whose number is N, Bash uses the value 128+N as the exit status."
- [ ] Two concurrent Queue Waits report each event once between them.
- [ ] The user guide's `deliver` page, the command index and the skill's `deliver` reference name `roundfix deliver wait`, the reference names the schema `roundfix-deliver-wait/v1`, and the surface record and the Skill Coverage Map hold the new command.
- [ ] The skill's `SKILL.md` pair and its `deliver` reference pair are byte-identical, and the version record holds the raised version.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the Roundfix skill's `SKILL.md` pair and its `deliver` reference.

## Context

- instruction: `docs/adr/0491-a-supervisor-waits-on-a-delivery-queue-with-one-command-that-reports-each-decision-once.md`
- instruction: `internal/cli/update_check.go`
- instruction: `internal/cli/attach.go`
- instruction: `internal/cli/deliver_decision_lines.go`
- creates: `internal/cli/deliver_wait.go`
- creates: `internal/cli/deliver_wait_test.go`
- interface: `internal/cli/deliver.go`
- interface: `internal/cli/deliver_lane_removed_test.go`
- interface: `internal/cli/deliver_owner_status_test.go`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/user-guide/commands.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `CONTEXT.md`

## Consumers

- The `deliver` usage text and the output of `roundfix deliver wait` — consumers: `./internal/cli`
- The Roundfix skill text, its version record, the surface record and the Skill Coverage Map — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestDeliverWaitReproducesSurfaceTranscriptNoQueue TestDeliverWaitReproducesSurfaceTranscriptUsageError TestDeliverWaitBlocksUntilAnItemParks TestDeliverWaitReportsAnEventOnlyOnce TestDeliverWaitInterruptedExits130AndRecordsNothing TestDeliverWaitConcurrentWaitsReportEachEventOnce TestDeliverWaitReportsAnEndedQueueAndAGoneOwner TestDeliverWaitPrintsTheJSONForm TestDeliverWaitPrintsNothingWhileItWaits TestDeliverLaneReproducesSurfaceTranscriptUnknownCommand; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `for p in docs/user-guide/commands/deliver.md docs/user-guide/commands.md skills/roundfix/references/deliver.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "roundfix deliver wait" || { printf 'missing phrase in %s: %s\n' "$p" "roundfix deliver wait" >&2; exit 1; }; done; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- "roundfix-deliver-wait/v1" || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/deliver.md "roundfix-deliver-wait/v1" >&2; exit 1; }; cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md && cmp .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md` — expected: exit 0.
- `grep -F -- '**Queue Wait**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Queue Wait\*\*(:| —( |$))'` — expected: exit 0.
- `tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- "roundfix deliver wait" || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/deliver.md "roundfix deliver wait" >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" || exit 1; g="$(mktemp)"; go test -count=1 -v -tags docscontract ./internal/docscontract > "$g" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$g"; test "$s" -eq 0 || exit 1; for t in TestTheSkillCoverageMapIsCurrent TestEveryCommandIsNamedInTheRoundfixSkill TestAnUndocumentedCommandIsReported; do grep -q -- "--- PASS: $t " "$g" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Goals (first), User Stories 1 and 2, Core Feature 3, Core Feature 4, User Experience (Waiting on a queue), Success Metric 1, Glossary (**Queue Wait**).
- `_techspec.md` → System Architecture 1, Interfaces (`DiffQueueWait`, `DecisionLine`, invariants 1 and 2), Data Models (Queue Wait state file), API Contract 1, Surface Transcript 1, Surface Transcript 2, Testing Approach (Queue Wait), Build Order 1b, Build Order 1c, Coverage Map, Risks & Considerations (Undone changes), Decisions.
- ADR-0491, ADR-0414, ADR-0384.
