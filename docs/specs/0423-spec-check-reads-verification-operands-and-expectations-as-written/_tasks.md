---
schema: spec-tasks/v1
spec: 0423-spec-check-reads-verification-operands-and-expectations-as-written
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

# Tasks — `spec check` reads Verification operands and expectations as written

| id      | title                                                                                   | type    | complexity | needs   |
| ------- | --------------------------------------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | A long operand is not a path, and only a first-column bullet carries a Verification command | backend | medium     | —       |
| task_02 | Run the final QA gate                                                                   | qa      | high       | task_01 |

Waves: 1 → task_01 · 2 → task_02

The graph follows `_techspec.md` → Build Order one step per Task. Both fixes stay in one Task: they change two functions of one package, share its tests, and each alone would not earn a verification cycle.
