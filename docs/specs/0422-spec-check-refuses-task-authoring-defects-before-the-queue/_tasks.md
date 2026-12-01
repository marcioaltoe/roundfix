---
schema: spec-tasks/v1
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
qa: task_05
graph:
  nodes:
    - id: task_01
      file: task_01.md
      needs: []
    - id: task_02
      file: task_02.md
      needs: [task_01]
    - id: task_03
      file: task_03.md
      needs: [task_02]
    - id: task_04
      file: task_04.md
      needs: [task_03]
    - id: task_05
      file: task_05.md
      needs: [task_04]
---

# Tasks — `spec check` refuses Task authoring defects before the queue

| id      | title                                                                                         | type    | complexity | needs   |
| ------- | --------------------------------------------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | `deliver start` refuses a Spec the strict check refuses                                       | backend | medium     | —       |
| task_02 | `spec check` reports a test selector without a pass proof and a formatter-and-vet Verification | backend | medium     | task_01 |
| task_03 | `spec check` reports a closed path list beside new files and an unnamed measured build         | backend | high       | task_02 |
| task_04 | The `write-tasks` skill states how to write each rule                                         | docs    | low        | task_03 |
| task_05 | Run the final QA gate                                                                         | qa      | high       | task_04 |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04 · 5 → task_05

The graph follows `_techspec.md` → Build Order one step per Task. The chain is serial because task_01 to task_03 each raise the Roundfix skill's version and change its record, task_02 and task_03 both change the stage table and the corpus golden, and task_04 names codes task_02 and task_03 create.
