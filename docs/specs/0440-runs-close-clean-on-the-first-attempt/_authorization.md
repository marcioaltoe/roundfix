---
status: approved
granted: 2026-12-09
action: add the Hand-Back Check as a Baseline decision in the catalog, its profiles and its guide template, and write it into the implement-task skill, the Baseline clauses and this repository's own declaration, write the Result Gap rule into the implement-task skill, and write the Roundfix skill text that describes the Hand-Back Check, the Result Gap and the Integrated Repository Verification before the QA gate
consuming: 0440-runs-close-clean-on-the-first-attempt
paths:
  - .agents/skills/implement-task/SKILL.md
  - skills/implement-task/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/implement.md
  - .agents/skills/roundfix/references/deliver.md
  - .agents/skills/roundfix/references/baseline.md
  - internal/baseline/assets/decisions.json
  - internal/baseline/assets/modules/core.json
  - internal/baseline/assets/modules/spec-workflow.json
  - internal/baseline/assets/profiles/go-cli-tui.json
  - internal/baseline/assets/profiles/go-cli-typescript-monorepo.json
  - internal/baseline/assets/profiles/python.json
  - internal/baseline/assets/profiles/rust-cli.json
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - internal/baseline/assets/templates/index.json
  - internal/baseline/assets/templates/guides/agent-instructions.md
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/agent-instructions.md
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md
  - docs/agents/agent-instructions.md
  - docs/agents/spec-routing.md
  - docs/agents/setup-context.json
  - skills/baseline_skill_contract_test.go
  - internal/baseline/plan_test.go
  - internal/cli/baseline_plan_test.go
  - internal/cli/baseline_human_test.go
  - internal/cli/baseline_release_gate_test.go
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0440

Approved by the maintainer on 2026-12-09 15:09 BRT, relayed by the Praetor in ai-memory message `01a25bff-0baa-72c1-876e-6e03c3dad135`, answering the request `01a25bfa-77a5-7d60-af58-e44924efa2df`. Verbatim:

```text
resposta: Autorizar tudo (Recomendado)
alcance: exatamente o alcance do pedido 01a25bfa-77a5: os 27 caminhos listados nele; as regenerações make skills-sync, -record-skill-versions, go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1, make baseline-digests e -record-skill-coverage; operações implement, commit, push, pull_request e merge da Spec 0440-runs-close-clean-on-the-first-attempt, sem release. Nada em Makefile, CI, go.mod ou lint. Outro teste ou guia que fixe o texto (ex.: internal/cli/baseline_documentation_contract_test.go, skill setup-context-driven) volta como pedido próprio. Fila: 0438 → 0439 A → 0440 B.
quando: 09/12/2026 15:09 BRT
```

The maintainer authorized the delivery queue, implementations and their merges on 2026-12-07 (DECISÃO DE MARCIO `01a2524d`) and Specs running one after another on the droplet on 2026-12-08 07:42 BRT (DECISÃO DE MARCIO `01a2553e`). No release is authorized here; a release goes by its own decision request.

The paths above are the Governed Paths the Spec touches, measured by the TechSpec on 2026-12-09 with `speccheck.GovernedPath` in a `go test -overlay` probe that wrote nothing to the repository. The probe read every file the Build Order names and every file that the two record commands, `make baseline-digests` and the Managed Refresh rewrote on a scratch copy holding the catalog edit:

- the `implement-task` skill pair, which tells a Daemon-assigned Agent what to run before handing back and how to write a Result Gap;
- the Roundfix skill references that state the `implement`, `deliver` and `baseline` commands, and the `SKILL.md` pair whose version rises with them;
- the Baseline catalog sources of the decision: the decision list, the two modules that hold the Verification tier clauses and the required decisions, the five built-in profiles that list the decisions, and the guide template with its token index;
- the two formatter goldens and the profile digest pin that `make baseline-digests` rewrites from those sources;
- the three files of this repository that the Managed Refresh writes: the two guides that carry the clauses and the record of this repository's Baseline decisions, where its own Hand-Back Check is declared;
- the contract test that pins the `implement-task` text, and the four Baseline test files whose fixtures answer every required decision.

The `qa-gate` skill pair is not in the list: its text stays true, as the TechSpec's Decisions record. Paths that are not Governed Paths are not bounded here: Go sources and other tests, the user guide, the mirrors of the Roundfix skill references, `skills/testdata/owned-skill-versions.json`, `internal/baseline/module-versions.json`, the catalog snapshots and plan goldens under `internal/baseline/testdata/`, `docs/references/behavior-surfaces.json`, `.secondbrain-export`, `CONTEXT.md` and the decision records.

The derived files were measured with an approximate edit on a tree that predates Spec 0437. The Tasks measure them again on a scratch copy, as `docs/agents/specific-repository.md` requires, and a path that measure adds joins this list before the grant, or widens it before the Task that needs it.

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces.

```yaml
command: make skills-sync
outputs:
  - skills/implement-task/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/implement.md
  - skills/roundfix/references/deliver.md
  - skills/roundfix/references/baseline.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - .agents/skills/implement-task/SKILL.md
  - skills/implement-task/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/testdata/owned-skill-versions.json
```

```yaml
command: go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1
outputs:
  - internal/baseline/module-versions.json
  - internal/baseline/assets/modules/core.json
  - internal/baseline/assets/modules/spec-workflow.json
```

```yaml
command: make baseline-digests
outputs:
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/agent-instructions.md
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - internal/baseline/testdata/catalog.diagnostics.golden.json
  - internal/baseline/testdata/catalog.digest
  - internal/baseline/testdata/catalog.normalized.json
  - internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json
  - internal/baseline/testdata/plan-characterization/clean-adoption.golden.json
  - internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json
  - internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json
  - internal/baseline/testdata/plan-characterization/unsatisfied-blocking-capabilities.golden.json
```

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
```

## Limits

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, release, tag, `CHANGELOG.md` or version file changes. This repository's own Hand-Back Check is declared from commands its Makefile already has. No Governed Path beyond the list above. The Spec enters the queue where the maintainer's decision `01a25bbc-3498` places it, after Specs 0437, 0438 and the first Spec of Idea 0439.
