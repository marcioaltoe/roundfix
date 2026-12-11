---
task: task_03
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: backend
complexity: high
---

# Task 03: Render the coordination guide and root section for an adopter that turns the protocol on

## Overview

The catalog gains the switch `coordination.enabled` and its three values, the module `coordination` with its root block and guide, the guide's preamble, its `## Coordination Blocks` section and its first rule, the channel; every profile offers the switch and the Source Baseline carries the guide's entry. An adopter that never answers, or answers no, renders exactly what it renders today and is not asked; an adopter that answers yes with its own values renders the guide with those values. Later Tasks add the remaining rules, the two gated clauses of the core guide and the value checks.

## Requirements

1. MUST add to `decisions.json`, beside `secondbrain.enabled`, the switch `coordination.enabled` exactly as `_techspec.md` → Implementation Design → Interfaces shows it, and the three string decisions `coordination.destination`, `coordination.user` and `coordination.inbox_watch` with no `default`, no `suggestion` and no `optional`, each with one `when {present: true}` effect that binds its token as `language.reader` binds its own.
2. MUST render the three tokens through `renderProjectDecision`: the destination and the watch as code spans, the user in capitals; each value passes `validateStructuredRenderText` and is escaped as `language.reader` is.
3. MUST add the module `coordination` (`kind: workflow`, `dependsOn: ["core"]`, no required skill) holding `root.coordination`, `guide.coordination` at `docs/agents/coordination.md` and the rule `rule.coordination.channel` with clauses stating `_prd.md` → Core Feature 5, using the coverage id `coverage.coordination`; no clause holds a token or an adopter's value.
4. MUST add the templates `templates/root/coordination.md` (the root section making the guide mandatory for every session outside a Run, `_prd.md` → Core Feature 4) and `templates/guides/coordination.md` (the preamble with the destination and the watch, `{{artifact.rules}}`, and `## Coordination Blocks` with the three blocks copied byte for byte from `_prd.md` → Core Feature 10, the second beginning `DECISÃO DE {{coordination.user}}` and using that one form wherever a block names the user), and register both and the three tokens in `templates/index.json`.
5. MUST list `root.coordination` after `root.core` in the `universal` level of `modules/core.json` and add `guide.coordination` to its `semanticOwners`; MUST list the module and offer the switch in each of the five profiles, keeping the three values out of every profile's `entryDecisions`.
6. MUST add the hand-written corpus file `corpus/docs/agents/coordination.md` with one marker pair and one manifest row, id `contract.coordination.protocol`, kind `operational-contract`, carrier `docs/agents/coordination.md`, and raise `maintainedSourceBaselineEntries` in `preservation_test.go` from 163 to 164.
7. MUST NOT ask the switch of an adopter that has not recorded it in the interactive flow, as `auth.base_path` is not asked, so `TestHumanBaselineFirstAdoptionPromptSequenceCharacterization` passes without an edit; an adopter that recorded yes gets the existing keep-or-change prompt and then the prompts of the three values (`_techspec.md` → API Contract 4).
8. MUST update the pinned lists that move — the module list of `TestEmbeddedCatalog` and the force map of `TestBaselineClauseForceIsCharacterized` — and regenerate the derived files only through the module record command (`go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1`) and `make baseline-digests`, never by hand, as `_authorization.md` → Sanctioned regeneration lists them.
9. MUST add the tests TestAnUnansweredCoordinationSwitchRendersNoProtocol, TestACoordinationSwitchAnsweredNoRendersNoProtocol, TestACoordinationSwitchAnsweredYesRendersTheGuideWithTheAdoptersValues in the new file `internal/baseline/coordination_render_test.go`: unanswered and `false` render no coordination guide, no root section and no line of protocol text; `true` with the fixture values `fixture-space/coordinator`, `Ana Souza` and `scripts/watch-inbox.sh` renders the guide with those values, with zero occurrences of `default/praetor`, `Marcio` and `vigiar-caixa`, and with the three blocks equal to the PRD's, the second headed `DECISÃO DE ANA SOUZA`; the test holds the expected blocks itself.
10. MUST add the tests TestTheInteractiveBaselineDoesNotAskAnUnrecordedCoordinationSwitch, TestTheInteractiveBaselineAsksTheCoordinationValuesAfterARecordedYes in the new file `internal/cli/baseline_coordination_prompt_test.go`.
11. MUST keep the formatter goldens and their fixture unchanged: `TestFormatterComposition` passing with them unchanged is the proof of Success Metric 1.

## Subtasks

