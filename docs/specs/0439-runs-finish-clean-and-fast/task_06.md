---
task: task_06
spec: 0439-runs-finish-clean-and-fast
status: pending
type: qa
complexity: high
---

# Task 06: Run the final QA gate

## Overview

Execute the `qa-gate` skill as this Spec's authored terminal gate after every implementation Task settles. The gate proves through the built product that the report reads a Run Time Ledger and prints it per repository and per Machine Label, that its four Surface Transcripts hold, and that nothing a Run does or an existing command prints changed.

## Requirements

1. MUST build the product binary from the audited head and reproduce Surface Transcripts 1, 2, 3 and 4 of the TechSpec through it, every line of stdout and stderr and the exit code.
2. MUST run every row that reads Run data with the built binary under a fresh temporary `HOME` and a Roundfix Home of its own, never the machine's: the Run of this Spec runs on an owner binary older than the Spec, records no ledger, and leaves the machine's Run Database at the previous schema version, which the built report refuses with exit 1 (TechSpec, Risks). The commands under the fresh `HOME` receive `GOMODCACHE` and `GOCACHE` read before `HOME` changes, as the qa-gate skill's section "A fresh home keeps the host toolchains" lists them; those two locations are the exception to reading the real home directory.
3. MUST seed that Roundfix Home with Implement Runs, ledgers and spans written through task_01's store functions by a throwaway program the gate keeps under its temporary directory, with two Machine Labels, two checkouts of one repository, one Run without a ledger, one Run-less Run Slot Wait and one Repeated Failure, and show that `roundfix runs report`, with and without `--all`, `--spec` and `--format json`, prints figures that match the seeded rows by hand count.
4. MUST show that `roundfix runs list`, `roundfix runs show`, `roundfix runs causes` and `roundfix events` keep their output and flags on the same seeded home (PRD Core Feature 25), and that `roundfix gc` keeps the fields of its `Rows` line while it removes a Run-less span older than the Run Retention window.
5. MUST show, from the task_02 evidence and the `TaskCycle` test of a recorder that drops every span, that recording changes no Run outcome, Task result or Verification verdict (Success Metric 5).
6. MUST record Success Metrics 1, 2 and 4 under the PRD's Unreachable Acceptance as post-merge checks with their `satisfied-by`, and never mark them passed.
7. MUST run the glossary check of `docs/agents/domain.md` over the terms this Spec adds and changes: **Run Time Ledger**, **Run Time Span**, **Machine Label**, **Delivery Report** and the revised **Run Retention**.
8. MUST compare the Governed Paths the delivery changed with the Delivery Base, the merge base of the audited head with the default branch, and find none outside the four of the Spec's `_authorization.md`.

## Subtasks

- [ ] Build the binary and reproduce the four Surface Transcripts.
- [ ] Seed an isolated Roundfix Home and check the report's figures and its scopes.
- [ ] Check the unchanged commands, the retention sweep and the dropping-recorder evidence.
- [ ] Record the post-merge Success Metrics, the glossary check and the Governed Path audit.
- [ ] Write the QA Report.

## Acceptance Criteria

- [ ] Every row of the QA matrix passes, or is recorded under the PRD's Unreachable Acceptance as a post-merge check.
- [ ] No row reads or writes the machine's Roundfix Home.

## Verification

- `newest="$(find 'docs/specs/0439-runs-finish-clean-and-fast/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals, User Stories 1 to 6, Core Features 1 to 27, Success Metrics 1 to 5, Unreachable Acceptance.
- `_techspec.md` → Surface Transcript 1, Surface Transcript 2, Surface Transcript 3, Surface Transcript 4, API Contracts 1 to 4, Testing Approach, Risks.
- ADR-0475.
