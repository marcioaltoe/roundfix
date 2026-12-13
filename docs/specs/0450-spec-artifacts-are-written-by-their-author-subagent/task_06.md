---
task: task_06
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: test
complexity: medium
---

# Task 06: Keep the opt-in Run Exemption Proof and record its deferral

## Overview

Implement the probe and check its configuration locally. Marcio deferred actual Claude Code sessions on 12 December 2026 at 22:25 BRT. The Supervisor owns the live proof from 14 December 2026 BRT onward and uses the available environment regardless of migration status, preserving ongoing Runs. Run safety remains unproven.

## Requirements

1. MUST add `TestAClaudeAgentSessionHookSeesTheRunMarker` in `internal/agent`, skipped unless `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1`. Use the runner a Run uses with the exact `@agentclientprotocol/claude-agent-acp@0.84.0` pin in `internal/agent/acpx_runner.go`. Construct the runtime through `RuntimeFor(RuntimeOptions{Agent: "claude", Model: "sonnet", ReasoningEffort: "medium"})` and use its runtime-default access policy. Set `ROUNDFIX_RUN_ID`, prompt for one file and require that file to exist. Fail if an existing probe is empty or differs from the exact marker.
2. MUST add the hermetic `TestTheHookProbeSettingsHoldAWriteEditHandler`, which checks that the live probe settings contain one `PreToolUse` group on `Write|Edit` whose command writes `$ROUNDFIX_RUN_ID` to the probe file.
3. MUST design the opt-in test to limit any future run to one local Claude Code session through the pinned adapter, using the machine's existing Claude Code sign-in as its only credential. Limit the prompt's read and write scope to the disposable working directory that the test creates and removes even on failure. The live test writes nothing in the repository. Cancel the session on context cancellation or when the timeout of at most five minutes expires.
4. MUST keep the switch unset and launch no Claude Code session, including on the Supervisor host. Run the hermetic probe test, confirm the live test explicitly skips and check the Run Marker exemption with `TestHookAuthoringWriteLetsARunThrough`.
5. MUST create `references/run-exemption-proof.md` and add its own row to `references/_index.md` with owner `0450` and path `run-exemption-proof.md`. Record the exact lines below, substituting lowercase SHA-256 digests of `internal/agent/claude_hook_proof_test.go` and `internal/agent/acpx_runner.go` respectively. The command is data for the Supervisor's later run. Claim no observation or safe verdict.

```text
verdict: deferred
owner: Supervisor
candidate: sha256:<test digest>
runner: sha256:<runner digest>
command: ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1 go test -count=1 -v ./internal/agent -run '^TestAClaudeAgentSessionHookSeesTheRunMarker$'
local: probe settings PASS, opt-in test SKIP, Run Marker PASS
prior attempt: weekly quota exhausted before prompted file verification
decision: Marcio 2026-12-12 22:25 BRT
retry: no earlier than 2026-12-14 BRT, use the available environment regardless of migration status and preserve ongoing Runs
```

## Rehearsal Cases

These are assertions for the retained opt-in test. Leave all three unobserved in 0450.

- Case: the Run's session wrote the prompted file; Observation: the file exists in the temporary directory after the session ends.
- Case: a Run's session loads the project's hooks; Observation: the probe file exists, or its absence is recorded as `hooks-not-loaded`.
- Case: the hook process sees the Run Marker; Observation: the probe file holds the exact `ROUNDFIX_RUN_ID` value the runner set.

## Subtasks

- [ ] Add the hermetic probe-settings test and the live test behind its switch.
- [ ] Check the Run Marker, probe settings and explicit opt-in skip locally.
- [ ] Record and index the deferral for the candidate.

## Acceptance Criteria

- [ ] The hermetic tests pass and the live test skips with the switch unset.
- [ ] The indexed record matches Requirement 5 exactly. Missing evidence, changed source bytes or an added `verdict: safe` fail Verification.
- [ ] This repository's `.claude/settings.json` remains byte-identical to the Delivery Base.

