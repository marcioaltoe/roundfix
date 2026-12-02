---
status: approved
granted: 2026-12-02
action: hand every Agent session the physical path of its working directory, leaving the Run Worktree location, its symlink and every recorded path unchanged
consuming: 0425-a-run-agent-session-starts-in-the-physical-worktree-path
paths: []
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0425

Approved by the maintainer on 2026-12-02 12:15 BRT, "Sim, até o merge (Recomendado)" (ai-memory message `01a23750-edbb-76f1-a6e9-1d22a928bd03`, verbatim in `references/sources.md` section 1).

## Limits

The Run Worktrees stay on the external disk, and the `~/.roundfix/worktrees` symlink and the configured location do not change. No Governed Path, no ADR, no release, no deploy. The queue starts after Spec 0424.
