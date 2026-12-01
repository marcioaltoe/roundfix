# Sources of Spec 0422

## 1. The maintainer's decision

ai-memory message `01a2338e-397d-7a82-ab04-2f7683f7d969`, from the Praetor, 2026-12-01 18:41 BRT, verbatim:

```text
DECISÃO DE MARCIO
pedido: -
pergunta: (Praetor, 01/12 18:4x) Roundfix: abrir Spec para o spec check recusar defeitos de autoria (Verification vazia ou vacuous, requisitos contraditórios, medição de recurso sem dizer qual build mede), que pararam a 0001 do Legatus 4 vezes e aparecem em 3 repositórios? Revoga o "não" de 30/11 (sem Spec nova para a janela da 0421).
resposta: "Roundfix: checagem pega erro de redação"
alcance: abrir e escrever a Spec (Idea, PRD, TechSpec, tasks) que adota as backlog entries 2026-12-01-spec-check-passed-a-task-graph-with-an-empty-verification-and-contradictory-requirements, 2026-11-20-spec-check-called-honest-a-verification-the-daemon-refused-as-vacuous e 2026-12-01-deliver-retry-after-a-spec-consistency-park-keeps-the-item-branch-behind-the-fix-on-main (a parte de o spec check / deliver start recusarem SC-TRANSCRIPT-UNGATED e SC-COVERAGE-UNTASKED antes da fila), mais o padrão novo do Legatus de hoje: medição de recurso precisa dizer qual build mede (-race × produto). O plano passa pelo Praetor antes da fila. A Run só começa depois que a 0001 do Legatus for mesclada, para não disputar a máquina. Release do Roundfix pede decisão própria.
quando: 01/12/2026 18:41 BRT
```

## 2. The Legatus account (outside evidence)

The Legatus repository's own Backlog Entry, written by the Legatus session on 2026-12-01 and last changed by legatus PR #20 (`68fb798`), path `docs/backlog/2026-12-01-conferir-a-autoria-dos-task-files-antes-da-fila.md`, copied verbatim. Roundfix did not build that repository, and the delivery it describes ran under Roundfix's own Delivery Queue.

````markdown
---
type: fix # feat | fix | perf | refactor
status: open
created: 2026-12-01
spec: null
reason: null
waiting_on: null
since: 2026-12-01
---

# Conferir a autoria dos task files antes de pôr uma Spec na fila

## Opportunity

A fila da Spec 0001 parou três vezes em 2026-12-01 por defeito de autoria nos task files, nenhum de código (e uma
quarta, no fim do dia, por um teste que media o build errado; ver o último item de What to do):

1. `SC-TRANSCRIPT-UNGATED`: a task de QA citava os comandos, mas não "Surface Transcript N", que é o texto que a regra
   lê; e as tasks que gravam os transcripts não os citavam pelo número em `## References` (PR #11).
2. Pre-work Verification vacuous: `go test -run` num pacote que uma task anterior já criou sai com 0 quando nenhum
   teste casa (PR #13).
3. Contradição de caminhos: "MUST mudar só X e Y" numa task cujo Context e cujas Requirements pedem criar outros
   arquivos; o agente parou no preflight sem escrever código (PR #14).

O `roundfix spec check` na main não pegava nenhum dos três: o primeiro só aparece depois que uma task declara o
transcript, e o segundo só na árvore que já tem o trabalho da task anterior.

## What to do

Antes de `roundfix deliver start`, e na próxima autoria com `write-tasks`:

- Rodar `roundfix spec check <slug> --run-verification` numa worktree descartável em cada ponto do grafo em que uma
  task cria um pacote que outra testa, não só na main.
- Numerar os Surface Transcripts na techspec e citá-los como "Surface Transcript N" na Requirement da QA e no
  `## References` de quem grava.
- Para `go test` num pacote que já existe, exigir `--- PASS: <Teste>` de cada teste nomeado, com `-v` e `-run` ancorado.
- Escrever regra de caminho como "entre os arquivos que já existem, mudar só …", nunca como lista fechada que exclui os
  arquivos novos do Context.
- Dizer na task de que fonte de dados os testes dependem (falsa ou real) quando o Testing Approach separa os dois.
- Avisar na task quando ela depende de algo que ainda não existe fora do repositório (chave, segredo, serviço).
- Numa medição de recurso (memória, tempo), dizer qual build ela mede e conferir que a Verification da task e a do
  repositório medem o mesmo. Na Spec 0001, o ensaio de memória passou na task_05 (`go test`) e estourou na task_06
  (`make verify`, com `-race`), porque media o binário de teste com race detector: 70 MB contra 26 MB do agente.
````

The Legatus fixes it names, on legatus `main`:

- PR #11 (`7f81fe2`): the QA Task names each Surface Transcript.
- PR #13 (`e7964fc`): two `go test -run` Verifications of `task_02.md` and `task_04.md` made to fail without their tests.

  The two `task_04.md` lines, before and after:

  ```text
  -- `go test -count=1 -run 'TestPairTranscript' ./cmd/legatus/` — expected: ok.
  +- `f="$(mktemp)"; go test -count=1 -run '^(TestPairTranscript)$' -v ./cmd/legatus/ > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestPairTranscript; do grep -q -- "--- PASS: $t " "$f" || { echo "missing test: $t"; exit 1; }; done` — expected: ok.
  ```
- PR #14 (`09f53ba`): Requirement 13 of `task_03.md`, before and after:

```text
-13. MUST mudar só `cmd/legatus/install.go`, criado pela task_02, e `go.sum`; `cmd/legatus/main.go` fica com a task_04 nesta onda.
+13. MUST, entre os arquivos que já existem, mudar só `go.mod`, `go.sum` e `cmd/legatus/install.go`, criado pela task_02;
+    os demais arquivos são os novos declarados em Context (`internal/firebird`, `internal/guard`, `internal/part`) e a
+    ADR nova da Requirement 11. `cmd/legatus/main.go` fica com a task_04 nesta onda.
```

## 3. The retry report

ai-memory message `01a22fba-6b24-7453-9604-95c6efbd38c3`, from the Praetor, 2026-12-01 ~01:00 BRT. Its first request, that `deliver retry` bring in a Spec fix already on main, stays in [the open Backlog Entry](../../../backlog/2026-12-01-deliver-retry-after-a-spec-consistency-park-keeps-the-item-branch-behind-the-fix-on-main.md), outside this Spec. Its second request, verbatim:

```text
2. Avalie também se o spec check antes da fila (roundfix spec check) poderia pegar SC-TRANSCRIPT-UNGATED e SC-COVERAGE-UNTASKED antes do deliver start, para o park não acontecer.
```
