---
status: accepted
knowledge: true
created_at: 2026-12-09T18:00:00Z
updated_at: 2026-12-09T18:00:00Z
deprecated_at: null
superseded_by: null
---

# A Run records where its time went on the machine that ran it, and each machine reports its own Runs

No Roundfix record held a duration. The time a Run spent in Agent work, in
each Verification, in the QA gate, in probes and in waits could only be
derived by hand from Run Event timestamps, and two costs left no event at all
because they happen before the Run exists: the Run Slot Wait and the profile
proofs. No record named the machine either, so the same Spec run on two
machines could not be compared, and the Clean rate and the Runs a Spec needed
were counted from database rows by whoever asked. The maintainer decided on
2026-12-09 that Roundfix focuses on performance, and the first step is to see
the cost.

A Run therefore keeps a Run Time Ledger: one Run Time Span for each interval
it spent on one kind of work from a closed list, with its start and end, the
Task, Batch and attempt it served, the result of a Verification, the Machine
Label of the machine and the Repository Identity of the repository
(ADR-0421). Time before the Run exists is recorded for its Spec and joins the
Run that then starts. Elapsed time that no span covers is reported as
unattributed and is never spread over the kinds. Recording never changes what
a Run does: a span that cannot be written is lost, and the Run goes on.

The Machine Label is the machine's host name unless User Config names
another, and it is written into each record when the record is made. The
ledger is not part of the Run Event Journal: it stays readable after Journal
Retention prunes a terminal Run's events, and it leaves with its Run when Run
Retention removes the Run whole (ADR-0255).

The Delivery Report reads the Run Database of the machine it runs on and
nothing else. Each machine reports its own Runs, every figure carries the
Machine Label and the Repository Identity, and two machines are compared by
reading their two reports. No command gathers records from another machine.

## Considered Options

- **Carry the durations only on Run Events.** Rejected: Journal Retention
  prunes a terminal Run's events after 14 days by default and sooner where a
  repository configures it, so a 14-day report would lose its oldest days,
  and the two waits before a Run exists have no Run to publish an event on.
- **Derive the times when the report is read.** Rejected: the Agent's turn
  and the QA gate have no start and end event, the place a repository
  Verification ran exists only in a summary text, and the derivation would
  stop at the same retention edge.
- **Gather the records of every machine into one store or one command.**
  Rejected: the Run Database is machine-wide by design (ADR-0004), a transfer
  between machines is a new surface with its own trust questions (ADR-0273),
  and the comparison needs only two reports that name their machine.
- **Name the machine by its host name alone.** Rejected: a host name can
  change with the network it joins, and the people who compare machines call
  them by short names of their own.
- **Name the repository by its checkout path or its remote.** Rejected: a
  path differs on every machine, and ADR-0421 already gives an identity that
  is the same in every full clone and reads no remote.

## Consequences

- A Run started by a version without the ledger has none. The report counts
  such a Run in its outcome figures and says how many Runs of the window have
  no time split; nothing is backfilled.
- The report cannot look further back than Run Retention keeps Runs, 30 days
  by default. It states the date from which records exist when the window
  asked for starts earlier.
- Changing a Machine Label rewrites no record, so a machine that was renamed
  appears under both names for a while.
- Two checkouts of one repository on one machine share a Repository Identity
  and report as one repository; the report lists the checkout directories.
- The closed list of kinds grows only by a decision: a new kind of work that
  takes Run time is unattributed until it is added.
