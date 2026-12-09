---
status: accepted
knowledge: true
created_at: 2026-12-09T17:45:00Z
updated_at: 2026-12-09T17:45:00Z
deprecated_at: null
superseded_by: null
---

# A Plan Amendment rides on the Item Branch, and a Delivery Retry checks the amended plan before the Run

A plan amended during delivery went to the default branch through a pull
request first: on 2026-12-09 one Spec took four such pull requests, 8 to 66
minutes each from creation to merge. The fix then did not reach the Item
Branch, because a Delivery Retry reused the branch as it was, and the next Run
failed on the defect already fixed. Delivery Revalidation ran only before an
item's first Run, so an amended plan was checked by the Run that executed it.

## Decision

A Plan Amendment, a change of the plan of a Spec whose delivery has started, is
committed on the Item Branch. The default branch keeps the plan it has until
the delivery pull request merges, and the amendment is reviewed there. The
person or session that amends declares it as a Correction of Defect Class
`plan`; the retry names an amendment no Correction covers and does not refuse
for it.

Before the carry and the Run, a Delivery Retry that returns its item to an
Implement Run refreshes the default branch. When the default branch holds
commits that change the item's Spec folder and that the Item Branch does not
contain, the retry merges the default branch into the Item Branch, a Plan Sync.
A default branch that moved only outside the Spec folder is not merged.

When the plan on the Item Branch changed since the item's last Run ended, by a
Plan Amendment or by a Plan Sync, the retry runs Delivery Revalidation before
the Run. A failed revalidation or a Plan Sync conflict the merge cannot resolve
by itself refuses the retry, and a refused retry keeps no Plan Sync.

This amends ADR-0367, which ran Delivery Revalidation on a retry only for an
item that had not run.

## Consequences

An amendment costs no wait for the checks of the default branch, and a Run
never starts on a plan that was not checked or that is older than the one the
default branch holds for its Spec. Until the delivery pull request merges, the
default branch shows the plan as it was authored, and a reader of the default
branch does not see the amendment. A fix that already landed on the default
branch still reaches the Run, without a hand step. The Plan Sync brings the
whole default branch, so a change outside the Spec can fail the next Run's
Verification; that is why it is made only when the plan itself moved.

## Alternatives

- The default branch first, with the Plan Sync alone: rejected by the
  maintainer on 2026-12-09, because each amendment waits for a pull request
  and its checks.
- Reporting the lag in the status view and waiting for an explicit sync flag:
  rejected, because the retry would still start a Run that fails on a fixed
  defect unless the Supervisor remembered the flag.
- Merging the default branch at every retry: rejected, because an unrelated
  change would reach the Run without need.
- A retry that refuses an amendment no Correction covers: rejected, because
  ADR-0417 leaves that requirement to each repository's own setting.
