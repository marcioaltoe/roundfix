---
schema: spec-tasks/v1
spec: 0447-the-repository-verification-runs-after-a-declared-verification-failure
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

# Tasks — The repository Verification at settlement runs after a declared Verification failure

| id      | title                                                                                   | type    | complexity | needs   |
| ------- | --------------------------------------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | The repository Verification runs after a declared failure and the repair names the origin | backend | medium     | —       |
| task_02 | Run the final QA gate                                                                   | qa      | medium     | task_01 |

Waves: 1 → task_01 · 2 → task_02

One implementation Task: the attempt order, the origin in the repair prompt and their tests share one contract and one ADR. `requires` is empty; the Spec waits for the Praetor's "fechado" and enters the droplet's queue after Spec 0446.
