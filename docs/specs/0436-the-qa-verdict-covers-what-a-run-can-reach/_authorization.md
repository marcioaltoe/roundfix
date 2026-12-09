---
status: approved
granted: 2026-12-09
action: make the QA verdict cover only what a Run can reach — post-merge checks with owner and deadline for release, deploy and production evidence, Machine Fact Rows, the QA Environment Profile, no skipped row — and reword the two Baseline clauses about the Pull Request row and unreachable criteria
consuming: 0436-the-qa-verdict-covers-what-a-run-can-reach
paths:
  - .agents/skills/qa-gate/SKILL.md
  - skills/qa-gate/SKILL.md
  - .agents/skills/write-tasks/SKILL.md
  - skills/write-tasks/SKILL.md
  - .agents/skills/write-prd/SKILL.md
  - skills/write-prd/SKILL.md
  - .agents/skills/write-prd/references/prd-template.md
  - skills/write-prd/references/prd-template.md
  - .agents/skills/write-prd/references/unreachable-acceptance.md
  - .agents/skills/archive-spec/SKILL.md
  - skills/archive-spec/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/spec.md
  - .agents/skills/roundfix/references/settle.md
  - .agents/skills/roundfix/references/archive.md
  - .agents/skills/roundfix/references/implement.md
  - .agents/skills/roundfix/references/deliver.md
  - .agents/skills/roundfix/references/follow-up.md
  - .agents/skills/roundfix/references/modes.md
  - .agents/skills/roundfix/references/spec-delivery.md
  - internal/spec/archive.go
  - internal/speccheck/mechanical_test.go
  - internal/baseline/assets/modules/autonomous-work.json
  - internal/baseline/assets/modules/spec-workflow.json
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - docs/agents/autonomous-work.md
  - docs/agents/spec-routing.md
  - docs/agents/setup-context.json
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0436

Approved by the maintainer through the Praetor in two decisions.

The first, ai-memory message `01a258bb-4e1f-7e13-994d-685133bae1ca`, answering request `01a258b8-0a8a-7640-8c52-74bc75958770`. Verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a258b8-0a8a-7640-8c52-74bc75958770 (a sua resposta à 01a258af-dbf6)
resposta: "Abrir, logo após a 0434 (Recomendado)"
alcance: o Roundfix escreve o plano (PRD, TechSpec, tasks) da Spec com R1 a R4 do seu esboço, incluindo as ADRs novas que emendam a ADR-0088, a 0167 e a 0240 e a mudança nos caminhos protegidos skills/qa-gate e skills/write-tasks (o _authorization.md lista esses caminhos citando esta decisão). Eu fecho o plano antes da fila. Entra na fila logo depois da 0434 e antes da Spec de desempenho dos testes. A conferência pós-merge (R1) precisa de dono e prazo e de um jeito de aparecer na ronda do Praetor, para não repetir o Indexus 0084. Confira também por que o Vortex 0212, 0228, 0230 e 0231 pediram override só com a linha do PR (versão antiga ou formato do status) e diga no plano. Release e deploy da versão seguem as regras de sempre.
quando: 08/12/2026 23:58 BRT
```

The second, ai-memory message `01a258d5-966d-7d72-b30b-a47339fa4e54`, answering request `01a258d0-f53d-7951-8197-c27e4d5a72ff`. Verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a258d0-f53d-7951-8197-c27e4d5a72ff
pergunta: (1) Autoriza os caminhos protegidos além do qa-gate e da write-tasks: modelo de PRD e write-prd, archive-spec, skill roundfix e referências, trechos da write-techspec e da implement-task, código e testes do registro de arquivamento e do estágio mecânico, corpus do verificador e registro de cobertura, com as cópias em .agents/skills/? (2) As duas cláusulas do Baseline (docs/agents/autonomous-work.md "no open Pull Request"; docs/agents/spec-routing.md critério que precisa de rede ou de PR aberto): reescrever nesta Spec ou em outra? (3) Confirma a leitura da R1: a linha do PR sai da matriz e o merge a fecha; dono e prazo só para release, deploy e medição em produção?
resposta: (1) "Todos, lista medida no PR (Recomendado)"; (2) "Reescrever nesta Spec (Recomendado)"; (3) "Confirmo (Recomendado)"
alcance: Spec docs/specs/0436-the-qa-verdict-covers-what-a-run-can-reach. (1) Todos os caminhos listados entram no _authorization.md, citando esta resposta. A lista exata e medida vai com o TechSpec no PR do plano, e o Praetor confere que não passa do que foi listado. (2) As duas cláusulas são reescritas nesta Spec, mantendo a identidade, como 5ª Task. (3) A regra da R1 vai no PRD e nas ADRs 0467 a 0469. Nada de Makefile, CI, go.mod, .roundfixrc.yml, release nem tag.
quando: 09/12/2026 00:50 BRT
```

The Praetor later noted that its clock ran ahead from about 00:50 BRT; the second decision was given at about 00:30 BRT on 2026-12-09.

The paths above are the list the TechSpec measured; every path lies inside the families of the second decision. Ordinary paths that are not Governed Paths, such as Go sources and tests outside this list, are not bounded here: the Daemon records them under `## Recorded paths`.

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces.

```yaml
command: make skills-sync
outputs:
  - skills/qa-gate/SKILL.md
  - skills/write-tasks/SKILL.md
  - skills/write-prd/SKILL.md
  - skills/write-prd/references/prd-template.md
  - skills/write-prd/references/unreachable-acceptance.md
  - skills/archive-spec/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/spec.md
  - skills/roundfix/references/settle.md
  - skills/roundfix/references/archive.md
  - skills/roundfix/references/implement.md
  - skills/roundfix/references/deliver.md
  - skills/roundfix/references/follow-up.md
  - skills/roundfix/references/modes.md
  - skills/roundfix/references/spec-delivery.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - .agents/skills/qa-gate/SKILL.md
  - skills/qa-gate/SKILL.md
  - .agents/skills/write-tasks/SKILL.md
  - skills/write-tasks/SKILL.md
  - .agents/skills/write-prd/SKILL.md
  - skills/write-prd/SKILL.md
  - .agents/skills/archive-spec/SKILL.md
  - skills/archive-spec/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/testdata/owned-skill-versions.json
```

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
```

```yaml
command: go test ./internal/flowpermissions -run '^TestCodexRulesFile$' -record-codex-rules
outputs:
  - internal/flowpermissions/testdata/roundfix-flow.rules.golden
```

```yaml
command: go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1
outputs:
  - internal/baseline/module-versions.json
  - internal/baseline/assets/modules/autonomous-work.json
  - internal/baseline/assets/modules/spec-workflow.json
```

```yaml
command: make baseline-digests
```

```yaml
command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --yes --format text
outputs:
  - docs/agents/autonomous-work.md
  - docs/agents/spec-routing.md
  - docs/agents/setup-context.json
```

## Limits

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, release, tag, `CHANGELOG.md` or version file changes. No Governed Path beyond the list above. The Run executes on the droplet with Codex, after Spec 0434 and before the baseline test-performance Spec.
