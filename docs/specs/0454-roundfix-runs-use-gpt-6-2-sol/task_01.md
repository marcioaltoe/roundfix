---
task: task_01
spec: 0454-roundfix-runs-use-gpt-6-2-sol
status: pending
type: infra
complexity: low
---

# Task 01: Select GPT-6.2 Sol for Roundfix implementation

## Overview

Update the seven Codex implementation selections and the two model expectations that pin them. The local Verification reads effective selections through the Roundfix CLI and runs the full repository profile test.

## Requirements

1. The sole authorized Governed Path is `.roundfixrc.yml`. The other implementation edit is `internal/config/repository_profiles_test.go`, which the Go overlay classified as non-governed. The approved grant lands before the governed change.
2. MUST apply the Project Config changes in the TechSpec's Interfaces, including the implementation and frontend comments. Keep the six Codex Preferred Selections at `high` and the frontend Codex Fallback Selection at `xhigh`. Preserve the review pair, all Claude and Terra selections, Fallback Chain order, and authoring settings.
3. MUST change only the two model expectations named in the TechSpec's Interfaces. Retain every assertion in `TestRepositoryProfilesFollowTheRecommendedProfile`.
4. MUST require the entire `TestRepositoryProfilesFollowTheRecommendedProfile` and `roundfix profiles validate` to pass for the same Pull Request candidate. The Supervisor records both results against that candidate alongside the existing repository test gate. The local Verification establishes the selected tuples independently of ACP readiness.

## Subtasks

- [ ] Update the seven configured models and their implementation and frontend comments.
- [ ] Update the two model expectations in the existing repository profile test.
- [ ] Check the effective Project Config selections and the complete profile assertions.

## Acceptance Criteria

- [ ] The effective Project Config supplies exactly one direct selection at each checked position. `general`, `backend`, `data`, `infra`, `test`, and `qa` prefer `codex / gpt-6.2-sol / high`, and `frontend` has `codex / gpt-6.2-sol / xhigh` as its first fallback. The model predicate rejects the old tree independently of the test expectations.
- [ ] The implementation diff is confined to `.roundfixrc.yml`, the sole authorized Governed Path, and the two expected model literals in `internal/config/repository_profiles_test.go`. The review pair, Claude and Terra selections, Fallback Chain order, and authoring configuration retain their Delivery Base values.
- [ ] All assertions in `TestRepositoryProfilesFollowTheRecommendedProfile` pass, including complete profile equality, absence of Profile Deviations, and the Project Config profile count.

## Context

- interface: `.roundfixrc.yml`
- interface: `internal/config/repository_profiles_test.go`
- instruction: `docs/user-guide/commands/profiles.md`

## Consumers

None. The Task changes the repository's selected model values and their expectations within the existing profile schema and CLI contract.

## Verification

- `scratch="$(mktemp -d -t roundfix-profile-check.XXXXXX)" || exit 1; trap 'rm -rf "$scratch"' 0; go build -buildvcs=false -o "$scratch/roundfix" ./cmd/roundfix && "$scratch/roundfix" profiles show --json > "$scratch/profiles.json" || exit 1; jq -e 'def effective($category; $position): [.profiles[] | select(.category == $category) | {source, inherited_from, selection: getpath($position)}]; def wanted($effort): [{source: "project", inherited_from: "", selection: {runtime: "codex", model: "gpt-6.2-sol", reasoning_effort: $effort}}]; . as $report | (.schema == "roundfix/profiles/v2") and all("general", "backend", "data", "infra", "test", "qa"; . as $category | $report | effective($category; ["preferred"]) == wanted("high")) and (effective("frontend"; ["fallbacks", 0]) == wanted("xhigh"))' "$scratch/profiles.json" || exit 1; go test -count=1 -v ./internal/config -run '^TestRepositoryProfilesFollowTheRecommendedProfile$' > "$scratch/test.log" 2>&1 || { cat "$scratch/test.log"; exit 1; }; cat "$scratch/test.log" && grep -q -- '--- PASS: TestRepositoryProfilesFollowTheRecommendedProfile ' "$scratch/test.log"` — expected: the predicate returns `true` and the named test reports `PASS`. The old tree fails the model predicate because its seven effective Project Config selections use `gpt-6.1-sol`.

## References

- [_prd.md](./_prd.md) → Goals 1–2, Core Features 1–2, Success Metric 1, Success Metric 2, Non-Goals.
- [_techspec.md](./_techspec.md) → Interfaces, Testing Approach 1–2, Build Order, Risks & Considerations.
- [_authorization.md](./_authorization.md) → Bounded change and delivery authority.
