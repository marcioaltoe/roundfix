---
type: fix
status: open
created: 2026-12-10
spec: null
reason: null
---

# The Archive Record outcome is cut to an ellipsis when the frontmatter is long

## Symptom

On 2026-12-10 `roundfix archive 0433-the-review-selection-runs-on-sol-low
--qa-override` wrote an Archive Record whose outcome read only "The Recommended
Profile of 2026-12-08 keeps …". The record said nothing about what the Spec
delivered. The pre-PR review flagged it (F2), and the Spec stopped with
`corrective-spec-required` until the Supervisor rewrote the sentence by hand.

## Cause

`RenderArchiveRecord` (`internal/spec/archive_record.go`) fits the whole record
into `ArchiveRecordTargetBytes` (2048). The frontmatter and title come first and
the outcome gets what is left. A QA Archive Override adds the approval and a
long reason to the frontmatter, so little remains. When no sentence end fits in
that budget, the outcome is cut mid-sentence and an ellipsis is added.

## Expected

The outcome always states what the Spec delivered, in at least one whole
sentence. Possible ways: keep the outcome out of the byte budget the
frontmatter consumes, give the outcome a floor, or refuse to archive and ask
for a shorter override reason or outcome instead of writing a cut sentence.

## Evidence

- Archive Record of Spec 0433 on its item branch before the correction
  (commit 24b20c98), and the review finding F2 of the pre-PR review at that head.
