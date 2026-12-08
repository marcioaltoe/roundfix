---
status: approved
granted: 2026-12-07
action: make the repository's own verification spend less time on the same tests, and make the Makefile's format recipes work on Linux
consuming: 0429-the-repository-verification-spends-less-time-and-runs-on-linux
paths:
  - Makefile
  - docs/agents/setup-context.json
precondition_repairs:
  - task_02
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0429

Approved by the maintainer on 2026-12-07 17:59 BRT, "Liberada a fila de implementações, correções e releases para o roundfix" (ai-memory message `01a2524d-c697-7a30-ba9b-a06d3f4e07ef`, verbatim in `references/sources.md` section 1), which names the fmt-check correction, with the decision `01a25219-5bad-7e11-94a9-ee76d90a7f12` of 17:01 BRT that asks for this Spec. `Makefile` changes only in its `fmt` and `fmt-check` recipes.

Amended 2026-12-07: `precondition_repairs` names task_02, the Task that fixes the Makefile's format recipes, because the repository Verification is red on Linux at `make fmt-check` before it lands; no path or operation is added.

Amended 2026-12-08, granted by the maintainer at 07:34 BRT, "Sim (Recomendado)" (ai-memory message `01a25537-c8d9-7cf1-97a7-f6fb421cb6bf`, answering request `01a25367-639d-7800-98a2-f39585f8bf30`; scope: `docs/agents/setup-context.json` only as the output of the regeneration below, restricted to the two `declarationDigest` values and `roundfixVersion`): the Setup Manifest `docs/agents/setup-context.json` records the digest of `Makefile` for the two verification commands, so the Makefile change of task_02 must regenerate it with the Baseline update; only the bytes that command produces change there: the two `declarationDigest` values of `Makefile` and `roundfixVersion` (measured on the droplet on 2026-12-07 with a probe Makefile change).

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces.

```yaml
command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --yes
outputs:
  - docs/agents/setup-context.json
```

## Limits

No release, tag or npm publication in this Spec. The Run executes on the droplet, never on the mini.
