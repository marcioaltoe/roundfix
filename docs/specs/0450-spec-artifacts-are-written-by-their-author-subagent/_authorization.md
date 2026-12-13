---
status: approved
granted: 2026-12-11
action: write the Authoring Write Guard's entry into this repository's Claude Code settings file, write the rule that a session with Author Subagents writes no Authoring Artifact into the owned authoring skills, the implement-task skill and the Roundfix skill, name the guard's command in the Roundfix skill, write the rule into the Baseline's root block for the Spec workflow and into its spec-workflow and autonomous-work modules, and regenerate the files derived from them and this repository's guides; and implement the repository-local Authoring Write Guard deferral from decision 129 in the bounded scope below
consuming: 0450-spec-artifacts-are-written-by-their-author-subagent
paths:
  - .claude/settings.json
  - .roundfixrc.yml
  - .agents/skills/write-idea/SKILL.md
  - .agents/skills/write-prd/SKILL.md
  - .agents/skills/write-prd/references/clarification-record.md
  - .agents/skills/write-techspec/SKILL.md
  - .agents/skills/write-tasks/SKILL.md
  - .agents/skills/implement-task/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/modes.md
  - .agents/skills/roundfix/references/phase.md
  - .agents/skills/roundfix/references/settle.md
  - .agents/skills/roundfix/references/deliver.md
  - .agents/skills/roundfix/references/spec-delivery.md
  - .agents/skills/roundfix/references/spec.md
  - .agents/skills/roundfix/references/setup.md
  - skills/write-idea/SKILL.md
  - skills/write-prd/SKILL.md
  - skills/write-techspec/SKILL.md
  - skills/write-tasks/SKILL.md
  - skills/implement-task/SKILL.md
  - skills/roundfix/SKILL.md
  - internal/baseline/assets/templates/root/spec-workflow.md
  - internal/baseline/assets/templates/index.json
  - internal/baseline/assets/modules/spec-workflow.json
  - internal/baseline/assets/modules/autonomous-work.json
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/AGENTS.md
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - docs/agents/spec-routing.md
  - docs/agents/autonomous-work.md
  - docs/agents/specific-repository.md
  - docs/agents/setup-context.json
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0450

Granted on 2026-12-11 13:05 BRT by the maintainer's express authorization, DECISÃO DE MARCIO in ai-memory message `01a265da-211a-7353-9adb-54aa27b33e24`, answering request `01a26599-9dbb-7be0-b53e-693ffafd1161`, relayed by the Praetor. The answer, verbatim: "Autorizar as duas (Recomendado)". It grants the paths and operations above and the commands under `## Sanctioned regeneration`, on derived files only. It grants no release and no tag. A path outside this list needs a new decision.

## Decision 129

Marcio authorized the additive F3 scope on 2026-12-13 at 08:17 BRT, relayed by Praetor in ai-memory message `01a26f1f-9ffb-7c43-b101-b374e6b35c09`, answering request `01a26f1b-ecec-7182-889a-46c39952d60a`. The recorded answer was “Autorizar a implementação e a entrega com emenda à ADR-0493, regra local e todos os testes. Preservar as configurações do Claude. Sem ativação, prova real antes de 14/12 BRT ou publicação por esta decisão. (Recomendada)”.

The exact decision plan is `plano-f3.md`, SHA-256 `1ec4a33ff18fe8b8ec32360b28fc65c1f09352680518939de9dd89f07ad15f03`. The only added Governed Path is `.roundfixrc.yml`, limited to `skills.defer_claude_authoring_guard: true` for Roundfix. The existing `docs/agents/specific-repository.md` grant also covers its narrow deferral rule. The correction implements both project skills installation routes, the amendment to ADR-0493, the authorized local policy and guide text, and the scoped disposable-fixture verification in the decision plan.

The operations above apply to the correction with the recorded review, QA and repository checks. This antecedent grant precedes the protected write and consuming delivery. The checked-in Claude settings retain their existence, bytes and mode, including any current guard entry. The real Claude proof remains deferred until 14 December BRT or later. Activation and release remain separate decisions.

## How the list was measured

