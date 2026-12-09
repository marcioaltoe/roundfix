---
task: task_02
spec: 0441-a-paused-item-loses-no-settled-task
status: pending
type: backend
complexity: high
---

# Task 02: roundfix deliver stop keeps the settled Tasks, and status names the Task an item resumes at

## Overview

`roundfix deliver stop` stays immediate and parks nothing, but after the owner's process tree has ended, and also when no owner was running, it carries the settled Tasks of each item at `running` onto the Item Branch and says at which Task the next owner start resumes it. `roundfix deliver status` names that Task for a held item and for a running item of a queue nobody advances. The Roundfix skill's `deliver` reference and the user guide say so. It is verifiable alone through the command's transcript tests and the built binary.

## Requirements

1. MUST implement API Contract 5 of the TechSpec without its Hold Request line, which task_04 adds: after the owner's process tree has ended and its record is released, and after `Delivery Queue owner is not running.`, the command calls the engine's `KeepSettledTasks` from task_01 for each item at `running`, in queue order, writes no item stage (invariants 6 and 7), and prints for it the line of Surface Transcript 4; with no Task left, the same line with `takes it to the pre-PR review` in place of `resumes it at <task>`; on a refusal or an error, `Interrupted <slug> at running; its settled Tasks were not carried: <reason>. The next owner start tries again and parks the item if the carry is refused.` An item at another stage keeps the line of Spec 0438, and the exit code is `0` whenever the stop itself succeeded.
2. MUST implement the `Resume:` line of API Contract 9: after the `Park:` lines, one line for each item parked in the `held` Park Class and for each item at `running` when no owner is proven running, `Resume: <slug> at <task>`, `Resume: <slug> no Task remains` or `Resume: <slug> unknown: <reason>`, where `<task>` is the first Task, in Task Graph order, not completed in the graph committed on the Item Branch, read as `defaultLoadCommittedSpecGraph` reads a revision.
3. MUST assert Surface Transcripts 4 and 7 whole, every line of standard output and standard error in order and the exit code, with only the transcript's declared variations, in `TestDeliverStop0441SurfaceTranscript4` and `TestDeliverStatus0441SurfaceTranscript7`. Surface Transcript 4 restates Surface Transcript 5 of Spec 0438: remove `TestDeliverStop0438SurfaceTranscript5` from `internal/cli/deliver_park_test.go` as a declared break, and move any assertion of `TestDeliverCommandStopsAndResumesPersistedQueue` on the whole output of a stop to API Contract 5.
4. MUST add, in the new test file the Context declares, `TestDeliverStopSaysNoTaskRemains`, `TestDeliverStopReportsACarryItCouldNotMake`, `TestDeliverStopCarriesWhenNoOwnerRuns`, `TestDeliverStopCarryRepeatsWithoutHarm`, which runs a second carry over the result of the first, and `TestDeliverStatusNamesTheResumeTaskOfARunningItemWithoutAnOwner`, using `runCLI`, `fakeDeliveryOwnerProcesses`, `openDeliveryQueueForCLI`, `seedDeliveryItemStage` and `createDeliveryRetryRun`.
5. MUST add the built-binary tests `TestBuiltBinaryDeliverStopKeepsTheSettledTask` (Success Metric 8) and `TestBuiltBinaryResumeAfterStopStartsAtTheNamedTask` (Success Metric 9) with `testfixture.ProductBinary` and the fake `acpx` of `internal/cli/implement_test.go`. Before changing the production code, run the first against the Delivery Base as a characterization and record in the Task's Result that the Item Branch lacked the settled Task there.
6. MUST describe in the canonical `deliver` reference under `.agents/skills/roundfix/references/` and in `docs/user-guide/commands/deliver.md`: that `roundfix deliver stop` keeps the settled Tasks of each item at `running` on its Item Branch and names the resume Task, its three line forms, that the owner carries before it starts a Run so `roundfix deliver resume` goes on at the first Task that is not settled, the Interrupted Run, the `Resume:` line, and that a returned Task is carried with its Return Commit, stays work to attempt and is the Task its item resumes at (ADR-0483).
7. MUST raise the two version keys of `.agents/skills/roundfix/SKILL.md` to the next patch version above the one at this Task's base, run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, and keep the bytes each writes.
8. MUST NOT change a Governed Path other than these paths of the Spec's `_authorization.md`: `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md`. That list bounds the Governed Paths and no other path; this Task also changes the ordinary paths its Context declares.
9. MUST NOT make `roundfix deliver stop` park an item or wait for a Task boundary.
10. MUST add `TestDeliverStopNamesAReturnedTaskAsTheResumeTask` to the new test file of Requirement 4: an item at `running` whose Run has no live owner and holds, for its last settled Task, a Return Commit seeded as the tests task_01 added to `internal/cli/deliver_interrupted_run_test.go` seed one (ADR-0483). After `roundfix deliver stop` the Item Branch records that Task `failed` with its settlement commit and its Return Commit, the stop line names that Task after `resumes it at`, and `roundfix deliver status` prints `Resume: <slug> at` that Task (API Contracts 1, 5 and 9, Success Metric 13).

