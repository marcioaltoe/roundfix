---
status: approved
granted: 2026-12-07
action: move the Recommended Profile's review selection and this repository's review profile to codex gpt-6.2-sol low with the fallback codex gpt-6.1-sol high, as the maintainer chose from the review measurement
consuming: 0433-the-review-selection-runs-on-sol-low
paths:
  - .roundfixrc.yml
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/profiles.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0433

The maintainer chose the review selection on 2026-12-07, ai-memory message `01a2531d-0094-7950-afb1-58537906b5ba` from the Praetor, answering the measurement table `01a2531b-89e2-7a20-8971-4bd532e6eae9`. Verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a2531b-89e2 (tabela da medição, DECISÃO 01a252e5)
pergunta: Roundfix, modelo da revisão de código (8 PRs com defeito conhecido): Sol low achou 2/8 conhecidos + 17 reais, 16 ruídos, ~5,8 créditos e ~103 s por PR; Terra medium/high 0/8, 5 e 7 reais, 2 e 3 ruídos, ~1,4 crédito e ~48 s por PR; as três deixaram passar 6/8. Qual fica na revisão?
resposta: "Sol low (Recomendado)" — gpt-6.2-sol low, com fallback gpt-6.1-sol high (mesmo runtime).
alcance: abrir a Spec de seguimento que muda a seleção de review no Recommended Profile (snapshot) e no perfil review do .roundfixrc.yml do Roundfix, dentro da autorização de caminhos da DECISÃO 01a252e5 (cite as duas decisões no registro da Spec). O plano vem ao Praetor para fechar, como de costume. Nenhum outro projeto muda sozinho; eles recebem a nova recomendação pelo Update Check.
quando: 07/12/2026 21:47 BRT
```

The Governed Paths come from the grant of 2026-12-07, ai-memory message `01a252e5-3360-7ca0-b118-658195ee6171`, which authorized the review and chore profiles of `.roundfixrc.yml`, the Roundfix skill and its references for this follow-up:

```text
alcance: autoriza mudar os caminhos protegidos da 0432: as referências e a skill roundfix, os 3 testes e os perfis review e chore do .roundfixrc.yml, inclusive os do próprio Roundfix. O modelo e o esforço da revisão ficam em aberto até a medição [...] Marcio escolhe o perfil final pela tabela; não fixe o modelo antes disso.
quando: 07/12/2026 20:44 BRT
```

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces.

```yaml
command: make skills-sync
outputs:
  - skills/roundfix/references/profiles.md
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

In `.roundfixrc.yml` only the `review` profile and its header comment change. No Makefile, CI workflow, `go.mod`, lint configuration, release, tag, `CHANGELOG.md` or version file changes. No Governed Path beyond the four above. The Run executes on the droplet with Codex, after Spec 0432.
