---
type: fix
status: promoted
created: 2026-12-09
spec: 0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units
reason: null
---

# implement-task refuses the ordinary paths of a tooling Task

## Symptom

Found on 2026-12-09 in Spec 0432, Run `run_20261209T034231Z_ddb3d3a3603e8868`: the task_01 Agent edited nothing and stopped with "Decision needed". The `implement-task` skill says the mutation allowlist of a tooling Task is "those exact paths plus the assigned Task file itself", checks it before every mutation, and fails the Task in its changed-file postflight when any other path changed. The Task also had to change ordinary paths that are not Governed Paths: Go sources, tests and guides. The previous Run of the same plan, `run_20261209T031341Z_f2812477e7b83a39`, read the rule the other way and implemented the Task, so the stop depends on the Agent.

## Expected

The skill agrees with the Spec routing guide and the Daemon, where the grant bounds only Governed Paths: "An ordinary path a Task changes without declaring it is not refused: the Daemon records it in the Task file under `## Recorded paths`". A tooling Task checks its Governed Path mutations against the grant, changes the ordinary paths its requirements name, and fails only on a Governed Path outside the grant.

## Notes

- The skill is a Governed Path, so the fix needs a Spec with an express grant. Until then, Specs 0432, 0433 and 0434 state in the Tooling authority row of their TechSpec that the exact list bounds Governed Paths only.
- The changed-file postflight of the skill, which fails on any path outside the list, needs the same correction.
