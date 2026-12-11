---
schema: spec-tasks/v1
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
qa: task_12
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
      needs: [task_05]
    - id: task_07
      file: task_07.md
      needs: [task_06]
    - id: task_08
      file: task_08.md
      needs: [task_07]
    - id: task_09
      file: task_09.md
      needs: [task_08]
    - id: task_10
      file: task_10.md
      needs: [task_09]
    - id: task_11
      file: task_11.md
      needs: [task_04, task_10]
    - id: task_12
      file: task_12.md
      needs: [task_11]
---

# Tasks — Supervising sessions and Runs spend fewer tokens

| id      | title                                                                                                              | type    | complexity | needs            |
| ------- | ------------------------------------------------------------------------------------------------------------------ | ------- | ---------- | ---------------- |
| task_01 | A comparison of the Delivery Queue with the last reported state yields each decision event once                    | backend | medium     | —                |
| task_02 | The decision reader of `roundfix deliver status` returns each Decision Needed Line with its Run and cursor          | backend | medium     | task_01          |
| task_03 | `roundfix deliver wait` blocks on the Delivery Queue and returns each decision event once                          | backend | high       | task_02          |
| task_04 | The Roundfix skill and the glossary describe the Queue Wait                                                        | docs    | medium     | task_03          |
| task_05 | The Daemon records why a Task failed and proves its Verification again without an Agent turn                       | backend | high       | task_04          |
| task_06 | A retry proves handed-back work again without an Agent turn when only the environment failed its Verification      | backend | high       | task_05          |
| task_07 | The user guide, the Roundfix skill and the glossary describe the Verification Rerun                                | docs    | medium     | task_06          |
| task_08 | Each prompt records its stage and the pre-PR review records its usage outside the Run's total                      | backend | high       | task_07          |
| task_09 | The Run report and the queue status show the Turn Usage of each stage, the pre-PR review included                  | backend | high       | task_08          |
| task_10 | An ADR, the user guide, the Roundfix skill and the glossary describe the Turn Usage of each stage                   | docs    | medium     | task_09          |
| task_11 | The Roundfix skill and the Baseline tell a supervising session how to wait, keep its context small and delegate    | docs    | medium     | task_04, task_10 |
| task_12 | Run the final QA gate                                                                                              | qa      | high       | task_11          |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04 · 5 → task_05 · 6 → task_06 · 7 → task_07 · 8 → task_08 · 9 → task_09 · 10 → task_10 · 11 → task_11 · 12 → task_12

task_01 to task_04 are the parts of Build Order step 1 of the TechSpec: task_01 is part 1a, task_02 and task_03 are part 1b, and task_04 is part 1c. task_05 to task_07 are step 2, task_08 to task_10 are step 3, task_11 is step 4, and task_12 is step 5. The maintainer split step 1 into three Tasks on 2026-12-11 (DECISÃO DE MARCIO 01a264b5), after the fourth Delivery attempt parked on it because one Agent turn could not hold it, and on 2026-12-11 split the command Task, the Verification Rerun and the usage per stage again so that each Task holds one change point (DECISÃO DE MARCIO 01a264e5): the command Task failed twice because its Agent turn read everything and ended before it implemented. The steps run in series, as the Build Order states: task_02 reads the types task_01 adds, task_03 reads the decision lines task_02 returns, task_04 describes the command task_03 adds, task_06 calls the Daemon entry task_05 adds, task_07 describes what task_05 and task_06 implement, task_09 prints what task_08 records, and task_10 describes what task_08 and task_09 implement. task_03, task_04, task_07, task_10 and task_11 change the behavior-surface record, and task_04, task_07, task_10 and task_11 change the Roundfix skill's `SKILL.md` pair and its version record; task_02, task_03, task_07 and task_10 declare the same user guide page, and task_04, task_07 and task_10 the same `deliver` reference. Each Task is one context that pays its own verification: the comparison of the Queue Wait, its decision reader, its command with the user guide, its skill text, the Daemon's rerun, the retry that runs it, its documentation, the recording of the usage per stage, its rendering, its documentation and the guidance that names the Queue Wait. Every Task that edits the skill edits the text it finds on its own base and names the next version, never a number.
