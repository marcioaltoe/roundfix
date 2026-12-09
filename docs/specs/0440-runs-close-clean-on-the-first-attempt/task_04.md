---
task: task_04
spec: 0440-runs-close-clean-on-the-first-attempt
status: pending
type: backend
complexity: high
---

# Task 04: A failing Integrated Repository Verification returns the last integrated Task through a Return Commit

## Overview

In a Task Graph with a QA gate, the repository Verification the gate runs today after its hermetic facts becomes the Run's Integrated Repository Verification. A pass is the gate's repository Verification fact, as today. A failing command in a Run that did not enter on a red repository settles the last implementation Task integrated into the Run Branch `failed`, records it in a Return Commit, writes no QA Report and starts no QA Agent Session, and the Run ends Unresolved. The next Run carries the Return Commit and attempts that Task first, with a return notice that names the command and the diagnostics.

## Requirements

1. MUST change only the effect of a failing command in `runQARepositoryVerification`, keeping the order of `runQAGate`: the hermetic mechanical stage, then the repository Verification under the step name `Integrated Repository Verification`, then the QA Report, then the Agent. A pass hands the gate its prompt fact as today and the command is not run again, so a Run of a gated graph runs the repository Verification on its integrated tree as many times as before (API Contract 4, PRD Core Features 17 and 18, ADR-0482). The call MUST keep the place `qa_gate` that Spec `0439-runs-finish-clean-and-fast` set on its `verificationAttemptRequest`, for a pass, a returned Task and each refusal: the Run Time Ledger records the command as a `repository_verification` span at `qa_gate`, the new step name does not move it to `integrated`, which stays the place of a graph without a QA gate, and the Task adds no kind, no place and no span.
2. MUST add `lastIntegratedTask` with the signature of the TechSpec's Interfaces: the implementation Task of the newest settlement commit of the Spec reachable from the Run Branch, read through the trailers the carry already reads.
3. MUST, when the command fails in a Run that did not enter on a red repository and a last integrated Task is found, settle that Task `failed` with the reason `Integrated Repository Verification failed on the integrated tree: <command>; diagnostics: <path>`, write its Return Commit through `returnTask`, print the Task, the command and the diagnostics path in the progress, write no QA Report, start no QA Agent Session, leave the QA Task untouched, and end the Task cycle with that Task failed, so the Run ends Unresolved with that Task's failure and never with a QA verdict (PRD Core Feature 19).
4. MUST write the Return Commit as the TechSpec's Data Models state: it changes one path, the returned Task's file, whose status the Daemon sets to `failed`, and its message is `chore: return <task id> to its agent` followed by a blank line and the trailers `Roundfix-Spec`, `Roundfix-Returned-Task`, `Roundfix-Returned-Command` and `Roundfix-Returned-Diagnostics`. It carries no `Roundfix-Task` trailer, binds no planning text and records no path (ADR-0483, ADR-0057).
5. MUST keep the gate's refusal of today for a failing command in a Run that entered on a red repository, for a Run with no last integrated Task, and for an Unobserved Verification of the integrated tree, and keep the Integrated Repository Verification of a Task Graph without a QA gate unchanged. A Run that entered on a red repository is known by a flag the Task cycle sets where it admits a precondition repair, not by reading the journal (ADR-0160, ADR-0111, ADR-0342 for a graph without a gate, PRD Core Feature 21).
6. MUST make `carryForwardTaskCommits` also collect the commits whose `Roundfix-Spec` is the Spec and whose `Roundfix-Returned-Task` is set, and cherry-pick each in branch order when its Task's settlement commit is in the set or the Task is `completed` on the checkout; a Return Commit that changes another path, or whose task file blob is not `failed`, refuses the set and names the commit (API Contract 5, ADR-0170).
7. MUST add `pendingTaskReturn` and `agent.TaskReturn`, and make `runTaskAgent` add the return notice of API Contract 6 to the first turn of a Task when the newest commit reachable from the worktree's head that names the Task, by `Roundfix-Task` or `Roundfix-Returned-Task`, is a Return Commit: the block names the command and the diagnostics path, says the Task's earlier work is in the tree, and tells the Agent to repair the integrated tree inside the Task's bounds (PRD Core Feature 20).
8. MUST add the tests named in the Verification below, with real Git repositories: the gate's outcomes in `internal/daemon` for a failing command, a pass, a red entry, no last integrated Task, an Unobserved Verification and a graph without a QA gate; the Return Commit's single path and trailers; the carry of a Return Commit after its settlement commit, alone on a completed Task, and malformed; the return notice in the first turn and its absence; and a two-Run test that proves the next Run attempts the returned Task with the notice before any QA step. `TestTheGatedIntegratedRepositoryVerificationKeepsTheQAGatePlaceOfTheLedger` gives the Task cycle a recording `Dependencies.TimeLedger` and asserts, for a passing and for a failing command of a gated graph, exactly one `repository_verification` span whose detail is `qa_gate` and none whose detail is `integrated`. Another, `TestTheReturnCommitChangesOnlyTheTaskFileAndParsesAsTrailers`, parses the commit message with `git interpret-trailers --parse` and finds exactly the four trailers.
9. MUST describe the Integrated Repository Verification before the QA gate, the returned Task, the Return Commit and the return notice in `docs/user-guide/commands/implement.md` and in the Roundfix skill's `implement` reference; in the skill's `SKILL.md`, raise its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys, and leave the rest of that file as it is. Run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, in that order, keeping the bytes each writes.
10. MUST revise the glossary entry **Integrated Repository Verification** for a gated graph and write the entry **Return Commit** in `CONTEXT.md` through the domain-modeling skill.
11. MUST NOT add a repair turn for a returned Task in the Run that returns it, a repository Verification for each integration, or a write of Task status by the carry, and MUST NOT change the `qa-gate` skill or a Governed Path the Spec's `_authorization.md` does not list. When a test or guide that pins the changed text is a Governed Path outside that list, the Task MUST NOT edit it: it writes a Decision Needed Line that names the path and hands back. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.
12. Before handing back, MUST run whole the Go packages `./internal/daemon`, `./internal/cli`, `./internal/agent` and `./skills`, and `./internal/docscontract` with the `docscontract` tag (the implement-task skill's handback rule).

## Subtasks

- [ ] Turn a failing command of the gated repository Verification into a returned Task, keeping the three refusals of today.
- [ ] Add `lastIntegratedTask`, `returnTask` and the Return Commit.
- [ ] Carry a Return Commit in Task Carry-Forward and add the return notice to the first turn.
- [ ] Add the gate, commit, carry, notice and two-Run tests.
- [ ] Document the behaviour in the user guide and the skill's `implement` reference, raise the skill version, and write the glossary entries.

## Acceptance Criteria

- [ ] A failing Integrated Repository Verification of a gated graph writes no QA Report, starts no QA Agent Session, settles the last integrated implementation Task `failed` with the reason of API Contract 4, and writes one Return Commit; the progress names the Task, the command and the diagnostics path.
- [ ] A passing one is the gate's repository Verification fact and the command runs once in the Run.
- [ ] The Run Time Ledger records the Integrated Repository Verification of a gated graph as one `repository_verification` span at the place `qa_gate`, when the command passes and when it fails and returns a Task, and records none at `integrated`.
- [ ] A Run that entered on a red repository, a Run with no last integrated Task, an Unobserved Verification and a graph without a QA gate behave as before this Spec.
- [ ] The Return Commit changes only the returned Task's file, sets it to `failed`, and its message parses into exactly the four trailers of the TechSpec's Data Models. Outside evidence: git-interpret-trailers(1) of Git 2.56.1, section DESCRIPTION: "A trailer in its simplest form is a key-value pair with a colon as a separator. The key consists of ASCII alphanumeric characters and hyphens (-)." and "The trailer block needs to be preceded by a blank line".
- [ ] Task Carry-Forward carries a Return Commit after its Task's settlement commit and for a Task completed on the checkout, and refuses a Return Commit that changes another path or whose task file is not `failed`, naming the commit.
- [ ] The next Run attempts the returned Task before any QA step, and its first turn holds the return notice with the command and the diagnostics path; a Task never returned gets no notice.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the Roundfix skill's `SKILL.md` pair and `implement` reference.

## Context

- instruction: `docs/adr/0482-a-failing-integrated-repository-verification-before-the-qa-gate-returns-to-the-last-integrated-task.md`
- instruction: `docs/adr/0483-a-returned-task-is-recorded-by-a-return-commit-that-task-carry-forward-carries.md`
- interface: `internal/daemon/task_engine.go`
- creates: `internal/daemon/task_return.go`
- creates: `internal/daemon/task_return_test.go`
- interface: `internal/daemon/task_engine_test.go`
- interface: `internal/cli/carryforward.go`
- interface: `internal/cli/carryforward_test.go`
- interface: `internal/cli/carryforward_completed_target_test.go`
- creates: `internal/cli/carryforward_return_commit_test.go`
- interface: `internal/agent/agent.go`
- interface: `internal/agent/spec_prompt.go`
- interface: `internal/agent/spec_prompt_test.go`
- interface: `docs/user-guide/commands/implement.md`
- interface: `.agents/skills/roundfix/references/implement.md`
- interface: `skills/roundfix/references/implement.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The QA gate's repository Verification outcome and the Task cycle's end — consumers: `./internal/daemon`
- Task Carry-Forward's set of carried commits and its refusals — consumers: `./internal/cli`
- The Task prompt's first turn — consumers: `./internal/agent`
- The Roundfix skill text, its version record and the surface record — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/daemon ./internal/agent > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestAFailingIntegratedRepositoryVerificationReturnsTheLastIntegratedTask TestTheReturnCommitChangesOnlyTheTaskFileAndParsesAsTrailers TestAPassingIntegratedRepositoryVerificationIsTheGatesFact TestARunThatEnteredOnARedRepositoryReturnsNoTask TestARunWithNoLastIntegratedTaskRefusesTheGateAsBefore TestAnUnobservedIntegratedVerificationReturnsNoTask TestAGraphWithoutAQAGateKeepsItsIntegratedRepositoryVerification TestTheGatedIntegratedRepositoryVerificationKeepsTheQAGatePlaceOfTheLedger TestBuildTaskPromptAddsTheReturnNotice TestBuildTaskPromptWithoutAReturnHasNoNotice; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestCarryForwardCarriesAReturnCommitAfterItsSettlementCommit TestCarryForwardCarriesAReturnCommitForATaskCompletedOnTheCheckout TestCarryForwardRefusesAMalformedReturnCommit TestTheNextRunAttemptsTheReturnedTaskWithTheNoticeBeforeQA TestReconcileCarryForwardSkipsATaskCompletedOnTheCheckout TestCarryForwardProvesTasksInTheOrderTheRunIntegratedThem TestInspectSpecCarryForwards; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `for p in docs/user-guide/commands/implement.md skills/roundfix/references/implement.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "Integrated Repository Verification" || { printf 'missing phrase in %s: %s\n' "$p" "Integrated Repository Verification" >&2; exit 1; }; tr -s '[:space:]' ' ' < "$p" | grep -qF -- "Return Commit" || { printf 'missing phrase in %s: %s\n' "$p" "Return Commit" >&2; exit 1; }; done; cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md && cmp .agents/skills/roundfix/references/implement.md skills/roundfix/references/implement.md && grep -qF 'Roundfix-Returned-Task' skills/roundfix/references/implement.md` — expected: exit 0.
- `grep -F -- '**Return Commit**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Return Commit\*\*(:| —( |$))' && grep -F -- '**Integrated Repository Verification**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Integrated Repository Verification\*\*(:| —( |$))'` — expected: exit 0.
- `grep -qF 'Roundfix-Returned-Task' skills/roundfix/references/implement.md || exit 1; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Story 4, User Experience (A failing integrated tree), Core Feature 17, Core Feature 18, Core Feature 19, Core Feature 20, Core Feature 21, Core Feature 22, Success Metric 2, Open Questions 2 and 3, Decisions (2026-12-09, the place of the Run Time Ledger).
- `_techspec.md` → System Architecture (Integrated Repository Verification), Interfaces (`TaskReturn`, `lastIntegratedTask`, `returnTask`, `pendingTaskReturn`), Data Models (the Return Commit), API Contract 4, API Contract 5, API Contract 6, Coverage Map (Deviations from the PRD), Testing Approach (Return), Build Order 4, Risks & Considerations.
- ADR-0482, ADR-0483, ADR-0342, ADR-0096, ADR-0111, ADR-0160, ADR-0170, ADR-0057, ADR-0038, ADR-0256.
- Delegated Decision of 2026-12-09: What does a failing integrated tree before the QA gate do, and which Task does it return to?
- Delegated Decision of 2026-12-09: How is the returned Task recorded so that Task Carry-Forward attempts it again?
- Delegated Decision of 2026-12-09: Where does the Integrated Repository Verification of a gated graph run relative to the hermetic facts of the mechanical stage?
