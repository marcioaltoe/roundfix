---
task: task_01
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
status: completed
type: backend
complexity: medium
---

# Task 01: The pre-PR review records no-defect entries and notes after a leading verdict as Review Notes

## Overview

The review classifier stops counting an entry that states no defect as a finding, and stops blocking a reviewer that opens its final message with a no-findings verdict and adds notes after it, while every hidden-finding case of ADR-0174 keeps blocking. The Pre-PR Review Record keeps the notes, and the Roundfix skill's `review` reference and the user guide's `review` page say so.

## Requirements

1. MUST answer the adopted Backlog Entry `references/2026-12-08-the-pre-pr-review-counts-a-no-defect-note-as-a-finding.md` of 2026-12-08, and the park of Spec 0437 that `references/2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop.md` of 2026-12-09 records in its Notes.
2. MUST implement API Contract 1 of the TechSpec: under a findings verdict, an entry that begins with one of the listed no-defect phrases, at its start or after a leading location token and its separator, is a Review Note; the remaining entries are numbered `F1`... in order; a review whose entries are all notes is `reviewed` with exit `0`.
3. MUST implement API Contract 2: after a no-findings verdict that is the first content line of the final message and its only verdict, later content lines are Review Notes and the outcome is `reviewed`, unless a later line names a source location and does not begin with a no-defect phrase, which blocks with `unclassifiable agent output: no-findings verdict does not account for other content`.
4. MUST add the `notes` field to the Pre-PR Review Record, a list of strings in answer order omitted when empty, keep `findings` and `findingItems` to the entries that are not notes, and merge the notes of every segment of a segmented review in segment order. A note is never validated, disposed, carried into a round-two lineage or sent to a correction (invariant 2).
5. MUST add the tests `TestReviewRecordsANoDefectEntryAsANote`, `TestReviewRecordsNotesAfterALeadingNoFindingsVerdict` and `TestReviewBlocksALocatedLineAfterALeadingNoFindingsVerdict` in the new test file the Context declares, covering Success Metrics 1 and 2: one no-defect entry alone, a no-defect entry beside a real one, a prose note after `No findings.`, a note after `Findings: none`, a located line after `No findings`, and a located line that begins `No defect`.
6. MUST NOT change `TestReviewBlocksEveryPreambleBesideNoFindings` or `TestReviewBlocksContentBesideANoFindingsVerdict`, and both MUST pass unchanged (invariant 1).
7. MUST rewrite the verdict paragraph of the canonical `review` reference under `.agents/skills/roundfix/references/` and of `docs/user-guide/commands/review.md` as API Contract 3 says: the sentence "A pass must be the whole answer" leaves both, and both name **Review Note** and the `notes` field.
8. MUST raise the two version keys of `.agents/skills/roundfix/SKILL.md` to the next patch version above the one at this Task's base, run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, and keep the bytes each writes.
9. MUST add **Review Note** to `CONTEXT.md` through domain-modeling, citing ADR-0471.
10. MUST NOT change a Governed Path other than these paths of the Spec's `_authorization.md`: `.agents/skills/roundfix/references/review.md`, `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md`. That list bounds the Governed Paths and no other path; this Task also changes the ordinary paths its Context declares.
11. MUST NOT change the review prompt, the sealed finding validator or the corrective-Spec flow.

## Subtasks

- [ ] Write the three tests and see them fail on the current classifier.
- [ ] Classify Review Notes in `classifyReviewCommandResult` and keep them through segments.
- [ ] Rewrite the verdict paragraph of the reference and the guide; raise the version; sync and record.
- [ ] Add **Review Note** to `CONTEXT.md`.

## Acceptance Criteria

- [ ] A `Findings:` answer whose only entry begins `No defect` is `reviewed` with one note; with a second, real entry it is `findings` with `F1` only.
- [ ] `No findings.` followed by prose is `reviewed` with the prose in `notes`; `No findings` followed by `internal/cli/review.go:42: classifier ignores trailing findings` still blocks.
- [ ] The two guard tests keep their bytes and pass.
- [ ] The reference, its mirror and the guide describe Review Notes; the version record and the Behavior Surface record are current.

## Context

