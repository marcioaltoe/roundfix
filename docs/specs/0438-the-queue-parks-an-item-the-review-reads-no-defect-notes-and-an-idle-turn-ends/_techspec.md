---
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
prd: _prd.md
created: 2026-12-09
---

# Review Notes — Technical Spec

## Executive Summary

Revalidate the Review Notes settlement in `60b40976` on the effective Delivery Base and finish its terminal QA. The existing review classifier and record preserve no-defect context without treating it as a finding; located defects behind a leading no-findings verdict remain blocked. The fixed phrase rule is deterministic, but a real defect written behind one of those phrases can be recorded as a note. The answer and record retain the text for inspection. Idle timeout, QA decision lines and manual queue park/stop remain deferred.

## Project Constraints

- Identifier strategy: not applicable — notes mint no identifier; findings retain their ordered identifiers. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — classification and records are local; no endpoint or credential is added. Source: `docs/agents/cli.md`.
- Active ADR obligations: applicable — ADR-0471: "A review whose entries are all notes is `reviewed`"; it amends ADR-0174: "The reviewer's verdict is read from the last non-blank message". ADR-0196: "A pre-PR review finding parks only after validation". The hidden-finding guard and finding validation still apply. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — express maintainer authorization: granted 2026-12-09, narrowed by decisions 160 and 161 on 2026-12-13. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/review.md`, `.agents/skills/roundfix/references/deliver.md`. The original record's sanctioned outputs and limits remain binding; this slice requires no deliver-reference change.

## System Architecture

| Component | Existing location | Responsibility |
| --- | --- | --- |
| Review classifier and record | `internal/cli/review.go` | Classify the final answer, retain notes and number remaining findings. |
| Segmented review | `internal/cli/review_segments.go` | Preserve notes in answer order across segments. |
| Review guidance | `.agents/skills/roundfix/references/review.md`, its mirror and `docs/user-guide/commands/review.md` | Describe the existing review surface and record. |
| Terminal QA | CLI command fixture and existing review record/disposition tests | Revalidate the settled behavior on the Delivery Base and through the review command runner. |

No new package, command, review provider, validation flow or public surface is introduced. `CONTEXT.md` carries the Review Note glossary change from the retained settlement. The owned skill versions and derived behavior record are regenerated from the current base.

## Implementation Design

### Interfaces

The existing `classifyReviewCommandResult` and `splitReviewFindings` classify the reviewer answer; the existing `reviewCommandRunner` fixture supplies a mocked reviewer at the command boundary. Finding validation and correction use their existing interfaces.

### Data Models

The Pre-PR Review Record gains `notes`, a list of strings in answer order, omitted when empty. `findings` and `findingItems` contain only findings. Notes are never validated, disposed, carried into correction lineage or sent to correction.

### API Contracts

1. API Contract: Review Notes under a findings verdict. Each entry `splitReviewFindings` yields is a Review Note when its text, with Markdown emphasis and backticks removed and case folded, begins with one of `no defect`, `not a defect`, `no issue`, `no finding`, `no problem`, `no change needed`, `no action needed`, at its start or right after a leading location token (one token without spaces) and its separator `: `, ` — `, ` – ` or ` - `. Notes leave `findingItems`; remaining entries are numbered `F1`... in order. With no entry left, the outcome is `reviewed` and exit `0`; otherwise `findings` and exit `1`.
2. API Contract: Review Notes after a no-findings verdict. When the final message's first content line is the only verdict and is a no-findings verdict (`No findings` normalized, or `Findings:` with `none`, `n/a` or `no findings` after the colon), later content lines are Review Notes and the outcome is `reviewed`, unless a later line names a source location — a path with an extension followed by `:<line>`, `:<line>-<line>` or `#L<line>` — and does not begin with a no-defect phrase of API Contract 1. That case blocks with `unclassifiable agent output: no-findings verdict does not account for other content`. Content before the verdict and a second verdict block as before.
3. API Contract: the verdict paragraph of the `review` reference and the user guide's `review` page describes API Contracts 1 and 2 and names the `notes` field.

Invariants:

1. Every case of `TestReviewBlocksEveryPreambleBesideNoFindings` and `TestReviewBlocksContentBesideANoFindingsVerdict` still blocks with its current reason; both functions retain their Delivery Base bytes.
2. A Review Note is never validated, disposed, counted in a round-two lineage or sent to a correction.

### Surface Transcripts

None. No new command or fixed command-output transcript is specified; terminal QA exercises the existing review command with controlled reviewer answers and inspects its actual exit, output and record.

## Coverage Map

- Goal 1 → Review classifier and record; API Contracts 1–2.
- Goal 2 → Review classifier, existing validation and guard tests; API Contracts 1–2.
- Goal 3 → terminal QA, retained settlement and current-base control.
- Core Feature 1 → Review classifier and record; API Contract 1.
- Core Feature 2 → Review classifier and guard tests; API Contract 2.
- Core Feature 3 → segmented review and record, existing disposition and correction safeguards.
- Core Feature 4 → review guidance; API Contract 3.
- Success Metric 1 → classifier and command fixture: note alone and note with `F1`.
- Success Metric 2 → classifier and command fixture: leading verdict, located note and located defect, plus unchanged guard tests.
- Success Metric 3 → terminal QA: retained five tests, command path and Delivery Base byte comparison; configured review and verification through merge.

