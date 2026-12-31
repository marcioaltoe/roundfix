---
schema: spec-tasks/v1
spec: 0440-runs-close-clean-on-the-first-attempt
requires: [0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends, 0439-runs-finish-clean-and-fast]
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
      needs: [task_02]
    - id: task_04
      file: task_04.md
      needs: [task_03]
    - id: task_05
      file: task_05.md
      needs: [task_04]
---

# Tasks — A Task turn runs the Hand-Back Check, a Result Gap does not settle completed, and a failing integrated tree returns to a Task

| id      | title                                                                                                    | type    | complexity | needs   |
| ------- | -------------------------------------------------------------------------------------------------------- | ------- | ---------- | ------- |
| task_01 | A repository declares its Hand-Back Check as a Baseline decision, and this repository declares its own   | backend | high       | —       |
| task_02 | The Agent runs the Hand-Back Check before it hands back, and the settlement event records its outcome    | backend | high       | task_01 |
| task_03 | A Result Gap returns in the one repair and settles the Task failed with a decision line when it remains  | backend | high       | task_02 |
| task_04 | A failing Integrated Repository Verification returns the last integrated Task through a Return Commit    | backend | high       | task_03 |
| task_05 | Run the final QA gate                                                                                    | qa      | high       | task_04 |

Waves: 1 → task_01 · 2 → task_02 · 3 → task_03 · 4 → task_04 · 5 → task_05

task_01 to task_04 are Build Order steps 1 to 4 of the TechSpec, and task_05 is step 5. The steps run in series, as the Build Order states: task_02, task_03 and task_04 each change the `implement-task` skill or the Roundfix skill, whose version rises in each, and the Task prompt, the repair prompt or the Daemon's settlement; task_02 also rewords the two Baseline clauses task_01's catalog edit records. Each Task is one context that pays its own verification: the Baseline decision, the turn's check, the Result reader and the return of an integrated tree.

`requires` names Spec 0438 and the first Spec of Idea 0439, `0439-runs-finish-clean-and-fast`: the maintainer's queue order `01a25bbc-3498` and the Limits of `_authorization.md` place this Spec after both, and both change files this Spec changes: each changes the Roundfix skill, and Spec 0439 also changes the Task engine. Neither changes the `implement-task` skill or the decision lines of `roundfix deliver status`: the Decision Needed Lines of Tasks print there since Spec 0426, and the maintainer's decision 160 of 2026-12-13 (ai-memory 01a2704b-20f9) deferred the QA Report's lines from Spec 0438. Every Task edits the text it finds on its own base and names the next version, never a number.
