---
schema: spec-tasks/v1
spec: 0433-the-review-selection-runs-on-sol-low
requires: [0432-review-runs-on-sol-and-doctor-checks-the-model-declaration]
qa: task_02
graph:
  nodes:
    - id: task_01
      file: task_01.md
      needs: []
    - id: task_02
      file: task_02.md
      needs: [task_01]
---

# Tasks — The review selection runs on Sol at low effort

| id      | title                                                                  | type    | complexity | needs   |
| ------- | ---------------------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | Ship the 2026-12-09 Recommended Profile snapshot with review on Sol low | backend | medium     | —       |
| task_02 | Run the final QA gate                                                  | qa      | high       | task_01 |

Waves: 1 → task_01 · 2 → task_02

Rationale: one implementation Task, as the TechSpec's Build Order and
Decisions state. The documentation contract tests hold the model reference,
the guides and the skill reference to the snapshot constant, so splitting the
code from the documents would leave the tree failing between two Tasks, and
the `review` profile of `.roundfixrc.yml` is too small to earn its own Task.
The Spec requires Spec 0432, whose snapshot of 2026-12-08 and whose two tests
this Task changes.
