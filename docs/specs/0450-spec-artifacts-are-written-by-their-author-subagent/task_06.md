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

1. MUST add `TestAClaudeAgentSessionHookSeesTheRunMarker` in `internal/agent`, skipped unless `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1`. Use the runner a Run uses with the exact `@agentclientprotocol/claude-agent-acp@0.84.0` pin in `internal/agent/acpx_runner.go`. Construct the runtime through `RuntimeFor(RuntimeOptions{Agent: "claude", Model: "sonnet", ReasoningEffort: "medium"})` and use its runtime-default access policy. Set `ROUNDFIX_RUN_ID`, prompt for one file, and fail the marker check when the probe file exists and is empty.
2. MUST add the hermetic `TestTheHookProbeSettingsHoldAWriteEditHandler`, which asserts the probe settings the live test writes: one `PreToolUse` group on `Write|Edit` whose command writes `$ROUNDFIX_RUN_ID` to the probe file.
3. MUST bound the live run to one local Claude Code session through the pinned adapter, using the machine's existing Claude Code sign-in as its only credential. Limit the prompt's read and write scope to the disposable working directory that the test creates and removes even on failure. The live test writes nothing in the repository. Cancel the session on context cancellation or when the timeout of at most five minutes expires.
4. MUST run the live test once with `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1` and record the observation in `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/run-exemption-proof.md`, with the lines `observed: <case>` (`marker-seen` when the probe file holds the marker, `hooks-not-loaded` when no probe file exists), `verdict: safe` for either of those, the date, the Claude Code and adapter versions, and the test's output. Require a successful live test with the prompted file present before recording either safe case, and add the file to the Spec's `references/_index.md` as a reference this Spec owns.
5. If the Run sandbox cannot execute the live proof, the Supervisor may run the same opt-in test from the candidate on the documented local host with writable test-host ACPX state. Keep the host configuration and permissions unchanged. A Spec Author Subagent may record the observed result. Use normal settlement only once the candidate produces the successful live evidence required above. If the live test fails or cannot run, MUST record `verdict: not proven` with the reason and fail Verification so that task_11 does not start.

If the sandbox cannot reach the npm registry, point `npm_config_cache` at a test-owned cache already populated with the pinned adapter from the official registry and set `npm_config_offline=true` for the same pinned launcher. If the default Go build cache is unwritable, set `GOCACHE` to a writable temporary directory for the same opt-in test.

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

## Recovery Evidence

The exact pinned launcher for `@agentclientprotocol/claude-agent-acp@0.84.0` reported `0.84.0` both online and offline with a test-owned npm cache. The opt-in run passed adapter lineage and stopped before the prompt because it requested `sonnet` with empty effort and observed `sonnet` with `medium` effort. The preserved `run_20261212T202504Z_81617debb6f8e489.task_06` worktree addressed the earlier verification findings with `testfixture.RequireTool(t, "claude")` for the Claude binary and `testwait.Bound(t)` for `StopGrace`.

The candidate from `run_20261212T221143Z_eb862a5e0a9b84fb` uses the same pin with `sonnet` and `medium`, and the cached pinned adapter passed lineage offline. The Run sandbox returned `EROFS` when ACPX tried to create its session lock under `~/.acpx/sessions`. With writable ACPX state on the Supervisor host, the same opt-in test reached a pre-prompt access-policy refusal because its hand-built `RuntimeSpec` requested `full-access` without declaring the capability.

On 2026-12-13, the Supervisor invoked the same opt-in live proof on the host
from the preserved Task worktree, using the same candidate, the exact npm-cached
`@agentclientprotocol/claude-agent-acp@0.84.0`, the existing Claude Code sign-in,
`sonnet` with `medium` effort and the runtime-default access policy, and the
offline npm setup. Adapter lineage and runtime selection passed. The invocation
reached `session/prompt`, which returned JSON-RPC `-32603` with
"You've hit your weekly limit · resets 11pm (UTC)". The invocation exited with
status 1 in 23.319s before verifying the prompted file.

The live proof remains `not proven`. This planning recovery evidence records
the quota failure. Only the successful live evidence in Requirement 4 can
support a safe verdict. Rerun the same bounded live proof once quota is
available. Use the real pinned adapter and session, with no substitute or fake,
and stop further live calls while quota exhaustion is confirmed.

## References

- `_prd.md` → Goal 3, User Story 5, Core Feature 10, Open Question 4.
- `_techspec.md` → Build Order 4, System Architecture: Run Exemption Proof, Integration Points (the Claude ACP adapter), Testing Approach, Risks & Considerations (a Run refused its own record; the live proof's needs).
- ADR-0283.
