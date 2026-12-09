---
task: task_02
spec: 0436-the-qa-verdict-covers-what-a-run-can-reach
status: pending
type: backend
complexity: high
---

# Task 02: A QA Report holds the rows a Run can reach, and none is skipped

## Overview

The QA prompt stops asking for a Pull Request row while none is open and for a row of a criterion declared with an owner and a deadline, and names the Success Metrics the Run verifies. The shared QA Report rule refuses a report that holds a `skipped` row under every verdict, so Daemon settlement, `roundfix settle`, `roundfix qa-report accept` and `roundfix archive` refuse it alike, and in a Run the Daemon returns the QA turn once so that the Agent gives the row a status. The qa-gate skill drops the risk-based cut. A report written before this Spec still reads as before.

## Requirements

1. MUST make `spec.QAReportEligibility` refuse, before it reads the verdict, a report that holds a `skipped` row, with the message of the TechSpec's API Contract 3 naming the `#` cell of each such row, under `pass`, `partial` and `fail`; `QAReport` gains `SkippedRows`. `roundfix archive --qa-override` keeps archiving such a report.
2. MUST keep reading a report that holds a pre-PR Pull Request row or a declared-blocked row as today (ADR-0167, ADR-0240, ADR-0343): a report written before this Spec keeps its verdict and its acceptance.
3. MUST change the QA prompt as API Contract 5 states: the non-waivable sources name the outside-evidence row, the repository Verification, each numbered Success Metric no declaration names, the Pull Request row only while a Pull Request is open, each criterion of a declaration without an owner and a deadline, and the frontend sweep; the checkout facts list `Success Metrics verified in this Run: <numbers>` and `Declared for after the merge, no row: <criteria>`; with no Pull Request open they say `Pull Request: none open; write no Pull Request row. The delivery proves the Pull Request's controls and the merge closes it.`; the verdict line names no skipped row.
4. MUST make the Daemon, when a QA Report holds a `skipped` row, return the QA turn once, joined with the existing return for a row written outside the Results table, and settle the QA Task `failed` when the row is still skipped.
5. MUST change the qa-gate skill, under a heading of its own and never inside `### QA settlement`: no Pull Request row while none is open, no row for a criterion a declaration with an owner and a deadline names, no `skipped` status, and no risk-based cut; and add under a heading of its own in the archive-spec and Roundfix skills, and in the Roundfix skill's settle and archive references, that a report with a skipped row settles nothing. The `### QA settlement` section keeps its bytes in all three skills, and the four phrases `skills/baseline_skill_contract_test.go` requires of the qa-gate skill stay.
6. MUST change the user guide pages of `qa-report`, `settle` and `archive` and the definition of **QA Report** in `CONTEXT.md` through domain-modeling, so the definition says that no row is `skipped` and that with no Pull Request open the report holds no Pull Request row.
7. MUST assert Surface Transcript 6 of the TechSpec whole in one named test, `TestQAReport0436SurfaceTranscript6`: every line of standard output and standard error, in order, and the exit code, with only the report path and the row ids varying. A second test runs `roundfix qa-report accept` on a fixture copied byte for byte from the QA Report of Spec 0430, read with `git show` at the `source_revision` its Archive Record names, and asserts the refusal names rows 1 and 4.
8. MUST edit in place, and never rename, the existing prompt test that asserts today's Pull Request row while none is open; every new or changed top-level test calls `t.Parallel()` first. `internal/cli/cli_test.go` keeps its bytes.
9. MUST regenerate the mirrors with `make skills-sync`, record each changed skill's version with `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, and record the Behavior Surface Record with `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`; each command writes only the outputs the Spec's `_authorization.md` lists for it.
10. MUST NOT change a Governed Path other than these paths of the Spec's `_authorization.md`: `.agents/skills/qa-gate/SKILL.md`, `skills/qa-gate/SKILL.md`, `.agents/skills/archive-spec/SKILL.md`, `skills/archive-spec/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/settle.md` and `.agents/skills/roundfix/references/archive.md`. The `_authorization.md` list bounds the Governed Paths and no other path; this Task also changes the ordinary paths its Context declares, which are not Governed Paths: the Go sources and tests of the QA Report rule, the QA prompt, the Daemon's QA gate step and the CLI test with its fixture, the mirrors under `skills/roundfix/references/`, the user-guide pages, `CONTEXT.md`, `skills/testdata/owned-skill-versions.json` and `docs/references/behavior-surfaces.json`.

## Subtasks

- [ ] Refuse a skipped row under every verdict in the shared rule.
- [ ] Change the QA prompt's sources, facts and verdict line.
- [ ] Return the QA turn once for a skipped row in the Daemon.
- [ ] State the rules in the qa-gate, archive-spec and Roundfix skills and their references.
- [ ] Update the user guide and the glossary.
- [ ] Surface Transcript 6, the fixture of Spec 0430, mirrors, versions and the Behavior Surface Record.

