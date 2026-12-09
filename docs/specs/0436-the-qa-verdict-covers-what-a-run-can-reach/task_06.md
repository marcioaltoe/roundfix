---
task: task_06
spec: 0436-the-qa-verdict-covers-what-a-run-can-reach
status: pending
type: qa
complexity: high
---

# Task 06: Run the final QA gate

## Overview

Executes `qa-gate` as this Spec's authored terminal gate after every other Task settles, through the built `roundfix` binary and the test seams the Tasks named, and writes the dated QA report. This Spec's own Run runs on the rules it replaces, so its own report still holds the Pull Request row and the declared row of Success Metric 7 as the installed rules require.

## Requirements

1. MUST build the product with `go build -buildvcs=false` and run each product row under a fresh temporary `HOME`, passing `GOMODCACHE` and `GOCACHE`, read before `HOME` changes, unchanged; test suites and the repository Verification keep the session's own `HOME` and `TMPDIR`.
2. MUST reproduce through the built binary, in scratch Git repositories the gate creates under a temporary directory, each Surface Transcript of the TechSpec with only its declared variations: Surface Transcript 1, the list with no open check; Surface Transcript 2, the list with one overdue check and one that waits for the merge; Surface Transcript 3, the list as JSON with no open check; Surface Transcript 4, closing a check as met; Surface Transcript 5, closing the same check again; Surface Transcript 6, `roundfix qa-report accept` on a report with two skipped rows; and Surface Transcript 7, the status view's `Post-merge checks:` line between `Delegated decisions` and `Sources`.
3. MUST prove Success Metric 1: in a scratch Spec whose PRD declares one criterion with `owner:` and `due:`, the Daemon QA gate tests task_02 and task_03 name show a seeded report with no Pull Request row and no row for the declared criterion settling `completed` on a `pass` verdict, and through the built binary `roundfix archive` writes an Archive Record whose `post_merge_checks` lists the check; `roundfix post-merge list` shows it open with its owner; after `roundfix post-merge close` with `--met`, the list no longer shows it and the Archive Record has the same bytes, compared with `cmp`.
4. MUST prove Success Metric 2 through the built binary: a QA Report that holds a `skipped` row is refused by `roundfix qa-report accept`, `roundfix settle` and `roundfix archive`, once with a `pass` verdict and once with a `partial` one, and each refusal names the row.
5. MUST prove Success Metric 3 with the Daemon QA gate tests task_03 names: with two Tasks completed by an earlier Run and carried forward, the seeded report holds, before the Agent Session opens, `M1` and `M2` with the runtime, the model and the effort of every Task and the Run that completed it; a report in which one of those rows was changed is refused by Daemon settlement and, through the built binary, by `roundfix qa-report accept`.
6. MUST prove Success Metric 4: the built binary refuses a malformed `qa.environment` by the key's name, and the Daemon and Delivery Queue tests task_03 names show, for a profile of one variable, one storage directory, one host and one service with the variable unset, no QA Agent Session, no QA Report, a park in the environment Park Class naming the variable and never its value, and a Delivery Retry that runs the gate once the variable is set. A row sets a second variable to a sentinel value beside a missing entry and shows the sentinel in no output (invariant 6).
7. MUST prove Success Metric 5 through the built binary `roundfix spec check --strict` in a scratch Git repository: a PRD committed after the reference `unreachable-acceptance.md` is reported, by name, for a declaration with no owner, for a missing section and for a deadline that is not a whole number of days, and the strict check refuses each; a PRD committed before the reference is not reported.
8. MUST prove Success Metric 6, the outside-evidence row, against evidence this Spec did not author: the QA Report of Spec 0430 of this repository, read with `git show` at the `source_revision` its Archive Record under `docs/history/specs/` names, copied into a scratch repository at the same path, is refused by the built `roundfix qa-report accept` naming rows 1 and 4. The row records its source: `references/qa-verdict-census.md`, which counts "Skipped | 2 | roundfix 0430, rows 1 and 4", measured by the Supervisor from 12 repositories this Spec did not build.
9. MUST record Success Metric 7 as the PRD's `## Unreachable Acceptance` declares it. This Spec's own Run runs on the installed rules, so the row of Success Metric 7 is blocked as declared and the Pull Request row is the pre-PR row, each read as ADR-0167 and ADR-0343 read them today; neither is a defect of this Spec.
10. MUST prove that a report written before this Spec reads as before: a report with a pre-PR Pull Request row and a declared-blocked row is accepted by the built `roundfix qa-report accept` with the verdict it had, and a declaration without `owner:` and `due:` is archived under `unproven` as today and is not listed by `roundfix post-merge list`.
11. MUST hold, against the Delivery Base, the bytes of `Makefile`, `go.mod`, `.roundfixrc.yml`, the CI workflows under `.github/workflows/`, `skills/baseline_skill_contract_test.go`, `docs/references/coverage-record.json` and every Archive Record already under `docs/history/specs/`; and show that the `### QA settlement` section is identical in the qa-gate, archive-spec and Roundfix skills.
12. MUST prove the two Baseline clauses: `clause.autonomous.loop-01-qa-once` and `clause.spec.project-constraints-06-outside-evidence` keep their ids and gain no `replaces` key, their text is the text of API Contract 12, the diff of `internal/baseline/assets/modules/` against the Delivery Base changes no other clause, and the plan of `roundfix baseline update --repo <scratch adopter> --format json`, run through the built binary without confirmation against a scratch adopter set up with the Delivery Base's Baseline, shows both as changed clauses and none as removed or added.
13. MUST run the glossary check of `docs/agents/domain.md` over the terms this Spec adds and changes: **Post-Merge Check**, **Machine Fact Row**, **QA Environment Profile**, **Unreachable Acceptance**, **QA Report**, **Archive Record** and **Follow-up Command**.

## Acceptance Criteria

- [ ] Surface Transcripts 1 to 7 reproduce through the built binary.
- [ ] Success Metrics 1 to 5 hold with the evidence each requirement names.
- [ ] The outside-evidence row on the QA Report of Spec 0430 holds and records its source.
- [ ] Success Metric 7 is recorded as declared.
- [ ] An older report and an older declaration read as before.
- [ ] The byte invariants, the two Baseline clauses and the glossary check hold.
- [ ] The dated QA report is written in the Spec folder.

## Verification

- `newest="$(find 'docs/specs/0436-the-qa-verdict-covers-what-a-run-can-reach/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → User Stories 1-6, Success Metrics 1-7, Core Features 1-16, Unreachable Acceptance.
- `_techspec.md` → Surface Transcripts 1-7, API Contracts 1-13, Data Models (invariants 1-6), Testing Approach, Build Order 6.
- `references/qa-verdict-census.md` → Rows that did not pass (Skipped).
- ADR-0467, ADR-0468, ADR-0469, ADR-0167, ADR-0343, ADR-0080, ADR-0154, ADR-0258.
