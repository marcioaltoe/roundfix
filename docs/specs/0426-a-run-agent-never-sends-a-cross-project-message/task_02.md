---
task: task_02
spec: 0426-a-run-agent-never-sends-a-cross-project-message
status: completed
type: backend
complexity: medium
---

# Task 02: The Daemon journals a Decision Needed Line and deliver status prints it

## Overview

This Task delivers the Decision Needed reader, the settlement journal and the status line of `_techspec.md` → Build Order 1, with API Contract 1. A Run Agent that needs a decision writes it on a Decision Needed Line, and the Supervisor reads it in `roundfix deliver status`. It is shaped by Delegated Decision of 2026-12-05: Does a `Decision needed:` line stop the Task or the Run?

## Requirements

1. MUST add `DecisionsNeeded(content string) []string` to `internal/spec`, in the new file `internal/spec/decisions_needed.go`: it returns, in order, the trimmed text after `Decision needed:` of each line of the Task file's `## Result` section that starts with that label, optionally after a `-`, `*` or `+` list marker and spaces, skipping a label with no text after it and every line outside `## Result`.
2. MUST add `internal/spec/decisions_needed_test.go` with `TestDecisionsNeededReadsOnlyTheResultSection`, calling `t.Parallel()` first, over a Task file whose `## Result` holds two questions, one behind a list marker, and an empty label, and whose `## Requirements` holds a third labeled line: the reader returns exactly the two questions in order.
3. MUST make `settleTask` in `internal/daemon/task_engine.go` read the Task file and, when `DecisionsNeeded` returns questions, add them to the `daemon.task` settlement payload under `decisions_needed` and write one progress line `Task <id> needs a decision: <question>` per question. The settlement status does not change. Without questions, the payload and the summary stay byte-identical to today's.
4. MUST add `TestSettlementJournalsEachDecisionNeeded` to a new file `internal/daemon/decisions_needed_test.go`, calling `t.Parallel()` first: a Task whose `## Result` holds two questions settles `completed` with both in the payload, in order, and both progress lines; a Task without them settles with a payload that has no `decisions_needed` key.
5. MUST make `roundfix deliver status` print, after the `Run:` lines, one line `Decision needed: <slug> <task>: <question>` per question journaled by the most recently started implement Run on the branch of each item at stage `running` or `parked`, in event order, as `_techspec.md` → API Contract 1 states, in the new file `internal/cli/deliver_decision_lines.go`. No other status line changes.
6. MUST add `TestDeliverStatusPrintsEachDecisionNeeded` to a new file `internal/cli/deliver_decision_lines_test.go`, calling `t.Parallel()` first: a running item and a parked item whose Runs journaled one question each print both lines byte for byte, and an item whose Run journaled none prints no `Decision needed:` line.
7. MUST document the line in `docs/user-guide/commands/deliver.md`, next to the `Run:` lines, in one paragraph naming the Decision Needed Line and saying that the Supervisor brings the question to whoever decides it. MUST NOT change any skill file. Then MUST run `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, never editing its records by hand.

## Subtasks

- [ ] Add the reader and its test.
- [ ] Journal the questions at settlement, with its test.
- [ ] Print them in deliver status, with its test.
- [ ] Document the line in the guide and record the skill coverage.

## Acceptance Criteria

- [ ] A Task that writes two Decision Needed Lines settles as before, with both questions journaled and printed in its progress.
- [ ] `roundfix deliver status` prints each journaled question of a running or parked item, and nothing new otherwise.
- [ ] The guide documents the line, and the skill coverage and behavior surface records are current.

## Context

- instruction: `docs/adr/0458-a-run-agent-sends-no-cross-project-message-and-records-the-decision-it-needs.md`
- instruction: `internal/cli/deliver_run_line.go`
- instruction: `internal/cli/deliver_status_recovery_lines_test.go`
- interface: `internal/daemon/task_engine.go`
- interface: `internal/cli/deliver.go`
- creates: `internal/spec/decisions_needed.go`
- creates: `internal/spec/decisions_needed_test.go`
- creates: `internal/daemon/decisions_needed_test.go`
- creates: `internal/cli/deliver_decision_lines.go`
- creates: `internal/cli/deliver_decision_lines_test.go`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`

