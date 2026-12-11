---
status: approved
granted: 2026-12-10
action: write the waiting, context and delegation guidance of a supervising session into the Roundfix skill and the Baseline's autonomous-work module, the files derived from it and this repository's guide, and write the Roundfix skill text that states the Queue Wait, the Verification Rerun and the usage per stage
consuming: 0448-supervising-sessions-and-runs-spend-fewer-tokens
paths:
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/deliver.md
  - .agents/skills/roundfix/references/events.md
  - .agents/skills/roundfix/references/runs.md
  - .agents/skills/roundfix/references/review.md
  - .agents/skills/roundfix/references/spec-delivery.md
  - .agents/skills/roundfix/references/modes.md
  - .agents/skills/roundfix/references/implement.md
  - internal/baseline/assets/modules/autonomous-work.json
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - docs/agents/autonomous-work.md
  - docs/agents/setup-context.json
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0448

Granted on 2026-12-10 18:35 BRT by the maintainer's express authorization, DECISÃO DE MARCIO in ai-memory message `01a261e1-a4d2-7f20-86c5-861b15d8ce6b`, answering request `01a261dc-ec7e-7363-951a-b4fd398d6286`, relayed by the Praetor. The answer, verbatim: "1) Autorizar (Recomendado). 2) Manter e medir o droplet depois (Recomendado). 3) Cair abaixo de 256 mil (Recomendado)." Its scope, verbatim: "grave no _authorization.md da 0448 (approved, 10/12/2026, citando este pedido e esta mensagem) as operations implement, commit, push, pull_request e merge, exatamente nestes paths: […]. Junto vão os cinco comandos de regeneração declarados. Sem release." The grant covers the operations and the fourteen paths above and the five commands under `## Sanctioned regeneration`, and nothing else.

The maintainer decided the scope of the Spec on 2026-12-10 18:04 BRT (DECISÃO DE MARCIO, ai-memory message `01a261c4`, answering request `01a261c2`) and, on 2026-12-10 18:16 BRT (DECISÃO DE MARCIO `01a261cf`), that the Recommended Auto-Compact Window stays at 300,000 and that the pre-PR review records its token usage. Those decisions name no Governed Path and no operation, so they are not a grant.

The paths above are the Governed Paths the Spec touches, measured by the TechSpec on 2026-12-10 with `speccheck.GovernedPath` in a `go test -overlay` probe that wrote nothing to the repository. The probe read every file the Build Order names and every file that the two record commands, `make baseline-digests` and the Managed Refresh rewrote on a scratch copy holding an approximate edit:

- the Roundfix skill's `SKILL.md` pair, which gains the section for supervising sessions and whose version rises with every reference;
- the references that state the Delivery Queue, the Run Event Stream, the Run's report and the pre-PR review, and the three that describe how a session monitors a Run;
- the Baseline module that holds the Supervisor clause, the formatter golden and the profile digest pin that `make baseline-digests` rewrites from it;
- the two files of this repository that the Managed Refresh writes: the guide that carries the clause and the record of this repository's Baseline.

The `setup.md` reference is not in the list: the Recommended Auto-Compact Window does not change. Paths that are not Governed Paths are not bounded here: Go sources and tests, the user guide, the mirrors of the Roundfix skill references, `skills/testdata/owned-skill-versions.json`, `internal/baseline/module-versions.json`, the catalog snapshots and plan goldens under `internal/baseline/testdata/`, `docs/references/behavior-surfaces.json`, `docs/references/skill-coverage.json`, `.secondbrain-export`, `CONTEXT.md` and the decision records. `docs/references/coverage-record.json` is a Governed Path and is not in the list, because the Spec renames and removes no test.

The derived files were measured with an approximate edit. The Tasks measure them again on a scratch copy, as `docs/agents/specific-repository.md` requires, and a path that measure adds joins this list before the grant, or widens it before the Task that needs it.

## Sanctioned regeneration

Granted with the paths; each command below may write only its listed outputs, and the bytes are those the command produces.

```yaml
command: make skills-sync
outputs:
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/deliver.md
  - skills/roundfix/references/events.md
  - skills/roundfix/references/runs.md
  - skills/roundfix/references/review.md
  - skills/roundfix/references/spec-delivery.md
  - skills/roundfix/references/modes.md
  - skills/roundfix/references/implement.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/testdata/owned-skill-versions.json
```

```yaml
command: go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1
outputs:
  - internal/baseline/module-versions.json
  - internal/baseline/assets/modules/autonomous-work.json
```

```yaml
command: make baseline-digests
outputs:
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - internal/baseline/testdata/catalog.diagnostics.golden.json
  - internal/baseline/testdata/catalog.digest
  - internal/baseline/testdata/catalog.normalized.json
  - internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json
  - internal/baseline/testdata/plan-characterization/clean-adoption.golden.json
  - internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json
  - internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json
```

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
  - docs/references/skill-coverage.json
```

```yaml
command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text
outputs:
  - docs/agents/autonomous-work.md
  - docs/agents/setup-context.json
```

The sixth command, the Managed Refresh, was granted by the maintainer's answer to request `01a261f2-4eea-7e32-8122-ddd787644be7`, DECISÃO DE MARCIO in ai-memory message `01a26444-0cc6-7403-9c8c-e8081c71a840`: "Autorizar (Recomendado)", with the scope "acrescentar esse comando, com essas duas saídas, ao `## Sanctioned regeneration` do _authorization.md da 0448. Nenhum caminho novo, nenhuma operação nova."

## Limits

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, release, tag, `CHANGELOG.md` or version file changes, and no change of the user's Claude settings. No Governed Path beyond the list above.
