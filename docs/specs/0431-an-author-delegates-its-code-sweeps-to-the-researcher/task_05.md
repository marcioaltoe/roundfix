---
task: task_05
spec: 0431-an-author-delegates-its-code-sweeps-to-the-researcher
status: pending
type: qa
complexity: high
---

# Task 05: Run the final QA gate

## Overview

The terminal gate of this Spec. It executes `qa-gate` over every PRD Success Metric through the built product, the generated files and the skills; it reads no harness transcript.

## Requirements

1. MUST confirm Success Metric 1: the four Author Subagent files the built `roundfix skills install --target project` generates state the delegation default, the one-path-or-one-command exception, the self-sweep with its report line, the Author Reading Budget of 20 with what it does not count and the `roundfix-reader` line, and no generated file carries a `maxTurns` line; this repository's files under `.claude/agents/` equal what the built product generates, and a second installation changes nothing.
2. MUST confirm Success Metric 2: the four authoring skills and the Roundfix skill's `references/modes.md` state the single continuation and the fresh start, and each skill's fallback paragraph is byte-identical to the Delivery Base.
3. MUST confirm Success Metric 3 by reproducing Surface Transcripts 2 and 3 of `_techspec.md` through the built product, and that without a `reader` entry none is generated and a left-over one is removed, and that a `tools` list under `reader` fails configuration loading.
4. MUST confirm Success Metric 4 by reproducing Surface Transcript 1 through the built `roundfix update check`, and the same block through `roundfix doctor`, in a temporary repository whose authoring skills are installed without a declaration; and that this repository's `skills.authoring` block and the configuration guide equal it, with no other block of `.roundfixrc.yml` changed against the Delivery Base.
5. MUST confirm Success Metric 5, the outside-evidence row, from `references/measurement.md`, which the Supervisor records before the Run from the harness transcripts of this Spec's authoring (temporal prerequisite; evidence owner: the Supervisor): each Author Subagent stayed within the budget, was continued at most once and kept its document's sections, beside the numbers of `references/sources.md` section 2, the Praetor's measurement of three adopting projects, which this Spec did not design. When the file is absent, record the row blocked with that reason.
6. MUST carry Success Metric 6 as the PRD's Unreachable Acceptance with its `satisfied-by`.
7. MUST run every built-product row under a fresh `HOME` that keeps `GOMODCACHE` and `GOCACHE`, and confirm that no path outside the thirteen of `_authorization.md` and the Spec's ungoverned paths changed among Governed Paths.
8. MUST run the glossary check of `docs/agents/domain.md` over the terms of `_prd.md` → Glossary, and record in the report the runtime and model each Task's Run used.

## Subtasks

- [ ] Reproduce the three Surface Transcripts and the generated files through the built product.
- [ ] Check the skills, the declaration and the measurement record.
- [ ] Record the evidence, the glossary check and each Task's profile.

## Acceptance Criteria

- [ ] Every Success Metric of `_prd.md` has a passing row, Success Metric 5 resting on the measurement record and Success Metric 6 carried as Unreachable Acceptance.

## Verification

- `newest="$(find 'docs/specs/0431-an-author-delegates-its-code-sweeps-to-the-researcher/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`
## References

- `_prd.md` → Success Metrics 1–6; Acceptance evidence; Unreachable Acceptance; Glossary
- `_techspec.md` → API Contracts 1–3; Surface Transcripts 1–3; Invariants; Testing Approach
