---
type: fix
status: open
created: 2026-12-08
spec: null
reason: null
waiting_on: maintainer decision on the deferred proposal
since: 2026-12-13
---

# A Run Agent turn has no idle timeout, and QA report decision lines are not read

## Symptom

Found on 2026-12-08 while confirming Spec 0426 for the Praetor:

- An Agent turn that stops producing events waits until the Run's two-hour budget ends; nothing ends an idle turn sooner.
- Spec 0426 surfaces `Decision needed:` lines from a Task's `## Result`, but a QA gate that writes such a line in its QA report is not read, so `roundfix deliver status` does not show it.

## Expected

An Agent turn with no event for a bounded idle period ends as a recoverable failure with its reason, and the Daemon reads `Decision needed:` lines from the QA report as it does from a Task's Result.

## Deferred proposal provenance

Decision 160 holds this proposal for a later decision; it is not part of the active 0438 delivery. The former 0438 task_02 and task_03 remain pending in the exact original files at `58f01c5efb70755abf19ba90f84b08a9193352b4:docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/task_02.md`, `58f01c5efb70755abf19ba90f84b08a9193352b4:docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/task_03.md`.
