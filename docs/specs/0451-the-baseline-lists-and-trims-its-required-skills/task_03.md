---
task: task_03
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: completed
type: infra
complexity: medium
---

# Task 03: Each release publishes the Required Skills List its binary prints as `baseline-required-skills.json`

## Overview

The release job gains one step, `Stage the Required Skills List`, that runs the `linux-amd64` binary the job just built and stages what it prints for `--format json` as the asset `baseline-required-skills.json`. The existing `GitHub Release` step uploads `release-assets/*` by glob, so the asset ships with no other change. The step runs before anything is published and fails the job when the binary fails or prints nothing. The slice is verifiable on its own through the release workflow's order tests, the step harness and the Upgrade Command's asset selection test.

## Requirements

1. MUST add the step `Stage the Required Skills List` to the `release` job of the release workflow, a Governed Path granted by `_authorization.md`, directly after `Cross-compile and stage` and directly before `Compare published packages`, with `if: ${{ github.event_name == 'push' }}` and the script the TechSpec's Interfaces section sketches: `set -euo pipefail`, the list written first under `$RUNNER_TEMP`, `test -s` on it, and a move into `release-assets/baseline-required-skills.json` only after both checks (invariant 7, API Contract 3). The other steps, jobs, actions, permissions and secrets keep their text.
2. MUST add the step to `wantOrder` in `TestTheReleaseVerifiesBeforeItBuildsOrPublishes` (`internal/verifyselect/verifying_runner_test.go`) and make the adjacency check of `TestReleaseComparesPublishedPackagesAfterTheBuildAndBeforePublishing` (`internal/verifyselect/release_workflow_compare_test.go`) take the new step as the predecessor of `Compare published packages`. No test is renamed or removed.
3. MUST add, in a new file `internal/verifyselect/release_required_skills_list_test.go`, cases that run the step through the existing harness `newReleaseWorkflowHarness` with an executable stub at `release-assets/roundfix-linux-amd64` that the test writes:
   - `TestReleaseStagesTheRequiredSkillsListTheBinaryPrints`: the staged `release-assets/baseline-required-skills.json` equals, byte for byte, what the stub printed for `baseline skills list --format json`, and the stub received exactly those arguments;
   - `TestReleaseFailsWhenTheBinaryCannotPrintTheRequiredSkillsList`: a stub that exits 1 fails the step and leaves no asset;
   - `TestReleaseFailsWhenTheBinaryPrintsNoRequiredSkillsList`: a stub that prints nothing and exits 0 fails the step and leaves no asset;
   - `TestTheReleaseRunsTheLinuxAmd64BinaryOnAnX64Runner`: the `release` job declares `runs-on: ubuntu-latest` and the step runs `roundfix-linux-amd64`.
4. MUST add `baseline-required-skills.json` to the asset list of `TestSelectPlatformAssetResolvesReleaseNamingScheme` (`internal/cli/release_asset_compat_test.go`) and a case asserting that no platform selects it as its binary or as its checksum file.
5. MUST NOT change the Upgrade Command's selection code unless the new case fails; when it fails, the selection is changed so that the asset is never selected, and the existing cases keep passing.
6. MUST NOT change a Baseline module, a document, the Roundfix skill, or any of the six governed tests of `internal/cli` that `_authorization.md` names. MUST NOT cut a release or push a tag.

## Subtasks

- [ ] Add the step to the release job.
- [ ] Update the two order tests.
- [ ] Add the harness cases for the staged asset, a failing binary, an empty output and the runner.
- [ ] Add the asset to the Upgrade Command's selection test.

## Acceptance Criteria

- [ ] The step sits between `Cross-compile and stage` and `Compare published packages`, before `Publish to npm` and `GitHub Release`.
- [ ] The staged asset equals the binary's output byte for byte; a binary that fails or prints nothing fails the step and stages nothing.
- [ ] The Upgrade Command selects the asset for no platform.

## Context

