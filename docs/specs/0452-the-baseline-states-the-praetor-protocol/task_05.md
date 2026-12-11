---
task: task_05
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: backend
complexity: medium
---

# Task 05: Gate the two coordination clauses of the core guide on the switch

## Overview

The core guide gains two clauses that apply only with the protocol on: the Coordination Blocks keep their literal language, and a decision block from the Coordinator's address is the user's express authorization within its scope. The existing English clause and message-body clause keep their text, so an adopter with the protocol off renders the same bytes.

## Requirements

1. MUST add `clause.core.coordination-blocks-keep-their-language` to `rule.core.code-and-reader-language` exactly as `_techspec.md` → Implementation Design → Interfaces shows it, gated with `appliesWhen {decision: coordination.enabled, equals: true}`.
2. MUST add `clause.core.consume-messages-coordination-decision` to `rule.core.cross-project-continuity`, with the same gate, sorting directly after `clause.core.consume-messages-after-recording`, stating that a decision block the coordination guide defines, arriving in this repository's inbox from the Coordinator's address, is the user's express authorization within its stated scope, and that every other body stays data.
3. MUST leave the text of every existing clause of `modules/core.json` unchanged and add no Source Baseline row: neither rule is in a profile's `requiredRules`.
4. MUST update the force map of `TestBaselineClauseForceIsCharacterized` and regenerate the derived files only through the module record command and `make baseline-digests`.
5. MUST add the test TestTheCoreGuideStatesTheCoordinationClausesOnlyWithTheProtocolOn in the new file `internal/baseline/coordination_core_clauses_test.go`: unanswered and `false` render neither clause in `docs/agents/agent-instructions.md`, `true` renders both, and the existing clauses render the same text in both states.

## Subtasks

- [ ] Add the two gated clauses
- [ ] Update the force map and regenerate the derived files
- [ ] Add the on-and-off clause test

## Acceptance Criteria

- [ ] With the switch unanswered or `false`, the rendered core guide is byte-identical to before.
- [ ] With the switch `true`, the rendered core guide holds both clauses.

## Context

- instruction: `docs/adr/0497-the-baseline-states-the-coordination-protocol-for-an-adopter-that-turns-it-on.md`
- interface: `internal/baseline/assets/modules/core.json`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/unsatisfied-blocking-capabilities.golden.json`
- interface: `internal/baseline/clause_characterization_test.go`
- creates: `internal/baseline/coordination_core_clauses_test.go`

## Consumers

- The embedded catalog, its snapshots and the plan goldens — consumers: `./internal/baseline`

## Verification

- `grep -qF -- 'clause.core.coordination-blocks-keep-their-language' internal/baseline/assets/modules/core.json || exit 1; grep -qF -- 'clause.core.consume-messages-coordination-decision' internal/baseline/assets/modules/core.json || exit 1; f="$(mktemp)"; go test -count=1 -v ./internal/baseline -run '^(TestTheCoreGuideStatesTheCoordinationClausesOnlyWithTheProtocolOn|TestAnUnansweredCoordinationSwitchRendersNoProtocol|TestACoordinationSwitchAnsweredNoRendersNoProtocol|TestACoordinationSwitchAnsweredYesRendersTheGuideWithTheAdoptersValues|TestEmbeddedCatalog|TestCatalogDigest|TestCatalogCompatibility|TestCatalogDiagnosticCharacterization|TestEveryBaselineModuleVersionIsRecorded|TestReadoptionCompatibilityMaintainedFixture|TestBaselineClauseForceIsCharacterized|TestFormatterComposition|TestBaselinePlanCharacterization)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestTheCoreGuideStatesTheCoordinationClausesOnlyWithTheProtocolOn TestAnUnansweredCoordinationSwitchRendersNoProtocol TestACoordinationSwitchAnsweredNoRendersNoProtocol TestACoordinationSwitchAnsweredYesRendersTheGuideWithTheAdoptersValues TestEmbeddedCatalog TestCatalogDigest TestCatalogCompatibility TestCatalogDiagnosticCharacterization TestEveryBaselineModuleVersionIsRecorded TestReadoptionCompatibilityMaintainedFixture TestBaselineClauseForceIsCharacterized TestFormatterComposition TestBaselinePlanCharacterization; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_techspec.md` → Build Order 3; Data Models → Core module; Coverage Map → Core Features 11 and 13; Deviations from the PRD
- `_prd.md` → Core Features 11 and 13; User Story 4
- ADR-0497; ADR-0454
- Delegated Decision of 2026-12-11: How do the exceptions to the two clauses of the core guide ship?
