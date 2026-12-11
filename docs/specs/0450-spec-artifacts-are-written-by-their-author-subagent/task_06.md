---
task: task_06
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: pending
type: test
complexity: medium
---

# Task 06: Prove that a Run's Claude Code session carries the Run Marker to its hooks

## Overview

Add the live half of the Run Exemption Proof and run it once. A test starts one Claude Code session through the runner a Run uses, in a temporary directory whose `.claude/settings.json` holds a probe handler on `Write|Edit`, and observes whether the session loads the project's hooks and whether the hook process sees the Run Marker the runner set. The Task records the observation in the Spec's references, because task_11, which writes the guard's entry into this repository, may start only after the proof shows that no Run would be refused its own Task record. This is a characterization Task: it reaches a real boundary, bounded below.

## Requirements

1. MUST add `TestAClaudeAgentSessionHookSeesTheRunMarker` in `internal/agent`, skipped unless `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1`, as the TechSpec's Testing Approach describes: it uses the runner a Run uses (the pinned Claude ACP adapter of `internal/agent/acpx_runner.go`), sets `ROUNDFIX_RUN_ID`, prompts for one file in the temporary directory, and fails exactly when the probe file exists and is empty.
2. MUST add the hermetic `TestTheHookProbeSettingsHoldAWriteEditHandler`, which asserts the probe settings the live test writes: one `PreToolUse` group on `Write|Edit` whose command writes `$ROUNDFIX_RUN_ID` to the probe file.
3. MUST bound the live run: its target is one local Claude Code session started through the pinned adapter on this machine, with the machine's existing Claude Code sign-in and no other credential; it runs in a temporary directory the test creates and removes even when it fails; it writes nothing in the repository; it honours the test's context cancellation and a timeout of at most five minutes.
4. MUST run the live test once with `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1` and record the observation in `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/run-exemption-proof.md`, with the lines `observed: <case>` (`marker-seen` when the probe file holds the marker, `hooks-not-loaded` when no probe file exists), `verdict: safe` for either of those, the date, the Claude Code and adapter versions, and the test's output; and add the file to the Spec's `references/_index.md` as a reference this Spec owns.
5. MUST NOT write `verdict: safe` when the live test did not run or the probe file was empty; then the record says `verdict: not proven` with the reason, and the Task fails its Verification so that task_11 does not start.

## Rehearsal Cases

- Case: the Run's session wrote the prompted file; Observation: the file exists in the temporary directory after the session ends.
- Case: a Run's session loads the project's hooks; Observation: the probe file exists, or its absence is recorded as `hooks-not-loaded`.
- Case: the hook process sees the Run Marker; Observation: the probe file holds the `ROUNDFIX_RUN_ID` value the runner set.

## Subtasks

- [ ] Add the hermetic probe-settings test and the live test behind its switch.
- [ ] Run the live test once with the switch set.
- [ ] Record the observation and index the record.

## Acceptance Criteria

- [ ] Without the switch, the live test is skipped and the hermetic test passes.
- [ ] The record `run-exemption-proof.md` holds `verdict: safe` and one of the two `observed:` cases, with the output of the live run.

## Context

- interface: `internal/agent/acpx_runner.go`
- creates: `internal/agent/claude_hook_proof_test.go`
- creates: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/run-exemption-proof.md`
- interface: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/_index.md`

## Consumers

None. The Task adds tests and a record; it changes no Shared Contract.

## Verification

- `f="$(mktemp)"; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/agent -run '^(TestTheHookProbeSettingsHoldAWriteEditHandler|TestAClaudeAgentSessionHookSeesTheRunMarker)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestTheHookProbeSettingsHoldAWriteEditHandler " "$f" || exit 1; grep -q -- "--- SKIP: TestAClaudeAgentSessionHookSeesTheRunMarker " "$f"` — expected: exit 0.
- `r=docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/run-exemption-proof.md; grep -qx 'verdict:.safe' "$r" && grep -qE '^observed: (marker-seen|hooks-not-loaded)$' "$r"` — expected: exit 0.

## References

- `_prd.md` → Goal 3, User Story 5, Core Feature 10, Open Question 4.
- `_techspec.md` → Build Order 4, System Architecture: Run Exemption Proof, Integration Points (the Claude ACP adapter), Testing Approach, Risks & Considerations (a Run refused its own record; the live proof's needs).
- ADR-0283.
