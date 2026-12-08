---
schema: spec-tasks/v1
spec: 0429-the-repository-verification-spends-less-time-and-runs-on-linux
qa: task_04
graph:
  nodes:
    - id: task_01
      file: task_01.md
      needs: [task_02]
    - id: task_02
      file: task_02.md
      needs: []
    - id: task_03
      file: task_03.md
      needs: [task_02]
    - id: task_04
      file: task_04.md
      needs: [task_01, task_02, task_03]
---

# Tasks — The repository verification spends less time and runs on Linux

| id      | title                                                                 | type    | complexity | needs                     |
| ------- | --------------------------------------------------------------------- | ------- | ---------- | ------------------------- |
| task_01 | An asset sync reads Git through one reader                            | backend | medium     | task_02                   |
| task_02 | Slow tests run their cases in parallel and fmt-check runs on Linux    | test    | medium     | —                         |
| task_03 | CLI tests copy a seeded repository built once                         | test    | medium     | task_02                   |
| task_04 | Run the final QA gate                                                 | qa      | high       | task_01, task_02, task_03 |

Waves: 1 → task_02 · 2 → task_01, task_03 · 3 → task_04

Amended 2026-12-07: on Linux the repository Verification fails at `make fmt-check` ("Argument list too long") until task_02 lands, so task_02 runs first as the only precondition repair (`_authorization.md` `precondition_repairs`), and task_01 and task_03 settle after it on a green gate. The first Run parked on that red gate (run_20261207T233627Z_f7631cd4831f9245).
