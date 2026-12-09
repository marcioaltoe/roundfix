---
task: task_05
spec: 0439-runs-finish-clean-and-fast
status: pending
type: backend
complexity: high
---

# Task 05: roundfix runs report prints the Delivery Report, documented in the guide and the skill

## Overview

`roundfix runs report` parses its window, scope and format, reads the Implement Runs and their ledgers through the reader that never migrates, builds the report with task_04's package and prints it. The same change documents the report, the eight kinds, unattributed time, the Machine Label and how to compare two machines in the user guide and in the Roundfix skill, adds the glossary entry **Delivery Report**, and records the skill coverage, the surface record and the skill version.

## Requirements

1. MUST add the subcommand `report` to `roundfix runs` with the flags, defaults, scope, refusals and exit codes of API Contract 1: `--all`, `--spec`, `--since`, `--until` and `--format`, parsed and refused as `runs causes` parses and refuses its own; the scope found by the current checkout's Repository Identity, or every repository with `--all`; `runs report requires a Git repository` and exit 2 outside a Git repository; exit 0 for a report, an absent Run Database or an empty window; exit 1 for an unreadable Run Database, including another schema version. Only Runs of kind `implement` are read.
2. MUST open the Run Database with the store's reader that never migrates, read it through task_01's `ReportRuns` and `ReportTimeSpans`, resolve the Repository Identity of each checkout of a Run without a ledger once, and write nothing under Roundfix Home (invariant 7).
3. MUST add `report` to the help guard and the dispatch of `roundfix runs`, to `roundfix runs --help` and to the root usage, with `--all` and `--format` naming it beside the commands they already serve and `--spec` new under `runs`, as API Contract 4 states.
4. MUST assert each of Surface Transcripts 1 to 4 of the TechSpec in one named test that compares every line of stdout and stderr, in order, and the exit code, copied from the TechSpec: `TestRunsReportHelpTranscript` (Surface Transcript 1), `TestRunsReportRefusesADateInAnotherFormTranscript` (Surface Transcript 2), `TestRunsReportRefusesAnEndBeforeTheStartTranscript` (Surface Transcript 3) and `TestRunsReportRefusesAnUnknownFormatTranscript` (Surface Transcript 4).
5. MUST add the other tests named in the Verification below on the model of the `runs causes` command tests: a seeded Run Database with ledgers and spans, the exact text output, the JSON shape, `--all` with two repositories, an empty window, the refusal outside a Git repository, exit 1 for another schema version, and an unchanged hash of Roundfix Home.
6. MUST document, in the `runs` page of the user guide, the report with its flags, its exit codes, its JSON schema `roundfix/delivery-report/v1`, the eight kinds, what unattributed time is, the Machine Label and its User Config key, how to compare two machines and what the report cannot see (PRD Core Feature 26).
7. MUST document the same in the Roundfix skill's `runs` reference, and the ledger's retention and its Run-less spans in the skill's `storage` reference; change the skill's `SKILL.md` only to raise its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys.
8. MUST run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, add the `command runs report` entry to the Skill Coverage Map in the shape of the `command runs causes` entry, and then run `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`; keep the bytes each command writes and write none of its outputs by hand.
9. MUST write the glossary entry **Delivery Report** in `CONTEXT.md` through the domain-modeling skill.
10. MUST NOT change the output, flags or schema of `runs list`, `runs show`, `runs causes` or `events` (ADR-0214, PRD Core Feature 25), make the report a Read-Only Run Command (ADR-0357), or change a Governed Path the Spec's `_authorization.md` does not list. The grant bounds the Governed Paths only, as the Acceptance Criteria list them; the ordinary paths of the Context change freely.
11. Before handing back, MUST run whole the Go packages `./internal/cli` and `./skills`, and `./internal/docscontract` with the `docscontract` tag (the implement-task skill's handback rule).

## Subtasks

- [ ] Add the command, its flags, its scope resolution and its help.
- [ ] Add the four Surface Transcript tests and the seeded-database tests.
- [ ] Document the report in the user guide and in the skill's `runs` and `storage` references.
- [ ] Raise the skill version, sync the mirrors, record the versions, the coverage map entry and the surface record.
- [ ] Write the glossary entry.

## Acceptance Criteria

- [ ] The four Surface Transcripts hold byte for byte, exit codes included.
- [ ] A seeded Run Database prints the report's text form line for line and a JSON object with schema `roundfix/delivery-report/v1`; Roundfix Home hashes the same before and after.
- [ ] With `--all`, each repository of the database gets its own section in Repository Identity order; without it, only the current checkout's repository is printed.
- [ ] Outside a Git repository the command exits 2 with `runs report requires a Git repository`; a database of another schema version exits 1.
- [ ] `roundfix runs --help` and the root usage list `report`, and the tests that pin `runs list` and `runs causes` help still pass.
- [ ] The only Governed Paths the Task changes are the four the Spec's `_authorization.md` grants: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/runs.md` and `.agents/skills/roundfix/references/storage.md`.
- [ ] The guide, both copies of the skill's `runs` and `storage` references, the coverage map, the surface record, the version record and the glossary hold the text and the entries of Requirements 6 to 9.

## Context

- instruction: `internal/cli/runs_causes.go`
- instruction: `internal/cli/runs_list_outside_repository_test.go`
- creates: `internal/cli/runs_report.go`
- creates: `internal/cli/runs_report_test.go`
- interface: `internal/cli/runs.go`
- interface: `internal/cli/cli.go`
- interface: `internal/cli/runs_list_table_test.go`
- interface: `internal/cli/runs_causes_test.go`
- interface: `docs/user-guide/commands/runs.md`
- interface: `.agents/skills/roundfix/references/runs.md`
- interface: `skills/roundfix/references/runs.md`
- interface: `.agents/skills/roundfix/references/storage.md`
- interface: `skills/roundfix/references/storage.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/skill-coverage.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The usage of `roundfix` and of `roundfix runs --help` — consumers: `./internal/cli`
- The Roundfix skill text, its version record and the Skill Coverage Map — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestRunsReportHelpTranscript TestRunsReportRefusesADateInAnotherFormTranscript TestRunsReportRefusesAnEndBeforeTheStartTranscript TestRunsReportRefusesAnUnknownFormatTranscript TestRunsReportPrintsASeededRepository TestRunsReportAllPrintsOneSectionPerRepository TestRunsReportPrintsJSON TestRunsReportPrintsAnEmptyWindow TestRunsReportRequiresAGitRepository TestRunsReportRefusesAnotherSchemaVersion TestRunsReportLeavesRoundfixHomeUnchanged TestRunsCausesHelp TestRunsHelpNamesTheFormatAndWideFlags; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md && cmp .agents/skills/roundfix/references/runs.md skills/roundfix/references/runs.md && cmp .agents/skills/roundfix/references/storage.md skills/roundfix/references/storage.md && grep -qF 'delivery-report/v1' skills/roundfix/references/runs.md && grep -qF 'delivery-report/v1' docs/user-guide/commands/runs.md && grep -qF 'runs.machine_label' docs/user-guide/commands/runs.md && grep -qF '"command runs report"' docs/references/skill-coverage.json && grep -qF '"command runs report"' docs/references/behavior-surfaces.json` — expected: exit 0.
- `tr -s '[:space:]' ' ' < skills/roundfix/references/runs.md | grep -qF -- "runs report" || { printf 'missing phrase in %s: %s\n' skills/roundfix/references/runs.md "runs report" >&2; exit 1; }; tr -s '[:space:]' ' ' < skills/roundfix/references/storage.md | grep -qF -- "Run Time Ledger" || { printf 'missing phrase in %s: %s\n' skills/roundfix/references/storage.md "Run Time Ledger" >&2; exit 1; }; tr -s '[:space:]' ' ' < docs/user-guide/commands/runs.md | grep -qF -- "runs report" || { printf 'missing phrase in %s: %s\n' docs/user-guide/commands/runs.md "runs report" >&2; exit 1; }` — expected: exit 0.
- `grep -F -- '**Delivery Report**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Delivery Report\*\*(:| —( |$))'` — expected: exit 0.
- `grep -qF 'delivery-report/v1' skills/roundfix/references/runs.md || exit 1; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Stories 1 to 6, User Experience, Core Features 12, 13, 14, 15, 22, 23, 25, 26 and 27, Success Metrics 1, 3 and 4.
- `_techspec.md` → System Architecture (Delivery Report), API Contract 1, API Contract 2, API Contract 3, API Contract 4, Surface Transcript 1, Surface Transcript 2, Surface Transcript 3, Surface Transcript 4, invariant 7, Testing Approach (`internal/cli`, `internal/docscontract`), Build Order 4, Risks (the Run of this Spec reads a schema-23 database).
- ADR-0475, ADR-0357, ADR-0214, ADR-0362.
- Delegated Decision of 2026-12-09: What is the report's subcommand and which flags does it take?
- Delegated Decision of 2026-12-09: From where does the report run?
- Delegated Decision of 2026-12-09: How does the report group Runs into repositories?
