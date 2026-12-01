---
type: fix
status: promoted
created: 2026-12-01
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
reason: null
---

# `spec check` passed a Task Graph with an empty Verification and contradictory requirements

## Symptom

Legatus Spec 0001 entered delivery with three authoring defects in its task files that `roundfix spec check` did not report:

1. a Task whose `## Verification` was empty;
2. requirement 13 contradicting requirement 11;
3. a Verification that passes without the work, which the Daemon's pre-work run would settle as vacuous.

The Legatus session fixed them on main in PRs #13 to #16 (`e7964fc`..`5065b91`, 2026-12-01). The third defect is the class of the [entry on a vacuous Verification that spec check called honest](2026-11-20-spec-check-called-honest-a-verification-the-daemon-refused-as-vacuous.md), seen in a third repository.

## Expected

- `spec check` reports a Task whose `## Verification` holds no command as an error.
- When two requirements of the same Spec contradict each other, the check (or the `write-tasks` self-review it backs) names both.
- A pre-work Verification that exits zero on the unchanged tree is reported `vacuous` before the Spec enters the queue.

## Source

Praetor, cross-project message `01a2329e-a586` of 2026-12-01 14:15 BRT (observation of 2026-12-01 on Legatus Spec 0001). Nature: reported. The exact files and lines of each defect were not given; the Legatus fix PRs are the evidence trail.
