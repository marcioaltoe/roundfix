---
task: task_01
spec: 0428-a-task-that-creates-a-migration-names-the-tests-that-know-the-migration-list
status: pending
type: backend
complexity: medium
---

# Task 01: spec check refuses a migration whose list tests are named nowhere

## Overview

This Task delivers `_techspec.md` → Build Order 1: the migration consumer detector, its registration, its documentation and the glossary entry. It answers the parked Runs of `references/sources.md` section 2. It is shaped by Delegated Decision of 2026-12-06: How does the check decide that a test knows a Migration Directory's list?

## Requirements

1. MUST add `internal/speccheck/migration_consumers.go` with `CodeMigrationConsumersUnnamed = "SC-MIGRATION-CONSUMERS-UNNAMED"` and `detectMigrationConsumers`, as `_techspec.md` → System Architecture defines the Migration Directory, the test files and when a test knows a directory's list, reading tracked files and executing no authored command. Each finding carries severity error and the summary, location and fix of `_techspec.md` → API Contract 1.
2. MUST call the detector next to `detectConsumerDeclarations` in `internal/speccheck/citations.go`, with the same skip when the manifest is missing, and list `{code: CodeMigrationConsumersUnnamed, stage: StageTasks}` in `stagedDetectors` of `internal/speccheck/coherence.go`.
3. MUST add `internal/speccheck/migration_consumers_test.go` with `TestSpecCheckRequiresTheTestsThatKnowTheMigrationList`, calling `t.Parallel()` first, over a fixture Git repository: a pending Task creating `db/migrations/003_c.sql` while the tracked `db/migrate_test.go` names `001_a.sql` and `002_b.sql` gets exactly one finding with API Contract 1's text; the same Task naming the test under `## Context`, as a Consumers suite, or through the Context of the checkpoint it names gets none; a test naming a single migration file, a Task creating a file outside a Migration Directory, a completed Task and the QA Task get none.
4. MUST add `"SC-MIGRATION-CONSUMERS-UNNAMED": 0` to `internal/docscontract/testdata/corpus-golden.json`, with one sentence in its `update` text, and to the pinned copy in `internal/spec/archive_layout_characterization_test.go`.
5. MUST document the code in `docs/user-guide/commands/spec.md` next to `SC-CONSUMERS-UNPROVEN`, and in `skills/roundfix/references/spec.md` copied byte for byte to `.agents/skills/roundfix/references/spec.md`; then run `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` and `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, never editing their records by hand.
6. MUST add the glossary entry for **Migration Directory** to `CONTEXT.md` through domain-modeling, with the definition `_techspec.md` → Glossary gives and a link to ADR-0459.

## Subtasks

- [ ] Add the detector and register it.
- [ ] Add its test and the corpus counts.
- [ ] Document the code and record the skill version and coverage.
- [ ] Write the glossary entry.

## Acceptance Criteria

- [ ] A Task that creates a migration while a list test is named nowhere gets one error per unnamed test, and naming the test clears it.
- [ ] Tasks outside the trigger get no finding, and the active corpus reports the code at 0.
- [ ] The spec guide, both copies of the roundfix spec reference and `CONTEXT.md` name the code and the term.

## Context

- instruction: `docs/adr/0459-a-task-that-creates-a-migration-names-every-test-that-knows-the-migration-list.md`
- instruction: `internal/speccheck/consumers.go`
- interface: `internal/speccheck/citations.go`
- interface: `internal/speccheck/coherence.go`
- creates: `internal/speccheck/migration_consumers.go`
- creates: `internal/speccheck/migration_consumers_test.go`
- interface: `internal/docscontract/testdata/corpus-golden.json`
- interface: `internal/spec/archive_layout_characterization_test.go`
- interface: `docs/user-guide/commands/spec.md`
- interface: `skills/roundfix/references/spec.md`
- interface: `.agents/skills/roundfix/references/spec.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`
- interface: `CONTEXT.md`

## Consumers

- the `spec check` findings and the corpus counts — consumers: `./internal/speccheck`, `./internal/spec`, `./internal/cli`, `./internal/delivery`

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^TestSpecCheckRequiresTheTestsThatKnowTheMigrationList$' ./internal/speccheck 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- '--- PASS: TestSpecCheckRequiresTheTestsThatKnowTheMigrationList ' || { echo 'missing PASS: TestSpecCheckRequiresTheTestsThatKnowTheMigrationList' >&2; exit 1; }; grep -q 'SC-MIGRATION-CONSUMERS-UNNAMED' internal/docscontract/testdata/corpus-golden.json && go test -count=1 -timeout 20m ./internal/speccheck ./internal/spec ./internal/delivery && go test -count=1 -timeout 30m ./internal/cli` — expected: exit 0; the test passes by name, the golden lists the code, and every package that reads findings passes.
- `grep -F -- '**Migration Directory**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Migration Directory\*\*(:| —( |$))' && tr -s '[:space:]' ' ' < docs/user-guide/commands/spec.md | grep -qF 'SC-MIGRATION-CONSUMERS-UNNAMED' && cmp -s skills/roundfix/references/spec.md .agents/skills/roundfix/references/spec.md && go test -count=1 -timeout 20m ./skills && go test -count=1 -timeout 30m -tags docscontract ./internal/docscontract` — expected: exit 0; the glossary defines the term, the guide names the code, the skill copies match, and the skill and documentation contracts, the corpus included, pass.

## References

- `_prd.md` → Goals; Core Feature 1; Core Feature 2; Success Metric 1; Success Metric 2; Success Metric 4; Decisions
- `_techspec.md` → System Architecture; Interfaces; API Contract 1; Coverage Map; Testing Approach; Build Order 1; Glossary
- ADR-0459, ADR-0455