- [ ] Add the switch and the three value decisions with their render bindings
- [ ] Add the module, its channel rule, the root and guide templates and the coverage id
- [ ] Wire the core hierarchy and owner, the five profiles and the Source Baseline entry
- [ ] Skip the unrecorded switch in the interactive flow
- [ ] Update the pinned lists and regenerate the derived files
- [ ] Add the render and prompt tests

## Acceptance Criteria

- [ ] An unanswered or `false` switch renders the same files as before, and the formatter goldens are unchanged.
- [ ] A `true` switch with fixture values renders `docs/agents/coordination.md` and the root section with those values and none of this repository's.
- [ ] The three blocks in the rendered guide equal the PRD's, with the user's name in capitals.
- [ ] The interactive flow does not ask an unrecorded switch and asks the three values after a recorded yes.
- [ ] Every derived file listed in this Task's Context is regenerated by the sanctioned commands, and no other Governed Path changes.

## Context

- instruction: `docs/adr/0497-the-baseline-states-the-coordination-protocol-for-an-adopter-that-turns-it-on.md`
- interface: `internal/baseline/assets/decisions.json`
- creates: `internal/baseline/assets/modules/coordination.json`
- interface: `internal/baseline/assets/modules/core.json`
- interface: `internal/baseline/assets/templates/index.json`
- creates: `internal/baseline/assets/templates/root/coordination.md`
- creates: `internal/baseline/assets/templates/guides/coordination.md`
- interface: `internal/baseline/assets/coverage.json`
- interface: `internal/baseline/assets/profiles/go-cli-tui.json`
- interface: `internal/baseline/assets/profiles/go-cli-typescript-monorepo.json`
- interface: `internal/baseline/assets/profiles/python.json`
- interface: `internal/baseline/assets/profiles/rust-cli.json`
- interface: `internal/baseline/assets/profiles/standard-typescript-monorepo.json`
- creates: `internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/corpus/docs/agents/coordination.md`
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
- interface: `internal/baseline/project_decision_render.go`
- interface: `internal/cli/baseline_human.go`
- interface: `internal/baseline/catalog_test.go`
- interface: `internal/baseline/preservation_test.go`
- interface: `internal/baseline/clause_characterization_test.go`
- creates: `internal/baseline/coordination_render_test.go`
- creates: `internal/cli/baseline_coordination_prompt_test.go`

## Consumers

- The embedded catalog, its snapshots, the plan goldens and the Source Baseline — consumers: `./internal/baseline`
- The interactive prompt sequence of the Baseline Command — consumers: `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/baseline -run '^(TestAnUnansweredCoordinationSwitchRendersNoProtocol|TestACoordinationSwitchAnsweredNoRendersNoProtocol|TestACoordinationSwitchAnsweredYesRendersTheGuideWithTheAdoptersValues|TestEmbeddedCatalog|TestCatalogDigest|TestCatalogCompatibility|TestCatalogDiagnosticCharacterization|TestEveryBaselineModuleVersionIsRecorded|TestReadoptionCompatibilityMaintainedFixture|TestBaselineClauseForceIsCharacterized|TestFormatterComposition|TestBaselinePlanCharacterization)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestAnUnansweredCoordinationSwitchRendersNoProtocol TestACoordinationSwitchAnsweredNoRendersNoProtocol TestACoordinationSwitchAnsweredYesRendersTheGuideWithTheAdoptersValues TestEmbeddedCatalog TestCatalogDigest TestCatalogCompatibility TestCatalogDiagnosticCharacterization TestEveryBaselineModuleVersionIsRecorded TestReadoptionCompatibilityMaintainedFixture TestBaselineClauseForceIsCharacterized TestFormatterComposition TestBaselinePlanCharacterization; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli -run '^(TestTheInteractiveBaselineDoesNotAskAnUnrecordedCoordinationSwitch|TestTheInteractiveBaselineAsksTheCoordinationValuesAfterARecordedYes|TestHumanBaselineFirstAdoptionPromptSequenceCharacterization)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestTheInteractiveBaselineDoesNotAskAnUnrecordedCoordinationSwitch TestTheInteractiveBaselineAsksTheCoordinationValuesAfterARecordedYes TestHumanBaselineFirstAdoptionPromptSequenceCharacterization; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_techspec.md` → Build Order 3 and 4 (interactive flow); Implementation Design → Interfaces, Data Models; API Contract 4; Coverage Map
- `_prd.md` → Goals 1, 2 and 3; User Stories 1, 2 and 5; Core Features 1, 2, 3, 4, 5 and 10; Success Metric 1; Success Metric 2
- ADR-0497; ADR-0118; ADR-0330; ADR-0186; ADR-0444
- Delegated Decision of 2026-12-11: Does the interactive Baseline Command ask an adopter that never answered the switch?
