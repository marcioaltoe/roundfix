---
spec: 0426-a-run-agent-never-sends-a-cross-project-message
prd: _prd.md
created: 2026-12-05
---

# A Run Agent never sends a cross-project message — Technical Spec

## Executive Summary

One rule sentence, held in one exported constant of `internal/agent`, joins the Task, QA, batch and review prompts. One reader in `internal/spec` returns the `Decision needed:` lines of a Task's `## Result`. `settleTask` adds them to its event, and `deliveryRunLines` prints them. The skills and the Baseline clause get the same rule in prose. The trade-off is that the rule is advice, not a guard: an Agent that ignores it can still send a message, and only the ai-memory server or the operator's hooks, outside Roundfix, could refuse one (ADR-0458).

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call. Source: `docs/agents/cli.md`.
- Active ADR obligations: applicable — ADR-0458 is written by this Spec; ADR-0396 applies unchanged; ADR-0330, ADR-0383 and ADR-0390 do not apply; ADR Alternatives relates each. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected paths authorized by the maintainer's decision of 2026-12-05. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0426-a-run-agent-never-sends-a-cross-project-message/_authorization.md`; bounded files: `.agents/skills/implement-task/SKILL.md`, `.agents/skills/qa-gate/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/deliver.md`, `docs/agents/agent-instructions.md`, `docs/agents/setup-context.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/agent-instructions.md`, `internal/baseline/assets/modules/core.json`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `skills/implement-task/SKILL.md`, `skills/qa-gate/SKILL.md`, `skills/roundfix/SKILL.md`.

## System Architecture

- Run Message Rule (`internal/agent/spec_prompt.go`, new exported constant `RunMessageRule`). One sentence: inside a Run the Agent sends no cross-project message, whether a decision request, a finding or a Spec event, through ai-memory or any other channel, and records a decision the Task needs on a line `Decision needed: <question>` in the Task's `## Result`, or, in the QA gate, in its report. `taskExecutionInvariants` and `qaGateContract` include it, `BuildPrompt` in `internal/agent/agent.go` appends it, and `buildReviewPrompt` in `internal/cli/review.go` appends it.
- Decision Needed reader (`internal/spec`, new `DecisionsNeeded(content string) []string`). It returns the trimmed text after `Decision needed:` of each line of the `## Result` section that starts with that label, optionally after a list marker, in order, skipping empty questions.
- Settlement journal (`internal/daemon/task_engine.go`, `settleTask`). It reads the Task file, and when `DecisionsNeeded` returns questions it adds `decisions_needed` to the payload and writes `Task <id> needs a decision: <question>` to the progress, one line per question. Without questions, the payload and summary stay unchanged.
- Status line (`internal/cli/deliver_run_line.go`). For each running or parked item, the latest implement Run on the item's branch is read for `daemon.task` events with phase `settled`, and each journaled question prints `Decision needed: <slug> <task>: <question>`.
- Skills and Baseline text. `skills/implement-task/SKILL.md` section 7 and the Daemon-assigned paragraph of `skills/qa-gate/SKILL.md` carry the rule, mirrored to `.agents/skills`. `internal/baseline/assets/modules/core.json` rewords `clause.core.message-the-owning-project`, and the regeneration follows.

## Implementation Design

### Interfaces

```go
// internal/agent
const RunMessageRule = "..."

// internal/spec
func DecisionsNeeded(content string) []string
```

### Data Models

The `daemon.task` settlement payload gains the optional key `decisions_needed`, a list of strings, present only when the Task's `## Result` holds at least one question.

### API Contracts

1. API Contract 1, `roundfix deliver status`: after the Run lines, one line `Decision needed: <slug> <task>: <question>` per question journaled by the latest implement Run of each running or parked item, in event order. No other line changes.

### Surface Transcripts

None. The new status line appears only while a live Delivery Queue item has journaled a question, which no prototype run can produce before the Daemon journals it; API Contract 1 fixes the line, and Build Order 1's test asserts it byte for byte.

## Coverage Map

- Goal 1, Core Feature 1, Success Metric 1 → Run Message Rule.
- Goal 2, Core Feature 2, Success Metric 2 → Decision Needed reader and Settlement journal.
- Goal 2, Core Feature 3, Success Metric 3 → Status line.
- Goal 3, Core Feature 4, Core Feature 5, Success Metric 4 → Skills and Baseline text.
- Success Metric 5 → Run Message Rule and Status line.

Deviations from the PRD: None.

## Absence Evidence

1. `RunMessageRule` — command: `grep -rniE "cross-project|memory_message|ai-memory" internal/agent/spec_prompt.go internal/agent/agent.go internal/cli/review.go`; result: no hit; no prompt mentions messages.
2. `DecisionsNeeded` — command: `grep -rn "Decision needed" internal skills`; result: no hit.

## ADR Alternatives

- ADR-0458: written by this Spec; the design takes its decision and none of its rejected options.
- ADR-0330: not applicable — it governs where a session outside a Run sends messages and handoffs, which this Spec leaves unchanged.
- ADR-0383: not applicable — it governs whether a message expects a reply, which this Spec leaves unchanged.
- ADR-0390: not applicable — it governs how a receiving project orders and answers messages, which this Spec leaves unchanged.
- ADR-0396: applied unchanged; a Daemon-assigned turn already sent no completion notice, and this Spec widens the same exemption to every message.

## Integration Points

Every harness receives the rule through its prompt; adopters receive the clause at their next `roundfix baseline update` and the skill text at their next skill sync.

## Testing Approach

`internal/agent` asserts that the Task, QA and batch prompts contain `RunMessageRule` once, and `internal/cli` asserts the same of the review prompt. `internal/spec` tests `DecisionsNeeded` over a `## Result` with two questions, a list marker, an empty question and a label outside `## Result`. `internal/daemon` asserts the settlement payload and the progress lines with and without questions. `internal/cli` asserts the status lines for a running and a parked item, and none for an item without questions. `internal/baseline` asserts the regenerated `agent-instructions.md` holds the exemption once, and `skills` asserts each skill holds the rule once.

## Build Order

1. Run Message Rule in every prompt, the Decision Needed reader, the settlement journal and the status line, with their tests and the `deliver` guide.
2. The skills and the Baseline clause, with the regeneration and their tests (depends on: 1).
3. Final QA gate (depends on: 2).

## Risks & Considerations

- Review prompt goldens change by one sentence; their tests update in Build Order 1.
- A `Decision needed:` line written before this release is still journaled once the release is installed, since the reader reads the Task file at settlement.

## Glossary

- adds: **Decision Needed Line** — a line `Decision needed: <question>` in a Task's `## Result`, where a Run Agent records a decision its Task needs instead of sending a Cross-project Message; the Daemon journals it at settlement and `roundfix deliver status` prints it (ADR-0458).

## Decisions

- Delegated Decision of 2026-12-05: Does a `Decision needed:` line stop the Task or the Run?
