---
schema: spec-tasks/v1
spec: 0436-the-qa-verdict-covers-what-a-run-can-reach
requires: [0434-baseline-update-suggests-models-and-codex-authoring-agents]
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
      needs: [task_01, task_03]
    - id: task_05
      file: task_05.md
      needs: [task_04]
    - id: task_06
      file: task_06.md
      needs: [task_05]
---

# Tasks — The QA verdict covers what a Run can reach

| id      | title                                                                                   | type    | complexity | needs            |
| ------- | --------------------------------------------------------------------------------------- | ------- | ---------- | ---------------- |
| task_01 | A declaration names its owner and its deadline, and the Spec Consistency Check asks for them | backend | high       | —                |
| task_02 | A QA Report holds the rows a Run can reach, and none is skipped                          | backend | high       | task_01          |
| task_03 | The Daemon writes the Machine Fact Rows and checks the QA Environment Profile             | backend | high       | task_02          |
| task_04 | Post-Merge Checks are recorded, listed, closed and counted in the status view             | backend | high       | task_01, task_03 |
| task_05 | The two Baseline clauses describe the rows a Run can reach                                | docs    | medium     | task_04          |
| task_06 | Run the final QA gate                                                                    | qa      | high       | task_05          |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04 · 5 → task_05 · 6 → task_06

Each implementation Task is one step of the TechSpec's Build Order, in its order. The graph is a line: every step changes owned skills, `skills/testdata/owned-skill-versions.json` and `docs/references/behavior-surfaces.json`, and steps 2 and 3 both change the QA Report rule and the QA gate step, so no two steps can share a Wave. task_04 names task_01 as well as task_03, as Build Order step 4 does.

`requires` names Spec 0434, which also changes the write-tasks skill and the record of owned skill versions; its own `requires` names Specs 0432 and 0433.
