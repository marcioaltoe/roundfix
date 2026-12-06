---
task: task_02
spec: 0428-a-task-that-creates-a-migration-names-the-tests-that-know-the-migration-list
status: completed
type: docs
complexity: low
---

# Task 02: write-tasks teaches how to find the consumers of a migration, a command's output and a contract

## Overview

This Task delivers `_techspec.md` → Build Order 2: the guidance a mechanical rule cannot carry.

## Requirements

1. MUST add to the "Consumers of a shared contract" section of `skills/write-tasks/SKILL.md` one paragraph: a migration, a command's exact output and an exact API or file contract are Shared Contracts. A migration's consumers are the tests that list, copy or apply the migrations in order, and the tests whose teardown drops a table the migration now references; a command's are the tests that compare its exact output; a contract's are the tests that compare it byte for byte. Find them by searching the test files for the migration directory, the migration and table names, the command name and the contract's field names. The paragraph names `SC-MIGRATION-CONSUMERS-UNNAMED` as the check that refuses a migration whose list tests are named nowhere. Copy the file byte for byte to `.agents/skills/write-tasks/SKILL.md`.
2. MUST add `"SC-MIGRATION-CONSUMERS-UNNAMED"` to the required phrases of the write-tasks skill case in `skills/baseline_skill_contract_test.go`, changing nothing else in that file.
3. MUST then run `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, never editing the record by hand.

## Subtasks

- [ ] Write the paragraph and mirror it.
- [ ] Require the code in the skill contract test and record the skill version.

## Acceptance Criteria

- [ ] Both copies of the write-tasks skill carry the guidance and name the code, and the skill contract and version tests pass.

## Context

- instruction: `docs/adr/0459-a-task-that-creates-a-migration-names-every-test-that-knows-the-migration-list.md`
- interface: `skills/write-tasks/SKILL.md`
- interface: `.agents/skills/write-tasks/SKILL.md`
- interface: `skills/baseline_skill_contract_test.go`
- interface: `skills/testdata/owned-skill-versions.json`

## Consumers

- the write-tasks skill text — consumers: `./skills`

## Verification

- `tr -s '[:space:]' ' ' < skills/write-tasks/SKILL.md | grep -qF 'SC-MIGRATION-CONSUMERS-UNNAMED' && cmp -s skills/write-tasks/SKILL.md .agents/skills/write-tasks/SKILL.md && go test -count=1 -timeout 20m ./skills` — expected: exit 0; both copies carry the guidance and the code, and the skill contract and version tests pass.

## References

- `_prd.md` → Goals; Core Feature 3; Success Metric 3
- `_techspec.md` → System Architecture; Coverage Map; Build Order 2
- ADR-0459

## Result

Skills loaded: implement-task, golang-testing, testing-boss, evidence-gate

- Added consumer discovery guidance for migrations, exact command output, and exact API or file contracts, including `SC-MIGRATION-CONSUMERS-UNNAMED`. Before the edit that code was absent from the skill. The source and installed copies compare byte for byte (`cmp -s`, exit 0).
- Added the code to the write-tasks skill contract. `go test ./skills -run '^TestAuthoringSkillsStateTheProofRules$' -count=1` passed.
- Ran the required skill version recorder; its first sandboxed run was denied access to the installed mirror, and the authorized rerun passed, recording version 0.0.43. The Daemon owns the declared Verification.
