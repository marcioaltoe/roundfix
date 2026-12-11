---
task: task_04
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: backend
complexity: medium
---

# Task 04: State the remaining rules of the Coordination Protocol in the guide

## Overview

The module `coordination` gains the rules that complete the guide after the channel: the Inbox Watch, what a message is, the urgent subject, when to send, the authorization, the rule of a Run and the Spec events. An adopter with the protocol on reads the whole protocol in one guide; an adopter with it off renders nothing new.

## Requirements

1. MUST add to the module file Task 03 created, `internal/baseline/assets/modules/coordination.json`, the rules `rule.coordination.inbox-watch`, `rule.coordination.messages`, `rule.coordination.urgent-subject`, `rule.coordination.when-to-send`, `rule.coordination.authorization`, `rule.coordination.runs` and `rule.coordination.spec-events`, each with clauses in the existing shape and the coverage id `coverage.coordination`, stating `_prd.md` → Core Features 6, 7, 8, 9, 11, 12 and 14 in that order.
2. MUST keep every clause free of tokens and adopter values: clauses say "the Coordinator's inbox" and "the Inbox Watch", and state that the adopter provides the watch and the stop hook.
3. MUST state the urgent subject with the literal prefix `URGENTE:` and its four harms, and the Spec events with the seven event names of `_prd.md` → Core Feature 14 (`nova`, `autorizada`, `iniciada`, `prazo proposto`, `bloqueada`, `concluída`, `cancelada`).
4. MUST keep the always-on message rules of the core guide unchanged (`_prd.md` → Core Feature 7).
5. MUST update the hand-written corpus file Task 03 created, `internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/corpus/docs/agents/coordination.md`, when its span changes, update the force map of `TestBaselineClauseForceIsCharacterized`, and regenerate the derived files only through the module record command and `make baseline-digests`.
6. MUST add the test TestTheCoordinationGuideStatesEveryRuleOfTheProtocol in the new file `internal/baseline/coordination_rules_test.go`: with the switch on and the fixture values, the rendered guide holds each new rule, the prefix `URGENTE:`, each of the seven event names and the line that a block with `pedido: -` records a decision given directly in the Coordinator's session; with the switch off none of them renders.

## Subtasks

- [ ] Write the seven rules and their clauses
- [ ] Update the Source Baseline corpus span
- [ ] Update the force map and regenerate the derived files
- [ ] Add the rule-coverage test

## Acceptance Criteria

- [ ] The rendered guide states every rule of `_prd.md` → Core Features 6 to 9, 11, 12 and 14.
- [ ] No clause contains a token or a value of this repository.
- [ ] The formatter goldens and the off-state render are unchanged.

## Context

- instruction: `docs/adr/0497-the-baseline-states-the-coordination-protocol-for-an-adopter-that-turns-it-on.md`
- interface: `internal/baseline/assets/source-baselines/index.json`
- interface: `internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/manifest.json`
- interface: `internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/baseline.json`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/unsatisfied-blocking-capabilities.golden.json`
- interface: `internal/baseline/clause_characterization_test.go`
- creates: `internal/baseline/coordination_rules_test.go`

## Consumers

- The embedded catalog, its snapshots, the plan goldens and the Source Baseline — consumers: `./internal/baseline`

## Verification

- `for r in inbox-watch messages urgent-subject when-to-send authorization runs spec-events; do grep -qF -- "rule.coordination.$r" internal/baseline/assets/modules/coordination.json || { printf 'missing rule: %s\n' "$r" >&2; exit 1; }; done; f="$(mktemp)"; go test -count=1 -v ./internal/baseline -run '^(TestTheCoordinationGuideStatesEveryRuleOfTheProtocol|TestAnUnansweredCoordinationSwitchRendersNoProtocol|TestACoordinationSwitchAnsweredNoRendersNoProtocol|TestACoordinationSwitchAnsweredYesRendersTheGuideWithTheAdoptersValues|TestEmbeddedCatalog|TestCatalogDigest|TestCatalogCompatibility|TestCatalogDiagnosticCharacterization|TestEveryBaselineModuleVersionIsRecorded|TestReadoptionCompatibilityMaintainedFixture|TestBaselineClauseForceIsCharacterized|TestFormatterComposition|TestBaselinePlanCharacterization)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestTheCoordinationGuideStatesEveryRuleOfTheProtocol TestAnUnansweredCoordinationSwitchRendersNoProtocol TestACoordinationSwitchAnsweredNoRendersNoProtocol TestACoordinationSwitchAnsweredYesRendersTheGuideWithTheAdoptersValues TestEmbeddedCatalog TestCatalogDigest TestCatalogCompatibility TestCatalogDiagnosticCharacterization TestEveryBaselineModuleVersionIsRecorded TestReadoptionCompatibilityMaintainedFixture TestBaselineClauseForceIsCharacterized TestFormatterComposition TestBaselinePlanCharacterization; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_techspec.md` → Build Order 3; Data Models → Module coordination; Coverage Map
- `_prd.md` → User Stories 3 and 4; Core Features 6, 7, 8, 9, 11, 12 and 14
- ADR-0497; ADR-0383; ADR-0458; ADR-0330; ADR-0186
