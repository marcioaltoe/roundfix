---
schema: spec-tasks/v1
spec: 0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded
requires: []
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

# Tasks — An Archive Record keeps its outcome when its pull request is recorded

| id      | title                                                                                     | type    | complexity | needs   |
| ------- | ----------------------------------------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | The Archive Record outcome keeps a 512-byte floor and the pull request write keeps the body | backend | medium     | —       |
| task_02 | Run the final QA gate                                                                     | qa      | medium     | task_01 |

Waves: 1 → task_01 · 2 → task_02

One implementation Task: the floor and the kept body change the same two functions of `internal/spec`, share their tests and one ADR, and the guide, the ADR-0247 notice and the coverage records are a few lines that would not earn a verification cycle of their own. `requires` is empty; the Spec waits for the Praetor's "fechado" and the queue order the Praetor sets.
