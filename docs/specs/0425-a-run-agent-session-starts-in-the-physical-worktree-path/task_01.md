---
task: task_01
spec: 0425-a-run-agent-session-starts-in-the-physical-worktree-path
status: completed
type: backend
complexity: medium
---

# Task 01: Every acpx invocation receives the physical session directory

## Overview

This Task delivers `_techspec.md` → Build Order 1. It answers the finding of 2026-12-01, [a Codex session intermittently refuses a Run Worktree under a symlinked root](references/2026-12-01-a-codex-session-intermittently-refuses-a-run-worktree-under-a-symlinked-root.md), and the ai-memory failures reported by the Praetor on 2026-12-02 (`references/sources.md` section 2). It also delivers the Run Marker the maintainer's second decision of 2026-12-02 joined (`references/sources.md` section 4). It is shaped by Delegated Decision of 2026-12-02: Where is the path resolved?; and Delegated Decision of 2026-12-02: Which sessions carry the marker, and with what value?

## Requirements

1. MUST add the unexported helper `sessionWorkDir(path string) string` to `internal/agent`, as `_techspec.md` → Interfaces sketches: it trims the path, returns `filepath.EvalSymlinks` of it, and returns the trimmed path unchanged when resolution fails.
2. MUST pass every `--cwd` value and every process directory of an acpx command in `internal/agent/acpx_runner.go`, `internal/agent/sealed.go` and `internal/agent/selection_capabilities.go` through `sessionWorkDir`, so the prompt, session creation, session close and capability probe of one session use one resolved spelling.
3. MUST add `internal/agent/session_workdir_test.go`, whose tests each begin with `t.Parallel()`:
   - `TestAgentSessionsReceiveThePhysicalWorkDir`: over a temporary directory reached through a symlinked parent, the command lines the prompt, the session creation and close, the sealed prompt and the capability probe build hold `--cwd` with the resolved path, and the prompt command's directory is the resolved path;
   - `TestAWorkDirWithoutASymlinkIsUnchanged`: the same builders over a directory without a symlink hold the path exactly as given.
4. MUST make every acpx process environment built in `internal/agent` carry `ROUNDFIX_RUN_ID`: the request's Run ID when it names one, as today, and otherwise the acpx session name of the invocation, for the pre-PR review, sealed prompts and capability probes alike. Add `TestEveryAgentSessionCarriesTheRunMarker` to `internal/agent/session_workdir_test.go`: a review prompt and a sealed prompt carry the marker with their session name, and a Run prompt carries the Run's ID.
5. MUST change no file outside `internal/agent`, no recorded path and no Worktree Ref, and keep every existing test of `internal/agent`, `internal/worktree`, `internal/daemon` and `internal/cli` passing with its assertions unchanged.

## Subtasks

- [ ] Add the session directory helper.
- [ ] Route every acpx `--cwd` and process directory through it.
- [ ] Add the Run Marker to every acpx environment.
- [ ] Add the three tests.

## Acceptance Criteria

- [ ] Under a symlinked root, every acpx invocation of one session carries the resolved path.
- [ ] Without a symlink, every command line is unchanged, and no recorded path changes.
- [ ] Every acpx session carries `ROUNDFIX_RUN_ID`, the Run's ID or else its session name.

## Context

- instruction: `internal/agent/agent_test.go`
- instruction: `internal/worktree/worktree_root_test.go`
- interface: `internal/agent/acpx_runner.go`
- interface: `internal/agent/sealed.go`
- interface: `internal/agent/selection_capabilities.go`
- creates: `internal/agent/session_workdir_test.go`

## Consumers

- the acpx command lines of every Agent session — consumers: `./internal/agent`, `./internal/daemon`, `./internal/cli`

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^(TestAgentSessionsReceiveThePhysicalWorkDir|TestAWorkDirWithoutASymlinkIsUnchanged|TestEveryAgentSessionCarriesTheRunMarker)$' ./internal/agent 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for name in TestAgentSessionsReceiveThePhysicalWorkDir TestAWorkDirWithoutASymlinkIsUnchanged TestEveryAgentSessionCarriesTheRunMarker; do printf '%s\n' "$out" | grep -q -- "--- PASS: $name" || { printf 'missing PASS: %s\n' "$name" >&2; exit 1; }; done` — expected: exit 0, and the three tests pass by name.
- `grep -q 'func sessionWorkDir' internal/agent/*.go && go test -count=1 -timeout 20m ./internal/agent ./internal/worktree ./internal/daemon ./internal/cli` — expected: exit 0, the helper exists and every package that builds or records an Agent session passes.

