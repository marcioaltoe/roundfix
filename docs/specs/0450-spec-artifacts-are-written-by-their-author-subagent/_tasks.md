---
schema: spec-tasks/v1
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
qa: task_12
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
    - id: task_06
      file: task_06.md
      needs: [task_02]
    - id: task_07
      file: task_07.md
      needs: [task_05]
    - id: task_08
      file: task_08.md
      needs: [task_07]
    - id: task_09
      file: task_09.md
      needs: [task_08]
    - id: task_10
      file: task_10.md
      needs: [task_09]
    - id: task_13
      file: task_13.md
      needs: [task_10]
    - id: task_14
      file: task_14.md
      needs: [task_13]
    - id: task_15
      file: task_15.md
      needs: [task_06, task_13, task_14]
    - id: task_16
      file: task_16.md
      needs: [task_15]
    - id: task_17
      file: task_17.md
      needs: [task_15]
    - id: task_18
      file: task_18.md
      needs: [task_17]
    - id: task_19
      file: task_19.md
      needs: [task_04, task_05, task_06, task_10, task_16, task_18]
    - id: task_20
      file: task_20.md
      needs: [task_17, task_18, task_19]
    - id: task_21
      file: task_21.md
      needs: [task_06, task_16, task_19]
    - id: task_12
      file: task_12.md
      needs: [task_06, task_10, task_13, task_14, task_15, task_16, task_17, task_18, task_19, task_20, task_21]
---

# Tasks — Spec artifacts are written by their Author Subagent

| id      | title                                                                      | type    | complexity | needs            |
| ------- | -------------------------------------------------------------------------- | ------- | ---------- | ---------------- |
| task_01 | Decide one tool call on an Authoring Artifact                              | backend | medium     | —                |
| task_02 | Refuse the session's write with roundfix hook authoring-write              | backend | high       | task_01          |
| task_03 | Edit the guard's entry in a settings file without touching other bytes     | backend | medium     | task_01          |
| task_04 | Install and remove the guard's entry with the skills installation          | backend | high       | task_02, task_03 |
| task_05 | Report a missing guard entry in the Doctor Command                         | backend | medium     | task_04          |
| task_06 | Keep the opt-in Run Exemption Proof and record its deferral                | test    | medium     | task_02          |
| task_07 | Route every authoring phase through its Author Subagent in the skills      | docs    | high       | task_05          |
| task_08 | Route the session's records and plan corrections through an Author Subagent | docs   | medium     | task_07          |
| task_09 | Route a Task's execution record and Verification fixes through an Author Subagent | docs | medium | task_08          |
| task_10 | State the rule in the Baseline and refresh this repository's guides        | docs    | high       | task_09          |
| task_13 | Correct who writes Authoring Artifacts in the skills and guides            | docs    | medium     | task_10          |
| task_14 | Keep the guard bound to the governing project and its current settings     | backend | high       | task_13 |
| task_15 | Keep installed author instructions consistent with the activation prerequisites | backend | high | task_06, task_13, task_14 |
| task_16 | Check the Baseline rule version and native tool evidence                     | test    | high       | task_15          |
| task_17 | Preserve shared settings and resolve equivalent checkout paths              | backend | high       | task_15          |
| task_18 | Serialize Claude settings writers on Windows                               | backend | high       | task_17          |
| task_19 | Defer the Authoring Write Guard during project skills installation          | backend | high       | task_04, task_05, task_06, task_10, task_16, task_18 |
| task_20 | Bind Claude settings writes to the locked root and validate effective policy | backend | high | task_17, task_18, task_19 |
| task_21 | Validate native tool paths and final diffs in the Run Exemption Proof | test | high | task_06, task_16, task_19 |
| task_12 | Run the final QA gate                                                      | qa      | high       | task_06, task_10, task_13, task_14, task_15, task_16, task_17, task_18, task_19, task_20, task_21 |

Waves: 1 → task_01 · 2 → task_02, task_03 · 3 → task_04, task_06 · 4 → task_05 · 5 → task_07 · 6 → task_08 · 7 → task_09 · 8 → task_10 · 9 → task_13 · 10 → task_14 · 11 → task_15 · 12 → task_16, task_17 · 13 → task_18 · 14 → task_19 · 15 → task_20, task_21 · 16 → task_12

Tasks 14 and 15 retain the first Codex review (gZdT1M, 2026-12-13) and its evidence. Task 11 stays retired and reserved.

Codex round 2 of 2026-12-13 reviewed `f75cf91b3335c5a56b46aff62a4a906a62968312`. Task 16 covers F1 and F2. Task 17 covers F4, F5 and F6. Their ordinary interfaces are disjoint. The [QA report at d7b99217](qa/qa-report-2026-12-13-04.md) observed F4 exclusion on Linux only. Task 18 completes the Windows portion of that same review finding within Task 17's scope. The [QA report at 081a2726](qa/qa-report-2026-12-13-05.md) records the subsequent declared partial and leaves native Windows exclusion unproved.

Decision 125 approved planning alone. Decisions 129 and 132 covered Task 19 and its derived record. The disposition of `f75cf91b:F3` as fixed by Task 19 at `79563739` stands. Preserve its grant ancestry and the [qualifying declared partial](qa/qa-report-2026-12-13-06.md) at `3dd92fbf` as history.

Decision 144 (Marcio, 2026-12-13 11:13 BRT) covers the [Codex Correction Review](_techspec.md#decision-144-scope-and-finding-identities) of `3dd92fbf` over `a809e0c8`. Task 19 is the common starting point for one Run with two independent corrections. Task 20 addresses `3dd92fbf:F1` and `3dd92fbf:F2`. Task 21 addresses `3dd92fbf:F3` and `3dd92fbf:F4`. Task 12 addresses `3dd92fbf:F5` with three fresh route rows after both settle.

With both edges in place the Supervisor reopens the gate through `roundfix reopen --spec 0450-spec-artifacts-are-written-by-their-author-subagent`. Before the Run, check the committed plan with `roundfix spec check 0450-spec-artifacts-are-written-by-their-author-subagent --strict --run-verification`. Require each new command to fail on its own unchanged subject. Keep queue order and every gate. The Supervisor binds each standing finding to its actual fix commit and fresh evidence, including the new QA Report commit for F5. The two rounds and one Correction Review are spent. Record any `ceiling-closed` outcome without a reset, further round or automatic dismissal.

[Repository activation](references/repository-activation.md) remains outside this graph. The Supervisor owns the real Run Exemption Proof from 2026-12-14 BRT onward. Success leaves deferral in place. Lifting it and writing the guard through either route require separate express activation authority. Decision 129 grants no release.
