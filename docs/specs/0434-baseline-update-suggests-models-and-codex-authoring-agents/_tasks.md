---
schema: spec-tasks/v1
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
requires: [0450-spec-artifacts-are-written-by-their-author-subagent, 0451-the-baseline-lists-and-trims-its-required-skills]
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
      needs: [task_01, task_02]
    - id: task_04
      file: task_04.md
      needs: [task_02, task_03]
    - id: task_05
      file: task_05.md
      needs: [task_03, task_04]
    - id: task_06
      file: task_06.md
      needs: [task_04, task_05]
    - id: task_07
      file: task_07.md
      needs: [task_01, task_02, task_03, task_04, task_05, task_06]
---

# Tasks — Every adopting repository gets its authoring agents for Claude Code and for Codex, and the Baseline update suggests the recommended models

| id      | title                                                                                   | type    | complexity | needs                                              |
| ------- | --------------------------------------------------------------------------------------- | ------- | ---------- | -------------------------------------------------- |
| task_01 | Hold the plan to the Codex Role record of the Run machine's Codex                        | test    | medium     | —                                                  |
| task_02 | Declare the Codex harness and give each harness its recommendation                       | backend | high       | task_01                                            |
| task_03 | Generate both sets of authoring agents in every repository                               | backend | high       | task_01, task_02                                   |
| task_04 | The phase commands answer for the harness and for the two reading roles                  | backend | high       | task_02, task_03                                   |
| task_05 | The reports name each harness, Doctor reads Codex Folder Trust, and the update shows the model recommendations | backend | high | task_03, task_04 |
| task_06 | The skills state the Codex route and show the model recommendations                      | docs    | high       | task_04, task_05                                   |
| task_07 | Run the final QA gate                                                                    | qa      | high       | task_01, task_02, task_03, task_04, task_05, task_06 |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04 · 5 → task_05 · 6 → task_06 · 7 → task_07

The graph follows the seven steps of the TechSpec's Build Order one to one. It is a chain because each step needs the one before it and because steps 2 to 5 each change `CONTEXT.md` and re-record `docs/references/behavior-surfaces.json`, so no two of them may share a Wave. `requires` names Specs 0450 and 0451, which change the skill installation and the skills this Spec changes again; Specs 0431, 0432 and 0433 are delivered.

Before the Spec is queued, and not a Task: the Supervisor session makes the Codex Role record of API Contract 1 on the machine that runs the Spec, outside the Agent sandbox, and commits it with the planning change. task_01 fails on every machine until that record exists for the Codex version installed there.
