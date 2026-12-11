---
task: task_02
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: pending
type: backend
complexity: medium
---

# Task 02: The decision reader of `roundfix deliver status` returns each Decision Needed Line with its Run and cursor

## Overview

The Queue Wait compares the Decision Needed Lines of a Delivery Queue with the last ones it reported, so it needs each line as a value, not as printed text: the item, the Run that journaled it, the cursor of its `daemon.task` event, the Task and the question. The decision reader of `roundfix deliver status`, `deliveryDecisionLines`, returns the `DecisionLine` values task_01 adds, and a renderer turns them into the status lines, which stay byte-identical. The slice is verifiable on its own through the reader's tests and the status output.

## Requirements

1. MUST change the decision reader of `roundfix deliver status` to return `[]delivery.DecisionLine`, the type task_01 adds, which a renderer turns into the status lines; the text `roundfix deliver status` prints stays byte-identical.
2. MUST add the test `TestDeliveryDecisionLinesCarryTheRunAndCursorOfEachDecision` in `internal/cli/deliver_decision_lines_test.go`, asserting that each `DecisionLine` the reader returns carries the item's slug, the ID of the Run that journaled it, the cursor of its `daemon.task` event, the Task and the question, in journal order. The existing `TestDeliverStatusPrintsEachDecisionNeeded` keeps passing, its direct calls of `deliveryDecisionLines` comparing the rendered lines with the same expected text. No test is renamed or removed.
3. MUST leave `docs/user-guide/commands/deliver.md` as it is: it describes the decision lines of `roundfix deliver status`, whose text does not change. Run `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, keeping the bytes it writes, so the surface record confirms that no command surface and no guide changed and the existing `TestTheSkillCoverageMapIsCurrent` keeps passing.
4. MUST NOT change the schema of the Run Database, journal an event, or change what `roundfix deliver status` prints. MUST NOT change a Governed Path: when a test or guide that pins the changed text is a Governed Path, the Task MUST NOT edit it; it writes a Decision Needed Line that names the path and hands back.

## Subtasks

- [ ] Make the decision reader of `deliver status` return `[]delivery.DecisionLine` and render its text.
- [ ] Add the reader test, keep the status test passing and confirm the surface record.

## Acceptance Criteria

- [ ] Each `DecisionLine` the reader returns names its item, its Run, its event cursor, its Task and its question, in journal order.
- [ ] `roundfix deliver status` prints the same text as on the Task's base.

## Context

- instruction: `docs/adr/0491-a-supervisor-waits-on-a-delivery-queue-with-one-command-that-reports-each-decision-once.md`
- interface: `internal/cli/deliver_decision_lines.go`
- interface: `internal/cli/deliver_decision_lines_test.go`
- interface: `internal/cli/deliver.go`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The decision lines of `roundfix deliver status` and the `DecisionLine` values its reader returns — consumers: `./internal/cli`
- The surface record — consumers: `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestDeliveryDecisionLinesCarryTheRunAndCursorOfEachDecision TestDeliverStatusPrintsEachDecisionNeeded; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestTheSkillCoverageMapIsCurrent " "$f"` — expected: exit 0.

## References

- `_prd.md` → Goals (first), User Stories 1 and 2, Core Feature 1, Core Feature 2.
- `_techspec.md` → System Architecture 1, Interfaces (`DecisionLine`), Build Order 1b, Decisions.
- ADR-0491.
