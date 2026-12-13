---
schema: spec-tasks/v1
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
requires: [0453-codex-keeps-the-selected-effort-after-session-replacement]
qa: task_05
graph:
  nodes:
    - id: task_01
      file: task_01.md
      needs: []
    - id: task_05
      file: task_05.md
      needs: [task_01]
---

# Tasks — Review Notes

| id | title | type | complexity | needs |
| --- | --- | --- | --- | --- |
| task_01 | The pre-PR review records no-defect entries and notes after a leading verdict as Review Notes | backend | medium | — |
| task_05 | Run the final QA gate | qa | high | task_01 |

Waves: 1 → task_01 · 2 → task_05.

Decision 161 requires 0453 to merge before this delivery. Revalidate the existing Task 01 settlement from `60b40976` on the effective Delivery Base; its pending status in this planning branch is unchanged. The configured official pre-PR review follows terminal QA.

Decision 160 holds the former Tasks 02–04 outside this graph. Their exact original files and pending statuses remain in Git at the following full commit/path locators:
- `58f01c5efb70755abf19ba90f84b08a9193352b4:docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/task_02.md`
- `58f01c5efb70755abf19ba90f84b08a9193352b4:docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/task_03.md`
- `58f01c5efb70755abf19ba90f84b08a9193352b4:docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/task_04.md`
