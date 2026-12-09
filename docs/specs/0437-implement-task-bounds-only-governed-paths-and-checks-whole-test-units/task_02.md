---
task: task_02
spec: 0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units
status: completed
type: qa
complexity: high
---

# Task 02: Run the final QA gate

## Overview

Executes `qa-gate` as this Spec's authored terminal gate after task_01 settles, through the built `roundfix` binary and the contract tests task_01 named, and writes the dated QA report. This Spec's own Run reads the `implement-task` text it replaces, so the scope audit reads the Tooling authority row as the TechSpec states it: the exact list bounds Governed Paths only.

## Requirements

1. MUST build the product with `go build -buildvcs=false` and run each product row under a fresh temporary `HOME`, passing `GOMODCACHE` and `GOCACHE`, read before `HOME` changes, unchanged; test suites and the repository Verification keep the session's own `HOME` and `TMPDIR`.
2. MUST verify Success Metrics 1 to 3: both copies of the `implement-task` skill hold the phrases of the TechSpec's API Contract 8 and none of `those exact paths plus the assigned Task file itself`, `Every newly changed path must be either one exact authorized path` and `limited to the packages the change touches`; both copies of the `write-tasks` skill hold `The list bounds Governed Path changes only` and not `The Task may change only those paths plus its own Task file`; each pair is byte-identical, compared with `cmp`.
3. MUST verify, through the built binary, that `roundfix skills install --target project --dir <scratch directory>` installs the `implement-task` and `write-tasks` skills with a skill file byte-identical to each copy in the repository's embedded bundle, so an adopter receives the new text.
4. MUST verify Success Metric 4: `go test -count=1 -v ./skills -run '^(TestProjectConstraintImplementationGate|TestToolingAuthorizationJourney|TestLegacySpecConstraintExemption|TestEveryOwnedSkillVersionIsRecorded)$'` passes with a `--- PASS:` line for each of the four tests, and the whole `./skills` package passes.
5. MUST verify Success Metric 5, the outside-evidence row, against code this Spec did not build: at the Delivery Base and at the audited head, `go test -count=1 -v ./internal/daemon -run '^(TestTaskCommitRecordsAnUndeclaredTestFile|TestTaskCommitNeverRecordsAGovernedPath|TestSettlementChecksSkipGrantReadsForOrdinaryPaths)$'` passes with a `--- PASS:` line for each test; `go test ./internal/cli -list 'Test(ProfilesShow|ProfilesValidate|Doctor|Characterization|Setup)'` does not list `TestRunDoctorProfileReadinessReportsLegacyAdapterThroughEffectiveProfile` and `go test ./internal/cli -list .` lists it. The row records its source: the Daemon's settlement and recording code and the test list of `internal/cli`, which this Spec does not change, and the filter recorded by Run `run_20261209T043341Z_137185afcd368e99` in the adopted Backlog Entry `references/2026-12-09-a-task-agent-focused-check-misses-tests-its-name-filter-does-not-match.md`.
6. MUST verify the byte invariants against the Delivery Base: the Spec's commits change one Go file, `skills/baseline_skill_contract_test.go`; `docs/references/coverage-record.json`, `docs/references/behavior-surfaces.json`, `docs/agents/spec-routing.md`, `internal/agent/spec_prompt.go`, `internal/agent/agent.go`, the qa-gate skill and the Roundfix skill keep their bytes; the set of top-level test function names in `skills/baseline_skill_contract_test.go` is unchanged; and the Governed Paths the Task commits change are within the Spec's `_authorization.md` `paths`.
7. MUST verify invariant 3: each changed skill's two version keys hold the same value, above the value at the Delivery Base, and `implement-task` holds `0.0.9`.
8. MUST run the glossary check of `docs/agents/domain.md`: the Spec declares no term, and the check confirms that it introduced, changed or retired none.

## Acceptance Criteria

- [ ] Success Metrics 1 to 4 hold with the evidence each requirement names.
- [ ] The built binary installs the new text of both skills.
- [ ] The outside-evidence row holds and records its source.
- [ ] The byte invariants, the version invariant and the glossary check hold.
- [ ] The dated QA report is written in the Spec folder.

## Verification

- `newest="$(find 'docs/specs/0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals, Core Features 1-8, Success Metrics 1-5, Acceptance evidence.
- `_techspec.md` → API Contracts 1-8, invariants 1-5, Testing Approach, Build Order 2.
- `references/2026-12-09-a-task-agent-focused-check-misses-tests-its-name-filter-does-not-match.md`.
- ADR-0470, ADR-0130, ADR-0166, ADR-0057, ADR-0257.
