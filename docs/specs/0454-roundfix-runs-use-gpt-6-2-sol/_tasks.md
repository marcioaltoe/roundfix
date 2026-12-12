---
schema: spec-tasks/v1
spec: 0454-roundfix-runs-use-gpt-6-2-sol
requires:
  - 0436-the-qa-verdict-covers-what-a-run-can-reach
  - 0453-codex-keeps-the-selected-effort-after-session-replacement
qa: task_02
graph:
  nodes:
    - id: task_01
      file: task_01.md
      needs: []
    - id: task_02
      file: task_02.md
      needs: [task_01]
---

# Tasks — Roundfix Runs use GPT-6.2 Sol

| id | title | type | complexity | needs |
| --- | --- | --- | --- | --- |
| task_01 | Select GPT-6.2 Sol for Roundfix implementation | infra | low | — |
| task_02 | Run the final QA gate | qa | low | task_01 |

Waves: 1 → task_01 · 2 → task_02

## Outside-evidence acceptance

| Acceptance row | Source | QA |
| --- | --- | --- |
| Implementation selections match the shipped Recommended Profile | [2026-12-09 Current shipped snapshot](../../references/model-selection.md#current-shipped-snapshot) | Compare the seven Project Config tuples and the review pair in the checkout with the shipped table. Use the full profile test to confirm how the file loads. |

## Supervisor delivery

Deliver in order: 0436, then 0453, then 0454. Use the Supervisor's manual delivery path for 0454. The 0453 prerequisite enforces the recorded delivery order because its plan was ready first.

Before starting 0454, run `git fetch origin main`, then read both Archive Records from the refreshed `origin/main` tree with `git show origin/main:docs/history/specs/0436-the-qa-verdict-covers-what-a-run-can-reach.md` and `git show origin/main:docs/history/specs/0453-codex-keeps-the-selected-effort-after-session-replacement.md`. Confirm that both dispositions record normal delivery. Hold 0454 if either record is missing, marked `cancelled`, or otherwise undelivered.

Before merge, the Supervisor runs the entire `TestRepositoryProfilesFollowTheRecommendedProfile` and `roundfix profiles validate` against the identical current Pull Request head. Both must pass. Record both results and the head commit on that Pull Request, then merge using the proven SHA as the expected head. If the head changes, repeat both commands on the new head and refresh the record. The existing review, Complete Suite Run, and required Pull Request checks apply.
