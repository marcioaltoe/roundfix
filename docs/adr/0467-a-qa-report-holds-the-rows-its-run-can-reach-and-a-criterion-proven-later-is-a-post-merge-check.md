---
status: accepted
knowledge: true
created_at: 2026-12-09T03:10:00Z
updated_at: 2026-12-09T03:55:00Z
deprecated_at: null
superseded_by: null
---

# A QA Report holds the rows its Run can reach, a criterion proven later is a Post-Merge Check, and no row is skipped

The authored QA gate is a Task of the Spec's graph and runs before the Pull
Request, the release and production exist (ADR-0088). ADR-0167 and ADR-0240
kept the Pull Request row in every matrix and exempted it from a qualifying
`partial`, and a criterion declared under Unreachable Acceptance stayed a row
blocked as declared. A count over the 434 Specs that 12 repositories archived
from 2026-11-08 to 2026-12-09 found 382 closed `partial`, 2 closed `pass` and
37 archived with the QA Archive Override. Of the 909 rows that did not pass,
834 could only be proven after the Run: the Pull Request row in each of the
388 reports, 437 declared rows and 9 production rows. The verdict said
`partial` for nearly every Spec, so it no longer told a Spec with a defect
from one without, and nobody owned the rows left for later. The `skipped`
status was allowed for a risk-based cut, and no code refused a `pass` that
held a skipped row.

On 2026-12-08 the maintainer decided to open the Spec that changes this
(decision 01a258bb, answer "Abrir, logo após a 0434 (Recomendado)"), with the
rules the question put to him: "a linha que só se prova depois do merge sai do
QA do Run e vira conferência pós-merge, com dono e prazo" and "linha pulada
vira falha", and with the new decision records that amend ADR-0088, ADR-0167
and ADR-0240.

The QA Report of a Run holds only rows that Run can reach.

- A criterion whose evidence exists only after the Run is declared under Unreachable Acceptance with an owner and a deadline, is never a row of the Run's matrix, and becomes a Post-Merge Check when the Spec is archived.
  Unreachable Acceptance covers evidence that needs a release, a deploy or a measurement in production, besides the network and a
  credential the repository cannot hold. The deadline is a number of days
  counted from the merge.
- Every numbered Success Metric is either named by a declaration or verified
  in the Run as a row of the matrix. The `## Unreachable Acceptance` section
  of a PRD is no longer optional: it holds the declarations or says that
  there is none.
- With no open Pull Request the gate writes no Pull Request row: the delivery proves the Pull Request's controls, and the merge closes it.
  When a Pull Request is open, the gate observes it read-only as before.
- The verdict is `pass` when every row of the matrix passed.
  A row blocked by the environment or by a finding keeps the rule it has. A
  declared criterion makes no `partial`.
- No row is `skipped`: a row the gate did not run is blocked with its proved cause, and a report that holds a `skipped` row settles nothing, whatever its verdict.
  The risk-based cut leaves the gate.
- An Archive Record lists the Post-Merge Checks of its Spec, each with its
  criterion, its owner, its deadline and what satisfies it, whatever the
  verdict. A Post-Merge Check stays open until someone closes it with evidence, and an open one is listed with its owner and its due date.
  A check closes as met, or as not met naming the Finding or Backlog Entry
  that records what was found.
- Closing a check never rewrites an Archive Record.
  The closure is a tracked record of its own.

A declaration is still an author's claim that the gate reads. A declared
criterion that the Run can reach is a wrongly declared row and fails the gate,
as before.

A report written before this decision reads as before: its pre-PR Pull Request row and its declared-blocked rows keep the rules of ADR-0167, ADR-0240 and ADR-0343.
A declaration without an owner and a deadline, which only a PRD older than
this decision may hold, is archived as an `unproven` entry as before and is
not a Post-Merge Check. No Archive Record already written changes.

This amends ADR-0088, ADR-0167, ADR-0240 and ADR-0247. It also amends ADR-0104
on one point: an outside-evidence criterion declared with an owner and a
deadline is recorded as a Post-Merge Check of the Archive Record and not as a
blocked row, and it no longer holds Pull Request preparation. Every Spec still
rests one acceptance row on outside evidence, and every other blocked
outside-evidence row keeps its rule.

## Considered Options

- **Keeping the Pull Request row and its exemption.** Rejected by the
  maintainer's decision: every report carried a row that no Run can observe,
  and the exemption kept the verdict `partial`.
- **A check that a person closes for the Pull Request of every Spec.**
  Rejected: about 430 checks a month whose answer the merge already gives.
  The Delivery Queue merges only after the review and the required checks, and
  the Archive Record names the pull request.
- **A calendar date as the deadline.** Rejected: a plan may wait for weeks in
  the queue, and a date written at authoring is then past or meaningless. Days
  counted from the merge need no correction.
- **Holding a Run, a delivery or a release while a check is overdue.**
  Rejected: an overdue check informs whoever coordinates the repositories and
  blocks nothing, because the work it would hold is not the work that proves
  it.
- **Writing the closure into the Archive Record.** Rejected: ADR-0261 keeps
  an archived record byte-identical.
- **Listing the `unproven` entries of older records as checks.** Rejected:
  they have no owner and no deadline, and several hundred of them would bury
  the checks that have both.
- **Keeping `skipped` for an explicitly partial gate.** Rejected: a QA Task
  that limits its scope declares fewer rows, and a row it does declare is
  either run or blocked with a cause.

## Consequences

- A `pass` no longer says that every criterion of the Spec is proven. It says
  that everything the Run could reach passed, and the Archive Record says
  which criteria wait, who owns each and until when.
- ADR-0240 rejected a `pass` that claims evidence the gate did not record.
  That still holds: the report claims nothing about a row it does not hold,
  and the record names what waits.
- A criterion the author did not declare and the Run cannot reach is still an
  environment-blocked row, and the report still closes `partial`.
- A repository whose skills are older than its binary keeps writing the Pull
  Request row and declared-blocked rows, which read as before, and loses only
  the `skipped` status.
