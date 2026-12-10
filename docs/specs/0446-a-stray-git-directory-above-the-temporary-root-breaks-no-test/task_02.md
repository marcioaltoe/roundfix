---
task: task_02
spec: 0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test
status: completed
type: qa
complexity: medium
---

# Task 02: Run the final QA gate

## Overview

Executes `qa-gate` as this Spec's authored terminal gate after task_01 settles, through the built `roundfix` binary in scratch folders below a stray `.git` and the tests task_01 names, and writes the dated QA report.

## Requirements

1. MUST build the product with `go build -buildvcs=false` and run each product row under a fresh temporary `HOME`, passing `GOMODCACHE` and `GOCACHE`, read before `HOME` changes, unchanged; test suites and the repository Verification keep the session's own `HOME`, and only the rows that name it set `TMPDIR`.
2. MUST prove Success Metric 1: with `TMPDIR` set to a folder whose parent holds an empty `.git` directory, the six tests the PRD names pass; record the command and its output.
3. MUST prove Success Metric 2 with `TestPlanArchiveRelinkRefusesGitFailureInAWorkTree` and `TestUnresolvedEvidenceLinksNameTheReason`, unchanged against the Delivery Base and passing.
4. MUST prove Success Metric 3 through the built binary: in a scratch folder outside Git whose parent holds an empty `.git` directory, write a qualifying QA Report as the existing `qa-report accept` tests build it, run `roundfix qa-report accept` on it and record exit 0 and its output.
5. MUST prove Success Metric 4, the outside-evidence row: in the same scratch folder, record the output and exit code of `git rev-parse --show-toplevel`, which reports "not a git repository", next to the result of requirement 4.
6. MUST hold, against the Delivery Base, the bytes of every file under `internal/config/`, of ADR-0362, `Makefile`, `go.mod`, `.roundfixrc.yml`, the CI workflows under `.github/workflows/`, every file under `.agents/skills/` and `skills/`, and every file under `docs/user-guide/`, and show that the Spec changed no Governed Path.
7. MUST run the glossary check of `docs/agents/domain.md`: the Spec adds and changes no term.

## Acceptance Criteria

- [ ] Success Metrics 1 to 3 hold with the evidence each requirement names.
- [ ] The outside-evidence row on Git's own answer holds and records its source.
- [ ] The byte invariants and the Governed Path scope hold; the glossary check holds.
- [ ] The dated QA report is written in the Spec folder.

## Verification

- `newest="$(find 'docs/specs/0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`


## References

- `_prd.md` → Goals, Core Feature 1, Success Metrics 1-4, Acceptance evidence.
- `_techspec.md` → API Contract 1, Invariants 1-3, Testing Approach, Build Order 2.
- `references/2026-12-10-the-qa-report-git-root-search-breaks-on-a-stray-git-directory-above-it.md`.
- ADR-0489, ADR-0362.
