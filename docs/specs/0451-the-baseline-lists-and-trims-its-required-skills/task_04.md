---
task: task_04
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: completed
type: backend
complexity: high
---

# Task 04: The Baseline modules stop requiring and dispatching the twenty-two skills

## Overview

Complete the seven module cuts, the existing test updates, ADR registration, and the four sanctioned regeneration steps in the assigned ACP worktree. Finish the affected package checks and record their outcomes before hand-back so the module versions, catalog and current Baseline can settle together.

## Requirements

1. MUST remove from `requiredSkills` and from `skillDispatch` of the seven module files, which are Governed Paths granted by `_authorization.md`, the skills Core Feature 5 lists: `backend` (`inngest-middleware`, `inngest-setup`, `vertical-slice-architecture`), `frontend` (`core-web-vitals`, `fixing-motion-performance`, `frontend-docs`, `motion`, `react-hook-form-zod`, `tanstack-table`, `wcag-audit-patterns`, `web-design-guidelines`), `go` (`golang-lint`), `python` (`fastapi`, `developing-with-streamlit`), `rust` (`clap-rust`, `cut-release`, `rust-cli`), `tui-surface` (`bubbletea`) and `typescript` (`architectural-analysis`, `business-storyteller`, `git-rebase`, `typescript-advanced`). Every other required skill and dispatch entry stays byte-identical; `rust` keeps `rust-expert`, `tui-surface` keeps `tui-design`; no module, Baseline Profile or Skill Activation is removed, and `internal/baseline/assets/skill-activations.json` does not change. The profile name `rust-cli` is not a skill entry and stays.
2. MUST NOT add any of the twenty-two to the Retired Skills, and MUST NOT write a Setup Snapshot, a Vendored Skill, `skills-lock.json` or anything under `internal/baseline/assets/source-baselines/` (invariant 8). When a regeneration command below changes one of them, the Task stops and hands back instead of keeping the change.
3. MUST update the tests that state the old modules, without weakening what they protect:
   - rename `TestTheBackendModuleTakesTheSevenOfficialInngestSkills` (`internal/baseline/inngest_skills_test.go`) to `TestTheBackendModuleTakesFiveOfTheSevenOfficialInngestSkills`, and `TestTheBackendModuleRequiresTheSevenInngestSkills` (`internal/cli/baseline_update_inngest_migration_test.go`) to `TestTheBackendModuleRequiresFiveOfTheSevenInngestSkills`; both assert the five that stay and the absence of `inngest-middleware` and `inngest-setup`. `TestBaselineUpdateApprovedApplyDeletesTheReplacedInngestSkill` keeps its name and behavior;
   - `TestThePythonModuleDispatchesItsSkills` and `TestThePythonProfileRendersThePythonGuide` (`internal/baseline/python_profile_test.go`), `TestPersonStartedSkillsAreDispatchedOnlyWhenThePersonAsks` (`internal/baseline/skill_dispatch_review_test.go`), `TestTheSkillGuidesStateThePersonOnlySkillClause` (`internal/baseline/person_only_skill_test.go`, whose `cut-release` dispatch leaves) and `TestRunDoctorDerivesExternalSkillRequirementFromSetupManifest` (`internal/cli/doctor_test.go`, `bubbletea` and `golang-lint`) drop the skills that left;
   - recompute the required-skill counts of the built-in profiles in the subtest `the_built_in_profiles_keep_their_names` of `TestTheRequiredSkillsCoverTheRenderedDispatch` (`internal/baseline/catalog_activation_requirement_test.go`) from the trimmed modules; the TechSpec computed 39, 89, 36, 31 and 80, and the Task records what the catalog gives.
   No other test is renamed or removed.
