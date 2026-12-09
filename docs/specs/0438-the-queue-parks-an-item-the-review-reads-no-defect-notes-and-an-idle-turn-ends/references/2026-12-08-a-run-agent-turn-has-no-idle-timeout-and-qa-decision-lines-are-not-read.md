---
type: fix
status: promoted
created: 2026-12-08
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
reason: null
---

# A Run Agent turn has no idle timeout, and QA report decision lines are not read

## Symptom

Found on 2026-12-08 while confirming Spec 0426 for the Praetor:

- An Agent turn that stops producing events waits until the Run's two-hour budget ends; nothing ends an idle turn sooner.
- Spec 0426 surfaces `Decision needed:` lines from a Task's `## Result`, but a QA gate that writes such a line in its QA report is not read, so `roundfix deliver status` does not show it.

## Expected

An Agent turn with no event for a bounded idle period ends as a recoverable failure with its reason, and the Daemon reads `Decision needed:` lines from the QA report as it does from a Task's Result.
