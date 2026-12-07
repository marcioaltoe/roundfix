---
schema: spec-tasks/v1
spec: 0431-an-author-delegates-its-code-sweeps-to-the-researcher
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
      needs: [task_02]
    - id: task_05
      file: task_05.md
      needs: [task_03, task_04]
---

# Tasks — An Author Subagent delegates its sweeps to the Research Subagent

| id      | title                                                                  | type    | complexity | needs            |
| ------- | ---------------------------------------------------------------------- | ------- | ---------- | ---------------- |
| task_01 | The generated Author Subagent delegates its sweeps and keeps a budget  | backend | medium     | —                |
| task_02 | Project Config declares the Reader Subagent and the new recommendation | backend | high       | task_01          |
| task_03 | The command guides show the Reader Subagent and the author's default   | docs    | low        | task_02          |
| task_04 | The authoring skills delegate by default and continue an author once   | docs    | medium     | task_02          |
| task_05 | Run the final QA gate                                                  | qa      | high       | task_03, task_04 |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03, task_04 · 4 → task_05