4. MUST write the decision record numbered 0496, `docs/adr/0496-the-baseline-stops-requiring-twenty-two-unused-skills-without-retiring-them.md`, from the PRD's `## Decisions` (the maintainer's decision of 2026-12-11) and amend `docs/adr/0380-a-skill-the-catalog-replaces-is-followed-to-its-replacements-and-retired.md` and `docs/adr/0322-a-python-profile-imports-the-published-upstream-python-preset.md` by the amendment lifecycle of `docs/agents/docs-layout.md`: each stays `accepted`, its header gains the `amended_by:` list naming the new record, and its body gains, after the changed text, the dated notice `Amended by` the new record `(2026-12-11)` in the form that guide gives, saying that the `backend` module requires five of the seven Inngest skills (ADR-0380) or the `python` module seven of the nine Python skills (ADR-0322), and that a skill may leave the required skills without becoming a Retired Skill. Set `knowledge: true` on the line after `status` in the new record's frontmatter. When authoring the ADR, add `docs/adr/0496-the-baseline-stops-requiring-twenty-two-unused-skills-without-retiring-them.md` in order under the Standard Export List in `.secondbrain-export` by hand before the Managed Refresh in requirement 5.
5. MUST then run, in this order, the commands `_authorization.md` sanctions for this step, keeping the bytes each writes and changing none of their outputs by hand:
   - `go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1`, which raises the `version` of each of the seven modules and records it in `internal/baseline/module-versions.json`;
   - `make baseline-digests`, which rewrites the formatter golden of the skill dispatch guide, the digest pin of `standard-typescript-monorepo.json` and the catalog and plan files under `internal/baseline/testdata/`;
   - the Managed Refresh `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text`, which removes the entries of `bubbletea` and `golang-lint` from this repository's `docs/agents/skill-dispatch.md` and updates `docs/agents/setup-context.json`; this repository's installed copies and lock entries of `bubbletea` and `golang-lint` stay;
   - `go test ./internal/spec -run '^TestCoverageEquivalence$' -update-coverage-record -count=1`, which records the two renamed tests in `docs/references/coverage-record.json`.
6. Among the files that already exist, MUST NOT change the user guide, `CONTEXT.md`, the Roundfix skill, the release workflow, any Makefile, `.roundfixrc.yml`, or any of the six governed tests of `internal/cli` that `_authorization.md` names. The tests that read a Setup Snapshot or the lock, named in the TechSpec's Testing Approach, pass without a change; a failure there means the Task wrote what the Catalog Skill Bump alone may write.

## Subtasks

Carry out these steps in order in the assigned ACP worktree. Continue with the in-scope implementation after preflight and any expected red test result.

- [ ] Apply requirement 1 as a coordinated edit of all seven modules, removing the listed skills from both `requiredSkills` and `skillDispatch`.
- [ ] Write decision record 0496, amend ADR-0380 and ADR-0322, and register the `.secondbrain-export` entry by hand as required by requirement 4.
- [ ] Run the first three sanctioned regeneration commands in requirement 5 in order: module record, `make baseline-digests`, then Managed Refresh. Wait for each result before proceeding and apply the stop rule in requirement 2.
- [ ] Finish the existing assertions, built-in profile counts and both Inngest renames in requirement 3. Run the final sanctioned coverage record command in requirement 5 after both renames.
- [ ] After the last edit and regeneration, apply the existing whole-package rule in `implement-task` §7 to the affected test units, including the one that runs `TestCatalogCompatibility`. Wait for every test and regeneration command to exit, review the results, and record the outcomes in `## Result` before handing back to the Daemon for Verification.

## Acceptance Criteria

- [ ] No module requires or dispatches any of the twenty-two; every other required skill and dispatch entry is unchanged.
- [ ] Each of the seven modules carries its next recorded version, the catalog digests are current, and this repository's Baseline is current without the dispatch entries of `bubbletea` and `golang-lint`.
- [ ] The decision record 0496 exists and ADR-0380 and ADR-0322 carry its amendment notice.

## Context

