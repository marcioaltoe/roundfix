---
schema: spec-tasks/v1
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
requires: []
qa: task_04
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
      needs: [task_03]
---

# Tasks — The queue parks an item by hand, the review reads no-defect notes, and an idle turn ends

| id      | title                                                                                          | type    | complexity | needs            |
| ------- | ---------------------------------------------------------------------------------------------- | ------- | ---------- | ---------------- |
| task_01 | The pre-PR review records no-defect entries and notes after a leading verdict as Review Notes  | backend | medium     | —                |
| task_02 | An idle Agent turn ends as runtime infrastructure, and the QA Report's decision lines reach the status view | backend | high | task_01 |
| task_03 | A Supervisor holds one queue item with deliver park, and a stop names what it interrupted      | backend | high       | task_01, task_02 |
| task_04 | Run the final QA gate                                                                          | qa      | high       | task_03          |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04

Each implementation Task is one step of the TechSpec's Build Order, in its order. The graph is a line: every step changes `CONTEXT.md`; steps 1 and 3 both change the Roundfix skill's `SKILL.md` pair, the owned skill version record and the Behavior Surface record; and step 3 documents the idle park and the QA decision lines that step 2 builds. The QA decision lines join the Idle Turn step because both change the Daemon and the delivery workflow; alone they would not earn a verification cycle.

`requires` is empty: by the maintainer's decision `01a25b18` the Spec is queued after Specs 0437 and 0432 merge and before Spec 0433. Spec 0432 also changes the Roundfix skill's `SKILL.md` pair, the owned skill version record, `CONTEXT.md` and the Behavior Surface and Skill Coverage records; Spec 0436 also changes the delivery workflow, the QA settlement, the Park Class, the deliver reference and guide and the same records. They rebase on each other's change when they settle.
