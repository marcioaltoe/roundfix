---
task: task_21
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: test
complexity: high
verification: independent
---

# Task 21: Validate native tool paths and final diffs in the Run Exemption Proof

## Overview

The pinned adapter can refine a successful native call with a final diff. The collector currently rejects that event and rejects legitimate filesystem paths as invalid identifiers. Correct the hermetic evidence check and refresh its source digest. The live verdict stays deferred.

## Requirements

1. MUST address Codex Correction Review findings `3dd92fbf:F3` and `3dd92fbf:F4` of 2026-12-13 under decision 144. The earlier `f75cf91b:F3` disposition at `79563739` stands. Keep edits within the two existing interfaces in Context. Preserve the runner, adapter pin, live test body, all existing controls and the activation hold. Keep `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset. Use inert disposable fixtures. Start no Claude session and access no network, credentials or real settings.
2. MUST exercise `hookProofOutcome` through the existing stream decoder and Run Event construction. Require a successful session with `end_turn`, no runner error, permission refusal or transport anomaly. Cross-check structured agent events against their JSON-RPC envelopes for Run, ACP session, tool call ID, kind and state. Preserve identifier validation. Require exactly one native `Write` or `Edit`, one start, a known `rawInput.file_path` at start or by same-call refinement before success, then one explicit `completed`. Retain known facts across omissions. Every started call must complete successfully.
3. MUST accept the pinned 0.84.0 PostToolUse `tool_call_update` after success on the same identity with status absent and a final `content` array containing a `diff`. Require the diff's `path` to resolve to the established target and `newText` to agree exactly with the prompted bytes. The update cannot establish, change or repair identity, tool, path, body or completion. Keep the existing rejection of repeated input after completion.
4. MUST parse input, location and diff paths as filesystem paths. Resolve relative paths against the disposable directory and require agreement with its exact `prompted.txt`. Accept literal Unix brackets and native Windows separators. Reject missing required evidence and supplied empty, null, malformed, redacted or conflicting fields. Neither a matching basename nor locations establish the target.
5. MUST require a regular target containing exactly the five bytes `proof` without a newline before interpreting `hook-probe`. Return `marker-seen` for a regular probe containing exactly the Run Marker and `hooks-not-loaded` for genuine absence. Any other case is inconclusive with an error and no outcome. Keep payloads, contents and secrets out of diagnostics.
6. MUST recompute SHA-256 from the final collector source and replace the `candidate: sha256:` value in the [indexed nine-line record](references/run-exemption-proof.md). Compare every other byte with the reviewed record at `3dd92fbf`. Independently hash the unchanged runner. Preserve the index, Tasks 06, 15 and 16 history, Supervisor, literal command as data, local outcomes, prior quota failure, decision, retry terms and `verdict: deferred`. Record the prior revision and digest and both measured hashes in the Result.

## Subtasks

- [ ] Reproduce each finding separately before repair. Record commands, exits and observations by reviewed head and finding. Keep a plain path without a late diff as the successful control.
- [ ] Add the final-diff matrix beside the pinned renderer tests. Mutate envelopes and normalized events independently. Exercise both native tools and both probe outcomes with and without the final diff.
- [ ] Exercise paths separately from identifiers. Record which parser cases, host observations and cross-builds actually ran. Refresh the digest after the last source edit.
- [ ] Recheck Task 06 locally with opt-in unset. Require `TestTheHookProbeSettingsHoldAWriteEditHandler` and `TestHookAuthoringWriteLetsARunThrough` to pass and `TestAClaudeAgentSessionHookSeesTheRunMarker` to skip explicitly. Never run the stored retry command.

## Acceptance Criteria

- [ ] `TestHookProofAcceptsPostToolUseDiff/compatible` preserves both outcomes for full input and same-ID pre-completion path refinement. In `conflicts`, reject any late status (including empty or null), second result, reopened or failed state, error, arbitrary update, repeated input instead of a diff, conflicting path or text, wrong identity, relabeling or ambiguity. A matching diff cannot rescue missing or out-of-order start, path or completion.
- [ ] `TestHookProofValidatesNativePaths/brackets` exercises a disposable `[fixture]` directory with absolute and relative targets. In `windows`, test parsing an absolute drive path with backslashes on every host and exact native resolution on Windows. In `conflicts`, reject a different directory with the same basename, conflicting locations or diff, malformed and redacted paths and invalid IDs. Exercise path validation without a late diff as well. Distinguish parser evidence and compilation from native Windows execution, which the review did not observe.
- [ ] Keep `TestHookProofRequiresNativeToolEvidence` and `TestHookProofAcceptsPinnedRendererUpdates`, including `after_completion`. Even a correct marker cannot rescue shell, summary or raw-only evidence, duplicate calls, incomplete or unsuccessful sessions, missing or nonregular targets, wrong bytes or a trailing newline. Empty, incorrect, nonregular and dangling probes fail.
- [ ] Both source hashes match the indexed record. The candidate digest changes and all other record bytes survive. All three live cases stay unobserved. The Supervisor retains the real proof from 2026-12-14 BRT onward regardless of migration and preserving ongoing Runs. No fixture establishes safety, lifts deferral or authorizes activation or release.

## Context

- interface: `internal/agent/claude_hook_proof_test.go`
- interface: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/run-exemption-proof.md`
- instruction: `internal/agent/acp_stream.go`
- instruction: `internal/agent/event.go`
- instruction: `internal/agent/acpx_runner.go`
- instruction: `internal/cli/hook_test.go`
- instruction: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/_index.md`
- instruction: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/repository-activation.md`

