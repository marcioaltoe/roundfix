---
task: task_02
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: backend
complexity: high
---

# Task 02: Declare the Codex harness and give each harness its recommendation

## Overview

Project Config accepts an Authoring Model Declaration for the harness `codex`, the `research` and reader entries accept a fallback in the Claude harness, and each harness has its own Recommended Authoring Declaration with a block and a comparison. After this Task a caller can ask, for either harness, which block is in effect: the declared one whole, or else the recommendation. Nothing is generated yet; the Task is verifiable through the configuration package, the recommendation's contract tests and the configuration guide.

## Requirements

1. MUST accept `skills.authoring.codex` with the entries `idea`, `prd`, `techspec` and `tasks`, each with `model`, `reasoning_effort` and an optional `fallback` of the same two keys, under the rules of the Claude entries and the efforts `low`, `medium`, `high`, `xhigh` and `max`, as API Contract 2 of the TechSpec states.
2. MUST accept `skills.authoring.claude.research.fallback` and `skills.authoring.claude.reader.fallback` under the rules of a phase fallback, retiring today's refusal of both.
3. MUST refuse, with the exact sentences of API Contract 2: another harness name; `research` or `reader` under `codex` while the Codex Role record states `Reading setting: none`; and a tool list under the Codex research entry when the reading roles exist. The Codex reading entries follow the record that task_01 holds the plan to; this Task reads no Codex.
4. MUST add `AuthoringHarnessNames`, `AuthoringModels.InEffect`, `RecommendedAuthoringDeclarationFor`, `RecommendedAuthoringYAMLFor` and `AuthoringDeclarationDifferencesFor` with the signatures of the TechSpec's Interfaces. `InEffect` returns the declared block whole, filling no entry it leaves out, or the recommendation when the harness has none. The existing Claude functions keep their names and their results for the Claude entries they cover today.
5. MUST give the Codex recommendation the table of the PRD's Core Feature 5 for the entries the record allows, and give the Claude recommendation the fallbacks `haiku` / `medium` for `research` and `sonnet` / `low` for `reader`, leaving every other Claude model and effort unchanged.
6. MUST compare a declared block field by field against the recommendation of its harness, naming an entry or a fallback the recommendation holds and the block leaves out, and never comparing the research tools (invariant 7).
7. MUST update `docs/user-guide/configuration.md` so it holds both recommended blocks, the Claude one first, and says that a harness without a block follows the recommendation of the installed Roundfix; `internal/docscontract/authoring_recommendation_test.go` keeps the first block equal to the rendered Claude recommendation and gains a test holding the second equal to the rendered Codex one.
8. MUST add to `docs/references/model-selection.md` the Codex equivalent of each authoring role, with its date and the maintainer's decision it comes from (01a25331-146c), outside the `## Codex agent files` section, whose bytes stay as the Supervisor committed them.
9. MUST revise the glossary terms **Authoring Model Declaration** and **Recommended Authoring Declaration** in `CONTEXT.md` through domain-modeling, so each names both harnesses and the block in effect.
10. MUST update every existing test that pins the Claude recommendation's block or the refusal sentences of the configuration package, then re-record `docs/references/behavior-surfaces.json` with the `-record-skill-coverage` step after the last edit of the guide.

## Subtasks

- [ ] The `codex` harness and the reading-role fallbacks in the declaration and its refusals.
- [ ] One recommendation per harness, with its block and its comparison, and `InEffect`.
- [ ] Contract tests for both blocks against the configuration guide.
- [ ] The configuration guide, the model reference document and the two glossary terms.
- [ ] Pinned tests and the Behavior Surface Record.

## Acceptance Criteria

- [ ] `TestCodexAuthoringDeclarationIsAccepted` passes a Codex block with each phase entry, with and without a fallback, and refuses each sentence of API Contract 2.
- [ ] `TestReadingRoleFallbacksAreAccepted` passes a Claude block whose `research` and `reader` entries declare a fallback.
- [ ] `TestAuthoringInEffectFollowsTheBlockOrTheRecommendation` returns, for each harness, a declared block whole and the recommendation when none is declared.
- [ ] `TestRecommendedAuthoringDeclarationForEachHarness` returns the table of Core Feature 5 for Codex and the Claude recommendation with its two new fallbacks; `TestAuthoringDeclarationDifferencesForCodex` names exactly one changed field, and never the research tools.
- [ ] `TestTheConfigurationGuideHoldsTheCodexRecommendation` holds the guide's second block equal to the rendered Codex block.

## Context

- interface: `docs/references/model-selection.md`
- interface: `internal/config/authoring.go`
- interface: `internal/config/authoring_recommendation.go`
- interface: `internal/config/authoring_test.go`
- interface: `internal/config/authoring_fallback_test.go`
- interface: `internal/config/authoring_recommendation_test.go`
- interface: `internal/docscontract/authoring_recommendation_test.go`
- interface: `internal/cli/authoring_recommendation_test.go`
- interface: `docs/user-guide/configuration.md`
- interface: `CONTEXT.md`
- interface: `docs/references/behavior-surfaces.json`

The model reference document changes only outside its `## Codex agent files` section: requirement 8.

## Consumers

- `skills.authoring` of Project Config, its refusal sentences and the Recommended Authoring Declaration of each harness — consumers: `./internal/config`, `./internal/docscontract`, `./internal/cli`

## Verification

- `f="$(mktemp)"; nice go test -count=1 -tags docscontract -v -run '^(TestCodexAuthoringDeclarationIsAccepted|TestReadingRoleFallbacksAreAccepted|TestAuthoringInEffectFollowsTheBlockOrTheRecommendation|TestRecommendedAuthoringDeclarationForEachHarness|TestAuthoringDeclarationDifferencesForCodex|TestTheConfigurationGuideHoldsTheCodexRecommendation)$' ./internal/config ./internal/docscontract > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestCodexAuthoringDeclarationIsAccepted TestReadingRoleFallbacksAreAccepted TestAuthoringInEffectFollowsTheBlockOrTheRecommendation TestRecommendedAuthoringDeclarationForEachHarness TestAuthoringDeclarationDifferencesForCodex TestTheConfigurationGuideHoldsTheCodexRecommendation; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done; nice go test -count=1 -tags docscontract ./internal/config ./internal/docscontract ./internal/cli` — expected: exit 0.
- `grep -q 'gpt-6.2-sol' docs/user-guide/configuration.md && grep -q 'skills.authoring.codex' docs/user-guide/configuration.md && grep -F -- '**Authoring Model Declaration**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Authoring Model Declaration\*\*(:| —( |$))' && grep -F -- '**Recommended Authoring Declaration**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Recommended Authoring Declaration\*\*(:| —( |$))'` — expected: exit 0.

## References

- `_prd.md` → User Story 2, Core Features 2, 4, 5 and 19, Success Metric 5 (the Codex PRD model and the Claude research fallback it reads).
- `_techspec.md` → Build Order 2, API Contract 2, Interfaces (`internal/config`), Data Models (invariant 7), Testing Approach (Declaration and recommendation), Glossary.
- ADR-0401, ADR-0430, ADR-0441, ADR-0462, ADR-0464, ADR-0499.
