---
schema: spec-tasks/v1
spec: 0455-codex-reviews-verify-selection-with-retained-history
qa: task_02
graph:
  nodes:
    - id: task_01
      file: task_01.md
      needs: []
    - id: task_03
      file: task_03.md
      needs: [task_01]
    - id: task_02
      file: task_02.md
      needs: [task_03]
---

# Tasks — Codex reviews verify selection with retained history

| id | title | type | complexity | needs |
| --- | --- | --- | --- | --- |
| task_01 | Verify Codex selection with retained review history | backend | medium | — |
| task_03 | Bound the memory used to find history | backend | medium | task_01 |
| task_02 | Run the final QA gate | qa | low | task_03 |

Waves: 1 → task_01 · 2 → task_03 · 3 → task_02

## Outside-evidence acceptance

| Acceptance row | Source | QA |
| --- | --- | --- |
| The regression matches a full named-session record observed outside Roundfix | [ACPX named session JSON](../../references/acpx-named-session-json.md) | Compare the reference shape and measured envelope to the positive regression. Confirm that the exercised response exceeds 1 MiB through a top-level `messages` array and still supplies the independently validated identifiers and Codex selection. |
