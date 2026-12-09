---
task: task_07
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
status: pending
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
3. MUST NOT change the Doctor output, the checks of task_02 and task_03 or
   their tests; when the transcript disagrees with the output, the case stops
   with `Decision needed` naming the line.
4. MUST leave the whole `./internal/cli` package passing.

## Subtasks

- [ ] Fixture repository, Project Config and Claude settings of Surface Transcript 2.
- [ ] The transcript test, every line and the exit code.
- [ ] Byte preservation of the home, the settings and the repository.

## Acceptance Criteria

- [ ] `TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow` passes and compares every line of Surface Transcript 2 and the exit code.
- [ ] The whole `./internal/cli` package passes.

## Context

- creates: `internal/cli/doctor_transcript_test.go`
- interface: `internal/cli/doctor.go`

## Consumers

- The `roundfix doctor` output, whose lines Doctor tests compare — consumers: `./internal/cli`

## Verification

- `out="$(go test -count=1 -v -run '^TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow "` — expected: exit 0.
- `go test -count=1 ./internal/cli` — expected: exit 0.

## References

- `_prd.md` → Goals 3 and 4, Success Metrics 2 and 3.
- `_techspec.md` → Build Order 3, Surface Transcript 2, Interfaces (invariant 7).