Deviations from the PRD: None.

## Absence Evidence

None. The design extends the existing review classifier, record, segment handling and command fixture; it declares no new component.

## ADR Alternatives

- ADR-0471: follows its fixed phrase and located-line rules; rejects treating every trailing line as a note and using a judge.
- ADR-0174: follows the amendment in ADR-0471 while retaining the final-message boundary; the rejected concatenation of messages remains rejected.
- ADR-0196: retains validation before a finding parks; notes are not findings and do not enter validation.
- ADR-0272: not applicable to adding `notes` to the review record. Record retention across fixes and the return to review for corrections within declared paths follow their existing rules.
- ADR-0286: not applicable to classifying Review Notes. A note never enters the finding lineage that qualifies a fixed round-two finding for Correction Review.
- ADR-0317: not applicable to reviewer output classified as a Review Note. A Result Status Note is handled by the existing dismissal rule for findings about completed Tasks.
- ADR-0395: not applicable to the classifier change. Queue item advancement, stopping and Queue Owner record handling follow their existing rules.
- ADR-0451: not applicable to classifying reviewer output. Round-two session selection still follows the current Project Config and the existing rule for a changed model.
- ADR-0472: not applicable to this delivery. Decision 160 defers manual queue park and stop reporting.
- ADR-0473: not applicable to this delivery. Decision 160 defers the idle turn timeout and QA decision-line journaling.

## Integration Points

The existing reviewer integration supplies the final message. This change adds no external integration or prompt change.

## Testing Approach

Outside evidence predates this Spec's tests: the adopted [0429 entry](references/2026-12-08-the-pre-pr-review-counts-a-no-defect-note-as-a-finding.md) records a no-defect finding park; the [0437 incident](references/2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop.md) records the false block and its diagnostic. ADR-0471 records both. These incidents establish the problem, not a passing result for the new head. Secondbrain and Exa MCP were unavailable as recorded in the PRD; no external research validation is claimed.

Before applying the retained settlement, capture a current-base control using the existing CLI review fixture and mocked reviewer: exercise benign `Findings:\n- No defect here` and `No findings.\nEverything looks consistent.`, and the genuine located defect `No findings.\ninternal/cli/review.go:42: classifier ignores trailing findings`. Record the base revision, command, inputs, exits, outcomes and records. The control demonstrates the old false blocks and the existing defect refusal; if current-base behavior differs, record what happened and assess it rather than asserting a historical result.

At the delivered head, re-run the three Review Notes tests in `internal/cli/review_notes_test.go` from `60b40976` and the two named guard tests. Compare the complete bodies of both guard functions against the effective Delivery Base and record the comparison and passing test commands. Exercise the existing `newReviewCommandFixture` and scripted `reviewCommandRunner` through the CLI command runner, not only `classifyReviewCommandResult`: verify the two benign shapes persist notes and exit `0`; a note plus a real finding exits `1` with `F1`; the located defect after the leading verdict blocks with the specified reason. Include a located no-defect note, preamble and second verdict. Inspect the persisted review record and answer, including note ordering across segments. Run existing reviewed-record and disposition safeguards, including `TestReviewNeverReusesACleanVerdict`, `TestReviewRecordRoundTripsEachOutcome` and the head-bound disposition tests, to show the correction has not bypassed them. Record commands, observed exits and artifacts in terminal QA; a mocked reviewer exercises the command path and does not prove a live provider run.

## Build Order

1. After 0453 merges and decisions 160 and 161 are in the delivery base, capture the control and revalidate the Review Notes settlement in `60b40976` on that base. The rehearsal cherry-pick on `58f01c5e` merged Go code and review guidance cleanly; it conflicted in the two `SKILL.md` versions and the behavior/owned-skill version records. Resolve against current sources, retaining current Project Config and the authorization's exact scope. Regenerate using `make skills-sync`, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, and `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`; each may write only its authorized outputs. Follow the repository's sanctioned digest rule within the authorization limits; do not widen paths or alter Project Config.
2. Terminal QA (depends on: 1): run the five tests, byte comparisons, command-path cases, existing safeguards and required verification. Record consumption of the one continuation against the original item history. Keep QA, configured review and verification required through merge. A subsequent failure returns to diagnosis for a separate decision.

## Risks & Considerations

- A real defect phrased as a no-defect entry is classified as a note; its text remains in the answer and record. ADR-0471 accepts this trade-off.
- The rehearsal is evidence of a prior merge attempt, not proof for the eventual Delivery Base. Revalidate on that base and preserve its existing guard bytes.
- The temporary historical Claude profile remains on its original branch. No release, publication, activation, new governed path or expanded authority is granted.

## Glossary

- adds: **Review Note** — an entry of the reviewer's final message recorded without counting it as a finding, as defined by ADR-0471.

## Decisions

- Review Notes and the leading-verdict guard follow ADR-0471, amending ADR-0174.
- Decisions 160 and 161 narrow this delivery and permit one additional continuation under the existing authorization; the other proposals remain deferred.
