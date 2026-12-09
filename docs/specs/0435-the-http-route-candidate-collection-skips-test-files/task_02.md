---
task: task_02
spec: 0435-the-http-route-candidate-collection-skips-test-files
status: completed
type: backend
complexity: medium
---

# Task 02: Give the bound refusal's Next action in baseline update and plan, and pin release plan

## Overview

`roundfix baseline update` and `roundfix baseline plan` print the Next action the bound refusal carries in place of their fixed text, and `roundfix release plan` shows the refusal, with its five files, in its Baseline check. The slice is the TechSpec's Build Order step 3. It is verifiable on its own through command tests over one generated repository whose route sources exceed the byte bound.

## Requirements

1. MUST add `baselineBoundNextAction` of the TechSpec's Interfaces: it returns the Next action of a bound refusal that errors.As finds in the error, and the fallback for any other error.
2. MUST make the failure writer of `roundfix baseline update` for a `BuildPlan` error and the failure writer of `roundfix baseline plan` take their Next action through it. Any other error keeps today's fixed Next action, in text and in JSON (API Contracts 1 and 2).
3. MUST keep, for `roundfix baseline update`, category `invalid`, no file change and the preflight exit code, and, for `roundfix baseline plan`, category `preflight` in its JSON result; standard error of each carries the command's failure prefix followed by the wrapped refusal (API Contracts 1 and 2).
4. MUST NOT change the code of the release plan Baseline check: its detail is the error text and its Next action stays the release runbook action (API Contract 3).
5. MUST add command tests in a new test file of the `internal/cli` package, beside the existing tests of the three commands and following their helpers, over one generated repository above the byte bound shared by the three commands: `TestBaselineUpdateGivesTheHTTPCandidateBoundNextAction` (text and JSON, category, no file change, exit code), `TestBaselinePlanJSONGivesTheHTTPCandidateBoundNextAction`, `TestReleasePlanBaselineCheckNamesTheHTTPCandidateBoundFiles` (the `baseline:` line holds the refusal with the five files and the runbook action) and `TestBaselineUpdateKeepsTheFixedNextActionForAnotherPlanError`. The generated files stay under the one-file bound and are never committed (Success Metric 4). Each of the four tests calls `t.Parallel()` as its first statement, because `internal/cli` is a parallel test package and `TestEveryTestInAParallelTestPackageRunsInParallel` refuses a test without it; the generated repository lives in the test's own temporary directory, so no test changes process state.
6. MUST describe, in the user guide's baseline page beside its other refusals, the bound refusal of `roundfix baseline update` and `roundfix baseline plan`: its prefix `collect bounded HTTP route candidates`, that it names the exceeded bound, the measured files and bytes and the five largest sources, that test directories (`tests`, `test`, `__tests__`, `e2e`) and test files (`*.test.*`, `*.spec.*`) under the backend package count toward no bound, that the bounds of 256 files and 2,097,152 bytes cannot be raised, and its Next action.
7. MUST re-record the Behavior Surface record, which the page change moves, with the `-record-skill-coverage` step of `TestTheSkillCoverageMapIsCurrent`, `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, never editing `docs/references/behavior-surfaces.json` by hand, and record the Coverage Review of each `command baseline` surface in the Skill Coverage Map with the reason the PRD's `## Skills` section gives.
8. MUST NOT remove or rename a test function that exists at the Delivery Base.

## Subtasks

- [ ] Add the Next action helper and use it in the two failure writers.
- [ ] Build the shared generated repository above the byte bound for the command tests.
- [ ] Add the four command tests.
- [ ] Describe the bound refusal in the user guide's baseline page.
- [ ] Re-record the Behavior Surface record and the Coverage Review.

## Acceptance Criteria

- [ ] On a repository whose route sources exceed 2,097,152 bytes, `roundfix baseline update` fails with category `invalid`, no file change and the preflight exit code, and its Next action, in text and in JSON, is the refusal's Next action, which names the backend package and the skipped test paths (Success Metric 4, API Contract 1).
- [ ] On the same repository, the JSON result of `roundfix baseline plan` keeps category `preflight` and carries the same Next action (API Contract 2).
- [ ] On the same repository, the `baseline:` line of `roundfix release plan` holds the refusal with the five largest files and keeps the runbook Next action (API Contract 3).
- [ ] Another `BuildPlan` error keeps the fixed Next action of `roundfix baseline update`.
- [ ] The user guide's baseline page describes the bound refusal and its Next action; the skill coverage test passes.

