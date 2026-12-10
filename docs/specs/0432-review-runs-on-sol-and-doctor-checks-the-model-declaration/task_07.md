---
task: task_07
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
status: completed
type: backend
complexity: medium
---

# Task 07: Surface Transcript 2 proves the differing field and the large window

## Overview

Adds the test of the TechSpec's Surface Transcript 2: `roundfix doctor` in a
new Git repository whose Project Config differs from the Recommended Authoring
Declaration in one field and whose user Claude settings hold an auto-compact
window above the recommendation. It proves, end to end, the `authoring-models`
line of task_02 and the `claude-auto-compact` line of task_03 together. Split
from task_03 on 2026-12-09 after a Run in which task_03 handed back without
this test.

## Requirements

1. MUST test Surface Transcript 2 of the TechSpec, every line and the exit
   code, in `TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow`,
   with the home directory, `CLAUDE_HOME` and the repository set up as the
   transcript states.
2. MUST assert that the home directory, the Claude settings file and the
   repository keep every byte after the command (invariant 7).
3. MUST NOT change the Doctor output or what the checks of task_02 and
   task_03 report; when the transcript disagrees with the output, the case
   stops with `Decision needed` naming the line.
4. MUST leave the whole `./internal/cli` package passing.
5. MUST keep `internal/cli` within its Sequential Test ceiling of 10 in
   `internal/testfixture/parallel_tests_test.go`, which the ceiling map
   keeps unchanged: the Claude settings lookup of
   `internal/cli/claude_auto_compact.go` takes the Claude home and the user
   home from a value the caller passes, which the Doctor fills from the
   environment as today, so `TestClaudeAutoCompactSettingsStates` and the
   transcript test run with `t.Parallel()` and set no environment variable
   with `t.Setenv`. The merge of the default branch into the Item Branch
   left the package at 11 Sequential Tests, and the repository Verification
   refused task_07 at settlement twice.

## Subtasks

- [ ] Fixture repository, Project Config and Claude settings of Surface Transcript 2.
- [ ] The transcript test, every line and the exit code.
- [ ] Byte preservation of the home, the settings and the repository.
- [ ] The Claude settings lookup takes its homes from the caller; `TestClaudeAutoCompactSettingsStates` and the transcript test run in parallel.

## Acceptance Criteria

- [ ] `TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow` passes and compares every line of Surface Transcript 2 and the exit code.
- [ ] The whole `./internal/cli` package passes.
- [ ] `internal/cli` has at most 10 Sequential Tests, and the ceiling map is unchanged.

## Context

- creates: `internal/cli/doctor_transcript_test.go`
- interface: `internal/cli/doctor.go`

## Consumers

- The `roundfix doctor` output, whose lines Doctor tests compare — consumers: `./internal/cli`

## Verification

- `out="$(go test -count=1 -v ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow " || exit 1; out="$(go test -count=1 -tags docscontract -v -run '^TestEveryTestInAParallelTestPackageRunsInParallel$' ./internal/testfixture 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestEveryTestInAParallelTestPackageRunsInParallel "` — expected: exit 0; the transcript test passes and `internal/cli` stays within its Sequential Test ceiling.

## References

- `_prd.md` → Goals 3 and 4, Success Metrics 2 and 3.
- `_techspec.md` → Build Order 3, Surface Transcript 2, Interfaces (invariant 7).

## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-testing, testing-boss, evidence-gate, tech-writer.

- Added `TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow` with a new workspace, the recommended declaration changed only at PRD reasoning effort, installed project skills, and the stated Claude settings. It asserts the two adjacent transcript warning lines (the authored `<problems>` placeholder remains variable), empty stderr and exit 1. Home and repository snapshots and a separate settings-byte comparison prove preservation after Doctor.
- Moved Claude-home lookup to Doctor's caller-supplied command environment; the settings reader receives that home explicitly and retains the loaded user-home fallback. `TestClaudeAutoCompactSettingsStates` now uses `t.Parallel()` with no `t.Setenv`, removing one sequential test. The ceiling map is unchanged; its declared contract check remains for the Daemon.
- Focused check: `go test ./internal/cli -run '^TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow$' -count=1` returned exit 0 (`150.063s`).
- Whole changed test unit after the final implementation edit: `go test ./internal/cli` returned exit 0 (`431.498s`).
- No declared Verification command ran. Task status and Task Graph were left unchanged. The task file already had a status-only working-tree change when this turn started; it was preserved.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/cli/claude_auto_compact.go`
- `internal/cli/claude_auto_compact_test.go`

## Carry-forward provenance

- Source Run: `run_20261210T004235Z_881daf0dd71840ee`
- Source commit: `a973b4427d6407759d266dbb07bf892a59bc0c63`
