---
schema: roundfix/archive-record/v1
spec: 0425-a-run-agent-session-starts-in-the-physical-worktree-path
title: A Run Agent session starts in the physical worktree path
status: archived
created: "2026-12-02"
archived: "2026-12-03"
disposition: partial
source: docs/specs/0425-a-run-agent-session-starts-in-the-physical-worktree-path
source_revision: 7250a059a0519a5d1e3d4e56e4a14c206d2fb468
qa_task: task_02
qa_report: qa-report-2026-12-03.md
qa_verdict: partial
unproven: []
adrs:
  - ADR-0268
sources: []
regeneration: []
promoted: []
pull_request: "986"
type: fix
---

# A Run Agent session starts in the physical worktree path

Every Agent session of a Run receives its working directory with the spelling of the configured Worktree Root. On the operator's machine that root, `~/.roundfix/worktrees`, is a symlink to the external disk. Two failures follow. A Codex session once refused the Run Worktree because its writable root held a symlinked component, and the next session on the same model worked. The ai-memory server, which inspects the working directory of every hook event, logged 1,422 failures in one day from Run Worktrees and restarted 10 times. After this Spec, every Agent session receives the physical path of its working directory, with every symlink resolved, and every Agent session Roundfix starts carries `ROUNDFIX_RUN_ID`, the marker the operator's hooks skip, the pre-PR review, archive and other sessions outside a Run included. The worktrees, the symlink, the configured location and every recorded path stay as they are.
