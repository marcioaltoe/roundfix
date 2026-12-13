---
task: task_21
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: pending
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
