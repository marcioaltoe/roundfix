---
status: accepted
knowledge: true
created_at: 2026-12-09T18:00:00Z
updated_at: 2026-12-09T19:50:00Z
deprecated_at: null
superseded_by: null
---

# The Delivery Queue carries the settled Tasks of an Interrupted Run, and it carries at a stop, at a hold and before a Run

`roundfix deliver stop` ends the Queue Owner's process tree, and a machine
restart or a crash ends it without a command. Either way the item's Run stays
Active with no owner, the next Implement Run reclaims it as Failed, and Task
Carry-Forward refused a Failed Run unless only its QA gate failed. Every Task
the Run had settled ran again: about 40 minutes for one Spec on 2026-12-09.
The refusal existed because nobody observed how such a Run ended. Each carried
Task, however, is proven on its own: a passing Verification verdict, exactly
one settlement commit and declared inputs that did not move.

The maintainer decided on 2026-12-09, in ai-memory `01a25bd7-bac0`, that a stop
keeps the Tasks that settled and only stops the work until it is resumed, and
that the Rule Challenge on the Task Carry-Forward definition is answered with
change: the settled, verified Tasks of a dead owner's Run are carried, and a
stop and a dead owner keep the same set.

## Decision

An Interrupted Run is an Implement Run that was reclaimed as Failed because its
owner process was proven gone before the Run reached a terminal outcome. Inside
a Delivery Queue, Task Carry-Forward accepts an Interrupted Run under the proofs
it already demands, as it accepts a QA-Only Failed Run. Before it selects the
Runs to carry from, the queue's carry reclaims an Active Run of the item whose
owner process is proven gone. The Task that was in flight has no settlement and
is never carried. The whole-set refusal stays.

The queue performs that carry at four moments, each after a command a person or
a Supervisor ran:

- a Delivery Retry, as before;
- `roundfix deliver stop`, for each item at `running`, after the owner's
  process tree has ended;
- the Queue Owner, when it parks an item `held` after a Stopped Run or a Hold
  Request (ADR-0476);
- the Queue Owner, before it starts a Run for an item.

`roundfix deliver stop` stays immediate and parks nothing: an interrupted item
stays at `running`, and the next owner start resumes it at the first Task that
is not completed on the Item Branch. A carry refused at a stop changes nothing
and is tried again before the next Run. A carry refused before a Run parks the
item `held` with the reason, and no Run starts.

The Reconcile Command and the Implement Command's Preflight keep their accepted
outcomes: outside a Delivery Queue an Interrupted Run is still refused.

## Consequences

A stop, a kill and a dead owner cost at most the Tasks in flight. An item no
longer needs to be parked for its settled work to be kept, so `roundfix deliver
resume` after a stop or a restart goes on where the Run was interrupted. The
Queue Owner now carries without a Delivery Retry; every such carry still
follows a command that stopped, held or started the queue, and none happens on
a timer. A Task whose settlement was cut short by the kill has no settlement
event or no single commit, fails its proof and runs again.

The four carries share one carry rule, so each carries a Return Commit as
ADR-0483 decided: a returned Task reaches the Item Branch recorded `failed`,
as work the next Run attempts, and a malformed Return Commit refuses the set.
Because the queue now carries from one Run more than once, a returned Task the
Item Branch already holds from that Run is nothing to carry, as a Task
completed there is (ADR-0170): the Daemon wrote its status and a carry brought
it. Without that, the second carry would find the Task's own file moved and
refuse the whole set at every owner start.

This amends ADR-0450, which kept every Failed Run other than the QA-Only Failed
Run out of a Delivery Retry.

## Alternatives

- A stop that waits for the Tasks in flight by default: rejected by the
  maintainer; waiting for the Task boundary is never the default of a stop.
- A stop that parks each item it interrupts: rejected, as ADR-0472 rejected it;
  the stop names what it interrupted and `roundfix deliver park` holds an item
  across the next owner start.
- Carrying only at a Delivery Retry: rejected, because an item at `running` is
  not parked, so `roundfix deliver resume` after a dead owner would execute the
  settled Tasks again.
- Parking the item before a Run so that a Delivery Retry carries: rejected,
  because every restart of a machine would then need one retry for each item.
- Accepting an Interrupted Run in the Reconcile Command and the Implement
  Command's Preflight as well: rejected for now; the decision was taken for the
  queue, and a Run outside a queue has no Item Branch to carry onto.
- Accepting every Failed Run on per-Task proof: rejected, because a Run that
  failed on its own work could hand on Tasks that a later failure invalidated.
