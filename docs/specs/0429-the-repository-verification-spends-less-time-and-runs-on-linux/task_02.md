---
task: task_02
spec: 0429-the-repository-verification-spends-less-time-and-runs-on-linux
status: completed
type: test
complexity: medium
---

# Task 02: Slow tests run their cases in parallel and fmt-check runs on Linux

## Overview

This Task delivers `_techspec.md` → Build Order 2: parallel cases in three slow tests, the ambient build cache in the gate test, and format recipes that work on Linux. `references/sources.md` sections 2 and 3 name the tests and the Linux failure.

## Requirements

1. MUST call `t.Parallel()` as the first statement of each shape subtest of `TestTheDaemonSettlesEveryPartialShapeAsTheCommandsDo` in `internal/daemon/qa_partial_policy_test.go`, and of each shape and command subtest of `TestQAReportAcceptArchiveAndSettleAgreeOnEveryPartialShape` in `internal/cli/qa_partial_policy_test.go`, after checking that every fixture, store and file each subtest uses is created inside it.
2. MUST run the platform subtests of `TestEveryTestCompilesForLinuxAndWindows` in `internal/verifyselect/platform_test_compile_repocontract_test.go` in parallel, keeping the subtest that proves a broken Linux-only file is refused.
3. MUST point `GOCACHE` in `TestAuthoritativeGateReportsFailure` (`internal/spec/gate_test.go`) at the build cache the suite resolves, as `_techspec.md` → System Architecture says, never at an empty directory, keeping every case and assertion and a fresh result where a case needs one.
4. MUST change the `fmt` and `fmt-check` recipes of `Makefile` to pass the Go files to `gofmt` through `find ... -print0 | xargs -0`, with no command line holding every file; `fmt-check` keeps printing `Go files need formatting:` and the files, and exits non-zero when there are any.
5. MUST keep every existing test function and assertion of the touched packages.
6. MUST regenerate the Setup Manifest after the `Makefile` change with `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --yes`, which updates only the two `declarationDigest` values of `Makefile` and the `roundfixVersion` field in `docs/agents/setup-context.json`; change nothing else in that file by hand.

## Subtasks

- [ ] Parallelize the shape and platform subtests.
- [ ] Give the gate test the ambient cache.
- [ ] Rewrite the format recipes.
- [ ] Regenerate the Setup Manifest.

## Acceptance Criteria

- [ ] The three tests keep their cases and assertions and run their independent cases in parallel; the gate test compiles into the shared cache; `make fmt-check` works on Linux and still fails on a misformatted file.

## Context

- interface: `internal/daemon/qa_partial_policy_test.go`
- interface: `internal/cli/qa_partial_policy_test.go`
- interface: `internal/verifyselect/platform_test_compile_repocontract_test.go`
- interface: `internal/spec/gate_test.go`
- interface: `Makefile`
- interface: `docs/agents/setup-context.json`

## Consumers

None. Only tests and the Makefile's format recipes change; no product contract does.

## Verification

