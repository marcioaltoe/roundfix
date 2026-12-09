---
task: task_03
spec: 0435-the-http-route-candidate-collection-skips-test-files
status: completed
type: qa
complexity: high
---

# Task 03: Run the final QA gate

## Overview

Executes the qa-gate skill as the authored terminal gate of this Spec, after Tasks 01 and 02 settle. It proves through the built `roundfix` binary that a repository whose tests call HTTP methods gets its Baseline plan, and that a repository whose route sources exceed a bound is told which bound, the measure and the files, in `roundfix baseline update`, `roundfix baseline plan` and `roundfix release plan`.

## Requirements

1. MUST execute the qa-gate skill and write the spec-local dated QA report with a matrix derived from the PRD's Success Metrics 1 to 5, API Contracts 1 to 3 of the TechSpec and the Task evidence.
2. MUST build the product binary from the audited head and run every product row through it on repositories the gate generates under a fresh temporary directory, never on the checkout or a real adopter: one whose backend package's test directories (`tests`, `test`, `__tests__`, `e2e`) and test files (`*.test.*`, `*.spec.*`) hold more than 2,097,152 bytes of route calls, and one whose other route sources exceed 2,097,152 bytes. Each generated file stays under the one-file bound of 1 MiB.
3. MUST show, on the first repository, that the Baseline plan resolves and that no HTTP Route Candidate of the plan names a test path (Success Metric 1).
4. MUST show, on the second repository, that `roundfix baseline update` fails with category `invalid`, no file change and the preflight exit code, with standard error carrying the wrapped refusal and the Next action naming the backend package and the skipped test paths, in text and in JSON; that the JSON result of `roundfix baseline plan` carries category `preflight` and the same Next action; and that the `baseline:` line of `roundfix release plan` holds the refusal with exactly the five largest files, largest first, and keeps the release runbook action (Success Metrics 2 and 4, API Contracts 1 to 3).
5. MUST hold the outside-evidence row of Success Metric 5: it rests on the measurement of the Vortex checkout at `07a29af1d`, a repository this Spec did not build, recorded in the addendum of 2026-12-08 of the adopted Backlog Entry [references/2026-11-24-the-baseline-check-in-the-release-plan-refuses-a-candidate-source-above-2-mb.md](references/2026-11-24-the-baseline-check-in-the-release-plan-refuses-a-candidate-source-above-2-mb.md). The row passes when `TestHTTPRouteCandidatesResolveARepositoryOfTheMeasuredShape` passes on the audited head, its fixture matches that measurement (174 route sources, 2,247,791 bytes, four files under `packages/backend/tests/integration/` of 77,000, 62,000, 61,000 and 55,000 bytes), and Task 01's Result quotes the failure `HTTP candidate source bytes exceed 2097152` that the same test produced before the change. The report names the source of the row.
6. MUST confirm that the user guide's baseline page describes the bound refusal and its Next action as the built binary prints them, that the bounds stay 256 files and 2,097,152 bytes, that no flag, setting or profile field was added (PRD Non-Goals), and that no test function present at the Delivery Base was removed or renamed, comparing with the Delivery Base, the merge base of the audited head with the default branch.
7. MUST run the glossary check of `docs/agents/domain.md` over the Spec's terms: **HTTP Route Candidate** is defined in `CONTEXT.md` as the TechSpec gives it, and no other term this Spec coined, changed or dropped is left unbound.
8. MUST keep the host toolchains under a fresh `HOME`: a row that runs the built product sets a fresh temporary `HOME` and passes `GOMODCACHE` and `GOCACHE`, read before `HOME` changes, unchanged. Test-suite runs keep the session's own `HOME` and `TMPDIR`.

## Subtasks

- [ ] Derive the QA matrix from the PRD, the TechSpec and the Task evidence.
- [ ] Build the binary and generate the two repositories.
- [ ] Run the three commands on each repository and capture their outputs and exit codes.
- [ ] Check the outside-evidence row against the adopted Backlog Entry and Task 01's Result.
- [ ] Run the glossary check and write the QA report.

## Acceptance Criteria

- [ ] Every row of the matrix has a verdict backed by captured evidence.
- [ ] The outside-evidence row names its source and passes, or is recorded as blocked with its reason.
- [ ] The glossary check finds every term of the Spec bound.

## Verification

- `newest="$(find 'docs/specs/0435-the-http-route-candidate-collection-skips-test-files/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals 1 and 2, Core Features 1 to 4, Success Metrics 1 to 5, Acceptance evidence, Glossary, Non-Goals.
- `_techspec.md` → API Contracts 1, 2 and 3; Surface Transcripts; Testing Approach; Build Order 4.
- ADR-0466.
