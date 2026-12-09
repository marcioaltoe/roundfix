---
task: task_01
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
status: pending
type: backend
complexity: high
---

# Task 01: Ship the 2026-12-08 Recommended Profile snapshot without Luna

## Overview

Moves the Recommended Profile to the snapshot of 2026-12-08: every selection
outside `review` follows the PRD's Core Feature 1 table, the Model Catalog
gains the two `gpt-6.2` models, the Baseline semantic analysis selects
`gpt-6.2-sol` then `gpt-6.1-sol`, and every test, guide, skill reference and
this repository's `chore` profile states the same snapshot. The `review`
selections keep their 2026-11-17 values; a follow-up Spec changes them.

## Requirements

1. MUST set the snapshot date to `2026-12-08` and every category except
   `review` to the selections of the PRD's Core Feature 1 table, each with one
   rationale line as the TechSpec's API Contract 1 states.
2. MUST NOT change the `review` selections, their rationales or the `review`
   profile of `.roundfixrc.yml`; a follow-up Spec, planned after the
   maintainer chooses from the review measurement, changes them.
3. MUST add `gpt-6.2-sol` and `gpt-6.2-astra` to the Codex Model Catalog in
   the order and with the descriptions of the TechSpec's Data Models; no
   identifier leaves the catalog.
4. MUST set the Baseline semantic analysis to `gpt-6.2-sol` then
   `gpt-6.1-sol`, both at `xhigh`; the two constants stay distinct.
5. MUST update every test that pins the recommendation — the work-category
   test of the Recommended Profile, the catalog picker and catalog-prefix
   tests, and the three pins in `internal/cli/cli_test.go` — and add
   `TestRecommendedProfileRecommendsNoLuna`, which asserts invariant 1 of the
   TechSpec: no category outside `review` names Luna, and `review` keeps its
   2026-11-17 selections. A test that uses a model name as fixture data keeps it.
   Moving `implementation` and the `frontend` fallback to `gpt-6.2-sol` while
   `review` keeps its `gpt-6.1-sol / high` fallback makes the built-in
   profiles hold five distinct tuples instead of four: MUST update every
   assertion that counts the distinct tuples of the built-in or proposed
   profiles to five — in `internal/cli/doctor_test.go`,
   `internal/cli/doctor_characterization_test.go` and `internal/cli/cli_test.go`
   (the Setup, profile-proof, persistence and `profiles validate` tests) —
   naming the `review` fallback as the fifth tuple, and keep every other line
   those tests assert.
5a. MUST change `TestRepositoryProfilesFollowTheRecommendedProfile` so it
   asserts the profiles this Spec leaves in place instead of universal
   adoption: `chore` equals the Recommended Profile; `review` equals the
   2026-11-17 `review` selections; every other profile of `.roundfixrc.yml`
   keeps, as a named value in the test, the exact preferred and fallback
   tuples it holds on the Delivery Base, with a comment that the follow-up
   Spec on `review` restores universal adoption. No profile of
   `.roundfixrc.yml` other than `chore` changes.
6. MUST add `TestProfilesShowPrintsTheReviewBlockOfTheSnapshot`, which asserts
   Surface Transcript 1 of the TechSpec line by line with its exit code.
7. MUST update the model reference: the `Updated 2026-12-08.` line, the
   table, the rationale, the rate figures of
   [references/sources.md](references/sources.md), the Baseline analysis
   sentence and the catalog list, with the 2026-11-17 snapshot moved under
   its history. The mentions of `gpt-5.6-sol` and `gpt-5.6-terra` that the
   public-documentation contract requires stay.
8. MUST update the category prose, the YAML examples, the catalog list and
   the snapshot date of the configuration and usage guides and of the Roundfix
   skill's profile reference; sync the skill copy with `make skills-sync`,
   record the skill version with
   `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`
   and re-record the Behavior Surface record with the
   `-record-skill-coverage` step of `TestTheSkillCoverageMapIsCurrent`.
9. MUST set this repository's `chore` profile to the preferred
   `codex / gpt-6.1-terra / high` and update the header comment lines that
   describe it; its Claude fallback and every other profile keep their bytes.
10. MUST NOT change `internal/baseline/assets/decisions.json`, `docs/agents/`,
    the Baseline text of `docs/user-guide/context-driven-development.md`,
    dated measurement records or earlier ADRs.

## Subtasks

- [ ] Snapshot date, selections and rationales outside `review`.
- [ ] Model Catalog entries and Baseline analysis constants.
- [ ] Pinned tests, the no-Luna invariant test and the transcript test.
- [ ] Model reference, configuration and usage guides, skill profile reference with its version record and the Behavior Surface record.
- [ ] This repository's `chore` profile.

## Acceptance Criteria

