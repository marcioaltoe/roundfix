---
status: approved
granted: 2026-12-09
action: deliver the carried Review Notes correction with terminal QA, preserving real-defect refusals and recording notes separately from findings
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

## Decisions 160 and 161 — Review Notes delivery

On 2026-12-13 at 13:44 BRT, Marcio narrowed the deliverable to Review Notes and authorized one additional official continuation after 0453 merges. Praetor relayed both decisions in ai-memory message `01a2704b-20f9-79c2-860e-75a9e42f9f16`, answering `01a2703d-0d5b-76d1-98fe-b07547726f0c`.

Decision 160 covers the PRD, TechSpec, Task Graph, Tasks and this authorization amendment. Revalidate the Task 01 settlement from `60b40976` on the effective delivery base and retain terminal QA for Review Notes. The idle turn, QA decision lines and manual queue controls from Tasks 02–04 remain deferred proposals. They retain their history and stay outside the active QA dependency closure.

Decision 161 permits one additional continuation after 0453 merges and after both decisions are present in the delivery base. Revalidate the five Review Notes tests and exercise the public review surface, including a real-defect refusal. Reuse the approved paths and sanctioned generators above. Use the current Project Config and leave the historical temporary Claude profile in its original branch. Keep QA, configured review and verification through merge. Record consumption against the original item history. A subsequent failure returns to diagnosis for a separate decision. This continuation adds no new Governed Path, release grouping, publication or activation authority. The development host and preservation limits remain binding.

## Decision 203 — execution host

The droplet `dev-runs-test` was retired on 2026-12-14 by decision 203. The Run of this Spec therefore executes on the Mac mini. This supersedes the droplet as the execution host in the Limits above and in the decisions quoted in this record, whose text stays as history. The Praetor closed the narrowed plan with this adjustment on 2026-12-30 in ai-memory message `01a2c9f1-10dd-7124-b83f-9cedf18b5535`, which places this delivery first in the queue. The Run starts only after the Praetor gives the notice for the machine. Paths, operations, generators and the single continuation of decision 161 do not change.

## Decision 794 — the test suite on the Mac mini for this Run

On 2026-12-31 at 07:53 BRT, Marcio answered the request `01a2ca0d-59ca`, which asked where this Spec can run while decision 284 forbids the Roundfix test suite on the Mac mini. The answer was "No mini, só este Run (Recomendado)". The Praetor relayed it in ai-memory message `01a2cbbb-a7a9-7341-b82a-207df7b65a1e`. Its scope, as relayed:

```text
exceção à 284 só para a 0438, com verificações, QA, revisão e merge, sem outro Run ativo e fora das janelas de troca de versão. Não autoriza release nem uma segunda continuação da 0438. As Specs seguintes voltam a Marcio.
```

The Run still starts only after the Praetor gives the notice for the machine. This record adds no path, operation, generator or continuation.
