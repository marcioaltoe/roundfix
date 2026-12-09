---
status: approved
granted: 2026-12-09
action: carry the Tasks settled before the first refused one on a Delivery Retry, add the Fresh Retry, accept a Plan Amendment on the Item Branch with a Delivery Revalidation before the Run, bring the plan of the default branch onto the Item Branch with a Plan Sync, leave a retry that follows progress out of the retry count, add roundfix deliver limits, and write the Roundfix skill text and the two Baseline-owned guides that describe them
consuming: 0444-an-amended-plan-resumes-delivery
paths:
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/deliver.md
  - docs/agents/spec-routing.md
  - docs/agents/autonomous-work.md
  - docs/agents/setup-context.json
  - internal/baseline/assets/modules/spec-workflow.json
  - internal/baseline/assets/modules/autonomous-work.json
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0444

Approved by the Praetor within the maintainer's decision of 2026-12-09 `01a25bd9-fda4` (2/2: the amendment goes on the Item Branch by default, with the rule in `docs/agents/spec-routing.md`), ai-memory message `01a25bf8-806f-76a2-ab7d-0a3d55ee0bf3`, answering the request `01a25bf6-0042-7f92-9e03-5a23309a4762`. Verbatim:

```text
Opção 1 FECHADA pelo Praetor, dentro da DECISÃO DE MARCIO 01a25bd9-fda4 (2/2: emenda no branch do item como padrão, "regra em docs/agents/spec-routing.md"): levar a regra ao Baseline é como ela chega escrita nos guias, sem contradição com o autonomous-work.md, e aos projetos na parada combinada.
alcance: os 11 caminhos listados na 01a25bf6 (skill roundfix ×2, references/deliver.md, docs/agents/spec-routing.md, docs/agents/autonomous-work.md, docs/agents/setup-context.json, os 2 módulos e o perfil standard-typescript-monorepo do Baseline, e os 2 golden de formatter-fixtures) e as 6 regenerações na ordem dada (record-module-versions, make baseline-digests, baseline update --repo . --no-skills --yes, make skills-sync, record-skill-versions, record-skill-coverage). Operações implement, commit, push, pull_request e merge, sem release. Spec 0444-an-amended-plan-resumes-delivery, até o merge. Nada em Makefile, CI, go.mod ou lint.
Os desvios a), b) e c) da TechSpec: de acordo.
```

The maintainer authorized the delivery queue, implementations and their merges on 2026-12-07 (DECISÃO DE MARCIO `01a2524d`) and Specs running one after another on the droplet on 2026-12-08 07:42 BRT (DECISÃO DE MARCIO `01a2553e`). No release is authorized here; a release goes by its own decision request.

The paths above are the Governed Paths the TechSpec measured with `speccheck.GovernedPath` on 2026-12-09, at the head of the plan branch, over every file its Build Order names: the Roundfix skill's `deliver` reference, which states the queue commands; the `SKILL.md` pair whose version rises with it; the routing guide and the autonomous-work guide, which state the route of a Plan Amendment, with the Setup Manifest that records their digests; and the Baseline sources those two guides are written from, which are the two module files, the profile that holds the golden digest and the two golden guides. Ordinary paths that are not Governed Paths are not bounded here: Go sources and tests, the user guide, the skill mirror of the reference, the Skill Coverage Map, the Behavior Surface record, the Baseline's module version record and test data, `.secondbrain-export`, `CONTEXT.md` and the decision records.

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces. The three Baseline commands run in the order written, after the hand edit of the two module files.

```yaml
command: go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1
outputs:
  - internal/baseline/module-versions.json
  - internal/baseline/assets/modules/spec-workflow.json
  - internal/baseline/assets/modules/autonomous-work.json
```

```yaml
command: make baseline-digests
outputs:
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - internal/baseline/testdata/catalog.digest
  - internal/baseline/testdata/catalog.normalized.json
  - internal/baseline/testdata/catalog.diagnostics.golden.json
  - internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json
  - internal/baseline/testdata/plan-characterization/clean-adoption.golden.json
  - internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json
  - internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json
```

```yaml
command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --yes --format text
outputs:
  - docs/agents/spec-routing.md
  - docs/agents/autonomous-work.md
  - docs/agents/setup-context.json
  - .secondbrain-export
```

```yaml
command: make skills-sync
outputs:
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/deliver.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/testdata/owned-skill-versions.json
```

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
```

## Limits

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, release, tag, `CHANGELOG.md` or version file changes. No Governed Path beyond the list above, and no Baseline change beyond the rule of a Plan Amendment in the two guides. The Spec requires Spec 0438 and Spec 0441 and enters the queue where the maintainer's decision `01a25bbc-3498` places it.
