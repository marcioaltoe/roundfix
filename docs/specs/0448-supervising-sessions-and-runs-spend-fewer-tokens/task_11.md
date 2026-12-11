---
task: task_11
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: pending
type: qa
complexity: high
---

# Task 11: Run the final QA gate

## Overview

Execute the `qa-gate` skill as this Spec's authored terminal gate after every implementation Task settles. The gate proves through the built product and the Spec's tests that a Queue Wait returns each decision event once and nothing else, that a retry proves handed-back work again without an Agent turn when only the environment failed its Verification, that the Run report and the queue status show the Turn Usage of each stage with the pre-PR review apart, and that the Roundfix skill and the Baseline carry the guidance for supervising sessions.

## Requirements

1. MUST build the product binary from the audited head and reproduce Surface Transcript 1 and Surface Transcript 2 of the TechSpec through it: every line of standard output and standard error, in order, and the exit codes 0 and 2, with only each transcript's declared controlled variations. Surface Transcript 1 runs in a throwaway Git repository under a fresh temporary `HOME`; the commands under that `HOME` receive `GOMODCACHE` and `GOCACHE` read before `HOME` changes, as the qa-gate skill's section "A fresh home keeps the host toolchains" lists them, and those two locations are the exception to reading the real home directory.
2. MUST show, from the tests task_01, task_02 and task_03 name and a run of them on the audited head, that a Queue Wait returns on each event kind of API Contract 1 with its `Event:`, `Queue:` and `Item:` lines and the `roundfix-deliver-wait/v1` JSON form; stays blocked and silent on Task progress, a stage change and a capacity wait; reports no event twice; reports `ended`, `owner-gone` and `none`; reports each event once between two concurrent waits; and that a wait interrupted before its output exits 130 and records nothing, 130 being 128 plus SIGINT's number 2 as the GNU Bash Reference Manual's section 3.7.5 "Exit Status" states (PRD Core Features 1 to 4).
3. MUST show, from the tests task_04 and task_05 name and a run of them on the audited head, that a Verification Rerun settles a passing Task with zero Agent prompts, parks a repeated environment failure with `verification-rerun-environment: <task>` under Park Class `environment`, leaves a failure caused by the work and a Task that is not a candidate to today's retry with its Agent turn, never classifies a failure by a model, and that a rerun waiting for the Machine Verification Capacity is listed as a waiter and neither fails nor parks (API Contract 2, PRD Core Features 9 to 11).
4. MUST show, from the tests task_07 and task_08 name and a run of them on the audited head, that `roundfix runs show`, the Implement summary and `roundfix deliver status` print one usage line per stage, `Verification Rerun <task>: no Agent turn` and the `Pre-PR review` line after the total, that an unreported prompt is never printed as zero, and that the queue's token total is the same before and after a pre-PR review usage is journaled (API Contract 3, PRD Core Features 12 and 13, Success Metric 6).
5. MUST show that the `Supervising sessions` section of the Roundfix skill and this repository's `docs/agents/autonomous-work.md` state the three rules of PRD Core Features 5, 7 and 8, that no reference of the Roundfix skill tells a session to poll or arm a watcher on a timer, and that the built binary's Doctor Command still recommends an auto-compact window of 300,000 tokens and writes no Claude setting (PRD Core Feature 6).
6. MUST compare with the Delivery Base, the merge base of the audited head with the default branch, and find byte-identical: the guidance of `clause.autonomous.supervisor-prohibition`, the skill's `setup` reference, ADR-0462 and `docs/references/coverage-record.json`; and find no Governed Path the delivery changed outside the `paths:` of the Spec's `_authorization.md`.
7. MUST show that the new ADR amends ADR-0198, that ADR-0198 carries its `Amended by` notice and that `.secondbrain-export` lists it (PRD Core Feature 14).
8. MUST record Success Metrics 1, 2, 3 and 5 under the PRD's Unreachable Acceptance as post-merge checks with their `satisfied-by`, and never mark them passed.
9. MUST run the glossary check of `docs/agents/domain.md` over the terms this Spec adds and changes: **Queue Wait**, **Verification Rerun** and the changed **Turn Usage**.

## Subtasks

- [ ] Build the binary and reproduce Surface Transcripts 1 and 2.
- [ ] Check the Queue Wait, the Verification Rerun and the stage lines from their tests.
- [ ] Check the guidance and the Doctor line.
- [ ] Run the byte invariants against the Delivery Base, the Governed Path audit and the glossary check.
- [ ] Record the post-merge Success Metrics and write the QA Report.

## Acceptance Criteria

- [ ] Every row of the QA matrix passes, or is recorded under the PRD's Unreachable Acceptance as a post-merge check.
- [ ] No row reads or writes the machine's Roundfix Home or the user's own configuration.

## Verification

- `newest="$(find 'docs/specs/0448-supervising-sessions-and-runs-spend-fewer-tokens/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals, User Stories 1 to 7, Core Feature 1, Core Feature 2, Core Feature 3, Core Feature 4, Core Feature 5, Core Feature 6, Core Feature 7, Core Feature 8, Core Feature 9, Core Feature 10, Core Feature 11, Core Feature 12, Core Feature 13, Core Feature 14, Success Metric 1, Success Metric 2, Success Metric 3, Success Metric 4, Success Metric 5, Success Metric 6, Unreachable Acceptance, Glossary.
- `_techspec.md` → Surface Transcript 1, Surface Transcript 2, API Contracts 1 to 3, Implementation Design (invariants 1 to 5), Coverage Map, Testing Approach, Risks & Considerations.
- ADR-0491, ADR-0492, ADR-0198, ADR-0199, ADR-0462, ADR-0414, ADR-0460.
