# Sources of Spec 0425

## 1. The maintainer's decision

ai-memory message `01a23750-edbb-76f1-a6e9-1d22a928bd03`, from the Praetor, 2026-12-02, verbatim:

```text
DECISÃO DE MARCIO
pedido: - (proposta 2 do Roundfix sobre as falhas "inspecting cwd")
pergunta: Esclarecimento sobre a Spec do Roundfix: as pastas das execuções continuam no SSD, nada volta ao HD principal (ele tem 22 GB livres hoje). A Spec só muda o endereço que o agente usa: em vez do atalho ~/.roundfix/worktrees, que aponta para o SSD, ele usa direto /Volumes/Brain-SSD/… Nada em produção no mini muda de lugar. Com isso, fazer agora até o merge?
resposta: Sim, até o merge (Recomendado)
contexto: na primeira pergunta, Marcio lembrou que os worktrees foram ao SSD por falta de espaço no HD principal. Nada pode voltar ao HD, e nada que roda em produção no mini pode quebrar.
alcance:
- Spec no Roundfix, fora do roadmap: o Agente da Run recebe o caminho físico (realpath) do worktree. Cobre também a entrada de backlog de 2026-12-01 sobre a recusa intermitente do Codex com symlink.
- Os worktrees continuam no SSD. O symlink e a localização não mudam.
- Na fila depois da 0424, com o plano ao Praetor. Release por PEDIDO.
- No quadro, mande o prazo estimado no evento "autorizada".
quando: 02/12/2026 12:15 BRT
```

## 2. The ai-memory failures (outside evidence)

The Praetor's report of 2026-12-02, from the operator's machine: the ai-memory server logged 1,422 "inspecting cwd" failures in one day, from the Run Worktrees of Quaestor Spec 0017 and Fiscus Spec 0113 on the external SSD, and restarted 10 times. With two or three Runs in parallel, the hook events of the Agents exhausted the server's cwd probes, each bounded at 2 seconds. Every hook event carries the Agent's working directory, which is `~/.roundfix/worktrees/…`, a path whose `~/.roundfix/worktrees` component is a symlink to `/Volumes/Brain-SSD/cache/.roundfix/worktrees`.

## 3. The code read on 2026-12-02 at `25868768`

- `internal/config/config.go`, `ResolveWorktreeLocation`: the Worktree Root keeps its configured spelling; symlinks are not resolved.
- `internal/agent/acpx_runner.go`, `acpxPromptArgs` and the global-argument builders, `internal/agent/sealed.go` and `internal/agent/selection_capabilities.go`: every acpx invocation passes `--cwd` with the session's working directory as given, and the prompt process runs with that directory.
- ADR-0268 resolves a recorded worktree path only for comparison and rejects recording the resolved path at creation.

## 4. The second decision: every Agent session carries the Run Marker

ai-memory message `01a23781-4094-7980-a423-ccaf93051148`, from the Praetor, 2026-12-02, verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a2377a-712f (Pantheon)
pergunta: ai-memory: a correção funcionou para as execuções do Roundfix (a 0018 do Quaestor não gerou falha), mas sobraram duas fontes. (a) Sessões que o Roundfix abre na pasta de uma execução para o merge, o teste final ou o arquivamento ainda não levam a marca que os ganchos ignoram. (b) Uma sessão normal trabalhando numa pasta do Google Drive trava a leitura do servidor. Como tratar?
resposta: Marcar no Roundfix e ver a permissão (Recomendado)
alcance (parte a, sua):
- Spec pequena, fora do roadmap e até o merge: toda sessão ou processo de agente que o Roundfix abre num worktree leva ROUNDFIX_RUN_ID no ambiente. Inclui os passos do Supervisor, merge, QA, archive e follow-up.
- Fato medido pelo Pantheon: 60 falhas no worktree roundfix-deliver-0017-estoque-no-banco, entre 12:46 e 12:49 BRT, sem a variável. Confira o que rodou ali nesse horário.
- Pode juntar com a 0425 (caminho físico). Entra na fila depois do Quaestor, pela decisão das 13:45.
- Mande o plano ao Praetor e o prazo estimado ao quadro.
- O guard dos hooks não muda.
quando: 02/12/2026 13:05 BRT
```

The code read on 2026-12-02: `internal/agent/acpx_runner.go` adds `ROUNDFIX_RUN_ID` to a session's environment only when the request names a Run (`req.RunID != ""`). The pre-PR review, which runs in the item worktree, and the sealed prompts name none. The last Codex session in the `0017` item worktree was its pre-PR review (`gpt-5.6-luna`), which ended at 12:13 BRT; the Pantheon traced the 60 failures at 12:46 on 2026-12-02 (13:10 BRT, from the server lines and the hook spool): they were re-sends from the hook spool, up to 7 attempts, of events captured between 10:48 and 11:30 BRT, before the operator's hook guard. Their working directory was a Run folder inside the item worktree (`run_20261202T134053Z_498d33b473e3136a` and `run_20261202T141218Z_e5d235b803916918`), from Codex sessions `01a23706-7e9a`, `01a23719-7bbe`, `01a236fc-c85f` and `01a23728-999c`. Only 2 events came from the item worktree outside a Run folder, from Codex session `01a23718-308e`, which matches the pre-PR review that carries no `ROUNDFIX_RUN_ID` today.
