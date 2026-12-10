---
schema: spec-tasks/v1
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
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
      needs: [task_01, task_03]
    - id: task_05
      file: task_05.md
      needs: [task_04]
---

# Tasks — Supervising sessions and Runs spend fewer tokens

| id      | title                                                                                                              | type    | complexity | needs            |
| ------- | ------------------------------------------------------------------------------------------------------------------ | ------- | ---------- | ---------------- |
| task_01 | A Queue Wait blocks on the Delivery Queue and returns each decision event once                                     | backend | high       | —                |
| task_02 | A retry proves handed-back work again without an Agent turn when only the environment failed its Verification     | backend | high       | task_01          |
| task_03 | The Run report and the queue status show the Turn Usage of each stage, the pre-PR review included                 | backend | high       | task_02          |
| task_04 | The Roundfix skill and the Baseline tell a supervising session how to wait, keep its context small and delegate    | docs    | medium     | task_01, task_03 |
| task_05 | Run the final QA gate                                                                                              | qa      | high       | task_04          |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04 · 5 → task_05

task_01 to task_04 are Build Order steps 1 to 4 of the TechSpec, and task_05 is step 5. The steps run in series, as the Build Order states: every step changes the Roundfix skill's `SKILL.md` pair and its version record, and task_01, task_02 and task_03 change the same `deliver` reference and user guide page. Each Task is one context that pays its own verification: the Queue Wait, the Verification Rerun, the usage per stage and the guidance that names the Queue Wait. Every Task edits the text it finds on its own base and names the next version, never a number.
