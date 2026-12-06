---
spec: 0428-a-task-that-creates-a-migration-names-the-tests-that-know-the-migration-list
status: active
created: 2026-12-06
surfaces: [cli, docs]
type: fix
---

# A Task that creates a migration names the tests that know the migration list

A Run parks when its Task adds a database migration and a test the Task never named still expects the old list of migrations, copies them selectively, or drops a table the new migration now references. On 2026-12-05 the Indexus planned the same correction three times after three parked Runs, and the Praetor reports five Quaestor decision requests from the same cause. The write-tasks skill already asks every Task for a Consumer Declaration of each Shared Contract it changes, but it does not say that a migration is one, nor how to find the tests that consume it, and `roundfix spec check` only checks the shape of what the Task declared. After this Spec, `spec check` refuses a pending Task that creates a file in a migration directory while a tracked test that knows that directory's list is named nowhere in the Task, and the write-tasks skill teaches how to find the consumers of a migration, of a command's exact output and of an exact contract.

## Sources

`references/sources.md` holds the maintainer's decision (section 1), the parked Runs (section 2), the measurement on the Indexus checkout (section 3) and the code read (section 4). No open Backlog Entry or Finding of this repository covers the defect; the Praetor's report is its source.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0459 (written by this Spec) records the detector; ADR-0455 (deliver start refuses a Spec the strict spec check refuses) applies unchanged and carries the refusal to the queue. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected paths authorized by the maintainer's decision of 2026-12-06 (`references/sources.md` section 1). Spec-contained authorization record: `docs/specs/0428-a-task-that-creates-a-migration-names-the-tests-that-know-the-migration-list/_authorization.md`; bounded files: `skills/write-tasks/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `.agents/skills/roundfix/references/spec.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `internal/docscontract/testdata/corpus-golden.json`, `internal/speccheck/coherence.go`, `internal/spec/archive_layout_characterization_test.go`, `skills/baseline_skill_contract_test.go`. Source: `docs/agents/agent-instructions.md`.

## Goals

- A Task that adds a migration cannot reach the queue while a test that knows the migration list is named nowhere in it.
- A Task author knows how to find the consumers of a migration, of a command's exact output and of an exact contract.

## Core Features

1. `roundfix spec check` reports `SC-MIGRATION-CONSUMERS-UNNAMED`, an error, for each tracked test file that knows the list of a Migration Directory in which a pending non-QA Task creates a file, when the test file is named neither in the Task's `## Context` or `## Consumers` nor in those of the Integration Checkpoint the Task names.
2. A test file knows a Migration Directory's list when its text cites the directory's last two path components joined by `/`, or the file names of two or more files the directory already holds.
3. The write-tasks skill says that a migration is a Shared Contract, names the tests that consume one, a command's exact output and an exact contract, and says how to find them.

## Non-Goals / Out of Scope

- Executing any authored command, or reading anything but tracked files of the repository.
- Detecting the consumers of a command's output or of an API contract mechanically; the skill text covers them.
- A release.

## Success Metrics

1. Success Metric: a fixture repository whose pending Task creates `db/migrations/003_c.sql` while `db/migrate_test.go` names `001_a.sql` and `002_b.sql` gets one `SC-MIGRATION-CONSUMERS-UNNAMED` error naming that test; naming it under `## Context` or `## Consumers` clears it.
2. Success Metric: a Task that creates no file in a Migration Directory, a completed Task and the QA Task get no such finding, and the active corpus of this repository reports the code at 0.
3. Success Metric: the write-tasks skill and its mirror carry the migration, command-output and exact-contract consumer guidance, and the spec guide and the roundfix skill's spec reference name the new code.
4. Success Metric, outside evidence: applied to the Indexus measurement of `references/sources.md` section 3, the rule names `test/integration/fiscal/migrate.test.ts` and `test/integration/fiscal/automatic-admission-registry.test.ts`, the two tests PR #375 had to name.

## Acceptance evidence

Success Metric 4 rests on the Indexus repository's commits and the measurement committed in `references/sources.md` sections 2 and 3 by the planning change, a repository this Spec did not build.

## Unreachable Acceptance

None.

## Decisions

- 2026-12-06: May Spec 0428 go up to the merge, touching the protected paths and adding an ADR? — "Sim, completa (Recomendado)" (ai-memory message `01a24bdd-3e7d-7260-b867-19bc3495ca3f`, from the Praetor, 11:58 BRT; verbatim in `references/sources.md` section 1).

Autonomous route: no person present; decisions taken from the Praetor's report, the Indexus corrections and the code read at `a7905b06`.

- delegated: 2026-12-06, techspec
  - question: How does the check decide that a test knows a Migration Directory's list?
  - options: it cites the directory's last two components or names two or more of its files; it cites any migration file name; it runs the tests
  - adopted: it cites the directory's last two components or names two or more of its files — one file name is often a fixture's own migration, two names or the directory are a list, and running tests is outside a structural check
  - under: Project Config
  - answer: none yet

## Open Questions

None.
