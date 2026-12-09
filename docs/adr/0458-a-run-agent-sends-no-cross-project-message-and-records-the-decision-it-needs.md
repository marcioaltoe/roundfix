---
status: accepted
knowledge: true
amended_by: [ADR-0473]
created_at: 2026-12-05T19:30:00Z
updated_at: 2026-12-09T15:00:00Z
deprecated_at: null
superseded_by: null
---

# A Run Agent sends no cross-project message and records the decision it needs

The Agent of a Daemon-assigned Run sends no Cross-project Message. A decision
its Task needs goes in the Task's `## Result` on a line
`Decision needed: <question>`, which the Daemon journals at settlement and
`roundfix deliver status` prints for the Supervisor.

**Amended by [ADR-0473](0473-an-agent-turn-with-no-event-for-thirty-minutes-ends-as-an-idle-turn-and-the-daemon-reads-decision-lines-of-the-qa-report.md) (2026-12-09).** A QA gate's line `Decision needed: <question>` in its QA Report is journaled at the QA Task's settlement like a Task's, and `roundfix deliver status` prints the decision lines of every item between its Run and its merge. It holds from the version that delivers ADR-0473; until then the text above describes what Roundfix does.

## Context

Between 2026-11-26 and 2026-12-04, Run Agents of Roundfix, Quaestor and
quaestor-legacy sent at least five decision requests through ai-memory to the
coordinating session, on Claude and on Codex (Spec 0426, the sources of
its PRD). The answer always reached the Supervisor's inbox, never the Run,
which kept going without it. Nothing a Run Agent read forbade the message:
the Daemon prompts said nothing, the `implement-task` skill forbade commits and
pushes only, and the Baseline's `clause.core.message-the-owning-project` obliged
a message for every observed defect, while its sibling clauses already exempted
a Daemon-assigned turn from the Update Check and from completion notices
([ADR-0396](0396-a-message-that-asks-to-be-told-when-its-work-is-done-receives-one-completion-notice.md)).
The user-level instruction "every decision goes to the coordinator" reached the
Agent with nothing narrower to override it.

## Decision

**The prompt says it, for every harness.** The Task, QA, batch and review
prompts the Daemon builds carry one rule: inside a Run, send no cross-project
message, whether a decision request, a finding or a Spec event; record a
decision the Task needs on a `Decision needed:` line of `## Result`, and the QA
gate records it in its report. The prompt is the one text every harness
receives, whatever skills or user files it loads.

**The Daemon carries the question.** At settlement the Daemon reads the
`Decision needed:` lines of the Task's `## Result`, adds the questions to the
settlement event and prints them in its progress; `roundfix deliver status`
prints each one for a running or parked item. The Task settles as before: a
line neither fails the Task nor parks the Run.

**The skills and the Baseline agree.** `implement-task` and `qa-gate` carry the
rule in their Daemon-assigned instructions, and
`clause.core.message-the-owning-project` exempts a Daemon-assigned turn: its
observation goes in `## Result`, and the session that follows the Run sends the
message.

## Considered Options

- **Park the Run or fail the Task on a `Decision needed:` line.** Rejected: the
  Daemon cannot tell a blocking question from an informative one, the observed
  questions were answerable after the fact, and every note would cost a retry.
- **Block `memory_message_send` mechanically inside a Run.** Not Roundfix's to
  decide: the ai-memory server and the operator's hooks own the tool, and the
  Run Marker `ROUNDFIX_RUN_ID` already lets them refuse it. The coordinator
  carries the proposal to their owner.
- **Only the skills and the Baseline.** Rejected: an adopter reads them only
  after its next Baseline update and skill sync, and a harness may not load the
  skill; the prompt reaches every Run of the next release.

## Consequences

- A Run's Supervisor learns of a needed decision from `deliver status` and
  brings it to the coordinator itself.
- Adopters receive the reworded clause at their next `roundfix baseline update`;
  no clause is added or removed.
- An Agent that ignores the prompt can still send a message; only the
  mechanical guard outside Roundfix would stop it.
