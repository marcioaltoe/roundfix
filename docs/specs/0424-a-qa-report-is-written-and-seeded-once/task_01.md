---
task: task_01
spec: 0424-a-qa-report-is-written-and-seeded-once
status: completed
type: backend
complexity: high
---

# Task 01: A duplicated QA report header is refused by name, and the import keeps what the branch removed out

## Overview

This Task delivers `_techspec.md` → Build Order 1. It answers the two findings reported by vortex on 2026-11-26, [the duplicated header](references/2026-11-26-a-qa-report-is-written-with-a-duplicated-header-and-the-queue-stops-on-an-unreadable-verdict.md) and [the removed reports seeded again](references/2026-11-26-removed-qa-reports-are-seeded-again-by-the-next-run-with-a-stale-row-carry-forward-table.md). It is shaped by Delegated Decision of 2026-12-02: How does the import tell that the branch removed a candidate's report?; and Delegated Decision of 2026-12-02: What happens to a candidate whose older report fails the shape check?

## Requirements

1. MUST make `splitQAReportFrontmatter` in `internal/spec/qa.go` refuse a front matter that holds any key twice, naming the key in the error, and a body that holds a line `---` followed, before the next `---` line, by a line starting with a key of the first block followed by `:`, naming that line number. Every report it accepts today that has neither defect is still accepted with the same front matter and body.
2. MUST make `detectMechanicalReportShape` in `internal/speccheck/mechanical.go` add one finding of `CodeMechanicalReportShape` for each `## ` heading that appears twice in the report body outside fenced code, naming the heading and both line numbers.
3. MUST make the prior-pass import in `internal/daemon/qa_prior_pass.go` skip a candidate when the history of the Run's head holds a commit, newer than the candidate's commit, that deleted one of the candidate's `qa/` paths, and go on to the next candidate as it does for a report already in history. It also refuses the whole candidate, writing no file, when any report among its files fails the report shape check, the newest one and every older one alike.
4. MUST add these tests, each beginning with `t.Parallel()` where its package requires it:
   - in `internal/spec/qa_frontmatter_test.go`: `TestReadQAReportRefusesARepeatedFrontMatterKey` and `TestReadQAReportRefusesASecondFrontMatterBlock`;
   - in a new `internal/speccheck/report_duplicate_section_test.go`: `TestReportShapeReportsARepeatedSection`;
   - in `internal/daemon/qa_prior_pass_test.go`: `TestPriorQAPassSkipsAReportTheHeadDeleted`, `TestPriorQAPassRefusesACandidateWithAMalformedOlderReport` and `TestPriorQAPassFollowsTheVortexSequence`. The last one rebuilds the sequence of `references/sources.md` section 2 and asserts that one report stays in `qa/`, and that the new report's carry-forward table names no row outside the reports the branch kept.
5. MUST create `docs/adr/0457-the-qa-import-skips-what-the-branch-removed-and-a-malformed-report.md`, titled `The QA import skips what the branch removed and a malformed report`, with the lifecycle header of `docs/agents/docs-layout.md`, `status: accepted` and `knowledge: true`, stating the rule of requirement 3 and the Vortex account as its context. In the same change, ADR-0194 gains `ADR-0457` in its `amended_by` list, takes ADR-0457's `created_at` as its `updated_at`, and gains one dated paragraph beginning with the bold lead "Amended by" that links ADR-0457. Every other line of ADR-0194 keeps its bytes. Add ADR-0457's path to `.secondbrain-export` in sorted order.
6. MUST keep every existing test of `internal/spec`, `internal/speccheck`, `internal/daemon` and the documentation contracts passing with its assertions unchanged, and change no Governed Path.

## Subtasks

- [ ] Refuse a repeated front-matter key and a second block.
- [ ] Report a repeated section in the shape detector.
- [ ] Skip a deleted candidate and refuse one with a malformed report in the import.
- [ ] Add the six tests.
- [ ] Write ADR-0457 and amend ADR-0194.

## Acceptance Criteria

