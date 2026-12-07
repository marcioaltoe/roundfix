---
task: task_02
spec: 0430-a-machine-restricts-the-runtimes-its-runs-select
status: pending
type: qa
complexity: high
---

# Task 02: Run the final QA gate

## Overview

The terminal gate of this Spec. It executes `qa-gate` over every PRD Success Metric through the built product.

## Requirements

1. MUST confirm Success Metrics 1–3 by running the built `roundfix profiles validate` and `roundfix deliver start` under a fresh `HOME` that keeps `GOMODCACHE` and `GOCACHE`, over a temporary repository whose Project Config has a `codex` preferred with a `claude` fallback and a `claude`-only category, with and without `runs.allowed_runtimes: [codex]` in User Config and with the key in Project Config, using the fake ACP proof the CLI tests use when no real runtime is reachable.
2. MUST confirm Success Metric 4, the outside-evidence row resting on `references/sources.md` section 2: on the droplet `dev-runs-test`, `roundfix profiles validate` with the built binary and `runs.allowed_runtimes: [codex]` in a temporary User Config lists only Codex tuples.
3. MUST confirm that the guide documents the key, both messages and the User-Config-only rule.
4. MUST record in the report the runtime and model each Task's Run used.

## Subtasks

- [ ] Reproduce the restriction through the built product.
- [ ] Record the evidence and each Task's profile.

## Acceptance Criteria

- [ ] Every Success Metric of `_prd.md` has a passing row, Success Metric 4 resting on the droplet evidence.

## Verification

- `newest="$(find 'docs/specs/0430-a-machine-restricts-the-runtimes-its-runs-select/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`
## References

- `_prd.md` → Success Metrics 1–4; Acceptance evidence
- `_techspec.md` → API Contract 1; API Contract 2; Testing Approach