## Context

- interface: `internal/agent/acpx_runner.go`
- creates: `internal/agent/claude_hook_proof_test.go`
- creates: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/run-exemption-proof.md`
- interface: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/_index.md`

## Consumers

None. The Task adds tests and a record without changing a Shared Contract.

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/agent ./internal/cli -run '^(TestTheHookProbeSettingsHoldAWriteEditHandler|TestAClaudeAgentSessionHookSeesTheRunMarker|TestHookAuthoringWriteLetsARunThrough)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -q -- "--- PASS: TestTheHookProbeSettingsHoldAWriteEditHandler " "$f" && grep -q -- "--- PASS: TestHookAuthoringWriteLetsARunThrough " "$f" && grep -q -- "--- SKIP: TestAClaudeAgentSessionHookSeesTheRunMarker " "$f"` — expected: exit 0.
- `d=docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references; r="$d/run-exemption-proof.md"; test -s "$r" || exit 1; grep -Eq '[|] *0450 *[|][^|]*[|] *run-exemption-proof[.]md *[|] *$' "$d/_index.md" || exit 1; t="$(shasum -a 256 < internal/agent/claude_hook_proof_test.go)" || exit 1; a="$(shasum -a 256 < internal/agent/acpx_runner.go)" || exit 1; printf '%s\n' "verdict: deferred" "owner: Supervisor" "candidate: sha256:${t%% *}" "runner: sha256:${a%% *}" "command: ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1 go test -count=1 -v ./internal/agent -run '^TestAClaudeAgentSessionHookSeesTheRunMarker$'" "local: probe settings PASS, opt-in test SKIP, Run Marker PASS" "prior attempt: weekly quota exhausted before prompted file verification" "decision: Marcio 2026-12-12 22:25 BRT" "retry: no earlier than 2026-12-14 BRT, use the available environment regardless of migration status and preserve ongoing Runs" | cmp - "$r"` — expected: exit 0 only for the exact indexed deferral.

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

The quota failure established no live result. Marcio's decision supersedes any retry on quota reset. Keep [repository activation](references/repository-activation.md) pending until the Supervisor obtains genuine live evidence and tracks activation separately.

## References

- `_prd.md` → Goal 3, User Story 5, Core Feature 10, Open Question 4.
- `_techspec.md` → Build Order 4, Integration Points (the Claude ACP adapter), Testing Approach, Live evidence and pending activation.
- ADR-0283.

## Result

Skills loaded: implement-task, coding-guidelines, golang-testing, golang-context, testing-boss, tech-writer, evidence-gate.

Retained the opt-in pinned-adapter probe from the preserved candidate, using RuntimeFor with sonnet/medium and runtime-default access. It creates a disposable directory, restricts the prompt to that directory, bounds the session to five minutes with cancellation and cleanup, and rejects an empty or incorrect existing marker. No live session was launched; all three rehearsal cases remain unobserved and Run safety remains unproven.

Acceptance evidence:
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task06-go-cache go test -count=1 -v ./internal/agent` passed the whole package, including probe settings PASS and explicit live SKIP.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task06-go-cache go test -count=1 -v ./internal/cli -run '^TestHookAuthoringWriteLetsARunThrough$'` passed the Run Marker test.
- Generated the exact deferred record using Python hashlib SHA-256 over both source files and indexed it with owner 0450. No safe verdict or live observation is claimed.
- `git diff --quiet HEAD -- .claude/settings.json` exited 0; this Task leaves settings untouched.

The first checks encountered a read-only default Go cache; using a disposable cache resolved that environment issue. An initial whole-package run detected concurrent documentation writes through suiteguard; the subsequent whole-package run held sources stable and passed. Declared Verification is reserved for the Daemon. Task status remains unchanged.

## Carry-forward provenance

- Source Run: `run_20261213T021634Z_6dc14da1a11996d0`
- Source commit: `d438c6f53b735b2d3252a88c8b989ac7dadf0974`
