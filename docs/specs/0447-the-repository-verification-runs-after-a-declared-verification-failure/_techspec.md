---
spec: 0447-the-repository-verification-runs-after-a-declared-verification-failure
prd: _prd.md
created: 2026-12-10
---

# The repository Verification at settlement runs after a declared Verification failure — Technical Spec

## Executive Summary

`runVerificationAttempt` in `internal/daemon/engine.go` gains one request field, the repository command of the attempt. When a declared command fails for a Task that is not independent, the loop skips the remaining declared commands, as today, and still runs that repository command, writing its output to its own diagnostic artifact. `repairTaskVerification` in `internal/daemon/task_engine.go` labels each failure with its origin, and `BuildVerificationRepairPrompt` in `internal/agent/agent.go` prints it. The trade-off accepted is the repository Verification's time on a failing attempt 1 (ADR-0490). The adopted entry is `references/2026-12-10-a-task-repair-turn-does-not-run-the-repository-verification-before-handback.md`.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; the change is to which commands an attempt runs and how the repair prompt names them. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — local commands only; no endpoint, credential or network call. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0490 is this Spec's decision and amends ADR-0159: ADR-0159: "A Task without the declaration keeps the existing first-failure behavior." ADR-0038 keeps one repair: ADR-0038: "allows one repair, and settles the Work Item from the second verdict". ADR-0342 keeps the repository Verification as the attempt's last command: ADR-0342: "appends the configured repository Verification as the attempt's last command". Listed only to record why they do not apply, for the reason the TechSpec's ADR Alternatives gives: ADR-0056, ADR-0182, ADR-0480, ADR-0481, ADR-0482. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0447-the-repository-verification-runs-after-a-declared-verification-failure/_authorization.md`; bounded files: none.

## System Architecture

No new component. `executeTask` already computes `requiredRepositoryVerification`, set when `verification.repository_at_settlement` is on or the Task entered on a red repository, and appends it with `taskWithRequiredRepositoryVerification`. It now also passes that command to `verifyTask`, which sets the new request field. `runVerificationAttempt` serves Task, Batch and integrated Verification; only `verifyTask` sets the field, so the others keep their bytes of behavior.

## Implementation Design

### Interfaces

```go
type verificationAttemptRequest struct {
	// ... existing fields
	// RepositoryCommand runs even after a declared command failed (ADR-0490).
	RepositoryCommand string
}

type VerificationFailureFeedback struct {
	Command string
	Origin  string // "declared Verification", "repository Verification" or ""
	// ... existing fields
}
```

### Data Models

None. The Run Event Stream records the repository command's phases as it does today; a skipped declared command records no phase, as today.

### API Contracts

1. API Contract: attempt order. For a request with `RepositoryCommand` set and `Independent` false, a non-temporary failure of a command other than `RepositoryCommand` skips every later command except `RepositoryCommand`, which runs with the output path that `verificationCommandOutputPath` gives its index. A failure of `RepositoryCommand`, or a temporary failure of any command, ends the command loop as today. Settlement Checks run after the loop as today. With `RepositoryCommand` empty, or `Independent` true, the loop keeps its bytes of behavior.
2. API Contract: origin. Each Verification Feedback failure carries `declared Verification` when its command is one the Task declares, `repository Verification` when it is the required repository command and the Task does not declare it, and no origin otherwise, such as a Settlement Check. The prompt prints `Origin: <origin>` on the line after `Failed command:` when the origin is not empty.
3. API Contract: ADR notice. ADR-0159 carries ADR-0490 in `amended_by` with a dated notice.

### Surface Transcripts

None. No command's standard output or exit code changes; the repair prompt gains the `Origin:` line, which the tests of the Testing Approach assert.

### Invariants

1. A Task declared `verification: independent` runs every command past a failure, as today.
2. The repair stays one, and attempt 2 settles the Task.
3. Batch Verification, the integrated repository Verification and `roundfix settle` keep their command order.

