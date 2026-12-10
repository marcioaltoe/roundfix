---
schema: spec-tasks/v1
spec: 0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test
requires: [0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded]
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

# Tasks — A stray .git directory above the temporary root breaks no test

| id      | title                                                                         | type    | complexity | needs   |
| ------- | ----------------------------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | The archive and QA evidence checks read a .git entry as Git does              | backend | low        | —       |
| task_02 | Run the final QA gate                                                         | qa      | medium     | task_01 |

Waves: 1 → task_01 · 2 → task_02

One implementation Task: the three checks are the same loop in one package, with one helper and one test; the rename of a pull request record test that Spec 0445 left with an outdated name, which the Praetor asked to join this Spec (ai-memory `01a25f30`), is too small for a Task of its own. `requires` names Spec 0445, whose delivery changes that test; the Spec waits for the Praetor's "fechado" and the queue order the Praetor sets.
