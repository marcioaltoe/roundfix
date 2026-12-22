---
task: task_02
spec: 0455-codex-reviews-verify-selection-with-retained-history
status: completed
type: qa
complexity: low
---

# Task 02: Run the final QA gate

## Overview

Verify the implementation against the reported failure and audit the receipt and refusal behavior before delivery.

## Requirements

1. MUST run the regression tests and inspect the failing baseline evidence from Task 01. Verify that the positive cases cross the old response limit, that both observed receipts name the expected session and selection, and that the final failure submits no further prompt.
2. MUST inspect the three negative controls in the implementation and correlate each with its actual result. Record any mismatch between the fixture and the asserted failure as a finding.
3. MUST verify the independent outside-evidence row in the Tasks manifest using the ACPX named session JSON reference.
4. MUST check bounded scope, glossary and the repository Verification result per the QA gate. Record each criterion in the QA Report, with a verdict and literal evidence.
5. MUST verify the corrective Task's allocation regression and large-history behavior, including unrelated keys before and after history. Record the distinction between the existing process buffer and allocations made by the budget check.

## Subtasks

- [ ] Inspect the diff and run the process regression and refusal controls.
- [ ] Compare fixture shape and response size with outside evidence.
- [ ] Record the glossary check, scope and verdict.

## Acceptance Criteria

- [ ] The QA Report records first and continued prompt results, exact receipt checks, prompt counts and the negative controls.
- [ ] The report records the outside-evidence row with its independent source and the declared-scope check.

## Context

- instruction: `.agents/skills/qa-gate/SKILL.md`
- instruction: `docs/agents/domain.md`
- instruction: `docs/references/acpx-named-session-json.md`

## Verification

- `newest="$(find 'docs/specs/0455-codex-reviews-verify-selection-with-retained-history/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- [_prd.md](./_prd.md) → Success Metric 1, Success Metric 2.
- [_techspec.md](./_techspec.md) → Testing Approach and Risks & Considerations.
- [_tasks.md](./_tasks.md) → Outside-evidence acceptance.

## Invalidation

- Date: `2026-12-22`
- QA Report: `qa/qa-report-2026-12-21.md`
- Dependencies not completed: `task_03`
