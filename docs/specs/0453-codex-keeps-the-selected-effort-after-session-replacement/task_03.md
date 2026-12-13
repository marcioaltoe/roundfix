---
task: task_03
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
status: completed
type: backend
complexity: high
---

# Task 03: Correct invocation-local selection proof

## Overview

Correct F1–F3 together in the settled Task 01 implementation: bind proof to the established lifecycle generation, preserve original failures, and reject malformed recognized proof data. Exercise the reviewed implementation's regression boundaries with hermetic observer and process-fixture tests.

## Requirements

1. MUST implement Interfaces 3–5 of the amended TechSpec. Establish identity and generation only from successful lifecycle acknowledgements; accept an option reply as proof only if its request and reply belong to the already established identity and current generation. Replacement invalidates the pair and pending old-generation replies, including when an ID is reused. A later matching snapshot cannot repair missing or contrary replacement proof.
2. MUST preserve original authentication, process, correlated prompt, provider and cancellation errors and diagnostics. Gate otherwise successful returns, including valid parsed nonzero-exit and read-only outcomes, on proof. Failure produces no applied receipt and never repeats submitted work; retain output and usage on post-submission proof failure.
3. MUST parse all relevant lifecycle, option and prompt typed fields before using any field as proof or to suppress failure. Malformed recognized parameters remain invalid even if an identity was decoded before the error; valid unrelated notifications remain unaffected.
4. MUST add hermetic regressions under top-level test name `TestCodexSelectionProofCorrection` or top-level test names beginning with that prefix. Cover the defects reviewed at `dd0e6730`: an option reply without established identity, a delayed prior-generation reply after replacement with apparently matching readback, original authentication/process failure and correlated prompt failure, and malformed recognized proof parameters retaining a decoded identity. Cover legitimate replacement with fresh complete replay, stable session, valid parsed nonzero and read-only outcomes, unrelated notifications, unchanged successful and cancellation behavior, observed selection, receipts and exact submitted-prompt counts. Unit observer and process fixture checks remain offline.
5. MUST confine implementation and test edits to the four existing eligible paths listed in Context. Do not require a Git history, a seed, live service or files outside the checkout to execute this Task. An independent reproduction author is running disposable overlay red controls on `dd0e6730`; preserve their evidence separately when available, without making access to that revision or their workspace a prerequisite for the Task's tests.

## Subtasks

- [ ] Correct identity and generation correlation and malformed-message handling.
- [ ] Preserve original failures and gate each otherwise successful outcome.
- [ ] Exercise negative and positive controls offline at observer and process boundaries.
- [ ] Run the named regression, existing selection matrix and full agent package checks.

## Acceptance Criteria

- [ ] Unknown identity and delayed old-generation replies cannot establish replacement proof, even with matching readback; a valid fresh replacement and stable session still succeed with the observed pair and prompted ID.
- [ ] Authentication/process and correlated prompt failures retain their original types and diagnostics; malformed recognized parameters with a decoded identity neither prove selection nor suppress failure. No failing case emits a receipt or repeats a submitted prompt.
- [ ] Valid parsed nonzero-exit and read-only outcomes follow the existing success behavior when proof is valid and cannot succeed with invalid proof. Unrelated notifications and existing cancellation behavior remain unchanged.
- [ ] Offline `TestCodexSelectionProofCorrection` prefix tests exercise these boundaries, the existing `TestCodexPromptSelection` passes, and the full agent package passes. Independent red-control evidence on `dd0e6730` is recorded separately when available; execution needs no historical checkout or external seed.

## Context

- interface: `internal/agent/codex_effort.go`
- interface: `internal/agent/codex_effort_test.go`
- interface: `internal/agent/acpx_runner.go`
- interface: `internal/agent/acpx_runner_test.go`

## Consumers

None. Existing runner and event contracts remain unchanged.

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' 0; go test -count=1 -v ./internal/agent > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -qE -- '^--- PASS: TestCodexSelectionProofCorrection[^ /]* ' "$f" || { printf '%s\n' 'Missing top-level PASS for TestCodexSelectionProofCorrection' >&2; exit 1; }; grep -q -- '^--- PASS: TestCodexPromptSelection ' "$f" || { printf '%s\n' 'Missing top-level PASS for TestCodexPromptSelection' >&2; exit 1; }` — expected: the full agent package passes with a top-level PASS for at least one correction test and for the existing selection matrix.