- `grep -A3 'for _, shape := range qaPartialShapes()' internal/daemon/qa_partial_policy_test.go | grep -q 't.Parallel()' && grep -A3 'for _, shape := range qaPartialShapes()' internal/cli/qa_partial_policy_test.go | grep -q 't.Parallel()' && ! grep -q 'gocache")' internal/spec/gate_test.go && ! grep -qE 'GOFMT[)] -l [$][(]GO_FILES' Makefile && make fmt-check && f="$(mktemp)"; for run in './internal/daemon TestTheDaemonSettlesEveryPartialShapeAsTheCommandsDo' './internal/spec TestAuthoritativeGateReportsFailure' './internal/cli TestQAReportAcceptArchiveAndSettleAgreeOnEveryPartialShape'; do set -- $run; go test -count=1 -timeout 30m -v -run "^($2)\$" "$1" > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -q -- "--- PASS: $2 " "$f" || { echo "missing test: $2"; exit 1; }; done` — expected: exit 0; the subtests are parallel, the gate test no longer builds an empty cache, the recipe no longer expands the file list on one line, `make fmt-check` passes, and the three tests pass by name.
- `dir="$(mktemp -d)"; trap 'rm -rf "$dir"' EXIT; cp Makefile "$dir/Makefile"; mkdir -p "$dir/many"; i=0; while [ $i -lt 12000 ]; do printf 'package many\n' > "$dir/many/file_with_a_long_name_that_makes_the_list_of_go_files_long_$i.go"; i=$((i+1)); done; printf 'package probe\nfunc  F() {}\n' > "$dir/probe.go"; out="$(make -C "$dir" fmt-check 2>&1)" && exit 1; printf '%s\n' "$out" | grep -q 'probe.go'` — expected: exit 0; in a copy of the Makefile beside 12000 formatted files whose names add up to more than 1 MiB and one misformatted file, `make fmt-check` fails and names the misformatted file. Before the work the recipe expands the whole list into one shell argument, which exceeds the per-argument limit on Linux (128 KiB) and the argument limit on macOS (1 MiB), so it fails without naming the file.
- `make verify-changed` — expected: exit 0; the repository Verification passes on Linux once the format recipes stream the file list. As the only precondition repair, this Task carries the configured repository command verbatim (the Daemon refuses a repair that does not).

## References

- `_prd.md` → Goals; Core Feature 2; Core Feature 4; Success Metric 1; Success Metric 4; Success Metric 5; Success Metric 6
- `_techspec.md` → System Architecture; Build Order 2; Risks & Considerations
- ADR-0259, ADR-0266, ADR-0394, ADR-0453

## Result

Skills loaded: implement-task, coding-guidelines, golang-testing, testing-boss, golang-cli, no-workarounds, setup-context-driven, roundfix, tech-writer, evidence-gate.

Implemented the scoped parallelism: shape subtests and CLI command subtests call `t.Parallel()` first; platform compilation subtests run in parallel. Fixtures, stores, repositories, command buffers and report files are allocated inside their owning subtests. All existing cases and assertions remain, including the broken Linux-only file rejection.

The gate fixture now uses GOCACHE from the environment, falling back to the Go default under os.UserCacheDir. Each case retains its separate temporary module and source; failure cases cannot reuse successful test results.

Both formatting recipes stream null-delimited filenames through xargs. The check captures formatter output and status, prints the existing diagnostic and filenames, and refuses misformatted files. The required baseline regeneration exited 0 and changed exactly the two Makefile declarationDigest values and roundfixVersion (0.155.3).

Focused acceptance evidence:
- `go test ./internal/daemon ./internal/cli ./internal/spec -run '^(TestTheDaemonSettlesEveryPartialShapeAsTheCommandsDo|TestQAReportAcceptArchiveAndSettleAgreeOnEveryPartialShape|TestAuthoritativeGateReportsFailure)$' -parallel 16 -timeout 10m`: exit 0 for all three packages.
- `go test -tags repocontract ./internal/verifyselect -run '^TestEveryTestCompilesForLinuxAndWindows/a_file_only_linux_fails_to_compile$' -timeout 5m`: exit 0; retained rejection assertions exercised.
- Isolated Python temporary-directory probe copied Makefile, created a misformatted probe.go, asserted nonzero fmt-check with diagnostic and filename, ran fmt, then asserted clean fmt-check: exit 0.
- `git diff --check`: exit 0. Diff inspection confirms no removed test function or assertion and only authorized paths plus this Task changed.

Declared Verification, full platform compilation and repository Verification remain for the Daemon. No status field was edited by this Agent; its pre-existing status diff was preserved. No commits or cross-project messages were sent.

## Carry-forward provenance

- Source Run: `run_20261208T110548Z_0fb4a4b79a0a5e53`
- Source commit: `f4156a64cb67541cb43f46735773d0abac810342`