- [ ] A duplicated key, a second block and a repeated section are refused or reported by name.
- [ ] A candidate the head deleted, or one with a malformed report, is not imported; the Vortex sequence keeps one report.
- [ ] ADR-0457 is accepted, ADR-0194 is amended, and every existing test keeps its result.

## Context

- instruction: `internal/daemon/qa_two_pass_carry_test.go`
- instruction: `internal/speccheck/report_shape_findings_test.go`
- interface: `internal/spec/qa.go`
- interface: `internal/speccheck/mechanical.go`
- interface: `internal/daemon/qa_prior_pass.go`
- interface: `internal/spec/qa_frontmatter_test.go`
- interface: `internal/daemon/qa_prior_pass_test.go`
- interface: `docs/adr/0194-the-daemon-records-what-a-qa-row-observed-and-hands-a-failed-pass-to-the-next.md`
- interface: `.secondbrain-export`
- creates: `internal/speccheck/report_duplicate_section_test.go`
- creates: `docs/adr/0457-the-qa-import-skips-what-the-branch-removed-and-a-malformed-report.md`

## Consumers

- the QA report reader, the shape detector and the prior-pass import — consumers: `./internal/spec`, `./internal/speccheck`, `./internal/daemon`
- the decision records and the Standard Export List — consumers: `./internal/docscontract`

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^(TestReadQAReportRefusesARepeatedFrontMatterKey|TestReadQAReportRefusesASecondFrontMatterBlock)$' ./internal/spec 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for name in TestReadQAReportRefusesARepeatedFrontMatterKey TestReadQAReportRefusesASecondFrontMatterBlock; do printf '%s\n' "$out" | grep -q -- "--- PASS: $name" || { printf 'missing PASS: %s\n' "$name" >&2; exit 1; }; done` — expected: exit 0, and both tests pass by name.
- `out="$(go test -count=1 -timeout 20m -v -run '^TestReportShapeReportsARepeatedSection$' ./internal/speccheck 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- '--- PASS: TestReportShapeReportsARepeatedSection'` — expected: exit 0, and the test passes by name.
- `out="$(go test -count=1 -timeout 20m -v -run '^(TestPriorQAPassSkipsAReportTheHeadDeleted|TestPriorQAPassRefusesACandidateWithAMalformedOlderReport|TestPriorQAPassFollowsTheVortexSequence)$' ./internal/daemon 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for name in TestPriorQAPassSkipsAReportTheHeadDeleted TestPriorQAPassRefusesACandidateWithAMalformedOlderReport TestPriorQAPassFollowsTheVortexSequence; do printf '%s\n' "$out" | grep -q -- "--- PASS: $name" || { printf 'missing PASS: %s\n' "$name" >&2; exit 1; }; done` — expected: exit 0, and the three tests pass by name.
- `f=docs/adr/0457-the-qa-import-skips-what-the-branch-removed-and-a-malformed-report.md; test -f "$f" && grep -qx 'status: accepted' "$f" && grep -qx 'knowledge: true' "$f" && grep -qxF -- "$f" .secondbrain-export && grep -q '^amended_by:.*ADR-0457' docs/adr/0194-the-daemon-records-what-a-qa-row-observed-and-hands-a-failed-pass-to-the-next.md && go test -count=1 -timeout 20m ./internal/spec ./internal/speccheck ./internal/daemon && go test -count=1 -timeout 20m -tags docscontract ./internal/docscontract` — expected: exit 0, the ADR is accepted, exported and named by ADR-0194, and every consuming package passes.

## References

- `_prd.md` → Goals; Core Feature 1; Core Feature 2; Core Feature 3; Core Feature 4; Success Metric 1; Success Metric 2; Success Metric 3; Success Metric 4; Success Metric 5; Success Metric 6; Decisions
- `_techspec.md` → System Architecture; Coverage Map; Testing Approach; Build Order 1; Decisions
- `_authorization.md` → Limits
- [`references/sources.md`](references/sources.md), sections 2 and 3 (reported by vortex, 2026-11-26)
- ADR-0194, ADR-0355, ADR-0097


