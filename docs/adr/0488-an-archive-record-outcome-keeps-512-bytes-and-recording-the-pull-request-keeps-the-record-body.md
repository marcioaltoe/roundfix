---
status: accepted
knowledge: true
created_at: 2026-12-10T08:30:00Z
updated_at: 2026-12-10T08:30:00Z
deprecated_at: null
superseded_by: null
---

# An Archive Record outcome keeps 512 bytes, and recording the pull request keeps the record body

ADR-0247 keeps an Archive Record near 2 KB by shortening only its outcome
paragraph: ADR-0247: "Only the outcome paragraph is shortened to keep the record near 2 KB."
The outcome gets the bytes the front matter leaves, so a long front matter
leaves it almost nothing. On 2026-12-10 the archive of Spec 0433 with a QA
Archive Override wrote the outcome "The Recommended Profile of 2026-12-08
keeps …", which says nothing of what the Spec delivered, and the pre-PR review
parked the item on it. After the Supervisor completed the sentence and added a
section of supplied QA evidence below it, the Delivery Queue recorded the
pull request: the Archive Command rendered the whole record again, the longer
front matter left no room for the outcome or the section, the record change
was not exact and the item parked `review-stale` on every retry.

## Decision

- The outcome is shortened to fit the larger of two budgets: the bytes the
  front matter and title leave under the 2048-byte target, and 512 bytes.
  Within that budget the shortening rules stay as they are: the outcome ends
  at its last sentence end outside a code span, a Git Locator is never cut,
  and only an outcome with no sentence end inside the budget ends with an
  ellipsis. A record exceeds 2048 bytes only when its front matter leaves
  less than 512 bytes, and then by no more than that difference.
- `roundfix archive <slug> --pull-request <n>` adds the `pull_request` key to
  the front matter and keeps every byte after the front matter, the title,
  the outcome and any text below it, unchanged. It never shortens an
  outcome again.

## Consequences

- An archive with a QA Archive Override, whose reason can be long, keeps at
  least the first sentences of what the Spec delivered.
- A pull request record is always the exact change the Delivery Queue's
  proof expects, whatever the length of the front matter, so recording it no
  longer parks an item `review-stale`.
- A record the Archive Command wrote before this decision keeps its bytes;
  this decision changes no record already written.
- ADR-0247 stays accepted; its record is still "about 2 KB", and this ADR
  amends how the outcome is shortened.

## Alternatives

- **Keep the outcome out of the byte budget entirely.** Rejected: a long QA
  Report Outcome would make every record long, which ADR-0247 rejected.
- **Refuse to archive when the outcome does not fit.** Rejected: the override
  reason and the outcome are both legitimate, and the refusal would stop a
  queue on a length.
- **Give the inexact pull request record a Park of its own.** Not taken here:
  once the write keeps the body, the queue's own write is exact, and the Park
  text belongs to the Roundfix skill's `deliver` reference, a Governed Path.
