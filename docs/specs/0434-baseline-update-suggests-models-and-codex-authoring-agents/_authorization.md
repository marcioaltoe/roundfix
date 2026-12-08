---
status: approved
granted: 2026-12-07
action: show where the declared models and efforts differ from the recommendation during the Baseline update without writing them, and compile a codex authoring declaration into generated Codex custom agents with fallbacks for every role
consuming: 0434-baseline-update-suggests-models-and-codex-authoring-agents
paths:
  - .agents/skills/write-idea/SKILL.md
  - skills/write-idea/SKILL.md
  - .agents/skills/write-prd/SKILL.md
  - skills/write-prd/SKILL.md
  - .agents/skills/write-techspec/SKILL.md
  - skills/write-techspec/SKILL.md
  - .agents/skills/write-tasks/SKILL.md
  - skills/write-tasks/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/modes.md
  - .agents/skills/roundfix/references/setup.md
  - .agents/skills/roundfix/references/phase.md
  - .agents/skills/roundfix/references/baseline.md
  - .agents/skills/setup-context-driven/SKILL.md
  - skills/setup-context-driven/SKILL.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0434

Approved by the maintainer on 2026-12-07, ai-memory message `01a25342-e389-7543-a053-ab2485c06911` from the Praetor, answering request `01a2533e-21fe-7bb3-8584-05a509af3d6f`. Verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a2533e-21fe
pergunta: Roundfix, Spec 0434 (atualização de baseline compara modelos do .roundfixrc.yml e sugere a troca sem gravar; harness codex em skills.authoring gera agentes pelo mapa Sol). Pode mudar os caminhos protegidos: SKILL.md (fonte e espelho) de write-idea, write-prd, write-techspec, write-tasks, roundfix e setup-context-driven; references modes.md, setup.md, phase.md e baseline.md da skill roundfix; internal/cli/cli_test.go e skills/baseline_skill_contract_test.go; e, se a TechSpec tocar, references/profiles.md, .agents/skills/brainstorming/SKILL.md, internal/cli/baseline_human_test.go e internal/cli/baseline_plan_test.go? Fora: .roundfixrc.yml, módulos da Baseline, Makefile, CI e go.mod. "Com o mesmo esforço de cada papel": reserva gpt-6.1-sol só nas quatro fases de autoria, pesquisador e leitor sem reserva?
resposta: "Autorizar e dar reserva a todos"
alcance: a opção 2 do pedido. Todos os caminhos listados, inclusive os quatro condicionais, mais as regenerações de sempre (make skills-sync, -record-skill-versions, -record-skill-coverage e skills install --target project, que gera .claude/agents e .codex/agents), só na Spec 0434. A reserva vale também para o pesquisador e o leitor: isso cria a chave de reserva nesses dois papéis nos dois harnesses. Os quatro padrões que o Roundfix adotou no PRD ficam como estão. Fora do alcance: .roundfixrc.yml, os módulos da Baseline (internal/baseline/assets), o Makefile, a CI e o go.mod. Registre no _authorization.md citando esta mensagem.
quando: 07/12/2026 22:26 BRT
```

The work rests on two earlier decisions of the same day: `01a2532e-ea73-7700-afd5-3977bbd2b0ca` (the Baseline update compares the declared models and suggests the change without writing; a Codex-only project gets authoring ready on equivalent Codex models) and `01a25331-146c-7220-ae05-0aa357bdfd2b` (the Codex map: Idea, PRD and TechSpec on gpt-6.2-sol xhigh, Tasks on gpt-6.2-sol high, researcher on gpt-6.1-terra medium, reader on gpt-6-luna low, fallbacks on gpt-6.1-sol at the same effort).

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces.

```yaml
command: make skills-sync
outputs:
  - skills/write-idea/SKILL.md
  - skills/write-prd/SKILL.md
  - skills/write-techspec/SKILL.md
  - skills/write-tasks/SKILL.md
  - skills/setup-context-driven/SKILL.md
  - skills/roundfix/references/modes.md
  - skills/roundfix/references/setup.md
  - skills/roundfix/references/phase.md
  - skills/roundfix/references/baseline.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - .agents/skills/write-idea/SKILL.md
  - skills/write-idea/SKILL.md
  - .agents/skills/write-prd/SKILL.md
  - skills/write-prd/SKILL.md
  - .agents/skills/write-techspec/SKILL.md
  - skills/write-techspec/SKILL.md
  - .agents/skills/write-tasks/SKILL.md
  - skills/write-tasks/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/setup-context-driven/SKILL.md
  - skills/setup-context-driven/SKILL.md
  - skills/testdata/owned-skill-versions.json
```

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
```

```yaml
command: go run -buildvcs=false ./cmd/roundfix skills install --target project
outputs:
  - .claude/agents/roundfix-idea-author.md
  - .claude/agents/roundfix-prd-author.md
  - .claude/agents/roundfix-techspec-author.md
  - .claude/agents/roundfix-tasks-author.md
  - .claude/agents/roundfix-researcher.md
  - .claude/agents/roundfix-reader.md
```

## Limits

The paths above are the ones the TechSpec measured as needed; the grant also covered `internal/cli/cli_test.go`, `skills/baseline_skill_contract_test.go`, `.agents/skills/roundfix/references/profiles.md`, `.agents/skills/brainstorming/SKILL.md`, `internal/cli/baseline_human_test.go` and `internal/cli/baseline_plan_test.go`, which this Spec does not change. No `.roundfixrc.yml`, `internal/baseline/assets/**`, Makefile, CI workflow, `go.mod`, release, tag, `CHANGELOG.md` or version file changes. The Run executes on the droplet with Codex, after Specs 0431, 0432 and 0433.
