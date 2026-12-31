---
type: feat
status: open
created: 2026-12-09
spec: null
reason: null
waiting_on: maintainer decision on the deferred proposal
since: 2026-12-13
---

# The Delivery Queue cannot park an item by hand and resumes a running item after a stop

## Symptom

Found on 2026-12-09 on the droplet queue 0437 → 0432 → 0433 → 0434 → 0436. When 0437 parked on a review finding, the owner moved on to 0432, whose stage became `running`. The Supervisor ran `roundfix deliver stop` at 09:04 BRT to hold 0432 until 0437 merged. A later `roundfix deliver retry 0437` started an owner that resumed 0432 at once, on the skill text 0437 replaces, beside the 0437 review. `roundfix deliver start 0437` was refused with "already has 4 unfinished item(s)", and the `deliver` command has no way to park one item by hand. The Supervisor had to stop the owner again and ask the maintainer (decisions 01a25ad3 and 01a25ae7).

## Expected

A Supervisor can hold one queued or interrupted item, for example `roundfix deliver park <slug> --reason <text>`, so that the owner skips it until a `deliver retry`. A stop also makes it clear whether an interrupted `running` item restarts on the next owner start.

## Notes

- Also on 2026-12-09, the second pre-PR review of 0437 parked as `review-blocked: unclassifiable agent output: no-findings verdict does not account for other content`. That is a reviewer-output defect, recorded here only as context; if it repeats, it gets its own entry.

## Deferred proposal provenance

Decision 160 holds this proposal for a later decision; it is not part of the active 0438 delivery. The former 0438 task_04 remain pending in the exact original files at `58f01c5efb70755abf19ba90f84b08a9193352b4:docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/task_04.md`.
