---
task: task_05
spec: 0440-runs-close-clean-on-the-first-attempt
status: pending
type: qa
complexity: high
---

# Task 05: Run the final QA gate

## Overview

Execute the `qa-gate` skill as this Spec's authored terminal gate after every implementation Task settles. The gate proves through the built product and the Spec's tests that a repository declares its Hand-Back Check as a Baseline decision, that every Agent text states the same six invariants, that a Result Gap returns in the one repair and then settles the Task failed with a decision line, and that a failing Integrated Repository Verification returns a Task and never reaches the QA Agent.

## Requirements

1. MUST build the product binary from the audited head and reproduce Surface Transcript 1 of the TechSpec through it in a copy of this repository's tree: every line of stdout and stderr, in order, and the exit code 3, with only the transcript's declared controlled variations; the copy shows no changed file afterwards.
2. MUST show with the built binary, in a throwaway repository under a fresh temporary `HOME` holding a Baseline manifest written before `handback.check` existed, that `roundfix baseline plan` and `roundfix baseline update` end with exit 3, state `action_required` and category `decision`, print `New decision: handback.check (` with no suggested value, write nothing, and still end so with `--adopt-suggested`; that `--decision handback.check=none` and a command of the repository's own both resolve the decision; and that a value equal to the selected incremental Verification is refused naming `selected incremental Verification` (API Contract 1, PRD Core Features 1 and 2). The commands under the fresh `HOME` receive `GOMODCACHE` and `GOCACHE` read before `HOME` changes, as the qa-gate skill's section "A fresh home keeps the host toolchains" lists them; those two locations are the exception to reading the real home directory.
3. MUST show that this repository's `docs/agents/agent-instructions.md` names `make fmt-check vet` as its Hand-Back Check on the line after the two Verification tiers, that `docs/agents/setup-context.json` records `handback.check` and adds no entry to its `verification` array, and that `make fmt-check vet` ends inside 120 seconds on the audited tree (PRD Core Feature 10).
4. MUST show that the six invariants of the TechSpec's Implementation Design are stated, in the same words, by section 7 of the `implement-task` skill and by the Task prompt, that invariants 1 to 5 are stated by the Task branch of the repair prompt and by the two clauses `clause.core.verification-two-tiers` and `clause.spec.verification-two-tiers`, which keep their ids, and that no Agent text calls the Hand-Back Check a Verification (PRD Core Features 3 to 9 and 12).
5. MUST show, from the tests task_02 and task_03 name and a run of them on the audited head, that the hand-back line reaches the settlement event as `handback_check` and `handback_seconds` and that a Task without the line keeps its payload bytes; that a Result Gap in the first verdict returns in the one repair turn with every other failure of that verdict; that one removed in the repair settles the Task on its Verification; that one that remains settles the Task `failed` with nothing committed and prints `Decision needed:` in `roundfix deliver status`; and that a Decision Needed Line, a Result Status Note, the Loaded Skill List or a checkbox with no Result Gap neither fails the Task nor parks the Run (API Contracts 2 and 3, PRD Core Features 7 and 11 to 16).
6. MUST show, from the tests task_04 names and a run of them on the audited head, that a failing Integrated Repository Verification of a gated graph writes no QA Report and starts no QA Agent Session, settles the last integrated implementation Task `failed` with the reason of API Contract 4, writes one Return Commit, and that the next Run carries it and attempts that Task first with the return notice; that a second carry from the same Run meets the returned Task already held, carries nothing and refuses nothing, through the shared inspection and through the queue carry with the Run Worktree gone; that a returned Task a later Run settled again carries again with one provenance section that names the later Run, and that the earlier Run's Return Commit then leaves it `completed`; that the queue carry brings the Return Commit of a Run that settled no Task completed to the Item Branch while its Run Worktree is present; that the Run Time Ledger records the gated command, passing and failing, at the place `qa_gate` and never at `integrated`; and that a Run that entered on a red repository, a Run with no last integrated Task, an Unobserved Verification and a graph without a QA gate keep their behaviour of before this Spec (API Contracts 4 to 6, PRD Core Features 17 to 21).
7. MUST show that the user guide pages `docs/user-guide/context-driven-development.md`, `docs/user-guide/commands/implement.md` and `docs/user-guide/commands/deliver.md`, and the Roundfix skill references `baseline.md`, `implement.md` and `deliver.md`, describe the Hand-Back Check and its declaration, the Result Gap and its decision line, and the Integrated Repository Verification before the QA gate, and that no Behavior Surface is excused (PRD Core Feature 22).
8. MUST record Success Metrics 1, 2, 3 and 4 under the PRD's Unreachable Acceptance as post-merge checks with their `satisfied-by`, and never mark them passed.
9. MUST run the glossary check of `docs/agents/domain.md` over the terms this Spec adds and changes: **Hand-Back Check**, **Result Gap**, **Return Commit** and the revised **Integrated Repository Verification** and **Task Carry-Forward**.
10. MUST compare the Governed Paths the delivery changed with the Delivery Base, the merge base of the audited head with the default branch, and find none outside the paths of the Spec's `_authorization.md`.

## Subtasks

- [ ] Build the binary and reproduce Surface Transcript 1.
- [ ] Check the `handback.check` decision in a throwaway repository and in this repository's guide.
- [ ] Check the six invariants across the five Agent texts.
- [ ] Check the Result Gap, the settlement event fields and the return of a failing integrated tree from their tests.
- [ ] Record the post-merge Success Metrics, the glossary check and the Governed Path audit, and write the QA Report.

## Acceptance Criteria

- [ ] Every row of the QA matrix passes, or is recorded under the PRD's Unreachable Acceptance as a post-merge check.
- [ ] No row reads or writes the machine's Roundfix Home or the user's own configuration.

## Verification

- `newest="$(find 'docs/specs/0440-runs-close-clean-on-the-first-attempt/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Decisions (2026-12-09, the repeat of a carry over a returned Task), Goals, User Stories 1 to 5, Core Feature 1, Core Feature 2, Core Feature 3, Core Feature 4, Core Feature 5, Core Feature 6, Core Feature 7, Core Feature 8, Core Feature 9, Core Feature 10, Core Feature 11, Core Feature 12, Core Feature 13, Core Feature 14, Core Feature 15, Core Feature 16, Core Feature 17, Core Feature 18, Core Feature 19, Core Feature 20, Core Feature 21, Core Feature 22, Core Feature 23, Success Metric 1, Success Metric 2, Success Metric 3, Success Metric 4, Unreachable Acceptance.
- `_techspec.md` → Surface Transcript 1, API Contracts 1 to 6, Implementation Design (the six invariants), Testing Approach, Risks & Considerations.
- ADR-0480, ADR-0481, ADR-0482, ADR-0483.
