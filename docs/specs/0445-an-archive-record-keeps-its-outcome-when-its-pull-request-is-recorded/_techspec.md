---
spec: 0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded
prd: _prd.md
created: 2026-12-10
---

# An Archive Record keeps its outcome when its pull request is recorded — Technical Spec

## Executive Summary

Two functions of `internal/spec` change. `RenderArchiveRecord` gives the outcome the larger of the bytes the front matter and title leave under `ArchiveRecordTargetBytes` (2048) and a new floor of 512 bytes, and shortens inside that budget with its current rules. `RecordArchivePullRequest` stops rendering the record again: it adds `pull_request` to the front matter and copies every byte after the front matter unchanged. The trade-off accepted is that a record with a long front matter, such as a QA Archive Override with a long reason, exceeds 2 KB by up to 512 bytes, so the outcome always says what the Spec delivered (ADR-0488). The Delivery Queue's exact-record proof, which already accepts an unchanged body, does not change.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; the change is to how existing record text is shortened and written. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — local files only; no endpoint, credential or network call. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0488 is this Spec's decision and amends ADR-0247. ADR-0247: "Only the outcome paragraph is shortened to keep the record near 2 KB." ADR-0278 keeps the Legacy Link Rebase of the outcome before it is shortened, and ADR-0398 keeps the `review-stale` park and its next action unchanged. ADR-0398: "A head the item never had still parks `review-stale`". ADR-0261 keeps the Pull Request Record Commit, whose proof already accepts an unchanged outcome: ADR-0261: "The Delivery Queue proves the commit changes nothing but the record's". ADR-0277 keeps the summary a Legacy Archive Folder conversion writes, which the floor now also protects: ADR-0277: "A Legacy Archive Folder conversion keeps the summary, links and dates its folder held". ADR-0467 adds Post-Merge Checks to the record's front matter, which makes it longer. Listed only to record why they do not apply, for the reason the TechSpec's ADR Alternatives gives: ADR-0248, ADR-0260, ADR-0262, ADR-0269, ADR-0308, ADR-0345, ADR-0348, ADR-0272. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded/_authorization.md`; bounded files: none.

## System Architecture

No new component. The Archive Command (`internal/cli/archive.go`) builds a record with `spec.BuildArchiveRecord` and writes it with `spec.RenderArchiveRecord`; with `--pull-request` it calls `spec.RecordArchivePullRequest`. The Delivery Queue's `RecordPullRequest` (`internal/cli/deliver_workflow.go`) runs `roundfix archive <slug> --pull-request <n>` with the item's step executable and proves the change with `pullRequestRecordChangeIsExact`, which already accepts a change whose front matter differs only in `pull_request` and whose body is unchanged. Both changes stay inside `internal/spec/archive_record.go` and `internal/spec/archive_record_pull_request.go`.

## Implementation Design

### Interfaces

```go
const ArchiveRecordTargetBytes = 2048
// ArchiveRecordOutcomeFloorBytes is the least budget the outcome keeps (ADR-0488).
const ArchiveRecordOutcomeFloorBytes = 512

// RenderArchiveRecord: available = max(ArchiveRecordTargetBytes-len(prefix)-1,
// ArchiveRecordOutcomeFloorBytes); the shortening inside it is unchanged.
func RenderArchiveRecord(r ArchiveRecord) ([]byte, error)

