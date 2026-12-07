---
schema: spec-tasks/v1
spec: 0430-a-machine-restricts-the-runtimes-its-runs-select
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

# Tasks — A machine restricts the runtimes its Runs select

| id      | title                                                       | type    | complexity | needs   |
| ------- | ----------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | runs.allowed_runtimes restricts every resolved profile      | backend | medium     | —       |
| task_02 | Run the final QA gate                                       | qa      | high       | task_01 |

Waves: 1 → task_01 · 2 → task_02
