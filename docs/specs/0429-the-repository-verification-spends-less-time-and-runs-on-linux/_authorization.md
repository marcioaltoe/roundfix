---
status: approved
granted: 2026-12-07
action: make the repository's own verification spend less time on the same tests, and make the Makefile's format recipes work on Linux
consuming: 0429-the-repository-verification-spends-less-time-and-runs-on-linux
paths:
  - Makefile
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0429

Approved by the maintainer on 2026-12-07 17:59 BRT, "Liberada a fila de implementações, correções e releases para o roundfix" (ai-memory message `01a2524d-c697-7a30-ba9b-a06d3f4e07ef`, verbatim in `references/sources.md` section 1), which names the fmt-check correction, with the decision `01a25219-5bad-7e11-94a9-ee76d90a7f12` of 17:01 BRT that asks for this Spec. `Makefile` changes only in its `fmt` and `fmt-check` recipes.

## Limits

No release, tag or npm publication in this Spec. The Run executes on the droplet, never on the mini.
