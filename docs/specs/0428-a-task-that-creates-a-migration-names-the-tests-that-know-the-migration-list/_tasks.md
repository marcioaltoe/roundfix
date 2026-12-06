---
schema: spec-tasks/v1
spec: 0428-a-task-that-creates-a-migration-names-the-tests-that-know-the-migration-list
qa: task_03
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
---

# Tasks — A Task that creates a migration names the tests that know the migration list

| id      | title                                                                                         | type    | complexity | needs   |
| ------- | --------------------------------------------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | spec check refuses a migration whose list tests are named nowhere                             | backend | medium     | —       |
| task_02 | write-tasks teaches how to find the consumers of a migration, a command's output and a contract | docs    | low        | task_01 |
| task_03 | Run the final QA gate                                                                         | qa      | high       | task_02 |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03

task_02 follows task_01 because both record `skills/testdata/owned-skill-versions.json`.
