---
task: task_02
spec: 0424-a-qa-report-is-written-and-seeded-once
status: completed
type: qa
complexity: high
---

# Task 02: Run the final QA gate

## Overview

The terminal gate of this Spec. It executes `qa-gate` over every PRD Success Metric and closes with the glossary check.

## Requirements

1. MUST confirm Success Metrics 1 and 2 by running the built `roundfix spec check` mechanical stage, or the tests named by task_01, over reports with a repeated `surfaces` key, a second front-matter block and `## Findings` twice, and reading the named reason of each.
2. MUST rebuild in a temporary repository the Vortex sequence of `references/sources.md` section 2, the outside-evidence row of Success Metric 6 resting on the Vortex account, and confirm that the next QA pass imports no report the branch removed.
3. MUST confirm Success Metric 5: ADR-0457 is accepted and ADR-0194 lists it in `amended_by`, and `roundfix spec check` reports no error on any active Spec.
4. MUST audit the changed files against `_authorization.md`: no Governed Path changed, compared with the Delivery Base.
5. MUST check the glossary: no term this Spec uses is left undefined.

## Subtasks

- [ ] Reproduce the refusals and the import rule.
- [ ] Audit the records, the scope and the glossary.

## Acceptance Criteria

- [ ] Every Success Metric of `_prd.md` has a passing row, Success Metric 6 resting on the Vortex account.

## Verification

- `newest="$(find 'docs/specs/0424-a-qa-report-is-written-and-seeded-once/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Success Metric 1; Success Metric 2; Success Metric 3; Success Metric 4; Success Metric 5; Success Metric 6; Acceptance evidence
- `_techspec.md` → Coverage Map; Testing Approach
- `_authorization.md` → Limits
- [`references/sources.md`](references/sources.md), section 2 (reported by vortex, 2026-11-26)
