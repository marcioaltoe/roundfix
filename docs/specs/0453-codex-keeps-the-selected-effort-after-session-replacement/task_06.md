---
task: task_06
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
status: completed
type: docs
complexity: medium
---

# Task 06: Record incorporation evidence

## Overview

Record and audit the already imported correction under decision 202. The Supervisor fast-forwards the four tested commits before the Run; this task changes only this existing task file by adding the evidence section.

## Requirements

1. MUST add exactly one `## Incorporation Evidence` section to this file, containing the full ordered lineage `d57d21194f925c9953e239e298531388df0d5b62` → `195c9dc76d4b3015fbcaca27ba94b47896d36e70` → `8b7b43952980c3615c6a739750f146f5b07c4bdf` → `c77d05611e6a4004bc8cdb68e196dd265fa5327b` → `c6366516c818f4f9396b8d53cc929e0590c35ef8`. Record the lineage as five ordered lines `Commit <full object ID>`, starting with the base and ending with the imported head. Record exactly one line `Blob <full object ID> <path>` for each of the five imported files, using actual Git blob IDs. Record the audit of direct ancestry, exact commit span and changed-path scope and equivalence of each blob to worktree bytes.
2. MUST run the focused versioned offline runner and CLI controls below. Preserve all previous task records and reports. Make no code, test, configuration or contract changes, use no real provider, and do not reapply commits. The Supervisor owns incorporation and the post-QA independent 32-case F2 and older matrices.

## Subtasks

- [ ] Audit the ordered lineage, exact span and five paths and record their actual blob IDs and byte equivalence in the evidence section.
- [ ] Run the focused versioned controls and record their outcomes in that section.

## Acceptance Criteria

- [ ] The evidence section records the full lineage and five correctly formatted blob lines; Git ancestry, exact four-commit span, changed paths and worktree bytes match the imported head.
- [ ] Each named versioned agent and CLI test reports a top-level PASS with `-count=1`, including terminal normal, resumed/late prompt, P3 overflow, controls, macro and normal size/precedence.

## Consumers

None. Existing runner and event contracts remain unchanged.

## Verification

Run this single command from the repository root; it fails before the evidence section exists and passes only with the required evidence and controls:

- `set -eu; spec=docs/specs/0453-codex-keeps-the-selected-effort-after-session-replacement/task_06.md; base=d57d21194f925c9953e239e298531388df0d5b62; head=c6366516c818f4f9396b8d53cc929e0590c35ef8; expected='195c9dc76d4b3015fbcaca27ba94b47896d36e70 8b7b43952980c3615c6a739750f146f5b07c4bdf c77d05611e6a4004bc8cdb68e196dd265fa5327b c6366516c818f4f9396b8d53cc929e0590c35ef8'; actual="$(git rev-list --reverse --first-parent "$base..$head")"; actual="$(printf '%s\n' "$actual" | tr '\n' ' ')"; actual="${actual% }"; test "$actual" = "$expected"; parent=$base; for commit in $expected; do test "$(git rev-list --parents -n 1 "$commit")" = "$commit $parent"; parent=$commit; done; git merge-base --is-ancestor "$head" HEAD; paths='internal/agent/acpx_runner.go internal/agent/codex_effort_test.go internal/cli/implement_test.go internal/cli/review.go internal/cli/review_selection_retry_test.go'; changed="$(git diff --name-only "$base" "$head")"; changed="$(printf '%s\n' "$changed" | tr '\n' ' ')"; test "${changed% }" = "$paths"; test "$(grep -c '^## Incorporation Evidence$' "$spec")" = 1; f="$(mktemp)"; evidence="$(mktemp)"; trap 'rm -f "$f" "$evidence"' 0; awk '/^## Incorporation Evidence$/ {inside=1; next} inside && /^## / {exit} inside {print}' "$spec" > "$evidence"; test "$(grep -c '^Blob ' "$evidence")" = 5; test "$(grep '^Commit ' "$evidence")" = "$(printf 'Commit %s\n' "$base" $expected)"; for path in $paths; do blob="$(git rev-parse "$head:$path")"; test "$(git hash-object "$path")" = "$blob"; grep -Fx "Blob $blob $path" "$evidence" >/dev/null; done; go test -count=1 -v ./internal/agent -run '^(TestCodexPromptSelection|TestCodexSelectionProofCorrectionObserver|TestCodexSelectionProofCorrectionProcess|TestCodexSelectionSecondRecoveryObserver|TestCodexSelectionSecondRecoveryProcess|TestCodexSelectionThirdRecoveryOutcomes|TestCodexSelectionThirdRecoveryRejections|TestCodexSelectionThirdRecoveryPermissionBoundaries|TestCodexSelectionThirdRecoveryContextCancellation|TestTerminalPromptErrorPreservesFailureChain|TestCodexTerminalOptionRejectionPromptFact)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for name in TestCodexPromptSelection TestCodexSelectionProofCorrectionObserver TestCodexSelectionProofCorrectionProcess TestCodexSelectionSecondRecoveryObserver TestCodexSelectionSecondRecoveryProcess TestCodexSelectionThirdRecoveryOutcomes TestCodexSelectionThirdRecoveryRejections TestCodexSelectionThirdRecoveryPermissionBoundaries TestCodexSelectionThirdRecoveryContextCancellation TestTerminalPromptErrorPreservesFailureChain TestCodexTerminalOptionRejectionPromptFact; do grep -F -- "--- PASS: $name " "$f" >/dev/null || { cat "$f"; exit 1; }; done; go test -count=1 -v ./internal/cli -run '^(TestReviewTerminalOptionRejectionRetainsAttempt|TestReviewTerminalOptionRejectionPreservesDiagnosticsWithPromptTooLong|TestReviewTerminalOptionRejectionDuringPreparation|TestReviewTerminalMetadataIsIndependentOfDiagnostics|TestReviewRetriesASelectionFailureBeforeThePromptOnce|TestReviewRetriesAPromptProcessThatFailedBeforeSessionPrompt|TestReviewNeverRetriesAfterSessionPromptWasSent|TestReviewActivatesTheFallbackAfterTheRetryFails|TestReviewBlocksAfterTheRetryFailsWithoutFallback|TestReviewDoesNotRetryAGenericPreparationError|TestReviewRoundTwoRetriesAResumedPromptBeforeSessionPrompt|TestReviewSelectionRetryStopsOnCancellationOrUnplacedPromptFailure|TestReviewSelectionRetryBudgetSpansPreparationAndPrompt|TestReviewFailureAfterRetryDoesNotActivateFallbackAfterPrompt|TestReviewPreviousSelectionRetryDoesNotSuffixUnretriedFallbackFailure|TestAgentSelectionProfilesMacro|TestReviewCommandNamesAPromptThatIsTooLong|TestReviewPromptTooLongKeepsFailurePrecedence)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for name in TestReviewTerminalOptionRejectionRetainsAttempt TestReviewTerminalOptionRejectionPreservesDiagnosticsWithPromptTooLong TestReviewTerminalOptionRejectionDuringPreparation TestReviewTerminalMetadataIsIndependentOfDiagnostics TestReviewRetriesASelectionFailureBeforeThePromptOnce TestReviewRetriesAPromptProcessThatFailedBeforeSessionPrompt TestReviewNeverRetriesAfterSessionPromptWasSent TestReviewActivatesTheFallbackAfterTheRetryFails TestReviewBlocksAfterTheRetryFailsWithoutFallback TestReviewDoesNotRetryAGenericPreparationError TestReviewRoundTwoRetriesAResumedPromptBeforeSessionPrompt TestReviewSelectionRetryStopsOnCancellationOrUnplacedPromptFailure TestReviewSelectionRetryBudgetSpansPreparationAndPrompt TestReviewFailureAfterRetryDoesNotActivateFallbackAfterPrompt TestReviewPreviousSelectionRetryDoesNotSuffixUnretriedFallbackFailure TestAgentSelectionProfilesMacro TestReviewCommandNamesAPromptThatIsTooLong TestReviewPromptTooLongKeepsFailurePrecedence; do grep -F -- "--- PASS: $name " "$f" >/dev/null || { cat "$f"; exit 1; }; done` — expected: the evidence and all named tests pass.

