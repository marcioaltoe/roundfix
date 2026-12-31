---
schema: spec-tasks/v1
spec: 0452-the-baseline-states-the-praetor-protocol
qa: task_11
graph:
  nodes:
    - id: task_01
      file: task_01.md
      needs: []
    - id: task_02
      file: task_02.md
      needs: []
    - id: task_03
      file: task_03.md
      needs: [task_01, task_02]
    - id: task_04
      file: task_04.md
      needs: [task_03]
    - id: task_05
      file: task_05.md
      needs: [task_04]
    - id: task_12
      file: task_12.md
      needs: [task_04, task_05]
    - id: task_06
      file: task_06.md
      needs: [task_03]
    - id: task_07
      file: task_07.md
      needs: [task_05]
    - id: task_08
      file: task_08.md
      needs: [task_07]
    - id: task_09
      file: task_09.md
      needs: [task_05, task_06, task_12]
    - id: task_10
      file: task_10.md
      needs: [task_04, task_12]
    - id: task_11
      file: task_11.md
      needs: [task_08, task_09, task_10, task_12]
---

# Tasks — The Baseline states the Coordination Protocol

| id      | title                                                                                    | type    | complexity | needs                              |
| ------- | ---------------------------------------------------------------------------------------- | ------- | ---------- | ---------------------------------- |
| task_01 | Let an optional boolean switch activate a module and gate a clause                       | backend | medium     | —                                  |
| task_02 | State the four coordination decisions in the Baseline user guide                         | docs    | medium     | —                                  |
| task_03 | Render the coordination guide and root section for an adopter that turns the protocol on | backend | high       | task_01, task_02                   |
| task_04 | State the remaining rules of the Coordination Protocol in the guide                      | backend | medium     | task_03                            |
| task_05 | Gate the two coordination clauses of the core guide on the switch                        | backend | medium     | task_04                            |
| task_12 | State the committed queue policy in the guide                                            | backend | medium     | task_04, task_05                   |
| task_06 | Refuse a coordination value that cannot render as one safe line                          | backend | medium     | task_03                            |
| task_07 | Drop a recorded answer the profile no longer selects when the update turns a switch off  | backend | medium     | task_05                            |
| task_08 | Name each missing coordination value at exit 3 instead of failing                        | backend | medium     | task_07                            |
| task_09 | Turn the Coordination Protocol on in this repository                                     | chore   | medium     | task_05, task_06, task_12          |
| task_10 | Accept ADR-0497, mark ADR-0354 amended and define the protocol's terms                   | docs    | low        | task_04, task_12                   |
| task_11 | Run the final QA gate                                                                    | qa      | high       | task_08, task_09, task_10, task_12 |

Waves: 1 → task_01, task_02 · 2 → task_03 · 3 → task_04, task_06 · 4 → task_05 · 5 → task_07, task_12 · 6 → task_08, task_09, task_10 · 7 → task_11
