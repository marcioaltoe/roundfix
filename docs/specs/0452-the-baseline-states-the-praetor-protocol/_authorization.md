---
status: approved
granted: 2026-12-11
action: add the Coordination Protocol to the Baseline catalog (four decisions, one module, two templates, one coverage entry, the core module's hierarchy, owner and two gated clauses, the five profiles and one Source Baseline entry), regenerate the files derived from the catalog, turn the protocol on in this repository's Setup Manifest and guides, and remove the duplicated coordination rules from this repository's own rules
consuming: 0452-the-baseline-states-the-praetor-protocol
paths:
  - internal/baseline/assets/decisions.json
  - internal/baseline/assets/coverage.json
  - internal/baseline/assets/modules/core.json
  - internal/baseline/assets/modules/coordination.json
  - internal/baseline/assets/templates/index.json
  - internal/baseline/assets/templates/root/coordination.md
  - internal/baseline/assets/templates/guides/coordination.md
  - internal/baseline/assets/profiles/go-cli-tui.json
  - internal/baseline/assets/profiles/go-cli-typescript-monorepo.json
  - internal/baseline/assets/profiles/python.json
  - internal/baseline/assets/profiles/rust-cli.json
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - internal/baseline/assets/source-baselines/index.json
  - internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/manifest.json
  - internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/baseline.json
  - internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/corpus/docs/agents/coordination.md
  - docs/agents/agent-instructions.md
  - docs/agents/setup-context.json
  - docs/agents/specific-repository.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0452

Granted on 2026-12-11 13:36 BRT by the maintainer's express authorization, DECISÃO DE MARCIO in ai-memory message `01a265f6-6967-72e0-8f0e-436866bfeee7`, answering request `01a265ef-b8cd-7ce0-98df-d463d0567138`, relayed by the Praetor. The answer, verbatim: "Autorizar (Recomendado)". It grants the paths and operations above and the commands under `## Sanctioned regeneration`, on derived files only. It grants no release and no tag. A path outside this list needs a new decision.

The maintainer decided the scope of the Spec on 2026-12-11 09:00 BRT (DECISÃO DE MARCIO, ai-memory message `01a264da`, relayed by the Praetor). That decision named no Governed Path and no operation; the grant above does.

## How the paths were measured

The paths are the Governed Paths among the files the TechSpec's Build Order names and the files its regeneration commands rewrite. They were measured by the TechSpec on 2026-12-11 by applying the patterns and the exact list of `internal/speccheck/governed.go` to each of those files with `grep`. Both measurements that `docs/agents/specific-repository.md` requires were run on 2026-12-11 at `9d3e09aa`, before the ask: the `speccheck.GovernedPath` probe under `go test -overlay` returned true for all nineteen paths, and a scratch run of the regeneration commands changed no Governed Path outside the list. `assets/setups/`, `accounting.json` and the formatter goldens did not change; the five plan goldens did; `make baseline-digests` rewrote none of the five profiles, which are written by hand, and did not rewrite `catalog.diagnostics.golden.json`.

- The catalog files the Tasks write by hand: the decisions, the new module, the core module, the template index, the two new templates, the coverage entry, the Source Baseline's new corpus file and the one row added to its manifest.
- The files `make baseline-digests` rewrites from them: the Source Baseline's `manifest.json`, `baseline.json` and `index.json`.
- The five profiles, which the Tasks edit by hand to list the module and offer the switch; the scratch run showed that `make baseline-digests` rewrites none of them.
- The files of this repository the Managed Refresh writes that are Governed Paths: the core guide, which gains the two gated clauses, and the Setup Manifest, which gains the four answers.
- This repository's own rules, which lose the coordination rules the guide now states.

Not bounded here because they are not Governed Paths: `AGENTS.md`, the new guide `docs/agents/coordination.md`, `CONTEXT.md`, the decision records under `docs/adr/`, `.secondbrain-export`, `docs/user-guide/commands/baseline.md`, Go sources and tests, `internal/baseline/module-versions.json`, the catalog snapshots and plan goldens under `internal/baseline/testdata/`, `docs/references/behavior-surfaces.json` and `docs/references/skill-coverage.json`.

Unchanged in the scratch-copy measure of 2026-12-11, and edited by no Task: the formatter goldens under `internal/baseline/assets/formatter-fixtures/` (their fixture never answers the switch), the other corpus files of the Source Baseline, `internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/accounting.json`, the files under `internal/baseline/assets/setups/`, the governed test files `internal/baseline/plan_test.go`, `internal/cli/baseline_human_test.go`, `internal/cli/baseline_plan_test.go` and `internal/cli/baseline_release_gate_test.go`, `docs/references/coverage-record.json` (the Spec renames and removes no test), and every skill file.

## Sanctioned regeneration

Granted with the paths; each command below may write only its listed outputs, and the bytes are those the command produces. The outputs were derived from the Makefile, from `docs/agents/specific-repository.md` and from the record of Spec 0448, and the scratch run of 2026-12-11 at `9d3e09aa` confirmed them: it changed no Governed Path outside the list above.

```yaml
command: go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1
outputs:
  - internal/baseline/module-versions.json
  - internal/baseline/assets/modules/core.json
  - internal/baseline/assets/modules/coordination.json
```

```yaml
command: make baseline-digests
outputs:
  - internal/baseline/assets/source-baselines/index.json
  - internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/manifest.json
  - internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/baseline.json
  - internal/baseline/testdata/catalog.digest
  - internal/baseline/testdata/catalog.normalized.json
  - internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json
  - internal/baseline/testdata/plan-characterization/clean-adoption.golden.json
  - internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json
  - internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json
  - internal/baseline/testdata/plan-characterization/unsatisfied-blocking-capabilities.golden.json
```

```yaml
command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text --decision coordination.enabled=true --decision coordination.destination=default/praetor --decision coordination.user=Marcio --decision 'coordination.inbox_watch=~/.vault/scripts/vigiar-caixa.sh'
outputs:
  - AGENTS.md
  - docs/agents/agent-instructions.md
  - docs/agents/coordination.md
  - docs/agents/setup-context.json
```

```yaml
command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text
outputs:
  - AGENTS.md
  - docs/agents/agent-instructions.md
  - docs/agents/coordination.md
  - docs/agents/setup-context.json
```

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
  - docs/references/skill-coverage.json
```

The third command turns the protocol on in this repository with the values of the maintainer's decision `01a264da` and of this repository's own rules. The fourth is the Managed Refresh that every later catalog change runs, and that must report `File changes: 0` on its second run.

## Limits

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, release, tag, `CHANGELOG.md` or version file changes. No Harness Permission File and no skill file changes, and no change of the user's global instructions. No Governed Path beyond the list above.

## Decision 781 — the committed queue policy joins the plan

On 2026-12-30 at 23:31 BRT, Marcio chose "Revisar e depois executar (Recomendado)" for this Spec. The Praetor relayed the decision in ai-memory message `01a2c9f1-10dd-7124-b83f-9cedf18b5535`, answering `01a2c9e8-f073-764a-b439-2e56fee0cee9`. Its scope, as relayed:

```text
emendar PRD, TechSpec, Tasks e ADR da 0452, juntando o backlog 2026-12-19-the-baseline-states-the-committed-queue-policy, e executar depois, por último na ordem. Caminho protegido novo volta como pedido próprio. Não autoriza agrupar Specs em uma release.
```

The amended plan writes the committed queue policy into files this record already lists. It adds no path, operation or regeneration command. The Praetor closes the amended plan before the Run.

## Decision 795 — the conflict between a Spec and an ADR stays out

On 2026-12-31 at 07:53 BRT, Marcio answered the part of the request `01a2ca33-4cb6` about an approved Spec that conflicts with an ADR. The answer was "Decidir na revisão de fila (Recomendado)". The Praetor relayed it in ai-memory message `01a2cbbb-a7a9-7341-b82a-207df7b65a1e`. Its scope, as relayed:

```text
o Roundfix continua como está. O assunto fica fora da 0452 e entra na próxima revisão de fila do Roundfix. Nenhuma mudança na ADR-0436, no guia ou nas skills agora.
```

This confirms the default the PRD already applies to that question, so the plan does not change. The other defaults of the PRD still wait for Marcio's answer before the Run.
