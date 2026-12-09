---
schema: spec-tasks/v1
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
requires: [0431-an-author-delegates-its-code-sweeps-to-the-researcher]
qa: task_05
graph:
  nodes:
    - id: task_01
      file: task_01.md
      needs: []
    - id: task_06
      file: task_06.md
      needs: [task_01]
    - id: task_02
      file: task_02.md
      needs: [task_06]
    - id: task_03
      file: task_03.md
      needs: [task_06, task_02]
    - id: task_07
      file: task_07.md
      needs: [task_03]
    - id: task_04
      file: task_04.md
      needs: [task_06, task_02, task_03, task_07]
    - id: task_05
      file: task_05.md
      needs: [task_04]
---

# Tasks — Review leaves Luna and the Doctor Command checks the model declaration

| id      | title                                                                    | type    | complexity | needs                     |
| ------- | ------------------------------------------------------------------------ | ------- | ---------- | ------------------------- |
| task_01 | Add the gpt-6.2 models to the Model Catalog and move the Baseline analysis to gpt-6.2-sol | backend | medium | — |
| task_06 | Ship the 2026-12-08 Recommended Profile snapshot without Luna            | backend | high       | task_01                   |
| task_02 | Doctor names each field of the Authoring Model Declaration that differs  | backend | medium     | task_06                   |
| task_03 | Doctor warns about Claude auto-compact windows above the recommendation  | backend | medium     | task_06, task_02          |
| task_07 | Surface Transcript 2 proves the differing field and the large window     | backend | medium     | task_03                   |
| task_04 | Document the two Doctor checks in the skill and the glossary             | docs    | low        | task_06, task_02, task_03, task_07 |
| task_05 | Run the final QA gate                                                    | qa      | high       | task_04                   |

Waves: 1 → task_01 · 2 → task_06 · 3 → task_02 · 4 → task_03 · 5 → task_07 · 6 → task_04 · 7 → task_05

Rationale: the snapshot, the declaration comparison and the auto-compact check
are three slices, each with its own guide text; they run in series because
each re-records the Behavior Surface record and the two checks share the
Recommended Authoring Declaration's file and the Doctor guide. The skill and
glossary text of the two checks follows all three. The `review` selection is
not part of this Spec: a follow-up Spec, planned after the maintainer chooses
from the review measurement (decision 01a252e5), changes it. The snapshot
step was split on 2026-12-09 after three Runs: task_01 changes the Model
Catalog and the Baseline analysis constants, which no public-documentation
contract reads; task_06 moves the snapshot with the tests, guides and skill
text the contracts tie to it. The auto-compact step was split on
2026-12-09 after a Run in which task_03 handed back without Surface
Transcript 2: task_03 ships the check, its tests and its guide text, and
task_07 adds the transcript test that proves both Doctor lines together.
