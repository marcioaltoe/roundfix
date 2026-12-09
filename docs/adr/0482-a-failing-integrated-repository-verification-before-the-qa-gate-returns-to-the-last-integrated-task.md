---
status: accepted
knowledge: true
created_at: 2026-12-09T18:30:00Z
updated_at: 2026-12-09T18:30:00Z
deprecated_at: null
superseded_by: null
---

# A failing Integrated Repository Verification before the QA gate returns to the last integrated Task

In a Task Graph with a QA gate, the Daemon runs the repository Verification on
the integrated tree as a fact of the gate's mechanical stage (ADR-0096), and
ADR-0342 leaves the integrated tree of such a graph to that precondition. A
failure is then a refusal of the QA gate: the Daemon writes a QA Report that
holds it, no Agent Session starts, no Task changes, and the Run ends with a
failing QA verdict. A Delivery Retry carries every Task forward and meets the
same tree. Of the 10 QA Reports that could still be read for the Runs that
failed the QA verdict from 02/12 to 09/12/2026, 2 stopped this way before
building their matrix. The Idea of Spec 0440, closed in its recommended
direction under the maintainer's decision of 2026-12-09 (ai-memory
`01a25bbc-3498`), asks that the integrated tree be checked before QA and that a
failure return to a Task.

## Decision

In a Task Graph with a QA gate, the repository Verification of the integrated
tree is the Run's Integrated Repository Verification. The Daemon runs it once in
the Run Worktree, when every implementation Task the gate needs is completed
and integrated, after the hermetic facts of the gate's mechanical stage pass
and before a QA Report is written or a QA Agent Session starts, whenever a
repository Verification is configured. A blocking hermetic fact refuses the
gate as before, and the command does not run in that Run, as it did not before.
A pass is the mechanical stage's repository verification fact for that Run, and
the stage does not run the command again.

A failure never reaches the QA gate. No QA Report is written and no QA Agent
Session starts. The Daemon records the last implementation Task integrated into
the Run Branch as `failed`, with a reason that names the integrated tree, the
command and its diagnostics file, and the Run ends `Unresolved`. The next Run of
the Spec attempts that Task again, and its first turn names the command and the
diagnostics. A tree the Run already recorded as failing the repository
Verification before its first Task's work is not attributed to a Task, and an
Unobserved Verification stays unknown, as ADR-0111 decided. ADR-0483 decides
how the returned Task is recorded and carried.

A graph without a QA gate keeps the Integrated Repository Verification of
ADR-0342 unchanged. No repair turn is added: ADR-0038 keeps one repair for a
Task, in the Agent Session that did the work.

## Consequences

A Run of a gated graph runs the repository Verification on its integrated tree
as many times as before: once, or not at all when a hermetic fact refuses the
gate. A failing integrated tree is counted against the
implementation and returns to an Agent that can change it, so a Delivery Retry
no longer repeats a QA refusal. The Task it returns to is the last one
integrated, which is not always the one whose change broke the tree; its Agent
receives the diagnostics and works on the integrated result of all the others.
The Run that finds the failure still ends Unresolved.

## Alternatives

- One repair turn in the same Run, in a new Agent Session for that Task:
  not taken here, because ADR-0038 returns Verification Feedback "to the same
  Agent Session" and that Session has ended; it waits for a Rule Challenge.
- Find the Task that broke the tree by verifying each integration: rejected,
  because every step costs one repository Verification, 186 to 908 seconds at
  the median in the measured adopters.
- Keep the QA refusal and only name its cause: rejected, because the Delivery
  Retry would still carry every Task forward and refuse again.
