---
task: task_02
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: completed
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

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestDeliveryDecisionLinesCarryTheRunAndCursorOfEachDecision TestDeliverStatusPrintsEachDecisionNeeded; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done; go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$'` — expected: exit 0.

## References

- `_prd.md` → Goals (first), User Stories 1 and 2, Core Feature 1, Core Feature 2.
- `_techspec.md` → System Architecture 1, Interfaces (`DecisionLine`), Build Order 1b, Decisions.
- ADR-0491.

## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-testing, testing-boss, tech-writer, evidence-gate.

The reader returns structured DecisionLine values with item slug, selected Run ID, journal cursor, Task ID and question. The new TestDeliveryDecisionLinesCarryTheRunAndCursorOfEachDecision checks all five fields across two journal events with two questions each. The renderer preserves the existing status strings; TestDeliverStatusPrintsEachDecisionNeeded retains its expected text and compares rendered reader values.

Focused evidence:
- GOCACHE=/tmp/task02-go-cache go test ./internal/cli -run '^(TestDeliveryDecisionLinesCarryTheRunAndCursorOfEachDecision|TestDeliverStatusPrintsEachDecisionNeeded)$' passed (0.774s), exercising both acceptance criteria.
- GOCACHE=/tmp/task02-go-cache go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage passed; generated bytes were unchanged.
- GOCACHE=/tmp/task02-go-cache go test -tags docscontract ./internal/docscontract passed (108.728s).
- The initial whole CLI package check reached test PASS but its repository guard detected the concurrent Result edit; it did not pass the package gate.
- git diff --check passed.

The default Go cache was read-only; checks use a writable cache under /tmp. An initial compile check caught assertion diagnostic formats incompatible with structured values; those were corrected before the checks above. The guide and surface record remain unchanged. No schema or event-writing production behavior changed. Task status remains Daemon-owned.

### Verification feedback investigation

Additional skills loaded: systematic-debugging, no-workarounds.

Inspected the declared Verification diagnostic and its underlying verbose test output. Both task-specific tests passed; the package failed its repository-boundary guard because .aws and .codex disappeared during execution. Those paths are outside this Task slice; no implementation repair or guard suppression was warranted.

Ran GOCACHE=/tmp/task02-go-cache go test ./internal/cli with no worktree edits during execution; it exited 0. This whole-package check provides fresh reader, renderer and status regression evidence after the feedback. Updated this Result only after the process exited. No declared Verification command was rerun and no implementation changed during this feedback turn.

## Carry-forward provenance

- Source Run: `run_20261211T133424Z_9ee99d01d313fcef`
- Source commit: `ced0d50ebb2b3db0f7d70817ce7acee7df8d0f4e`
