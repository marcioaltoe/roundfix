# Sources — Spec 0436

No person was present at authoring. The Supervisor session relayed the decision below in its brief of 2026-12-08; the ai-memory message holds the original.

## 1. The maintainer's decision

ai-memory message `01a258bb-4e1f-7e13-994d-685133bae1ca` from the Praetor, verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a258b8-0a8a-7640-8c52-74bc75958770 (a sua resposta à 01a258af-dbf6)
pergunta: QA do Roundfix, contagem de 30 dias em 12 repositórios: de 434 Specs, 382 (88%) fecharam com QA parcial, só 2 passaram limpas e 37 precisaram de override. A causa é de construção: o QA roda dentro do Run, antes do PR e do release, então toda linha que só se prova depois conta como pendência (834 das 909 linhas não passadas). Nenhum override comprovadamente escondeu defeito; o único sinal de risco são as 4 correções depois do release do Indexus 0084/0085. A proposta é uma Spec no Roundfix com 4 regras: (1) a linha que só se prova depois do merge sai do QA do Run e vira conferência pós-merge, com dono e prazo; (2) o gate prova sozinho os fatos de máquina (modelos, caminhos protegidos); (3) um perfil de ambiente do QA, conferido antes de gastar o agente; (4) linha pulada vira falha. A estimativa é cair para menos de 10 overrides por mês. Abro essa Spec?
resposta: "Abrir, logo após a 0434 (Recomendado)"
alcance: o Roundfix escreve o plano (PRD, TechSpec, tasks) da Spec com R1 a R4 do seu esboço, incluindo as ADRs novas que emendam a ADR-0088, a 0167 e a 0240 e a mudança nos caminhos protegidos skills/qa-gate e skills/write-tasks (o _authorization.md lista esses caminhos citando esta decisão). Eu fecho o plano antes da fila. Entra na fila logo depois da 0434 e antes da Spec de desempenho dos testes. A conferência pós-merge (R1) precisa de dono e prazo e de um jeito de aparecer na ronda do Praetor, para não repetir o Indexus 0084. Confira também por que o Vortex 0212, 0228, 0230 e 0231 pediram override só com a linha do PR (versão antiga ou formato do status) e diga no plano. Release e deploy da versão seguem as regras de sempre.
quando: 08/12/2026 23:58 BRT
```

The maintainer answered the PRD's two Reserved Questions and confirmed the reading of R1 in ai-memory message `01a258d5-966d-7d72-b30b-a47339fa4e54` from the Praetor, which the Supervisor session relayed, verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a258d0-f53d-7951-8197-c27e4d5a72ff
pergunta: (1) Autoriza os caminhos protegidos além do qa-gate e da write-tasks: modelo de PRD e write-prd, archive-spec, skill roundfix e referências, trechos da write-techspec e da implement-task, código e testes do registro de arquivamento e do estágio mecânico, corpus do verificador e registro de cobertura, com as cópias em .agents/skills/? (2) As duas cláusulas do Baseline (docs/agents/autonomous-work.md "no open Pull Request"; docs/agents/spec-routing.md critério que precisa de rede ou de PR aberto): reescrever nesta Spec ou em outra? (3) Confirma a leitura da R1: a linha do PR sai da matriz e o merge a fecha; dono e prazo só para release, deploy e medição em produção?
resposta: (1) "Todos, lista medida no PR (Recomendado)"; (2) "Reescrever nesta Spec (Recomendado)"; (3) "Confirmo (Recomendado)"
alcance: Spec docs/specs/0436-the-qa-verdict-covers-what-a-run-can-reach. (1) Todos os caminhos listados entram no _authorization.md, citando esta resposta. A lista exata e medida vai com o TechSpec no PR do plano, e o Praetor confere que não passa do que foi listado. (2) As duas cláusulas são reescritas nesta Spec, mantendo a identidade, como 5ª Task. (3) A regra da R1 vai no PRD e nas ADRs 0467 a 0469. Nada de Makefile, CI, go.mod, .roundfixrc.yml, release nem tag.
quando: 09/12/2026 00:50 BRT
```

## 2. The four rules of the outline the decision names

