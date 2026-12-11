---
task: task_01
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: backend
complexity: medium
---

# Task 01: Let an optional boolean switch activate a module and gate a clause

## Overview

The Baseline catalog validator accepts an optional boolean decision with a boolean default as a switch: its `equals` effects may activate modules, include and exclude artifacts and require decisions, and a clause may be gated on it with `equals`. Nothing in the embedded catalog uses the switch yet, so every adopter renders the same bytes; synthetic catalogs prove the new acceptance and that every other optional decision keeps today's refusals.

## Requirements

1. MUST accept, for a decision that is `optional: true`, of type `boolean` and with a boolean `default`, effects whose `when` is `{equals: <boolean>}` and that carry `activateModules`, `includeArtifacts`, `excludeArtifacts` and `requireDecisions`, as `_techspec.md` → Implementation Design → Interfaces shows for `coordination.enabled`.
2. MUST accept a clause `appliesWhen` of the form `{decision: <optional boolean switch>, equals: <boolean>}`, and the planner MUST read an unanswered switch as its default when it decides whether that clause applies.
3. MUST keep every refusal that applies today to an optional decision that is not a boolean with a boolean default: an optional string or enum still may declare only `when {present: true}` effects with `renderBindings`, and a clause gate on anything but an optional enum or such a switch is still refused with today's messages.
4. MUST leave the planner's handling of an unanswered decision unchanged: the effects of an unanswered switch are skipped, so a module or artifact named only by its effects is not active.
5. MUST add the tests in a new file, `internal/baseline/coordination_switch_validate_test.go`, named TestAnOptionalBooleanSwitchMayActivateAModuleAndRequireDecisions, TestAnOptionalBooleanSwitchMayGateAClause, TestAnOptionalStringOrEnumKeepsTheSwitchRefusals, each building its synthetic catalog from the embedded assets with the existing `cloneEmbeddedAssets` and `replaceAsset` helpers.
6. MUST NOT change any file under `internal/baseline/assets/`.

## Subtasks

- [ ] Add the optional-switch predicate to the catalog validator
- [ ] Widen the optional-decision effect rule for a switch
- [ ] Widen the clause gate rule for a switch
- [ ] Add the three synthetic-catalog tests

## Acceptance Criteria

- [ ] A synthetic catalog whose optional boolean switch activates a module, includes an artifact and requires a decision loads, and the same effects on an optional string are refused with today's message.
- [ ] A synthetic catalog with a clause gated on the switch loads, and a plan without the switch's answer leaves the clause out while an answer of `true` renders it.
- [ ] The embedded catalog still loads and `TestEmbeddedCatalog` and the existing gate and optional-decision tests pass unchanged.

## Context

- instruction: `docs/adr/0497-the-baseline-states-the-coordination-protocol-for-an-adopter-that-turns-it-on.md`
- interface: `internal/baseline/catalog_validate.go`
- creates: `internal/baseline/coordination_switch_validate_test.go`

## Consumers

- The catalog validator's acceptance and refusal rules — consumers: `./internal/baseline`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/baseline -run '^(TestAnOptionalBooleanSwitchMayActivateAModuleAndRequireDecisions|TestAnOptionalBooleanSwitchMayGateAClause|TestAnOptionalStringOrEnumKeepsTheSwitchRefusals|TestEmbeddedCatalog|TestAClauseGateOnPresence|TestTheCatalogRefusesADefaultForACodeLanguageException|TestAnOptionalDecisionWithoutADefaultIsRefused|TestAClauseGateOnARequiredDecisionIsRefused)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestAnOptionalBooleanSwitchMayActivateAModuleAndRequireDecisions TestAnOptionalBooleanSwitchMayGateAClause TestAnOptionalStringOrEnumKeepsTheSwitchRefusals TestEmbeddedCatalog TestAClauseGateOnPresence TestTheCatalogRefusesADefaultForACodeLanguageException TestAnOptionalDecisionWithoutADefaultIsRefused TestAClauseGateOnARequiredDecisionIsRefused; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_techspec.md` → Build Order 1; System Architecture → Catalog validator; Implementation Design → Interfaces (`optionalSwitch`)
- `_prd.md` → Core Features 1 and 2; Goal 2
- ADR-0497; ADR-0454
