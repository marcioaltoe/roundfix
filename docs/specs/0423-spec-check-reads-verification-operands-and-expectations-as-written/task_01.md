---
task: task_01
spec: 0423-spec-check-reads-verification-operands-and-expectations-as-written
status: completed
type: backend
complexity: medium
---

# Task 01: A long operand is not a path, and only a first-column bullet carries a Verification command

## Overview

This Task delivers `_techspec.md` → Build Order 1. It answers the finding of 2026-11-19, [an operand longer than 255 bytes aborts spec check](references/2026-11-19-spec-check-aborts-on-a-verification-operand-longer-than-255-bytes.md), and the finding of 2026-11-24, [a code span in an expectation sub-bullet becomes a command](references/2026-11-24-the-verification-extractor-reads-code-spans-in-an-expected-sub-bullet-as-a-command.md), reported by quaestor. It is shaped by Delegated Decision of 2026-12-01: How is an expectation sub-bullet kept from becoming a command?; and Delegated Decision of 2026-12-01: Where is an operand too long to be a file name treated as not a path?

## Requirements

1. MUST make `repositoryFileExact` in `internal/spec/collision.go` return no path, not found and no error when resolving or stating the candidate fails with `syscall.ENAMETOOLONG`, exactly as it does for `os.ErrNotExist`. Every other error keeps its current return.
2. MUST make `parseVerificationCommands` in `internal/spec/task.go` take a command only from a line that begins with `- ` at its first character, before any trimming. Section and heading handling, and `parseNegativeControlDeclarations`, keep their current behavior.
3. MUST add `internal/spec/verification_reading_test.go`, whose tests each begin with `t.Parallel()`:
   - `TestVerificationCommandsComeOnlyFromFirstColumnBullets`: the expectation shape of `references/sources.md` section 2 yields only its command bullet's command; a first-column bullet without a code span is skipped; two first-column command bullets yield both, in order.
   - `TestALongVerificationOperandIsNotAPath`: `TaskVerificationFiles` over a temporary repository, for a Task whose command greps a 256-byte phrase of the letter a, returns no path and no error.
4. MUST add `TestSpecCheckReportsFindingsForALongVerificationOperand` to a new file `internal/speccheck/verification_operand_test.go`, beginning with `t.Parallel()`: `speccheck.Check` over a temporary Spec whose Task carries that 256-byte operand returns a result and no error.
5. MUST keep every existing test of `internal/spec`, `internal/speccheck`, `internal/daemon` and `internal/cli` passing with its assertions unchanged, and every active Spec free of errors.
6. MUST NOT change any guide, skill, glossary entry or ADR.

## Subtasks

- [ ] Treat a too-long name like a missing file in the path reader.
- [ ] Read commands only from first-column bullets.
- [ ] Add the three tests.

## Acceptance Criteria

- [ ] A 256-byte operand no longer aborts `spec check`, and `TaskVerificationFiles` returns no path for it.
- [ ] An indented expectation sub-bullet carries no command, and first-column command bullets still do.
- [ ] Every existing reader of Verification keeps its tested behavior.

## Context

- instruction: `internal/spec/task_test.go`
- instruction: `internal/spec/collision_test.go`
- interface: `internal/spec/collision.go`
- interface: `internal/spec/task.go`
- creates: `internal/spec/verification_reading_test.go`
- creates: `internal/speccheck/verification_operand_test.go`

## Consumers

