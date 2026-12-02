---
task: task_02
spec: 0423-spec-check-reads-verification-operands-and-expectations-as-written
status: completed
type: qa
complexity: high
---

# Task 02: Run the final QA gate

## Overview

The terminal gate of this Spec. It executes `qa-gate` over every PRD Success Metric through the built product and closes with the glossary check.

## Requirements

1. MUST run the built `roundfix spec check --stage tasks` over a temporary Spec whose Task's Verification greps a 256-byte phrase, under a fresh `HOME` that keeps `GOMODCACHE` and `GOCACHE` from the session, and confirm it reports findings rather than `file name too long`.
2. MUST run the built `roundfix spec check --run-verification` over a temporary Spec whose Task holds the expectation shape of `references/sources.md` section 2, the outside-evidence row of Success Metric 4 resting on the Quaestor's measurement, and confirm that the probe lists one command for the Task and never runs `chave`.
3. MUST confirm Success Metric 3: `roundfix spec check` reports no error on any active Spec of this repository.
4. MUST audit the changed files against `_authorization.md`: no Governed Path, guide, skill, glossary entry or ADR changed, compared with the Delivery Base.
5. MUST check the glossary: no term this Spec uses is left undefined.

## Subtasks

- [ ] Reproduce both fixes through the built product.
- [ ] Audit the active corpus, the scope and the glossary.

## Acceptance Criteria

- [ ] Every Success Metric of `_prd.md` has a passing row, Success Metric 4 resting on the Quaestor's measurement.

## Verification

- `newest="$(find 'docs/specs/0423-spec-check-reads-verification-operands-and-expectations-as-written/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Success Metric 1; Success Metric 2; Success Metric 3; Success Metric 4; Acceptance evidence
- `_techspec.md` → Coverage Map; Testing Approach
- `_authorization.md` → Limits
- [`references/sources.md`](references/sources.md), sections 1 and 2 (reported by quaestor, 2026-11-20)
