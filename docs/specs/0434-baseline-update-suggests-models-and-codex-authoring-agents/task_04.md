---
task: task_04
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: backend
complexity: high
---

# Task 04: The phase commands answer for the harness and for the two reading roles

## Overview

`roundfix phase model` and `roundfix phase fallback` take `--harness claude|codex` and the roles `research` and `reader`, and answer from the block in effect for that harness: the declared block, else the recommendation. A Codex session is told which Codex Role to start, and after a usage limit which `_fallback` role; a Claude Code session keeps today's lines. The usage-limit reader learns Codex's limit lines, and a fallback of a Claude reading role is recorded and applied as a phase's is. The Task is verifiable through the command tests and the three Surface Transcripts of the TechSpec.

## Requirements

1. MUST add `--harness claude|codex` to `roundfix phase model` and `roundfix phase fallback`; without the flag the harness is `claude`. No environment variable names a Codex session. `roundfix phase start` keeps refusing both reading roles and takes no `--harness`.
2. MUST accept `idea`, `prd`, `techspec` and `tasks` for both harnesses and `research` and `reader` for Claude. Use `InEffect` and print the lines of API Contract 4 byte for byte. Claude uses `roundfix-researcher` and `roundfix-reader`. For either reading role under Codex, print the no-reading-role line before looking up a model or fallback, with no start instruction or Phase Record write.
3. MUST refuse, with exit `2`, `unknown role "<name>"; use idea, prd, techspec, tasks, research or reader` and `unknown harness "<name>"; use claude or codex`; every other exit code keeps its meaning.
4. MUST make `ReadUsageLimit` read `You’ve hit your usage limit for <name>.`, with either apostrophe, as a limit of the model named `<name>`, the name ending at the full stop followed by a space or the end of the line, and read `You’ve hit your usage limit` without `for <name>` as a limit every model shares, answered with `No fallback for <role> of <spec>: a usage limit is shared by every model.` and exit `3`. Every other line keeps today's reading. The test lines are the usage-limit sample of the Codex Role record.
5. MUST compare a limit's name and a model's name reduced to letters and digits, without letter case, in `phaseLimitMatches`; a model whose name contains the limit's name is the limited one.
6. MUST record the harness in a fallback entry, make `phaserecord.Fallbacks` return the entries of a Claude reading role, and make `roundfix phase model` apply a recorded fallback of the Spec to the role that asks when its limit matches that role's model in effect (invariant 8).
7. MUST assert each of the TechSpec's Surface Transcripts 1, 2 and 3 in one named test, every line of standard output and standard error in order and the exit code, in a fixture repository that declares the Claude block of this repository and no Codex block, with a Phase Record that holds no fallback entry of the Spec.
8. MUST update `docs/user-guide/commands/phase.md` and the phase sections of `docs/user-guide/usage.md` for the flag, the reading roles and the Codex lines; revise **Authoring Fallback** in `CONTEXT.md` through domain-modeling so it covers the reading roles and the Codex `_fallback` role; then re-record `docs/references/behavior-surfaces.json` with the `-record-skill-coverage` step after the last guide edit.
9. MUST update `phaseUsage` and every test that pins the commands' usage or refusal text.

## Subtasks

- [ ] `--harness` and the reading roles in both commands, with their refusals.
- [ ] The Codex lines of API Contract 4 from the block in effect.
- [ ] Codex's usage-limit lines and the name rule.
- [ ] Fallback entries of a reading role, recorded and applied.
- [ ] The three Surface Transcripts as named tests.
- [ ] The phase guide, the usage guide, the glossary term and the Behavior Surface Record.

## Acceptance Criteria

- [ ] `TestPhaseTranscriptReadingRoleModel` reproduces Surface Transcript 1, `TestPhaseTranscriptCodexRecommendedModel` reproduces Surface Transcript 2 and `TestPhaseTranscriptUnknownHarness` reproduces Surface Transcript 3, each whole with its exit code. The model and fallback tests also assert the exact refusal for both reading roles under Codex, exits `0` and `3` respectively, and an unchanged Phase Record.
- [ ] `TestPhaseFallbackCodexNamesTheFallbackRole`: after the usage-limit line of `gpt-6.2-sol`, `--harness codex` for `prd` names `roundfix_prd_author_fallback` on `gpt-6.1-sol` at `xhigh` in a repository without a Codex block, and for `research` in a Claude Code session the fallback `haiku` at `medium` (Success Metric 5).
- [ ] `TestReadUsageLimitReadsCodexLines` reads both apostrophes, a named limit and the shared limit. Outside evidence: the lines are those of Codex's own source, `codex-rs/protocol/src/error.rs` at the tag of the measured version, quoted in the usage-limit sample of the Codex Role record in `docs/references/model-selection.md`.
- [ ] `TestFallbacksReturnReadingRoles` returns a recorded fallback of `research` and of `reader`, and `roundfix phase start` still refuses both roles.

## Context

- instruction: `docs/references/model-selection.md`
- interface: `internal/cli/phase.go`
- interface: `internal/cli/phase_model_test.go`
- interface: `internal/cli/phase_fallback_test.go`
- interface: `internal/cli/phase_test.go`
- interface: `internal/phaserecord/limit.go`
- interface: `internal/phaserecord/fallback.go`
- interface: `internal/phaserecord/limit_test.go`
- interface: `internal/phaserecord/fallback_test.go`
- interface: `docs/user-guide/commands/phase.md`
- interface: `docs/user-guide/usage.md`
- interface: `CONTEXT.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The output, refusals and exit codes of `roundfix phase model` and `roundfix phase fallback`, and the fallback entries of the Phase Record — consumers: `./internal/cli`, `./internal/phaserecord`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; nice go test -count=1 -v -run '^(TestPhaseTranscriptReadingRoleModel|TestPhaseTranscriptCodexRecommendedModel|TestPhaseTranscriptUnknownHarness|TestPhaseFallbackCodexNamesTheFallbackRole|TestReadUsageLimitReadsCodexLines|TestFallbacksReturnReadingRoles)$' ./internal/cli ./internal/phaserecord > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestPhaseTranscriptReadingRoleModel TestPhaseTranscriptCodexRecommendedModel TestPhaseTranscriptUnknownHarness TestPhaseFallbackCodexNamesTheFallbackRole TestReadUsageLimitReadsCodexLines TestFallbacksReturnReadingRoles; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done; nice go test -count=1 -tags docscontract ./internal/phaserecord ./internal/docscontract ./internal/cli` — expected: exit 0.
- `grep -q -- '--harness' docs/user-guide/commands/phase.md && grep -F -- '**Authoring Fallback**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Authoring Fallback\*\*(:| —( |$))'` — expected: exit 0.

## References

- `_prd.md` → User Story 3, Core Feature 12, Success Metric 5.
- `_techspec.md` → Build Order 4, API Contract 4, Surface Transcripts 1, 2 and 3, Interfaces (`phaseHarness`), Data Models (invariant 8), Testing Approach (Phase commands).
- ADR-0407, ADR-0425, ADR-0427, ADR-0428, ADR-0429, ADR-0464.