## References

- `_prd.md` → Goals; Core Feature 1; Core Feature 2; Core Feature 3; Success Metric 1; Success Metric 2; Success Metric 3; Success Metric 4; Success Metric 5; Non-Goals / Out of Scope; Decisions
- `_techspec.md` → System Architecture; Interfaces; Coverage Map; Testing Approach; Build Order 1; Decisions
- `_authorization.md` → Limits
- [`references/sources.md`](references/sources.md), sections 2 and 3 (reported by the Praetor, 2026-12-02)
- ADR-0268, ADR-0023


## Result

Skills loaded: implement-task, coding-guidelines, golang-testing, testing-boss, no-workarounds, systematic-debugging, tech-writer, evidence-gate.

Implemented at the acpx boundary only. `sessionWorkDir` trims the input, preserves an empty input, resolves existing symlinks, and returns the trimmed input on resolution errors. All directory argument builders and the two explicit prompt process directories use it. The existing prompt process construction is factored into `promptCommand` so its actual `Dir` can be asserted without launching a runtime. No recorded path, Worktree Ref, or caller outside `internal/agent` changes.

Session environment construction now adds the session name as `ROUNDFIX_RUN_ID`; the existing request Run ID override retains precedence. Direct capability acquisition also adds the marker without changing its runtime setup behavior. Copies keep cached runtime environments and the runner's inherited environment unchanged.

Acceptance evidence:

- Symlinked root: `TestAgentSessionsReceiveThePhysicalWorkDir` asserts the resolved directory in eleven builders (prompt, ensure, close, cancel, mode, config, list, sealed ensure/prompt, and both capability commands), plus the actual prompt command's `Dir` and arguments.
- No symlink / recorded paths: `TestAWorkDirWithoutASymlinkIsUnchanged` checks the same builders and prompt directory against the original physical spelling and verifies request/session paths remain unchanged. Existing exact command assertions remain unchanged. Two shared fake-acpx fixtures now resolve their temporary root, because macOS's `/var` alias otherwise makes an ordinary temporary fixture a symlink case.
- Run Marker: `TestEveryAgentSessionCarriesTheRunMarker` records real fake-acpx child environments for review and Run prompts, a full sealed session including creation, capability observation, prompt and close, and direct capability acquisition including snapshot fallback. It asserts session names for non-Run invocations, the request Run ID for the Run prompt, and preservation of the inherited runner environment.
- Resolution fallback: `TestSessionWorkDirFallsBackToTheTrimmedPath` checks missing and blank paths. The first focused run exposed `EvalSymlinks("")` returning `"."`; the explicit empty-input guard preserves existing required-directory validation.

Focused checks:

- `go test -count=1 -timeout 5m ./internal/agent -run 'TestAgentSessionsReceiveThePhysicalWorkDir|TestAWorkDirWithoutASymlinkIsUnchanged|TestEveryAgentSessionCarriesTheRunMarker|TestSessionWorkDirFallsBackToTheTrimmedPath|TestACPX|Test.*Capabilities|Test.*Capability|TestSealed|TestNoAgentSessionReceivesAJudgeKeyVariable'` — exit 0 on the final implementation.
- Temporary negative `go test -overlay` probe, selecting `TestAgentSessionsReceiveThePhysicalWorkDir|TestEveryAgentSessionCarriesTheRunMarker`, replaced directory resolution with trim-only behavior and removed the session-name marker. The test command exited 1: every symlinked builder and the prompt directory rejected the old spelling, and review/sealed child environments rejected the inherited marker. The overlay changed no repository file.
- `git diff --check` — exit 0. Initial status contained only this Task file's pre-existing Daemon status change. Implementation changes are confined to `internal/agent`; this Result is the only documentation edit.

Execution environment: the executor refused the configured symlinked writable root even with a physical working directory; commands used the approved elevated fallback. No executor configuration changed.

Not run: the Task's declared Verification, selected repository Verification, and full package suite; the Daemon owns those checks and Task settlement. No commit, push, Pull Request, Task status edit, or Task Graph edit was made. No follow-up implementation was added.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/agent/acpx_runner_test.go`
