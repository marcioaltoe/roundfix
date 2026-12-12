---
spec: 0454-roundfix-runs-use-gpt-6-2-sol
prd: _prd.md
created: 2026-12-12
---

# Roundfix Runs use GPT-6.2 Sol — Technical Spec

## Executive Summary

Set the seven in-scope Codex model entries in Project Config to `gpt-6.2-sol` at their existing reasoning efforts. Update the two model expectations in the same slice so the full profile assertions continue to pin the repository's choices. A separate predicate against the Project Config establishes that the model actually changed.

## Project Constraints

- Identifier strategy: not applicable — the correction uses existing Agent Work Category keys and an existing Agent Model identifier. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the configuration correction uses the existing ACP Runtime selection and adds no endpoint or credential handling. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0037: "passes both explicitly for every Agent Session". ADR-0049: "each present profile replaces the complete lower-precedence profile". ADR-0461: "every other Codex selection that named `gpt-6.1-sol` names `gpt-6.2-sol`". ADR-0463: "The `low` effort is deliberate." ADR-0069, ADR-0093, ADR-0180, ADR-0217, and ADR-0257 are related by citation. ADR Alternatives records why each falls outside this correction. Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: applicable — express maintainer authorization: Marcio's decision of 2026-12-12 (ai-memory `01a26b2c-9faa-7062-a5ce-dbec79fbc94a`), with the scope confirmed in the Praetor's reply `01a26b33-a7b0-7f93-8893-aaa925df9082`. Spec-contained authorization record: `docs/specs/0454-roundfix-runs-use-gpt-6-2-sol/_authorization.md`. Bounded files: `.roundfixrc.yml`. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`.

## System Architecture

Roundfix loads the existing Agent Selection Profiles from `.roundfixrc.yml`, which take precedence as complete profiles over lower layers. The same loader and selection path serve the corrected values.

## Implementation Design

### Interfaces

The implementation changes two files.

| File | Change |
| --- | --- |
| `.roundfixrc.yml` | In `profiles.general`, `profiles.backend`, `profiles.data`, `profiles.infra`, `profiles.test`, and `profiles.qa`, set `preferred.model` to `gpt-6.2-sol` with `runtime: codex` and `reasoning_effort: high`. In `profiles.frontend`, set the existing Codex Fallback Selection's model to `gpt-6.2-sol` at `xhigh`. Align the implementation and frontend comments with those values. |
| `internal/config/repository_profiles_test.go` | In `TestRepositoryProfilesFollowTheRecommendedProfile`, replace only the model literals in `implementationOnDeliveryBase.Preferred` and the Codex fallback in `frontendOnDeliveryBase.Fallbacks`. Retain every assertion, including full tuple and Fallback Chain equality, absence of Profile Deviations, and the count of Project Config profiles. |

Preserve the Claude selections and Fallback Chain ordering, the `docs` and `chore` Terra selections, and all authoring settings. Preserve the review pair of `codex / gpt-6.2-sol / low` and `codex / gpt-6.1-sol / high`.

### Data Models

The existing Agent Selection tuple and Project Config schema carry the new values as supplied.

### API Contracts

None. The correction uses the existing configuration fields and command interfaces.

### Surface Transcripts

None. The scope is limited to Project Config values and test expectations.

## Coverage Map

- Goal 1 → Project Config Agent Selection Profiles.
- Goal 2 → Model-specific predicate, repository profile test, and Agent Selection Profile Readiness.
- Core Feature 1 → Project Config Preferred Selections and frontend Fallback Selection.
- Core Feature 2 → Two expected model values, full profile assertions, strict Spec Verification, and Pull Request evidence.

- Success Metric 1 → Model-specific predicate against the seven Project Config entries.
- Success Metric 2 → Full repository profile test and Agent Selection Profile Readiness evidence for the same candidate.

Deviations from the PRD: None.

## Absence Evidence

None. The existing Project Config and repository profile test cover the correction.

## ADR Alternatives

- ADR-0037: Retain explicit Roundfix-owned model and effort selection through Project Config and the existing readiness check.
- ADR-0049: Retain complete Project Config profiles, with each Preferred Selection and Fallback Chain explicit.
- ADR-0461: Use the same Sol model for the implementation categories as the shipped snapshot. Review keeps its independently selected values.
- ADR-0463: Preserve the measured low-effort review preference and its previous-Sol fallback on Codex.

- ADR-0069: not applicable — the correction concerns Run selections. Baseline semantic analysis uses its own selections.
- ADR-0093: not applicable — the correction changes no Spec Consistency Check behavior.
- ADR-0180: not applicable — the shipped snapshot supplies evidence for the Project Config correction. This Spec changes only this repository's selections.
- ADR-0217: not applicable — the changed selections use Codex.
- ADR-0257: not applicable — the scope excludes Baseline preferences and changes to Verification tiers.

## Integration Points

Use the existing Project Config loader and the installed ACP adapters exercised by `roundfix profiles validate`.

## Testing Approach

1. **Project Config selects GPT-6.2 Sol for implementation.** Strict Spec Verification must include a predicate against the exact seven Project Config entries in Implementation Design, including the configured runtimes and efforts. Its result must be independent of the test's expected model literals. It must fail against the old config, where all seven entries still use `gpt-6.1-sol`, and pass against the corrected config.
2. **Repository profile assertions and readiness pass on the Pull Request candidate.** Run all of `TestRepositoryProfilesFollowTheRecommendedProfile` and `roundfix profiles validate` against the same candidate. Record both results on that Pull Request and require the existing Complete Suite Run to pass at the repository delivery gate. The profile validation supplies ACP readiness evidence and uses the existing runtime setup.
3. **Outside-evidence row — Implementation selections match the shipped Recommended Profile.** Compare the six Codex Preferred Selections and the frontend Codex Fallback Selection with the 2026-12-09 “Current shipped snapshot” table in the model-selection reference. The table independently records `gpt-6.2-sol` at `high` for those six categories and at `xhigh` for that fallback. It also records the separately chosen review pair. Carry this named row into the Task Graph and QA. [Model selection reference](../../references/model-selection.md#current-shipped-snapshot)

## Build Order

1. Update the Project Config and its two model expectations as one implementation Task. Record Spec 0436 as the delivery prerequisite in the Task Graph. After it merges, the first ready plan between 0453 and 0454 goes first.
2. Run the terminal QA gate (depends on: 1). Deliver through merge with the evidence above and the existing Pull Request gates. The approved authorization record must land before the governed change.

## Risks & Considerations

A global replacement would change the review Fallback Selection. Verify the seven specified entries and check the retained review pair. The existing test passes when an old config agrees with its old expectations, so the dedicated predicate must check the config itself.

The Supervisor's 2026-12-12 Go overlay probe of `speccheck.GovernedPath` returned `true` for `.roundfixrc.yml` and `false` for `internal/config/repository_profiles_test.go`.

## Glossary

None.

## Decisions

- Use the correction scope and delivery order recorded in the PRD. The accepted ADRs already describe the selection model. [Adopted backlog entry](references/2026-12-12-roundfix-runs-use-gpt-6-2-sol.md)
- The Secondbrain consultation through Indexus and the Exa MCP consultation were unavailable in the authoring session. The shipped snapshot and accepted ADRs supply the offline evidence for the named acceptance row.
