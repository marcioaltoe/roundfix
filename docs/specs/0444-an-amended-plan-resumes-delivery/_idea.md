---
spec: 0444-an-amended-plan-resumes-delivery
created: 2026-12-09
status: promoted
leverage: quick-win
---

# An amended plan resumes delivery: a Delivery Retry keeps the Tasks the amendment did not touch, sees the amendment without waiting on CI, and is not capped by retries that made progress

## Overview

**Problem.** During delivery, a Supervisor amends a Spec's plan (`_prd.md`, `_techspec.md`, `_tasks.md`, a Task file) because a Run showed the plan was wrong. Three behaviors turn each amendment into hours of waiting or redone work:

- Task Carry-Forward refuses the whole set when one settled Task's Binding Text moved, and the Delivery Retry stops.
- The amendment goes to the default branch through a pull request and CI before the retry, and the retry does not bring that fix onto the Item Branch anyway.
- A Delivery Queue Limit on retries counts every retry, including ones whose Runs settled new Tasks, and cannot be raised without a new queue.

**Who it is for.** Supervisor sessions that drive Delivery Queues on the mini and the droplet, and the maintainer, who pays in queue time and in Supervisor turns.

**Why it is valuable.** On the mini, 69 of the 201 Implement Runs of the last 14 days (31 Specs, 6 repositories) started after a plan amendment. Plan amendment is the normal way a delivery recovers, not an edge case. Each avoidable stop costs a Run, a CI cycle or a new queue.

**Ambition.** A quick win in one context: the Delivery Retry after a plan amendment. Three implementation Tasks plus QA. No new outcome, no new queue verb.

## Problem

**Scenario 1: one amended Task refuses the set (Quaestor 0027, 2026-12-03).** A Run settled `task_01` with a design that was then refused. The Supervisor revised `task_01.md` and `_techspec.md` on the Item Branch, and the retry refused:

```text
carry forward: carry-forward refused the whole set: Task task_01 declared input(s) moved: _prd.md, _techspec.md, task_01.md; amended by 72874e8, bd8cf1a
```

The Supervisor wanted exactly that: `task_01` should run again. `implement` notes a Task that cannot be carried and goes on (`internal/cli/implement.go:758-771`). The Delivery Retry, by contrast, makes the refusal fatal (`internal/cli/deliver_workflow.go:424-432`). It offers only a five-step hand recipe: branch, reset, reconcile, cherry-pick, retry (`deliver_workflow.go:253-292`). The way out that day was a new queue. Source: `docs/specs/0444-an-amended-plan-resumes-delivery/references/2026-12-03-deliver-retry-cannot-drop-a-stopped-runs-tasks-whose-plan-was-revised.md`.

**Scenario 2: the fix is on main, the Item Branch is not (Legatus 0001, 2026-12-01).** The item parked on `SC-TRANSCRIPT-UNGATED`. The Supervisor fixed the Spec with a pull request on main (`7f81fe2`) and ran `deliver retry`. The retry reused the Item Branch at `9d1e10d` without bringing in main. The new Run would have failed the same check. The Supervisor ran `deliver stop`, fast-forwarded the branch by hand, and ran `deliver resume`. In the code, the retry never merges or fast-forwards the default branch (`internal/delivery/engine.go:647-657`). Delivery Revalidation runs only when the item has no Run yet (`engine.go:787-802`). Source: `docs/specs/0444-an-amended-plan-resumes-delivery/references/2026-12-01-deliver-retry-after-a-spec-consistency-park-keeps-the-item-branch-behind-the-fix-on-main.md`.

**Scenario 3: four amendment pull requests in one day (Roundfix 0432, 2026-12-09, droplet).** The Supervisor amended the plan through #1026, #1028, #1032 and #1041. Measured from GitHub, creation to merge took 8, 17 and 66 minutes; #1041 was still open 50 minutes after creation, at 13:50 BRT (16:50 UTC). The repository has no rule that requires this route. `docs/agents/spec-routing.md:31` says the opposite for a changed Delegated Decision: once delivery has started, "leave the plan on the default branch as it is and make the change a correction of the Spec in delivery". The route comes from practice (the Praetor closes plan pull requests). Scenario 2 shows it does not reach the Item Branch without a hand step.

