---
task: task_05
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
status: completed
type: qa
complexity: high
---

# Task 05: Run the final QA gate

## Overview

The terminal gate of this Spec. It executes `qa-gate` over every PRD Success Metric through the built product, and it closes with the glossary check.

## Requirements

1. MUST reproduce `_techspec.md` → Surface Transcript 1 through the built `roundfix` binary over a temporary repository whose Spec leaves a Surface Transcript ungated, under a fresh `HOME` that keeps `GOMODCACHE` and `GOCACHE` from the session, and confirm that no Delivery Queue was created.
2. MUST run the built `roundfix spec check --strict` over temporary Specs copied from `references/sources.md` section 2: the `task_04.md` Verification before Legatus PR #13, the Requirement 13 before Legatus PR #14, and a resource ceiling with no build named. Each is refused with `SC-VERIFY-SELECTOR-UNPROVEN`, `SC-REQUIREMENT-PATHS-EXCLUSIVE` or `SC-MEASUREMENT-BUILD-UNNAMED`, and the text after each fix passes. This is the outside-evidence row of Success Metric 7, whose source is the Legatus repository's own account, committed in `references/sources.md`.
3. MUST run the built `roundfix spec check` over a temporary Spec holding the command quoted in the adopted 2026-11-20 entry and confirm `SC-VERIFY-VACUOUS-COMMAND`.
4. MUST confirm Success Metric 6: `roundfix spec check` reports no error on any active Spec of this repository, the corpus golden lists the three new codes at 0, and ADR-0455, ADR-0456, the glossary entry **Measured Build** and the `write-tasks` skill state the rules.
5. MUST audit the changed files against `_authorization.md`: the three Governed Paths it bounds are the only Governed Paths changed, and no Makefile, CI workflow, `go.mod`, lint configuration, `CHANGELOG.md` or version file changed, compared with the Delivery Base.
6. MUST check the glossary: every term this Spec adds is defined in `CONTEXT.md`, and no term it uses is left undefined.

## Subtasks

- [ ] Reproduce Surface Transcript 1 through the built product.
- [ ] Run the three Legatus rows and the 2026-11-20 row through the built product.
- [ ] Audit the active corpus, the records, the scope and the glossary.

## Acceptance Criteria

- [ ] Every Success Metric of `_prd.md` has a passing row, Success Metric 7 resting on the Legatus account.
- [ ] The scope audit finds only the authorized Governed Paths.

## Verification

- `newest="$(find 'docs/specs/0422-spec-check-refuses-task-authoring-defects-before-the-queue/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Success Metric 1; Success Metric 2; Success Metric 3; Success Metric 4; Success Metric 5; Success Metric 6; Success Metric 7; Acceptance evidence; Unreachable Acceptance
- `_techspec.md` → Surface Transcript 1; API Contract 1; API Contract 2; Coverage Map
- `_authorization.md` → Limits
- [`references/sources.md`](references/sources.md), sections 1, 2 and 3 (reported by legatus, 2026-12-01)
