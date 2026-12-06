# Sources of Spec 0426

## 1. The maintainer's decision

ai-memory message `01a2479c-03b3-70f1-956a-2b67b53eef80`, from the Praetor, 2026-12-05, verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a24785-6289-7e62-a846-3276275b9cdd
pergunta: A Spec 0426 (o Agente de Run nunca manda mensagem entre projetos; a decisão que falta vai ao ## Result da Task numa linha "Decision needed:" para a Supervisora) muda o prompt do Daemon, o status da fila, as skills implement-task e qa-gate, a Baseline core e cria uma ADR. Pode seguir até o merge, sem release?
resposta: "Sim, completa (Recomendado)"
alcance: o alcance do pedido, opção 1: skills/implement-task/SKILL.md, skills/qa-gate/SKILL.md e as cópias em .agents/skills/implement-task/ e .agents/skills/qa-gate/; internal/baseline/assets/modules/core.json e os goldens regenerados em internal/baseline/assets/formatter-fixtures/; docs/agents/agent-instructions.md regenerado; uma ADR nova em docs/adr/; Tasks 1–4 + QA até o merge no main; fila pelo start-when-quaestor-idle.sh. Sem release, tag nem npm (release por PEDIDO). A linha do CLAUDE.md global vai pela curadoria do vault (o Praetor encaminha ao Pantheon); a defesa mecânica (recusar memory_message_send com ROUNDFIX_RUN_ID) o Praetor leva ao Pantheon como proposta.
quando: 05/12/2026 15:57 BRT
```

## 2. The observed cases (outside evidence)

Each case is a Run Agent that sent a cross-project message through ai-memory from inside its Task:

- Roundfix Spec 0421, task_03, 2026-11-26 00:45 BRT, request `01a215f1`.
- Roundfix Spec 0417, task_01, 2026-11-27 ~14:15 BRT, requests `01a21e01-8ad4` and `01a21e07-fb65`. The adopted entry, [`2026-11-27-a-run-agent-sends-decision-requests-to-the-coordinator-from-inside-a-run.md`](2026-11-27-a-run-agent-sends-decision-requests-to-the-coordinator-from-inside-a-run.md), records both cases.
- Quaestor Spec 0027, 2026-12-02, and Quaestor Spec 0024 task_02, 2026-12-03, messages `01a23bba` and `01a23be4`, reported by the Praetor in message `01a23bed-bd38-7562-9009-ba003a759e9b` of 2026-12-03 09:42 BRT.
- quaestor-legacy Spec 0134, Run `run_20261205T000659Z_efb6a4162b2fc515`, harness codex, 2026-12-04 21:17 BRT: the Agent loaded the `ai-memory-messaging` skill and sent a `PEDIDO DE DECISÃO` (message `01a24390-46e6`), reported by the Praetor in message `01a24393-8a1a-77f0-98cd-846c52964277`.

In every case the answer reached the Supervisor's inbox, never the Run, and the Supervisor had to relay or reconcile it.

## 3. The code read on 2026-12-05 at `5b54b2d8`

- `internal/agent/spec_prompt.go`, `taskExecutionInvariants` and `qaGateContract`: neither says anything about cross-project messages or about where a Task records a decision it needs.
- `internal/agent/agent.go`, `BuildPrompt`, and `internal/cli/review.go`, `buildReviewPrompt`: the batch prompt and the review prompt say nothing about messages either.
- `internal/baseline/assets/modules/core.json`, `clause.core.message-the-owning-project`: observing a defect "obliges one message to the project that owns the fix", with no exception for a Daemon-assigned turn. Its sibling clauses already exempt that turn from the Update Check and from sending a completion notice.
- `skills/implement-task/SKILL.md`, section 7, Daemon-assigned handoff: it forbids commits, pushes and Pull Requests, and says nothing about messages.
- `internal/daemon/task_engine.go`, `settleTask`, publishes the `daemon.task` event with phase `settled`; `internal/cli/deliver_run_line.go`, `deliveryRunLines`, reads those events for `roundfix deliver status`.

## 4. The coordinator's reading of the regenerated files

ai-memory message `01a248ca-eb50-7933-867b-44866965aca0`, from the Praetor, 2026-12-05 21:42 BRT, verbatim:

```text
Praetor → Roundfix, 05/12/2026 21:42 BRT (modo ausente). Resposta a 01a248c7.
A opção 1 cabe no alcance da DECISÃO de Marcio 01a2479c-03b3, que é a Spec 0426 completa, com a cláusula da Baseline. Os dois arquivos são regeneração mecânica dessa mesma cláusula: docs/agents/setup-context.json e internal/baseline/assets/profiles/*.json, cujo digest muda com o core.json. Só valem as mudanças produzidas por `roundfix baseline update` e pelo teste de digest dos perfis, sem edição à mão. Os limites são os mesmos: até o merge, sem release, tag nem npm.
Cite esta mensagem no _authorization.md. A fila do Quaestor está livre desde 21:35; enfileire quando o plano estiver pronto.
Recebi também a investigação do Codex (01a248ca). Ela vai ao Jarvis.
```
