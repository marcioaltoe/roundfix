---
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
status: active
created: 2026-12-09
surfaces: [cli, docs]
type: fix
---

# The queue parks an item by hand, the review reads no-defect notes, and an idle turn ends

Three defects of the Delivery Queue's unattended loop each cost a Supervisor a manual cycle this week. The pre-PR review parks an item on an entry that says there is no defect, and blocks a reviewer that writes `No findings.` followed by any note: Spec 0429 parked on the first on 2026-12-08 and Spec 0437 on the second on 2026-12-09. The Supervisor cannot hold one queue item, and a stopped `running` item resumes on the next owner start, so on 2026-12-09 Spec 0432 restarted beside the review of Spec 0437. An Agent turn that stops producing events waits for the whole two-hour Run budget, and a `Decision needed:` line written in a QA Report never reaches `roundfix deliver status`. After this Spec a note is recorded, not counted; a Supervisor holds one item and sees what a stop interrupted; an idle turn ends after thirty minutes as a recoverable failure with its reason; and the QA gate's decision lines reach the status view.

## Sources

The Spec adopts three open Backlog Entries, by the maintainer's decision `01a25b18`, quoted in `_authorization.md`:

- `references/2026-12-08-the-pre-pr-review-counts-a-no-defect-note-as-a-finding.md`: Spec 0429 parked with `corrective-spec-required` on 2026-12-08; its addendum is the park of Spec 0437 on 2026-12-09 recorded in the next entry's Notes.
- `references/2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop.md`: the droplet queue 0437 → 0432 → 0433 → 0434 → 0436 on 2026-12-09.
- `references/2026-12-08-a-run-agent-turn-has-no-idle-timeout-and-qa-decision-lines-are-not-read.md`: found while confirming Spec 0426.

The three share one context, the Delivery Queue's unattended loop: each makes the owner stop, park or wait for a reason a Supervisor then clears by hand. Other open entries near this context stay apart, because the decision names these three: `docs/backlog/2026-12-08-deliver-status-decision-lines-test-ties-on-run-start-time.md`, `docs/backlog/2026-12-07-the-delivery-queue-cannot-drop-an-item-delivered-outside-it.md`, `docs/backlog/2026-11-26-a-delivery-queue-item-of-a-cancelled-spec-stays-listed-as-parked.md`, `docs/backlog/2026-11-26-review-dispose-refuses-with-outcome-reviewed-right-after-a-review-parked-the-item-as-review-findings.md`, `docs/backlog/2026-12-01-deliver-retry-after-a-spec-consistency-park-keeps-the-item-branch-behind-the-fix-on-main.md` and `docs/backlog/2026-12-03-deliver-retry-cannot-drop-a-stopped-runs-tasks-whose-plan-was-revised.md`.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; the new Park Class and blocker are fixed strings. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work reads Agent output, the local queue store and local Run events; no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0471, ADR-0472 and ADR-0473 are this Spec's decisions; ADR-0471 amends ADR-0174, whose hidden-finding guard stays: "Both verdicts together, or a no-findings verdict beside other content, still block." ADR-0473 amends ADR-0458 and follows ADR-0245, ADR-0274 and ADR-0335 for runtime infrastructure. The design keeps ADR-0196: "A pre-PR review finding parks only after validation". It keeps ADR-0373: "A proven owner identity mismatch means the owner is gone for every liveness reader". ADR-0272, ADR-0276, ADR-0286, ADR-0317, ADR-0384 and ADR-0451 are listed only to record why they do not apply. ADR-0395, ADR-0279, ADR-0365 and ADR-0450 keep the Queue Owner's record and status rules. ADR-0450: "A Delivery Retry ends with a live Queue Owner". Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: the Roundfix skill's `review` and `deliver` references and its `SKILL.md` pair, which are plugin declarations. express maintainer authorization: granted 2026-12-09 in the maintainer's decision 01a25b18, quoted in the operative record. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/review.md`, `.agents/skills/roundfix/references/deliver.md`. The list bounds Governed Paths only; the ordinary paths the Tasks declare change as their requirements say.

## Goals

- A pre-PR review whose reviewer states no defect does not park the item.
- A Supervisor holds one Delivery Queue item until a Delivery Retry, and knows which items a stop interrupted.
- An Agent turn that produces no event ends in bounded time, with its reason, and the item stays recoverable.
- A decision the QA gate needs reaches `roundfix deliver status`.

## Core Features

