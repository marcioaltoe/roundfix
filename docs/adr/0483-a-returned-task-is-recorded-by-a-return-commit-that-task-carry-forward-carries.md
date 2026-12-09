---
status: accepted
knowledge: true
created_at: 2026-12-09T19:30:00Z
updated_at: 2026-12-09T19:50:00Z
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
it, when the returned Task's settlement commit is carried in the same set, or
when the Task is completed on the checkout the carry writes to and holds there
the settlement the commit returned. The Task's settlement commit keeps its
proofs and is still carried, so the next Run starts from the integrated work of
every Task with the returned Task recorded `failed`. A Return Commit to carry
that changes any other path, or whose task file does not record `failed`,
refuses the set. The first turn of a Task whose newest commit of its own on the
branch is a Return Commit names the failed command and the diagnostics file
from those trailers.

A carry repeats over a returned Task and refuses nothing for it. The
provenance a carried Task's file records, the Run and the settlement commit,
says which settlement the checkout holds, and the carry reads it three times:

- A Task whose file on the checkout records `failed` with the provenance of
  the Run and the settlement commit under inspection is already held. It is
  nothing to carry, as ADR-0170 reasons for a completed Task: the Daemon wrote
  its status and an earlier carry brought it. It is not staged, proved or
  refused, and the queue's skip of a Run counts it with the Tasks completed on
  the item.
- A returned Task that a later Run settled again is staged, proved and carried
  as any settled Task, and the carry replaces its provenance with the later Run
  and commit. A Task file records one settlement, the newest.
- A Return Commit returns one settlement: the Run's own settlement commit of
  the Task or, when the Run settled none, the one the Task file's provenance
  names at the Return Commit's parent. A Return Commit whose settlement is
  neither in the set nor the one the completed Task holds on the checkout is
  nothing to carry: its return already arrived, or a later settlement replaced
  the one it returned.

The last integrated Task is the Task of the newest settlement commit of the
Spec reachable from the Run Branch tip, which is deterministic because the Run
Branch is linear. When no such commit exists, no Task is returned and the QA
gate refuses on the failing fact as it did before ADR-0482.

## Consequences

The carry at a Delivery Retry, and the carries Spec 0441 adds at a stop, at a
hold and before a Run, hand on a returned Task as work to attempt, because they
share the one carry rule, and each may run again over the same Run: the second
Delivery Retry, and every owner start, meet the returned Task already held and
carry nothing. Without the repeat rule the second carry would find the Task's
own file moved by the Return Commit and refuse the whole set, and the carry of
the later Run would stop on the provenance the file already records. The rule
stands beside the skip of a completed Task that ADR-0170 decided, and changes
none of it. A Run that attempted only the QA gate settles no Task completed,
and the queue carry passed over such a Run before it read a commit. It now
reads that Run's commits while its Run Worktree is present, so the Return
Commit such a Run wrote reaches the Item Branch. The Daemon stays the only
writer of a Task's status:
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
- Remove the provenance when a Task is returned, so the later carry finds
  none: rejected, because the provenance is what tells a repeated carry that
  the checkout already holds the returned Task.
- Carry a Return Commit onto any completed Task, as this decision first read:
  rejected, because a carry that repeats over the earlier Run would return
  again the Task a later Run settled.
