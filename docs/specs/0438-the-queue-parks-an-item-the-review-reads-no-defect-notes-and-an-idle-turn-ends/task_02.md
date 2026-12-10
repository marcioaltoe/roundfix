---
task: task_02
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
status: pending
type: backend
complexity: high
---

# Task 02: An idle Agent turn ends as runtime infrastructure, and the QA Report's decision lines reach the status view

## Overview

A Task, Verification Feedback or QA turn that receives no line from its ACP Runtime for thirty minutes ends as an Idle Turn. The Daemon recovers it like a Provider System Error: the next Fallback Selection takes the work, or the Task settles failed as runtime infrastructure and the Delivery Queue parks the item with an uncounted retry. The QA Task's settlement also journals the `Decision needed:` lines of the newest QA Report, and `roundfix deliver status` prints the decision lines of every item between its Run and its merge.

## Requirements

1. MUST answer the adopted Backlog Entry `references/2026-12-08-a-run-agent-turn-has-no-idle-timeout-and-qa-decision-lines-are-not-read.md` of 2026-12-08.
2. MUST implement API Contract 7 of the TechSpec in `RunPrompt`: `ExecuteRequest` gains `IdleLimit`; with a limit above zero a timer from the runner's cancellation clock restarts at the prompt's start and on every line of acpx standard output, and when it fires the prompt is cancelled as a cancelled context cancels it, the output read so far is kept, status `idle` is published, and `*IdleTurnError` is returned. `DescribeIdleTurn` reports it and returns false for a stop or a cancelled context (invariant 5).
3. MUST implement API Contract 8: the Agent Session owner sets `IdleLimit` to thirty minutes on task and qa turns, the Verification Feedback turn included, and to zero for every other scope (invariant 6); it recovers an Idle Turn as it recovers a Provider System Error, with event phase `idle_turn`, `limit`, `recovery` and `retry_spent: false`, the QA verdict reset and the `## Agent runtime fallback` line `- idle_turn: <selection>: idle for 30m0s`; an exhausted recovery fails the Task with `runtime infrastructure: <scope> was idle for 30m0s`.
4. MUST make the delivery workflow read an exhausted `idle_turn` event as `RuntimeInfrastructure` `<scope> was idle for 30m0s`, so the item parks `runtime-infrastructure: <scope> was idle for 30m0s`, whose retry is not counted.
5. MUST implement API Contract 9: `spec.QAReportDecisionsNeeded` reads the `Decision needed:` lines of a QA Report outside its leading frontmatter and outside fenced blocks; the QA Task's settlement appends them after the Task file's own to `decisions_needed` and to the progress lines (invariant 7); `deliveryDecisionLines` reads every item whose stage is neither `queued` nor `merged`.
6. MUST add the tests `TestACPXPromptEndsAnIdleTurn` and `TestACPXPromptWithoutAnIdleLimitStartsNoTimer` (`internal/agent`), `TestIdleTurnFallsBackToTheNextSelection`, `TestIdleTurnWithoutAFallbackSettlesRuntimeInfrastructure`, `TestQAIdleTurnResetsTheUnfinishedVerdict` and `TestQASettlementJournalsTheQAReportDecisionLines` (`internal/daemon`), `TestQAReportDecisionsNeeded` (`internal/spec`), and `TestDeliverWorkflowReadsAnExhaustedIdleTurnAsRuntimeInfrastructure` and `TestDeliverStatusPrintsQADecisionLinesWhileReviewing` (`internal/cli`), covering Success Metrics 5 and 6 with an injected clock and a fake acpx that sends one line and then nothing.
7. MUST add **Idle Turn** to `CONTEXT.md` and revise **Decision Needed Line** to name the QA Report, through domain-modeling, citing ADR-0473.
8. MUST NOT add a configuration key, an idle limit for a pre-PR review, a sealed prompt or a Baseline analysis, or change the Roundfix skill or the user guide; Task 03 documents this Task's behavior.
9. MUST NOT change a Governed Path.
10. MUST hold the two form rules that `make verify-changed` enforces: every new test function begins with `t.Parallel()`, or with a `// Sequential: <reason>` comment when it cannot run in parallel; and the **Idle Turn** entry of `CONTEXT.md` ends with exactly one `_Avoid_:` line written as a plain comma-separated list. Run `go test -count=1 -tags docscontract -run '^(TestGlossaryAvoidLinesArePlainLists|TestEveryTestInAParallelTestPackageRunsInParallel)$' ./internal/docscontract ./internal/testfixture` after the last edit, before handback.

## Subtasks

