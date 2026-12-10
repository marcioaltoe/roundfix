---
status: approved
granted: 2026-12-10
action: keep a 512-byte floor for the Archive Record outcome and keep the record body byte for byte when the pull request is recorded, with the user guide's archive page and ADR-0247's amendment notice
consuming: 0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded
paths: []
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0445

Released by the Praetor on 2026-12-10 04:46 BRT, ai-memory message `01a25ee4`, under the maintainer's continuous-work decision of 2026-12-01 21:56 BRT, which lets the Praetor release the correction of a known defect up to its merge. The Praetor's words:

```text
Vale a regra do trabalho contínuo: DECISÃO de Marcio de 01/12/2026 21:56 BRT, com o Praetor liberando "até o merge" correção de defeito conhecido. Libero o PLANEJAMENTO, nesta ordem:
1. #1055: o registro de arquivo não cabe em 2048 bytes quando leva o override e o PR, e a re-renderização dá review-stale. É a raiz das paradas 3 e 5 da 0433 e destrava a cadeia. Entrada: write-techspec (bug fix), depois write-tasks.
```

The plan's Pull Request waits for the Praetor's "fechado" before it merges, and no `roundfix deliver start` runs before it. The Spec changes no Governed Path. Ordinary paths, such as Go sources and tests, the user guide and the ADRs, change as the Tasks declare.

## Sanctioned regeneration

The command below may write only its listed output; the bytes are those the command produces.

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
```

## Limits

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, Baseline asset, skill file, release, tag, `CHANGELOG.md` or version file changes. The Spec does not touch Spec 0433 or Specs 0438 to 0440, their branches or their worktrees.
