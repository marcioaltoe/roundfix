---
task: task_06
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
status: completed
type: backend
complexity: high
---

# Task 06: Ship the 2026-12-08 Recommended Profile snapshot without Luna

## Overview

Second half of the original task_01, after task_01 added the Model Catalog
entries and the Baseline analysis constants. The snapshot, the tests that pin
it, the model reference, the guides and the skill text stay in one Task
because the public-documentation contracts read the snapshot from the code
and the skill together.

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
3. MUST update every test that pins the recommendation — the work-category
   test of the Recommended Profile and the three pins in `internal/cli/cli_test.go` — and add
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
   This includes `TestRunDoctorProfileReadinessReportsLegacyAdapterThroughEffectiveProfile`
   (`internal/cli/doctor_test.go`, the `affected categories` line near line
   1005), whose expected list must name `review fallback[1]` under its own
   tuple, and the Task is not handed back until `go test -count=1 ./internal/cli`,
   the whole package with no `-run` filter, exits 0.
4. MUST change `TestRepositoryProfilesFollowTheRecommendedProfile` so it
   asserts the profiles this Spec leaves in place instead of universal
   adoption: `chore` equals the Recommended Profile; `review` equals the
   2026-11-17 `review` selections; every other profile of `.roundfixrc.yml`
   keeps, as a named value in the test, the exact preferred and fallback
   tuples it holds on the Delivery Base, with a comment that the follow-up
   Spec on `review` restores universal adoption. No profile of
   `.roundfixrc.yml` other than `chore` changes.
5. MUST add `TestProfilesShowPrintsTheReviewBlockOfTheSnapshot`, which asserts
   Surface Transcript 1 of the TechSpec line by line with its exit code.
6. MUST update the model reference: the `Updated 2026-12-08.` line, the
   table, the rationale, the rate figures of
   [references/sources.md](references/sources.md), the Baseline analysis
   sentence and the catalog list, with the 2026-11-17 snapshot moved under
   its history. The mentions of `gpt-5.6-sol` and `gpt-5.6-terra` that the
   public-documentation contract requires stay.
7. MUST update the category prose, the YAML examples, the catalog list and
   the snapshot date of the configuration and usage guides and of the Roundfix
   skill's profile reference; sync the skill copy with `make skills-sync`,
   record the skill version with
   `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`
   and re-record the Behavior Surface record with the
   `-record-skill-coverage` step of `TestTheSkillCoverageMapIsCurrent`.
8. MUST set this repository's `chore` profile to the preferred
   `codex / gpt-6.1-terra / high` and update the header comment lines that
   describe it; its Claude fallback and every other profile keep their bytes.
9. MUST NOT change `internal/baseline/assets/decisions.json`, `docs/agents/`,
    the Baseline text of `docs/user-guide/context-driven-development.md`,
    dated measurement records or earlier ADRs.

10. The `_authorization.md` list bounds Governed Paths only; this Task also
    changes the ordinary paths its requirements name. task_01 already added
    the Model Catalog entries and the Baseline analysis constants; do not
    change them.

## Subtasks

- [ ] Snapshot date, selections and rationales outside `review`.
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

- Recommended Profile snapshot, read by the built-in profiles, `roundfix profiles show`, the Update Check and `roundfix profiles check` — consumers: `./internal/config`, `./internal/cli`
- Model reference and public guides held to the snapshot — consumers: `./internal/docscontract`
- Roundfix skill version record — consumers: `./skills`

## Verification

- `grep -qE 'ModelRecommendationSnapshotVersion[^"]*"2026-12-08"' internal/config/recommendations.go && go test -count=1 ./internal/config ./internal/cli` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestRecommendedProfileCoversEveryWorkCategory|TestRecommendedProfileRecommendsNoLuna|TestRecommendedModelsAreInTheModelCatalog)$' ./internal/config 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestRecommendedProfileCoversEveryWorkCategory TestRecommendedProfileRecommendsNoLuna TestRecommendedModelsAreInTheModelCatalog; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^TestProfilesShowPrintsTheReviewBlockOfTheSnapshot$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestProfilesShowPrintsTheReviewBlockOfTheSnapshot "` — expected: exit 0.
- `tr -s '[:space:]' ' ' < docs/references/model-selection.md | grep -qF -- "Updated 2026-12-08." || { printf 'missing phrase in %s: %s\n' docs/references/model-selection.md "Updated 2026-12-08." >&2; exit 1; }; grep -q '2026-12-08' docs/user-guide/usage.md && grep -q '2026-12-08' docs/user-guide/configuration.md && out="$(go test -count=1 -tags docscontract -v -run '^(TestModelSelectionReferenceStatesTheShippedSnapshot|TestProfilesDocumentationContractMatchesPublicGuidance|TestTheSkillCoverageMapIsCurrent)$' ./internal/docscontract 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestModelSelectionReferenceStatesTheShippedSnapshot TestProfilesDocumentationContractMatchesPublicGuidance TestTheSkillCoverageMapIsCurrent; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -q '2026-12-08' .agents/skills/roundfix/references/profiles.md && cmp -s .agents/skills/roundfix/references/profiles.md skills/roundfix/references/profiles.md && out="$(go test -count=1 -v -run '^TestEveryOwnedSkillVersionIsRecorded$' ./skills 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded "` — expected: exit 0.
- `chore="$(sed -n '/^  chore:/,/^[a-z]/p' .roundfixrc.yml)" || exit 1; printf '%s\n' "$chore" | grep -q 'model: gpt-6.1-terra' && ! printf '%s\n' "$chore" | grep -q 'luna' && review="$(sed -n '/^  review:/,/^  [a-z]/p' .roundfixrc.yml)" && printf '%s\n' "$review" | grep -q 'model: gpt-6-luna'` — expected: exit 0.

