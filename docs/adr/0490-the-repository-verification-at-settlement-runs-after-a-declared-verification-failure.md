---
status: accepted
knowledge: true
created_at: 2026-12-10T09:30:00Z
updated_at: 2026-12-10T09:30:00Z
deprecated_at: null
superseded_by: null
---

# The repository Verification at settlement runs after a declared Verification failure

ADR-0159 keeps a Task's Verification at its first failure unless the Task is
declared independent: ADR-0159: "A Task without the declaration keeps the existing first-failure behavior."
ADR-0342 appends the repository Verification as the attempt's last command, so
a declared failure also skips it. On 2026-12-10 task_02 of Spec 0438 failed a
declared line on attempt 1; the one repair turn of ADR-0038 fixed it, and
attempt 2 then found two defects of form in the repository Verification
(`make verify-changed`) with no repair left. The Task failed and the next
Delivery Retry started a new Run for a few lines of form.

## Decision

On every attempt, when a declared Verification command fails for a Task that
is not declared independent, the Daemon skips the remaining declared commands
as before, and still runs the repository Verification at settlement. The one
repair turn receives every failure of the attempt, each with its origin,
declared Verification or repository Verification, and its diagnostic artifact.
A temporary failure still ends the attempt at once. `verification: independent`
keeps its meaning, the repair stays one (ADR-0038), and a failure of the
repository Verification itself still ends the attempt. This decision amends
ADR-0159 for the repository Verification only.

The change was decided by the Praetor on 2026-12-10 06:15 and 06:24 BRT
(ai-memory `01a25f39`, `01a25f3f`) under the maintainer's rules of 2026-11-25
and 2026-11-30 that an ADR blocking a plan before delivery is amended in the
Spec itself.

## Considered Options

- The Task Agent runs the repository Verification before handback: rejected
  because ADR-0470 and ADR-0480 keep the Daemon as the only full gate, and the
  `implement-task` skill forbids the Agent to run it.
- A second repair turn when only the repository Verification failed: rejected
  because ADR-0038 keeps one repair to bound resource use.
- Run every declared command past a failure: rejected because a later declared
  command can depend on setup an earlier one does, which is why ADR-0159 exists;
  the repository Verification is not authored by the Task and depends on none
  of its lines.

## Consequences

An attempt whose declared line fails also spends the repository Verification's
time: about 6 minutes for `make verify-changed` on the droplet on 2026-12-10,
against a new Run of about 35 minutes for the Task it saves. The repair turn
can fix a defect of form together with the declared failure.
