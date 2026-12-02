---
type: fix
status: open
created: 2026-12-01
spec: null
reason: null
---

# The light-tier Codex executor refuses a Run Worktree under a symlinked root

## Symptom

On 2026-12-01, `task_04` of Spec 0422 (`type: docs`, `complexity: low`) ran on the light tier, codex `gpt-6.1-terra`/high. The Agent changed nothing and answered, in both prompts: "The command executor rejected the workspace because its writable root contains the symlinked component `/Users/marcio/.roundfix/worktrees`." On this machine `~/.roundfix/worktrees` is a symlink to `/Volumes/Brain-SSD/cache/.roundfix/worktrees`. `task_01` to `task_03` of the same Run used the standard tier, codex `gpt-6.1-sol`/high, and worked in the same Run Worktree. The Task failed its Verification, and the item parked `run-unresolved`. The Supervisor moved the Task to `complexity: medium` (Correction C2, class `environment`), and the retry passed.

## Expected

A Run Worktree's path is resolved to its physical path before an Agent session receives it as its working directory and writable root, so that an executor that refuses symlinked components works on every tier. Otherwise, the preflight names the symlink before any Run starts.

## Source

Observed by the Supervisor of Spec 0422 on 2026-12-01: Run `run_20261201T233608Z_0e328f8b10293e9d`, Codex session `rollout-2026-12-01T21-38-25-01a23430`, Codex CLI 0.172.0. Nature: measured.
