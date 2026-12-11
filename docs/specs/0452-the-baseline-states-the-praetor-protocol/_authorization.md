---
status: proposed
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

Proposed on 2026-12-11. Nothing is granted: this record has no grant date and authorizes no operation and no path until the maintainer answers and a supervising session records the answer here.

The maintainer decided the scope of the Spec on 2026-12-11 09:00 BRT (DECISÃO DE MARCIO, ai-memory message `01a264da`, relayed by the Praetor). That decision names no Governed Path and no operation, so it is not a grant. No answer of the maintainer about these paths exists yet, and this record quotes none.

What the supervising session asks the maintainer for, in one question: the five operations above on the nineteen paths above, and the five commands under `## Sanctioned regeneration` with their listed outputs. The record asks for no `release` operation; the release question of the PRD stays open.

## How the paths were measured

The paths are the Governed Paths among the files the TechSpec's Build Order names and the files its regeneration commands rewrite. They were measured by the TechSpec on 2026-12-11 by applying the patterns and the exact list of `internal/speccheck/governed.go` to each of those files with `grep`. The `speccheck.GovernedPath` probe in `go test -overlay` and the regeneration on a scratch copy, which `docs/agents/specific-repository.md` requires, were not run: the machine's verification capacity was held by other work during this authoring. Both are owed before the maintainer is asked, and a path they add joins this list before the grant.

- The catalog files the Tasks write by hand: the decisions, the new module, the core module, the template index, the two new templates, the coverage entry, the Source Baseline's new corpus file and the one row added to its manifest.
- The files `make baseline-digests` rewrites from them: the digest pin of the five profiles and the Source Baseline's `manifest.json`, `baseline.json` and `index.json`.
- The files of this repository the Managed Refresh writes that are Governed Paths: the core guide, which gains the two gated clauses, and the Setup Manifest, which gains the four answers.
- This repository's own rules, which lose the coordination rules the guide now states.

Not bounded here because they are not Governed Paths: `AGENTS.md`, the new guide `docs/agents/coordination.md`, `CONTEXT.md`, the decision records under `docs/adr/`, `.secondbrain-export`, `docs/user-guide/commands/baseline.md`, Go sources and tests, `internal/baseline/module-versions.json`, the catalog snapshots and plan goldens under `internal/baseline/testdata/`, `docs/references/behavior-surfaces.json` and `docs/references/skill-coverage.json`.

Expected unchanged, and to be confirmed by the scratch-copy measure: the formatter goldens under `internal/baseline/assets/formatter-fixtures/` (their fixture never answers the switch), the other corpus files of the Source Baseline, `internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/accounting.json`, the files under `internal/baseline/assets/setups/`, the governed test files `internal/baseline/plan_test.go`, `internal/cli/baseline_human_test.go`, `internal/cli/baseline_plan_test.go` and `internal/cli/baseline_release_gate_test.go`, `docs/references/coverage-record.json` (the Spec renames and removes no test), and every skill file.

## Sanctioned regeneration

Proposed with the paths; each command below may write only its listed outputs, and the bytes are those the command produces. The outputs were derived from the Makefile, from `docs/agents/specific-repository.md` and from the record of Spec 0448, not from a run.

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
  - internal/baseline/assets/profiles/go-cli-tui.json
  - internal/baseline/assets/profiles/go-cli-typescript-monorepo.json
  - internal/baseline/assets/profiles/python.json
  - internal/baseline/assets/profiles/rust-cli.json
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - internal/baseline/assets/source-baselines/index.json
  - internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/manifest.json
  - internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/baseline.json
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
