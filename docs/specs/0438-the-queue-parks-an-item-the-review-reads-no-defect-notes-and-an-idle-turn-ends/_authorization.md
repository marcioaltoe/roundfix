---
status: approved
granted: 2026-12-09
action: record a pre-PR review entry that states no defect as a Review Note, let a leading no-findings verdict carry notes, let a Supervisor hold one Delivery Queue item with deliver park and see what a stop interrupted, end an idle Agent turn as runtime infrastructure, and journal the QA Report's decision lines, with the Roundfix skill text that describes them
consuming: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
paths:
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/review.md
  - .agents/skills/roundfix/references/deliver.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0438

Approved by the maintainer through the Praetor, ai-memory message `01a25b18-5a82`. Verbatim:

```text
DECISÃO DE MARCIO
pedido: -
pergunta: Fila do Roundfix: 0433 → 0434 → 0436 são uma corrente por requires. O Jev pôs acima delas, para os projetos nesta semana, três correções do backlog: (1) o pre-PR review que conta nota de "sem defeito" como achado e trava com "no-findings verdict does not account for other content" (travou a 0437 hoje); (2) a fila que não estaciona item à mão e retoma o item running depois do stop (#1030); (3) o turno do agente sem idle timeout e as linhas de decisão do QA que não são lidas. O que fazer com a fila?
resposta: Correções logo após a 0437 (Recomendado)
alcance: planejar já uma Spec de correção pequena com os três itens dos backlogs 2026-12-08-the-pre-pr-review-counts-a-no-defect-note-as-a-finding, 2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop e 2026-12-08-a-run-agent-turn-has-no-idle-timeout-and-qa-decision-lines-are-not-read; ela entra na fila logo depois de a 0437 e a 0432 mesclarem, antes da 0433; a corrente 0433 → 0434 → 0436 segue depois, sem mudança nela.
quando: 09/12/2026 11:1x BRT
```

The paths above are the Governed Paths the three corrections touch, measured by the TechSpec with `speccheck.GovernedPath` over every file the Tasks declare: the Roundfix skill's `review` reference, which states the verdict rule, its `deliver` reference, which states the queue commands, and the `SKILL.md` pair whose version rises with them. They fall under the decision's scope of the three backlog items, and the Supervisor confirms them when the plan goes to the Praetor. Ordinary paths that are not Governed Paths, such as Go sources and tests, the user guide, the skill mirrors of the references and the records, are not bounded here: the Daemon records an undeclared one under `## Recorded paths`.

The maintainer also authorized the delivery queue, implementations and their merges on 2026-12-07 (DECISÃO DE MARCIO `01a2524d`, routed by the Praetor) and on 2026-12-08 07:42 BRT that authorized Specs run one after another on the droplet without waiting (DECISÃO DE MARCIO `01a2553e`). No release is authorized here; a release goes by its own decision request.

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces.

```yaml
command: make skills-sync
outputs:
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/review.md
  - skills/roundfix/references/deliver.md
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

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, Baseline asset, release, tag, `CHANGELOG.md` or version file changes. No Governed Path beyond the list above. The Run executes on the droplet after Specs 0437 and 0432 merge and before Spec 0433.
