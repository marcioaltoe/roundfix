---
task: task_16
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: test
complexity: high
verification: independent
---

# Task 16: Check the Baseline rule version and native tool evidence

## Overview

The clause test still expects version 1 after Task 15 raised the rule to version 2. The dormant Run Exemption Proof also rejects a native write when the pinned adapter sends its path after the start. Correct both checks locally and preserve the deferred verdict.

## Requirements

1. MUST address Codex round 2 findings F1 and F2 of 2026-12-13 at head `f75cf91b3335c5a56b46aff62a4a906a62968312` (review-f75cf91b.json).
2. MUST correct F1, the scope omission recorded on 2026-12-13 in the Task 15 Result and `delivery-event-X5ELFI` at `b2fe42c3`. In `TestTheSpecWorkflowModuleCarriesTheOpenAuthoringQuestionClauses/the_rule`, change only the expected version from `float64(1)` to `float64(2)`. Keep the exact comparison independent of the value read from the Baseline module. Preserve every other assertion and diagnostic.
3. MUST address F2 in `hookProofOutcome`, shared by the hermetic and opt-in checks. Follow the supplied [pinned v0.84.0 renderer, lines 152–217](https://github.com/agentclientprotocol/claude-agent-acp/blob/v0.84.0/src/tool-calls/renderer.ts#L152-L217). Read structured agent Run Events carrying JSON-RPC `session/update`. A `tool_call` starts with a usable `toolCallId` and native `_meta.claudeCode.toolName` of `Write` or `Edit`. Input can be incomplete. Accept `rawInput.file_path` at start or in a later `tool_call_update` for that same Run, ACP session and call. A refinement can omit status and repeated metadata. Retain known facts across omissions. Require the path before an explicit, ordered `completed` result on that call.
4. MUST validate supplied fields against each other and the event kind, Run ID, ToolID and ToolState. Distinguish absent interim fields from malformed, empty, redacted or contradictory evidence. Never infer success from an omitted status. Reject errors, failed or incomplete sessions or calls, conflicting paths or locations, mismatched identities, relabeling, ambiguous calls and missing start, path or completion. Neither raw logs, titles, generic labels, shell activity, prose nor an existing file can establish a native write.
5. MUST resolve relative paths within the disposable directory. Require exactly its `prompted.txt` with bytes `proof` and Task 15's successful session checks before interpreting `hook-probe`. Require the exact marker for `marker-seen` or a genuinely absent probe for `hooks-not-loaded`. Keep diagnostics free of payloads, file contents and secrets. Preserve Task 06's opt-in switch, runner, adapter pin, model, effort, access policy, confinement, cancellation and cleanup. Keep `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset. No live Claude, network lookup, dependency, runner, Baseline, derived file, grant or activation change.
6. MUST refresh the `candidate` SHA-256 in the [indexed record](references/run-exemption-proof.md) from the final test bytes and preserve every other byte. Follow Task 15 Requirement 3 for provenance. Cite the prior Git revision and former digest in the Result and retain the original Task 06 history. The weekly quota failure describes the prior attempt. Preserve the Task 06 index row, unchanged runner digest, Supervisor, literal retry command as data, local outcomes, dated decision, retry terms and `verdict: deferred`. Leave the [activation plan](references/repository-activation.md) unchanged and all three live cases unobserved.

## Subtasks

- [ ] Reproduce the rule mismatch and make the one-line expectation change.
- [ ] Add `TestHookProofAcceptsPinnedRendererUpdates` beside the existing evidence test. Pass inert start, refinement and result envelopes through the existing stream decoder and Run Event construction. Record the failure before repairing the parser.
- [ ] Exercise both native tools and probe outcomes, reuse the negative cases and refresh the record from the measured digest.

## Acceptance Criteria

- [ ] The Baseline test diff changes only the expected version literal. The named test and `the_rule` pass without skips and still check coverage, clause identities and enforcement, ordering, profile requirements and guidance.
- [ ] The new regression accepts a pathless start, same-ID path refinement with no status and successful result without repeated input. The original complete-input sequence still passes. Removing the path or completion, changing identity or bytes, or introducing a conflict or error leaves proof inconclusive even with a matching marker.
- [ ] Only `TestAClaudeAgentSessionHookSeesTheRunMarker` skips for unset opt-in. The nine-line record matches both hashes and differs from its predecessor only on the candidate line. Fixtures confer no live safety or activation evidence.

## Context

- interface: `internal/baseline/open_authoring_question_clauses_test.go`
- interface: `internal/agent/claude_hook_proof_test.go`
- interface: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/run-exemption-proof.md`
- instruction: `internal/agent/acp_stream.go`
- instruction: `internal/agent/event.go`
- instruction: `internal/agent/acpx_runner.go`
- instruction: `internal/agent/agent_test.go`
- instruction: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/_index.md`
- instruction: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/repository-activation.md`

## Consumers

- Rule version assertion — consumers: `./internal/baseline`
- Native tool evidence — consumers: `./internal/agent`

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/baseline -run '^TestTheSpecWorkflowModuleCarriesTheOpenAuthoringQuestionClauses$' > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -qF -- "--- PASS: TestTheSpecWorkflowModuleCarriesTheOpenAuthoringQuestionClauses " "$f" && grep -qF -- "--- PASS: TestTheSpecWorkflowModuleCarriesTheOpenAuthoringQuestionClauses/the_rule " "$f" && awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }` — The clause test and its rule metadata check pass without skips.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/agent -run '^(TestHookProofAcceptsPinnedRendererUpdates|TestHookProofRequiresNativeToolEvidence|TestTheHookProbeSettingsHoldAWriteEditHandler|TestAClaudeAgentSessionHookSeesTheRunMarker)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestHookProofAcceptsPinnedRendererUpdates TestHookProofRequiresNativeToolEvidence TestTheHookProbeSettingsHoldAWriteEditHandler; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; grep -qF -- "--- SKIP: TestAClaudeAgentSessionHookSeesTheRunMarker " "$f" && awk '/--- SKIP:/ {n++} END {exit n!=1}' "$f" || { cat "$f"; exit 1; }; d=docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references; r="$d/run-exemption-proof.md"; test -s "$r" || exit 1; grep -Fxq -- '| docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/task_06.md | reference | 0450 | 2026-12-13 | run-exemption-proof.md |' "$d/_index.md" || exit 1; t="$(shasum -a 256 < internal/agent/claude_hook_proof_test.go)" || exit 1; a="$(shasum -a 256 < internal/agent/acpx_runner.go)" || exit 1; printf '%s\n' "verdict: deferred" "owner: Supervisor" "candidate: sha256:${t%% *}" "runner: sha256:${a%% *}" "command: ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1 go test -count=1 -v ./internal/agent -run '^TestAClaudeAgentSessionHookSeesTheRunMarker$'" "local: probe settings PASS, opt-in test SKIP, Run Marker PASS" "prior attempt: weekly quota exhausted before prompted file verification" "decision: Marcio 2026-12-12 22:25 BRT" "retry: no earlier than 2026-12-14 BRT, use the available environment regardless of migration status and preserve ongoing Runs" | cmp - "$r"` — The pinned sequence, native evidence and settings pass. Only the opt-in proof skips. The index and exact deferred record match both source digests.

