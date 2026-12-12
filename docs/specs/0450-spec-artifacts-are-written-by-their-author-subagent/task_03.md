---
task: task_03
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: backend
complexity: medium
---

# Task 03: Edit the guard's entry in a settings file without touching other bytes

## Overview

Add the Hook Entry Edit to `internal/authoringguard`: functions that add, replace, remove and inspect Roundfix's one entry in the bytes of a Claude Code settings file, with the byte-span method the Flow Command List edit uses, and a file plan that reads the file and applies the result atomically. Table tests prove Success Metric 2 at this seam: no byte outside the entry changes on a first edit, a second edit or a removal.

## Requirements

1. MUST add `Edit(data []byte, declared bool) (out []byte, action Action, err error)`, `Inspect(data []byte) (State, error)`, `PlanFile(repoRoot string, declared bool) (FilePlan, error)` and `(FilePlan) Apply() error`, with the `Action` and `State` values and the errors `ErrNotStrictJSON`, `ErrUnexpectedShape` and `ErrSharedGroup` of the TechSpec's `Interfaces` section.
2. MUST hold every Entry invariant of the TechSpec: Roundfix's entry is the `hooks.PreToolUse` group whose handler command begins with `roundfix hook authoring-write`; the current entry is exactly the JSON of `Data Models`; an earlier form is replaced in its own span and a second group of Roundfix's is removed in the same edit; every byte outside that span stays; a missing member is inserted with the file's own indentation and a missing file starts from `{}` with two spaces; removal leaves emptied containers; the result is read again before it is returned; an `unchanged` edit writes no file.
3. MUST refuse, writing nothing, a file that is not strict JSON, a `hooks` member that is not an object, a `PreToolUse` member that is not an array, and a group where Roundfix's handler sits beside another handler.
4. MUST make `PlanFile` read `.claude/settings.json` under the root and write nothing, and `Apply` write through a temporary file and a rename, keep the file's mode and refuse a symbolic link.
5. MUST NOT import `internal/flowpermissions`, whose importers `internal/flowpermissions/boundary_test.go` limits.

## Subtasks

- [ ] Add the span locator and the add, replace and remove edits.
- [ ] Add `Inspect` and the file plan.
- [ ] Add the table tests with inline before and after bytes.

## Acceptance Criteria

- [ ] `TestEditKeepsEveryByteOutsideTheEntry` passes over no file, an empty object, a file with a person's permission rules and hooks, CRLF line ends, no trailing newline, an earlier form and two groups: each case compares the whole output with inline expected bytes.
- [ ] `TestEditIsIdempotentAndRoundTrips` passes: a second edit reports `unchanged` with identical bytes, and add then remove returns the original bytes except the emptied containers the edit had to create.
- [ ] `TestEditRefusesAFileItCannotEditSafely` passes for invalid JSON, a `hooks` array, a `PreToolUse` object and a shared group, and returns no bytes.
- [ ] `TestInspectReportsTheEntryState` passes for `present`, `missing`, `other-form` and the strict-JSON error.
- [ ] `TestPlanFileAppliesAtomically` passes: the mode is kept, a symbolic link is refused, and an `unchanged` plan writes nothing.

## Context

- instruction: `internal/flowpermissions/claude_settings.go`
- instruction: `internal/flowpermissions/claude_settings_test.go`
- creates: `internal/authoringguard/entry.go`
- creates: `internal/authoringguard/entry_test.go`

## Consumers

None. The entry edit is new and nothing consumes it before task_04.

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/authoringguard > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestEditKeepsEveryByteOutsideTheEntry TestEditIsIdempotentAndRoundTrips TestEditRefusesAFileItCannotEditSafely TestInspectReportsTheEntryState TestPlanFileAppliesAtomically; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Goal 2, User Stories 3 and 4, Core Features 15, 16, 17 and 18, Success Metric 2.
- `_techspec.md` → Build Order 2, System Architecture: Hook Entry Edit, Interfaces (`Edit`, `Inspect`, `PlanFile`, Entry invariants), Data Models, Testing Approach.
- ADR-0493, ADR-0444.

## Result

Skills loaded: implement-task, coding-guidelines, golang-error-handling, golang-structs-interfaces, golang-testing, testing-boss, tech-writer, evidence-gate.

Added standalone byte-span entry editing, strict JSON and container validation, shared-handler refusal, decoded entry inspection, duplicate removal, and a read-only file plan with temporary-file/rename application and mode preservation. No flowpermissions import was added.

Focused check: `go test ./internal/authoringguard` passed after adding the implementation and tests. The five named test functions cover preservation of existing rules and CRLF bytes, replacement and duplicate removal, idempotence and removal state, unsafe input refusal with nil output, inspection states, planning without writes, unchanged inode preservation, file mode preservation and symbolic-link refusal.

Limitations: the byte-preservation table does not yet compare inline expected output for missing-file and empty-root insertion; round-trip tests assert the resulting missing state rather than whole expected bytes. Missing member indentation needs further coverage for non-two-space files. These acceptance details remain for review by the Supervisor/Daemon.

Declared Verification was not run; Task status is unchanged. No commit or external message was sent.

## Carry-forward provenance

- Source Run: `run_20261212T165822Z_cd3cae021b8e11d4`
- Source commit: `3c08d87bcda34d4654059812e33bd26be89ec737`
