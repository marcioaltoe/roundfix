# Sources of Spec 0427

## 1. The maintainer's decision

ai-memory message `01a24b4e-0254-7b73-99d1-a96988618dd2`, from the Praetor, 2026-12-06, verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a248ca-d982 / 01a248cc (item c) e oferta de release no aviso de merge da 0426
pergunta: (1) Release do Roundfix com a 0426 agora? (2) O parágrafo sobre "Decision needed" na referência deliver da skill roundfix, com a troca da versão da skill, numa Spec seguinte?
resposta: (1) "Release agora (Recomendado)"; (2) "Sim, Spec seguinte (Recomendado)".
alcance: (1) a release do Roundfix a partir do main atual (confira o log desde a última release), com tag e publicação no npm pelo rito de sempre; avise o Praetor com a versão publicada. (2) Spec nova pequena, até o merge e sem release própria: o parágrafo em .agents/skills/roundfix/references/deliver.md e skills/roundfix/references/deliver.md, mais a linha version: de skills/roundfix/SKILL.md e .agents/skills/roundfix/SKILL.md, gravada pelo teste de versão. Mande o plano ao Praetor antes da fila.
quando: 06/12/2026 09:07 BRT
```

## 2. The guide's paragraph (outside evidence)

`docs/user-guide/commands/deliver.md`, as Spec 0426 left it on `main` at `233b6f75`, documents the line after the `Run:` lines: "After the `Run:` lines, status prints `Decision needed: <slug> <task>: <question>` for each Decision Needed Line journaled at settlement by the most recently started implement Run on the Item Branch of each running or parked item, in queue and event order. The Supervisor brings the question to whoever decides it. The line does not change the Task's settlement status or park the Run; items without a journaled question print no such line." The roundfix skill's deliver reference documents the `Run:` lines and nothing after them, and `docs/references/skill-coverage.json` records a Coverage Review that defers the paragraph to this Spec.
