---
type: fix
status: promoted
created: 2026-12-08
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
reason: null
---

# The pre-PR review counts a "No defect" note as a finding

## Symptom

During delivery of Spec 0429 on 2026-12-08 the pre-PR review of the archived Spec parked the item with `corrective-spec-required` on an entry whose text said there was no defect. The Supervisor moved the review records of that head aside and the next review returned a real finding. A park on a note that reports no defect costs a corrective cycle for nothing.

## Expected

The review parser records an entry that states no defect as a note, not a finding, and a review whose only entries are such notes does not park the item.