- the Verification extractor and the path reader of `internal/spec` — consumers: `./internal/spec`, `./internal/speccheck`, `./internal/daemon`, `./internal/cli`

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^(TestVerificationCommandsComeOnlyFromFirstColumnBullets|TestALongVerificationOperandIsNotAPath)$' ./internal/spec 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for name in TestVerificationCommandsComeOnlyFromFirstColumnBullets TestALongVerificationOperandIsNotAPath; do printf '%s\n' "$out" | grep -q -- "--- PASS: $name" || { printf 'missing PASS: %s\n' "$name" >&2; exit 1; }; done` — expected: exit 0, and both tests pass by name.
- `out="$(go test -count=1 -timeout 20m -v -run '^TestSpecCheckReportsFindingsForALongVerificationOperand$' ./internal/speccheck 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- '--- PASS: TestSpecCheckReportsFindingsForALongVerificationOperand'` — expected: exit 0, and the test passes by name.
- `grep -q 'ENAMETOOLONG' internal/spec/collision.go && go test -count=1 -timeout 20m ./internal/spec ./internal/speccheck ./internal/daemon ./internal/cli && GOOS=windows go build -buildvcs=false ./internal/spec` — expected: exit 0, the path reader names the error, every package that reads Verification passes, and the package builds for Windows.

## References

- `_prd.md` → Goals; Core Feature 1; Core Feature 2; Success Metric 1; Success Metric 2; Success Metric 3; Success Metric 4; Non-Goals / Out of Scope; Decisions
- `_techspec.md` → System Architecture; Coverage Map; Testing Approach; Build Order 1; Decisions
- `_authorization.md` → Limits
- [`references/sources.md`](references/sources.md), section 2 (reported by quaestor, 2026-11-20)
- ADR-0148, ADR-0226


## Result

Skills loaded: implement-task, coding-guidelines, golang-error-handling, golang-testing, testing-boss, no-workarounds, systematic-debugging, evidence-gate, tech-writer.

Implemented the two shared-reader changes and the three requested parallel regression tests. The only pre-existing changed path was this Task file, with its Daemon-owned `in_progress` status; its existing content and checkboxes are preserved.

- Acceptance criterion 1: `repositoryFileExact` now matches `syscall.ENAMETOOLONG` alongside `os.ErrNotExist` after both symlink resolution and stat, returning no path, not found and no error. Other error branches are unchanged. `TestALongVerificationOperandIsNotAPath` exercises a quoted 256-byte grep operand through `TaskVerificationFiles`; `TestSpecCheckReportsFindingsForALongVerificationOperand` exercises the same operand through `speccheck.Check` on a temporary Spec and asserts the returned slug and nonempty findings.
- Acceptance criterion 2: command eligibility now checks the original line's first-column `- ` prefix. The regression table embeds the reported Quaestor expectation shape, checks a bullet without a code span, and checks two commands in order. Heading and section handling are unchanged.
- Acceptance criterion 3: existing tests and their assertions were not modified. Focused compatibility checks passed for existing-file operands, collision discovery, independent Verification declarations, and negative-control parsing. `parseNegativeControlDeclarations` is unchanged. Broader compatibility and active-Spec validation remain for the Daemon and QA gate; no broad pass is claimed here.

Focused checks:

- Before the reader changes, `go test -count=1 -run 'Test(VerificationCommandsComeOnly|ALongVerificationOperand|SpecCheckReportsFindingsForALong)' ./internal/spec ./internal/speccheck` exited 1: the expectation yielded both `<command>` and `chave`, and both long-operand tests returned `file name too long`.
- After the reader changes, `go test -count=1 -run 'Test(VerificationCommandsComeOnly|ALongVerificationOperand|SpecCheckReportsFindingsForALong|TaskVerificationFilesReadsExistingOperands|CollisionsFindsTheMeasuredShape|ReloadTaskDerivesOnlyQAVerification)' ./internal/spec ./internal/speccheck` exited 0 for both packages.
- `go test -count=1 -v -run 'Test(TaskParsesIndependentVerification|NegativeControlSectionParsesInOrder|NegativeControlAbsentSectionParsesEmpty|NegativeControlParsingPreservesVerificationCommands|TaskVerificationFilesReadsExistingOperands|CollisionsFindsTheMeasuredShape)$' ./internal/spec` exited 0, with every selected test passing by name.
- Ran `gofmt` on the four changed Go files. Reviewed the reader diff: two error predicates, the syscall import, and one bullet predicate changed.

Declared Verification commands and repository gates were not run. No guide, skill, glossary, ADR, Task Graph manifest, or other Task file was changed. No commit, push, or pull request was made. No follow-up implementation was identified in this slice.
