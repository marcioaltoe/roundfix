---
task: task_02
spec: 0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded
status: pending
type: qa
complexity: medium
---

# Task 02: Run the final QA gate

## Overview

Executes `qa-gate` as this Spec's authored terminal gate after task_01 settles, through the built `roundfix` binary in scratch Git repositories and the tests task_01 names, and writes the dated QA report.

## Requirements

1. MUST build the product with `go build -buildvcs=false` and run each product row under a fresh temporary `HOME`, passing `GOMODCACHE` and `GOCACHE`, read before `HOME` changes, unchanged; test suites and the repository Verification keep the session's own `HOME` and `TMPDIR`.
2. MUST prove Success Metric 1 through the built binary: in a scratch Git repository the gate creates, archive a Spec with `roundfix archive <slug> --qa-override --approval <text> --reason <text>` whose reason leaves fewer than 50 bytes under the target, and show the record keeps a three-sentence outcome whole; record the record's size.
3. MUST prove Success Metric 2 with `TestArchiveRecordShorteningKeepsGitLocatorsWhole` and `TestArchiveRecordStaysWithinTheTargetSize`, unchanged against the Delivery Base and passing.
4. MUST prove Success Metric 3 through the built binary: in the same scratch repository, add a paragraph and a `## Supplied QA evidence` section to the record, commit it, run `roundfix archive <slug> --pull-request 7`, and show with `git diff` that only the front matter gained `pull_request: "7"`; and record `TestPullRequestRecordChangeIsExactForAKeptBody` passing.
5. MUST prove Success Metric 4, the outside-evidence row: read the Archive Record of Spec 0433 with `git show 522b0c43:docs/history/specs/0433-the-review-selection-runs-on-sol-low.md` when the object is reachable, copy it into a scratch repository, run `roundfix archive --pull-request 1056` on it with the built binary and show that only `pull_request` was added. When the object is not reachable from the checkout, the row is blocked by environment and names that commit; the row records its source, the record the Supervisor wrote on the droplet on 2026-12-10.
6. MUST hold, against the Delivery Base, the bytes of `internal/cli/deliver_workflow.go`, `Makefile`, `go.mod`, `.roundfixrc.yml`, the CI workflows under `.github/workflows/`, every file under `.agents/skills/` and `skills/`, and every Archive Record under `docs/history/specs/`, and show that the Spec changed no Governed Path.
7. MUST run the glossary check of `docs/agents/domain.md`: the Spec adds and changes no term.

## Acceptance Criteria

- [ ] Success Metrics 1 to 3 hold with the evidence each requirement names.
- [ ] The outside-evidence row on the 0433 record holds, or is blocked by environment with its commit named, and records its source.
- [ ] The byte invariants and the Governed Path scope hold; the glossary check holds.
- [ ] The dated QA report is written in the Spec folder.

## Verification

- `newest="$(find 'docs/specs/0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals, Core Features 1-3, Success Metrics 1-4, Acceptance evidence.
- `_techspec.md` → API Contracts 1-3, Invariants 1-3, Testing Approach, Build Order 2.
- `references/2026-12-10-the-archive-record-outcome-is-cut-to-an-ellipsis-when-the-frontmatter-is-long.md`.
- ADR-0488, ADR-0247.