## Context

- interface: `docs/user-guide/commands/baseline.md`
- interface: `docs/references/behavior-surfaces.json`
- instruction: `internal/cli/releaseplan_checks.go`
- instruction: `internal/cli/releaseplan_checks_test.go`
- instruction: `internal/cli/baseline_update_test.go`
- instruction: `internal/cli/baseline_plan_test.go`
- interface: `internal/cli/baseline_update.go`
- interface: `internal/cli/baseline_profile.go`
- creates: `internal/cli/baseline_http_candidate_bound_test.go`
- interface: `docs/references/skill-coverage.json`
- instruction: `internal/baseline/profile_alignment.go`

## Consumers

- The Next action of `roundfix baseline update` and `roundfix baseline plan` results, and the `baseline:` line of `roundfix release plan` — consumers: `./internal/cli`

## Verification

- `out="$(go test -count=1 -v -run '^(TestBaselineUpdateGivesTheHTTPCandidateBoundNextAction|TestBaselinePlanJSONGivesTheHTTPCandidateBoundNextAction|TestReleasePlanBaselineCheckNamesTheHTTPCandidateBoundFiles|TestBaselineUpdateKeepsTheFixedNextActionForAnotherPlanError)$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestBaselineUpdateGivesTheHTTPCandidateBoundNextAction TestBaselinePlanJSONGivesTheHTTPCandidateBoundNextAction TestReleasePlanBaselineCheckNamesTheHTTPCandidateBoundFiles TestBaselineUpdateKeepsTheFixedNextActionForAnotherPlanError; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0, each of the four tests passes.
- `tr -s '[:space:]' ' ' < docs/user-guide/commands/baseline.md | grep -qF -- "collect bounded HTTP route candidates" || { printf 'missing phrase in %s: %s\n' docs/user-guide/commands/baseline.md "collect bounded HTTP route candidates" >&2; exit 1; }` — expected: exit 0.

## References

- `_prd.md` → Goal 2, Core Feature 3, Success Metric 4, Skills.
- `_techspec.md` → System Architecture (Update and plan failure writers, Release plan Baseline check); Interfaces (`baselineBoundNextAction`, the Next action); API Contracts 1, 2 and 3; Surface Transcripts; Testing Approach (command tests); Build Order 3.
- ADR-0466.

## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-error-handling, golang-testing, testing-boss, tech-writer, evidence-gate, agentic-cli-design, no-workarounds, systematic-debugging.

Implemented `baselineBoundNextAction` using `errors.As` and applied it to the update BuildPlan failure writer and plan failure JSON. Existing categories, exit handling and fallback actions remain in place. Release check production code is unchanged.

Acceptance evidence:
- Update: the new parallel command test exercises text and JSON, invalid category, preflight exit, the wrapped diagnostic and skipped-path Next action, and compares repository trees before and after.
- Plan: the new parallel command test exercises the explicit TypeScript profile and decisions and checks preflight category and the bound Next action in JSON.
- Release: the new parallel command test checks the baseline line for the refusal, all five largest source names and the unchanged release runbook action.
- Other plan errors: the focused failure-writer test checks the exact prior fallback action and preflight exit.
- Documentation: the baseline guide describes the prefix, measures, largest files, fixed bounds, skipped paths and corrective action. All command baseline coverage reviews record the PRD rationale. Behavior Surface records were generated, not edited by hand.

Focused check: `go test ./internal/cli -run 'TestBaseline(UpdateGives|PlanJSONGives|UpdateKeeps)|TestReleasePlanBaselineCheckNames' -count=1` exited 0. The initial run exposed fixture profile selection and clean-worktree requirements; the corrected fixture explicitly selects the profile and excludes only its generated sources locally. Each test owns its temporary repository; generated large sources are never committed.

Required record step: `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` exited 0 and refreshed the Behavior Surface record. `git diff --check` exited 0. Declared Verification and repository Verification remain with the Daemon. No status change, commit, push or cross-project message was made.

## Carry-forward provenance

- Source Run: `run_20261209T003752Z_d8d2105fec87f2ff`
- Source commit: `db4fdc0785ab4b8fb9677f078429d794ddcdb624`