## References

- `task_06.md` → Requirements and Rehearsal Cases. `task_15.md` → Requirements 1–5, 10 and Result.
- `_prd.md` → User Story 5, Core Features 10 and 22, Verification and activation under the 2026-12-12 decision.
- `_techspec.md` → Build Order steps 4 and 6, Testing Approach, Final QA in Task 12 and Live evidence and pending activation.

## Result

Skills loaded: implement-task, coding-guidelines, golang-testing, testing-boss, systematic-debugging, no-workarounds, evidence-gate, tech-writer, golang-structs-interfaces.

- F1: reproduced the independent rule-version mismatch with `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test ./internal/baseline -run 'TestTheSpecWorkflowModuleCarriesTheOpenAuthoringQuestionClauses/the_rule' -count=1` (exit 1, expected version 1 against module version 2). Changed only `float64(1)` to `float64(2)` in the Baseline test. A byte comparison against HEAD confirms every other assertion and diagnostic is preserved.
- F2: added `TestHookProofAcceptsPinnedRendererUpdates` alongside the original evidence test. Its inert JSON-RPC envelopes pass through `streamUpdateFromSessionUpdatePayload` and `newAgentRunEvent`. Before the parser repair, `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test ./internal/agent -run '^TestHookProofAcceptsPinnedRendererUpdates$' -count=1` exited 1 in all four Write/Edit and absent/marker cases. After repair, `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test ./internal/agent -run '^TestHookProof' -count=1` passed.
- The shared proof check now retains a native call's identity and validated target across omitted input, metadata and interim status. It requires an explicit completion after the path, validates payload identity and lifecycle against Run Event fields, rejects incomplete or conflicting calls, relabeling, malformed/empty/redacted supplied evidence and explicit errors, and never derives success from an omitted status. The original complete-input test remains intact. The new regression exercises missing start/path/completion, ordering, ambiguous calls, identity/state/kind mismatches, malformed refinements, path/location conflicts, errors and wrong bytes. Both native tools and both probe outcomes are exercised. Regular-file checks reject a dangling probe as absent. Diagnostics contain no payload or file contents.
- The live test and settings bytes before `hookProofOutcome` are byte-identical to HEAD. Its opt-in switch, runner, adapter pin, model, effort, access policy, confinement, cancellation and cleanup are preserved. No live Claude invocation, network lookup, dependency, grant, Baseline source/derived file or activation change was made.
- Record provenance: Git revision `b2fe42c3bddb1af9da028f0475e23fc25944814a` preserves the preceding nine-line record and candidate digest `sha256:cf6b3c8c840340fdd48539565999cb97883e526df52642a8f78684d6457aea3b`. The Task 06 history remains preserved at `39de62beb953e1b18609a7efb865e85431540142`, with original candidate `sha256:ad63d26f3b4a659af4c9e83e9c241314b249fa0d57ba80557f36ce1a8510ff6f`. The weekly quota failure describes that prior attempt. A Python SHA-256/byte comparison refreshed only the candidate line to `sha256:679a690349e7e7dd412d0beed023678f0ddfff87ec13a0ef0abc84887f7f5f01`; the runner digest, Task 06 index row, all other record bytes and activation plan are unchanged. The owner, command as data, local outcomes, dated decision, retry terms and `verdict: deferred` remain intact. All three live cases remain unobserved; fixtures confer no live safety or activation evidence.

