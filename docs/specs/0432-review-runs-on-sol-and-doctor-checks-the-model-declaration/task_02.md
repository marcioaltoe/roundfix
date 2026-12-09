---
task: task_02
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
status: pending
type: backend
complexity: medium
---

# Task 02: Doctor names each field of the Authoring Model Declaration that differs

## Overview

Adds `AuthoringDeclarationDifferences`, a pure comparison of a declared
`skills.authoring.claude` harness with `RecommendedAuthoringDeclaration()`,
and makes the Doctor Command's `authoring-models` line warn with each phase
and field that differs. A repository whose declaration equals the
recommendation sees the line it sees today.

## Requirements

The amendments of 2026-12-08 that the plan of Spec 0434 recorded (its Codex-harness decision record, numbered after this Spec's ADRs) amended ADR-0401 (the harness `codex` in the Authoring Model Declaration) and ADR-0430 (a fallback for `research`, `haiku` at `medium`, and for the reader entry, `sonnet` at `low`). Spec 0434 delivers those amendments and depends on Spec 0431. Spec 0431 delivers the state before them: Claude Code only, and the reader entry without a fallback. The difference between this Task and the current text of ADR-0401 and ADR-0430 is not a conflict, because it is the decided delivery order; do not stop for it.

1. MUST add `AuthoringDifference` and `AuthoringDeclarationDifferences` with
   the signatures of the TechSpec's Interfaces, reading the recommendation only
   from `RecommendedAuthoringDeclaration()`; no recommended authoring value is
   repeated in code or in a test (invariant 4).
2. MUST compare the model and reasoning effort of `idea`, `prd`, `techspec`,
   `tasks` and `research`, and the fallback of the four Authoring Phases, in
   the item order, wording and case rule of API Contract 2; a phase the
   declaration leaves out yields only its `not declared` item.
3. MUST NOT compare the research `tools` list, and MUST keep today's warning
   for a research entry without `tools`, after the items (invariant 5).
4. MUST give the `authoring-models` line the status `warn`, the detail and the
   next action of API Contract 2 when at least one item exists, appended after
   an existing installed-files problem and never hiding it; it never returns
   `failed` and never changes the exit code of `roundfix doctor`.
5. MUST print, byte for byte, today's line when the declaration equals the
   recommendation (invariant 8), and MUST leave the Project Config with the
   same bytes after the command.
6. MUST test the comparison in `TestAuthoringDeclarationDifferencesNamesEachField`,
   a table that starts from `RecommendedAuthoringDeclaration()` and changes one
   field per case (equal, a changed model, a changed effort, a changed fallback,
   a missing phase, a missing fallback, another tools list), and the Doctor
   line in `TestDoctorNamesTheAuthoringFieldsThatDiffer` and
   `TestDoctorKeepsTheAuthoringLineForTheRecommendedDeclaration`, with the
   existing Doctor fixtures of the authoring reports.
7. MUST describe the difference items, their order and next action in the
   `authoring-models` section of the Doctor guide, with an example line that
   holds a `<phase>.reasoning_effort` item, and re-record the Behavior
   Surface record with the `-record-skill-coverage` step of
   `TestTheSkillCoverageMapIsCurrent`.

## Subtasks

- [ ] Comparison type and function beside the Recommended Authoring Declaration.
- [ ] `authoring-models` warning wording, order and next action.
- [ ] Table test of the comparison and Doctor tests of the line, exit code and unchanged bytes.
- [ ] Doctor guide text and the Behavior Surface record.

## Acceptance Criteria

- [ ] A declaration that differs in one field makes Doctor name exactly that phase and field with both values, and Doctor exits as it did without the difference.
- [ ] The recommended declaration prints today's `authoring-models` line unchanged.
- [ ] A changed research tools list yields no item.

## Context

- interface: `docs/user-guide/commands/doctor.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `internal/config/authoring_recommendation.go`
- interface: `internal/config/authoring_recommendation_test.go`
- interface: `internal/cli/authoring_reports.go`
- interface: `internal/cli/authoring_reports_test.go`

## Consumers

- The `authoring-models` line of `roundfix doctor` and the Recommended Authoring Declaration it reads — consumers: `./internal/config`, `./internal/cli`
- The Doctor guide's Behavior Surface fingerprint — consumers: `./internal/docscontract`

## Verification

- `grep -q 'func AuthoringDeclarationDifferences' internal/config/authoring_recommendation.go && go test -count=1 ./internal/config ./internal/cli` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^TestAuthoringDeclarationDifferencesNamesEachField$' ./internal/config 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestAuthoringDeclarationDifferencesNamesEachField "` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestDoctorNamesTheAuthoringFieldsThatDiffer|TestDoctorKeepsTheAuthoringLineForTheRecommendedDeclaration)$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestDoctorNamesTheAuthoringFieldsThatDiffer TestDoctorKeepsTheAuthoringLineForTheRecommendedDeclaration; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.

- `grep -qE '(idea|prd|techspec|tasks|research)\.reasoning_effort' docs/user-guide/commands/doctor.md && out="$(go test -count=1 -tags docscontract -v -run '^TestTheSkillCoverageMapIsCurrent$' ./internal/docscontract 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestTheSkillCoverageMapIsCurrent "` — expected: exit 0.

## References

- `_prd.md` → Goals 3 and 5, User Story 3, Core Features 6, 7 and 9, Success Metric 2.
- `_techspec.md` → Build Order 2, API Contract 2, Interfaces (invariants 4, 5, 6, 8), Risks (Spec 0431 lands first).
- ADR-0462, ADR-0415, ADR-0220.
