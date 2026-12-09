---
status: accepted
knowledge: true
created_at: 2026-12-09T19:30:00Z
updated_at: 2026-12-09T19:30:00Z
deprecated_at: null
superseded_by: null
---

# A returned Task is recorded by a Return Commit that Task Carry-Forward carries

ADR-0482 records the last integrated implementation Task as `failed` when the
Integrated Repository Verification fails before the QA gate. That Task has
already settled: its settlement commit is on the Run Branch and its task file
records `completed` in that commit. Task Carry-Forward proves a Task from its
passing Verification verdict, its `settled completed` event and that one
commit. A status the Daemon rewrote only in the Run Worktree is therefore lost:
the Delivery Retry carries the Task as completed, attempts only the QA gate and
meets the same failing tree. A second commit that carried the `Roundfix-Task`
trailer would break the proof of exactly one settlement commit and refuse the
whole set.

## Decision

The Daemon records the return in a Return Commit on the Run Branch. The commit
changes one file, the returned Task's file, from `completed` to `failed`. Its
message carries `Roundfix-Spec`, `Roundfix-Returned-Task`,
`Roundfix-Returned-Command` and `Roundfix-Returned-Diagnostics`, and no
`Roundfix-Task` trailer, so it is never a settlement commit.

Task Carry-Forward carries a Return Commit in the order the Run Branch holds
it, whenever the returned Task's settlement commit is carried in the same set
or the Task is already completed on the checkout the carry writes to. The
Task's settlement commit keeps its proofs and is still carried, so the next Run
starts from the integrated work of every Task with the returned Task recorded
`failed`. A Return Commit that changes any other path, or whose task file does
not record `failed`, refuses the set. The first turn of a Task whose newest
commit of its own on the branch is a Return Commit names the failed command and
the diagnostics file from those trailers.

The last integrated Task is the Task of the newest settlement commit of the
Spec reachable from the Run Branch tip, which is deterministic because the Run
Branch is linear. When no such commit exists, no Task is returned and the QA
gate refuses on the failing fact as it did before ADR-0482.

## Consequences

The carry at a Delivery Retry, and the carries Spec 0441 adds at a stop, at a
hold and before a Run, hand on a returned Task as work to attempt, because they
share the one carry rule. The Daemon stays the only writer of a Task's status:
the carry transports the Daemon's commit and writes no status itself. A binary
older than this decision ignores a Return Commit and carries the Task as
completed, which is the behaviour before ADR-0482. The diagnostics path is
local to the machine that ran the Run and lasts as long as that Run's
artifacts.

## Alternatives

- Rewrite the status only in the Run Worktree, as a failed Task leaves its
  changes: rejected, because the carry reads the committed blob and the next
  Run would skip the Task.
- Have the carry read the later `settled failed` event and drop the Task with
  every Task after it: rejected, because the Agent would redo integrated work,
  and the Run journal is local to one machine while the branch is not.
- Give the Return Commit the `Roundfix-Task` trailer: rejected, because the
  one-settlement-commit proof would refuse the whole set.
- Let the carry write the status on the checkout: rejected, because ADR-0057
  keeps Task status with the Daemon.
