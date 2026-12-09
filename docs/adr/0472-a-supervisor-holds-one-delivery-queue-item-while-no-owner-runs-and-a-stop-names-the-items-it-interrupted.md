---
status: accepted
knowledge: true
created_at: 2026-12-09T15:00:00Z
updated_at: 2026-12-09T15:00:00Z
deprecated_at: null
superseded_by: null
---

# A Supervisor holds one Delivery Queue item while no owner runs, and a stop names the items it interrupted

On 2026-12-09 the Supervisor stopped the Queue Owner to keep Spec 0432 from
running before Spec 0437 merged. The next `roundfix deliver retry 0437` started
an owner that resumed 0432 at once, because a stopped `running` item resumes on
the next owner start and `roundfix deliver` had no way to hold one item.

## Decision

`roundfix deliver park <slug> --reason <text>` parks one item that is neither
parked nor merged with the blocker `held: <text>`, in the new `held` Park Class,
whose next action is `roundfix deliver retry <slug>`. It refuses while a Queue
Owner proven running holds the queue and names `roundfix deliver stop`, and it
refuses a recorded owner that is alive with an unreadable identity, which
ADR-0373 counts as present, with the diagnostic Delivery Retry gives it, because
the owner writes item stages from its own copy of the queue. The owner skips a
held item like any parked one, and items that require it wait as before. A
Delivery Retry of a held item resumes it as a retry from any other park does and
is not counted against the queue's retry limit.

`roundfix deliver stop` prints, after it stops the owner, one line for each item
it left between `queued` and `merged`, saying that the next owner start resumes
it and how to hold it.

## Consequences

Holding an item takes a stop, a park and a retry or resume; a Supervisor can no
longer be surprised by an interrupted item. Parking while the owner runs stays
impossible, so no owner write can undo a hold.

## Alternatives

- Park while the owner runs, through a flag the owner polls: rejected for now,
  because every stage write of the owner would need to re-read the item first.
- A stop that parks every interrupted item: rejected, because the common stop
  wants the item to resume.
