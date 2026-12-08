---
task: task_02
spec: 0433-the-review-selection-runs-on-sol-low
status: pending
type: qa
complexity: high
---

# Task 02: Run the final QA gate

## Overview

Executes `qa-gate` as this Spec's authored terminal gate after Task 01
settles, through the built `roundfix` binary, and writes the dated QA report.

## Requirements

1. MUST build the product with `go build -buildvcs=false` and run each product
   row in a new Git repository under a fresh temporary `HOME`, passing
   `GOMODCACHE` and `GOCACHE`, read before `HOME` changes, unchanged; test
   suites and the repository Verification keep the session's own `HOME` and
   `TMPDIR`.
2. MUST reproduce Surface Transcript 1 (`roundfix profiles show`) of the
   TechSpec through the built binary.
3. MUST prove Success Metrics 1, 2 and 3 of the PRD; Success Metric 2 with a
   byte comparison of the Project Config before and after
   `roundfix profiles check`, and its exit code 0.
4. MUST prove, by comparing the `roundfix profiles show` output of a binary
   built at the Delivery Base with that of the built product, that every
   block other than `review` keeps its selections and rationale lines, and
   that the only other difference is the snapshot date.
5. MUST run `roundfix profiles validate` in a repository without configured
   profiles to prove that the Codex adapter accepts
   `codex / gpt-6.2-sol / low`.
6. MUST hold, against the Delivery Base, the bytes of
   `internal/cli/cli_test.go` and of every profile of `.roundfixrc.yml` other
   than `review`.
7. MUST prove the `review` choice against outside evidence, the review
   measurement of 2026-12-07 that the Supervisor ran over eight merged Pull
   Requests before this Spec was authored,
   [references/review-measurement.md](references/review-measurement.md),
   whose summary row reads "| `gpt-6.2-sol` at `low` | 2 | 17 (2 + 15) | 16 |
   52% (17 of 33) | 5.85 | 103 |": the preferred `review` selection the
   product prints is the candidate of that row, the one with the most known
   defects and real findings of the three, and its rationale line names the
   measurement and its date with no figure (ADR-0180).
8. MUST run the glossary check of `docs/agents/domain.md` over the terms this
   Spec added or changed.

## Acceptance Criteria

- [ ] Surface Transcript 1 reproduces through the built binary.
- [ ] Success Metrics 1-3 hold, with the Project Config bytes unchanged by `roundfix profiles check`.
- [ ] Every category other than `review` keeps the snapshot of 2026-12-08, and the Codex adapter accepts the new `review` selection.
- [ ] The dated QA report is written in the Spec folder.

## Verification

- `newest="$(find 'docs/specs/0433-the-review-selection-runs-on-sol-low/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Success Metrics 1-3, User Stories 1-2, Core Features 1-7, Decisions (decisions 01a252e5 and 01a2531d).
- `_techspec.md` → Surface Transcript 1, Testing Approach, Interfaces (invariants 1-7), API Contract 1.
- [references/review-measurement.md](references/review-measurement.md); ADR-0463, ADR-0461, ADR-0180.
