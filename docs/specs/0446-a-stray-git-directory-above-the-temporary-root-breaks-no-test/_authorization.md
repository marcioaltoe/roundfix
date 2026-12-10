---
status: approved
granted: 2026-12-10
action: make the archive and QA Report evidence checks skip a .git directory without HEAD above a folder outside Git, while a .git file or a .git directory with HEAD still refuses, and rename the pull request record proof test Spec 0445 left with an outdated name
consuming: 0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test
paths: []
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0446

Released by the Praetor on 2026-12-10 05:44 BRT, ai-memory message `01a25f1b`, under the maintainer's continuous-work decision of 2026-12-01 21:56 BRT, which lets the Praetor release the correction of a known defect up to its merge. The Praetor's words:

```text
O #1053 passa à frente do #1050 na sua fila de planos. É o que mais tem parado os QAs no droplet.
```

The plan's Pull Request waits for the Praetor's "fechado" before it merges, and no `roundfix deliver start` runs before it. The Spec changes no Governed Path. Ordinary paths, such as Go sources and tests, change as the Tasks declare.

## Limits

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, Baseline asset, skill file, release, tag, `CHANGELOG.md` or version file changes. The Spec does not touch Spec 0433 or Specs 0438 to 0440, their branches or their worktrees.
