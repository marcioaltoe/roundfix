---
task: task_02
spec: 0440-runs-close-clean-on-the-first-attempt
status: pending
type: backend
complexity: high
---

# Task 02: The Agent runs the Hand-Back Check before it hands back, and the settlement event records its outcome

## Overview

The rule of ADR-0257, as ADR-0480 amends it, reaches every text an Agent reads in a Daemon-assigned turn: section 7 of the `implement-task` skill, the Task prompt, the Task branch of the repair prompt and the two Baseline clauses of the Verification tiers state invariants 1 to 5 of the TechSpec in the same words. The Daemon reads the Agent's `Hand-back check:` line from `## Result` and carries its outcome and seconds in the Task's settlement event, and the user guide and the skill's `implement` reference describe the check in the turn.

## Requirements

1. MUST state invariants 1 to 5 of the TechSpec's Implementation Design, in its words, in section 7 of the `implement-task` skill after the whole test units rule of Spec 0437, in `taskExecutionInvariants` of the Task prompt, in the Task branch of `BuildVerificationRepairPrompt`, and in the guidance of the clauses `clause.core.verification-two-tiers` and `clause.spec.verification-two-tiers`, which keep their ids and their enforcement. Invariant 1 names the guide that declares the check, `docs/agents/agent-instructions.md`, in the two prompts. Every other sentence of those texts stays as it is, and no text calls the Hand-Back Check a Verification (PRD Core Features 3 to 6, 8 and 9).
2. MUST state in section 7 of the `implement-task` skill that the Agent records the check in one line of `## Result` that begins `Hand-back check:` with one of the outcomes `passed`, `failed`, `overran` or `not declared`, and the seconds as API Contract 2 writes them, and that the line is its own claim and gates nothing (PRD Core Feature 7).
3. MUST add `HandBackCheck` to the package `spec` in a new file `result_lines.go` with the signature of the TechSpec's Interfaces, and move into it the walk of `## Result` that `DecisionsNeeded` uses, so that both read one walk: it returns the last well-formed line of API Contract 2 inside `## Result`, after an optional list marker, matched case-sensitively with a whole number of seconds; a line outside `## Result` or a malformed line is not read. `DecisionsNeeded` keeps its results.
4. MUST make `settleTask` add the optional payload fields `handback_check` and `handback_seconds` to the `daemon.task` event of phase `settled` when the task file holds a well-formed line, and add neither when it holds none, so that the payload of a Task without the line keeps its bytes. A missing line or any outcome neither fails nor delays a settlement (ADR-0346, ADR-0008).
5. MUST reword the two clauses with the module record command and then run the regenerations of `_authorization.md` in the order the record gives them: `make skills-sync`, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, `go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1`, `make baseline-digests`, then the Managed Refresh with `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text`, and last the `-record-skill-coverage` step, `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`. Keep the bytes each command writes and write none of its outputs by hand.
6. MUST measure the files those commands and the Managed Refresh rewrite again on this Task's base. When one of them, or a test or guide that pins the changed text, is a Governed Path outside the `paths:` of `_authorization.md`, such as `internal/cli/baseline_documentation_contract_test.go` or the `setup-context-driven` skill, the Task MUST NOT edit it: it restores that file, writes a Decision Needed Line that names the path and the command, and hands back, as the maintainer's grant of 2026-12-09 requires.
7. MUST update the tests that pin the changed texts so that they pin the new words: the clause literals of `TestTheVerificationTierClausesCarryTheirText`, the invariants of `TestBuildTaskPromptStatesExecutionInvariants`, the repair prompt of the Task branch, and the `implement-task` strings of `TestProjectConstraintImplementationGate`; and add the tests named in the Verification below for the reader, the two prompts and the settlement event.
8. MUST describe the Hand-Back Check in the Agent's turn, its bound of 120 seconds, the `Hand-back check:` line and the two settlement event fields in `docs/user-guide/commands/implement.md` and in the Roundfix skill's `implement` reference; in the skill's `SKILL.md`, raise its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys, and leave the rest of that file as it is. The `implement-task` skill's version rises by its record command in the same way.
9. MUST NOT give the Daemon a run of the Hand-Back Check, a check of its bound, or a read of the Baseline decision, and MUST NOT change what the Agent runs besides the check: the declared Verification, the repository Verification, the incremental Verification and the full suite stay the Daemon's (ADR-0480, ADR-0470).
10. MUST NOT change a Governed Path the Spec's `_authorization.md` does not list. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.
11. Before handing back, MUST run whole the Go packages `./internal/spec`, `./internal/agent`, `./internal/daemon`, `./internal/baseline` and `./skills`, and `./internal/docscontract` with the `docscontract` tag (the implement-task skill's handback rule).

## Subtasks

- [ ] Write invariants 1 to 5 and the hand-back line into section 7 of `implement-task`, the Task prompt and the repair prompt.
- [ ] Reword the two Baseline clauses and run the regenerations and the Managed Refresh in the record's order, measuring every path they rewrite.
- [ ] Add `spec.HandBackCheck` over the shared walk of `## Result`, and the two settlement event fields.
- [ ] Update the tests that pin the changed texts and add the reader, prompt and settlement event tests.
- [ ] Document the check in the user guide and the skill's `implement` reference, and raise the skill versions.

## Acceptance Criteria

- [ ] Section 7 of `implement-task`, the Task prompt, the Task branch of the repair prompt and the two clauses state invariants 1 to 5 in the same words, and the clauses keep their ids and enforcement; no Agent text calls the Hand-Back Check a Verification.
- [ ] `spec.HandBackCheck` returns the last well-formed line of `## Result` for each of the four outcomes, with or without a list marker, and reads no line outside `## Result` and no malformed line; `spec.DecisionsNeeded` returns what it returned before.
- [ ] A settled Task whose Result holds `Hand-back check: passed in 41s` journals `handback_check` `passed` and `handback_seconds` 41; a Task without the line journals the same payload bytes as before; no outcome fails or delays a settlement.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the `implement-task` skill pair, the Roundfix skill's `SKILL.md` pair and `implement` reference, the core and Spec workflow modules, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, the two formatter goldens, `docs/agents/agent-instructions.md`, `docs/agents/spec-routing.md`, `docs/agents/setup-context.json`, `skills/baseline_skill_contract_test.go` and `internal/baseline/plan_test.go`.
- [ ] The user guide, both copies of the skill's `implement` reference, the version record, the module version record and the surface record hold the text and the entries of Requirements 5 and 8.

## Context

- instruction: `docs/adr/0480-a-task-agent-runs-the-repositorys-hand-back-check-before-handing-back-and-the-daemon-stays-the-only-full-gate.md`
- interface: `.agents/skills/implement-task/SKILL.md`
- interface: `skills/implement-task/SKILL.md`
- interface: `internal/agent/spec_prompt.go`
- interface: `internal/agent/spec_prompt_test.go`
- interface: `internal/agent/agent.go`
- interface: `internal/agent/agent_test.go`
- creates: `internal/spec/result_lines.go`
- creates: `internal/spec/result_lines_test.go`
- interface: `internal/spec/decisions_needed.go`
- interface: `internal/daemon/task_engine.go`
- interface: `internal/daemon/decisions_needed_test.go`
- creates: `internal/daemon/settlement_handback_test.go`
- interface: `internal/baseline/assets/modules/core.json`
- interface: `internal/baseline/assets/modules/spec-workflow.json`
- interface: `internal/baseline/assets/profiles/standard-typescript-monorepo.json`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/agent-instructions.md`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/testdata/catalog.diagnostics.golden.json`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/unsatisfied-blocking-capabilities.golden.json`
- interface: `internal/baseline/verification_tier_clauses_test.go`
- interface: `internal/baseline/plan_test.go`
- interface: `docs/agents/agent-instructions.md`
- interface: `docs/agents/spec-routing.md`
- interface: `docs/agents/setup-context.json`
- interface: `skills/baseline_skill_contract_test.go`
- interface: `docs/user-guide/commands/implement.md`
- interface: `.agents/skills/roundfix/references/implement.md`
- interface: `skills/roundfix/references/implement.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The Task prompt and the repair prompt — consumers: `./internal/agent`
- The `daemon.task` settled event payload and the shared walk of `## Result` — consumers: `./internal/daemon`, `./internal/spec`
- The two Baseline clauses, their module versions and the derived Baseline files — consumers: `./internal/baseline`
- The `implement-task` and Roundfix skill texts, their version record and the surface record — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/spec ./internal/agent > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestHandBackCheckReadsTheLastWellFormedLineOfTheResult TestDecisionsNeededReadsOnlyTheResultSection TestBuildTaskPromptStatesTheHandBackCheckInvariants TestBuildVerificationRepairPromptRunsTheHandBackCheckAgain TestBuildTaskPromptStatesExecutionInvariants TestBuildVerificationRepairPromptIncludesPathFailureAndNoOutputBody; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/daemon ./internal/baseline > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestSettlementEventCarriesTheHandBackCheckOutcome TestSettlementEventWithoutAHandBackLineKeepsItsPayload TestSettlementJournalsEachDecisionNeeded TestTheVerificationTierClausesStateTheHandBackCheck TestTheVerificationTierClausesCarryTheirText TestTheVerificationTierClausesRenderInTheGuides TestAnAdopterRetainsTheVerificationTierClauses TestEveryBaselineModuleVersionIsRecorded; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `for p in .agents/skills/implement-task/SKILL.md docs/agents/agent-instructions.md docs/agents/spec-routing.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "run the Hand-Back Check the guide declares" || { printf 'missing phrase in %s: %s\n' "$p" "run the Hand-Back Check the guide declares" >&2; exit 1; }; tr -s '[:space:]' ' ' < "$p" | grep -qF -- "One execution is bounded to 120 seconds" || { printf 'missing phrase in %s: %s\n' "$p" "One execution is bounded to 120 seconds" >&2; exit 1; }; tr -s '[:space:]' ' ' < "$p" | grep -qF -- "never call the Hand-Back Check a Verification" || { printf 'missing phrase in %s: %s\n' "$p" "never call the Hand-Back Check a Verification" >&2; exit 1; }; done; tr -s '[:space:]' ' ' < .agents/skills/implement-task/SKILL.md | grep -qF -- "Hand-back check:" || { printf 'missing phrase in %s: %s\n' .agents/skills/implement-task/SKILL.md "Hand-back check:" >&2; exit 1; }` — expected: exit 0.
- `cmp .agents/skills/implement-task/SKILL.md skills/implement-task/SKILL.md && cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md && cmp .agents/skills/roundfix/references/implement.md skills/roundfix/references/implement.md && grep -qF 'handback_seconds' skills/roundfix/references/implement.md && grep -qF 'handback_seconds' docs/user-guide/commands/implement.md && tr -s '[:space:]' ' ' < docs/user-guide/commands/implement.md | grep -qF -- "Hand-Back Check" || { printf 'missing phrase in %s: %s\n' docs/user-guide/commands/implement.md "Hand-Back Check" >&2; exit 1; }` — expected: exit 0.
- `grep -qF 'handback_seconds' skills/roundfix/references/implement.md || exit 1; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" && grep -q -- "--- PASS: TestProjectConstraintImplementationGate " "$f" && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Stories 2 and 5, User Experience (A Task turn), Core Feature 3, Core Feature 4, Core Feature 5, Core Feature 6, Core Feature 7, Core Feature 8, Core Feature 9, Core Feature 22, Core Feature 23, Success Metric 1, Success Metric 3, Rule challenges (ADR-0257).
- `_techspec.md` → System Architecture (Agent texts, Settlement), Interfaces (`HandBack`, `HandBackCheck`), Data Models (the settlement event fields), API Contract 2, Implementation Design (invariants 1 to 5), Coverage Map, Testing Approach (Readers, Settlement, Prompts), Build Order 2, Risks & Considerations.
- ADR-0480, ADR-0257, ADR-0470, ADR-0346, ADR-0008, ADR-0256.
- Delegated Decision of 2026-12-09: What is the time bound of the Hand-Back Check?
- Delegated Decision of 2026-12-09: What does the Agent do when the Hand-Back Check fails for a cause outside its change or its slice, or passes the bound?