## Coverage Map

- Goal 1, Core Feature 1, Success Metrics 1, 2 and 4 → `runVerificationAttempt` and `verifyTask` (API Contract 1), invariants 1 to 3.
- Goal 2, Core Feature 2 → `repairTaskVerification` and `BuildVerificationRepairPrompt` (API Contract 2).
- Core Feature 3 → ADR-0159's notice (API Contract 3).
- Success Metric 3 → the measurement the PRD records; the QA gate cites it.

Deviations from the PRD: None.

## Absence Evidence

1. Repository command past a failure — command: `grep -n "RepositoryCommand\|declaredFailed" internal/daemon/engine.go`; result: no match; the loop breaks at the first non-temporary failure when `req.Independent` is false.
2. Failure origin in the repair prompt — command: `grep -n "Origin" internal/agent/agent.go`; result: no match in `VerificationFailureFeedback` or `BuildVerificationRepairPrompt`.

## ADR Alternatives

- ADR-0490: this Spec's decision; the design takes it as written, letting only the repository Verification run past a declared failure.
- ADR-0159: rejected inferring independence from command text; the design does not infer it either, and amends the first-failure rule only for the repository command, which the Task does not author. Rule Challenge of 2026-12-10: change.
- ADR-0038: rejected a configurable attempt count and repeating until success; the design keeps one repair.
- ADR-0342: the design keeps the repository Verification as the attempt's last command and its failure as Verification Feedback for the one repair.
- ADR-0482: not applicable — the integrated repository Verification before a QA gate runs through its own request, which does not set the new field, so its order and its return to the last integrated Task are unchanged.
- ADR-0480: not applicable — the Agent still runs no Verification command and the Daemon stays the only full gate; this Spec changes only the Daemon's command order.
- ADR-0056: not applicable — it cites ADR-0038 for Verification Capacity, which this Spec does not change; the repository command runs inside the same attempt and capacity.
- ADR-0182: not applicable — it cites ADR-0038 for the facts a Task settles on; the Settlement Checks keep their place after the command loop.
- ADR-0481: not applicable — it cites ADR-0038 for the one repair, which a Result Gap still uses unchanged.

## Integration Points

None outside the repository.

## Testing Approach

Daemon tests at the existing seam `TaskCycle` with `taskFakeVerifier`, in the fixture of `internal/daemon/settlement_repository_verification_test.go`:

- `TestADeclaredFailureStillRunsTheRepositoryVerification` (new): the declared check fails and the repository check fails on attempt 1; attempt 1 runs both, the repair prompt holds both `Failed command:` lines with `Origin: declared Verification` and `Origin: repository Verification`, and attempt 2 passes with both; the Task completes. This is the shape of Spec 0438.
- `TestATemporaryDeclaredFailureSkipsTheRepositoryVerification` (new): a temporary failure of the declared check does not run the repository check in that attempt.
- `TestSettlementChecksRunAfterAFailedCommand` (existing, `internal/daemon/settlement_checks_test.go`) changes: its expected commands become `declared check`, the repository command, `declared check` and the repository command. This is the declared break.
- An `internal/agent` test asserts the `Origin:` line and its absence for an empty origin.
- The existing tests of `settlement_repository_verification_test.go` and of independent Verification keep their bytes and pass (invariants 1 and 2).

## Build Order

1. The attempt order, the origin in the prompt, the tests and ADR-0159's notice.
2. Final QA gate (depends on: 1).

## Risks & Considerations

- A declared failure that breaks the build makes the repository Verification fail too; the repair prompt then carries two failures of one cause, which costs reading time and no extra turn.
- `taskFakeVerifier` already takes a per-call failure script (`script`), so the new tests need no new fake.

## Glossary

- not a term: **origin** — a prompt label from defined terms.

## Decisions

- Only the repository Verification runs past a declared failure. See ADR-0490.
- One implementation Task: the loop, the prompt and their tests share one contract.