## Consumers

- the `daemon.task` settlement payload — consumers: `./internal/daemon`, `./internal/cli`
- the `roundfix deliver status` output — consumers: `./internal/cli`

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^TestDecisionsNeededReadsOnlyTheResultSection$' ./internal/spec 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- '--- PASS: TestDecisionsNeededReadsOnlyTheResultSection ' || { echo 'missing PASS: TestDecisionsNeededReadsOnlyTheResultSection' >&2; exit 1; }; out="$(go test -count=1 -timeout 20m -v -run '^TestSettlementJournalsEachDecisionNeeded$' ./internal/daemon 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- '--- PASS: TestSettlementJournalsEachDecisionNeeded ' || { echo 'missing PASS: TestSettlementJournalsEachDecisionNeeded' >&2; exit 1; }; out="$(go test -count=1 -timeout 20m -v -run '^TestDeliverStatusPrintsEachDecisionNeeded$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- '--- PASS: TestDeliverStatusPrintsEachDecisionNeeded ' || { echo 'missing PASS: TestDeliverStatusPrintsEachDecisionNeeded' >&2; exit 1; }; go test -count=1 -timeout 20m ./internal/spec ./internal/daemon && go test -count=1 -timeout 30m ./internal/cli` — expected: exit 0; the three tests pass by name and the packages that read the payload pass.
- `tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF 'Decision needed:' && go test -count=1 -timeout 20m -tags docscontract ./internal/docscontract` — expected: exit 0; the guide documents the line, and the skill coverage and behavior surface records pass.

## References

- `_prd.md` → Goals; Core Feature 2; Core Feature 3; Success Metric 2; Success Metric 3; Success Metric 5; Non-Goals / Out of Scope; Decisions
- `_techspec.md` → System Architecture; Interfaces; Data Models; API Contract 1; Coverage Map; Testing Approach; Build Order 1
- ADR-0458

## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-error-handling, golang-testing, testing-boss, tech-writer, evidence-gate, agentic-cli-design, golang-structs-interfaces, systematic-debugging.

- Added `spec.DecisionsNeeded`: reads non-empty questions only inside `## Result`, preserves their order, trims whitespace, and accepts `-`, `*`, and `+` markers. Initial focused reader check failed with `undefined: DecisionsNeeded` before implementation.
- Settlement records both questions under the optional `decisions_needed` key and prints one progress line per question without changing the requested status. `TestSettlementJournalsEachDecisionNeeded` checks the completed file status, question order, exact progress text, unchanged summary, and byte-identical ordinary payload with no new key or progress.
- Status prints decision lines after all Run lines, for running and parked items, from the latest implement Run matching their Spec and Item Branch. The read explicitly uses `StatesAll`: the focused parked-item test exposed that the store's zero-value filter excludes terminal Runs. `TestDeliverStatusPrintsEachDecisionNeeded` checks exact command output lines, their placement, a terminal parked Run, stale Run pointers, older questions, other branches, non-settlement events, no questions in the latest Run, and ordering across settlement events and questions.
- Focused check: `go test -count=1 ./internal/spec ./internal/daemon ./internal/cli -run 'Test(DecisionsNeeded|SettlementJournals|DeliverStatusPrintsEachDecision|DeliverStatusReproducesSurfaceTranscript|DeliveryRunLinesSelects)'` — exit 0 for all three packages after the final test edit. Existing status transcripts remain unchanged. The configured Go build cache required an escalated retry after sandbox access was denied.
- Documented the Decision Needed Line beside the Run lines, including the Supervisor's responsibility to bring the question to whoever decides it and the unchanged settlement behavior.
- Required sanctioned recorder: `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` — exit 0; refreshed `docs/references/behavior-surfaces.json`. The existing skill coverage map remains current without an edit, and no skill file changed.
- `git diff --check` — exit 0. The Task's pre-existing `status: in_progress` remains untouched. Declared Verification and terminal settlement remain with the Daemon; no commit, push, pull request, Task Graph edit, or other Task edit was performed.
