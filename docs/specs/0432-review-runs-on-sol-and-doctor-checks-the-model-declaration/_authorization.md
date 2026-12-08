---
status: approved
granted: 2026-12-07
action: move the Recommended Profile's implementation and chore selections off Luna and to the latest Sol (the review selection stays unchanged here; a follow-up Spec applies the maintainer's choice from the review measurement), and make doctor compare the Authoring Model Declaration and Claude's auto-compact window with the recommendation
consuming: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
paths:
  - .roundfixrc.yml
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/profiles.md
  - .agents/skills/roundfix/references/setup.md
  - internal/cli/cli_test.go
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0432

Approved by the maintainer on 2026-12-07, ai-memory message `01a252e5-3360-7ca0-b118-658195ee6171` from the Praetor, answering request `01a252a9-8c9d-7ed1-bb23-4c696478e14f`. Verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a252a9-8c9d
pergunta: Spec 0432: não há medida para dizer se a revisão é melhor no Sol em esforço baixo ou no Terra em esforço maior. Proposta: o Roundfix roda os dois sobre os mesmos 5 a 10 PRs já mesclados com defeitos conhecidos e mede os achados certos, o ruído, o custo e o tempo. A 0432 fica com o vencedor. Como seguimos? (Antes, sobre a autorização dos caminhos protegidos, Marcio perguntou: "Revisão no sol low ou no terra em outro effort? o que gera melhor resultado?")
resposta: Medir e decidir (Recomendado)
alcance: autoriza mudar os caminhos protegidos da 0432: as referências e a skill roundfix, os 3 testes e os perfis review e chore do .roundfixrc.yml, inclusive os do próprio Roundfix. O modelo e o esforço da revisão ficam em aberto até a medição: rode a revisão no Sol (low) e no Terra (gpt-6.1-terra, medium e high) sobre os mesmos 5 a 10 PRs já mesclados com defeitos conhecidos. Mande ao Praetor uma tabela com os achados certos, os falsos (ruído), o custo e o tempo de cada um. Marcio escolhe o perfil final pela tabela; não fixe o modelo antes disso. As outras Tasks da 0432 (o doctor avisando autocompact acima de 300 mil e autoria fora da recomendação) seguem sem esperar. A medição usa só PRs já mesclados, sem custo novo além das chamadas da própria medição.
quando: 07/12/2026 20:44 BRT
```

The Spec was opened by the maintainer's decision `01a2527e` of 2026-12-07 (`references/sources.md`).

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces.

```yaml
command: make skills-sync
outputs:
  - skills/roundfix/references/profiles.md
  - skills/roundfix/references/setup.md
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

In `.roundfixrc.yml` only the `chore` profile changes in this Spec; the Claude fallbacks stay untouched. The `review` model and effort are not fixed here: the maintainer chooses them from the measurement table, and a follow-up Spec applies the choice (the grant above also covers the `review` profile for that follow-up only if its own record quotes this decision). No Makefile, CI workflow, `go.mod`, lint configuration, release, tag, `CHANGELOG.md` or version file changes; `internal/baseline/assets/decisions.json` stays out. No Governed Path beyond the six above. The Run executes on the droplet with Codex, after Spec 0431.
