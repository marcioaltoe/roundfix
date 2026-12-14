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
      needs: [task_06]
    - id: task_03
      file: task_03.md
      needs: [task_01]
    - id: task_04
      file: task_04.md
      needs: [task_03]
    - id: task_05
      file: task_05.md
      needs: [task_04]
    - id: task_06
      file: task_06.md
      needs: [task_05]
---

# Tasks — Codex keeps the selected effort after session replacement

| id | title | type | complexity | needs |
| --- | --- | --- | --- | --- |
| task_01 | Preserve and verify the prompted Codex selection | backend | high | — |
| task_03 | Correct invocation-local selection proof | backend | high | task_01 |
| task_04 | Correct stale lifecycle and failure handling | backend | high | task_03 |
| task_05 | Correct competing outcomes and selection diagnostics | backend | high | task_04 |
| task_06 | Record incorporation evidence | docs | medium | task_05 |
| task_02 | Run the final QA gate | qa | medium | task_06 |

Waves: 1 → task_01 · 2 → task_03 · 3 → task_04 · 4 → task_05 · 5 → task_06 · 6 → task_02

Task 02 remains completed in this plan. After the plan is committed, the Supervisor reopens it through the public command so fresh QA runs after Task 06 settles.
