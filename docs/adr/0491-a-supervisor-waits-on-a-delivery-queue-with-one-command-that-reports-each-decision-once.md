---
status: accepted
knowledge: true
created_at: 2026-12-10T21:45:00Z
updated_at: 2026-12-10T21:45:00Z
deprecated_at: null
superseded_by: null
---

# A Supervisor waits on a Delivery Queue with one command that reports each decision once

A supervising session that waited on a Delivery Queue armed background
watchers that woke the model on a timer. Measured from 2026-12-07 to
2026-12-10, such watchers woke each supervising session 165 to 411 times, and
every wake re-read the whole context of the session. Most wakes found nothing
to decide.

The Queue Wait, `roundfix deliver wait`, is one blocking command. It prints
nothing while it waits and returns only for an event that needs a decision: an
item was parked, a Decision Needed Line was journaled for an item, the Pending
Question changed, or an item was merged. It also returns at once, and says
which, when waiting cannot produce an event: the repository has no Delivery
Queue, the queue ended, or the queue's owner is no longer running. Task
progress, a stage change, a wait for a Run slot and a wait for the Machine
Verification Capacity never end it.

The command compares the queue's current state with the state it last
reported, which it keeps in a file under the Roundfix home, one per
repository. It compares, prints and records under one lock, and records only
after the output was written, so an event is reported once and a Queue Wait
that ends early loses nothing. The Run Database gains no table and no column:
a binary of an older version refuses a database whose schema is newer, and
repositories on one machine share the database across versions.

Exit code 0 means the command returned with an event or a queue state, 2 a
usage error, 130 an interruption and 1 a Run Database or a state file that
cannot be read or written. A repository without a Delivery Queue is a state
the command reports with exit code 0, not a usage error.

## Alternatives rejected

- A journal table of queue events with a consumer cursor. It records every
  transition, but it changes the schema of the shared Run Database and adds a
  writer at every place the queue changes an item.
- A longer polling interval for the watchers. Each poll still wakes the model.
- Following the Run Event Stream of each item. A queue runs several Runs, and
  a park or a merge is not a Run event.

## Consequences

- A change that was undone between two Queue Waits is not reported: a parked
  item that was retried and merged is reported as merged. Only the Supervisor
  retries an item, so no decision is lost.
- The command reports from current state, so it works with a queue owner of
  any version that writes the same queue rows.