**Scenario 4: the retry limit (Roundfix 0432, 2026-12-09, 11:16 BRT).** The item reached its retry limit and waited for a Supervisor, who had to stop the queue and start a new one. The code has no default limit. `deliver start --max-retries <n>` sets it, and with the flag omitted there is no limit (`internal/cli/deliver.go:46,931`; `engine.go:635`). So the "5" was the value chosen when that queue started. The count includes retries whose Runs settled new Tasks, because only `runtime-infrastructure` and `disk-full` parks are free (`internal/store/delivery.go:740-752`). No command resets or raises the limit on a live queue. The deadline and token-ceiling messages send the Supervisor to a new `deliver start` (`engine.go:623,630`).

### Measured (mini database, 2026-11-25 to 2026-12-09, read-only)

| Fact | Value | How |
| --- | --- | --- |
| Implement Runs with a Spec | 201 | `runs`, kind `implement` |
| Runs that started after a plan amendment of their Spec | 69 (31 Specs) | git log of the Spec's plan files, `docs`/`fix(spec` commits between the previous Run's end and the next Run's start |
| Previous Run's end to next Run's start, across those 69 | min 1, p25 3, median 7, p75 20, max 610 minutes; total 46.5 h | same; includes nights and Supervisor reading, so it is an upper bound for what F2 saves |
| Items with retry count ≥ 4 in the current queues | Legatus 0001: 8, quaestor-legacy 0139: 4 | `delivery_queue_items.retry_count` |
| Carry-forward refusals recorded as Run events | 0 | the refusal is a CLI error, not a Run event, so whole-set refusals are **not measured**; the two cases above are reported |

The droplet database, where 0432 ran, was not read. The CI wait is measured only for 0432's four pull requests.

### Market Data

Roundfix is internal tooling. The judge rated `market_question` no (0.06). No web research was run and no Secondbrain digest was sent.

## What main already does

| Behavior | On main | Since |
| --- | --- | --- |
| A settled Task is refused only when its Binding Text moved: its node and row in `_tasks.md` and the PRD and TechSpec sections its `## References` names (`internal/cli/carryforward.go:602-626`, ADR-0284) | Yes | 2026-10-17 |
| A Task already `completed` on the target is not staged or refused (ADR-0170) | Yes | 2026-09 |
| A refusal names the amending commits (`amended by <sha>`) and prints the recovery recipe (`deliver_workflow.go:237-292`) | Yes | before 0.141 |
| Retry carries settled Tasks from every terminal Run of the Spec (`deliveryCarryForwardRuns`) | Yes | before 0.43 |
| Retry brings the default branch onto the Item Branch | **No** | — |
| Retry keeps the Tasks a refusal did not touch | **No**: one refusal refuses every remaining Task (ADR-0170, ADR-0284) | — |
| A retry limit that reads progress, or can be raised on a live queue | **No** | — |

## Core Features

