---
task: task_05
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
status: pending
type: qa
complexity: high
---

# Task 05: Run the final QA gate

## Overview

Executes `qa-gate` as this Spec's authored terminal gate after every other
Task settles, through the built `roundfix` binary, and writes the dated QA
report.

## Requirements

1. MUST build the product with `go build -buildvcs=false` and run each product
   row under a fresh temporary `HOME`, passing `GOMODCACHE` and `GOCACHE`,
   read before `HOME` changes, unchanged; test suites and the repository
   Verification keep the session's own `HOME` and `TMPDIR`.
2. MUST reproduce Surface Transcript 1 (`roundfix profiles show`) and Surface
   Transcript 2 (`roundfix doctor`) of the TechSpec through the built binary.
3. MUST prove Success Metrics 1, 2 and 3 of the PRD, Success Metric 3 with a
   byte comparison of the Claude settings file before and after the command,
   and the unchanged exit code of `roundfix doctor` with and without each
   warning.
4. MUST prove that the `review` selections of the Recommended Profile and of
   this repository's `review` profile equal the maintainer's choice recorded
   in `references/review-measurement.md` and the PRD's Decisions; the row is
   blocked when no choice is recorded.
5. MUST run `roundfix profiles validate` in a repository without configured
   profiles to prove that the Codex adapter accepts `codex / gpt-6.2-sol / high`
   and the chosen `review` selections.
6. MUST hold, against the Delivery Base, the bytes of
   `internal/baseline/assets/decisions.json` and of every profile of
   `.roundfixrc.yml` other than `review` and `chore`.
7. MUST prove the auto-compact rule against outside evidence, the Claude Code
   settings reference (<https://code.claude.com/docs/en/settings-reference.md>,
   fetched 2026-12-07), which says of the `modelSettings` entry:
   "`autoCompactWindow`: a token count of `100000` or more, or `"auto"` for
   the window tuned for the model." and "For that model, the value takes
   precedence over a top-level autoCompactWindow in the same settings file":
   a model entry wins over the top-level window, and `"auto"` is reported as
   not a token count.
8. MUST run the glossary check of `docs/agents/domain.md` over the terms this
   Spec added or changed.

## Acceptance Criteria

- [ ] Both Surface Transcripts reproduce through the built binary.
- [ ] Success Metrics 1-3 hold, with the settings and Project Config bytes unchanged.
- [ ] The review selections equal the recorded choice, and the Codex adapter accepts them.
- [ ] The dated QA report is written in the Spec folder.

## Verification

- `newest="$(find 'docs/specs/0432-review-runs-on-sol-and-doctor-checks-the-model-declaration/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Success Metrics 1-3, User Stories 1-4, Decisions (01a252e5).
- `_techspec.md` → Surface Transcripts 1-2, Testing Approach, Interfaces (invariants 1-8).
- [references/sources.md](references/sources.md); ADR-0461, ADR-0462.
