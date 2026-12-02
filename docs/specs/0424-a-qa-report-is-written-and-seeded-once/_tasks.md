---
schema: spec-tasks/v1
spec: 0424-a-qa-report-is-written-and-seeded-once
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

# Tasks — A QA report is written and seeded once

| id      | title                                                                                   | type    | complexity | needs   |
| ------- | --------------------------------------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | A duplicated QA report header is refused by name, and the import keeps what the branch removed out | backend | high       | —       |
| task_02 | Run the final QA gate                                                                   | qa      | high       | task_01 |

Waves: 1 → task_01 · 2 → task_02

The graph follows `_techspec.md` → Build Order one step per Task. The reader and the import stay in one Task because the Vortex sequence test needs both, and each alone would not earn a verification cycle.