// RecordArchivePullRequest writes the front matter of the parsed record with
// pull_request set and the original bytes after the closing "---" line.
func RecordArchivePullRequest(recordPath, number string) (bool, error)
```

### Data Models

No new field. The floor also applies to the record of a cancelled Spec, which `roundfix cancel` writes with the same `RenderArchiveRecord` from the PRD's opening paragraph (ADR-0262), and to the records the History Sanitize Command writes. The Archive Record keeps schema `roundfix/archive-record/v1`; a record may now exceed 2048 bytes, by less than 512, only when its front matter leaves less than 512 bytes for the outcome.

### API Contracts

1. API Contract: outcome budget. `RenderArchiveRecord` shortens the outcome to the larger of `2048 - len(front matter, title and separators) - 1` and 512 bytes. Inside the budget the rules stay: the outcome ends at its last `.`, `!` or `?` outside a code span; a Git Locator is never cut; an outcome with no such end inside the budget is cut at a rune and code-span boundary and ends with `…`. An outcome that fits is unchanged.
2. API Contract: pull request write. `roundfix archive <slug> --pull-request <n>` on a record without `pull_request` rewrites only the front matter, with `pull_request: "<n>"` placed as `archiveRecordMapping` places it, and keeps every byte after the closing front matter line. It never shortens the outcome. The same number again changes nothing; another number and a symbolic link are refused as today.
3. API Contract: documentation. The user guide's `archive` page states the 512-byte floor and that recording the pull request keeps the body; ADR-0247 carries ADR-0488 in `amended_by` with a dated notice.

### Surface Transcripts

None. The Archive Command's standard output, standard error and exit codes do not change; the bytes it writes are checked by the tests of the Testing Approach.

### Invariants

1. A record whose front matter leaves at least 512 bytes renders byte for byte as at the Delivery Base.
2. `pullRequestRecordChangeIsExact` and every function of `internal/cli/deliver_workflow.go` keep their bytes.
3. No record already in the repository changes.

## Coverage Map

- Goal 1, Core Feature 1, Success Metrics 1 and 2 → `RenderArchiveRecord` (API Contract 1), invariant 1.
- Goal 2, Core Feature 2, Success Metrics 3 and 4 → `RecordArchivePullRequest` (API Contract 2), invariant 2.
- Core Feature 3 → the user guide's `archive` page and ADR-0247's notice (API Contract 3).

Deviations from the PRD: None.

## Absence Evidence

1. Outcome floor constant — command: `grep -rn "OutcomeFloor\|ArchiveRecordTargetBytes - len" internal/spec/archive_record.go`; result: only `available := ArchiveRecordTargetBytes - len(prefix) - 1` at line 718; no floor exists, and a budget below zero drops the outcome to empty.

## ADR Alternatives

- ADR-0488: this Spec's decision; the design takes it as written, keeping the outcome in the byte budget with a floor rather than out of it, and keeping the inexact record on the `review-stale` park.
- ADR-0247: rejected keeping evidence folders behind a manifest and letting Jev decide what is kept; the design takes neither and keeps the record about 2 KB, amended by ADR-0488 for a long front matter.
- ADR-0278: not applicable — the Legacy Link Rebase of the outcome runs before the shortening and is unchanged; the pull request write keeps its rebased bytes.
- ADR-0261: the design keeps the Pull Request Record Commit and its proof, which ADR-0261 lets accept a shortened outcome; the write now never shortens it, a narrower change the same proof accepts.
- ADR-0277: the conversion keeps writing its summary through `RenderArchiveRecord`; the floor applies to it as to an archive, and no converted record already written changes.
- ADR-0467: not applicable — its Post-Merge Checks lengthen the front matter; the floor keeps the outcome of those records too, and the two Specs change different lines of ADR-0247.
- ADR-0248: not applicable — it cites ADR-0247 for the record's existence or location, which this Spec does not change; only the outcome's budget and the pull request write change.
- ADR-0260: not applicable — it cites ADR-0247 for the record's existence or location, which this Spec does not change; only the outcome's budget and the pull request write change.
- ADR-0262: the cancelled Spec's record keeps its fields and its outcome from the PRD's opening; it gains the same 512-byte floor, because `cancel` renders through `RenderArchiveRecord`, and no record already written changes.
- ADR-0269: not applicable — it cites ADR-0247 for the record's existence or location, which this Spec does not change; only the outcome's budget and the pull request write change.
- ADR-0308: not applicable — it cites ADR-0247 for the record's existence or location, which this Spec does not change; only the outcome's budget and the pull request write change.
- ADR-0345: not applicable — it cites ADR-0247 for the record's existence or location, which this Spec does not change; only the outcome's budget and the pull request write change.
- ADR-0272: not applicable — it keeps a review record through a fix, which this Spec does not change.
- ADR-0348: not applicable — it cites ADR-0247 for the record's existence or location, which this Spec does not change; only the outcome's budget and the pull request write change.
- ADR-0398: rejected only rewording the `review-stale` park; this Spec changes neither the park nor its next action.

## Integration Points

None outside the repository. The Delivery Queue reaches the change through the item's step executable, which is built from the item branch, so an item whose branch predates the delivered change still writes with the old code.

## Testing Approach

Unit tests in `internal/spec`, at the existing seams `RenderArchiveRecord`, `RecordArchivePullRequest` and `Archive`:

- `TestArchiveRecordOutcomeKeepsTheFloorUnderALongFrontMatter` (new): a QA override with a reason long enough to leave fewer than 50 bytes; an outcome of three sentences keeps all three, and the record exceeds 2048 by less than 512; an outcome of one long sentence ends with `…` inside 512 bytes.
- `TestRecordArchivePullRequestKeepsTheBodyBytes` (new): a record whose body holds a cut outcome, a second paragraph and a `## Supplied QA evidence` section with a fenced block gains only `pull_request: "7"`, and `pullRequestRecordChangeIsExact` of `internal/cli` accepts the change, through `TestPullRequestRecordChangeIsExactForAKeptBody` (new, `internal/cli`).
- `TestRecordArchivePullRequestChangesOnlyThatField` (existing) changes: its long-outcome case asserted that the write shortened the outcome again and equalled `RenderArchiveRecord`; it now asserts the body bytes are unchanged. This is the declared break of the Spec.
- `TestArchiveRecordShorteningKeepsGitLocatorsWhole`, `TestArchiveRecordStaysWithinTheTargetSize` and the size checks of `internal/cli/archive_record_test.go` and `internal/spec/history_sanitize_test.go` keep their bytes and pass (invariant 1).

## Build Order

1. Outcome floor, pull request write that keeps the body, their tests, ADR-0247's notice and the user guide's `archive` page.
2. Final QA gate (depends on: 1).

## Risks & Considerations

- The step executable of a queue item is built from its item branch: Spec 0433's item, parked on 2026-12-10, only gains this fix when main is merged into its branch, which the maintainer decides; its worktree holds an uncommitted failed write of the old code that has to be restored first.
- Spec 0436 amends ADR-0247 through ADR-0467 and adds Post-Merge Checks to the record's front matter, which makes the front matter longer; the floor protects its outcome too. The two Specs touch different lines of ADR-0247.

## Glossary

- not a term: **outcome floor** — a rendering constant that ADR-0488 names.

## Decisions

- The floor is 512 bytes, the size of three or four sentences of a PRD title paragraph. See ADR-0488.
- The pull request write copies the body bytes. See ADR-0488.
- One implementation Task: both changes share `internal/spec`, its tests and one ADR.
