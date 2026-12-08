---
schema: spec-tasks/v1
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
requires: [0431-an-author-delegates-its-code-sweeps-to-the-researcher, 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration, 0433-the-review-selection-runs-on-sol-low]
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
      needs: [task_01, task_02]
    - id: task_04
      file: task_04.md
      needs: [task_02, task_03]
    - id: task_05
      file: task_05.md
      needs: [task_03, task_04]
    - id: task_06
      file: task_06.md
      needs: [task_05]
---

# Tasks — The Baseline update suggests the recommended models, and a repository that authors only with Codex gets Codex authoring agents

| id      | title                                                                         | type    | complexity | needs            |
| ------- | ----------------------------------------------------------------------------- | ------- | ---------- | ---------------- |
| task_01 | Characterize Codex custom agent files and record what they do                 | docs    | medium     | —                |
| task_02 | Declare the Codex harness and generate its Codex agents                       | backend | high       | task_01          |
| task_03 | The phase commands answer for the session's harness and the two reading roles | backend | medium     | task_01, task_02 |
| task_04 | The Baseline update shows the model recommendations, and each report names its harness | backend | high | task_02, task_03 |
| task_05 | The skills state the Codex route and show the model recommendations           | docs    | medium     | task_03, task_04 |
| task_06 | Run the final QA gate                                                         | qa      | high       | task_05          |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04 · 5 → task_05 · 6 → task_06

The TechSpec's Build Order step 2 is split in two Tasks, the declaration with its generator (task_02) and the phase commands (task_03), because together they exceed one session; step 3 is task_04, step 4 is task_05. task_03 and task_04 both record `docs/references/behavior-surfaces.json`, so they run in series.

`requires` names Specs 0431, 0432 and 0433. The reader entry of Spec 0431 and the comparison of ADR-0462, which Spec 0432 delivers, are cited by this plan and not delivered when it is written; `requires` makes both deliveries precede this Spec's Run.
