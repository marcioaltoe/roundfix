---
status: approved
granted: 2026-12-10
action: run the repository Verification at settlement after a declared Verification failure and label each failure's origin in the one repair prompt, with ADR-0159's amendment notice
consuming: 0447-the-repository-verification-runs-after-a-declared-verification-failure
paths: []
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0447

Released by the Praetor on 2026-12-10 06:15 and 06:24 BRT, ai-memory messages `01a25f39` and `01a25f3f`, under the maintainer's continuous-work decision of 2026-12-01 21:56 BRT and the maintainer's rules of 2026-11-25 and 2026-11-30 on ADRs that block a plan. The Praetor's words:

```text
DECIDIDO (Praetor, modo ausente): opção 1, a emenda estreita.
1. A ADR nova emenda a ADR-0159 só para a Verification do repositório no fechamento: ela roda mesmo depois de uma linha declarada falhar. As linhas declaradas continuam parando na primeira falha, `independent` mantém o significado, e o reparo continua sendo um só (ADR-0038).
```

The plan's Pull Request waits for the Praetor's "fechado" before it merges, and no `roundfix deliver start` runs before it. The Spec changes no Governed Path. Ordinary paths, such as Go sources and tests and the ADRs, change as the Tasks declare.

## Limits

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, Baseline asset, skill file, release, tag, `CHANGELOG.md` or version file changes. The Spec does not touch Spec 0433 or Specs 0438 to 0440, their branches or their worktrees.
