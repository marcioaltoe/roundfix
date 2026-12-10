---
task: task_03
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
status: pending
type: backend
complexity: medium
---

# Task 03: The QA Report's decision lines reach the status view, and the glossary names the Idle Turn

## Overview

The QA Task's settlement journals the `Decision needed:` lines of the newest QA Report, and `roundfix deliver status` prints the decision lines of every item between its Run and its merge. The glossary defines the Idle Turn that Task 02 builds and names the QA Report under the Decision Needed Line.

## Requirements

1. MUST answer the decision-line part of the adopted Backlog Entry `references/2026-12-08-a-run-agent-turn-has-no-idle-timeout-and-qa-decision-lines-are-not-read.md` of 2026-12-08.
2. MUST implement API Contract 9: `spec.QAReportDecisionsNeeded` reads the `Decision needed:` lines of a QA Report outside its leading frontmatter and outside fenced blocks; the QA Task's settlement appends them after the Task file's own to `decisions_needed` and to the progress lines (invariant 7); `deliveryDecisionLines` reads every item whose stage is neither `queued` nor `merged`.
3. MUST add the tests `TestQASettlementJournalsTheQAReportDecisionLines` (`internal/daemon`), `TestQAReportDecisionsNeeded` (`internal/spec`) and `TestDeliverStatusPrintsQADecisionLinesWhileReviewing` (`internal/cli`), covering Success Metric 6.
4. MUST add **Idle Turn** to `CONTEXT.md` and revise **Decision Needed Line** to name the QA Report, through domain-modeling, citing ADR-0473.
5. MUST NOT add a configuration key or change the Roundfix skill or the user guide; Task 04 documents this Task's behavior.
6. MUST NOT change a Governed Path.
7. MUST hold the form rules that `make verify-changed` enforces: every new test function begins with `t.Parallel()`, or with a `// Sequential: <reason>` comment when it cannot run in parallel; and the **Idle Turn** entry of `CONTEXT.md` follows the order of its neighbours: the definition first, then one `_In code_:` line, then exactly one `_Avoid_:` line written as a plain comma-separated list.

## Subtasks

- [ ] Write the tests and see them fail.
- [ ] Journal the QA Report's decision lines and widen the status reader.
- [ ] Update `CONTEXT.md`.

## Acceptance Criteria

- [ ] A QA Report's decision line, outside frontmatter and fences, appears in the settlement event and in `roundfix deliver status` for an item at `reviewing`.
- [ ] `CONTEXT.md` defines **Idle Turn** and names the QA Report under **Decision Needed Line**.

## Context

- instruction: `docs/adr/0473-an-agent-turn-with-no-event-for-thirty-minutes-ends-as-an-idle-turn-and-the-daemon-reads-decision-lines-of-the-qa-report.md`
- instruction: `docs/adr/0458-a-run-agent-sends-no-cross-project-message-and-records-the-decision-it-needs.md`
- instruction: `docs/agents/domain.md`
- interface: `internal/daemon/task_engine.go`
- interface: `internal/daemon/decisions_needed_test.go`
- interface: `internal/spec/decisions_needed.go`
- interface: `internal/spec/decisions_needed_test.go`
- interface: `internal/cli/deliver_decision_lines.go`
- interface: `internal/cli/deliver_decision_lines_test.go`
- interface: `CONTEXT.md`

## Consumers

- The Decision Needed Line reader — consumers: `./internal/spec`, `./internal/daemon`
- The output of `roundfix deliver status` — consumers: `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/daemon > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestQASettlementJournalsTheQAReportDecisionLines; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/spec > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; grep -q -- "--- PASS: TestQAReportDecisionsNeeded " "$f"` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestDeliverStatusPrintsQADecisionLinesWhileReviewing; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -F -- '**Idle Turn**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Idle Turn\*\*(:| —( |$))' && grep -F -- '**Decision Needed Line**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Decision Needed Line\*\*(:| —( |$))' && grep -A1 -E '^[*][*]Decision.Needed.Line[*][*]:' CONTEXT.md | grep -q 'QA Report' && make verify-changed-contracts` — expected: exit 0; the glossary entries exist and every Repository Contract Test that the settlement selects for the changed paths passes.

## References

- `_prd.md` → Goals (fourth), Core Feature 8, Success Metric 6.
- `_techspec.md` → API Contract 9, Interfaces (`QAReportDecisionsNeeded`), invariant 7, Testing Approach, Build Order 2.
- `references/2026-12-08-a-run-agent-turn-has-no-idle-timeout-and-qa-decision-lines-are-not-read.md`.
- ADR-0473, ADR-0458.