- instruction: `docs/adr/0471-a-pre-pr-review-entry-that-states-no-defect-is-a-review-note-and-a-leading-no-findings-verdict-may-carry-notes.md`
- instruction: `docs/adr/0174-a-pre-pr-review-reads-the-final-message-and-keeps-a-record-per-checkout.md`
- instruction: `docs/agents/domain.md`
- interface: `internal/cli/review.go`
- interface: `internal/cli/review_segments.go`
- creates: `internal/cli/review_notes_test.go`
- interface: `.agents/skills/roundfix/references/review.md`
- interface: `skills/roundfix/references/review.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/user-guide/commands/review.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The Pre-PR Review Record and the review command's outcome and exit code — consumers: `./internal/cli`
- The Roundfix skill text, its version record and the Behavior Surface record — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestReviewRecordsANoDefectEntryAsANote TestReviewRecordsNotesAfterALeadingNoFindingsVerdict TestReviewBlocksALocatedLineAfterALeadingNoFindingsVerdict TestReviewBlocksEveryPreambleBesideNoFindings TestReviewBlocksContentBesideANoFindingsVerdict; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `cmp .agents/skills/roundfix/references/review.md skills/roundfix/references/review.md || exit 1; cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md || exit 1; tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/review.md | grep -qF -- 'Review Note' || exit 1; tr -s '[:space:]' ' ' < docs/user-guide/commands/review.md | grep -qF -- 'Review Note' || exit 1; grep -qF -- 'notes' .agents/skills/roundfix/references/review.md || exit 1; grep -qF -- 'notes' docs/user-guide/commands/review.md || exit 1; ! tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/review.md | grep -qF -- 'A pass must be the whole answer' || exit 1; ! tr -s '[:space:]' ' ' < docs/user-guide/commands/review.md | grep -qF -- 'A pass must be the whole answer' || exit 1; go test -count=1 ./skills && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.
- `grep -F -- '**Review Note**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Review Note\*\*(:| —( |$))'` — expected: exit 0.

## References

- `_prd.md` → Goals (first), Core Features 1, 2, 3 and 9, Success Metrics 1 and 2.
- `_techspec.md` → API Contracts 1, 2 and 3, Data Models (Pre-PR Review Record), invariants 1 and 2, Testing Approach, Build Order 1.
- `references/2026-12-08-the-pre-pr-review-counts-a-no-defect-note-as-a-finding.md`, `references/2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop.md`.
- ADR-0471, ADR-0174.

## Result

Skills loaded: implement-task, coding-guidelines, agentic-cli-design, golang-cli, golang-structs-interfaces, golang-testing, testing-boss, systematic-debugging, no-workarounds, domain-modeling, tech-writer, evidence-gate.

Implemented Review Notes in final-answer classification and the record's omitted-when-empty `notes` list. No-defect entries leave the finding list; remaining entries receive contiguous identities. All-note answers return reviewed/0. Leading clean verdicts keep later notes, while located defects, preambles and additional verdicts block. Segment aggregation preserves note order and only findings reach validation and correction consumers. This addresses the adopted no-defect backlog and the recorded 0437 review blockage within this Task's slice.

Acceptance evidence:
- The three new tests in `internal/cli/review_notes_test.go` cover an all-note finding verdict, a note beside a real finding, prose after `No findings.`, prose after `Findings: none`, a located defect, and a located no-defect note. `go test ./internal/cli -run 'TestReview' -count=1` passed (27.299s), including both mandated guard functions unchanged.
- Initial whole-package checks exposed formatting and reused-record regressions; repaired by preserving original findings text when no note is removed and clearing prior classification fields. The old `text follows none` expectation now blocks the located defect as API Contract 2 requires; no other existing test changed.
- Canonical reference and guide describe Review Notes and `notes`; mirrors were generated by `make skills-sync`. Both version keys rose from 0.1.298 to 0.1.299. The required owned-version and skill-coverage record commands passed and their output bytes are retained.
- `go test ./skills -count=2` passed (4.365s); `go test -tags docscontract ./internal/docscontract -count=2` passed (204.318s). `git diff --check` passed.
- `CONTEXT.md` defines **Review Note** and cites ADR-0471.

Whole CLI package check after the final implementation edit: `go test ./internal/cli` passed (244.030s). An intermediate rerun passed assertions but was rejected by suiteguard because this Result was edited during its interval; the final run kept the repository unchanged throughout and exited 0.

The Daemon-owned status is unchanged. No commit, push, pull request, cross-project message or Task Graph mutation was made. The initial new-test red run was not captured; the pre-change classifier had no note field or filtering and required the clean verdict to be the only content line.

### Verification feedback repair — attempt 1

Inspected the Daemon diagnostic artifact. Its parallel-test contract identified the three new classifier tests as missing a first-statement parallel declaration. Added `t.Parallel()` to each; they share no mutable fixture state. No production behavior changed in this repair.

After the final test edit, `go test ./internal/testfixture` passed (3.055s), and `go test ./internal/cli` passed (302.395s). The repository remained unchanged throughout both checks. The configured Verification sequence remains for the Daemon; Task status is unchanged.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/cli/review_test.go`

## Carry-forward provenance

- Source Run: `run_20261210T021031Z_16a840d6b9262f9d`
- Source commit: `5676a4e54394612d6095085c01a946da40ae510e`