## Subtasks

- [ ] Write the transcript, command and built-binary tests; record the Delivery Base characterization; see them fail.
- [ ] Carry after the stop and print the three line forms.
- [ ] Add the `Resume:` lines to the status view.
- [ ] Document the stop, the resume and the `Resume:` line; raise the version; sync and record.

## Acceptance Criteria

- [ ] For every item at `running` of a stopped queue, `roundfix deliver stop` leaves its stage at `running`, carries its settled Tasks onto the Item Branch and prints the line that names the resume Task, no Task left or the refusal; the stop exits `0`.
- [ ] A second carry over the first changes nothing.
- [ ] A stop of a queue whose Run returned a Task keeps that Task as work to attempt: the stop line and the `Resume:` line name it.
- [ ] `roundfix deliver status` prints `Resume:` for each held item and each running item of a queue nobody advances.
- [ ] Through the built binary, the stop keeps the first Task on the Item Branch with the provenance of Task Carry-Forward, and `roundfix deliver resume` starts an Agent turn only from the named Task.
- [ ] The reference, its mirror and the guide describe the stop and the resume; the version record and the Behavior Surface record are current.

## Context

Builds on Spec 0438, which merges first: the `Interrupted` stop lines and the usage of `roundfix deliver` in `internal/cli/deliver.go`, `BlockerHeld`, `ParkClassHeld`, and `TestDeliverStop0438SurfaceTranscript5` in `internal/cli/deliver_park_test.go`.

- instruction: `docs/adr/0477-the-delivery-queue-carries-the-settled-tasks-of-an-interrupted-run-at-a-stop-at-a-hold-and-before-a-run.md`
- instruction: `docs/adr/0395-a-queue-item-stops-only-for-its-own-work.md`
- instruction: `docs/adr/0483-a-returned-task-is-recorded-by-a-return-commit-that-task-carry-forward-carries.md`
- instruction: `docs/agents/cli.md`
- instruction: `internal/cli/implement.go`
- instruction: `internal/cli/implement_test.go`
- instruction: `internal/cli/deliver_retry_runs_test.go`
- interface: `internal/cli/deliver.go`
- interface: `internal/cli/deliver_test.go`
- interface: `internal/cli/deliver_park_test.go`
- creates: `internal/cli/deliver_stop_keeps_tasks_test.go`
- creates: `internal/cli/deliver_stop_keeps_tasks_binary_unix_test.go`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The output of `roundfix deliver stop` and `roundfix deliver status` — consumers: `./internal/cli`
- The Roundfix skill text, its version record and the Behavior Surface record — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestDeliverStop0441SurfaceTranscript4 TestDeliverStatus0441SurfaceTranscript7 TestDeliverStopSaysNoTaskRemains TestDeliverStopReportsACarryItCouldNotMake TestDeliverStopCarriesWhenNoOwnerRuns TestDeliverStopCarryRepeatsWithoutHarm TestDeliverStatusNamesTheResumeTaskOfARunningItemWithoutAnOwner TestDeliverStopNamesAReturnedTaskAsTheResumeTask TestBuiltBinaryDeliverStopKeepsTheSettledTask TestBuiltBinaryResumeAfterStopStartsAtTheNamedTask; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `cmp .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md || exit 1; cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md || exit 1; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'its settled Tasks are kept' || exit 1; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'its settled Tasks are kept' || exit 1; grep -qF -- 'Resume:' .agents/skills/roundfix/references/deliver.md || exit 1; grep -qF -- 'Resume:' docs/user-guide/commands/deliver.md || exit 1; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'Interrupted Run' || exit 1; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'Interrupted Run' || exit 1; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- 'Return Commit' || exit 1; tr -s '[:space:]' ' ' < docs/user-guide/commands/deliver.md | grep -qF -- 'Return Commit' || exit 1; go test -count=1 ./skills && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Goals (first and fifth), User Stories 4, 5 and 6, Core Features 9, 10 and 11, Success Metrics 8, 9 and 13.
- `_techspec.md` → API Contracts 1, 5 and 9, Surface Transcripts 4 and 7, invariants 6 and 7, Testing Approach (declared breaks), Build Order 2.
- ADR-0477, ADR-0472, ADR-0395, ADR-0483.
