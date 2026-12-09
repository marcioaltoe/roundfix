---
schema: spec-tasks/v1
spec: 0441-a-paused-item-loses-no-settled-task
requires: [0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends, 0439-runs-finish-clean-and-fast, 0440-runs-close-clean-on-the-first-attempt]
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
      needs: [task_01]
    - id: task_04
      file: task_04.md
      needs: [task_02, task_03]
    - id: task_05
      file: task_05.md
      needs: [task_04]
---

# Tasks — A stopped or held Delivery Queue item loses no settled Task

| id      | title                                                                                         | type    | complexity | needs            |
| ------- | --------------------------------------------------------------------------------------------- | ------- | ---------- | ---------------- |
| task_01 | The Queue Owner keeps what an interrupted or stopped Run settled                              | backend | high       | —                |
| task_02 | roundfix deliver stop keeps the settled Tasks, and status names the Task an item resumes at   | backend | high       | task_01          |
| task_03 | The store keeps a Hold Request and the Queue Owner honours it at the Task boundary            | backend | high       | task_01          |
| task_04 | A Supervisor holds a running item with roundfix deliver park and sees the pending hold        | backend | high       | task_02, task_03 |
| task_05 | Run the final QA gate                                                                         | qa      | high       | task_04          |

Waves: 1 → task_01 · 2 → task_02, task_03 · 3 → task_04 · 4 → task_05

Each implementation Task is one step of the TechSpec's Build Order, in its order, and the edges are the Build Order's. Steps 2 and 3 share no declared file: step 2 changes the deliver command and its documentation, step 3 the store and the Delivery Engine. Step 4 needs both, because the park writes the Hold Request of step 3 and the stop line of a pending hold extends the line of step 2. Steps 1 and 4 both change `CONTEXT.md`, and steps 2 and 4 both change the deliver reference, its mirror, the guide, the `SKILL.md` pair and the two records, so they run in series.

`requires` names three Specs, and each merges before a Run of this one starts:

- Spec 0438: every implementation Task builds on its `BlockerHeld`, `ParkClassHeld`, `HoldDeliveryQueueItem`, `roundfix deliver park` and the stop lines, and Task 04 amends its ADR-0472 and moves two of its Surface Transcript tests.
- Spec 0439 A: it changes `CandidateRunner.RunSpec`, the production runner in `internal/cli/deliver_workflow.go` and the wait in `internal/delivery/engine.go`, the two files Tasks 01 and 03 change and the runner the engine tests fake.
- Spec 0440 B: it gives the carry rule in `internal/cli/carryforward.go` the Return Commit of ADR-0483. Every carry of this Spec goes through that rule, and Tasks 01 and 02 test it at the hold, before a Run and at the stop.

The maintainer's queue decision `01a25bbc-3498` places this Spec after 0440 B and before 0444; the manifest now states that order, as the Praetor's plan review of 2026-12-09 asked in ai-memory `01a25c45-ba19`, so this Spec cannot run on a main that lacks either Spec.
