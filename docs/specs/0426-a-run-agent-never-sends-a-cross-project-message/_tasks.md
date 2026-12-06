---
schema: spec-tasks/v1
spec: 0426-a-run-agent-never-sends-a-cross-project-message
qa: task_04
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
---

# Tasks — A Run Agent never sends a cross-project message

| id      | title                                                                         | type    | complexity | needs   |
| ------- | ----------------------------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | Every Daemon prompt forbids a cross-project message                           | backend | medium     | —       |
| task_02 | The Daemon journals a Decision Needed Line and deliver status prints it       | backend | medium     | task_01 |
| task_03 | The skills and the Baseline exempt a Daemon-assigned turn from messages       | docs    | medium     | task_02 |
| task_04 | Run the final QA gate                                                         | qa      | high       | task_03 |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04

Build Order 1 splits into task_01 and task_02, which share `docs/references/skill-coverage.json`; task_03 shares `skills/testdata/owned-skill-versions.json` with task_02, so the graph is a chain.