| #   | Feature | Priority | Description |
| --- | ------- | -------- | ----------- |
| F1  | A refused Task does not refuse the Tasks before it | Critical | The Delivery Retry carries the settled prefix: each settled Task in settlement order up to the first refused one, under every existing proof. The refused Task and every later settled Task run again, and the retry says which and why, as `implement` notes it. `deliver retry --fresh` carries nothing. Adopts the 2026-12-03 Backlog Entry. Needs the Rule Challenge below. |
| F2  | The retry sees the plan fix on the default branch | Critical | When the default branch holds commits to the item's Spec folder that the Item Branch lacks, the retry merges the default branch into the Item Branch before the Run and runs Delivery Revalidation on the result. If the merge conflicts, the item parks with the conflicting paths and the command to resolve them. `deliver status` shows "Item Branch behind the Spec's plan on <default branch>". Adopts the 2026-12-01 Backlog Entry. |
| F3  | A plan amendment on the Item Branch is a recorded correction | High | A Supervisor may commit the amendment in the item worktree instead of opening a pull request on the default branch first. The retry runs Delivery Revalidation (`spec check`) on the amended plan before the Run. The amendment commit carries the Defect Class `plan`. The delivery pull request brings it to the default branch, and the pre-PR review sees the plan diff. This removes the CI wait of Scenario 3. Scenario 2's route stays available through F2. |
| F4  | Retries that made progress are not counted | High | A Delivery Retry does not count against `--max-retries` when the previous Run of the item settled at least one Task that no earlier Run had settled. `deliver limits --max-retries <n>` raises the limit of a live queue, without a new `deliver start`. A retry with no progress still counts, so a loop still stops. |

## Integration with Existing Features

| Integration point | How |
| --- | --- |
| Task Carry-Forward, Binding Text (ADR-0170, ADR-0284) | F1 changes "refused whole" to "carried up to the first refusal". Every per-Task proof stays: Verification verdict, one settlement commit, unmoved Binding Text, clean cherry-pick. |
| Delivery Retry, Delivery Revalidation (ADR-0398) | F2 and F3 make the retry revalidate whenever the plan changed, not only when the item had no Run. |
| Delivery Queue Limit (ADR-0237, ADR-0335) | F4 adds a third uncounted case, progress, beside the free `runtime-infrastructure` and `disk-full` parks. |
| Correction, Correction Sign, Defect Class | F3 records the amendment as a `plan` correction. A merge of the default branch is already not a Correction Sign (`CONTEXT.md:331`), so F2 adds none. |
| Spec 0438 (`deliver park`, held retry not counted) | Same counting rule family. F4 builds on 0438's uncounted retry and must merge after it. |
| Spec 0441 Idea (hold a running item, carry at the hold) | 0441's F7 also proposes adopting the 2026-12-03 entry, with `--fresh` and `--skip-run`. A source has one owner. This Idea recommends that 0444 own it, because the trigger is the amendment, not the hold, and that 0441 drop F7 (Open Question 1). 0441's carry at the hold (F3) reuses F1's prefix rule. |
| Spec 0439 Idea F3 (repeated failure parks) | 0439 stops a Run that fails the same way with an unchanged plan. F4 counts retries without progress. The two agree: no progress and no plan change means stop. |

## KPIs

| KPI | Target | How to measure |
| --- | ------ | -------------- |
| Delivery Retries refused whole after a plan amendment | 0 | count `carry-forward refused the whole set` in retry output and Supervisor reports, 14 days after release |
| Settled Tasks redone after an amendment that did not touch them | 0 | carried-versus-rerun Tasks per retry, from the retry's notes (F1) |
| Hand steps to bring a main plan fix onto the Item Branch | 0 | Supervisor reports; `deliver status` "behind" lines (F2) |
| Plan amendment pull requests opened on the default branch while the Spec is in delivery | −75% (0432: 4 in one day) | git log of `docs:` plan PRs during delivery windows |
| New queues started only to escape the retry limit | 0 | `deliver start` of a Spec already in a queue, from the queue records |

## Feature Assessment

| Criteria        | Question                                            | Score |
| --------------- | --------------------------------------------------- | ----- |
| Impact          | How much more valuable does this make the product?  | Strong: removes redone Runs and CI waits from the normal recovery path |
| Reach           | What % of users would this affect?                  | Strong: 31 of the Specs delivered on the mini in 14 days amended their plan mid-delivery |
| Frequency       | How often would users encounter this value?         | Must do: several times a day across the fleet |
| Differentiation | Does this set us apart or just match competitors?   | Maybe: internal tooling |
| Defensibility   | Is this easy to copy or does it compound over time? | Maybe |
| Feasibility     | Can we actually build this?                         | Strong: every piece extends an existing path (carry staging loop, revalidation, retry counter) |

