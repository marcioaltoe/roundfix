---
task: task_01
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: pending
type: backend
complexity: low
---

# Task 01: The catalog builds the Required Skills List from the embedded modules

## Overview

The Required Skills List pairs each module the binary embeds with the skills that module itself requires. This Task adds the builder `Catalog.RequiredSkillsList` to the Baseline catalog, with its two types and the schema constant, so the command of task_02 and the tests of the cut in task_04 read one function. The slice is verifiable on its own through the catalog's tests; no command, document or Governed Path changes.

## Requirements

1. MUST add, in `internal/baseline`, the constant `RequiredSkillsListSchema` with the value `roundfix/baseline-required-skills/v1`, the types `RequiredSkillsList` and `RequiredSkillsModule`, and the method `func (c *Catalog) RequiredSkillsList() (RequiredSkillsList, error)`, as the TechSpec's Interfaces section declares them, with the JSON keys `schema`, `modules`, `module` and `skills` in that order.
2. MUST hold invariants 1 to 3 of the TechSpec: one entry per embedded module in the order of `ModuleIDs()`; each entry's skills are that module's own `requiredSkills`, sorted, without the skills of a module it depends on; a module that requires no skill carries a non-nil empty slice, so it encodes as `"skills": []`, never `null`.
3. MUST add the test `TestRequiredSkillsListPairsEachModuleWithItsOwnSortedSkills` in `internal/baseline/required_skills_list_test.go`. It reads the embedded catalog and asserts, for every module, that the entry's skills equal the raw `requiredSkills` that `Catalog.Module` returns for it, sorted, so the test checks the function against the module files and not against itself, and that the schema field equals the constant.
4. MUST add the test `TestRequiredSkillsListEncodesAModuleWithoutSkillsAsAnEmptyList` in the same file. It asserts that the entry of `external-triage` (a module that requires no skill) marshals to `"skills":[]`, and that two calls marshal to the same bytes.
5. MUST NOT add a command, change a document, rename or remove a test, or change a Governed Path.

## Subtasks

- [ ] Add the schema constant, the two types and `Catalog.RequiredSkillsList`.
- [ ] Add the two catalog tests.

## Acceptance Criteria

- [ ] For every embedded module, the builder's entry equals the module's own `requiredSkills`, sorted, and the entries follow the order of `ModuleIDs()`.
- [ ] A module that requires no skill encodes `"skills": []`, and two calls produce the same bytes. Outside evidence: the Go standard library's documentation of `encoding/json` (https://pkg.go.dev/encoding/json, `Marshal`) states "Array and slice values encode as JSON arrays, except that []byte encodes as a base64-encoded string, and a nil slice encodes as the null JSON value." That passage is why the builder must return a non-nil empty slice and why the test marshals the entry instead of comparing Go values.

## Context

- interface: `internal/baseline/catalog.go`
- creates: `internal/baseline/required_skills_list.go`
- creates: `internal/baseline/required_skills_list_test.go`

## Consumers

None. The function, its types and its constant are new; no code outside this Task reads them until task_02 adds the command.

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/baseline -run '^(TestRequiredSkillsListPairsEachModuleWithItsOwnSortedSkills|TestRequiredSkillsListEncodesAModuleWithoutSkillsAsAnEmptyList)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestRequiredSkillsListPairsEachModuleWithItsOwnSortedSkills TestRequiredSkillsListEncodesAModuleWithoutSkillsAsAnEmptyList; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Goals (first), User Story 1, Core Feature 1, Core Feature 2.
- `_techspec.md` → System Architecture (Catalog), Interfaces, Invariants 1 to 3, Data Models (Required Skills List), API Contract 2, Testing Approach (Builder), Build Order 1, Decisions.
- ADR-0495.
