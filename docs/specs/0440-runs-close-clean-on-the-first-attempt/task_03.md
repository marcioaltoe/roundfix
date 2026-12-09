---
task: task_03
spec: 0440-runs-close-clean-on-the-first-attempt
status: pending
type: backend
complexity: high
---

# Task 03: A Result Gap returns in the one repair and settles the Task failed with a decision line when it remains

## Overview

A line of `## Result` that begins `Criterion unmet:`, `Criterion deferred:` or `Criterion blocked:` is a Result Gap. Reading it is one more Settlement Check of every attempt of every non-QA Task: a gap in the first verdict returns to the same Agent Session in the one repair turn with every other failure, and a gap that remains in the verdict that settles the attempt settles the Task `failed`, commits nothing, and reaches `roundfix deliver status` as a `Decision needed:` line. The `implement-task` skill and both prompts require one Result Gap for each unsupported acceptance criterion, and the user guide, the skill's `deliver` reference and the glossary describe it.

## Requirements

1. MUST add `ResultGaps` to `internal/spec/result_lines.go` with the signature of the TechSpec's Interfaces, over the walk of `## Result` that task_02 shares: it returns each line inside `## Result` that begins, after an optional list marker, with `Criterion unmet:`, `Criterion deferred:` or `Criterion blocked:` followed by text, with the marker removed and in order. A Result Status Note, a Decision Needed Line, the Loaded Skill List, a checkbox, a sentence such as "no criterion is unmet" and any line outside `## Result` are not Result Gaps (API Contract 3, PRD Core Features 11 and 13).
2. MUST add the Settlement Check `resultGapSettlementCheck` with the label `settlement check: result gap`, in a new file of the package `daemon`, and append it in `verifyTask` after the secret scan for every Task that is not the QA Task, in a graph with or without a QA gate, and also when the declared-deletion check replaces the other checks. A verdict that holds a Result Gap fails the check, and its diagnostics file lists each gap (ADR-0481, ADR-0182, ADR-0361).
3. MUST return a Result Gap of the first verdict to the same Agent Session as Verification Feedback in the one repair turn, together with every other failure of that verdict, through the route every failed Settlement Check takes: the feedback's new `Detail` field quotes each gap, cut to 300 runes, and tells the Agent to meet the criterion and remove the line, or to keep the line and state the question in a Decision Needed Line. No second repair turn is added (ADR-0038, PRD Core Feature 14).
4. MUST settle a Task whose settling verdict still holds a Result Gap `failed`, with the reason `settlement check: result gap: <gap>; <gap>`, commit nothing of the attempt, and append each remaining gap to `decisions_needed` of the settlement event, so that `roundfix deliver status` prints it as a `Decision needed:` line for the item where it prints the Decision Needed Lines, with no change to the command (PRD Core Feature 15).
5. MUST keep a Decision Needed Line with no Result Gap as it is: journalled and printed, neither failing the Task nor parking the Run (ADR-0458, PRD Core Feature 16), and keep the Result Status Note's dismissal rule (ADR-0317).
6. MUST add invariant 6 of the TechSpec's Implementation Design, in its words, to section 7 of the `implement-task` skill, to `taskExecutionInvariants` of the Task prompt and to the Task branch of the repair prompt, and state the three line forms of API Contract 3 in the skill (PRD Core Feature 12).
7. MUST add the tests named in the Verification below: the reader's table over every form of Requirement 1; the settlement shapes of `settlement_checks_test.go` for a gap that the repair removes and a gap that survives the second verdict; a gap beside a failed command in one repair; a graph without a QA gate; the declared-deletion case; the QA Task not read; a Decision Needed Line alone; the repair prompt quoting a gap; and the `Decision needed:` line of `roundfix deliver status` for a remaining gap.
8. MUST describe the Result Gap, its three forms, the repair and the `Decision needed:` line in `docs/user-guide/commands/deliver.md` and in the Roundfix skill's `deliver` reference; in the skill's `SKILL.md`, raise its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys, and leave the rest of that file as it is. The `implement-task` skill's version rises in the same way. Run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, in that order, keeping the bytes each writes.
9. MUST write the glossary entry **Result Gap** in `CONTEXT.md` through the domain-modeling skill.
10. MUST NOT read prose, a checkbox or any text outside `## Result` for gaps, let a model judge a Result, change the Settle Command, or change a Governed Path the Spec's `_authorization.md` does not list. When a test or guide that pins the changed text is a Governed Path outside that list, the Task MUST NOT edit it: it writes a Decision Needed Line that names the path and hands back. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.
11. Before handing back, MUST run whole the Go packages `./internal/spec`, `./internal/agent`, `./internal/daemon`, `./internal/cli` and `./skills`, and `./internal/docscontract` with the `docscontract` tag (the implement-task skill's handback rule).

## Subtasks

- [ ] Add `spec.ResultGaps` over the shared walk of `## Result`.
- [ ] Add the Result Gap Settlement Check, its feedback `Detail`, the failed reason and the `decisions_needed` entries.
- [ ] Add invariant 6 to `implement-task`, the Task prompt and the repair prompt.
- [ ] Add the reader, settlement, prompt and status tests.
- [ ] Document the Result Gap in the user guide and the skill's `deliver` reference, raise the skill versions, and write the glossary entry.

## Acceptance Criteria

- [ ] `spec.ResultGaps` returns exactly the lines of the three forms inside `## Result`, with and without a list marker, and returns nothing for a Result Status Note, a Decision Needed Line, the Loaded Skill List, a checkbox, "no criterion is unmet" or a gap outside `## Result`.
- [ ] A gap in the first verdict reaches the one repair turn quoted in the feedback, beside a failed command of the same verdict; when the repair removes it the Task settles on its Verification.
- [ ] A gap that remains settles the Task `failed` with the reason naming each gap, commits nothing, journals one `decisions_needed` entry per gap, and `roundfix deliver status` prints `Decision needed:` for it.
- [ ] The check runs for a non-QA Task in a graph without a QA gate and when the declared-deletion check replaces the others, and never for the QA Task.
- [ ] A Decision Needed Line with no Result Gap neither fails the Task nor parks the Run.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the `implement-task` skill pair, the Roundfix skill's `SKILL.md` pair and `deliver` reference, and `skills/baseline_skill_contract_test.go`.

## Context

- instruction: `docs/adr/0481-a-result-gap-is-a-failed-settlement-check-and-fails-the-task-when-it-survives-the-repair.md`
- creates: `internal/spec/result_lines.go`
- creates: `internal/spec/result_lines_test.go`
- creates: `internal/daemon/settlement_result_gap.go`
- creates: `internal/daemon/settlement_result_gap_test.go`
- interface: `internal/daemon/task_engine.go`
- interface: `internal/daemon/settlement_checks_test.go`
- interface: `internal/daemon/decisions_needed_test.go`
- interface: `internal/agent/agent.go`
- interface: `internal/agent/agent_test.go`
- interface: `internal/agent/spec_prompt.go`
- interface: `internal/agent/spec_prompt_test.go`
- interface: `internal/cli/deliver_decision_lines_test.go`
- interface: `.agents/skills/implement-task/SKILL.md`
- interface: `skills/implement-task/SKILL.md`
- interface: `skills/baseline_skill_contract_test.go`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The Settlement Checks of `verifyTask`, the settled event's `decisions_needed` and the `Detail` of the Verification Feedback — consumers: `./internal/daemon`, `./internal/agent`
- The `Decision needed:` lines of `roundfix deliver status` — consumers: `./internal/cli`
- The `implement-task` and Roundfix skill texts, their version record and the surface record — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/spec ./internal/agent > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestResultGapsReadOnlyTheThreeFormsInsideTheResult TestHandBackCheckReadsTheLastWellFormedLineOfTheResult TestDecisionsNeededReadsOnlyTheResultSection TestBuildVerificationRepairPromptQuotesEachResultGap TestBuildTaskPromptRequiresAResultGapForEachUnsupportedCriterion TestBuildTaskPromptStatesExecutionInvariants; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/daemon > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestAResultGapReturnsInTheRepairWithEveryOtherFailure TestAResultGapRemovedInTheRepairSettlesOnTheVerification TestAResultGapThatRemainsSettlesTheTaskFailedWithADecision TestAResultGapIsCheckedInAGraphWithoutAQAGate TestAResultGapIsCheckedWhenTheDeclaredDeletionCheckReplacesTheOthers TestTheQATaskIsNotReadForResultGaps TestADecisionNeededLineWithoutAResultGapNeitherFailsNorParks TestSettlementCheckFailureOnFinalAttemptFailsWithNamedReason TestSettlementJournalsEachDecisionNeeded; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestDeliverStatusPrintsARemainingResultGapAsADecisionNeeded TestDeliverStatusPrintsEachDecisionNeeded; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `for q in "Criterion unmet:" "Criterion deferred:" "Criterion blocked:" "Write one Result Gap for each acceptance criterion the evidence does not support"; do tr -s '[:space:]' ' ' < .agents/skills/implement-task/SKILL.md | grep -qF -- "$q" || { printf 'missing phrase in %s: %s\n' .agents/skills/implement-task/SKILL.md "$q" >&2; exit 1; }; done; for p in docs/user-guide/commands/deliver.md skills/roundfix/references/deliver.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "Result Gap" || { printf 'missing phrase in %s: %s\n' "$p" "Result Gap" >&2; exit 1; }; done; cmp .agents/skills/implement-task/SKILL.md skills/implement-task/SKILL.md && cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md && cmp .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md` — expected: exit 0.
- `grep -F -- '**Result Gap**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Result Gap\*\*(:| —( |$))'` — expected: exit 0.
- `tr -s '[:space:]' ' ' < skills/implement-task/SKILL.md | grep -qF -- "Criterion unmet:" || { printf 'missing phrase in %s: %s\n' skills/implement-task/SKILL.md "Criterion unmet:" >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Story 3, User Experience (A Task with a gap), Core Feature 11, Core Feature 12, Core Feature 13, Core Feature 14, Core Feature 15, Core Feature 16, Core Feature 22, Success Metric 2, Open Question 5.
- `_techspec.md` → System Architecture (Settlement), Interfaces (`ResultGaps`, `resultGapSettlementCheck`, `VerificationFailureFeedback`), API Contract 3, Implementation Design (invariant 6), Coverage Map, Testing Approach (Readers, Settlement, Prompts, Status line), Build Order 3, Decisions.
- ADR-0481, ADR-0038, ADR-0182, ADR-0361, ADR-0458, ADR-0317, ADR-0057, ADR-0214, ADR-0256.
- Delegated Decision of 2026-12-09: By which rule does the Daemon detect that a Result admits a gap?
