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

1. MUST implement API Contract 3: the `--harness claude|codex` flag on both commands, the `research` and `reader` arguments, the lines of its table for Claude and Codex, and unchanged exit codes. Another name is refused with today's sentences, whose list of names becomes `idea, prd, techspec, tasks, research or reader`. `roundfix phase start` is unchanged and still refuses `research` and `reader`.
2. MUST resolve the harness with `phaseHarness` as the Interfaces section states: the flag; else `claude` when `CLAUDE_CODE_SESSION_ID` is set; else the only declared harness; else `claude`.
3. MUST read, in `ReadUsageLimit`, Codex's named line `You’ve hit your usage limit for <name>.` as a model limit named `<name>`, the name ending at the full stop that a space or the end of the line follows, and a `You’ve hit your usage limit` line with no `for <name>` as a limit shared by every model, which has no fallback and gets the reason `a usage limit is shared by every model`; today both read as a model limit named `usage`. Every other line keeps today's reading. A limit is a model's when the model's name contains the limit's name, both reduced to their letters and digits and compared without letter case, in the trigger, in the limited-family test of a fallback and in ADR-0428's rule (ADR-0464, amending ADR-0429). The fixture lines are copied from outside evidence, Codex's own source `codex-rs/protocol/src/error.rs` (<https://github.com/openai/codex/blob/main/codex-rs/protocol/src/error.rs>, read 2026-12-07), whose `UsageLimitReachedError` writes "You’ve hit your usage limit for {limit_name}. Switch to another model now," and, for a plan without a named limit, "You’ve hit your usage limit." — at the Codex version task_01 recorded.
4. MUST assert Surface Transcript 1 and Surface Transcript 2 of the TechSpec, each whole (standard output, standard error, exit code), in one named test each, in fixture repositories.
5. MUST keep ADR-0428 in both harnesses, as ADR-0464 amends it: after a recorded fallback, `phase model` answers with the fallback line of its harness until the Spec ends, naming `<agent>-fallback` in Codex. `phase fallback research` and `phase fallback reader` record a fallback entry that names the role, `phaserecord.Fallbacks` returns it instead of skipping it, and `phase model` answers with the fallback of whichever role asks, a phase or a reading role, when its declared model matches the recorded limit. Phase entries and their readers are unchanged (invariant 8). A reading role whose Codex entry is not declared, including every reading role when task_01 recorded `Reading setting: none`, gets the not-declared line ending `for it under codex.`
6. MUST update the phase command guide and the phase help transcript tests that compare the whole help text, then record the Behavior Surface record with the `-record-skill-coverage` step.

## Subtasks

- [ ] `--harness`, `phaseHarness` and the reading-role arguments.
- [ ] The Codex lines of `phase model` and `phase fallback`.
- [ ] The Codex usage-limit lines in `ReadUsageLimit`, and the comparison on letters and digits.
- [ ] Fallback entries that name a reading role, written, read and applied.
- [ ] Surface Transcripts 1 and 2, and the updated help transcripts.
- [ ] The phase guide and the Behavior Surface record.

## Acceptance Criteria

- [ ] In a repository that declares the recommended Codex block, `phase model prd --harness codex` prints `gpt-6.2-sol` at `xhigh`, and `phase fallback prd --harness codex` with a named Codex limit line prints `roundfix-prd-author-fallback` with `gpt-6.1-sol` at `xhigh` (Success Metric 4).
- [ ] `phase model research` and `phase model reader` answer in both harnesses, with the not-declared line ending `for it under codex.` for Codex.
- [ ] After `phase fallback research` records a fallback, `phase model research` and a phase of that Spec with the same declared model answer with their own fallback, and `roundfix phase start research` is still refused.
- [ ] A Codex line without a limit name gives no fallback and the shared-limit reason; a named line whose name differs from the declared model only in case or punctuation is read as that model's limit.
- [ ] The Claude lines of today's phase transcripts keep their bytes.

## Context

- instruction: `docs/adr/0429-roundfix-reads-the-limit-from-the-error-a-session-passes-and-prints-the-model-an-author-subagent-starts-on.md`
- instruction: `docs/adr/0428-a-spec-whose-phase-fell-back-keeps-the-fallback-for-the-limited-model-until-the-spec-ends.md`
- interface: `internal/cli/phase.go`
- interface: `internal/phaserecord/limit.go`
- interface: `internal/phaserecord/fallback.go`
- interface: `internal/phaserecord/fallback_test.go`
- interface: `internal/cli/phase_model_test.go`
- interface: `internal/cli/phase_fallback_test.go`
- interface: `internal/phaserecord/limit_test.go`
- interface: `docs/user-guide/commands/phase.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- `roundfix phase` help text and the lines of `phase model` and `phase fallback` — consumers: `./internal/cli`
- `ReadUsageLimit` classification — consumers: `./internal/phaserecord`, `./internal/cli`
- Fallback entries of the Phase Record — consumers: `./internal/phaserecord`, `./internal/cli`

## Verification

- `out="$(go test -count=1 -v -run '^(TestPhase0434SurfaceTranscript1|TestPhase0434SurfaceTranscript2|TestPhaseModelAnswersForTheCodexHarness|TestPhaseFallbackStartsTheCodexFallbackAgent|TestPhaseModelKeepsTheFallbackOfAReadingRole)$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestPhase0434SurfaceTranscript1 TestPhase0434SurfaceTranscript2 TestPhaseModelAnswersForTheCodexHarness TestPhaseFallbackStartsTheCodexFallbackAgent TestPhaseModelKeepsTheFallbackOfAReadingRole; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestReadUsageLimitReadsTheCodexLimitLines|TestFallbacksReturnAnEntryThatNamesAReadingRole)$' ./internal/phaserecord 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestReadUsageLimitReadsTheCodexLimitLines TestFallbacksReturnAnEntryThatNamesAReadingRole; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -q -- '--harness' internal/cli/phase.go && go test -count=1 ./internal/cli ./internal/phaserecord` — expected: exit 0.
- `grep -q -- '--harness' docs/user-guide/commands/phase.md && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Story 4, Core Feature 10, Success Metric 4.
- `_techspec.md` → Build Order 2, Interfaces (`phaseHarness`), Data Models (invariant 8), API Contract 3, Surface Transcript 1, Surface Transcript 2, Risks & Considerations.
- ADR-0407, ADR-0427, ADR-0428, ADR-0429, ADR-0464.
