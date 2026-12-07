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
    - id: task_02
      file: task_02.md
      needs: [task_01]
    - id: task_03
      file: task_03.md
      needs: [task_01, task_02]
    - id: task_04
      file: task_04.md
      needs: [task_01, task_02, task_03]
    - id: task_05
      file: task_05.md
      needs: [task_04]
---

# Tasks — Review leaves Luna and the Doctor Command checks the model declaration

| id      | title                                                                    | type    | complexity | needs                     |
| ------- | ------------------------------------------------------------------------ | ------- | ---------- | ------------------------- |
| task_01 | Ship the 2026-12-08 Recommended Profile snapshot without Luna            | backend | high       | —                         |
| task_02 | Doctor names each field of the Authoring Model Declaration that differs  | backend | medium     | task_01                   |
| task_03 | Doctor warns about Claude auto-compact windows above the recommendation  | backend | medium     | task_01, task_02          |
| task_04 | Document the two Doctor checks in the skill and the glossary             | docs    | low        | task_01, task_02, task_03 |
| task_05 | Run the final QA gate                                                    | qa      | high       | task_04                   |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04 · 5 → task_05

## Named prerequisite: the review selection

The `review` selection is not part of this graph yet. The maintainer's
decision 01a252e5 of 2026-12-07 leaves the model and the effort of `review`
open until the review measurement (`references/review-measurement.md`, to be
recorded before the Run) compares `gpt-6.2-sol` at `low` with `gpt-6.1-terra`
at `medium` and `high`, and the maintainer chooses from its table.

- Evidence owner: the Supervisor.
- What it changes: after the maintainer chooses, the Supervisor amends
  `task_01` (its section "Named prerequisite: the review selection") with the
  chosen preferred and fallback selections, for the Recommended Profile, the
  Model Catalog descriptions, the model reference, the skill and guides that
  state the profile, and this repository's `review` profile in
  `.roundfixrc.yml`, and writes them into the TechSpec's first Surface
  Transcript. When the amendment does not fit `task_01`, the Supervisor adds
  one small Task that needs `task_01` and that `task_04` needs instead.
- The Run does not start before the choice is recorded in this Spec, as the
  Limits of `_authorization.md` say.

Rationale: the snapshot, the declaration comparison and the auto-compact check
are three slices, each with its own guide text; they run in series because
each re-records the Behavior Surface record and the two checks share the
Recommended Authoring Declaration's file and the Doctor guide. The skill and
glossary text of the two checks follows all three.
