---
schema: spec-tasks/v1
spec: 0425-a-run-agent-session-starts-in-the-physical-worktree-path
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

# Tasks — A Run Agent session starts in the physical worktree path

| id      | title                                                              | type    | complexity | needs   |
| ------- | ------------------------------------------------------------------ | ------- | ---------- | ------- |
| task_01 | Every acpx invocation receives the physical session directory      | backend | medium     | —       |
| task_02 | Run the final QA gate                                              | qa      | high       | task_01 |

Waves: 1 → task_01 · 2 → task_02

The graph follows `_techspec.md` → Build Order one step per Task.
