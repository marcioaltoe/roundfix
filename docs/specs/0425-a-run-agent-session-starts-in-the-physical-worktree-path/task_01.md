---
task: task_01
spec: 0425-a-run-agent-session-starts-in-the-physical-worktree-path
status: pending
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
