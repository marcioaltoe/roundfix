---
spec: 0424-a-qa-report-is-written-and-seeded-once
prd: _prd.md
created: 2026-12-02
---

# A QA report is written and seeded once — Technical Spec

## Executive Summary

Two readers change, and no new component is added. The QA report reader in `internal/spec/qa.go` refuses a repeated front-matter key and a second front-matter block, and the mechanical shape detector reports a repeated top-level section. The prior-pass import in `internal/daemon/qa_prior_pass.go` drops a candidate whose `qa/` path the Run's head deleted after it, or whose any imported report fails the shape check. The trade-off it accepts is that a candidate with one bad report imports nothing, so its rows are re-run rather than carried. A re-run costs one more QA pass; a carried row from a malformed report costs a wrong verdict.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call. Source: `docs/agents/cli.md`.
- Active ADR obligations: applicable — ADR-0194 changes in part through ADR-0457; ADR-0355, ADR-0097 and ADR-0249 apply unchanged; ADR-0457 is written by this Spec; ADR-0104, ADR-0195 and ADR-0210 do not apply; ADR Alternatives relates each. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0424-a-qa-report-is-written-and-seeded-once/_authorization.md`; bounded files: none.

## System Architecture

- **QA report reader** (`splitQAReportFrontmatter`, `internal/spec/qa.go`). Besides today's checks, it refuses a front matter that holds any key twice, naming the key, and a body that holds a line `---` followed, before the next `---`, by a line that starts with a key of the first block, naming that line. The existing path carries the refusal: `readQAReport` returns it, `detectMechanicalReportShape` reports it as `report structure cannot be parsed: …`, and the verdict stays unreadable with that reason.
- **Shape detector** (`detectMechanicalReportShape`, `internal/speccheck/mechanical.go`). It adds a finding of the existing code for a `## ` heading that appears twice in the report body, outside code fences, naming the heading and both lines.
- **Prior-pass import** (`findRecordedPriorQAPass` and `copyPriorQAPass`, `internal/daemon/qa_prior_pass.go`).
  - A candidate is skipped when `git log <head> --diff-filter=D` shows a commit newer than the candidate's commit that deleted one of the candidate's `qa/` paths. The search goes on to the next candidate, as for a report already in history.
  - Every report among the candidate's files is shape-checked before any file is written, not only the newest; one refusal refuses the whole candidate, as ADR-0355 refuses a precondition refusal.

## Implementation Design

### Interfaces

No exported signature changes.

### Data Models

None.

### API Contracts

None. No command, flag or output line is added; the unreadable verdict names the duplicate in its existing reason.

### Surface Transcripts

None. No command surface changes; the reasons travel through the existing refusal lines.

## Coverage Map

- Goal 1, Core Feature 1, Success Metric 1 → QA report reader.
- Goal 1, Core Feature 2, Success Metric 2 → Shape detector.
- Goal 2, Core Feature 3, Success Metric 3, Success Metric 4, Success Metric 6 → Prior-pass import.
- Core Feature 4, Success Metric 5 → ADR-0457 and the existing tests.

Deviations from the PRD: None.

## Absence Evidence

None. No component is new; three existing functions change.

## ADR Alternatives

- ADR-0194: amended by ADR-0457. The import still brings in the newest unintegrated QA Report commit byte for byte. It now skips one the Run's head deleted after it, and refuses one with a malformed report. Keeping the import was the choice of ADR-0249 and stands.
- ADR-0249: applied unchanged; the import stays and the QA directory is still formatted after it.
- ADR-0457: written by task_01; it records the import rule and rejects importing a candidate without its malformed report.
- ADR-0104: not applicable — the outside-evidence rule is followed, not changed.
- ADR-0195: not applicable — always-observed rows do not change.
- ADR-0210: not applicable — evidence snapshots do not change.
- ADR-0355: applied unchanged; a refused candidate still stops the search, now also for a malformed report.
- ADR-0097: applied unchanged; carry-forward reads the reports the import keeps.

## Integration Points

None.

## Testing Approach

- `internal/spec/qa_frontmatter_test.go` gains cases for a repeated `surfaces` key and for a second front-matter block.
- `internal/speccheck` gains a test of the shape detector over a report with `## Findings` twice, in a new file, because `mechanical_test.go` is a Governed Path.
- `internal/daemon/qa_prior_pass_test.go` gains a test where a later commit on the head deletes the candidate's `qa/` folder, a test where the candidate's older report is malformed, and the Vortex sequence of `references/sources.md` section 2.

## Build Order

1. Reader, shape detector and prior-pass import with their tests, and ADR-0457 with the amendment notice in ADR-0194.
2. Final QA gate (depends on: 1).

## Risks & Considerations

- A body that uses `---` as a thematic break followed by a line like `status: …` is refused. The report template uses no thematic break, and the reason names the line to change.
- The head-deletion search reads the Run's head history, which is bounded by the Spec's `qa/` paths.

## Glossary

None.

## Decisions

- Delegated Decision of 2026-12-02: How does the import tell that the branch removed a candidate's report?
- Delegated Decision of 2026-12-02: What happens to a candidate whose older report fails the shape check?
- The import rule is recorded in ADR-0457, approved by the maintainer on 2026-12-02 (ai-memory message `01a23640-5d7e`).
