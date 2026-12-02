---
spec: 0423-spec-check-reads-verification-operands-and-expectations-as-written
prd: _prd.md
created: 2026-12-01
---

# `spec check` reads Verification operands and expectations as written — Technical Spec

## Executive Summary

Both defects sit in `internal/spec`, which every reader of a Task's Verification shares: `spec check`, the pre-work probe and settlement. The design changes two functions there and nothing else. `repositoryFileExact` treats `ENAMETOOLONG` as it treats a missing file. `parseVerificationCommands` takes a command only from a bullet that starts at the first column. The trade-off it accepts is that a Verification bullet indented by mistake no longer runs. That is safer than running an expectation's code span, and the existing "no Verification commands" refusal catches a Task whose every bullet is indented.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call is added. Source: `docs/agents/cli.md`.
- Active ADR obligations: applicable — ADR-0148 and ADR-0226 bind the design; ADR-0315 and ADR-0406 do not apply; ADR Alternatives relates each. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0423-spec-check-reads-verification-operands-and-expectations-as-written/_authorization.md`; bounded files: none.

## System Architecture

- **Path reader** (`internal/spec/collision.go`, `repositoryFileExact`). After `filepath.EvalSymlinks`, an error that `errors.Is(err, syscall.ENAMETOOLONG)` returns `("", false, nil)`, as `os.ErrNotExist` does. The same holds for the later `os.Stat`. `TaskVerificationFiles` and every other caller then go on as for a missing operand.
- **Verification extractor** (`internal/spec/task.go`, `parseVerificationCommands`). A line contributes a command only when it starts with `- ` at the first column, before any trimming. The section and heading logic is unchanged. `parseNegativeControlDeclarations` keeps its rule, because the adopted entries do not touch it.

## Implementation Design

### Interfaces

No signature changes. Both functions keep their names, parameters and results.

### Data Models

None.

### API Contracts

None. No command, flag, output line or exit code is added; `spec check` reports findings where it aborted before.

### Surface Transcripts

None. No command surface changes its output shape; the abort becomes the existing findings report.

## Coverage Map

- Goal 1, Core Feature 1, Success Metric 1 → Path reader.
- Goal 2, Core Feature 2, Success Metric 2, Success Metric 4 → Verification extractor.
- Success Metric 3 → the existing tests of `internal/spec`, `internal/speccheck`, `internal/daemon` and the active corpus.

Deviations from the PRD: None.

## Absence Evidence

None. No component is new; both changes edit existing functions.

## ADR Alternatives

- ADR-0148: the one prober keeps its unit and its code; it reads fewer commands only because an expectation is no longer one.
- ADR-0226: unchanged; a command the shell cannot parse is still never honest, and an expectation is no longer offered to the shell.
- ADR-0315: not applicable — no test selector rule changes.
- ADR-0406: not applicable — the probe's checkout preparation does not change.

## Integration Points

None.

## Testing Approach

- `internal/spec`: a table test of `parseVerificationCommands` with a command bullet followed by the expectation shape of `references/sources.md` section 2 (one command), a first-column bullet without a code span (skipped, as today), and two first-column command bullets (two commands).
- `internal/spec`: a test of `TaskVerificationFiles` over a temporary repository with a 256-byte operand, returning no path and no error.
- `internal/speccheck`: a test that `speccheck.Check` over a temporary Spec with that operand reports findings instead of an error.

## Build Order

1. Path reader and Verification extractor with their tests.
2. Final QA gate (depends on: 1).

## Risks & Considerations

- A Spec somewhere that indents its command bullets loses those commands. A Task left with none is refused at load with its name, so nothing is skipped silently.
- `syscall.ENAMETOOLONG` exists on macOS, Linux and Windows builds of Go; the Windows build is checked with `GOOS=windows go build`.

## Glossary

None.

## Decisions

- Delegated Decision of 2026-12-01: How is an expectation sub-bullet kept from becoming a command?
- Delegated Decision of 2026-12-01: Where is an operand too long to be a file name treated as not a path?
