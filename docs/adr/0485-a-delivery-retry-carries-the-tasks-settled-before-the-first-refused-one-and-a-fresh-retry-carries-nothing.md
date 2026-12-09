---
status: accepted
knowledge: true
created_at: 2026-12-09T17:45:00Z
updated_at: 2026-12-09T20:15:00Z
deprecated_at: null
superseded_by: null
---

# A Delivery Retry carries the Tasks settled before the first refused one, and a Fresh Retry carries nothing

A Supervisor amends a settled Task's plan because the Run showed the plan was
wrong, and wants exactly that Task to run again. ADR-0170 and ADR-0284 made
Task Carry-Forward refuse every remaining Task of a Run when one of them was
refused, so the Delivery Retry stopped, and the ways out were five Git steps by
hand or a new queue. The reason for the refusal is that a later Task's commit
may be built on the refused Task's code. Neither ADR gives a reason to refuse
the Tasks settled before it, and no earlier commit is built on a later one. The
maintainer answered the Rule Challenge on both ADRs with change on 2026-12-09.

## Decision

On a Delivery Retry, Task Carry-Forward takes the settled Tasks of each Run in
the order they settled and carries each one, under every proof it already
demands, until the first Task a proof refuses. That Task and every Task of the
Run settled after it are not carried and run again, and the retry goes on. The
retry names the Tasks it carried, the refused Task with the reason, and the
Tasks that run again.

A refusal that concerns a whole Run or the act itself, such as a Run whose
work cannot be read or an item worktree that is not clean, still refuses the
retry. The Reconcile Command's `--carry-forward`, the Implement Command's
Preflight and the carries the queue makes by itself (ADR-0477) keep the
whole-set refusal: the carry at `roundfix deliver stop`, the carry when the
Queue Owner parks an item `held`, and the carry before the Queue Owner starts a
Run.

A Return Commit (ADR-0483) goes with the prefix. The set of that decision's
carry rule is the carried prefix: a Return Commit is carried, in the order the
Run Branch holds it, when the returned Task's settlement commit is in the
prefix or the Task is already completed on the Item Branch, so the returned
Task is work to attempt and never a completed one. A malformed Return Commit
refuses the Task it names and cuts the prefix there; when the Run holds no
settlement commit of that Task to cut at, it refuses the retry.

`roundfix deliver retry <slug> --fresh` is a Fresh Retry: it performs no Task
Carry-Forward, and every Run of the item's Spec that exists when it is made
stays out of the carry of every later Delivery Retry of the item and of the
three carries the queue makes by itself. Before it records those Runs, it
reclaims each Active Run of the item whose owner process is proven gone, which
the carry before a Run would otherwise reclaim as an Interrupted Run and carry
from. A Fresh Retry leaves out no Run that may still be running: while a Run
of the Spec is Active and its owner process is not proven gone, the Fresh
Retry is refused before it reclaims or records anything, names that Run and
says to stop it first. ADR-0139 allows one Active Run for a Spec, and a Run
left out while it runs would lose what it settles later without a notice.

This amends ADR-0170 and ADR-0284 for the Delivery Retry.

## Consequences

An amendment costs the amended Task and the Tasks settled after it, and no
longer the whole Run or a new queue. A Task settled before the refused one is
carried although a later part of the plan changed; the proof of its own
Binding Text already accepted that. The Fresh Retry is the deliberate restart
for the case the proofs cannot see, an amendment that leaves a Task's Binding
Text alone and still makes its work wrong.

## Alternatives

- Carrying every settled Task that does not depend on a refused one through
  the Task Graph: rejected, because a missing edge would carry code built on a
  refused commit.
- The same rule for the Reconcile Command and the Implement Command's
  Preflight: not decided here; the request and the answer concern the
  Delivery Retry.
- Leaving one named Run out of the carry instead of every Run: rejected,
  because the Supervisor would have to know which Run holds the Task, and the
  prefix rule already keeps what an amendment did not touch.
- A Fresh Retry that leaves out only the Runs that had ended: rejected,
  because a Run still Active with a dead owner is reclaimed and carried by the
  carry before the next Run, which undoes the Fresh Retry.
- Leaving out a Run that is still Active with a live owner: rejected,
  because that Run keeps running beside the Run the retry returns the item
  for, and the Tasks it settles later are lost without a notice.
- Refusing the retry for every malformed Return Commit: rejected, because
  the Tasks settled before the returned one are not built on it.
