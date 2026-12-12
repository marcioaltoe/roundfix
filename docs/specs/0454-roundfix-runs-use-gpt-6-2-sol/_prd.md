---
spec: 0454-roundfix-runs-use-gpt-6-2-sol
status: active
created: 2026-12-12
surfaces: [infra]
type: fix
---

# Roundfix Runs use GPT-6.2 Sol

## Problem

Roundfix's Project Config still selects `gpt-6.1-sol` for Codex implementation. Its repository profile test pins those selections. The maintainer selected `gpt-6.2-sol` for Roundfix Runs.

## Project Constraints

- Identifier strategy: not applicable — the correction uses existing Agent Work Category keys and an existing Agent Model identifier. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the configuration correction uses the existing ACP Runtime selection and adds no endpoint or credential handling. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0037: "passes both explicitly for every Agent Session". ADR-0049: "each present profile replaces the complete lower-precedence profile". ADR-0461: "every other Codex selection that named `gpt-6.1-sol` names `gpt-6.2-sol`". ADR-0463: "The `low` effort is deliberate." ADR-0069, ADR-0093, ADR-0180, ADR-0217, and ADR-0257 are related by citation. ADR Alternatives records why each falls outside this correction. Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: applicable — express maintainer authorization: Marcio's decision of 2026-12-12 (ai-memory `01a26b2c-9faa-7062-a5ce-dbec79fbc94a`), with the scope confirmed in the Praetor's reply `01a26b33-a7b0-7f93-8893-aaa925df9082`. Spec-contained authorization record: `docs/specs/0454-roundfix-runs-use-gpt-6-2-sol/_authorization.md`. Bounded files: `.roundfixrc.yml`. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`.

## Goals

1. Use `gpt-6.2-sol` for the existing Codex implementation selections at their current reasoning efforts.
2. Prove the correction and preserve the full repository profile test in the same Pull Request.

## Core Features

1. Use `codex / gpt-6.2-sol / high` as the Preferred Selection for `general`, `backend`, `data`, `infra`, `test`, and `qa`. Use `codex / gpt-6.2-sol / xhigh` as the existing `frontend` Fallback Selection. Preserve Claude, Terra, review, and authoring selections.
2. Change only the two expected model entries in `TestRepositoryProfilesFollowTheRecommendedProfile`. Require that entire test and `roundfix profiles validate` to pass for the same Pull Request candidate. Strict Spec Verification must include a model-change-specific predicate that rejects the old Project Config.

## Non-Goals

Architecture, product surfaces, built-in profiles, the Model Catalog, runtime behavior, droplet defaults, and release work are outside this correction.

## Success Metrics

1. Success Metric: All seven configured tuples match Core Feature 1, and the strict model predicate rejects the old Project Config.
2. Success Metric: The entire repository profile test and `roundfix profiles validate` pass and are recorded for the same Pull Request candidate.

## Unreachable Acceptance

None.

## Decisions

- 2026-12-12: Which model should Roundfix Runs select? — Marcio: “Runs do roundfix: gpt-6.2-sol em high” (ai-memory `01a26b2c-9faa-7062-a5ce-dbec79fbc94a`).
- 2026-12-12: What moves with the repository correction? — The Praetor's reply `01a26b33-a7b0-7f93-8893-aaa925df9082` confirms the short Spec, the Project Config and its two test expectations, the retained `xhigh` frontend fallback, and delivery through merge without a release.
- 2026-12-12: When does delivery start? — After Spec 0436 merges, with the first ready plan between 0453 and 0454 going first. Keep the current queue order.

The [adopted backlog entry](references/2026-12-12-roundfix-runs-use-gpt-6-2-sol.md) holds the planning source.
