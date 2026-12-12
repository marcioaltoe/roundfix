---
type: feat
status: promoted
created: 2026-12-12
spec: 0454-roundfix-runs-use-gpt-6-2-sol
reason: null
---

# Roundfix Runs use GPT-6.2 Sol

## Opportunity

Marcio's decision of 2026-12-12 was “Runs do roundfix: gpt-6.2-sol em high” (ai-memory `01a26b2c-9faa-7062-a5ce-dbec79fbc94a`). The repository still selects GPT-6.1 Sol for Codex implementation, and its repository profile test pins those selections.

## Value

Roundfix Runs use the selected model through their existing Agent Selection Profiles. The test continues to assert the full profiles, including the existing effort for the frontend fallback.

## Shape

Plan a short Spec covering `.roundfixrc.yml`, the two matching expectations in `internal/config/repository_profiles_test.go`, and the Spec artifacts. Use `gpt-6.2-sol` at `high` in place of `gpt-6.1-sol` for Codex implementation and keep the frontend fallback at `xhigh`. Preserve the Claude, Terra, review, and authoring selections and the strength of all assertions.

Require `roundfix profiles validate` and `TestRepositoryProfilesFollowTheRecommendedProfile` to pass on the same Pull Request. Deliver through merge. Schedule after 0436 without moving the current queue. Among this Spec and 0453, the first ready plan goes first. If strict Spec checking reports a protected path that needs express maintainer authority, send the exact diagnostic to the Praetor as a `PEDIDO DE DECISÃO`.

## Source

Praetor, ai-memory message `01a26b33-a7b0-7f93-8893-aaa925df9082`, 2026-12-12, answering `01a26b2e-877a-76c0-a353-da665d7bb0a5`. It also asks for one line of proof after the separate, already authorized droplet defaults change. Apply that change between deliveries, with review unchanged.
