---
task: task_04
spec: 0443-the-verification-capacity-fits-the-machine
status: pending
type: qa
complexity: medium
---

# Task 04: Run the final QA gate

## Overview

The Daemon runs `qa-gate` in the approved MacBook Run window. Use the Run-built CLI, preserve the standard gate evidence, and record what remains a post-release observation.

## Requirements

1. MUST walk every Run-verifiable story and criterion across Task 01 through Task 03 using fresh temporary Roundfix Homes and test repositories. Keep the existing toolchain and caches available to the tests.
2. MUST prove default admission, explicit override and off, FIFO under a mixed old/new reader, and the new template read by a prior delivery-base binary or pinned legacy fixture. Record how the legacy binary or fixture was identified.
3. MUST exercise Surface Transcript 1 and Surface Transcript 2 through the Run-built CLI in controlled fixtures. Verify a timed acquisition contributes to the expected wait data, and read-only diagnostics do not modify existing operator configuration.
4. MUST confirm the reviewed candidate changes only the declared behavior and granted paths and supplies the standard repository Verification as the Daemon reports it. Use native Verification in the approved MacBook window under ADR-0452. Use synthetic Linux inputs. Preserve the separation between task and verification capacity under ADR-0056. Carry the PRD's unreachable production rows as declared and identify the operational follow-up without asserting the KPI was met.
5. MUST perform the glossary check and write the dated QA Report through the normal verdict contract.

## Subtasks

- [ ] Confirm fixtures, binary provenance and the declared Run boundary.
- [ ] Exercise cross-version settings, admission and Doctor behavior.
- [ ] Account for granted paths, glossary, Daemon Verification and post-release rows.

## Acceptance Criteria

- [ ] The dated report maps every candidate-verifiable row to observed evidence with both command streams where applicable.
- [ ] The report names the built CLI, the previous reader used, Daemon Verification, and the comparison scope.
- [ ] The report lists production KPIs as post-release observations under the PRD's unreachable declarations.

## Context

- instruction: `.agents/skills/qa-gate/SKILL.md`
- instruction: `docs/agents/domain.md`

## Verification

- `newest="$(find 'docs/specs/0443-the-verification-capacity-fits-the-machine/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- [_prd.md](./_prd.md) → User Stories 1–3, Core Features 1–5, Success Metrics 1–3, Unreachable Acceptance.
- [_techspec.md](./_techspec.md) → Surface Transcripts, Testing Approach, Build Order 4.