## Result

Skills loaded: implement-task, coding-guidelines, golang-error-handling, golang-testing, testing-boss, no-workarounds, systematic-debugging, tech-writer, evidence-gate.

Implemented only Task 01's reader, shape detector, import policy, regression tests and decision records. The Task's pre-existing `in_progress` status is unchanged; settlement belongs to the Daemon.

### Acceptance evidence

- Duplicate diagnostics: `splitQAReportFrontmatter` checks YAML mapping keys, preserving the existing duplicated-verdict diagnostic, and names a second header's key and absolute report line. The shape detector names repeated body sections and both line numbers, ignores backtick and tilde fences (including shorter nested fence markers), and surfaces reader refusals through `CodeMechanicalReportShape`. The two requested reader regressions and `TestReportShapeReportsARepeatedSection` pass in the focused check below. Before implementation, these regressions exposed the missing second-block and repeated-section checks and the nonspecific repeated-key diagnostic.
- Import policy: the head-history deletion search uses committer dates, skips a candidate with a newer deletion of either a report or evidence path, and continues to the next candidate. `TestPriorQAPassSkipsAReportTheHeadDeleted` proves both path kinds and imports the older eligible candidate. Every candidate report is read and shape-checked in a temporary tree before any worktree file is written; branch evidence remains visible through temporary links. `TestPriorQAPassRefusesACandidateWithAMalformedOlderReport` covers a pending row, a second header and a repeated section; each refusal leaves no QA directory. `TestPriorQAPassFollowsTheVortexSequence` reconstructs the older failure, malformed report, independent branch removal and fresh gate: exactly one report remains and neither seed nor final report holds removed row IDs or a stale carry-forward table. `TestPriorQAPassValidatesEvidenceAlreadyOnTheBranch` protects evidence-link compatibility. Existing two-pass carry and precondition-refusal assertions were not changed and pass in the focused check.
- Decision records: ADR-0457 is accepted with `knowledge: true`, states the whole-candidate refusal and deletion-skip rules, and records the Vortex outside-evidence account. ADR-0194 gains its amendment list and dated linked notice; its `updated_at` equals ADR-0457's `created_at`. An exact comparison against `HEAD`, removing only the allowed amendment and timestamp changes, confirms every other byte is preserved. The ADR export entry is sorted. Focused export and accepted-ADR link contracts pass. Full existing-package and documentation-suite results remain for Daemon Verification.

### Focused checks

- `go test ./internal/daemon ./internal/speccheck ./internal/spec -run 'Test(PriorQA|APriorPass|QAPrompt|QAGateCarries|TwoGatePasses|ARetryAfterAPrecondition|Mechanical|ReportShape|ReadQAReport|QAReportReader)' -count=1 -timeout=8m` — exit 0 for all three packages; includes all six requested regressions, archived-reader parity, mechanical corpus coverage and existing two-pass carry tests.
- `go test -tags docscontract ./internal/docscontract -run 'Test(ThisRepositoryExportsNoProcessPath|GlossaryLinksNameAcceptedADRs)$' -count=1 -timeout=5m` — exit 0.
- Temporary `go test -overlay <temporary-overlay.json> ./internal/speccheck -run '^TestTask01ScopeProbe$' -count=1 -timeout=2m` — exit 0; calls `GovernedPath` on every changed/untracked Task path and finds none governed. The probe writes no repository test file.
- Negative control: temporary overlay of `HEAD:internal/daemon/qa_prior_pass.go`, running only `TestPriorQAPassSkipsAReportTheHeadDeleted` — underlying test exits 1 at the `fallback import` assertions for both report and evidence removals, because the original importer restores the deleted candidate; the control harness confirms those expected failures and exits 0.
- Exact ADR byte/timestamp comparison and sorted export inspection — passed. `git diff --check` — exit 0.

No declared Verification command, repository Verification, full suite, commit, push or pull request was run. No Task Graph or other Task file was edited. No follow-up implementation is included.
