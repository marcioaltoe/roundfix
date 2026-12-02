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
