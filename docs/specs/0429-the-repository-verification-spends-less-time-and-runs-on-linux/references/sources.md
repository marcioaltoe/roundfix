# Sources — Spec 0429

## 1. Maintainer's decisions

Two decisions of the maintainer, relayed by the Praetor through ai-memory and quoted verbatim.

`01a25219-5bad-7e11-94a9-ee76d90a7f12`, 2026-12-07 17:01 BRT:

> DECISÃO DE MARCIO
> pedido: - (dito na sessão do Praetor)
> resposta, nas palavras de Marcio: "O ideal seria a gente testar, pelo menos por alguns dias [...]. Pode ser até o Roundfix que está parado aqui e talvez tenha coisas para melhorar. Por exemplo, uma refatoração nos testes para deixar ele mais rápido [...]. Mas eu prefiro que vá a algum projeto que não seja essencial - Roundfix."
> alcance: [...] 2) Trabalho: uma Spec para deixar mais rápida a verificação do próprio repositório do Roundfix: os testes em Go (go test), a sincronização de skills e os testes de contrato de documentação. Meça o tempo de hoje no mini e mire uma redução clara, sem perder cobertura. [...] 3) Rode o Run dessa Spec no droplet, não no mini. [...] Sem release sem novo pedido.

`01a2524d-c697-7a30-ba9b-a06d3f4e07ef`, 2026-12-07 17:59 BRT:

> DECISÃO DE MARCIO
> resposta, nas palavras de Marcio: "Quero isso funcionando e sendo testado a todo vapor ainda hoje. Liberada a fila de implementações, correções e releases para o roundfix."
> alcance: 1) A partir de agora, a fila do Roundfix roda no droplet (dev-runs-test), com os perfis atuais. [...] 2) [...] Escreva hoje o plano da Spec da verificação mais rápida [...]. Entra junto a correção do fmt-check (limite de argumento no Linux). [...] 4) Releases do Roundfix (npm) estão autorizadas, cada uma com o seu changelog. [...] 5) Registre no relatório o perfil e o modelo usados em cada task (codex ou claude), para provar o uso do Codex.

## 2. Continuous integration timings (GitHub, not authored by this Spec)

Run 47671016622 of `CI | Verify`, 2026-12-06, pull request #995, standard `macos-26` runners, cold build cache. Job times as reported by `gate-time`:

| Part | Job | Test binary |
| --- | --- | --- |
| packages | 522 s | 256 s |
| cli-2 | 409 s | 348 s |
| contracts-repo | 380 s | 343 s |
| cli-1 | 315 s | 267 s |
| contracts-docs | 242 s | 167 s |

In `packages`, `go vet` with module download and compile took 69 s, and `go test` 439 s of wall time, led by `internal/baseline` (255 s), `internal/daemon` (179 s), `internal/spec` (128 s) and `internal/worktree` (104 s). The slowest tests the parts listed include `TestAnAssetSyncRewritesTheComposedSetupWithItsComponents` (237.5 s), `TestTheDaemonSettlesEveryPartialShapeAsTheCommandsDo` (151.2 s), `TestAssetSyncStillRefusesAnInvalidCatalogWithoutDrift` (150.5 s), `TestAuthoritativeGateReportsFailure` (113.7 s), `TestQAReportAcceptArchiveAndSettleAgreeOnEveryPartialShape` (160.7 s, cli-2) and `TestEveryTestCompilesForLinuxAndWindows` (212.4 s, contracts-repo). `make gate-times` on 2026-12-07: pull request window, 20 of 20 passing, median 505 s of 480 s, p95 639 s of 600 s, over.

## 3. Droplet measurement (2026-12-07)

The development droplet `dev-runs-test` (8 vCPU, 16 GB, Ubuntu, Go 1.26.5, git 2.56.1, umask 0022), idle, at `dfddde3a`, `go test -count=1 -json -parallel 16 ./...`: exit 0, wall 251 s. Package elapsed: `internal/cli` 246.4 s, `internal/baseline` 162.0 s, `internal/daemon` 120.4 s, `internal/spec` 119.4 s, `internal/delivery` 114.1 s, `internal/store` 108.4 s, `internal/speccheck` 71.7 s. Test elapsed: `TestQAReportAcceptArchiveAndSettleAgreeOnEveryPartialShape` 112.2 s, `TestTheDaemonSettlesEveryPartialShapeAsTheCommandsDo` 97.9 s, `TestAuthoritativeGateReportsFailure` 64.1 s, `TestAssetSyncStillRefusesAnInvalidCatalogWithoutDrift` 53.5 s, `TestAnAssetSyncRewritesTheComposedSetupWithItsComponents` 25.3 s.

On the same machine before its umask and git were aligned with the mini, `make fmt-check` failed with `/bin/sh: Argument list too long` (Makefile line 189): the recipe passes every Go file of the tree as one argument string, and Linux caps one argument string at 128 KiB (`MAX_ARG_STRLEN`), which macOS does not.

## 4. Code read

- `internal/baseline/assets_sync_git.go`: `assetsSyncCommittedTreeDigestWithRunner` starts one `git ls-tree` and one `git cat-file --batch` per setup skill, and `verifyAssetsSyncCommittedFile` one `git show` per setup file. The four upstream setups list 238 skills, so one sync starts about 480 Git processes, and `internal/baseline` tests call the sync at least 17 times.
- `internal/spec/gate_test.go`: `TestAuthoritativeGateReportsFailure` points `GOCACHE` at a fresh `t.TempDir()`, so its first case compiles the standard library.
- `internal/daemon/qa_partial_policy_test.go` and `internal/cli/qa_partial_policy_test.go`: 24 shapes (times three commands in the CLI) run one after another, each with its own fixture.
- `internal/verifyselect/platform_test_compile_repocontract_test.go`: the Linux and Windows `go vet` runs are sequential subtests.
- `internal/cli/implement_test.go`: `newImplementWorkspace`, called 326 times, starts about five Git processes each to build the same seeded repository.

## 5. QA measurement (2026-12-08, finding)

The second QA run (`run_20261208T115119Z_af60e8f55c89ccfc`, report `qa-report-2026-12-08-01.md`) measured `go test -count=1 -json -parallel 16 ./...` on the droplet: exit 0, wall 254.4 s, `internal/cli` 182 s, `internal/baseline` 58 s, load average 2.89 before and 22.48 after on 8 vCPUs. Finding: the suite saturates the droplet's processors, so the wall time follows the total work of every package and not the slowest one. Success Metric 1 was amended on that basis (Praetor decision `01a255b4-d53f`).

Addendum (2026-12-08 12:30 BRT): measured back to back on the droplet, starting at load average 0.41 with no Run holding the verification slot, `go test -count=1 -json -parallel 16 ./...` took 302.8 s at the Delivery Base `b087399f` and 293.6 s at the candidate `0bf8684b` (the candidate's run started at load 23, the tail of the base run). The measurement ran outside a Run and slowed another project's verification; it was stopped before the second pair.
