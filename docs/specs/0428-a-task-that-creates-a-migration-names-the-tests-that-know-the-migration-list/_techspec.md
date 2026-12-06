---
spec: 0428-a-task-that-creates-a-migration-names-the-tests-that-know-the-migration-list
prd: _prd.md
created: 2026-12-06
---

# A Task that creates a migration names the tests that know the migration list — Technical Spec

## Executive Summary

A new detector in `internal/speccheck`, beside the Consumer Declaration detector, finds each pending non-QA Task that creates a file in a Migration Directory, lists the repository's tracked test files that know that directory's list, and reports each one the Task names nowhere. It reads tracked files only, through the `git ls-files` listing the check already uses, and executes no authored command. The write-tasks skill gets the guidance a mechanical rule cannot carry: command output and exact contracts. The trade-off is a false positive for a test that cites the directory without depending on it; naming it as an `instruction:` path clears it at the cost of one line.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call. Source: `docs/agents/cli.md`.
- Active ADR obligations: applicable — ADR-0459 is written by this Spec; ADR-0455 applies unchanged; ADR Alternatives relates each. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected paths authorized by the maintainer's decision of 2026-12-06. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0428-a-task-that-creates-a-migration-names-the-tests-that-know-the-migration-list/_authorization.md`; bounded files: `skills/write-tasks/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `.agents/skills/roundfix/references/spec.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `internal/docscontract/testdata/corpus-golden.json`, `internal/speccheck/coherence.go`, `internal/spec/archive_layout_characterization_test.go`, `skills/baseline_skill_contract_test.go`.

## System Architecture

- Migration consumer detector (`internal/speccheck/migration_consumers.go`, new). For each Task of the graph that is not completed and not the QA Task, it takes every `creates:` path of its Context whose parent directory is a Migration Directory: a directory with a path component equal, ignoring case, to `migrations`, `migration` or `migrate`, holding at least one tracked file with the created file's extension. It lists the tracked test files: names ending in `_test.go`, `_test.py` or `_test.rs`, names starting with `test_` and ending in `.py`, and names holding `.test.` or `.spec.` before a `js`, `jsx`, `mjs`, `cjs`, `ts`, `tsx`, `mts` or `cts` extension. A test file knows the directory's list when its text holds the directory's last two path components joined by `/`, or the file names of two or more tracked files of the directory. Each such test file not named by a Context entry or a Consumer Declaration suite of the Task, or of the Integration Checkpoint its Consumers name, is one finding.
- Stage registration (`internal/speccheck/coherence.go`, `stagedDetectors`): the code runs at the Tasks stage. The detector is called beside `detectConsumerDeclarations` in `internal/speccheck/citations.go`.
- Guidance (`skills/write-tasks/SKILL.md`, "Consumers of a shared contract", mirrored): a migration, a command's exact output and an exact contract are Shared Contracts; their consumers and how to find them.

## Implementation Design

### Interfaces

```go
// internal/speccheck
const CodeMigrationConsumersUnnamed = "SC-MIGRATION-CONSUMERS-UNNAMED"
func detectMigrationConsumers(result *Result, repoRoot string, graph *spec.Graph) error
```

### Data Models

None.

### API Contracts

1. API Contract 1, `roundfix spec check` finding: code `SC-MIGRATION-CONSUMERS-UNNAMED`, severity `error`, summary `<task file> creates <migration path> but names nowhere <test path>, which knows the list of <directory>`, located at the Task file's `## Context` heading, with the fix `Name <test path> under ## Context (interface: when the Task changes it, instruction: when it only reads it) or as a consumer suite under ## Consumers, following the write-tasks rule "Consumers of a shared contract".`

### Surface Transcripts

None. The finding appears only over a Spec whose Task creates a migration, which no Spec of this repository does; API Contract 1 fixes its text, and Build Order 1's test asserts it over a fixture repository.

## Coverage Map

- Goal 1, Core Feature 1, Core Feature 2, Success Metric 1, Success Metric 2, Success Metric 4 → Migration consumer detector and Stage registration.
- Goal 2, Core Feature 3, Success Metric 3 → Guidance.

Deviations from the PRD: None.

## Absence Evidence

1. `detectMigrationConsumers` — command: `grep -rniE "migration" internal/speccheck --include=*.go`; result: no detector reads a migration directory or a test file's text.

## ADR Alternatives

- ADR-0459: written by this Spec; the design takes its decision and none of its rejected options.
- ADR-0455: applied unchanged; the strict check refuses the finding, so `deliver start` refuses the Spec before a Run.

## Integration Points

Adopters receive the detector with the next release and the guidance at their next skill sync.

## Testing Approach

`internal/speccheck` gets a fixture-repository test: a Task creating `db/migrations/003_c.sql` while `db/migrate_test.go` names `001_a.sql` and `002_b.sql` gets one finding with API Contract 1's text; the same Task naming the test under `## Context`, under `## Consumers`, or through its checkpoint gets none; a test naming one file only, a Task creating outside a Migration Directory, a completed Task and the QA Task get none. The corpus golden records the code at 0. `skills/baseline_skill_contract_test.go` requires the new code in the write-tasks skill.

## Build Order

1. The detector, its stage registration, its test, the corpus golden, the spec guide and the roundfix skill's spec reference.
2. The write-tasks guidance and its contract test (depends on: 1).
3. Final QA gate (depends on: 2).

## Risks & Considerations

- A test that cites the directory without depending on its list is a false positive; naming it as `instruction:` costs one line and records that the author read it.
- A migration tool that keeps its files outside a directory so named is not detected; the guidance still covers it.

## Glossary

- adds: **Migration Directory** — a directory with a path component named `migrations`, `migration` or `migrate` that holds tracked files of the extension a Task creates there; a test that cites it or two of its file names consumes its list, and `roundfix spec check` requires the Task to name that test (ADR-0459).

## Decisions

- Delegated Decision of 2026-12-06: How does the check decide that a test knows a Migration Directory's list?