Leverage: quick win.

## Trade-off Insights

- **Recommended approach:** one Spec, four features, three implementation Tasks plus QA. Task A: F1 prefix carry and `--fresh`. Task B: F2 and F3, the retry's plan sync and revalidation, plus the correction record and the skill and guide text. Task C: F4 counter and `deliver limits`.
- **Why the digest exists, kept explicit:** a settled Task was proved against the plan text it read. If that text changed, its code may implement the wrong thing. Later Tasks were built and verified on top of earlier Tasks' commits. That is why a refusal today refuses every remaining Task: a later Task carried without an earlier one may compile or pass only with code that is no longer there.
- **What each option risks:**
  - F1 prefix carry. Risk: none of the "built on top" kind, because an earlier commit never depends on a later one. The real risk is that a carried earlier Task becomes wrong because of a later plan change outside its Binding Text. Today's per-Task Binding Text proof already accepts that risk.
  - F1 DAG carry (alternative). Carry every settled Task that does not depend, through the `_tasks.md` graph, on a refused one. It saves more Tasks, but a missing graph edge would carry code built on a refused commit. Not recommended for V1.
  - F2. A default-branch merge can pull in unrelated changes and make the Run's Verification fail for reasons outside the Spec. Guard: merge only when the default branch touched the Spec's folder, and park on conflict.
  - F3. The default branch keeps the old plan until the delivery pull request merges. Another session reading main sees the old plan, and the Praetor's plan review moves to the delivery pull request. Guard: revalidation before the Run, the `plan` Defect Class on the commit, and the plan diff in the pre-PR review.
  - F4. A queue can spend more Runs before a person looks. Guard: only progress is free, and 0439 F3 stops identical failures.
- **Dissenting view:** F3 changes how the maintainer and the Praetor work, not only the code. The plan PR is where the Praetor reads and closes a plan, and some may prefer the 30–90 minutes to an unreviewed plan change on a branch. F2 alone already fixes Scenario 2 while keeping the PR route.
- **Stretch goal (V2+):** a `deliver amend <slug>` command that pauses the item, opens the worktree, revalidates and retries in one step.

## Opportunity Scan

- **Ambitious, merge with 0441 into one "a delivery recovers without losing work" Spec.** One carry path, one retry rule. Score: Strong impact, but 7+ Tasks and two contexts (hold versus amendment). It breaks the four-Task reference. Not chosen.
- **Simpler, only `--fresh` and `--skip-run` plus `deliver limits`.** One Task. It removes the new-queue escape but still redoes every settled Task and keeps the CI wait. Score: Maybe.
- **Adjacent, plan amendments always on the Item Branch, never on main during delivery.** This enforces `spec-routing.md:31` literally. It does not help the Legatus case, where the fix had already landed on main. Folded in as F3 but not enforced.

**Chosen direction:** original, with the prefix rule for F1 and F3 as optional practice rather than a mandate. This takes the cheapest safe carry and removes the CI wait without forbidding the review route.

## Out of Scope (V1)

- **Holding or stopping a running item, and carry at the hold.** Spec 0441 owns this; 0444 provides the prefix rule it can reuse.
- **Stopping repeated failures and measuring time per cause.** Spec 0439 owns this.
- **Making the plan right the first time.** Spec 0440 owns plan, Agent and QA quality.
- **Carrying across a moved `## Context` path, `AGENTS.md` or skill file.** These still refuse the Task as today.
- **Removing the delivery pull request's CI or review.** F3 moves the plan amendment into it; nothing is skipped there.
- **CI runner capacity on macOS.** A blocker list item of its own, outside the Roundfix code.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: yes (0.91)
- unverified_assumption: no (0.18)
- market_question: no (0.06)
- verdict: indicated
- stage: ran
- shape: changed — waiting for the Praetor's close. The three blockers stay one Spec, but each takes a narrower shape. Carry keeps the settled prefix rather than ignoring the digest. The retry syncs the plan from the default branch and revalidates it. An amendment may ride on the Item Branch. Only retries without progress count, because the "limit of 5" is a per-queue flag, not a code default.

