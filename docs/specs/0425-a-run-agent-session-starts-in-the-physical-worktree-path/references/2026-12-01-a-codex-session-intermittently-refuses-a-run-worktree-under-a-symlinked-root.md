---
type: fix
status: promoted
created: 2026-12-01
spec: 0425-a-run-agent-session-starts-in-the-physical-worktree-path
reason: null
---

# A Codex session intermittently refuses a Run Worktree under a symlinked root

## Symptom

On 2026-12-01, `task_04` of Spec 0422 (`type: docs`) ran on the docs profile, codex `gpt-6.1-terra`/high, with the working directory `/Users/marcio/.roundfix/worktrees/roundfix-deliver-0422-…/run_20261201T233608Z_0e328f8b10293e9d`. On this machine `~/.roundfix/worktrees` is a symlink to `/Volumes/Brain-SSD/cache/.roundfix/worktrees`. The Agent changed nothing and answered, in both prompts: "The command executor rejected the workspace because its writable root contains the symlinked component `/Users/marcio/.roundfix/worktrees`." The Task failed its Verification, and the item parked `run-unresolved`.

The next Run, `run_20261202T004516Z_8e37d2ed538c2a2d`, used the same model and the same kind of symlinked working directory, and the session worked. The failure is therefore intermittent and not tied to a tier or a model. This repository configures no Light Tier. The Supervisor's Correction C2, which moved the Task from `complexity: low` to `medium`, did not change the selected profile and did not cause the second session to work.

## Expected

A Run Worktree's path is resolved to its physical path before an Agent session receives it as its working directory and writable root, so that an executor that refuses symlinked components cannot refuse it, intermittently or not.

## Source

Observed by the Supervisor of Spec 0422 on 2026-12-01. Codex sessions `rollout-2026-12-01T21-38-25-01a23430` (refused) and `rollout-2026-12-01T21-45-27-01a23436` (worked), Codex CLI 0.172.0. Corrected on 2026-12-02 after the comparison of the two sessions. Nature: measured.
