---
schema: spec-tasks/v1
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
qa: task_07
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
    - id: task_05
      file: task_05.md
      needs: [task_04]
    - id: task_06
      file: task_06.md
      needs: [task_03, task_05]
    - id: task_07
      file: task_07.md
      needs: [task_06]
---

# Tasks — Supervising sessions and Runs spend fewer tokens

| id      | title                                                                                                              | type    | complexity | needs            |
| ------- | ------------------------------------------------------------------------------------------------------------------ | ------- | ---------- | ---------------- |
| task_01 | A comparison of the Delivery Queue with the last reported state yields each decision event once                    | backend | medium     | —                |
| task_02 | `roundfix deliver wait` blocks on the Delivery Queue and returns each decision event once                          | backend | high       | task_01          |
| task_03 | The user guide, the Roundfix skill and the glossary describe the Queue Wait                                        | docs    | medium     | task_02          |
| task_04 | A retry proves handed-back work again without an Agent turn when only the environment failed its Verification      | backend | high       | task_03          |
| task_05 | The Run report and the queue status show the Turn Usage of each stage, the pre-PR review included                  | backend | high       | task_04          |
| task_06 | The Roundfix skill and the Baseline tell a supervising session how to wait, keep its context small and delegate    | docs    | medium     | task_03, task_05 |
| task_07 | Run the final QA gate                                                                                              | qa      | high       | task_06          |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04 · 5 → task_05 · 6 → task_06 · 7 → task_07

task_01, task_02 and task_03 are the three parts of Build Order step 1 of the TechSpec, 1a to 1c; task_04 to task_06 are steps 2 to 4, and task_07 is step 5. The maintainer split step 1 into three Tasks on 2026-12-11 (DECISÃO DE MARCIO 01a264b5), after the fourth Delivery attempt parked on it because one Agent turn could not hold it. The steps run in series, as the Build Order states: task_02 reads the types task_01 adds, task_03 describes the command task_02 adds, every Task from task_02 to task_06 changes the behavior-surface record, and every Task from task_03 to task_06 changes the Roundfix skill's `SKILL.md` pair and its version record; task_02, task_04 and task_05 change the same user guide page, and task_03, task_04 and task_05 the same `deliver` reference. Each Task is one context that pays its own verification: the comparison of the Queue Wait, its command with the user guide, its skill text, the Verification Rerun, the usage per stage and the guidance that names the Queue Wait. Every Task that edits the skill edits the text it finds on its own base and names the next version, never a number.
