---
status: accepted
knowledge: true
created_at: 2026-12-09T15:00:00Z
updated_at: 2026-12-09T15:00:00Z
deprecated_at: null
superseded_by: null
---

# A pre-PR review entry that states no defect is a Review Note, and a leading no-findings verdict may carry notes

The Pre-PR Review Command counted every entry under a `Findings:` verdict as a
finding, so on 2026-12-08 the review of Spec 0429 parked its Delivery Queue item
with `corrective-spec-required` on an entry whose text said there was no defect.
On 2026-12-09 the review of Spec 0437 parked as `review-blocked: unclassifiable
agent output: no-findings verdict does not account for other content`, because
ADR-0174 keeps a no-findings verdict beside any other content blocked.

## Decision

A Review Note is an entry of the reviewer's final message that the review
records without counting it as a finding. Two shapes are notes:

1. Under a findings verdict, an entry whose text, after Markdown emphasis and
   backticks are removed and case is folded, begins with a no-defect phrase
   (`no defect`, `not a defect`, `no issue`, `no finding`, `no problem`,
   `no change needed`, `no action needed`), either at its start or right after
   a leading source location and its separator. A review whose entries are all
   notes is `reviewed`; otherwise the remaining entries are the findings,
   numbered `F1`... in order.
2. After a no-findings verdict that is the first content line of the final
   message and the only verdict in it, every later content line, unless a line
   names a source location (a path with an extension followed by `:<line>` or
   `#L<line>`) and does not begin with a no-defect phrase. Such a line still
   blocks the review as today.

Notes are kept in the Pre-PR Review Record under `notes`; they are never
validated, disposed or sent to a correction.

## Consequences

Content before a no-findings verdict, two verdicts, and a finding-shaped line
after the verdict still block, so every hidden-finding case of ADR-0174 keeps
blocking. A reviewer that writes a real finding behind a no-defect phrase is
read as a note; the answer file and the record keep its text for the
Supervisor. The prompt is unchanged.

## Alternatives

- Every line after a leading verdict is a note: rejected, because it passes a
  located finding written after the verdict, a case ADR-0174 blocks on purpose.
- A judge decides whether an entry is a defect: rejected, because the review
  already pays a sealed validator only for findings, and a fixed phrase list is
  deterministic.