- Whole affected units after the final implementation edit: `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/roundfix-task16-go-cache go test -count=1 -v ./internal/agent ./internal/baseline` (output captured in `/tmp/task16-packages-final.log`) ran both packages whole. Agent PASS (14.533s); Baseline exit 1 (60.591s), with five failures outside the changed assertion: `TestProfileDraftPlanIncludesCanonicalRepositoryProfile`, `TestCrossClonePlanAcceptsMatchingIdentityAndPreimages`, `TestApplyCrossClone`, and `TestBaselineReleaseGate/cross-clone_apply` report stale `.agents/skills/context7/SKILL.md` preimages; `TestRelocationCitationsLeaveApplyUnchanged` reports differing applied trees at `history_citation_plan_test.go:117`. These sources were not changed. Follow-up for the Supervisor: investigate these package failures separately from Task 16. The first whole-package attempt using the default cache could not set up Baseline because `/home/dev/.cache/go-build` was read-only; moving only the build cache to `/tmp` allowed the package to execute.
- Acceptance evidence from the final whole-package log: `TestHookProofAcceptsPinnedRendererUpdates`, `TestHookProofRequiresNativeToolEvidence` and `TestTheHookProbeSettingsHoldAWriteEditHandler` PASS; only `TestAClaudeAgentSessionHookSeesTheRunMarker` SKIP among these four hook checks, due to unset opt-in. `TestTheSpecWorkflowModuleCarriesTheOpenAuthoringQuestionClauses`, `the_rule` and every remaining clause subtest PASS without skips. Python log assertions confirmed those outcomes. SHA-256 and byte comparisons confirmed the final test digest, unchanged runner digest, exact nine-line candidate-only record update, unchanged index and activation plan, and preserved live runner/settings code. `git diff --check` passed.
- The Task arrived with a Daemon-owned status change already present. This turn preserves `status: in_progress`, leaves every checkbox and the Task Graph unchanged, and records implementation evidence here for Daemon settlement. Declared Verification and repository Verification were not run; no commit, push, pull request or cross-project message was made.
