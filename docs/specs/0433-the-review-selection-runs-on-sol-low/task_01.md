---
task: task_01
spec: 0433-the-review-selection-runs-on-sol-low
status: completed
type: backend
complexity: medium
---

# Task 01: Ship the 2026-12-09 Recommended Profile snapshot with review on Sol low

## Overview

Moves the Recommended Profile to the snapshot of 2026-12-09, whose `review`
entry prefers `codex / gpt-6.2-sol / low` with the fallback
`codex / gpt-6.1-sol / high`, and makes every place that states the
recommendation state the same snapshot: the Model Catalog descriptions, the
pinned tests, the model reference, the configuration and usage guides, the
Roundfix skill's profile reference and this repository's `review` profile.
Every other category keeps the snapshot of 2026-12-08 that Spec 0432 left.

## Requirements

1. MUST set the snapshot date to `2026-12-09` and the `review` entry to the
   selections of invariant 1 of the TechSpec's Interfaces, with the two
   rationale lines that section gives, in order; the second line keeps its
   bytes, and a rationale constant that no entry reads after the change is
   removed.
2. MUST keep, for every category other than `review`, the selections and the
   rationale lines of the snapshot of 2026-12-08, and keep both `review`
   selections on the `codex` runtime.
3. MUST change the two Model Catalog descriptions as the TechSpec's Data
   Models table states; no identifier leaves the catalog or changes its place,
   and `gpt-6.1-sol` keeps its description.
4. MUST update the expected values of the existing tests the TechSpec's
   Testing Approach names: the snapshot literal and the `review` row of the
   work-category test; `TestRecommendedProfileRecommendsNoLuna`, which keeps
   its name, stops excepting `review` and asserts invariant 2 for every
   category; the catalog description pins; and
   `TestProfilesShowPrintsTheReviewBlockOfTheSnapshot`, which asserts
   Surface Transcript 1 of the TechSpec line by line with its exit code. A
   test that uses `gpt-6-luna` as fixture data under an explicit
   configuration keeps it.
5. MUST update the model reference: the date lines, the `review` row, the
   rationale with the summary table of
   [references/review-measurement.md](references/review-measurement.md) and
   its limits, and the snapshot of 2026-12-08 moved under the history
   heading. Dated records keep the names they recorded.
6. MUST update the `review` line, the YAML example that shows the `review`
   recommendation, the catalog descriptions and the snapshot date of the
   configuration guide, the usage guide and the Roundfix skill's profile
   reference; edit the skill under `.agents/skills/roundfix/`, sync its copy
   with `make skills-sync`, raise the Roundfix skill version once in both
   `SKILL.md` files, record it with
   `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`,
   and re-record the Behavior Surface record with
   `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`.
7. MUST set the `review` profile of this repository's `.roundfixrc.yml` to
   the YAML of the TechSpec's Data Models and update the header comment lines
   that describe it; every other profile and comment keeps its bytes.
8. MUST NOT change `internal/cli/cli_test.go` (invariant 6), any selection
   of the Baseline semantic analysis, dated measurement records or earlier
   ADRs; ADR-0461 and ADR-0463 are already written.

## Subtasks

- [ ] Snapshot date, `review` selections and rationale lines.
- [ ] Model Catalog descriptions.
- [ ] Pinned tests: work-category row, no-Luna invariant for every category, catalog descriptions, the `review` block transcript.
- [ ] Model reference, configuration and usage guides.
- [ ] Skill profile reference, its synced copy, the version record and the Behavior Surface record.
- [ ] This repository's `review` profile and its header comment.

## Acceptance Criteria

- [ ] `roundfix profiles show` with no Project Config prints `review` as `codex / gpt-6.2-sol / low` then `codex / gpt-6.1-sol / high` under the snapshot 2026-12-09, and no selection it prints names a Luna model.
- [ ] Every category other than `review` prints the selections and rationale lines of the snapshot of 2026-12-08.
- [ ] The Model Catalog describes `gpt-6.2-sol` as the built-in implementation and review default, and `gpt-6-luna` only as fast and affordable.
- [ ] The model-selection, public-documentation, skill coverage and owned skill version contract tests pass against the new snapshot.
- [ ] The `review` profile of `.roundfixrc.yml` is `codex / gpt-6.2-sol / low` then `codex / gpt-6.1-sol / high`, and no other profile changes.

## Context

- instruction: `docs/specs/0433-the-review-selection-runs-on-sol-low/references/sources.md`
- interface: `internal/config/recommendations.go`
- interface: `internal/config/recommended_profile_test.go`
- interface: `internal/agent/catalog.go`
- interface: `internal/agent/agent_test.go`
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

- Recommended Profile snapshot, read by the built-in profiles, `roundfix profiles show`, the Update Check and `roundfix profiles check` — consumers: `./internal/config`, `./internal/agent`, `./internal/cli`
- Model reference and public guides held to the snapshot — consumers: `./internal/docscontract`
- Roundfix skill version record — consumers: `./skills`

## Verification