## Acceptance Criteria

- [ ] A report with a `skipped` row is refused under `pass`, `partial` and `fail` by the shared rule, naming each row; Daemon settlement, `roundfix settle`, `roundfix qa-report accept` and `roundfix archive` refuse it alike.
- [ ] An older report with a pre-PR Pull Request row and a declared-blocked row reads as before.
- [ ] With no Pull Request open, the QA prompt asks for no Pull Request row and lists the Success Metrics the Run verifies and the criteria declared for after the merge.
- [ ] A skipped row returns the QA turn once; a row still skipped fails the QA Task.
- [ ] Surface Transcript 6 holds whole, and the report of Spec 0430 is refused for rows 1 and 4.
- [ ] The `### QA settlement` section keeps its bytes in the three skills.

## Context

- instruction: `docs/agents/domain.md`
- instruction: `docs/agents/specific-repository.md`
- interface: `internal/spec/qa.go`
- interface: `internal/spec/qa_test.go`
- interface: `internal/spec/qa_partial_policy_test.go`
- interface: `internal/agent/spec_prompt.go`
- interface: `internal/agent/spec_prompt_test.go`
- interface: `internal/daemon/task_engine.go`
- interface: `internal/daemon/qa_results_table_test.go`
- creates: `internal/daemon/qa_skipped_row_test.go`
- creates: `internal/cli/qa_report_skipped_rows_test.go`
- creates: `internal/cli/testdata/qa-report-0430-skipped-rows.md`
- interface: `.agents/skills/qa-gate/SKILL.md`
- interface: `skills/qa-gate/SKILL.md`
- interface: `.agents/skills/archive-spec/SKILL.md`
- interface: `skills/archive-spec/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/settle.md`
- interface: `skills/roundfix/references/settle.md`
- interface: `.agents/skills/roundfix/references/archive.md`
- interface: `skills/roundfix/references/archive.md`
- interface: `docs/user-guide/commands/qa-report.md`
- interface: `docs/user-guide/commands/settle.md`
- interface: `docs/user-guide/commands/archive.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The shared QA Report rule `spec.QAReportEligibility` and the QA prompt — consumers: `./internal/spec`, `./internal/agent`, `./internal/daemon`, `./internal/cli`
- The skill text of qa-gate, archive-spec and Roundfix — consumers: `./skills`, `./internal/docscontract`

## Verification

- `out="$(go test -count=1 -v -run '^(TestQAReportEligibilityRefusesASkippedRowUnderEveryVerdict|TestQAReportEligibilityReadsAnOlderReportAsBefore)$' ./internal/spec 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestQAReportEligibilityRefusesASkippedRowUnderEveryVerdict TestQAReportEligibilityReadsAnOlderReportAsBefore; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestBuildQAPromptNamesTheMetricsVerifiedAndTheCriteriaDeclared)$' ./internal/agent 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestBuildQAPromptNamesTheMetricsVerifiedAndTheCriteriaDeclared " || exit 1` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestTheDaemonReturnsTheQATurnOnceForASkippedRow|TestTheQATaskFailsWhenARowStaysSkipped)$' ./internal/daemon 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestTheDaemonReturnsTheQATurnOnceForASkippedRow TestTheQATaskFailsWhenARowStaysSkipped; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestQAReport0436SurfaceTranscript6|TestQAReportAcceptRefusesTheSkippedRowsOfSpec0430|TestSettleAndArchiveRefuseASkippedRow)$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestQAReport0436SurfaceTranscript6 TestQAReportAcceptRefusesTheSkippedRowsOfSpec0430 TestSettleAndArchiveRefuseASkippedRow; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `test -f internal/cli/testdata/qa-report-0430-skipped-rows.md && go test -count=1 ./internal/spec ./internal/agent ./internal/daemon` — expected: exit 0.
- `grep -F -- '**QA Report**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*QA Report\*\*(:| —( |$))' && grep -A1 -E '^[*][*]QA.Report[*][*]:' CONTEXT.md | grep -q 'skipped' && cmp -s .agents/skills/qa-gate/SKILL.md skills/qa-gate/SKILL.md && cmp -s .agents/skills/roundfix/references/settle.md skills/roundfix/references/settle.md && ! grep -q 'risk-based' .agents/skills/qa-gate/SKILL.md && go test -count=1 ./skills && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Stories 1 and 6, Core Features 4, 5, 6 and 14, Success Metrics 2 and 6, Decisions (delegated: the QA turn returned once).
- `_techspec.md` → Build Order 2, API Contracts 3 and 5, Surface Transcript 6, Interfaces (`QAReport`), Data Models (invariant 3), Coverage Map, Testing Approach.
- `references/qa-verdict-census.md` → Rows that did not pass (Skipped).
- ADR-0467, ADR-0167, ADR-0240, ADR-0343, ADR-0381, ADR-0154.
