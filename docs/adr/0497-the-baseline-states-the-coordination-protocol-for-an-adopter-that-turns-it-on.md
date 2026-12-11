---
status: proposed
knowledge: false
created_at: 2026-12-11T16:15:00Z
updated_at: 2026-12-11T16:15:00Z
deprecated_at: null
superseded_by: null
---

# The Baseline states the Coordination Protocol for an adopter that turns it on

A user who runs several adopter repositories under one coordinating session
kept the rules of that coordination in personal global instructions: where a
project session sends a message, when, in which literal block, and which
block is the user's express authorization. A session that did not load those
instructions followed none of them, and ADR-0354 kept the destination and the
format of the Spec Event Announcement out of the Baseline for every adopter.

The Baseline states the **Coordination Protocol**, and only for an adopter
that turns it on:

1. The switch is the Baseline decision `coordination.enabled`. It is an
   optional boolean whose default is no, and every built-in profile offers
   it. An adopter that never answered it is never asked and receives no
   guide, no root section and no clause.
2. An adopter that answers yes also answers `coordination.destination`,
   `coordination.user` and `coordination.inbox_watch`. Each is one line and
   ships with no default and no suggested value. The Baseline renders the
   values and names no adopter's coordinating session, user or command.
3. With the switch on, the Baseline renders the guide
   `docs/agents/coordination.md` and a root section that makes it mandatory
   for every session outside a Run. The guide holds the three Coordination
   Blocks in their literal language inside English guidance.
4. With the switch on, the guide is where the repository's instructions
   define the destination and the format of the Spec Event Announcement.
   This changes ADR-0354 for that adopter only. With the switch off,
   ADR-0354 stands unchanged: the user's own instructions define them.
5. The exceptions the protocol makes to two clauses of the core guide are
   new clauses that apply only with the switch on. The existing clauses keep
   their text, so an adopter with the switch off renders the same bytes.
6. Roundfix's code still sends and reads no message, ships no watch command
   and writes no hook. The adopter provides the Inbox Watch and names it.

## Alternatives rejected

- **A Project Config key for the switch and its values.** Rejected: ADR-0118
  keeps a repository constant that changes rendered guidance in the Decision
  Document, where the Setup Manifest records the answer and a Readoption
  carries it, and an older binary refuses an unknown Project Config key.
- **A required decision that every adopter answers.** Rejected: every
  existing adopter would stop at its next update to answer a question about a
  coordinating session it does not have.
- **Hard-coded names of the coordinating session, the user and the watch.**
  Rejected: ADR-0186 keeps Baseline guidance in adopter-neutral words, and
  the values differ between adopters.
- **Blocks translated to English, or block text each adopter supplies.**
  Rejected: the Coordinator's scripts read the literal headers, and only the
  user's name differs between adopters.
- **The Baseline ships the watch command and the stop hook.** Rejected:
  ADR-0444 lets Roundfix write a Harness Permission File only as a list the
  user saw and confirmed, and ADR-0186 lets a clause state only behavior the
  product has.
- **Rewrite the two core clauses in place, with a second text for the
  switch.** Rejected: the English-guidance rule is a required rule whose
  every clause needs a Source Baseline row, and ADR-0454 found that one
  enlarged clause cannot be gated in parts.

## Consequences

- An optional boolean decision may now activate a module, include artifacts,
  require further decisions and gate a clause. Before this decision only an
  optional enum could gate a clause, and an optional decision could only
  bind a rendered value.
- A required decision with no suggested value is named by
  `roundfix baseline update` as an action the adopter takes, and
  `--adopt-suggested` cannot answer it.
- Turning the switch off stops the rendering and drops the three recorded
  values. The guide file and the root section already on disk stay, as the
  files of the Baseline's other switches do; the user guide says so.
- ADR-0354 gains its amendment marks in the change that accepts this
  record, and `CONTEXT.md` gains the terms of the protocol then.
- ADR-0330 stands: the switch states whether the repository has a
  Coordinator, never whether ai-memory is reachable, and a session without
  ai-memory keeps the fallback.