- [ ] Write the tests and see them fail.
- [ ] Add the idle timer and `IdleTurnError` to the Agent runner.
- [ ] Recover an Idle Turn in the Agent Session owner and map it in the delivery workflow.
- [ ] Journal the QA Report's decision lines and widen the status reader.
- [ ] Update `CONTEXT.md`.

## Acceptance Criteria

- [ ] A fake runtime that goes silent ends the turn after the injected limit with an Idle Turn error, and a cancelled context still ends it as a stop.
- [ ] An Idle Turn falls back to the next selection when there is one; without one the Task settles failed as runtime infrastructure and the delivery workflow reports `<scope> was idle for 30m0s`.
- [ ] A QA Report's decision line, outside frontmatter and fences, appears in the settlement event and in `roundfix deliver status` for an item at `reviewing`.
- [ ] `CONTEXT.md` defines **Idle Turn** and names the QA Report under **Decision Needed Line**.

## Context

- instruction: `docs/adr/0473-an-agent-turn-with-no-event-for-thirty-minutes-ends-as-an-idle-turn-and-the-daemon-reads-decision-lines-of-the-qa-report.md`
- instruction: `docs/adr/0458-a-run-agent-sends-no-cross-project-message-and-records-the-decision-it-needs.md`
- instruction: `docs/adr/0274-a-turn-that-did-not-finish-is-not-accepted.md`
- instruction: `docs/agents/domain.md`
- interface: `internal/agent/agent.go`
- interface: `internal/agent/acpx_runner.go`
- creates: `internal/agent/idle_turn.go`
- creates: `internal/agent/idle_turn_test.go`
- interface: `internal/daemon/agent_session_owner.go`
- creates: `internal/daemon/idle_turn_recovery_test.go`
- interface: `internal/daemon/task_engine.go`
- interface: `internal/daemon/decisions_needed_test.go`
- interface: `internal/spec/decisions_needed.go`
- interface: `internal/spec/decisions_needed_test.go`
- interface: `internal/cli/deliver_workflow.go`
- creates: `internal/cli/deliver_idle_turn_test.go`
- interface: `internal/cli/deliver_decision_lines.go`
- interface: `internal/cli/deliver_decision_lines_test.go`
- interface: `CONTEXT.md`

## Consumers

- The Agent runner's prompt result and errors — consumers: `./internal/agent`, `./internal/daemon`
- The Daemon's settlement events and Task failure reasons — consumers: `./internal/daemon`, `./internal/cli`
- The Decision Needed Line reader — consumers: `./internal/spec`, `./internal/daemon`
- The output of `roundfix deliver status` and the delivery workflow's Run result — consumers: `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/agent > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestACPXPromptEndsAnIdleTurn TestACPXPromptWithoutAnIdleLimitStartsNoTimer; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/daemon > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestIdleTurnFallsBackToTheNextSelection TestIdleTurnWithoutAFallbackSettlesRuntimeInfrastructure TestQAIdleTurnResetsTheUnfinishedVerdict TestQASettlementJournalsTheQAReportDecisionLines; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/spec > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; grep -q -- "--- PASS: TestQAReportDecisionsNeeded " "$f"` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestDeliverWorkflowReadsAnExhaustedIdleTurnAsRuntimeInfrastructure TestDeliverStatusPrintsQADecisionLinesWhileReviewing; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -F -- '**Idle Turn**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Idle Turn\*\*(:| —( |$))' && grep -F -- '**Decision Needed Line**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Decision Needed Line\*\*(:| —( |$))' && grep -A1 -E '^[*][*]Decision.Needed.Line[*][*]:' CONTEXT.md | grep -q 'QA Report' && out="$(go test -count=1 -tags docscontract -v -run '^(TestGlossaryAvoidLinesArePlainLists|TestEveryTestInAParallelTestPackageRunsInParallel)$' ./internal/docscontract ./internal/testfixture 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestGlossaryAvoidLinesArePlainLists " && printf '%s\n' "$out" | grep -q -- "--- PASS: TestEveryTestInAParallelTestPackageRunsInParallel "` — expected: exit 0; the glossary entries exist, the Avoid lines are plain lists and every new test declares Parallel or Sequential.

## References

- `_prd.md` → Goals (third and fourth), Core Features 7 and 8, Success Metrics 5 and 6.
- `_techspec.md` → API Contracts 7, 8 and 9, Interfaces (`IdleTurnError`, `DescribeIdleTurn`, `QAReportDecisionsNeeded`), Data Models (Daemon event), invariants 5, 6 and 7, Testing Approach, Build Order 2.
- `references/2026-12-08-a-run-agent-turn-has-no-idle-timeout-and-qa-decision-lines-are-not-read.md`.
- ADR-0473, ADR-0458, ADR-0274, ADR-0245, ADR-0335.
