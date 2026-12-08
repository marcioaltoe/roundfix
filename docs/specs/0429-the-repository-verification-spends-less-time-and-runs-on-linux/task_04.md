---
task: task_04
spec: 0429-the-repository-verification-spends-less-time-and-runs-on-linux
status: pending
type: qa
complexity: high
---

# Task 04: Run the final QA gate

## Overview

The terminal gate of this Spec. It executes `qa-gate` over every PRD Success Metric, measuring on the droplet where the Run executes, and records the Agent Selection Profile and model each Task used.

## Requirements

1. MUST confirm Success Metrics 1, 2 and 6 by running `go test -count=1 -json -parallel 16 ./...` on the droplet with no other Run verifying, as the first step of the gate, before writing any report or evidence file into the checkout (the suite's guard fails a package when the checkout changes while it runs; write the output under a temporary directory and copy it into the evidence folder after the suite exits): first at the Delivery Base, in a temporary worktree the gate creates and removes, then at the candidate, recording for each the wall time, the load average before and after, and the elapsed time of `internal/cli`, `internal/baseline` and the three tests Success Metric 6 names; Success Metrics 1, 2 and 6 pass when each candidate time (suite wall, each of the two packages, each of the three tests, a test whose cases run in parallel at the candidate measured by its package's elapsed time instead of its own) is at most 105% of the same time at the Delivery Base.
2. MUST confirm Success Metric 3 through the process-count test of task_01 and one `roundfix baseline assets sync --check` style run of the built product that the asset-sync tests already exercise, comparing its findings with the Delivery Base.
3. MUST confirm Success Metric 4 by running `make fmt-check` on the droplet over a clean tree and over a tree with one misformatted file.
4. MUST confirm Success Metric 5 by listing the test functions of `internal/baseline`, `internal/spec`, `internal/daemon`, `internal/cli`, `internal/gittest` and `internal/verifyselect` with `go test -list '.*'` (and the `repocontract` tag for `internal/verifyselect`) at the Delivery Base and at the candidate, and reporting none removed.
5. MUST record in the report, for each Task, the runtime, model and reasoning effort its Run used, read from the Run's events with `roundfix runs show <run-id> --json` for the Runs of this Spec that `roundfix runs list` names; never inferred from configuration.
6. MUST confirm that no Governed Path outside `_authorization.md` changed compared with the Delivery Base.

## Subtasks

- [ ] Measure the suite on the droplet.
- [ ] Compare the test functions and audit the scope.
- [ ] Record each Task's profile.

## Acceptance Criteria

- [ ] Every Success Metric of `_prd.md` has a passing row, Success Metric 6 resting on the GitHub run of `references/sources.md` section 2, whose timings that section records as GitHub published them; the gate compares against that record and does not need to reach GitHub.

## Verification

- `newest="$(find 'docs/specs/0429-the-repository-verification-spends-less-time-and-runs-on-linux/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`
## References

- `_prd.md` → Success Metric 1; Success Metric 2; Success Metric 3; Success Metric 4; Success Metric 5; Success Metric 6; Acceptance evidence
- `_techspec.md` → Coverage Map; Testing Approach
