---
type: fix
status: promoted
created: 2026-12-10
spec: 0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded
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

## Addendum (2026-12-10): recording the Pull Request parks the item as review-stale

After the Supervisor completed the cut outcome by hand and appended a
`## Supplied QA evidence` section to the record (commit 522b0c43), the
Delivery Queue opened Pull Request #1056 and recorded it in the Archive Record.
`RecordPullRequest` re-renders the whole record: it added `pull_request: "1056"`
to the frontmatter, dropped the hand-written outcome and the appended section
(the longer frontmatter left no room for them), and returned a record that was
not an exact change, so the item parked with `review-stale` (the `!record.Exact`
branch in `internal/delivery/engine.go`). The Park told the operator to "merge
into the item branch any commit its Pull Request's head branch holds that the
item branch lacks", but the head of #1056 was 522b0c43, the same as the item
branch, and `git log HEAD..<head>` was empty; the pre-PR review at
`4c255cb5e971e8cd` was clean. A plain `deliver retry` parked again at once.

So the same byte budget breaks twice: it cuts the outcome at archive time, and
it makes any hand completion of the record unrecordable later. The Park message
of this branch also names a remedy that does not apply. A fix should let the
record keep its body when the frontmatter grows (or refuse a body it cannot
keep, at archive time), and give the `!record.Exact` park its own blocker and
remedy text.
