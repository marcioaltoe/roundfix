---
status: approved
granted: 2026-12-09
action: make the implement-task skill bound only Governed Paths with a tooling grant and hand back after whole test units, correct the same exact-list rule in the write-tasks preflight, and update the contract test phrases that pin them
consuming: 0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units
paths:
  - .agents/skills/implement-task/SKILL.md
  - skills/implement-task/SKILL.md
  - .agents/skills/write-tasks/SKILL.md
  - skills/write-tasks/SKILL.md
  - skills/baseline_skill_contract_test.go
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0437

Approved by the maintainer through the Praetor, ai-memory message `01a25a68-85fa-7ca0-bb7e-e759c042b055`, answering request `01a258ea`. Verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a258ea
pergunta: A skill implement-task se contradiz: pede a lista exata de arquivos numa Task de ferramenta, enquanto o spec-routing só limita caminhos protegidos. Isso causou uma das paradas da 0432, e as 0432, 0433 e 0434 levam uma frase de emenda. A correção mexe em caminho protegido. Autoriza uma Spec própria? Opções: autorizo, depois da fila (recomendada); autorizo, antes da 0433; não agora.
resposta: Autorizo, depois da fila (Recomendado)
alcance: abrir uma Spec própria do Roundfix para corrigir a contradição da skill implement-task com o spec-routing, incluindo os caminhos protegidos que a correção precisar tocar; ela entra na fila do droplet depois da 0436; o plano (PRD/TechSpec/tasks) vem ao Praetor fechar antes da fila. Até lá, as Specs de ferramenta seguem com a frase de emenda.
quando: 09/12/2026 07:38 BRT
```

The paths above are the Governed Paths the correction touches, measured by the TechSpec: the two copies of the `implement-task` skill, the two copies of the `write-tasks` skill, whose preflight item 6 states the same exact-list rule, and the contract test that pins the skill's phrases. Ordinary paths that are not Governed Paths, such as `skills/testdata/owned-skill-versions.json`, are not bounded here: the Daemon records an undeclared one under `## Recorded paths`.

The maintainer also authorized the delivery queue, implementations and their merges on 2026-12-07 (DECISÃO DE MARCIO `01a2524d`, routed by the Praetor) and on 2026-12-08 07:42 BRT that authorized Specs run one after another on the droplet without waiting (DECISÃO DE MARCIO `01a2553e`). No release is authorized here; a release goes by its own decision request.

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces.

```yaml
command: make skills-sync
outputs:
  - skills/implement-task/SKILL.md
  - skills/write-tasks/SKILL.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - skills/testdata/owned-skill-versions.json
```

## Limits

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, Baseline asset, release, tag, `CHANGELOG.md` or version file changes. No Governed Path beyond the list above. The Run executes on the droplet after Spec 0436.