- `grep -qE 'ModelRecommendationSnapshotVersion[^"]*"2026-12-09"' internal/config/recommendations.go && grep -qF 'The latest Sol at low effort found the most real defects in the review measurement of 2026-12-07.' internal/config/recommendations.go && go test -count=1 ./internal/config ./internal/agent ./internal/cli` — expected: exit 0.
- `grep -qE 'ModelRecommendationSnapshotVersion[^"]*"2026-12-09"' internal/config/recommendations.go && out="$(go test -count=1 -v -run '^(TestRecommendedProfileCoversEveryWorkCategory|TestRecommendedProfileRecommendsNoLuna|TestRecommendedProfileFallbackChangesRuntimeExceptReview|TestRecommendedModelsAreInTheModelCatalog)$' ./internal/config 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestRecommendedProfileCoversEveryWorkCategory TestRecommendedProfileRecommendsNoLuna TestRecommendedProfileFallbackChangesRuntimeExceptReview TestRecommendedModelsAreInTheModelCatalog; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -qF 'built-in implementation and review default' internal/agent/catalog.go && ! grep -qF 'fast and affordable; built-in review default' internal/agent/catalog.go && out="$(go test -count=1 -v -run '^(TestModelCatalogsExposeOrderedPickerData|TestModelCatalogOpensWithTheCurrentModels)$' ./internal/agent 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestModelCatalogsExposeOrderedPickerData TestModelCatalogOpensWithTheCurrentModels; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -qF 'codex / gpt-6.2-sol / low' internal/cli/profiles_show_recommended_test.go && out="$(go test -count=1 -v -run '^TestProfilesShowPrintsTheReviewBlockOfTheSnapshot$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestProfilesShowPrintsTheReviewBlockOfTheSnapshot "` — expected: exit 0.
- `tr -s '[:space:]' ' ' < docs/references/model-selection.md | grep -qF -- "Updated 2026-12-09." || { printf 'missing phrase in %s: %s\n' docs/references/model-selection.md "Updated 2026-12-09." >&2; exit 1; }; grep -q '2026-12-09' docs/user-guide/usage.md && grep -q '2026-12-09' docs/user-guide/configuration.md && out="$(go test -count=1 -tags docscontract -v -run '^(TestModelSelectionReferenceStatesTheShippedSnapshot|TestProfilesDocumentationContractMatchesPublicGuidance|TestTheSkillCoverageMapIsCurrent)$' ./internal/docscontract 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestModelSelectionReferenceStatesTheShippedSnapshot TestProfilesDocumentationContractMatchesPublicGuidance TestTheSkillCoverageMapIsCurrent; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -q '2026-12-09' .agents/skills/roundfix/references/profiles.md && cmp -s .agents/skills/roundfix/references/profiles.md skills/roundfix/references/profiles.md && out="$(go test -count=1 -v -run '^TestEveryOwnedSkillVersionIsRecorded$' ./skills 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded "` — expected: exit 0.
- `review="$(sed -n '/^  review:/,/^  [a-z]/p' .roundfixrc.yml)" || exit 1; printf '%s\n' "$review" | grep -q 'model: gpt-6.2-sol' && printf '%s\n' "$review" | grep -q 'reasoning_effort: low' && printf '%s\n' "$review" | grep -q 'model: gpt-6.1-sol' && ! printf '%s\n' "$review" | grep -q 'luna' && ! grep -q 'REVIEW: codex .gpt-6-luna' .roundfixrc.yml` — expected: exit 0.

## References

- `_prd.md` → Goals 1-4, User Stories 1-2, Core Features 1-7, Success Metrics 1-3, Decisions (decisions 01a252e5 and 01a2531d).
- `_techspec.md` → Build Order 1, API Contract 1, Data Models, Interfaces (invariants 1-7), Surface Transcript 1, Testing Approach.
- [references/review-measurement.md](references/review-measurement.md), [references/sources.md](references/sources.md); ADR-0463, ADR-0461, ADR-0180, ADR-0235, ADR-0416.

## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-testing, testing-boss, tech-writer, evidence-gate.

Implemented the 2026-12-09 snapshot: review prefers codex / gpt-6.2-sol / low with codex / gpt-6.1-sol / high as fallback. Its rationale names the measurement; the unused fast-work rationale constant was removed. Other category selections and rationale bytes were preserved. The no-Luna invariant now covers review, and the CLI transcript pins every review-block line and exit 0.

Updated the two catalog descriptions without moving identifiers. Updated public guidance and review YAML examples, retained the December 8 snapshot under history, and included the measurement summary and limitations. Raised the Roundfix skill once to 0.1.299, synchronized its mirror and regenerated the version and coverage records. The repository configuration diff changes only review and its descriptive comment.

Acceptance evidence:
- Default review output and absence of recommended Luna: whole CLI package passed (363.528s); whole config package passed (1.656s), including category and no-Luna assertions.
- Other categories: unchanged recommendation entries in the diff; whole config package passed.
- Catalog descriptions and ordering: whole agent package passed (11.059s).
- Snapshot documentation and records: whole docscontract package passed with docscontract tag (143.884s); whole skills package passed after final recording (1.803s).
- Repository review configuration: whole config package passed, including the repository-profile assertion. Updated its additional review pin in internal/config/repository_profiles_test.go; all other retained profile expectations remain unchanged.

Commands used GOCACHE=/tmp/433-go-cache because the default cache is read-only. Required regenerations succeeded: make skills-sync; go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions; go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage. Whole test units run: go test ./internal/config ./internal/agent (pass), go test ./internal/config ./internal/agent ./internal/cli ./skills (initial mixed results; CLI passed), go test -tags docscontract ./internal/docscontract (pass), go test ./skills (final pass). Initial config failure exposed the additional repository-profile pin; initial agent/skills checks overlapped reference edits, and subsequent settled-tree whole-package checks passed. The skill record was regenerated again after the final reference edit before the final whole skills run.

git diff --check passed. internal/cli/cli_test.go remains untouched. No Task status change, commit, push, cross-project message, or declared Verification command was performed. Daemon Verification and settlement remain pending.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/config/repository_profiles_test.go`

## Carry-forward provenance

- Source Run: `run_20261210T063738Z_e7878b065b19f55b`
- Source commit: `257deaf447feba0efde9205c2898e76c23b2c230`