- [ ] `roundfix profiles show` with no Project Config prints the snapshot 2026-12-08, `review` unchanged, and no other selection names a Luna model.
- [ ] Every model the snapshot names is in the Model Catalog, and the catalog opens with `gpt-6.2-sol`, `gpt-6.2-astra`, `gpt-6.1-sol`.
- [ ] The model-selection and public-documentation contract tests pass against the new snapshot.
- [ ] The `chore` profile of `.roundfixrc.yml` prefers `codex / gpt-6.1-terra / high`; every other profile, `review` included, keeps its bytes.

## Context

- interface: `internal/config/recommendations.go`
- interface: `internal/config/recommended_profile_test.go`
- interface: `internal/agent/catalog.go`
- interface: `internal/agent/agent_test.go`
- interface: `internal/agent/catalog_current_test.go`
- interface: `internal/baselineacp/analyzer.go`
- interface: `internal/cli/cli_test.go`
- interface: `internal/cli/profiles_show_recommended_test.go`
- interface: `docs/references/model-selection.md`
- interface: `docs/user-guide/configuration.md`
- interface: `docs/user-guide/usage.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `.agents/skills/roundfix/references/profiles.md`
- interface: `skills/roundfix/references/profiles.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `.roundfixrc.yml`

## Consumers

- Recommended Profile snapshot, read by the built-in profiles, `roundfix profiles show`, the Update Check and `roundfix profiles check` — consumers: `./internal/config`, `./internal/agent`, `./internal/baselineacp`, `./internal/cli`
- Model reference and public guides held to the snapshot — consumers: `./internal/docscontract`
- Roundfix skill version record — consumers: `./skills`

## Verification

- `grep -qE 'ModelRecommendationSnapshotVersion[^"]*"2026-12-08"' internal/config/recommendations.go && grep -q '"gpt-6.2-astra"' internal/agent/catalog.go && grep -qE 'PreferredModel[^"]*"gpt-6\.2-sol"' internal/baselineacp/analyzer.go && grep -qE 'FallbackModel[^"]*"gpt-6\.1-sol"' internal/baselineacp/analyzer.go && go test -count=1 ./internal/config ./internal/agent ./internal/baselineacp ./internal/cli` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestRecommendedProfileCoversEveryWorkCategory|TestRecommendedProfileRecommendsNoLuna|TestRecommendedModelsAreInTheModelCatalog)$' ./internal/config 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestRecommendedProfileCoversEveryWorkCategory TestRecommendedProfileRecommendsNoLuna TestRecommendedModelsAreInTheModelCatalog; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -q '"gpt-6.2-sol"' internal/agent/catalog.go && out="$(go test -count=1 -v -run '^(TestModelCatalogsExposeOrderedPickerData|TestModelCatalogOpensWithTheCurrentModels)$' ./internal/agent 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestModelCatalogsExposeOrderedPickerData TestModelCatalogOpensWithTheCurrentModels; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^TestProfilesShowPrintsTheReviewBlockOfTheSnapshot$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestProfilesShowPrintsTheReviewBlockOfTheSnapshot "` — expected: exit 0.
- `tr -s '[:space:]' ' ' < docs/references/model-selection.md | grep -qF -- "Updated 2026-12-08." || { printf 'missing phrase in %s: %s\n' docs/references/model-selection.md "Updated 2026-12-08." >&2; exit 1; }; grep -q '2026-12-08' docs/user-guide/usage.md && grep -q '2026-12-08' docs/user-guide/configuration.md && out="$(go test -count=1 -tags docscontract -v -run '^(TestModelSelectionReferenceStatesTheShippedSnapshot|TestProfilesDocumentationContractMatchesPublicGuidance|TestTheSkillCoverageMapIsCurrent)$' ./internal/docscontract 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestModelSelectionReferenceStatesTheShippedSnapshot TestProfilesDocumentationContractMatchesPublicGuidance TestTheSkillCoverageMapIsCurrent; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -q '2026-12-08' .agents/skills/roundfix/references/profiles.md && cmp -s .agents/skills/roundfix/references/profiles.md skills/roundfix/references/profiles.md && out="$(go test -count=1 -v -run '^TestEveryOwnedSkillVersionIsRecorded$' ./skills 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded "` — expected: exit 0.
- `chore="$(sed -n '/^  chore:/,/^[a-z]/p' .roundfixrc.yml)" || exit 1; printf '%s\n' "$chore" | grep -q 'model: gpt-6.1-terra' && ! printf '%s\n' "$chore" | grep -q 'luna' && review="$(sed -n '/^  review:/,/^  [a-z]/p' .roundfixrc.yml)" && printf '%s\n' "$review" | grep -q 'model: gpt-6-luna'` — expected: exit 0.

## References

- `_prd.md` → Goals 1-2, User Stories 1-2, Core Features 1-5, Success Metric 1, Decisions (2026-12-07, decision 01a252e5).
- `_techspec.md` → Build Order 1, API Contract 1, Data Models, Interfaces (invariants 1-3), Surface Transcript 1, Testing Approach.
- [references/sources.md](references/sources.md); ADR-0461, ADR-0180, ADR-0069, ADR-0235.