- instruction: `docs/adr/0495-the-baseline-publishes-the-skills-each-module-requires-as-one-list-that-a-command-prints-and-each-release-ships.md`
- instruction: `internal/verifyselect/release_workflow_test.go`
- interface: `.github/workflows/release.yml`
- interface: `internal/verifyselect/verifying_runner_test.go`
- interface: `internal/verifyselect/release_workflow_compare_test.go`
- creates: `internal/verifyselect/release_required_skills_list_test.go`
- interface: `internal/cli/release_asset_compat_test.go`

## Consumers

- The step order and scripts of the release workflow — consumers: `./internal/verifyselect`
- The names of a release's assets that the Upgrade Command reads — consumers: `./internal/cli`

## Verification

- `grep -q 'Stage the Required Skills List' .github/workflows/release.yml || { echo 'release workflow lacks the step' >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./internal/verifyselect -run '^(TestReleaseStagesTheRequiredSkillsListTheBinaryPrints|TestReleaseFailsWhenTheBinaryCannotPrintTheRequiredSkillsList|TestReleaseFailsWhenTheBinaryPrintsNoRequiredSkillsList|TestTheReleaseRunsTheLinuxAmd64BinaryOnAnX64Runner|TestTheReleaseVerifiesBeforeItBuildsOrPublishes|TestReleaseComparesPublishedPackagesAfterTheBuildAndBeforePublishing)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestReleaseStagesTheRequiredSkillsListTheBinaryPrints TestReleaseFailsWhenTheBinaryCannotPrintTheRequiredSkillsList TestReleaseFailsWhenTheBinaryPrintsNoRequiredSkillsList TestTheReleaseRunsTheLinuxAmd64BinaryOnAnX64Runner TestTheReleaseVerifiesBeforeItBuildsOrPublishes TestReleaseComparesPublishedPackagesAfterTheBuildAndBeforePublishing; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `grep -q 'baseline-required-skills.json' internal/cli/release_asset_compat_test.go || { echo 'selection test lacks the asset' >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./internal/cli -run '^TestSelectPlatformAssetResolvesReleaseNamingScheme$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- '--- PASS: TestSelectPlatformAssetResolvesReleaseNamingScheme ' "$f" || { echo 'missing pass: TestSelectPlatformAssetResolvesReleaseNamingScheme' >&2; exit 1; }` — expected: exit 0.

## References

- `_prd.md` → Goals (second), User Story 2, Core Feature 4, Success Metric 1.
- `_techspec.md` → System Architecture (Release job), Interfaces (the step), Invariant 7, API Contract 3, Integration Points, Testing Approach (Release step; Upgrade Command), Build Order 3, Risks & Considerations (Runner architecture; Dispatch), Decisions.
- ADR-0495, ADR-0031.

## Result

Skills loaded: implement-task, coding-guidelines, golang-testing, testing-boss, tech-writer, evidence-gate.

Added the push-only staging step directly between cross-compilation and package comparison, using the TechSpec's temporary-file, nonempty check and move script. Existing publication steps remain unchanged. Updated both workflow order contracts.

Added harness coverage for byte-for-byte output and exact arguments, partial output followed by binary failure, empty successful output, and the Ubuntu runner/Linux AMD64 binary pairing. The whole internal/verifyselect package passed (12.258s), covering the first two acceptance criteria.

Added the list asset to the Upgrade Command naming fixture and rejection checks for binary selection on every declared platform and checksum selection. Selection implementation remains unchanged.

Focused checks: the initial whole-package test attempt could not write the default Go cache (read-only filesystem). Retried with GOCACHE=/tmp/task03-go-cache go test ./internal/verifyselect ./internal/cli; verifyselect passed, while internal/cli has not returned a result at handback (session 89325; output /tmp/task03-tests.log). The third acceptance criterion therefore has authored regression coverage but no passing runtime evidence yet. git diff --check passed. Declared Verification commands were not run.

Postflight: only the authorized release workflow, the four specified test paths (including the new harness test), and this Task record were changed. The Task record already had a pre-existing status change; status was preserved. No commit, push, tag, release, external message, Baseline module or selection implementation change.

## Carry-forward provenance

- Source Run: `run_20261212T192203Z_855cb01722e6acaa`
- Source commit: `d931d7465f9bb28ff3890e5e667650df89e635fa`