- instruction: `docs/agents/docs-layout.md`
- interface: `internal/baseline/assets/modules/backend.json`
- interface: `internal/baseline/assets/modules/frontend.json`
- interface: `internal/baseline/assets/modules/go.json`
- interface: `internal/baseline/assets/modules/python.json`
- interface: `internal/baseline/assets/modules/rust.json`
- interface: `internal/baseline/assets/modules/tui-surface.json`
- interface: `internal/baseline/assets/modules/typescript.json`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/skill-dispatch.md`
- interface: `internal/baseline/assets/profiles/standard-typescript-monorepo.json`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.diagnostics.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `internal/baseline/inngest_skills_test.go`
- interface: `internal/baseline/python_profile_test.go`
- interface: `internal/baseline/skill_dispatch_review_test.go`
- interface: `internal/baseline/person_only_skill_test.go`
- interface: `internal/baseline/catalog_activation_requirement_test.go`
- interface: `internal/cli/baseline_update_inngest_migration_test.go`
- interface: `internal/cli/doctor_test.go`
- creates: `docs/adr/0496-the-baseline-stops-requiring-twenty-two-unused-skills-without-retiring-them.md`
- interface: `docs/adr/0380-a-skill-the-catalog-replaces-is-followed-to-its-replacements-and-retired.md`
- interface: `docs/adr/0322-a-python-profile-imports-the-published-upstream-python-preset.md`
- interface: `.secondbrain-export`
- interface: `docs/agents/skill-dispatch.md`
- interface: `docs/agents/setup-context.json`
- interface: `docs/references/coverage-record.json`

## Consumers

- The required skills and skill dispatch of the seven modules, read by the catalog, the update and the Doctor Command — consumers: `./internal/baseline`, `./internal/cli`
- The test names the coverage record holds — consumers: `./internal/spec`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/baseline -run '^(TestTheBackendModuleTakesFiveOfTheSevenOfficialInngestSkills|TestThePythonModuleDispatchesItsSkills|TestThePythonProfileRendersThePythonGuide|TestPersonStartedSkillsAreDispatchedOnlyWhenThePersonAsks|TestTheSkillGuidesStateThePersonOnlySkillClause|TestTheRequiredSkillsCoverTheRenderedDispatch|TestEveryBaselineModuleVersionIsRecorded|TestCatalogCompatibility)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestTheBackendModuleTakesFiveOfTheSevenOfficialInngestSkills TestThePythonModuleDispatchesItsSkills TestThePythonProfileRendersThePythonGuide TestPersonStartedSkillsAreDispatchedOnlyWhenThePersonAsks TestTheSkillGuidesStateThePersonOnlySkillClause TestTheRequiredSkillsCoverTheRenderedDispatch TestEveryBaselineModuleVersionIsRecorded TestCatalogCompatibility; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli -run '^(TestTheBackendModuleRequiresFiveOfTheSevenInngestSkills|TestBaselineUpdateApprovedApplyDeletesTheReplacedInngestSkill|TestRunDoctorDerivesExternalSkillRequirementFromSetupManifest)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestTheBackendModuleRequiresFiveOfTheSevenInngestSkills TestBaselineUpdateApprovedApplyDeletesTheReplacedInngestSkill TestRunDoctorDerivesExternalSkillRequirementFromSetupManifest; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `! grep -q 'bubbletea' docs/agents/skill-dispatch.md || { echo 'skill dispatch guide still names bubbletea' >&2; exit 1; }; ! grep -q 'golang-lint' docs/agents/skill-dispatch.md || { echo 'skill dispatch guide still names golang-lint' >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v -tags docscontract ./internal/cli -run '^TestBaselineUpdateSurfaceTranscriptThisRepositoryIsCurrent$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- '--- PASS: TestBaselineUpdateSurfaceTranscriptThisRepositoryIsCurrent ' "$f" || { echo 'missing pass: TestBaselineUpdateSurfaceTranscriptThisRepositoryIsCurrent' >&2; exit 1; }` — expected: exit 0.
- `grep -qE '^amended_by:.*049[6]' docs/adr/0380-a-skill-the-catalog-replaces-is-followed-to-its-replacements-and-retired.md || { echo 'ADR-0380 lacks the amendment' >&2; exit 1; }; grep -qE '^amended_by:.*049[6]' docs/adr/0322-a-python-profile-imports-the-published-upstream-python-preset.md || { echo 'ADR-0322 lacks the amendment' >&2; exit 1; }; test -f docs/adr/0496-the-baseline-stops-requiring-twenty-two-unused-skills-without-retiring-them.md || exit 1; grep -q 'TestTheBackendModuleTakesFiveOfTheSevenOfficialInngestSkills' docs/references/coverage-record.json || { echo 'coverage record lacks the renamed test' >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./internal/spec -run '^TestCoverageEquivalence$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- '--- PASS: TestCoverageEquivalence ' "$f" || { echo 'missing pass: TestCoverageEquivalence' >&2; exit 1; }` — expected: exit 0.

## References

- `_prd.md` → Goals (third and fourth), User Stories 3, 4 and 5, Core Features 5, 6, 7, 8, 9 and 13, Success Metric 3, Success Metric 4, Decisions (the third entry).
- `_techspec.md` → System Architecture (Modules), Data Models (Module file; Module Version Record; Coverage record), Invariant 8, Testing Approach (The cut), Build Order 4, Risks & Considerations (Merge order; Inferred outputs; A partial grant; Restore), ADR Alternatives.
- ADR-0380, ADR-0322, ADR-0350, ADR-0191, ADR-0448, ADR-0250.

## Result

Skills loaded: implement-task, coding-guidelines, golang-testing, testing-boss, golang-cli, tech-writer, setup-context-driven, roundfix, evidence-gate.

Implemented the seven coordinated module cuts and updated the existing assertions. Both Inngest tests now name five of seven and assert that middleware and setup are absent; the migration deletion test is unchanged. The built-in profile count assertions are 39, 89, 36, 31 and 80, confirmed by the whole baseline package.

Acceptance evidence:
- Compared each edited module against its HEAD JSON with only the specified required skills and dispatch objects filtered out and its recorded version substituted: all seven matched. Every other JSON value is preserved; remaining dispatch object text was not rewritten. rust-expert, tui-design, profiles and skill activations remain.
- The sanctioned module record command exited 0 and recorded the next versions. The first digest attempt encountered a syntax error in an in-flight test edit; corrected that edit and reran make baseline-digests, which exited 0 and wrote its sanctioned outputs. No generated output was hand-edited.
- The sanctioned Managed Refresh exited 0, reported verified, changed exactly docs/agents/skill-dispatch.md and docs/agents/setup-context.json, and skipped skills. Confirmed bubbletea and golang-lint are absent from the dispatch guide. Its initial sandbox attempt could not write the existing Go cache; the authorized retry succeeded with cache access.
- Added accepted ADR-0496 with knowledge: true and registered its ordered Standard Export List entry before Managed Refresh. ADR-0380 and ADR-0322 stay accepted and carry amended_by: [ADR-0496] plus the dated notices describing five Inngest and seven Python requirements and the distinction from retirement.
- The sanctioned coverage record command exited 0 after both renames. Its generated diff includes other previously unrecorded tests as the authorization anticipates.
- Postflight found no changes to Setup Snapshots, source-baselines, vendored skills, skills-lock.json, skill activations, or the other prohibited paths. The pre-existing change at entry was this Task file only.

Whole affected test-unit check after the final implementation and regeneration:
- go test -count=1 ./internal/baseline ./internal/cli ./internal/spec — exit 0.
- internal/baseline: ok (77.982s), including TestCatalogCompatibility and snapshot/lock consumers.
- internal/cli: ok (287.047s).
- internal/spec: ok (30.360s).
- git diff --check — exit 0.

Execution-order note: the module record command was started before the ADR edits, and existing test edits overlapped the first digest attempt. The ADR and export entry were present before Managed Refresh; successful regenerations followed the required command order and retained generated bytes.

No declared Verification command was run. Status remains Daemon-owned. No commit, push, pull request or cross-project message was made. Handing back the implementation for Daemon Verification.

## Carry-forward provenance

- Source Run: `run_20261213T010749Z_5770889e55e2cc19`
- Source commit: `7b4fee7e580cc7d0d489f5a858ae89cc9380048c`
