---
schema: spec-tasks/v1
spec: 0444-an-amended-plan-resumes-delivery
requires: [0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends, 0441-a-paused-item-loses-no-settled-task]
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
      needs: [task_02]
    - id: task_05
      file: task_05.md
      needs: [task_03, task_04]
---

# Tasks — A Delivery Retry resumes delivery after the plan was amended

| id      | title                                                                                          | type    | complexity | needs            |
| ------- | ---------------------------------------------------------------------------------------------- | ------- | ---------- | ---------------- |
| task_01 | A Delivery Retry carries each Run's settled prefix, and a Fresh Retry carries nothing           | backend | high       | —                |
| task_02 | A Delivery Retry brings the Spec's plan with a Plan Sync and checks an amended plan before the Run | backend | high       | task_01          |
| task_03 | A retry after progress is not counted, and roundfix deliver limits sets the retry limit         | backend | high       | task_01, task_02 |
| task_04 | The routing and autonomous-work guides state the Plan Amendment route through the Baseline     | docs    | medium     | task_02          |
| task_05 | Run the final QA gate                                                                          | qa      | high       | task_03, task_04 |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03, task_04 · 4 → task_05

Each implementation Task is one step of the TechSpec's Build Order, in its order, and the edges are the Build Order's. Steps 1 to 3 change the same path of `(*Engine).Retry`, the store's retry write, the retry printers, the `deliver` reference with its mirror, the user guide's `deliver` page, the `SKILL.md` pair, the skill version and Behavior Surface records and `CONTEXT.md`, so they run in series. Step 4 changes only the Baseline module sources, the guides they generate and the Baseline's derived records, and shares no declared file with step 3, so the two run in one Wave.

`requires` names Spec 0438 and Spec 0441, which merge first in the maintainer's queue order `01a25bbc-3498`. Spec 0438 delivers the `held` Park Class at the two count sites task_03 changes. Spec 0441 delivers the queue's own carry through `deliveryCarryForwardRuns`, the selector task_01 extends with the left-out Runs, and rewrites the **Task Carry-Forward** entry, the `deliver` reference and the `SKILL.md` pair this Spec writes on. Spec 0441 requires Spec `0439-runs-finish-clean-and-fast` and Spec `0440-runs-close-clean-on-the-first-attempt`, so the Return Commit of ADR-0483, which task_01 carries with the prefix, and the reclaim of ADR-0477, which task_01 makes in a Fresh Retry, are on the Delivery Base through Spec 0441 and need no entry here, as the Praetor's plan review `01a25c45-ba19` settled.
