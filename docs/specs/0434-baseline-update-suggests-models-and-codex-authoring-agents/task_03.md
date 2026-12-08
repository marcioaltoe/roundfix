---
task: task_03
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: backend
complexity: medium
---

# Task 03: The phase commands answer for the session's harness and the two reading roles

## Overview

`roundfix phase model` and `roundfix phase fallback` take `--harness`, answer for `research` and `reader` as well as the four phases, and in a Codex session name the Codex agent to start, its fallback agent included. Codex's usage-limit lines are read as model limits or shared limits.

## Requirements

1. MUST implement API Contract 3: the `--harness claude|codex` flag on both commands, the `research` and `reader` arguments, the lines of its table for Claude and Codex, and unchanged exit codes. `roundfix phase start` is unchanged.
2. MUST resolve the harness with `phaseHarness` as the Interfaces section states: the flag; else `claude` when `CLAUDE_CODE_SESSION_ID` is set; else the only declared harness; else `claude`.
3. MUST read, in `ReadUsageLimit`, Codex's named line `You’ve hit your usage limit for <name>.` as a model limit named `<name>`, and a `You’ve hit your usage limit.` line without a name as a limit shared by every model, which has no fallback; every other line keeps today's reading. A limit's name and a model compare on letters and digits only. The fixture lines are copied from outside evidence, Codex's own source `codex-rs/protocol/src/error.rs` (<https://github.com/openai/codex/blob/main/codex-rs/protocol/src/error.rs>, read 2026-12-07), whose `UsageLimitReachedError` writes "You’ve hit your usage limit for {limit_name}. Switch to another model now," and, for a plan without a named limit, "You’ve hit your usage limit." — at the Codex version task_01 recorded.
4. MUST assert Surface Transcript 1 and Surface Transcript 2 of the TechSpec, each whole (standard output, standard error, exit code), in one named test each, in fixture repositories.
5. MUST keep ADR-0428 in both harnesses: after a recorded fallback, `phase model` answers with the fallback line of its harness until the Spec ends, naming `<agent>-fallback` in Codex. A reading role whose Codex entry is not declared, including every reading role when task_01 recorded `Reading setting: none`, gets the not-declared line ending `for it under codex.`
6. MUST update the phase command guide and the phase help transcript tests that compare the whole help text, then record the Behavior Surface record with the `-record-skill-coverage` step.

## Subtasks

- [ ] `--harness`, `phaseHarness` and the reading-role arguments.
- [ ] The Codex lines of `phase model` and `phase fallback`.
- [ ] The Codex usage-limit lines in `ReadUsageLimit`.
- [ ] Surface Transcripts 1 and 2, and the updated help transcripts.
- [ ] The phase guide and the Behavior Surface record.

## Acceptance Criteria

- [ ] In a repository that declares the recommended Codex block, `phase model prd --harness codex` prints `gpt-6.2-sol` at `xhigh`, and `phase fallback prd --harness codex` with a named Codex limit line prints `roundfix-prd-author-fallback` with `gpt-6.1-sol` at `xhigh` (Success Metric 4).
- [ ] `phase model research` and `phase model reader` answer in both harnesses, with the not-declared line ending `for it under codex.` for Codex.
- [ ] A Codex line without a limit name gives no fallback; a named line whose name differs from the declared model only in case or punctuation is read as that model's limit.
- [ ] The Claude lines of today's phase transcripts keep their bytes.

## Context

- interface: `internal/cli/phase.go`
- interface: `internal/phaserecord/limit.go`
- interface: `internal/cli/phase_model_test.go`
- interface: `internal/cli/phase_fallback_test.go`
- interface: `internal/phaserecord/limit_test.go`
- interface: `docs/user-guide/commands/phase.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- `roundfix phase` help text and the lines of `phase model` and `phase fallback` — consumers: `./internal/cli`
- `ReadUsageLimit` classification — consumers: `./internal/phaserecord`, `./internal/cli`

## Verification

- `out="$(go test -count=1 -v -run '^(TestPhase0434SurfaceTranscript1|TestPhase0434SurfaceTranscript2|TestPhaseModelAnswersForTheCodexHarness|TestPhaseFallbackStartsTheCodexFallbackAgent)$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestPhase0434SurfaceTranscript1 TestPhase0434SurfaceTranscript2 TestPhaseModelAnswersForTheCodexHarness TestPhaseFallbackStartsTheCodexFallbackAgent; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^TestReadUsageLimitReadsTheCodexLimitLines$' ./internal/phaserecord 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestReadUsageLimitReadsTheCodexLimitLines " || { printf 'missing pass: TestReadUsageLimitReadsTheCodexLimitLines\n'; exit 1; }` — expected: exit 0.
- `grep -q -- '--harness' internal/cli/phase.go && go test -count=1 ./internal/cli ./internal/phaserecord` — expected: exit 0.
- `grep -q -- '--harness' docs/user-guide/commands/phase.md && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Story 4, Core Feature 10, Success Metric 4.
- `_techspec.md` → Build Order 2, Interfaces (`phaseHarness`), API Contract 3, Surface Transcript 1, Surface Transcript 2, Risks & Considerations.
- ADR-0427, ADR-0428, ADR-0429, ADR-0464.
