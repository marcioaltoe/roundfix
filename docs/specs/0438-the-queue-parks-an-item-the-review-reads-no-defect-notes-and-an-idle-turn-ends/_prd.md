---
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
status: active
created: 2026-12-09
surfaces: [cli, docs]
type: fix
---

# Review Notes keep no-defect entries from parking a review

A pre-PR review parked Spec 0429 on an entry that stated no defect, and a later review of Spec 0437 blocked when a leading `No findings.` verdict was followed by a note. Review Notes preserve that context without counting it as a defect, while real findings remain actionable and a located finding behind a leading no-findings verdict still blocks. This revision covers the Review Notes work implemented in `task_01` and its eventual terminal QA.

## Sources

The adopted [no-defect backlog entry](references/2026-12-08-the-pre-pr-review-counts-a-no-defect-note-as-a-finding.md) records the 0429 park. The [queue backlog entry](references/2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop.md) records the 0437 incident in its Notes. These are outside evidence for this slice; the [idle-turn and QA decision-lines entry](../../backlog/2026-12-08-a-run-agent-turn-has-no-idle-timeout-and-qa-decision-lines-are-not-read.md) and the [queue-control proposal](../../backlog/2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop.md) remain open for later decision. The adoption index remains `references/_index.md`.

Secondbrain and Exa MCP were unavailable in this session; no outside research is claimed. The adopted evidence and earlier incident support this bounded revision. The ai-memory MCP tools were unavailable in this session.

## Project Constraints

- Identifier strategy: not applicable — Review Notes mint no identifier; findings retain their existing ordered identifiers. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — this slice classifies review output and records it locally; it adds no endpoint, credential or network policy. Source: `docs/agents/cli.md`.
- Active ADR obligations: applicable — ADR-0471 permits clean reviews with notes and preserves the hidden-finding guard. It amends ADR-0174, which reads the verdict from the last non-blank message and keeps records per checkout. Findings still go through validation before they can park an item. ADR-0471: "A review whose entries are all notes is `reviewed`". ADR-0174: "a later line that names a source location without stating no defect still blocks, as does content before the verdict or a second verdict". ADR-0196: "Every other finding stands, and only a standing finding parks." ADR-0472 (manual queue park and stop) and ADR-0473 (idle turns and QA decision lines) are deferred and not applicable to this slice. ADR-0272 (review record reuse after fixes), ADR-0286 (correction review), ADR-0317 (dismissal of completed Task status notes), ADR-0395 (queue stop scope), and ADR-0451 (round-two session selection) are not applicable to this classifier change. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — express maintainer authorization was granted 2026-12-09 and decisions 160 and 161 retain the approved paths without expansion. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/review.md`, `.agents/skills/roundfix/references/deliver.md`. The record's existing sanctioned generators and limits remain in force.

## Goals

- A review containing only no-defect notes completes cleanly and retains the notes.
- Real findings remain actionable; a located real defect beside a leading no-findings verdict cannot produce a clean verdict.
- Revalidate the existing Review Notes settlement on the effective delivery base and retain terminal QA for this slice.

## Core Features

1. Under a findings verdict, an entry beginning with an ADR-0471 no-defect phrase, including after a leading source location and separator, is a Review Note. Other entries remain findings, numbered in order; an all-notes review is `reviewed`.
2. A no-findings verdict as the first content line and only verdict may carry subsequent notes. A later line naming a source location without stating no defect blocks; content before the verdict and a second verdict also block.
3. The Pre-PR Review Record retains notes in answer order, including across segments. Notes are not validated, disposed, carried into correction lineage or sent to correction. Findings follow the existing validation and correction flow.
4. The review skill reference and user guide describe Review Notes and the record's `notes` field.

## Non-Goals / Out of Scope

- The idle turn, QA decision lines, and manual queue park/stop proposals from old Tasks 02–04 are deferred for later decision and outside the active QA dependency closure.
- Changes to the review prompt, sealed finding validator or corrective-Spec flow; new model or effort policy; a temporary Claude override; release, publication, activation or expanded tooling authority.

## Success Metrics

1. Success Metric: `Findings:` with one `No defect` entry is `reviewed`, exits `0` and records one note; with a real second entry it returns `findings`, exits `1`, and records that finding as `F1` alongside the note.
2. Success Metric: `No findings.` followed by prose is `reviewed` with the note recorded; a following `internal/cli/review.go:42: classifier ignores trailing findings` blocks as `no-findings verdict does not account for other content`. A located line that states no defect is a note. Preamble and multiple-verdict cases continue to block.
3. Success Metric: terminal QA revalidates the `task_01` settlement from `60b40976` on the effective delivery base, including the five Review Notes and guard tests and the public review surface, with a real-defect refusal. Existing guard tests retain their Delivery Base bytes and pass at the delivered head. QA, configured review and verification remain required through merge.

## Acceptance evidence

The adopted 0429 backlog entry and 0437 incident provide evidence independent of this Spec's tests. The existing `TestReviewBlocksEveryPreambleBesideNoFindings` and `TestReviewBlocksContentBesideANoFindingsVerdict` preserve the ADR-0174 guard; their unchanged bytes and passing results are to be checked in terminal QA alongside the Review Notes tests and public-surface exercise. Existing evidence is retained, not a substitute for revalidation on the effective delivery base.

## Glossary

- adds: **Review Note**

## Decisions

Autonomous route: no person present; decisions taken from the Supervisor's brief of 2026-12-09 for Spec 0438, the maintainer's decision `01a25b18` quoted in `_authorization.md`, and the code read at `26a3e04f`.

The original brief selected the fixed no-defect phrases and hidden-finding guard (ADR-0471), manual queue controls (ADR-0472), and idle-turn and QA decision-line proposals (ADR-0473), with three implementation Tasks and QA. Its original queue placement and no-release decision are historical context.

- 2026-12-13: What is the current deliverable? — Decision 160 narrows it to Review Notes, revalidation of Task 01, and terminal QA; idle turn, QA decision lines and manual queue controls remain deferred for later decision.
- 2026-12-13: How may Review Notes continue? — Decision 161 permits one additional official continuation after 0453 merges and both decisions are in the delivery base. Revalidate the five tests and public review surface including real-defect refusal, reuse approved paths and sanctioned generators, use current Project Config, keep QA, configured review and verification through merge, and record consumption against the original item history. A subsequent failure returns to diagnosis for a separate decision. See `_authorization.md`.

## Open Questions

None for the active Review Notes slice. The deferred proposals require a later decision.
