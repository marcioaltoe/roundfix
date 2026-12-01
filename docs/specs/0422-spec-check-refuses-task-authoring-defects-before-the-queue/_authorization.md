---
status: approved
granted: 2026-12-01
action: run the strict Spec check in deliver start, add three Task-authoring detectors to spec check with their stage-table rows and corpus-golden entries, and state the rules in the write-tasks skill, the glossary and two new ADRs
consuming: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
paths:
  - internal/speccheck/coherence.go
  - internal/docscontract/testdata/corpus-golden.json
  - internal/spec/archive_layout_characterization_test.go
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/deliver.md
  - .agents/skills/roundfix/references/spec.md
  - .agents/skills/write-tasks/SKILL.md
  - skills/write-tasks/SKILL.md
regenerations:
  - command: make skills-sync
    outputs:
      - skills/roundfix/references/deliver.md
      - skills/roundfix/references/spec.md
      - skills/write-tasks/SKILL.md
  - command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
    outputs:
      - .agents/skills/roundfix/SKILL.md
      - skills/roundfix/SKILL.md
      - .agents/skills/write-tasks/SKILL.md
      - skills/write-tasks/SKILL.md
      - skills/testdata/owned-skill-versions.json
  - command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
    outputs:
      - docs/references/behavior-surfaces.json
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0422

Approved by the maintainer on 2026-12-01, ai-memory message `01a233a9-af48-7ea2-93df-f6bf76111c40` from the Praetor, answering request `01a23395-a014-7572-accb-6b76bb713478`. Verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a23395-a014-7572-accb-6b76bb713478
pergunta: A Spec 0422 (o spec check recusa os defeitos de redação das Tasks antes da fila) pode ser entregue pela Delivery Queue, mudando 3 caminhos protegidos do próprio checador (tabela de estágios, golden do corpus e a cópia que fixa o golden)? Opções: sim com os 3 caminhos (recomendada) | sim sem os caminhos protegidos | não agora.
resposta: Sim, com os 3 caminhos (Recomendado)
alcance: repositório roundfix, Spec 0422-spec-check-refuses-task-authoring-defects-before-the-queue; operações implement, commit, push, pull_request e merge; caminhos internal/speccheck/coherence.go, internal/docscontract/testdata/corpus-golden.json e internal/spec/archive_layout_characterization_test.go. Sem Makefile, CI, go.mod, lint nem release. Plano à main por PR de docs; a Run só começa depois do merge da 0001 do Legatus.
quando: 01/12/2026 19:11 BRT
```

The Spec itself was opened by the maintainer's decision `01a2338e-397d-7a82-ab04-2f7683f7d969` of the same day (`references/sources.md` section 1).

The six skill paths were approved on 2026-12-01, ai-memory message `01a233b7-d309-77d1-8951-9c1bdc5ae88d` from the Praetor, answering request `01a233ae-1daf-7c92-967e-067b9083ec28`. Verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a233ae-1daf-7c92-967e-067b9083ec28
pergunta: A Spec 0422 pode mudar também 6 arquivos protegidos das skills roundfix (SKILL.md nas 2 cópias, só a versão; references/deliver.md e spec.md) e write-tasks (SKILL.md nas 2 cópias, com seção nova)? Opções: sim, os 6 (recomendada) | só a skill roundfix | nenhum.
resposta: Sim, os 6 arquivos (Recomendado)
alcance: além dos 3 caminhos da DECISÃO 01a233a9: .agents/skills/roundfix/SKILL.md, skills/roundfix/SKILL.md, .agents/skills/roundfix/references/deliver.md, .agents/skills/roundfix/references/spec.md, .agents/skills/write-tasks/SKILL.md e skills/write-tasks/SKILL.md, com a regeneração (make skills-sync; -record-skill-versions; -record-skill-coverage). Sem Makefile, CI, go.mod, lint nem release. A distribuição das skills aos outros repositórios segue o fluxo de sempre (curadoria), fora desta Spec.
quando: 01/12/2026 19:26 BRT
```

## Limits

No Makefile, CI workflow, `go.mod`, lint configuration, release, tag, `CHANGELOG.md` or version file changes. No Governed Path beyond the nine above. Distributing the skills to other repositories stays outside this Spec. The Run starts only after Legatus Spec 0001 merges.
