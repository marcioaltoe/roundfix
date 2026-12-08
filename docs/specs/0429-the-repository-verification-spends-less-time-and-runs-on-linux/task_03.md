---
task: task_03
spec: 0429-the-repository-verification-spends-less-time-and-runs-on-linux
status: completed
type: test
complexity: medium
---

# Task 03: CLI tests copy a seeded repository built once

## Overview

This Task delivers `_techspec.md` → Build Order 3: `gittest.SeededRepository` and its use by `newImplementWorkspace`, which 326 CLI tests call (`references/sources.md` section 4).

## Requirements

1. MUST add `internal/gittest/template.go` with `SeededRepository` as `_techspec.md` → Interfaces declares: the build function runs once per key and test process, in a directory the helper owns, and each call returns an independent copy of the whole tree, `.git` included, under the caller's `t.TempDir()`.
2. MUST add `internal/gittest/template_test.go` with `TestASeededRepositoryIsBuiltOnceAndCopiedApart`, calling `t.Parallel()` first: two calls with one key run the build function once, return different directories, and a commit in one copy leaves the other copy's `HEAD` unchanged.
3. MUST make `newImplementWorkspace` in `internal/cli/implement_test.go` build its seeded repository through `SeededRepository`, keyed by the rendered seeds, keeping its returned paths, the `ma/widget-flow` branch, the Git identity and `setCommandEnvironmentForTest`.
4. MUST keep every existing test function and assertion of `internal/cli` and `internal/gittest`.

## Subtasks

- [ ] Add the helper and its test.
- [ ] Route the implement workspace through it.

## Acceptance Criteria

- [ ] The seeded repository is built once per seed set and process, each test gets its own copy, and the CLI package passes.

## Context

- instruction: `internal/gittest/gittest.go`
- creates: `internal/gittest/template.go`
- creates: `internal/gittest/template_test.go`
- interface: `internal/cli/implement_test.go`

## Consumers

None. Only test helpers change; the whole `internal/cli` and `internal/gittest` packages in this Task's Verification are their consumers.

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^TestASeededRepositoryIsBuiltOnceAndCopiedApart$' ./internal/gittest 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- '--- PASS: TestASeededRepositoryIsBuiltOnceAndCopiedApart ' || { echo 'missing PASS: TestASeededRepositoryIsBuiltOnceAndCopiedApart' >&2; exit 1; }; grep -q 'gittest.SeededRepository' internal/cli/implement_test.go && go test -count=1 -timeout 20m ./internal/gittest && go test -count=1 -timeout 30m ./internal/cli` — expected: exit 0; the helper test passes by name, the implement workspace uses it, and both packages pass.

## References

- `_prd.md` → Goals; Core Feature 3; Success Metric 1; Success Metric 2; Success Metric 5
- `_techspec.md` → System Architecture; Interfaces; Testing Approach; Build Order 3; Risks & Considerations

## Result

Skills loaded: implement-task, coding-guidelines, golang-testing, testing-boss, golang-concurrency, golang-cli, evidence-gate, tech-writer.

Added a process-wide, per-key template with synchronized one-time construction in a helper-owned temporary directory. Each caller receives a full filesystem copy, including `.git`, under its own `t.TempDir()`. Templates remain available for the process lifetime rather than being removed by the first caller's cleanup.

The parallel helper test asserts one build, distinct directories, and independent HEADs after committing in one copy. The implement workspace keys templates by rendered task contents, task identifiers and dependency lists; it preserves the branch, identity, returned paths and command environment. Existing test functions and assertions remain intact.

Focused check: `go test ./internal/gittest ./internal/cli -run 'TestASeededRepository|TestLoadCommittedSpecGraphIgnoresDirtyCheckoutTaskMetadata' -count=1 -timeout=3m` exited 0; both packages passed the selected tests. This supplies focused evidence for build reuse, copy isolation and workspace integration. The full CLI package and declared Verification remain for the Daemon.

Pre-existing change: this Task file was already modified at entry; its status was left unchanged. No other Task file or graph manifest was edited.

## Carry-forward provenance

- Source Run: `run_20261208T110548Z_0fb4a4b79a0a5e53`
- Source commit: `e741cf58a2b0d6357043416673dcaf40fb9ac589`
