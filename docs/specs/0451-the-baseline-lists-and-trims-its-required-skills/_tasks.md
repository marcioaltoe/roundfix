---
schema: spec-tasks/v1
spec: 0451-the-baseline-lists-and-trims-its-required-skills
qa: task_06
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
      needs: [task_02]
    - id: task_07
      file: task_07.md
      needs: [task_04]
    - id: task_05
      file: task_05.md
      needs: [task_07]
    - id: task_08
      file: task_08.md
      needs: [task_05]
    - id: task_09
      file: task_09.md
      needs: [task_08]
    - id: task_10
      file: task_10.md
      needs: [task_09]
    - id: task_11
      file: task_11.md
      needs: [task_10]
    - id: task_06
      file: task_06.md
      needs: [task_03, task_05, task_07, task_08, task_09, task_10, task_11]
---

# Tasks — The Context-Driven Baseline lists and trims its required skills

| id      | title                                                                                                   | type    | complexity | needs                     |
| ------- | ------------------------------------------------------------------------------------------------------- | ------- | ---------- | ------------------------- |
| task_01 | The catalog builds the Required Skills List from the embedded modules                                   | backend | low        | —                         |
| task_02 | `roundfix baseline skills list` prints the Required Skills List, and the guide and the skill name it     | backend | high       | task_01                   |
| task_03 | Each release publishes the Required Skills List its binary prints as `baseline-required-skills.json`    | infra   | medium     | task_02                   |
| task_04 | The Baseline modules stop requiring and dispatching the twenty-two skills                               | backend | high       | task_02                   |
| task_07 | Prove the catalog and adopter behavior after the skill cut                                              | test    | medium     | task_04                   |
| task_05 | The glossary and the user guide tell adopters what the cut leaves and how to remove the copies         | docs    | medium     | task_07                   |
| task_08 | Correct the Required Skills List validation and adopter checks                                         | backend | medium     | task_05                   |
| task_09 | Verify the optional skill on disk before Baseline update                                                | test    | low        | task_08                   |
| task_10 | Report invalid adopter fixtures in the named disk checks                                                | test    | low        | task_09                   |
| task_11 | Correct the backend Inngest requirement in the Roundfix skill                                          | docs    | low        | task_10                   |
| task_06 | Run the final QA gate                                                                                   | qa      | high       | task_03, task_05, task_07, task_08, task_09, task_10, task_11 |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03, task_04 · 4 → task_07 · 5 → task_05 · 6 → task_08 · 7 → task_09 · 8 → task_10 · 9 → task_11 · 10 → task_06