The TechSpec phase of 2026-12-11 measured the original `paths` list. Decision 129 added only `.roundfixrc.yml`, as measured for the F3 plan. It holds every Governed Path among the files the TechSpec's Build Order names and the files its regeneration commands rewrite. Each file was classified by reading the patterns and the bounded list of `internal/speccheck/governed.go`.

Both measurements that `docs/agents/specific-repository.md` asks for were run on 2026-12-11 at `ab9f872c`, before the ask: the `speccheck.GovernedPath` probe under `go test -overlay` returned true for all thirty-three paths, and a scratch run of the regeneration commands changed no Governed Path outside the list. `.claude/settings.json` was not written in that run, because the guard's writer does not exist yet. The run also found that `internal/baseline/catalog_test.go` pins the sentence of `clause.autonomous.supervisor-prohibition`: a Task that changes that guidance updates the test.

Nine paths joined the list of the PRD phase, which held twenty-four:

- `.agents/skills/write-prd/references/clarification-record.md`, `.agents/skills/roundfix/references/spec.md`: each tells a session to write into an Authoring Artifact.
- `.agents/skills/roundfix/references/setup.md`: the reference that documents `roundfix skills install` and the Doctor Command, and that will document the guard's command.
- `internal/baseline/assets/modules/spec-workflow.json`: it holds the version of the root block and the text of the Spec routing guide.
- `internal/baseline/assets/templates/index.json`: it holds the version of the root block's template.
- the three formatter goldens and `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, which holds the digest of those goldens: derived from the root block and the two guides.

Files the work changes that are not Governed Paths, listed so that nobody looks for them above: the mirrors under `skills/<name>/references/`, `skills/testdata/owned-skill-versions.json`, `internal/baseline/module-versions.json`, the files under `internal/baseline/testdata/`, `AGENTS.md`, `CONTEXT.md`, `docs/user-guide/**`, `docs/references/behavior-surfaces.json`, `docs/references/skill-coverage.json`, and the Go sources and tests. No test is added to `internal/cli/cli_test.go` or to another bounded test file.

## Sanctioned regeneration

Granted with the rest. Each block lists the outputs this Spec's edits cause.

```yaml
command: make skills-sync
outputs:
  - skills/write-idea/SKILL.md
  - skills/write-prd/SKILL.md
  - skills/write-prd/references/clarification-record.md
  - skills/write-techspec/SKILL.md
  - skills/write-tasks/SKILL.md
  - skills/implement-task/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/modes.md
  - skills/roundfix/references/phase.md
  - skills/roundfix/references/settle.md
  - skills/roundfix/references/deliver.md
  - skills/roundfix/references/spec-delivery.md
  - skills/roundfix/references/spec.md
  - skills/roundfix/references/setup.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - .agents/skills/write-idea/SKILL.md
  - .agents/skills/write-prd/SKILL.md
  - .agents/skills/write-techspec/SKILL.md
  - .agents/skills/write-tasks/SKILL.md
  - .agents/skills/implement-task/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - skills/write-idea/SKILL.md
  - skills/write-prd/SKILL.md
  - skills/write-techspec/SKILL.md
  - skills/write-tasks/SKILL.md
  - skills/implement-task/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/testdata/owned-skill-versions.json
```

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
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/AGENTS.md
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md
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

The scratch run showed that `unsatisfied-blocking-capabilities.golden.json` is not an output of `make baseline-digests` for these edits.

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
```

```yaml
command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text
outputs:
  - AGENTS.md
  - docs/agents/spec-routing.md
  - docs/agents/autonomous-work.md
  - docs/agents/setup-context.json
```

```yaml
command: go run -buildvcs=false ./cmd/roundfix skills install --target project
outputs:
  - .claude/settings.json
```

## Limits

- No release. The release ships once, after Spec 0448, this Spec and Spec 0451 are merged, and it is asked for separately.
- No Harness Permission File other than this repository's shared Claude Code settings file, and in that file only the entry of ADR-0493, written by the built installation after the Run Exemption Proof of the TechSpec passed.
- The sole Project Config change is `skills.defer_claude_authoring_guard: true` in `.roundfixrc.yml` under decision 129. The declared models, efforts and fallbacks and all third-party skills keep their existing configuration.
- No Governed test file: the bounded tests under `internal/cli/`, `internal/baseline/`, `internal/docscontract/`, `internal/speccheck/` and `skills/` keep their bytes.
