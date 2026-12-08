---
status: approved
granted: 2026-12-07
action: make the generated Author Subagents and the authoring skills delegate code sweeps to the Research Subagent with one continuation, add the Reader Subagent and update the recommended authoring declaration
consuming: 0431-an-author-delegates-its-code-sweeps-to-the-researcher
paths:
  - .roundfixrc.yml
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
  - .agents/skills/roundfix/references/setup.md
  - .agents/skills/roundfix/references/modes.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0431

Approved by the maintainer on 2026-12-07, ai-memory message `01a2528a-8c28-7771-bf2c-79d009718df1` from the Praetor, answering request `01a25286-0af3-7a30-b0dc-58caf982a90c`. Verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a25286-0af3
pergunta: Roundfix pede autorização para a Spec 0431, que aplica as decisões de hoje (autores delegam a pesquisa ao researcher, uma retomada só, autoria Fable high, reservas Opus high, subagente leitor em Haiku), mudar caminhos protegidos: o .roundfixrc.yml (bloco de autoria; perfis e fallback não mudam), as skills write-idea/prd/techspec/tasks e roundfix (SKILL.md e cópias), as referências setup.md e modes.md e a regeneração das skills. Autoriza?
resposta: "Sim, todos os caminhos (Recomendado)"
alcance: Spec docs/specs/0431-an-author-delegates-its-code-sweeps-to-the-researcher: .roundfixrc.yml (só skills.authoring: Ideia fable high, reservas opus high, entrada reader em haiku; perfis e fallback do Claude intocados); skills/write-idea, write-prd, write-techspec, write-tasks e roundfix SKILL.md e as cópias em .agents/skills/; .agents/skills/roundfix/references/setup.md e modes.md; make skills-sync, registro de versão das skills próprias e -record-skill-coverage. Run no droplet com Codex, depois da 0429 e da 0430. Nada além desses caminhos. Plano (PRD, TechSpec, tasks) ao Praetor até 08/12 12:00 BRT.
quando: 07/12/2026 19:05 BRT
```

The Spec itself was opened by the maintainer's decisions `01a2527a-adfb` and `01a2527e` of the same day (`references/sources.md`).

`make baseline-digests` was measured on 2026-12-07 after an owned-skill edit on a scratch worktree: it reported no changes, so it adds no Governed Path.

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces.

```yaml
command: make skills-sync
outputs:
  - skills/write-idea/SKILL.md
  - skills/write-prd/SKILL.md
  - skills/write-techspec/SKILL.md
  - skills/write-tasks/SKILL.md
  - skills/roundfix/references/setup.md
  - skills/roundfix/references/modes.md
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

In `.roundfixrc.yml` only the `skills.authoring` block changes; `profiles` and the Claude fallbacks stay untouched. No Makefile, CI workflow, `go.mod`, lint configuration, release, tag, `CHANGELOG.md` or version file changes. No Governed Path beyond the thirteen above. The Run executes on the droplet with Codex, after Specs 0429 and 0430.
