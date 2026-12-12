---
task: task_01
spec: 0454-roundfix-runs-use-gpt-6-2-sol
status: pending
type: infra
complexity: low
---

# Task 01: Select GPT-6.2 Sol for Roundfix implementation

## Overview

Update the seven Codex implementation selections and the two model expectations that pin them. Local Verification checks the model fields in Project Config and runs the full repository profile test.

## Requirements

1. The sole authorized Governed Path is `.roundfixrc.yml`. The other implementation edit is `internal/config/repository_profiles_test.go`, which the Go overlay classified as non-governed. The approved grant lands before the governed change.
2. MUST apply the Project Config changes in the TechSpec's Interfaces, including the implementation and frontend comments. Keep the six Codex Preferred Selections at `high` and the frontend Codex Fallback Selection at `xhigh`. Preserve the review pair, all Claude and Terra selections, Fallback Chain order, and authoring settings.
3. MUST change only the two model expectations named in the TechSpec's Interfaces. Retain every assertion in `TestRepositoryProfilesFollowTheRecommendedProfile`.

## Subtasks

- [ ] Update the seven configured models and their implementation and frontend comments.
- [ ] Update the two model expectations in the existing repository profile test.
- [ ] Check the seven model fields and the complete profile assertions.

## Acceptance Criteria

- [ ] Project Config contains exactly one `gpt-6.2-sol` model field at each of the six Preferred Selection positions (`general`, `backend`, `data`, `infra`, `test`, and `qa`) and at the first `frontend` Fallback Selection position. The model predicate rejects the old tree independently of the test expectations.
- [ ] The implementation diff is confined to `.roundfixrc.yml`, the sole authorized Governed Path, and the two expected model literals in `internal/config/repository_profiles_test.go`. The review pair, Claude and Terra selections, Fallback Chain order, and authoring configuration retain their Delivery Base values.
- [ ] All assertions in `TestRepositoryProfilesFollowTheRecommendedProfile` pass. The test loads Project Config with its own temporary home and repository, checks the Project Config source and profile count, and compares the complete tuples, including `high` for the six Codex Preferred Selections, `xhigh` for the frontend Codex Fallback Selection, and the full Fallback Chain order. It checks for the absence of Profile Deviations.

## Context

- interface: `.roundfixrc.yml`
- interface: `internal/config/repository_profiles_test.go`

## Consumers

None. The Task changes the repository's selected model values and their expectations within the existing profile schema and CLI contract.

## Verification

- `awk 'BEGIN { total = split("general backend data infra test qa frontend", names, " "); for (i = 1; i <= total; i++) wanted[names[i]] = 1 } /^profiles:[[:blank:]]*($|#)/ { in_profiles = 1; next } /^[^[:space:]#]/ { in_profiles = 0 } !in_profiles { next } /^  [a-z_]+:/ { category = $1; sub(/:$/, "", category); section = ""; item = 0; next } /^    [a-z_]+:/ { section = $1; item = 0; next } section == "fallbacks:" && /^      -([[:blank:]]|$)/ { item++ } (category in wanted && category != "frontend" && section == "preferred:" && /^      model:[[:blank:]]+/) || (category == "frontend" && section == "fallbacks:" && item == 1 && /^        model:[[:blank:]]+/) { count[category]++; model[category] = $2 } END { for (i = 1; i <= total; i++) { name = names[i]; if (count[name] != 1 || model[name] != "gpt-6.2-sol") { printf "%s: expected one gpt-6.2-sol model field, found %d (%s)\n", name, count[name], model[name]; failed = 1 } } exit (failed ? 1 : 0) }' .roundfixrc.yml || exit 1; test_log="$(go test -count=1 -v ./internal/config -run '^TestRepositoryProfilesFollowTheRecommendedProfile$' 2>&1)" || { printf '%s\n' "$test_log"; exit 1; }; printf '%s\n' "$test_log"; printf '%s\n' "$test_log" | grep -q -- '--- PASS: TestRepositoryProfilesFollowTheRecommendedProfile '` — expected: all seven model fields match and the named test reports `PASS`. The old tree fails the model predicate with `gpt-6.1-sol` in those positions.

## References

- [_prd.md](./_prd.md) → Goals 1–2, Core Features 1–2, Success Metric 1, Success Metric 2, Non-Goals.
- [_techspec.md](./_techspec.md) → Interfaces, Testing Approach 1–2, Build Order, Risks & Considerations.
- [_authorization.md](./_authorization.md) → Bounded change and delivery authority.
