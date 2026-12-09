---
schema: spec-tasks/v1
spec: 0439-runs-finish-clean-and-fast
requires: [0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends]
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
      needs: [task_01]
    - id: task_05
      file: task_05.md
      needs: [task_03, task_04]
    - id: task_06
      file: task_06.md
      needs: [task_05]
---

# Tasks — A Run records where its time goes, and one report shows it per repository and per machine

| id      | title                                                                                         | type    | complexity | needs            |
| ------- | --------------------------------------------------------------------------------------------- | ------- | ---------- | ---------------- |
| task_01 | The Run Database keeps a Run Time Ledger with a writer that never blocks, and a Machine Label | data    | high       | —                |
| task_02 | The Daemon records the in-Run spans of kinds 3 to 8                                           | backend | high       | task_01          |
| task_03 | A Run's start records its origin, its Run Slot Wait and its profile proofs                    | backend | high       | task_01, task_02 |
| task_04 | The Delivery Report figures are built from ledger rows and rendered as text and JSON          | backend | high       | task_01          |
| task_05 | roundfix runs report prints the Delivery Report, documented in the guide and the skill        | backend | high       | task_03, task_04 |
| task_06 | Run the final QA gate                                                                         | qa      | high       | task_05          |

Waves: 1 → task_01 · 2 → task_02, task_04 · 3 → task_03 · 4 → task_05 · 5 → task_06

task_01, task_02 and task_03 are Build Order steps 1, 2 and 3. Build Order step 4 is cut in two: task_04 is the pure `internal/deliveryreport` package, which needs only the row types of task_01 and runs beside task_02, and task_05 is the command, its four Surface Transcripts and every Governed Path. Step 4 as one Task would hold the whole figure computation, a command and seven documentation files in one session; the cut keeps each Task to one context and lets the computation run in wave 2. task_05 needs task_03 because its documentation describes what task_02 and task_03 record.

`requires` names Spec 0438: the operative authorization record says the Run executes after Spec 0438 merges, and the maintainer's queue order `01a25bbc-3498` puts this Spec after it. The schema version rises by one from the version on the Delivery Base, so a Spec that merges first with its own schema bump moves the number without changing the plan.
