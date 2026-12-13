---
task: task_07
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: completed
type: test
complexity: medium
---

# Task 07: Prove the catalog and adopter behavior after the skill cut

## Overview

Prove that the trimmed modules no longer require or dispatch the twenty-two skills, and that an adopter's update and Doctor Command preserve the approved behavior.

## Requirements

1. MUST add the test `TestTheRequiredSkillsListNamesNoneOfTheTwentyTwoSkills` and the test `TestTheCutRetiresNoSkill` in a new file `internal/baseline/required_skills_cut_test.go`: the first asserts, through `Catalog.RequiredSkillsList` (task_01) and the rendered dispatch of every built-in profile, that none of the twenty-two is required or dispatched by any module; the second asserts that none of the twenty-two is in the Retired Skills.
2. MUST add, beside `internal/cli/baseline_update_missing_skills_test.go`, a new file `internal/cli/baseline_update_skills_that_left_test.go` with the test `TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules`, run as the neighbouring tests run. In an adopter whose profile's modules required a skill that left, it asserts: with the skill not installed, the update preview does not offer it as a Missing Required Skill and the Doctor Command reports the Repository Skill Set ready; with the skill installed and locked, the approved update deletes no copy and no lock entry of it and lists nothing as retired, and the Doctor Command reports the Repository Skill Set ready.
3. MUST put `t.Parallel()` first in both isolated catalog tests and in the adopter test if it uses the existing isolated helpers.
4. MUST finish this Task without regeneration. The coverage comparison treats added tests as informational, as `TestCompareCoverageRecordsReportsAddedTestWithoutRegression` in `internal/spec/coverage_test.go` verifies.

## Subtasks

- [ ] Add the two catalog tests and their assertions.
- [ ] Add the adopter test with the preview, approved update and Doctor Command assertions.
- [ ] Apply the existing whole-package rule in `implement-task` §7 to the affected test units. Wait for each check to exit, review its result, and record the outcomes in `## Result` before handing back to the Daemon for Verification.

## Acceptance Criteria

- [ ] The Required Skills List and rendered dispatch for every built-in profile exclude all twenty-two skills.
- [ ] None of the twenty-two is a Retired Skill. An approved update deletes no copy or lock entry of them, the preview offers none as missing, and the Doctor Command reports the Repository Skill Set ready.

## Context

- creates: `internal/baseline/required_skills_cut_test.go`
- instruction: `internal/cli/baseline_update_missing_skills_test.go`
- creates: `internal/cli/baseline_update_skills_that_left_test.go`
- instruction: `internal/spec/coverage_test.go`

## Consumers

None. The three tests exercise the existing catalog and adopter contracts.

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./internal/baseline -run '^(TestTheRequiredSkillsListNamesNoneOfTheTwentyTwoSkills|TestTheCutRetiresNoSkill)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestTheRequiredSkillsListNamesNoneOfTheTwentyTwoSkills TestTheCutRetiresNoSkill; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./internal/cli -run '^TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- '--- PASS: TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules ' "$f" || { echo 'missing pass: TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules' >&2; exit 1; }` — expected: exit 0.

## References

- `_prd.md` → Goals (third and fourth), User Stories 3, 4 and 5, Core Features 5, 6 and 7, Success Metrics 1 and 3, Decisions (the Delegated Decision of the PRD phase).
- `_techspec.md` → Coverage Map (Core Features 5, 6 and 7), Testing Approach (The cut), Build Order 5.
- ADR-0350, ADR-0191.

## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-testing, testing-boss, tech-writer, evidence-gate.

Added the two isolated parallel catalog regression tests. The Required Skills List is checked for every module and rendered dispatch for every built-in profile against the explicit twenty-two-name cut; the retirement test checks every name against Retired Skills.

Added the parallel adopter regression using the existing isolated Go profile helpers and golang-lint, formerly required by its Go module. Both absent and installed-and-locked cases exercise preview, approved update and Doctor. Assertions require no missing offer, retirement or deletion, unchanged repository bytes and lock, and Doctor skill readiness.

Focused whole-package evidence:
- `go test ./internal/baseline ./internal/cli`: baseline passed (122.751s); CLI exposed a redundant fixture commit in the absent case, which was corrected.
- After that correction, `go test ./internal/cli` exited 1 (599.674s). The output reports an unrelated helper-lifeline inner binary failure: suiteguard could not fingerprint `.aws`, which disappeared from the worktree. The new adopter test is not listed as failing in this final run. Full CLI green evidence remains unavailable in this environment.
- Initial sandbox check could not write the existing Go cache; package checks were retried with approved cache access.

No regeneration, declared Verification commands, status changes, commits, or cross-project messages were performed. The Daemon retains Verification and settlement ownership.

## Carry-forward provenance

- Source Run: `run_20261213T010749Z_5770889e55e2cc19`
- Source commit: `ddfc8d4a231428322774bd0bceafe0a75b044d26`
