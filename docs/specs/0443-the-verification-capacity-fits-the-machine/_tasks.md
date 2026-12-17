---
schema: spec-tasks/v1
spec: 0443-the-verification-capacity-fits-the-machine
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

# Tasks — The Machine Verification Capacity fits the machine

> Planning draft. Decision 302 bounds the owned skill task in [the authorization record](_authorization.md). The graph starts only after plan closure, Legacy 0166 reaching production and the Praetor's explicit start notice for the serial MacBook Run.

| id | title | type | complexity | needs |
| --- | --- | --- | --- | --- |
| task_01 | Resolve machine-sized capacity and generate compatible User Config | backend | medium | — |
| task_02 | Report capacity and recent acquired waits in Doctor | backend | medium | task_01 |
| task_03 | Align the capacity decision and shipped guidance | docs | medium | task_02 |
| task_04 | Run the final QA gate | qa | medium | task_03 |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04
