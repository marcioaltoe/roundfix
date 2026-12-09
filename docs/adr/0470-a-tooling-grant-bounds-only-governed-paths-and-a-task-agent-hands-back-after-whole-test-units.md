---
status: accepted
knowledge: true
created_at: 2026-12-09T12:00:00Z
updated_at: 2026-12-09T12:00:00Z
deprecated_at: null
superseded_by: null
---

# A tooling grant bounds only Governed Paths, and a Task Agent hands back after whole test units

The `implement-task` skill called the exact bounded file list of a tooling
Task its mutation allowlist, "those exact paths plus the assigned Task file
itself", checked it before every mutation and failed the Task in its
changed-file postflight on any other path. The Spec routing guide, the Daemon
and ADR-0130 and ADR-0166 read the grant the other way: it bounds Governed
Paths only, and an ordinary path a Task changes without declaring it is
recorded under `## Recorded paths`, never refused. Agents followed the skill,
so a Task that changed product code beside one Governed Path stopped with
`Decision needed` in Spec 0431 and Spec 0432, and another Run of the same
plan read the rule the other way and finished, so the outcome depended on the
Agent. In the same Spec 0432 a Task Agent closed its handback on a test-name
filter it wrote, which skipped the test the declared Verification then failed,
and its repair turn did not rerun the failing package.

The skill now says what the routing guide says. A tooling Task is one whose
paths include a Governed Path; a Task whose paths include none is not one,
whatever the Spec's authorization record lists for other Tasks. Its grant is
compared before each Governed Path mutation, the ordinary paths its
requirements name change freely, and its changed-file postflight fails only on
a Governed Path outside the grant. Stopping to request a revised Spec applies
only to such a Governed Path. The `write-tasks` skill's preflight copies the
grant into a tooling Task as the bound of its Governed Paths, not of every
path.

Before a Daemon-assigned Agent hands back, it runs as a whole each test unit
its change touches or whose tests pin a value the change moves: a Go package,
or the unit the repository's test runner runs whole, such as a test file. A
name filter may speed the loop and never closes it. The Agent still runs
neither the declared Verification, the repository Verification nor the full
suite, as ADR-0257 decided, and in the Verification Feedback repair turn it
reruns the whole unit of each failed command before handing back.

## Considered Options

- **Keep the exact list and widen every grant to the ordinary paths.**
  Rejected: an ordinary path needs no grant (ADR-0130), each widened grant is
  one more maintainer decision, and the Daemon would still record the paths
  the grant did not foresee.
- **Let the Agent run the declared Verification before handback.** Rejected:
  ADR-0257 keeps the Daemon the only full gate in a Run, and the Verification
  of a Task may hold slow or effect-proving commands the Agent should not
  repeat.
- **Leave the test unit to the Agent's judgment.** Rejected: that is the rule
  that let a hand-written filter close the handback.

## Consequences

- A whole test unit costs more than a filtered run. The cost is bounded by the
  units the change touches and the units that pin a moved value, and it is paid
  once before handback instead of in a failed Verification and a repair turn.
- The Daemon's prompts and code do not change: they already state that the
  Daemon runs the declared Verification and records undeclared ordinary paths.
