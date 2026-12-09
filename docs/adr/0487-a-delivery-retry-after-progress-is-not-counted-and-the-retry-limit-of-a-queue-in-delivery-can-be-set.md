---
status: accepted
knowledge: true
created_at: 2026-12-09T17:45:00Z
updated_at: 2026-12-09T17:45:00Z
deprecated_at: null
superseded_by: null
---

# A Delivery Retry after progress is not counted, and the retry limit of a queue in delivery can be set

The per-item retry limit of a Delivery Queue counted every retry except the
ones from a `runtime-infrastructure` or a `disk-full` park, also the retries
whose Runs had settled new Tasks. On 2026-12-09 an item that was advancing
reached its limit, and the only way to raise a limit was to stop the queue and
start a new one, which stops every other item too.

## Decision

A Delivery Retry is not counted against the per-item retry limit when a Run of
the item ended since the item's previous Delivery Retry, or since the item
first started, and settled at least one Task that no earlier Run of the item
had settled. Every other retry is counted as before, and the retries already
uncounted stay uncounted.

`roundfix deliver limits --max-retries <n>` sets the per-item retry limit of
the repository's Delivery Queue while the queue is in delivery, with or without
a running Queue Owner. The queue deadline and the Queue Token Ceiling stay
fixed at `roundfix deliver start`, as ADR-0199 decided for the ceiling.

## Consequences

A delivery that advances is not stopped by its limit, and a queue can spend
more Runs before a person looks. A retry after a Run that settled nothing new
still counts, so a loop still stops. The progress of one Run is credited to one
retry, so the retries of an item parked after its Run count as before.

## Alternatives

- Counting as progress any change of the plan or of the Item Branch: rejected,
  because an amendment that fixes nothing would make every retry free.
- A new queue to raise the limit: rejected, because it stops every other item
  of the queue.
- Setting the deadline and the token ceiling the same way: not decided here;
  the request names the retry limit, and ADR-0199 answers a reached ceiling
  with a new queue.