## References

- `_prd.md` → Goals 1 and 2, Core Features 1 and 2, Success Metrics 1 and 2
- `_techspec.md` → Interfaces 3–7, Testing Approach, Build Order 6–7, API Contracts
- [Measured replacement](measurement.md)

## Incorporation Evidence

Commit d57d21194f925c9953e239e298531388df0d5b62
Commit 195c9dc76d4b3015fbcaca27ba94b47896d36e70
Commit 8b7b43952980c3615c6a739750f146f5b07c4bdf
Commit c77d05611e6a4004bc8cdb68e196dd265fa5327b
Commit c6366516c818f4f9396b8d53cc929e0590c35ef8

Blob decd8d98421eceb476ac12607f06fe5ca632fe51 internal/agent/acpx_runner.go
Blob 58a2d0fcc72546f40f2eb9c2cdb61529d5f593db internal/agent/codex_effort_test.go
Blob 8e56fdfeed20efbac5b20796e1fbb04a96c52426 internal/cli/implement_test.go
Blob 8f20c478220971c145e3a6150d4e6963b53ae3e5 internal/cli/review.go
Blob bdb4c5df9fffe2ba0a1a084d15f0826f794db305 internal/cli/review_selection_retry_test.go

`git rev-list --reverse --parents` showed exactly the four commits above after the base, each with the preceding commit as its sole parent. `git merge-base --is-ancestor` confirmed the imported head is an ancestor of HEAD. `git diff --name-only` across the base and imported head returned exactly the five paths above. For each path, `git rev-parse` at the imported head and `git hash-object` on the worktree returned the same blob ID.

The focused versioned offline controls ran with `go test -count=1 -v` and the named test filters in Verification: all 11 agent tests and all 18 CLI tests reported top-level PASS, and both package invocations exited 0. These include the terminal, resumed and late prompt, P3 overflow, control, macro, and prompt size and precedence cases. No real provider was used.

## Result

Skills loaded: implement-task, evidence-gate, tech-writer

- Lineage and scope: the direct-parent audit, ancestor check, changed-path comparison, and five worktree blob comparisons matched the required imported head, as recorded above.
- Controls: the focused agent and CLI invocations with `-count=1` passed every named top-level test. Initial sandbox runs could not write the configured Go cache; the retry used access to that cache. An initial CLI run reported all named tests passing but failed the suite guard because this record changed during the run; the subsequent unchanged-worktree run exited 0.
- The Daemon owns the declared Verification command and Task status.