- R1. A row that can only be proven after the merge (Pull Request, release, deploy, production measurement) is marked as such by the authoring, leaves the Run's QA matrix and becomes a post-merge check with an owner and a deadline, visible in the coordinator's round; the Unreachable Acceptance covers release and production and spec check requires the mark; the Run's verdict is pass when everything reachable passes.
- R2. The gate proves machine facts itself (each Task's runtime and model, the governed-path audit) as carried rows; the agent does not redo them.
- R3. A QA environment profile in Project Config declares services, variable names, storage and hosts; the Daemon checks it before the QA agent turn and parks on a precondition instead of producing a partial.
- R4. A skipped row no longer exists: it becomes blocked with a reason or a failure; the risk-based cut leaves the qa-gate; the code refuses pass or qualifying partial with a skipped row.

## 3. What the product does today

Read at `16557a64` by the Research Subagent and checked by the author.

- The Unreachable Acceptance definition names the network, an open pull request and a credential. The Spec Consistency Check reads the form of the section and requires no declaration.
- The Agent writes the verdict and code validates it. A `pass` is refused with a finding-blocked, a declared-blocked or a precondition row, and is not refused with a `skipped` row. A qualifying `partial` holds no finding-blocked and no skipped row, has every environment-blocked row among three exempt kinds (the pre-PR Pull Request row, the network-denied row and the network-prohibited row) and every declared row covered by a declaration.
- The exempt Pull Request row is recognized by its exact status and by the fixed English text `Pull Request row` at the start of a provenance item.
- Daemon settlement, `roundfix settle`, `roundfix qa-report accept` and `roundfix archive` read one eligibility rule. The Delivery Queue parks `qa-environment-partial` for a `partial` with no finding and an environment row outside the exempt kinds, and `run-unresolved` otherwise.
- An Archive Record carries, as `unproven`, the `satisfied-by` text of each declaration, only when the verdict is a qualifying `partial`. No command lists those entries.
- The mechanical stage runs before the Agent Session and withholds it on a blocking fact. Its passing results reach the seeded report as an audit table, not as rows. When it reads Task commits from the start of its own Run it leaves the commits of earlier Runs to the Agent, and it skips the audit when it finds no tooling authorization.
- The Agent Selection of each Task is recorded per Run. The QA prompt and the seeded report carry none, and the record of a carried-forward Task is kept under the earlier Run.
- Project Config has no key for what the QA gate needs. Its decoder refuses a key it does not know.
- The QA Agent Session inherits the environment of the process that owns the Run.
- `roundfix follow-up --status` prints, in text and in JSON, what waits on the maintainer and the Delegated Decisions; it has no section for criteria that wait after a merge.

## 4. Consultations

Secondbrain, searched on 2026-12-09 through the Indexus tool after reading `wiki/index.md`: `entities/roundfix-historico.md` (the QA gate as a Task and the machine facts before the Agent turn), `sources/digest-roundfix-override-qa-para-arquivamento-2026-09-08.md` (the page opens with an empty synthesis) and `concepts/cadencia-de-release-gatilhos-vs-lotes.md` (found, not opened). They confirm the decisions already recorded as ADR-0096 and ADR-0154 and add nothing that changes the plan. No page covers a check after the merge with an owner and a deadline.

Published sources, read on 2026-12-09 by the Research Subagent through Exa. Each supports the rule named; the mapping to this Spec is the author's inference.

- R1, owned checks after the release: 18F, "Software launch checklist", <https://guides.18f.org/engineering/our-approach/software-launch-checklist/> (each item has an owner, a time and a status). Argo Rollouts, "Analysis & Progressive Delivery", <https://argo-rollouts.readthedocs.io/en/latest/features/analysis/> (verification with production metrics is a stage of its own, after the rollout; it automates the check, which this Spec does not).
- R4, no silent skip: Testland, "Flaky Test Quarantine Policy", <https://testland.io/blog/flaky-test-quarantine-policy> (a skip leaves the check green; a quarantine needs an owner and an expiry). "Programming the Loop", chapter 5, <https://programmingtheloop.com/guides/programming-the-loop/proof-not-promises/> (a status line separates passed, failed and not run).
- R3, declared preconditions checked first: Jim Shore, "Fail Fast", IEEE Software 2004, <https://martinfowler.com/ieeeSoftware/failFast.pdf> (fail immediately and name what is missing). Google SRE book, "Reliable Product Launches", <https://sre.google/sre-book/reliable-product-launches/> (a checklist grows unmanageable unless each entry is justified, which is why the profile is optional and holds only what a repository declares).
- R2, machine facts computed by the pipeline: SLSA v1.2, "Verifying artifacts", <https://slsa.dev/spec/v1.2/verifying-artifacts> (provenance is produced by the build platform, not by the tenant it describes).