## Consumers

- Native tool evidence and collector provenance — consumers: `./internal/agent`

## Verification

- `unset ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF || exit 1; f="$(mktemp)" || exit 1; trap 'rm -f "$f"' 0; go test -count=1 -v ./internal/agent -run '^(TestHookProofAcceptsPostToolUseDiff|TestHookProofAcceptsPinnedRendererUpdates|TestHookProofRequiresNativeToolEvidence)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestHookProofAcceptsPostToolUseDiff TestHookProofAcceptsPinnedRendererUpdates TestHookProofRequiresNativeToolEvidence TestHookProofAcceptsPostToolUseDiff/compatible TestHookProofAcceptsPostToolUseDiff/conflicts; do grep -qE "^[[:space:]]*--- PASS: $t " "$f" || { cat "$f"; echo "missing PASS for $t" >&2; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }` — Require compatible refinements, conflicting evidence and the original native and renderer controls to pass.
- `unset ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF || exit 1; f="$(mktemp)" || exit 1; trap 'rm -f "$f"' 0; expected="$(mktemp)" || exit 1; trap 'rm -f "$f" "$expected"' 0; go test -count=1 -v ./internal/agent -run '^(TestHookProofValidatesNativePaths|TestTheHookProbeSettingsHoldAWriteEditHandler)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestHookProofValidatesNativePaths TestTheHookProbeSettingsHoldAWriteEditHandler TestHookProofValidatesNativePaths/brackets TestHookProofValidatesNativePaths/windows TestHookProofValidatesNativePaths/conflicts; do grep -qE "^[[:space:]]*--- PASS: $t " "$f" || { cat "$f"; echo "missing PASS for $t" >&2; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }; d=docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references; r="$d/run-exemption-proof.md"; src=internal/agent/claude_hook_proof_test.go; runner=internal/agent/acpx_runner.go; rev=3dd92fbf2891eca61e2ffcba231419d539af1471; git show "$rev:$r" > "$f" || exit 1; c="$(shasum -a 256 < "$src")" || exit 1; a="$(shasum -a 256 < "$runner")" || exit 1; grep -qxF "runner: sha256:${a%% *}" "$f" && grep -qxF 'verdict: deferred' "$f" && grep -qxF '| docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/task_06.md | reference | 0450 | 2026-12-13 | run-exemption-proof.md |' "$d/_index.md" || exit 1; sed "s/^candidate: sha256:.*/candidate: sha256:${c%% *}/" "$f" > "$expected" || exit 1; cmp "$expected" "$r" || exit 1; awk -v digest="${c%% *}" '/^candidate: sha256:/ {changed=($0 != "candidate: sha256:" digest)} END {exit !changed}' "$f"` — Require host-independent parsing, host path checks and probe settings to pass. Compare the exact deferred record to its predecessor with the measured collector digest substituted.

## References

- [PRD](_prd.md) → User Story 5, Core Feature 10, Verification and activation under the 2026-12-12 decision.
- [TechSpec](_techspec.md) → Hermetic Run Exemption Proof collector (Task 21), Regression evidence for Tasks 20 and 21, Decision 144 scope and finding identities, Build Order step 9 and Live evidence and pending activation.
- [Task 06](task_06.md) → Requirements and Rehearsal Cases. [Task 15](task_15.md) → Requirements 1–3. [Task 16](task_16.md) → Native tool evidence. [Pending activation](references/repository-activation.md).


## Result

Skills loaded: implement-task, coding-guidelines, golang-testing, testing-boss, systematic-debugging, no-workarounds, evidence-gate, tech-writer.

Implemented the bounded collector repair for decision 144, findings `3dd92fbf:F3` and `3dd92fbf:F4` (2026-12-13). The earlier `f75cf91b:F3` disposition at `79563739` stands. Status remains Daemon-owned. The only initial worktree change was this Task's `pending` → `in_progress` status, which this turn preserved.

Reproduction before collector repair:

- Run HEAD `0f34f7d327899eff574fcddf70029c7e3e76d82f` had collector bytes identical to reviewed head `3dd92fbf2891eca61e2ffcba231419d539af1471` (checked with `git show` and byte comparison).
- F3: `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOPROXY=off go test ./internal/agent -run '^TestHookProofAcceptsPostToolUseDiff/compatible$' -count=1` exited 1. All eight late-diff variants failed; plain paths without late diffs remained successful controls.
- F4: `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOPROXY=off go test ./internal/agent -run '^TestHookProofValidatesNativePaths/brackets$' -count=1` exited 1. Absolute and relative bracket-containing paths failed independently of F3, including cases without a late diff.

