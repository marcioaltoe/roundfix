---
task: task_03
spec: 0428-a-task-that-creates-a-migration-names-the-tests-that-know-the-migration-list
status: completed
type: qa
complexity: high
---

# Task 03: Run the final QA gate

## Overview

The terminal gate of this Spec. It executes `qa-gate` over every PRD Success Metric and closes with the glossary check.

## Requirements

1. MUST confirm Success Metrics 1 and 2 by running the built `roundfix spec check --strict` over a temporary fixture repository whose pending Task creates a migration while a list test is named nowhere, then after naming it, and over this repository's active Specs, under a fresh `HOME` that keeps `GOMODCACHE` and `GOCACHE`.
2. MUST confirm Success Metric 3: both copies of the write-tasks skill and of the roundfix spec reference, and the spec guide, name the code.
3. MUST confirm Success Metric 4, the outside-evidence row resting on `references/sources.md` sections 2 and 3: the rule of `_techspec.md` → System Architecture names `migrate.test.ts` and `automatic-admission-registry.test.ts` among the measured tests.
4. MUST confirm that no Governed Path outside `_authorization.md` changed compared with the Delivery Base.
5. MUST check the glossary: the Migration Directory is defined in `CONTEXT.md`, and no term this Spec uses is left undefined.

## Subtasks

- [ ] Reproduce the finding through the built product.
- [ ] Audit the scope and the glossary.

## Acceptance Criteria

- [ ] Every Success Metric of `_prd.md` has a passing row, Success Metric 4 resting on the Indexus evidence.

## Verification

- `newest="$(find 'docs/specs/0428-a-task-that-creates-a-migration-names-the-tests-that-know-the-migration-list/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Success Metric 1; Success Metric 2; Success Metric 3; Success Metric 4; Acceptance evidence
- `_techspec.md` → API Contract 1; Coverage Map; Testing Approach
