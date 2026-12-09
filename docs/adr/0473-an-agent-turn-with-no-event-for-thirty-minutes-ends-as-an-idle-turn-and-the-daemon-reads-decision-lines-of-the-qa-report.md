---
status: accepted
knowledge: true
created_at: 2026-12-09T15:00:00Z
updated_at: 2026-12-09T15:00:00Z
deprecated_at: null
superseded_by: null
---

# An Agent turn with no event for thirty minutes ends as an Idle Turn, and the Daemon reads the decision lines of the QA report

On 2026-12-08 an Agent turn of a Run that stopped producing events waited until
the Run's two-hour budget ended, and a `Decision needed:` line that a QA gate
wrote in its QA Report never reached `roundfix deliver status`, which reads only
those of a Task's `## Result` (ADR-0458).

## Decision

**Idle Turn.** The Agent runner ends a prompt turn of a Task, Verification
Feedback or QA turn that received no line from the ACP Runtime for thirty
minutes, cancels it as a stop does, and returns an Idle Turn error naming the
limit. The Daemon recovers it like a Provider System Error: the next Fallback
Selection takes the work when there is one, and otherwise the Task settles
failed as runtime infrastructure with the reason `<scope> was idle for 30m0s`.
The Delivery Queue parks the item `runtime-infrastructure: <scope> was idle for
30m0s`, whose retry is not counted. A pre-PR review and a sealed prompt keep
their own deadlines. The limit is fixed; no configuration key sets it.

**QA decision lines.** When the QA Task settles, the Daemon journals the
`Decision needed:` lines of the newest QA Report with those of the Task file,
outside the report's frontmatter and fenced blocks. `roundfix deliver status`
prints the decision lines of every item between its Run and its merge.

## Consequences

A runtime that hangs costs thirty minutes, not the Run. A tool call that runs
silently for more than thirty minutes, such as a very long test suite, ends the
turn. The declared Verification and the repository Verification, which the
Daemon runs outside the turn, are not bounded by it. The limit changes only by
a later decision.

## Alternatives

- A Project Config key for the limit: rejected, because a new key breaks an
  owner on an older binary, and no repository has asked for another value.
- Fifteen minutes: rejected, because a whole `internal/cli` package run and a QA
  suite can stay silent for longer.
- Ending the Run instead of the turn: rejected, because the fallback chain
  already recovers a turn the runtime lost.