## References

- `_prd.md` → Goals 1 and 2, Core Features 1 and 2, Success Metrics 1 and 2
- `_techspec.md` → Interfaces 3–5, Testing Approach, Build Order 2, API Contracts
- [Measured replacement](measurement.md)

## Result

Skills loaded: implement-task, coding-guidelines, systematic-debugging, no-workarounds, golang-error-handling, golang-structs-interfaces, golang-testing, testing-boss, tech-writer, evidence-gate.

Implemented the bounded correction in `codex_effort.go`, `acpx_runner.go` and `codex_effort_test.go`. The pre-existing Task status change was preserved. No other Task, manifest, tooling, dependency or runtime configuration was edited.

- AC1: Successful lifecycle acknowledgements now establish identity and advance an invocation-local generation. Option requests retain their originating generation; unknown or stale replies cannot prove a pair, including after `session/new` reuses an ID. Only the first successful resume/load of the initial identity can retain its unchanged live snapshot. Observer and process cases `unknown`, `before-establishment`, `delayed`, `fresh`, `stable` and `load` cover rejection and fresh replay. Process snapshots deliberately report a matching final pair for negative replacement cases, which still cannot succeed.
- AC2: Typed lifecycle, option, prompt and relevant update fields are decoded before retaining identities or suppressing control failures. Tests cover readable IDs followed by malformed cwd, configId, prompt or response identity, null lifecycle replies, and malformed resume requests whose error must survive. Original infrastructure/authentication, correlated prompt and cancellation types and diagnostics are asserted. Selection-control rejections remain terminal selection errors with bounded diagnostics. Every process case asserts exactly one command and one submitted stdin prompt; every failure asserts zero applied receipts. Proof failures stay outside retry/fallback error types, retaining work and usage.
- AC3: The deferred proof gate covers ordinary success, parsed nonzero exits and read-only permission outcomes. Positive and invalid-proof versions exercise both exceptional success paths. Prompt error followed by a result, provider failure with a parsed result/nonzero exit, unrelated notifications, observed effort receipts and prompted IDs are checked. Original cancellation and unprepared-call behavior remain covered by the whole package.
- AC4: Added hermetic top-level `TestCodexSelectionProofCorrectionObserver` and `TestCodexSelectionProofCorrectionProcess`. They use checkout-local protocol fixtures and the existing local process harness, without Git history, seeds, services or host credentials.

Focused-check evidence:

- Before production edits, `GOCACHE=/tmp/roundfix-codex-go-cache go test ./internal/agent -run '^TestCodexSelectionProofCorrection' -count=1` reproduced the unknown-identity, delayed-generation, partial-decoding and original-error regressions on this Run's starting implementation (`54578e70`). The initial attempt using the default cache could not compile because that cache was read-only; subsequent checks used the writable temporary cache.
- `GOCACHE=/tmp/roundfix-codex-go-cache go test ./internal/agent -run '^TestCodex(SelectionProofCorrection|PromptSelection)' -count=1`: passed, including the existing selection matrix (13.028s). Additional receipt and submitted-stdin assertions were then included in the whole-package run.
- The first whole-package check exposed `TestProviderSystemErrorKeepsExistingExitPaths/read_only_refusal`: the new failure precedence had also affected unprepared calls. Scoped the new precedence to prepared Codex proofs and preserved the existing unprepared outcome.
- After the last implementation/test edit, `GOCACHE=/tmp/roundfix-codex-go-cache go test ./internal/agent -count=1`: passed, all tests selected (20.535s), including both correction tests, `TestCodexPromptSelection`, provider exit-path compatibility and existing cancellation tests.
- `git diff --check`: passed.

Independent red-control evidence: none supplied to this Run. The working-tree red reproduction above is separate evidence and is not presented as a reproduction on `dd0e6730`. The Supervisor can retain the independent author's overlay evidence separately when available; these tests do not depend on it.

The declared Verification command and repository Verification were left to the Daemon. No commit, push, pull request or cross-project message was made. Task status remains Daemon-owned.
