---
schema: spec-tasks/v1
spec: 0435-the-http-route-candidate-collection-skips-test-files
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

# Tasks — The HTTP route candidate collection skips test files and names what exceeds its bound

| id      | title                                                                                   | type    | complexity | needs   |
| ------- | --------------------------------------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | Skip test paths in the HTTP Route Candidate collection and name what exceeds a bound    | backend | medium     | —       |
| task_02 | Give the bound refusal's Next action in baseline update and plan, and pin release plan  | backend | medium     | task_01 |
| task_03 | Run the final QA gate                                                                   | qa      | high       | task_02 |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03
