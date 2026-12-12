---
schema: spec-tasks/v1
spec: 0454-roundfix-runs-use-gpt-6-2-sol
requires: [0436-the-qa-verdict-covers-what-a-run-can-reach]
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

# Tasks — Roundfix Runs use GPT-6.2 Sol

| id | title | type | complexity | needs |
| --- | --- | --- | --- | --- |
| task_01 | Select GPT-6.2 Sol for Roundfix implementation | infra | low | — |
| task_02 | Run the final QA gate | qa | low | task_01 |

Waves: 1 → task_01 · 2 → task_02

## Outside-evidence acceptance

| Acceptance row | Source | QA |
| --- | --- | --- |
| Implementation selections match the shipped Recommended Profile | [2026-12-09 Current shipped snapshot](../../references/model-selection.md#current-shipped-snapshot) | Compare the seven effective Project Config selections and the review pair with the shipped table. |