Implementation and acceptance evidence:

- `TestHookProofAcceptsPostToolUseDiff/compatible` exercises Write and Edit, both probe outcomes, full input and pre-completion same-call path refinement, with and without the final diff. Fixtures use the existing stream decoder and Run Event construction. `conflicts` independently mutates envelopes and normalized events and covers late status (completed, reopened, failed, empty, null), repeated input, repeated results/diffs, errors, arbitrary updates, path/text conflicts, relabeling and wrong identities. Missing/out-of-order lifecycle evidence cannot be repaired by a diff; an incomplete additional call remains inconclusive.
- The collector retains prior facts across omissions, keeps identifier validation, and parses input, locations and diff paths separately. It accepts one corroborating status-free final diff only after established native success. Supplied body evidence must agree with the exact prompted bytes; late input cannot establish or repair it.
- `TestHookProofValidatesNativePaths/brackets` exercises literal `[fixture]` directories with absolute and relative input, location and diff paths. `windows` parses an absolute drive path with backslashes on every host and runs exact native resolution only on Windows. This turn observed Linux/amd64 execution and successful Windows/amd64 test-binary cross-compilation, not native Windows execution. `conflicts` covers different directories sharing the basename, location conflicts and malformed, redacted, null and empty paths with and without a diff. Existing invalid-ID controls remain.
- Original `TestHookProofRequiresNativeToolEvidence` and `TestHookProofAcceptsPinnedRendererUpdates`, including `after_completion`, remain. Additional target/probe fixtures cover missing, nonregular, symlink/dangling, empty, incorrect and trailing-newline cases. Rejection yields an error and no outcome; diagnostics omit evidence payloads and file contents.

Checks after the last source edit:

- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOPROXY=off go test ./internal/agent -count=1` exited 0 (8.688s).
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOPROXY=off GOCACHE=/tmp/task21-go-cache go test ./internal/agent -count=1 -v` exited 0 (8.401s). All new and retained collector tests passed; `TestTheHookProbeSettingsHoldAWriteEditHandler` passed and `TestAClaudeAgentSessionHookSeesTheRunMarker` explicitly skipped with the opt-in unset. Output: `/tmp/task21-agent-final.log`.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOPROXY=off GOOS=windows GOARCH=amd64 go test -c -o /tmp/task21-agent-windows.test.exe ./internal/agent` exited 0. This proves compilation only.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOPROXY=off GOCACHE=/tmp/task21-go-cache go test ./internal/cli -count=1` exited 1 (468.775s): the test body printed PASS, then suiteguard reported `repository boundary violated` / `modified: docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/task_21.md`. Cause: this turn wrote the Task Result while that additional whole-package run was active. This is not a passing package check. No CLI source or test changed; the required named Run Marker check below passed separately. Output: `/tmp/task21-cli.log`.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOPROXY=off GOCACHE=/tmp/task21-go-cache go test ./internal/cli -count=1 -v -run '^TestHookAuthoringWriteLetsARunThrough$'` exited 0 (1.406s), with explicit PASS for the named test and no boundary violation. Output: `/tmp/task21-run-marker.log`.
- Initial CLI and subsequent focused agent invocations using the host cache stopped with `read-only file system` during package setup; subsequent checks use the disposable cache above. A preliminary focused matrix exposed two malformed JSON-field fixtures rejected by the decoder itself; those now mutate the envelope independently of the normalized event to exercise the collector's own rejection.
- `git diff --check` exited 0. No authored Verification command, repository Verification or stored live retry command was run.

Provenance refresh after the last collector source edit:

- Prior record revision: `3dd92fbf2891eca61e2ffcba231419d539af1471`.
- Prior candidate SHA-256: `679a690349e7e7dd412d0beed023678f0ddfff87ec13a0ef0abc84887f7f5f01`.
- Measured final candidate SHA-256: `31e72e4c50cd26ed6ec6fa20dd01fbf86ad65e889fba67c4766ea655451aeb97`.
- Independently measured unchanged runner SHA-256: `f81e78142699266c5a1b7ea967f06857aefe29ae253b93d5b6108e2969bbe825`.
- A Python `hashlib.sha256` refresh read final source bytes and replaced only the candidate line in the reviewed nine-line record. Exact byte comparison after reversing that substitution passed; the runner hash agrees with the reviewed record. Separate byte comparisons confirm the live test body, runner and index are unchanged. Tasks 06, 15 and 16, the Supervisor owner, literal command as data, local outcomes, prior quota failure, decision, retry terms and `verdict: deferred` are preserved.

All three live cases remain unobserved. No Claude session, network, credentials or real settings were accessed. The Supervisor retains the real successful Run Exemption Proof from 2026-12-14 BRT onward regardless of migration and preserving ongoing Runs. These fixtures establish neither safety nor authority to lift deferral, activate or release. Handback leaves the declared Verification and Task settlement to the Daemon.
