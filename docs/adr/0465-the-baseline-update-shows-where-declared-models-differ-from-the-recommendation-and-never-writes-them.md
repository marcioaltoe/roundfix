---
status: accepted
knowledge: true
created_at: 2026-12-08T01:20:00Z
updated_at: 2026-12-08T01:20:00Z
deprecated_at: null
superseded_by: null
---

# The Baseline update shows where declared models differ from the recommendation and never writes them

ADR-0181 compares a configuration with the recommendation only where a person
asked, ADR-0416 added the Update Check for profiles, and ADR-0462 gave Doctor
the comparison of a declared Authoring Model Declaration. A person who applies
the Baseline update in a repository saw none of it there. On 2026-12-07 the
maintainer asked that applying the Baseline update validate the models in
`.roundfixrc.yml` and suggest the update when they differ from the
recommendation.

`roundfix baseline update` shows each Agent Selection Profile and each field of the Authoring Model Declaration that differs from the recommendation, with both values and the command or the block that adopts it.
It makes, offline, the comparisons that `roundfix profiles check` and Doctor
already make, for every declared harness, and shows them in its preview and in
its result.
The comparison writes nothing and changes neither the Baseline plan, its confirmation nor the exit code.
The `--update` Skill Mode shows each difference once, runs a profile adopt
command only on the person's answer, and never edits the authoring block.
The Update Check keeps what ADR-0462 decided for it: it reports no difference
of a declared authoring block.
This amends ADR-0181.

## Considered Options

- **The same report in the Update Check.** Rejected again: a session runs it
  before its first task, and an authoring block that differs on purpose has no
  pin to quiet it.
- **Writing the recommended values during the update.** Rejected by the
  maintainer: the authoring models of a repository change only by his
  decision.
- **A command that applies the authoring block.** Rejected, as in ADR-0415:
  the checks never write.
- **A new command for the comparison.** Rejected: a person applying the update
  would have to know to run it.

## Consequences

- A repository that keeps other authoring models on purpose sees the
  suggestion at each Baseline update. A profile with a Profile Deviation stays
  quiet under ADR-0181.
