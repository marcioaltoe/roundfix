---
schema: spec-tasks/v1
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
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

# Tasks — Codex keeps the selected effort after session replacement

| id | title | type | complexity | needs |
| --- | --- | --- | --- | --- |
| task_01 | Preserve and verify the prompted Codex selection | backend | high | — |
| task_02 | Run the final QA gate | qa | medium | task_01 |

Waves: 1 → task_01 · 2 → task_02