## Rule challenges

- rule: ADR-0170, `docs/adr/0170-a-task-already-completed-on-its-target-is-nothing-to-carry.md`, and ADR-0284, `docs/adr/0284-carry-forward-binds-a-task-to-the-planning-text-it-references.md`
- imposes: "A refusal of any remaining Task still refuses every remaining Task"; "Carrying the unaffected part of a refused set stays rejected", from Spec 0173.
- prevents: carrying the Tasks settled before a refused one; a retry that runs the refused Task again instead of stopping; recovery without the five-step hand recipe.
- why it exists: a later Task's commit may depend on the refused Task's code. Neither ADR gives a reason for refusing the Tasks *before* it. A prefix carry keeps the dependency guarantee, so the rule reads as broader than its reason.
- asked: 2026-12-09, idea
- answer: waiting
- effect: until answered, F1 is limited to `--fresh` (carry nothing and run every Task), which the rule allows. On change, an ADR amends ADR-0170 and ADR-0284, and Task A ships the prefix carry.

## Decisions

- 2026-12-09: the brief states that no person is present and that the Praetor closes the Idea through a pull request. Every question goes to Open Questions with options and a recommendation, and the author decides none. `write-idea` otherwise leaves an absent-user feature as a waiting Backlog Entry; the brief was followed, as in Ideas 0441–0443.
- 2026-12-09: one Spec holds blockers 2, 8 and 13. All three change one contract, the Delivery Retry after a plan amendment, under the "Sources that share a context" rule. Each earns a Task.
- 2026-12-09: no ai-memory messages were pending for this project when the Idea started.

## Open Questions

1. **Who owns the 2026-12-03 Backlog Entry, 0444 or 0441 (its F7)?**
   - (a) 0444. 0441 drops F7 and reuses F1's prefix rule. **Recommended**: the trigger is the amendment, and F1 is a superset of `--fresh` and `--skip-run`.
   - (b) 0441, and 0444 links 0441's copy. F1 here shrinks to the prefix rule only.
2. **Rule Challenge on ADR-0170 and ADR-0284 (reserved for the maintainer).**
   - (a) change: carry the settled prefix up to the first refusal. **Recommended**.
   - (b) keep: F1 ships only `--fresh`.
   - (c) retire whole-set refusal entirely (DAG carry). Not recommended.
3. **May a plan amendment during delivery ride on the Item Branch instead of a pull request on main first (F3)? (reserved: it changes the Praetor's plan review)**
   - (a) Yes, as the default, with revalidation, the `plan` Defect Class and the pre-PR review. **Recommended**: it matches `spec-routing.md:31` and removes 30–90 minutes per amendment.
   - (b) Optional: both routes are supported, and F2 makes the main route work without hand steps.
   - (c) No: keep the main route only, and ship F2.
4. **What counts as progress for F4?**
   - (a) At least one Task settled that no earlier Run of the item settled. **Recommended**: it is read from records the store already keeps.
   - (b) Any change of the plan or the Item Branch since the last retry.
5. **Should F2 merge the default branch automatically, or only report and name the command?**
   - (a) Merge when the default branch touched the Spec's folder, and park on conflict. **Recommended**.
   - (b) Report in `deliver status` and wait for `deliver retry --sync`.
6. **Place in the queue (the maintainer's to set).**
   - (a) After 0438 and 0441, before 0433, 0434 and 0436, and before the Specs from the 0439 and 0440 Ideas. **Recommended**: it removes the most frequent recovery cost (69 Runs in 14 days), it touches the same retry path as 0438 and 0441, and 0432 is still in delivery and shows the need. Estimate: 3 Tasks plus QA, about 4–6 hours of Runs, or 8 hours with one retry.
   - (b) Together with 0439, after 0436.
