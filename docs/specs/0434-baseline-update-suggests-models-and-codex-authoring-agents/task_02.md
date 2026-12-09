---
task: task_02
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: backend
complexity: high
---

# Task 02: Declare the Codex harness and generate its Codex agents

## Overview

Project Config accepts `skills.authoring.codex`, the Recommended Authoring Declaration gains its Codex table and the two Claude reading-role fallbacks, and skill installation and the skills stage of `roundfix baseline update` compile each declared Codex entry and fallback into a Codex custom agent under `.codex/agents/`. Whether Codex gets the two reading agents follows the reading setting task_01 recorded.

## Requirements

1. MUST read the line `Reading setting:` that task_01 recorded in the model reference document and build on it. With a named setting, which the record holds only with its `Checked by the Praetor:` line, the Codex harness accepts and recommends `research` and the reader entry and generates their files with the keys the record names for the two clauses of ADR-0402. With `none`, the Codex harness accepts and recommends neither and refuses them with the sentence of API Contract 1 (the maintainer's decision 01a25356-2d1c).
2. MUST accept `skills.authoring.codex` with the entries and keys of API Contract 1 and refuse, with its sentences verbatim, a tool list under the Codex `research` entry and any other harness name.
3. MUST accept a `fallback` under `research` and under the reader entry in both harnesses, under the rules of a phase fallback. This retires the refusal of a reader `fallback` that Spec 0431 delivers, with its error `skills.authoring.claude.reader.fallback is not a supported key`: change `TestTheReaderEntryHoldsOnlyAModelAndAnEffort` in `internal/config/authoring_test.go` so a reader `fallback` loads and a `tools` list, another key and an empty entry are still refused.
4. MUST add `AuthoringHarnessNames`, `AuthoringModels.Harness`, `RecommendedAuthoringDeclarationFor`, `RecommendedAuthoringYAMLFor` and `AuthoringDeclarationDifferencesFor` as the Interfaces section declares, with the Codex recommendation of Core Feature 7 (decisions 01a25331-146c and 01a25342-e389). The Claude recommendation keeps every model and gains research's fallback `haiku` / `medium` and the reader's fallback `sonnet` / `low` (decision 01a25356-2d1c); `RecommendedAuthoringDeclaration`, `RecommendedAuthoringYAML` and `AuthoringDeclarationDifferences` change by those two fallbacks and nothing else. Differences follow invariants 3 and 4.
5. MUST generate, for each declared Codex entry, `.codex/agents/<name>.toml` and, for each declared fallback, `.codex/agents/<name>-fallback.toml`, in the shape of Data Models: the marker as a TOML comment on the first line, `# roundfix:generated skills.authoring.codex.<key>`, with the key `<key>.fallback` in a fallback file (ADR-0464, amending ADR-0401), the Claude file's name, description and role instructions of that entry, and the declared model and effort.
6. MUST follow API Contract 2: the `Generated subagent:` and `Removed generated subagent:` lines, a second run that changes nothing, removal of an owned file whose key is no longer declared, refusal of an unmarked file with today's sentence, and no Declared Skill Header for Codex. A file is owned when its first non-blank line equals its marker. Installation and the skills stage write nothing under `.codex/` outside `.codex/agents/`; `roundfix permissions` and its rules file `.codex/rules/roundfix-flow.rules` (ADR-0444) are not touched (invariant 6).
7. MUST keep invariant 5: a repository that declares the Claude harness alone gets the generated files and installation lines it gets before this Spec; one that declares both gets both sets.
8. MUST put the Codex block, equal to `RecommendedAuthoringYAMLFor("codex")`, and the Claude block with its two new fallbacks under `## Authoring models` of the configuration guide; update every guide that prints the Claude block; add to the model reference document the Codex equivalence of each authoring role with the date 2026-12-07 and decision 01a25331-146c; describe the Codex agents in the skills command guide; then record the Behavior Surface record with the `-record-skill-coverage` step.
9. MUST write through `domain-modeling` the CONTEXT.md definitions of **Authoring Model Declaration**, **Recommended Authoring Declaration**, **Author Subagent**, **Research Subagent** and **Authoring Fallback** so each says it exists per harness and names Codex; **Authoring Fallback** also says that the `research` entry and the reader entry declare one and keep it until the Spec ends.
10. The new tests MUST include the Data Models fact that a Codex agent file's model wins, from outside evidence: the Codex documentation "Subagents | ChatGPT Learn" (<https://learn.chatgpt.com/docs/agent-configuration/subagents>, read 2026-12-07) states "If a custom agent file sets `model` or `model_reasoning_effort`, the value in the file takes precedence." — which is why a declared fallback is a second file and not a starting value.

## Subtasks

- [ ] Declaration, validation and the per-harness recommendation, with table tests.
- [ ] The Codex generator, its ownership, removal and inspection, with tests in a temporary repository.
- [ ] One install declaration per harness for skill installation and the Baseline update skills stage.
- [ ] Configuration guide, update and skills guides, model reference and the Behavior Surface record.
- [ ] The five glossary definitions.

## Acceptance Criteria

- [ ] With the recommended Codex block declared, installation writes one file per entry and one per fallback with the models and efforts of Core Feature 7 and no Claude agent: twelve files with a recorded reading setting, eight with `none`; a second run changes nothing (Success Metric 2).
- [ ] Removing the `tasks` entry removes only its two Codex files; an unmarked file is refused and kept.
- [ ] The Codex reading agents exist exactly when the record names a setting, and then carry it.
- [ ] A repository that declares the Claude harness alone gets the generated files and lines of today.
- [ ] The configuration guide's Codex and Claude blocks equal the rendered recommendations.
- [ ] Each of the five glossary definitions names Codex, and **Authoring Fallback** names the reader entry.

## Context

Delegated Decision of 2026-12-07: Does the Codex harness take the generated fallback agent that ADR-0427 rejected?

- instruction: `docs/agents/domain.md`
- instruction: `docs/adr/0464-the-authoring-model-declaration-gains-the-codex-harness-compiled-into-codex-custom-agents.md`
- instruction: `docs/adr/0427-an-authoring-phase-falls-back-to-its-declared-fallback-when-the-declared-model-s-usage-limit-runs-out.md`
- instruction: `docs/adr/0401-each-authoring-phase-runs-on-the-model-its-repository-declares.md`
- interface: `internal/config/authoring.go`
- interface: `internal/config/authoring_recommendation.go`
- interface: `internal/config/authoring_test.go`
- interface: `internal/config/authoring_fallback_test.go`
- interface: `internal/config/authoring_recommendation_test.go`
- interface: `skills/authoring.go`
- interface: `skills/authoring_inspect.go`
- interface: `skills/authoring_test.go`
- interface: `skills/authoring_inspect_test.go`
- interface: `internal/cli/authoring_models.go`
- interface: `internal/cli/authoring_models_test.go`
- interface: `internal/cli/authoring_recommendation_test.go`
- interface: `internal/cli/authoring_research_tools_test.go`
- interface: `internal/cli/update_check_recommendations_test.go`
- interface: `internal/cli/published_skill_test.go`
- interface: `docs/user-guide/commands/update.md`
- interface: `docs/user-guide/commands/doctor.md`
- interface: `docs/user-guide/configuration.md`
- interface: `docs/user-guide/commands/skills.md`
- interface: `docs/references/model-selection.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`
- creates: `internal/docscontract/codex_authoring_block_test.go`

## Consumers

- Authoring Model Declaration and its recommendation, read by configuration loading, the generator and the reports — consumers: `./internal/config`, `./skills`, `./internal/cli`
- Configuration guide and model reference held to the rendered recommendation — consumers: `./internal/docscontract`

## Verification

- `out="$(go test -count=1 -v -run '^(TestTheCodexAuthoringDeclarationIsReadAndRefusedByName|TestTheReadingRolesAcceptAFallbackInBothHarnesses|TestTheRecommendedCodexDeclarationHoldsTheDecidedMap)$' ./internal/config 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestTheCodexAuthoringDeclarationIsReadAndRefusedByName TestTheReadingRolesAcceptAFallbackInBothHarnesses TestTheRecommendedCodexDeclarationHoldsTheDecidedMap; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestInstallGeneratesTheCodexAgentsOfEachEntryAndFallback|TestInstallKeepsTheClaudeBytesWhenOnlyClaudeIsDeclared|TestInspectAuthoringNamesTheCodexAgentFiles)$' ./skills 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestInstallGeneratesTheCodexAgentsOfEachEntryAndFallback TestInstallKeepsTheClaudeBytesWhenOnlyClaudeIsDeclared TestInspectAuthoringNamesTheCodexAgentFiles; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^TestSkillsInstallGeneratesTheCodexAgents$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestSkillsInstallGeneratesTheCodexAgents " || { printf 'missing pass: TestSkillsInstallGeneratesTheCodexAgents\n'; exit 1; }` — expected: exit 0.
- `grep -qi 'codex' internal/config/authoring.go && grep -q 'developer_instructions' skills/authoring.go && go test -count=1 ./internal/config ./skills ./internal/cli` — expected: exit 0.
- `out="$(go test -count=1 -tags docscontract -v ./internal/docscontract 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestTheConfigurationGuideHoldsTheRecommendedCodexBlock TestTheModelReferenceStatesTheCodexEquivalenceOfEachRole TestTheCodexReadingRolesFollowTheRecordedSetting TestTheSkillCoverageMapIsCurrent; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -F -- '**Authoring Model Declaration**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Authoring Model Declaration\*\*(:| —( |$))' && awk '/^\*\*Authoring Model Declaration\*\*:/{f=3} f&&f--' CONTEXT.md | grep -q 'skills.authoring.codex' && grep -F -- '**Recommended Authoring Declaration**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Recommended Authoring Declaration\*\*(:| —( |$))' && awk '/^\*\*Recommended Authoring Declaration\*\*:/{f=3} f&&f--' CONTEXT.md | grep -qi 'codex' && grep -F -- '**Author Subagent**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Author Subagent\*\*(:| —( |$))' && awk '/^\*\*Author Subagent\*\*:/{f=3} f&&f--' CONTEXT.md | grep -q 'codex/agents' && grep -F -- '**Research Subagent**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Research Subagent\*\*(:| —( |$))' && awk '/^\*\*Research Subagent\*\*:/{f=3} f&&f--' CONTEXT.md | grep -qi 'codex' && grep -F -- '**Authoring Fallback**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Authoring Fallback\*\*(:| —( |$))' && awk '/^\*\*Authoring Fallback\*\*:/{f=3} f&&f--' CONTEXT.md | grep -qi 'codex' && awk '/^\*\*Authoring Fallback\*\*:/{f=3} f&&f--' CONTEXT.md | grep -qi 'reader'` — expected: exit 0.

## References

- `_prd.md` → User Story 3, Goals 3 and 5, Core Features 6, 7, 8, 9 and 13, Success Metric 2, Decisions (01a25331-146c, 01a25342-e389, 01a25356-2d1c, the Delegated Decision of phase techspec).
- `_techspec.md` → Build Order 2, Interfaces, Data Models, API Contract 1, API Contract 2, invariants 3 to 6, Testing Approach.
- ADR-0401, ADR-0402, ADR-0415, ADR-0427, ADR-0430, ADR-0441, ADR-0464.
