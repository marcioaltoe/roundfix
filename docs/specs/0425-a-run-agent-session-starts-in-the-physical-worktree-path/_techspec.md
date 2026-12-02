---
spec: 0425-a-run-agent-session-starts-in-the-physical-worktree-path
prd: _prd.md
created: 2026-12-02
---

# A Run Agent session starts in the physical worktree path — Technical Spec

## Executive Summary

One helper in `internal/agent` resolves the working directory each acpx invocation receives. It uses `filepath.EvalSymlinks`, and on any error it returns the path unchanged. Every builder of `--cwd` and every process directory in the package then goes through it. Nothing outside `internal/agent` changes. The trade-off it accepts is that an acpx session that was opened before the update under the symlinked spelling is not found by name afterwards, and the existing fallback opens a new session. That costs at most one lost session continuation per open lineage, once.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call. Source: `docs/agents/cli.md`.
- Active ADR obligations: applicable — ADR-0268, ADR-0023 and ADR-0451 apply unchanged; ADR-0197, ADR-0141, ADR-0272, ADR-0279 and ADR-0306 do not apply; ADR Alternatives relates each. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0425-a-run-agent-session-starts-in-the-physical-worktree-path/_authorization.md`; bounded files: none.

## System Architecture

- **Session directory** (new unexported helper `sessionWorkDir(path string) string` in `internal/agent`). It trims the path and returns `filepath.EvalSymlinks` of it, or the trimmed path when that fails.
- **Run Marker** (the environment builders of `internal/agent/acpx_runner.go`, `sealed.go` and `selection_capabilities.go`). Every acpx process environment carries `ROUNDFIX_RUN_ID`: the request's Run ID when it names one, otherwise the acpx session name of the invocation.
- **acpx boundary** (`internal/agent/acpx_runner.go`, `sealed.go`, `selection_capabilities.go`). Every `--cwd` value and every `cmd.Dir` of an acpx process takes `sessionWorkDir` of the path it receives today, so prompts, session creation, closing and probes of one session agree.

## Implementation Design

### Interfaces

```go
// internal/agent
func sessionWorkDir(path string) string
```

### Data Models

None.

### API Contracts

None. No command, flag, output line or recorded field changes.

### Surface Transcripts

None. No command surface changes its output.

## Coverage Map

- Goal 1, Core Feature 1, Core Feature 2, Success Metric 1 → Session directory and acpx boundary.
- Goal 2, Core Feature 3, Success Metric 4 → Run Marker.
- Goal 3, Success Metric 2, Success Metric 3 → the unchanged callers and their existing tests.
- Success Metric 5 → Session directory and acpx boundary.

Deviations from the PRD: None.

## Absence Evidence

1. `sessionWorkDir` — command: `grep -rn "EvalSymlinks" internal/agent`; result: the only hit resolves the acpx executable path (`acpx_runner.go`), none resolves a working directory.

## ADR Alternatives

- ADR-0268: applied unchanged; recorded paths keep their spelling and are resolved only for comparison, and the resolution this Spec adds lives only in the string handed to the session.
- ADR-0023: applied unchanged; each Run still executes in its own worktree, at its own location.
- ADR-0451: applied unchanged; a round 2 that cannot find the round-1 session by its old spelling opens a new one with the delta prompt.
- ADR-0197: not applicable — the two-round ceiling does not change.
- ADR-0141: not applicable — the review checkout does not change; its session directory is resolved like any other.
- ADR-0272: not applicable — review records do not change.
- ADR-0279: not applicable — the queue owner status does not change.
- ADR-0306: not applicable — archive and cancel path checks do not change.

## Integration Points

acpx, and through it codex-acp and claude-agent-acp, receive a different spelling of the same directory.

## Testing Approach

`internal/agent` gains a test file with a temporary directory reached through a symlink. It asserts that `acpxPromptArgs`, the global-argument builders, the sealed prompt and the capability probes hold `--cwd` with the resolved path, that the prompt command's directory is the resolved path, and that a path without a symlink stays byte-identical. A second test asserts the environment of a review prompt, a sealed prompt and a Run prompt: the first two carry `ROUNDFIX_RUN_ID` with their session name, the third with the Run's ID.

## Build Order

1. Session directory helper and the acpx boundary, with their tests.
2. Final QA gate (depends on: 1).

## Risks & Considerations

- An acpx session opened before the update under the symlinked spelling is not found by name afterwards. The existing fallback of every caller opens a new session; the review's round 2 then sends its delta prompt to a new session, as ADR-0451 already allows for a changed model.
- A path that the Agent writes into a report is now the physical spelling; nothing compares report text with the recorded path.

## Glossary

None.

## Decisions

- Delegated Decision of 2026-12-02: Where is the path resolved?
- Delegated Decision of 2026-12-02: Which sessions carry the marker, and with what value?