1. Under a findings verdict, an entry that states no defect is a Review Note, not a finding; a review whose entries are all notes is `reviewed`.
2. A no-findings verdict that is the first content line of the reviewer's final message may be followed by notes; a later line that names a source location without stating no defect, content before the verdict, and a second verdict still block.
3. The Pre-PR Review Record keeps the notes under `notes`; notes are never validated, disposed or corrected.
4. `roundfix deliver park <slug> --reason <text>` parks one item that is neither parked nor merged as `held: <text>` in the `held` Park Class, and refuses while a Queue Owner proven running, or alive with an identity it cannot read, holds the queue.
5. The owner skips a held item; `roundfix deliver retry <slug>` returns it without counting a retry.
6. `roundfix deliver stop` names each item it left between `queued` and `merged` and how to hold it.
7. A Task, Verification Feedback or QA turn with no line from the ACP Runtime for thirty minutes ends as an Idle Turn; the next Fallback Selection takes the work when there is one, and otherwise the Task settles failed as runtime infrastructure and the item parks `runtime-infrastructure: <scope> was idle for 30m0s`, whose retry is not counted.
8. The QA Task's settlement journals the `Decision needed:` lines of the newest QA Report, and `roundfix deliver status` prints the decision lines of every item between its Run and its merge.
9. The Roundfix skill's `review` and `deliver` references and the user guide's `review` and `deliver` pages say all of the above.

## Non-Goals / Out of Scope

- Changing the review prompt, the sealed finding validator or the corrective-Spec flow.
- Parking an item while its Queue Owner runs, and a stop that parks the items it interrupts.
- A configuration key for the idle limit, and an idle limit for the pre-PR review, a sealed prompt or a Baseline analysis.
- The Spec Consistency Check, the qa-gate skill text and the `implement-task` skill.
- The open Backlog Entries named under Sources as staying apart, and a release.

## Success Metrics

1. Success Metric: a review whose final message is `Findings:` followed by one entry that begins `No defect` is `reviewed` with exit `0` and one note; with a second, real entry it is `findings` with exit `1`, one finding `F1` and one note.
2. Success Metric: `No findings.` followed by a prose note is `reviewed` with the note recorded; `No findings` followed by `internal/cli/review.go:42: classifier ignores trailing findings` still blocks with `no-findings verdict does not account for other content`.
3. Success Metric: through the built binary, `roundfix deliver park` on a stopped queue parks a `running` item as `held: <text>`; `roundfix deliver status` shows it in the `held` Park Class with `roundfix deliver retry <slug>` as its next action; a resumed owner advances the next item and leaves the held one parked; `roundfix deliver retry` returns it with the retry count unchanged; the same park is refused while a live owner holds the queue.
4. Success Metric: `roundfix deliver stop` with one item at `running` prints the stop line and one line naming that item, its stage and the park command.
5. Success Metric: with a fake ACP Runtime that sends one line and then nothing, a Task turn ends after the injected idle limit with an Idle Turn error, the Daemon falls back to the next selection when there is one, and with none the Task settles failed and the Delivery Queue parks the item `runtime-infrastructure: task_01 was idle for 30m0s` without counting the retry.
6. Success Metric: a QA Report holding `Decision needed: Ship the release now?` outside its frontmatter and fenced blocks yields that question in the QA Task's settlement event, and `roundfix deliver status` prints `Decision needed: <slug> <qa task>: Ship the release now?` while the item is at `reviewing`.
7. Success Metric, outside evidence: the hidden-finding guard tests that earlier Specs wrote, `TestReviewBlocksEveryPreambleBesideNoFindings` and `TestReviewBlocksContentBesideANoFindingsVerdict` of `internal/cli`, keep their bytes from the Delivery Base and pass at the delivered head; and the park reason the adopted entry of 2026-12-09 recorded on the droplet, `unclassifiable agent output: no-findings verdict does not account for other content`, is still the reason for each of their cases.

## Acceptance evidence

Success Metric 7 rests on tests this Spec did not write, which encode ADR-0174's hidden-finding guard, and on the park reason recorded by the Supervisor on the droplet in the adopted Backlog Entry of 2026-12-09.

## Glossary

- adds: **Review Note**
- adds: **Idle Turn**
- changes: **Decision Needed Line**
- changes: **Park Class**

## Decisions

Autonomous route: no person present; decisions taken from the Supervisor's brief of 2026-12-09 for Spec 0438, the maintainer's decision `01a25b18` quoted in `_authorization.md`, and the code read at `26a3e04f`.

The decisions of that brief and of the code read:

1. A no-defect entry is a note by a fixed phrase list, and a note after a leading no-findings verdict passes unless it names a source location without stating no defect, so the hidden-finding cases of ADR-0174 keep blocking; ADR-0174: "a no-findings verdict beside other content, still block". See ADR-0471.
2. `deliver park` refuses while an owner runs; the hold is parked state with blocker `held: <text>`, and its retry is not counted. A stop names the items it interrupted. See ADR-0472.
3. The idle limit is thirty minutes, fixed, for Task, Verification Feedback and QA turns, recovered like a Provider System Error; the QA Report's decision lines are journaled at the QA Task's settlement. See ADR-0473.
4. Three implementation Tasks and the QA gate; the Spec enters the queue after Specs 0437 and 0432 merge and before Spec 0433, with no `requires`; no release.

## Open Questions

None.
