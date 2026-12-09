---
schema: spec-tasks/v1
spec: 0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units
requires: []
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

# Tasks — implement-task bounds only Governed Paths and checks whole test units

| id      | title                                                                         | type | complexity | needs   |
| ------- | ----------------------------------------------------------------------------- | ---- | ---------- | ------- |
| task_01 | The Task skills bound only Governed Paths and hand back after whole test units | docs | medium     | —       |
| task_02 | Run the final QA gate                                                         | qa   | high       | task_01 |

Waves: 1 → task_01 · 2 → task_02

The whole fix is Build Order step 1: the passages of two skills, the phrases one contract test pins in them, two version raises and the record. Each piece is too small to earn its own verification cycle, and the pieces share the version record and the contract test, so they are one Task. task_02 is Build Order step 2.

`requires` is empty: by the maintainer's decision of 2026-12-09 08:04 BRT (01a25a79) this Spec is delivered first, before Specs 0432 to 0436. Specs 0434 and 0436 also change the `write-tasks` skill and the owned skill version record; they rebase on this Spec's change when they settle.
