---
status: accepted
knowledge: true
amended_by: [ADR-0240, ADR-0467]
created_at: 2026-08-08T00:00:00Z
updated_at: 2026-12-09T03:55:00Z
deprecated_at: null
superseded_by: null
---

# A Spec accepts on evidence it did not author

Spec 0082 passed its QA with zero blocked rows and shipped a command that could
not run on six of the eight repositories it existed to update, because the
rehearsal case and the requirement had one author and one premise: the case
observed that the command blocks, which is what the requirement asked for. A
gate that measures a design against a rubric written by that design's author
confirms rather than tests. Every Spec therefore rests at least one named
acceptance row on evidence originating outside its own artifacts — a real
repository, a measurement, or published literature — and records where that
evidence came from; a row whose external evidence cannot be obtained is recorded
as blocked with its reason rather than dropped. The obligation lands at the
gate, not during authoring: decomposition never stalls and never asks a human,
it records the blocked row and proceeds, while the QA gate holds pull request
preparation until that row is satisfied or carried forward on declared unmoved
evidence under ADR-0097. Blocking at the gate is what keeps the clause from
being satisfiable by silence — a Spec may reach its gate with the row open, but
it may not ship past one. The Secondbrain's
`verificacao-adversarial-e-oraculos-de-agentes` supplies the underlying rule,
that a gate is trustworthy only with evidence it observed the right property and
can fail a known negative, and reports that 46.0% of comparable positive results
in a replayed corpus carried no bug-discriminating information. Separating the
author of acceptance criteria from the author of implementation was considered
and deferred as the structurally more expensive answer to the same problem; this
decision is the cheap one that would have caught the measured failure.

**Rows a Run sandbox cannot reach (2026-10-06).** Superseded in part by ADR-0240: an outside-evidence row blocked only because the Run sandbox denied network access, recorded as `blocked (environment: network denied: <host>)`, never decides a qualifying partial and no longer holds Pull Request preparation; the report records that it was not reached. Every other blocked outside-evidence row still holds it, and every other part of this decision stands.

**Amended by [ADR-0467](0467-a-qa-report-holds-the-rows-its-run-can-reach-and-a-criterion-proven-later-is-a-post-merge-check.md) (2026-12-09).** An outside-evidence criterion that the PRD declares under Unreachable Acceptance with an owner and a deadline is recorded as a Post-Merge Check of the Archive Record: it is no row of the Run's matrix and no longer holds Pull Request preparation. Every Spec still rests at least one named acceptance row on outside evidence, and every other blocked outside-evidence row still holds it. It holds from the version that delivers ADR-0467; until then the text above describes what Roundfix does.
