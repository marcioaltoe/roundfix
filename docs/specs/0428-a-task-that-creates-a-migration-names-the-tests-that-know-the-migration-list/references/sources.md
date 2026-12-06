# Sources of Spec 0428

## 1. The maintainer's decision

ai-memory message `01a24bdd-3e7d-7260-b867-19bc3495ca3f`, from the Praetor, 2026-12-06, verbatim:

```text
DECISÃO DE MARCIO
pedido: 01a24ba8-b0dd-7dd1-b95b-93ccca108450 (com os complementos 01a24ba8-e1e3 e 01a24bab-28ae)
pergunta: A Spec 0428 (o spec check recusa Task que cria migração sem nomear os testes que conhecem a lista de migrações; o write-tasks ensina a achar consumidores de migração, CLI e contrato) pode ir até o merge, tocando caminhos protegidos e com uma ADR nova?
resposta: "Sim, completa (Recomendado)"
alcance: o alcance do pedido e dos dois complementos: skills/write-tasks/SKILL.md e .agents/skills/write-tasks/SKILL.md; .agents/skills/roundfix/references/spec.md (e a cópia em skills/); as linhas version: dos SKILL.md do write-tasks e do roundfix, gravadas só pelo teste; internal/docscontract/testdata/corpus-golden.json; skills/baseline_skill_contract_test.go, só se fixar o texto que muda; internal/speccheck/coherence.go; internal/spec/archive_layout_characterization_test.go; uma ADR nova. Tasks 1–2 + QA até o merge pela start-when-quaestor-idle.sh; sem release, tag nem npm. Mande o plano ao Praetor antes da fila.
quando: 06/12/2026 11:58 BRT
```

## 2. The parked Runs (outside evidence)

Indexus repository, `main`, three planning corrections of 2026-12-05 that each followed a parked Run, verbatim from their commit messages:

- `910390e`, 17:21 BRT, PR #368: "Task 01 changes geral migrar to walk the three page databases of the corpus catalogue; the general search test still runs it with the geral URL alone and expects empty output, which parked the first Run."
- `9a4148f`, 19:55 BRT, PR #374: "capture_list_request references ingestion_request, so the afterEach of the ingestion request test can no longer drop that table alone; both Runs of task_01 and task_07 parked on it."
- `c8f7922`, 20:41 BRT, PR #375: "The migration 017 test copies every migration but 017, so 018 now runs without the table 017 creates, and migrate.test lists the exact migrations; task_01 adjusts both and brings the test databases up before its integration suites."

The Praetor reported on 2026-12-06 (ai-memory message `01a24ba7-d816-78f2-b71c-37eeffbba816`) that five decision requests from Quaestor Runs came from the same cause.

## 3. The measurement of 2026-12-06

In the Indexus checkout at `main`, for the directory `src/infra/database/fiscal/migrations` (19 SQL files), the test files (`*.test.ts`) that cite `fiscal/migrations` or name two or more of its file names are:

```text
test/integration/acervos/carga.test.ts names=2 dir=0
test/integration/fiscal/automatic-admission-registry.test.ts names=2 dir=2
test/integration/fiscal/migrate.test.ts names=19 dir=6
test/integration/fiscal/table-description-weight.test.ts names=1 dir=1
test/integration/tecnico/database.test.ts names=0 dir=1
```

The two tests PR #375 had to name, `migrate.test.ts` and `automatic-admission-registry.test.ts`, are among them.

## 4. The code read on 2026-12-06 at `a7905b06`

- `internal/speccheck/consumers.go`, `detectConsumerDeclarations`: it checks the shape of `## Consumers` and that each named suite occurs in a Verification command; it never looks for a consumer the Task did not name.
- `internal/speccheck/coherence.go`, `stagedDetectors`: every detector code is registered with its stage.
- `skills/write-tasks/SKILL.md`, "Consumers of a shared contract": a Shared Contract is "a route, a public signature, a persisted format or a report"; a migration, a command's exact output and a test that enumerates either are not named.
