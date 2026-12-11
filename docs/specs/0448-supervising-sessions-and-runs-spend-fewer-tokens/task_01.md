---
task: task_01
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: completed
type: backend
complexity: medium
---

# Task 01: A comparison of the Delivery Queue with the last reported state yields each decision event once

## Overview

`DiffQueueWait` is the pure comparison behind the Queue Wait: it takes the state a Queue Wait last reported, the Delivery Queue and its Decision Needed Lines, and returns the events that need a decision together with the next state to keep. An item that newly reached `parked` or `merged`, a Decision Needed Line journaled after the last one reported, and a new Pending Question each yield one event; Task progress, any other stage change and a capacity wait yield none. The slice reads no store, writes no file and prints nothing, so it is verifiable on its own through table tests, and task_02 builds the `roundfix deliver wait` command on it.

## Requirements

1. MUST add `DiffQueueWait` in `internal/delivery/wait.go` with the types and signature of the TechSpec's Interfaces (`WaitEventKind`, `WaitEvent`, `WaitMark`, `WaitSnapshot`). It returns one event per item that newly reached `parked` or `merged`, one per Decision Needed Line journaled after the item's `DecisionCursor` on the item's current Run, and one for a Pending Question that differs from the snapshot's, with the Park Class from `ClassifyPark` and the question from `PendingQuestionFor`. Task progress, a stage change that is neither park nor merge, and a wait for a Run slot or the Machine Verification Capacity yield no event (PRD Core Features 1 and 2, ADR-0491).
2. MUST add `DecisionLine` in `internal/delivery/wait.go` with the fields of the TechSpec's Interfaces, as the input `DiffQueueWait` reads.
3. MUST add these tests in `internal/delivery/wait_test.go`, table tests of `DiffQueueWait`, each asserting the behavior named: `TestDiffQueueWaitReportsEachDecisionEventOnce`, one event for each of a park, a merge, a Decision Needed Line and a Pending Question, and none when the same queue is compared with the snapshot the first comparison returned; and `TestDiffQueueWaitIgnoresProgressStageChangesAndCapacityWaits`, no event for task progress, a stage change that is not a park, or a capacity wait. No test is renamed or removed.
4. MUST NOT read or write the store, a file or the Run Event Stream from `DiffQueueWait`, and MUST NOT change a Governed Path.

## Subtasks

- [ ] Add the types of the TechSpec's Interfaces and `DiffQueueWait`.
- [ ] Add the two table tests.

## Acceptance Criteria

- [ ] For each of a park, a merge, a Decision Needed Line and a Pending Question, `DiffQueueWait` returns one event, and comparing the same queue with the snapshot it returned yields no event.
- [ ] Task progress, a stage change that is neither park nor merge, and a capacity wait yield no event, so a Queue Wait built on the comparison stays blocked and silent.

## Context

- instruction: `docs/adr/0491-a-supervisor-waits-on-a-delivery-queue-with-one-command-that-reports-each-decision-once.md`
- instruction: `internal/delivery/park_class.go`
- instruction: `internal/delivery/question.go`
- creates: `internal/delivery/wait.go`
- creates: `internal/delivery/wait_test.go`

## Consumers

- The comparison of a Delivery Queue with the last reported state and the `DecisionLine` type — consumers: `./internal/delivery`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/delivery > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestDiffQueueWaitReportsEachDecisionEventOnce TestDiffQueueWaitIgnoresProgressStageChangesAndCapacityWaits; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Goals (first), User Stories 1 and 2, Core Feature 1, Core Feature 2.
- `_techspec.md` → System Architecture 1, Interfaces (`DiffQueueWait`, `DecisionLine`), Data Models (Queue Wait state file), API Contract 1, Testing Approach (Queue Wait), Build Order 1a, Risks & Considerations (Undone changes), Decisions.
- `references/run4-wait-draft.go.txt` and `references/run4-wait_test-draft.go.txt` → the comparison and its two table tests that the fourth Delivery attempt wrote before it parked; both tests passed. The Task may start from that draft, adapting it to the TechSpec's Interfaces and to Requirement 3, which asks a Pending Question case the draft's tests do not hold on its own. The `.txt` suffix keeps the draft out of the Go build.
- ADR-0491, ADR-0384.

## Result

Skills loaded: implement-task, coding-guidelines, golang-structs-interfaces, golang-testing, testing-boss, evidence-gate, tech-writer.

- Added the specified comparison types and pure `DiffQueueWait`, using `ClassifyPark` and `PendingQuestionFor`. It builds a fresh snapshot and performs no store, file or event-stream I/O. No Governed Path changed.
- Acceptance criterion 1: `TestDiffQueueWaitReportsEachDecisionEventOnce` independently covers park, merge, Decision Needed Line and Pending Question, asserting no repeated event against the returned snapshot. Additional rows cover unordered cursors and a new Run with a lower cursor, ignoring another item and the previous Run.
- Acceptance criterion 2: `TestDiffQueueWaitIgnoresProgressStageChangesAndCapacityWaits` covers running, reviewing and queued states with empty, Run-slot and Machine Verification Capacity wait blockers; all yield no events.
- Focused whole-package check after the final implementation edit: `GOCACHE=/tmp/roundfix-task01-go-cache go test ./internal/delivery` — exit 0, `ok roundfix/internal/delivery 12.695s`. The initial default-cache attempt could not build because `/home/dev/.cache/go-build` is read-only; the writable temporary cache resolved that environment restriction.
- Initial state: comparison source and test files were absent; only the assigned Task file had a pre-existing tracked change. Preserved its Daemon-owned status. Declared Verification is left to the Daemon.

## Carry-forward provenance

- Source Run: `run_20261211T110349Z_9765b597d793aefc`
- Source commit: `b805458b8f3de8a98d76b1bdc43a0377913f8f89`