## References

- `_prd.md` → Goals 1-2, User Stories 1-2, Core Features 1-5, Success Metric 1, Decisions (2026-12-07, decision 01a252e5).
- `_techspec.md` → Build Order 1, API Contract 1, Data Models, Interfaces (invariants 1-3), Surface Transcript 1, Testing Approach.
- [references/sources.md](references/sources.md); ADR-0461, ADR-0180, ADR-0069, ADR-0235.

## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-testing, testing-boss, tech-writer, evidence-gate, systematic-debugging, no-workarounds.

Implemented the 2026-12-08 snapshot: implementation categories prefer the latest Sol (`gpt-6.2-sol/high`), frontend falls back to `gpt-6.2-sol/xhigh`, and chore prefers `gpt-6.1-terra/high`. Review keeps its two 2026-11-17 selections and rationales byte for byte. Added the no-Luna invariant and exact review-block transcript tests. Updated recommendation pins, five-tuple proof counts, the six-tuple optional-category case, and the legacy-adapter test to exercise implementation and review fallback as separate failing tuples without dropping its other assertions.

The model reference now states the date, selections, rationales, catalog order, Baseline analysis selections and Standard-mode credit figures from the supplied sources; the 2026-11-17 text is retained under history. Configuration, usage and the canonical skill profile reference state the same snapshot. `make skills-sync` synchronized the embedded copy; the authorized record command generated one final Roundfix skill patch version, 0.1.297, and its digest. The Behavior Surface record was regenerated through its authorized record command. No Model Catalog or Baseline analysis source changes were needed: task_01 already supplied them.

Acceptance evidence:

- Snapshot output, unchanged review and no Luna outside review: the config package exercises `TestRecommendedProfileCoversEveryWorkCategory`, `TestRecommendedProfileRecommendsNoLuna` and all recommendation rows. The CLI transcript test compares every line of the final review block, empty stderr and exit 0; the general profiles-show test checks all categories.
- Catalog membership and order: whole-package config and agent tests pass, including the existing catalog-order test and `TestRecommendedModelsAreInTheModelCatalog`.
- Public guidance contracts: the whole docscontract package passes against the updated model reference, guides and skill reference. The whole skills package passes against the generated version record and synchronized copies.
- Repository config: an explicit byte comparison against HEAD confirmed all nine non-chore profile blocks and chore's fallback block remain identical. The repository-profile test pins Delivery Base tuples by name for every retained profile and compares chore with the recommendation; all ten profiles are required.

Focused implementation checks:

- `go test ./internal/config ./internal/agent` — exit 0 (config 2.177s; agent 12.802s), after the final config-test edit.
- `go test -tags docscontract ./internal/docscontract` — exit 0 (135.526s).
- `go test ./skills` — exit 0 (3.338s), after final skill sync and version recording.
- `go test ./internal/cli -run '^(TestRunDoctorProfileReadinessReportsLegacyAdapterThroughEffectiveProfile|TestCharacterizationDeclaredBreakDoctorProvesConfiguredOptionalCategory|TestProfilesShowPrintsTheReviewBlockOfTheSnapshot)$'` — exit 0 (0.777s), after the final CLI edit.
- `go test -count=1 ./internal/cli` — exit 0 (237.295s), after the final CLI edit, with no repository mutation during the run.
- `git diff --check` — exit 0. Scope inspection found no changes to docs/agents, decisions.json, the context-driven-development guide, dated measurements, earlier ADRs, the Task Graph or other Task files. Canonical and embedded Roundfix profile references and SKILL.md files match byte for byte.

The initial diagnostic artifact was inspected and contained no command output. Its short-circuiting snapshot check failed because the previous turn had made no implementation changes. An early whole CLI run exposed the optional-category count and legacy-adapter expectation above, plus suite-guard reports caused by editing the repository while tests ran. Those expectations were repaired; a superseded run was stopped, and the final whole CLI run was started after the last implementation edit with the worktree held stable.

`make baseline-digests` was not executed: automatic approval review rejected it because its possible derived Baseline writes exceed the Spec's explicitly sanctioned outputs. A retry explaining the repository's sanctioned-digest rule and the command's inspected output roots was also rejected. No indirect regeneration or manual digest edit was used. All other authorized regeneration commands exited 0. The sandbox's initial loopback initialization error required escalated shell calls for the reads and checks in this session.

Decision needed: May the Supervisor authorize and run `make baseline-digests`, whose possible derived Baseline outputs automatic approval review judged outside this Task's sanctioned output list, to satisfy docs/agents/specific-repository.md's owned-skill regeneration rule?

Task status is unchanged. Declared Task Verification and repository Verification remain with the Daemon; no commit, push, pull request or cross-project message was made.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/cli/doctor_characterization_test.go`
- `internal/cli/doctor_test.go`
- `internal/config/repository_profiles_test.go`

## Carry-forward provenance

- Source Run: `run_20261209T130533Z_1104ab3f3d54a385`
- Source commit: `4feb1fc102c8d3d52b855e427d30507c1d6b0430`
