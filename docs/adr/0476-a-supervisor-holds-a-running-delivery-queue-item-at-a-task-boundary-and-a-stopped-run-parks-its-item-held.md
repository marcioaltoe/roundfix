---
status: accepted
knowledge: true
created_at: 2026-12-09T17:00:00Z
updated_at: 2026-12-09T18:00:00Z
deprecated_at: null
superseded_by: null
---

# A Supervisor holds a running Delivery Queue item at a Task boundary, and a Stopped Run parks its item held with its settled Tasks

On 2026-12-09 two Delivery Queues competed for the one Machine Verification
Capacity unit of a machine. To let the urgent Spec go first, the Supervisor
stopped the other queue with `roundfix deliver stop`, which ends the Queue
Owner's process tree. The interrupted Run was reclaimed as Failed, a Failed Run
is not accepted by Task Carry-Forward, and the next Run executed a Task that
had already settled, about 40 minutes of work. ADR-0472 lets a Supervisor hold
an item only while no owner runs and rejected a park with a running owner "for
now", because an owner write could undo it. A queue Run that ends Stopped also
exits `0`, and the owner read that exit as a Clean Run and moved the item to
`reviewing` without the Run's work.

## Decision

`roundfix deliver park <slug> --reason <text>` on an item at `running` whose
Queue Owner is proven running records a Hold Request for the item and a Stop
Request for its Run, and writes no item stage. The owner alone writes the park:
when the item's Run ends it reads the Hold Request and parks the item as
`held: <text>`, then goes on to the next item. A Hold Request the owner did not
reach, because it stopped or died first, is honoured by the next owner before
it resumes the item.

A Hold Request is kept on the queue item, outside the columns an owner write
sets. While it is pending it stops every Run of the item: the park records the
Stop Request of an Active Run, and a Run created later starts with one. No
write moves the item from `running` to a stage other than `parked` while a
request is pending, and the write that parks the item ends the request.

A queue Run whose terminal outcome is Stopped never advances its item. With or
without a Hold Request the item parks in the `held` Park Class and no candidate
is recorded.

When an item parks `held` after a Stopped Run, the owner performs Task
Carry-Forward from that Run onto the Item Branch, under the proofs the act
already demands. A refused carry changes nothing on the Item Branch, keeps the
Run Worktree and leaves the carry to the Delivery Retry.

With a running owner the park still refuses an item at any stage other than
`running`, and it still refuses a recorded owner that is alive with an
unreadable identity, which ADR-0373 counts as present. The park of a stopped
queue's item, the `held` Park Class, its uncounted Delivery Retry and the stop
that names what it interrupted stay as ADR-0472 decided. `roundfix deliver
stop` stays immediate; ADR-0477 decides what a stop keeps.

## Consequences

Holding a running item no longer takes a stop, and costs at most the Tasks in
flight: every Task that settled is on the Item Branch when the hold takes
effect and does not depend on the Run Worktree surviving. No owner write can
undo a hold, because the owner makes it, and only the stage write that follows
a Run reads the request. The hold waits for the Tasks in flight, which can take
tens of minutes; a Task that waits for a Verification Capacity when the Stop
Request arrives is left unsettled, as ADR-0384 decided, and runs again.

## Alternatives

- A park the owner polls before every stage write: rejected, as ADR-0472
  rejected it, because every stage write would need to re-read the item.
- A park that writes the item's stage while the owner runs: rejected, because
  the owner writes item stages from its own copy of the queue.
- Carrying only at the Delivery Retry: rejected, because the settled Tasks
  would depend on the Run Worktree surviving the hold.
- A hold that interrupts the Task in flight: rejected, because the Supervisor
  who wants the machine at once has `roundfix deliver stop`, and the hold is the
  way that loses no Task.
- A Hold Request the park refuses while the item's Run is starting or has just
  ended: rejected, because the park cannot tell those two moments apart.
- A separate table or a file for the request: rejected, because one column on
  the item's row is read in the transaction that already writes the item.
