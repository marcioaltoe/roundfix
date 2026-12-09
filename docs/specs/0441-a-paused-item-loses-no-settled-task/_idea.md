---
spec: 0441-a-paused-item-loses-no-settled-task
created: 2026-12-09
status: promoted
leverage: quick-win
---

# A held item loses no settled Task: hold a running Delivery Queue item at a Task boundary and resume at the next Task

## Overview

**Problem.** A Supervisor who needs one running Delivery Queue item to step aside has no command that keeps its work. `roundfix deliver stop` kills the Queue Owner's process tree. The Run then ends Failed, and a Failed Run's settled Tasks cannot be carried forward. The next Run does every Task again. On 09/12 this cost Spec 0139 of quaestor-legacy about 40 minutes, and a stop later that day would have cost about 1h30.

**Who it is for.** The Supervisor sessions and the maintainer, whenever two queues compete for the Machine Verification Capacity or an urgent Spec must go first. Also every adopter repository that runs a Delivery Queue on the mini or the droplet.

**Why it is valuable.** Making way for urgent work should cost minutes, not the hours already spent. Once a hold keeps settled Tasks, holding an item is cheap. The maintainer then no longer has to plan his work around Roundfix: "To cansado de limitar o desenvolvimento pelo roundfix tb".

**How ambitious V1 should be.** One Spec. Hold a running item at the next Task boundary, put its settled Tasks on the Item Branch at once, and resume at the first unsettled Task. Fix the queue defect that reads a Stopped Run as Clean. Decide, through the maintainer, whether a plain `deliver stop` and an owner death also keep settled Tasks.

## Problem

**The measured case** (relayed by the Praetor, ai-memory `01a25b7c-c16a`, 09/12/2026 ~12:50 BRT):

- Spec 0139 of quaestor-legacy and Spec 0102 of Indexus competed for the one Machine Verification Capacity unit on the mini (`runs.max_verifying: 1`).
- To let the urgent 0102 go first, the Supervisor tried to hold 0139 between Tasks and could not.
- On Roundfix 0.141, `deliver stop` left the Run Failed. Settled Tasks stayed on the Run Branch, because the Item Branch receives a Run's work only when the Run ends.
- Resume started a new Run that redid everything: at 11:48, `task_01` ran again from scratch (~40 min). A stop at 12:40 would have lost about 1h30.
- `reconcile --carry-forward` worked against the main checkout, not the item worktree.
- The maintainer raised `max_verifying` to 2 on the mini the same day, and the Pantheon applies it. The default of 1 comes from ADR-0384 and a 12-core Vortex case. It was never measured on the mini, which showed load 2.2 on 10 cores and 77% free memory.

**What current main already does.** Read in the code at `db163ee2`. Nothing in the 0.141 → 0.155.3 changelog changes the stop path.

| Behaviour | On main | Since |
| --- | --- | --- |
| `roundfix stop --spec <slug>` (no `--force`) records a Stop Request. The Run stops after the current Work Item settles and ends **Stopped**, exit 0 (`internal/cli/implement.go:599-616`). | Yes | before 0.141 |
| A Stopped, Unresolved or Budget Exceeded Run is eligible for Task Carry-Forward (`internal/worktree/worktree.go:201-205`). | Yes | before 0.141 |
| A Delivery Retry carries settled Tasks from every terminal Run of the Spec, newest first, onto the item worktree (`internal/cli/deliver_workflow.go:298-525`). | Yes | before 0.43 |
| `deliver start` on a slug that already has an Item Branch prints "Continuing item branch" (`internal/cli/deliver.go:523-526`). | Yes | before 0.43 |
| A QA-Only Failed Run keeps its completed Tasks on a Delivery Retry (ADR-0450). | Yes | 0.153.1 |
| `implement` refuses to start while an earlier Run holds carriable Tasks, and names `reconcile <run> --carry-forward` (`internal/cli/implement.go:349-371`). `reconcile` carries into the checkout it runs in, so the Supervisor must run it from the item worktree. | Yes | before 0.141 |

**What is not solved on main.**

1. **`deliver stop` loses every settled Task.**
   - It takes no argument, proves the owner, kills the owner's whole process tree and releases the owner record (`internal/cli/deliver.go:756-807`).
   - The Implement Run is a child of that tree. The next `implement` reclaims the orphaned Run as **Failed** (`internal/cli/cli.go:3623-3648`, `internal/store/store.go:966-1004`).
   - Failed is not eligible for carry-forward unless it is QA-Only Failed, so the next Run starts from `task_01`.
   - This is the 0139 case, and main behaves exactly as 0.141 did.
2. **A graceful stop of a queue's Run is read as Clean.**
   - Read in the code, not reproduced.
   - The queue maps implement's exit 0 to `RunOutcomeClean`, using the item worktree's `HEAD` as the candidate (`internal/cli/deliver_workflow.go:1006-1013, 1188-1204`). A Stopped Run also exits 0.
   - The engine then moves the item to `reviewing` (`internal/delivery/engine.go:1352-1360`).
   - A Stopped Run is not integrated, so that head lacks the Run's work. The one tool that stops at a Task boundary today would send a partial Spec to the pre-PR review.
3. **No item can be held while its owner runs.**
   - 0438 adds `deliver park <slug> --reason` only for a stopped queue. It refuses while a live owner holds the queue, and its PRD lists "Parking an item while its Queue Owner runs, and a stop that parks the items it interrupts" as out of scope.
   - So the Supervisor can still hold a running item only by stopping the whole queue.
4. **Settled Tasks reach the Item Branch only through a later act.**
   - Until a Delivery Retry or a `reconcile --carry-forward` run in the item worktree, settled Tasks live only on the Run Branch.
   - They depend on the Run Worktree surviving. A retry refuses with "Worktree is gone" (`deliver_workflow.go:405-411`).
5. **A revised plan blocks the whole carry.**
   - When the Supervisor revises the plan during a hold, one Task whose inputs moved refuses the whole set. There is no way to leave that Run out.
   - Backlog Entry `docs/backlog/2026-12-03-deliver-retry-cannot-drop-a-stopped-runs-tasks-whose-plan-was-revised.md` records this, from the Quaestor on 03/12.

**How often.** The 7-day report (02–09/12) counts 6 manual stops on indexus (1.7 h) and 6 Failed Runs, most from owner death or stop. Their settled Tasks were not recoverable. The 0139 case adds about 40 minutes of redone work. The number is small. The cost that matters is the one the maintainer named: Supervisors avoid holding work because a hold is expensive.

### Market Data

Roundfix is internal tooling. The judge rated `market_question` no (0.10). No web research was run, and no Secondbrain digest was sent.

## Core Features

| #   | Feature | Priority | Description |
| --- | ------- | -------- | ----------- |
| F1  | A Stopped Run is never read as Clean | Critical | When the queue's Run ends Stopped, the item does not advance to `reviewing`. It parks in 0438's `held` Park Class, and its settled Tasks are kept (F3). Fixes defect 2. |
| F2  | Hold a running item at the next Task boundary | Critical | `roundfix deliver park <slug> --reason <text>` on a `running` item sends its Run a Stop Request while the owner keeps running. When every in-flight Task has settled, the Run ends Stopped and the item parks `held: <text>`. The owner gives back its verification unit and goes on to the next item. `deliver status` shows the hold as pending until the boundary is reached. This extends 0438's command and does not add a verb. |
| F3  | Settled Tasks reach the Item Branch at the hold | Critical | When the hold takes effect, Task Carry-Forward runs from the Stopped Run onto the Item Branch, under its existing proofs (Verification verdict, one settlement commit, unmoved inputs). The work no longer depends on the Run Worktree surviving. |
| F4  | Resume starts at the first unsettled Task | High | `deliver retry <slug>` on a held item starts a Run that skips each Task already completed on the Item Branch. `deliver status` names the Task it resumes at. The retry is not counted (0438). |
| F5  | A plain `deliver stop` keeps settled Tasks | High | Evaluated, recommended. `deliver stop` first sends a Stop Request to each running item's Run and waits, for a bounded time, for the Task boundary. It carries the settled Tasks, parks each item `held`, and only then stops the owner. `--now` keeps today's immediate stop. Open Question 2 decides the default. |
| F6  | A Run whose owner died keeps its settled Tasks | Medium | Evaluated. A Run reclaimed as Failed because its owner process died offers its settled, proven Tasks to Task Carry-Forward. The in-flight Task is never carried. This needs a Rule Challenge (below). |
| F7  | A revised plan can drop a Run from the carry | Medium | `deliver retry <slug> --fresh` carries nothing, and `--skip-run <id>` leaves one terminal Run out. Adopts the 2026-12-03 Backlog Entry, because holds make plan revisions mid-Spec more common. |

## Integration with Existing Features

| Integration point | How |
| --- | --- |
| Spec 0438 (`deliver park`, `held` Park Class, `deliver stop` names interrupted items, ADR-0472) | 0438 holds an item **while no owner runs** and leaves a running item's Run work to the next start. 0441 holds a **running** item without stopping the queue, and keeps the Run's settled Tasks. 0441 widens 0438's park from "refuses while an owner runs" to "holds at the next Task boundary". It reuses the `held` class and the uncounted retry. It must merge after 0438 (`requires`). |
| Stop Request, Stopped, Force Stop (CONTEXT.md) | Reused as they are. F2 sends the same Stop Request that `roundfix stop` records. No new terminal outcome. |
| Task Carry-Forward (ADR-0284, ADR-0450) | Reused with its proofs. F3 makes it part of the explicit hold. F6 widens the outcomes it accepts, if the Rule Challenge says change. |
| Machine Verification Capacity (ADR-0384) | Untouched. A hold frees the unit because the held Run ends. Tuning `max_verifying` per machine is Alternative 3, outside this Spec. |
| Spec 0439 (time ledger, ownerless queues, orphan sessions, reuse of proven work) | 0439 finds and reports dead owners and reuses profile proofs and identical-tree Verifications. 0441 keeps Task work across a stop or an owner death. 0439's ledger can count the minutes F3–F6 save. |
| Spec 0440 (plan, turn and QA quality) | Overlap in the carry rule. ADR-0483 of Spec 0440 B records a returned Task in a Return Commit that Task Carry-Forward carries. The carries this Idea adds at a stop, at a hold and from a dead owner's Run go through that one rule, so a returned Task reaches the Item Branch as work to attempt. 0441 requires 0440 B and is delivered after it. Corrected on 2026-12-09 after the Praetor's plan review, ai-memory `01a25c45-ba19`; the cell read "No overlap". |

### Sources that share this context

- `docs/backlog/2026-12-03-deliver-retry-cannot-drop-a-stopped-runs-tasks-whose-plan-was-revised.md`: the same Delivery Retry carry path. Recommended for adoption (F7).
- `docs/backlog/2026-12-01-deliver-retry-after-a-spec-consistency-park-keeps-the-item-branch-behind-the-fix-on-main.md`: also a retry of an Item Branch, but it concerns the branch base, not settled Tasks. It stays apart unless the PRD finds the same code path.

## KPIs

| KPI | Target | How to measure |
| --- | ------ | -------------- |
| Settled Tasks redone after a hold or `deliver stop` | 0 (baseline: every settled Task of a stopped Run, e.g. 0139's `task_01`, ~40 min) | Task Carry-Forward provenance on the Item Branch, against the Tasks the next Run executed, per held item |
| Time from a hold request to the freed verification unit | ≤ the remaining time of the in-flight Task + 2 min | Stop Request timestamp to the Run's Stopped event, from Run Events |
| Holds that fail and need a hand `reconcile` | 0 in 30 days | `deliver status` park classes and Supervisor reports |
| Stopped queue Runs that advance to `reviewing` | 0 (baseline: every one, by code reading) | Queue item stage history after a Stopped Run |

## Feature Assessment

| Criteria        | Question                                            | Score |
| --------------- | --------------------------------------------------- | ----- |
| Impact          | How much more valuable does this make the product?  | Strong. It removes a cost the maintainer named, and a defect that sends partial work to review. |
| Reach           | What % of users would this affect?                  | Strong. Every repository with a Delivery Queue, but only when a hold or stop happens. |
| Frequency       | How often would users encounter this value?         | Maybe. A few holds a week today. It becomes more frequent once holds are cheap. |
| Differentiation | Does this set us apart or just match competitors?   | Strong. Queue work that can be pre-empted without losing work. |
| Defensibility   | Is this easy to copy or does it compound over time? | Maybe. |
| Feasibility     | Can we actually build this?                         | Must do. Stop Request, the Stopped outcome, carry-forward and the `held` class all exist. The work is wiring, plus one defect. |

Leverage: **quick win**. F1–F4 reuse existing parts, and F1 is a defect fix.

## Trade-off Insights

- **Recommended approach.** One Spec of 3–4 Tasks plus QA, after 0438:
  - (1) The queue reads a Stopped Run as a hold (F1), and the hold carries settled Tasks onto the Item Branch (F3).
  - (2) `deliver park` on a running item sends the Stop Request and the owner continues (F2). Resume names its Task (F4).
  - (3) `deliver stop` drains to the boundary by default (F5), and `deliver retry --fresh` / `--skip-run` lands (F7).
  - (4) F6, only if the Rule Challenge answers change.
- **Key trade-offs.**
  - A boundary hold waits for the in-flight Task, which can take up to one Task's length (tens of minutes). The urgent Spec waits for that time, and `--now` remains for when it cannot.
  - A draining `deliver stop` changes the meaning of a command that Supervisors expect to act at once. A default that changes behaviour surprises people, so Open Question 2 holds this as reserved.
  - Carrying at the hold (F3) writes to the Item Branch while the queue is live. It needs the clean-checkout proof that carry-forward already demands. The item worktree is owned by the queue, so it should be clean at a boundary.
- **Risks identified.**
  - Defect 2 was found by reading the code, not by reproduction. The PRD should reproduce it first, because the fix is then a requirement.
  - F6 accepts a Run whose end was not observed. Its settled Tasks still carry their proofs, but the in-flight Task's partial commits must never be carried. The PRD must state the proof that excludes them.
  - Parallel Tasks in one Batch: "the boundary" means every in-flight Task settled. A long sibling delays the hold.
- **Dissenting view.**
  - "Raising `max_verifying` already removes the case that started this. Build nothing, and teach Supervisors `roundfix stop --spec` plus `deliver retry`." This is partly right. The tools to hold losslessly almost exist, and the trigger came from a slot default that was never measured.
  - Against it: the queue misreads that very graceful stop as Clean (defect 2). `deliver stop` stays a loss. Priority pre-emption is needed for reasons other than the slot, such as a plan that must change or an urgent Spec.
  - This dissent supports doing F1 alone, as a fix, if the maintainer wants the smallest step.
- **Stretch goal (V2+).** Queue priority. `deliver start --urgent` holds the lowest-priority running item at its next boundary, runs the urgent Spec, and resumes the held item by itself.

## Opportunity Scan

**The original.** "Hold an item at a Task boundary, carry its settled Tasks to the Item Branch, and resume without redoing a Task. Evaluate whether a plain stop always keeps settled Tasks."

- Its ceiling is moderate: holds are rare today.
- The defect it exposes (F1) is worth fixing whatever the frequency.

**Alternative 1, more ambitious: queue priority with automatic pre-emption.**

- What: an urgent item pre-empts the lowest-priority running item at its next boundary, and the held item resumes by itself after the urgent one ends.
- Why powerful: the Supervisor no longer orchestrates holds by hand.
- Scale: large, across queues of different repositories on one machine.
- Score: Impact Strong, Reach Strong, Frequency Maybe, Differentiation Strong, Defensibility Strong, Feasibility Maybe.

**Alternative 2, simpler: the fix only (F1 + F3).**

- What: a Stopped queue Run parks `held` with its settled Tasks on the Item Branch. The Supervisor holds with `roundfix stop --spec <slug>`, which exists today.
- Why powerful: one Task or two, and the existing graceful stop becomes lossless at once.
- Scale: small.
- Score: Impact Maybe, Reach Strong, Frequency Maybe, Differentiation Maybe, Defensibility Pass, Feasibility Must do.

**Alternative 3, adjacent: measure the Machine Verification Capacity per machine.**

- What: `doctor` recommends a `runs.max_verifying` value from cores, memory and measured Verification load, so that two queues on the mini do not compete for one unit.
- Why powerful: it removes the trigger of 09/12. The default of 1 came from a 12-core Vortex case and was never measured on the mini.
- Scale: small.
- Score: Impact Maybe, Reach Strong, Frequency Strong, Differentiation Maybe, Defensibility Maybe, Feasibility Strong.
- It fits better with 0439's time ledger, which measures Verification time.

### Recommendation

**Proceed with: the original, as one Spec (F1–F5, F7), with F6 gated by its Rule Challenge.** Alternative 3 goes to 0439's ledger, and Alternative 1 is V2.

**Rationale.**

- F1 is a defect, and the rest reuses existing parts.
- Alternative 2 alone leaves `deliver stop` losing work, and that loss is exactly the 09/12 case.
- Alternative 1 needs the hold primitive first.

**Chosen direction:** waiting for the Praetor's close (Open Question 1).

## Out of Scope (V1)

- **Holding a stopped queue's item.** 0438 owns `deliver park` on a stopped queue, the `held` Park Class, the uncounted retry and the stop's list of interrupted items. 0441 builds on them.
- **Holding in the middle of a Task.** The in-flight Task always finishes or is discarded. Saving an Agent session mid-turn is not proposed.
- **Changing `runs.max_verifying` or ADR-0384.** That is Alternative 3, tied to 0439's ledger.
- **Automatic pre-emption or queue priority.** That is Alternative 1, V2.
- **Detecting dead owners, orphan sessions and ownerless queues.** 0439 owns these. F6 only decides what a Run already reclaimed as Failed keeps.
- **Making carry-forward automatic outside an explicit act.** Every carry here belongs to a command the Supervisor runs (park, stop, retry), as the Task Carry-Forward definition requires.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: yes (0.80)
- unverified_assumption: no (0.23)
- market_question: no (0.10)
- verdict: indicated
- stage: ran
- shape: changed — waiting for the Praetor's close. The Idea proposes turning "a pause command that carries closed Tasks" into two parts. The first is a defect fix: the queue reads a Stopped Run as Clean. The second extends 0438's `deliver park` to running items, with carry at the hold, a draining `deliver stop`, and carry from owner-dead Runs gated by a Rule Challenge.

## Rule challenges

- rule: the Task Carry-Forward definition in `CONTEXT.md` ("It accepts a Run whose outcome is Stopped, Unresolved or Budget Exceeded … and refuses every other terminal outcome", widened only for the QA-Only Failed Run by ADR-0450, `docs/adr/0450-a-delivery-retry-ends-with-a-live-queue-owner-and-status-reports-a-queue-nobody-advances.md`)
- imposes: a Failed Run's settled Tasks are never carried, whatever their per-Task proofs.
- prevents:
  - keeping the settled Tasks of a Run whose owner was killed by `deliver stop --now` or a Force Stop, or that died (F6);
  - a lossless answer for the exact 09/12 case on any binary where the stop was not graceful.
- reading: the rule exists because a Failed Run's end was not observed, so its state was not trusted. Every carried Task, however, is proven on its own: a passing Verification verdict, exactly one settlement commit, and unmoved inputs. ADR-0450 already accepted that per-Task proof outweighs the Run outcome for QA-Only Failed. The rule looks too broad for a Failed Run reclaimed because its owner died, and right for a Run that failed on its own work.
- options:
  - change (Recommended): a Failed Run reclaimed because its owner process was proven gone offers its settled, proven Tasks to Task Carry-Forward. The in-flight Task is never carried. Consequence: the definition and an ADR amending ADR-0450 change, and F6 ships.
  - keep: F6 is dropped. Only holds that drain (F2, F5) keep work, and `--now`, Force Stop and owner death still redo every Task.
  - retire: every terminal outcome is eligible on per-Task proof. Consequence: a Run that failed on its own work could hand on Tasks that a later failure invalidated.
- asked: 2026-12-09, idea
- answer: waiting — the Praetor asks the maintainer.
- effect: none until answered. The rule binds, and F6 stays a proposal.

## Decisions

- 2026-12-09: the Idea stage runs by the maintainer's request relayed by the Praetor (ai-memory `01a25b7c-c16a`: "Quero que seja avaliado a implementação disso"). The judge also read the request, and its verdict, indicated, is recorded above.
- 2026-12-09: the Supervisor's brief states that no person is present and that the Praetor closes the Idea through a Pull Request. So every question the skill would ask is placed in Open Questions, with options and a recommendation, and none is decided by the author. `write-idea` otherwise says an absent user leaves the feature as a waiting Backlog Entry. The brief was followed, and the Praetor's close stands in for the draft approval.
- 2026-12-09: the boundary with 0438 follows the brief and 0438's PRD. 0438 holds an item while no owner runs. 0441 holds a running item without losing Run work, and takes the case 0438 lists as out of scope.
- 2026-12-09: the term "pause" is avoided, because `CONTEXT.md` lists "Pause" under Stop Request's _Avoid_. The hold is 0438's `held` park, reached through a Stop Request. The PRD decides whether a new glossary term ("Boundary Hold") is needed.
- 2026-12-09: the Praetor's architecture review of 0438 (ai-memory `01a25bbc-3498`) records what the PRD of 0441 must change in 0438's decisions: ADR-0472 keeps the park with a running owner "rejected for now", so 0441 amends ADR-0472 to allow it at a Task boundary; it rewrites 0438's Surface Transcripts 2 and 5; and it lifts the MUST NOT of 0438 task_03 requirement 11 for a running owner. 0438's refusal of a live owner whose identity is unreadable (ADR-0373) stays.
- 2026-12-09: the ai-memory tools were not called in this delegated session. The Praetor's message reached the Supervisor, which passed it in the brief.

## Open Questions

Each question below waits for the Praetor, who asks the maintainer. Questions 1, 2 and 3 are reserved: the Idea stage's direction, a change of a command's default behaviour, and the Rule Challenge. A default applies only once the answer is given.

1. **Direction.** (Reserved: the Idea stage.)
   - (a) One Spec with F1–F5 and F7, and F6 only on a change answer, entering after 0438. **Recommended**.
   - (b) Alternative 2 only (F1 + F3) as a fix Spec. Holds then go through `roundfix stop --spec`.
   - (c) Shelve, and rely on `max_verifying: 2`. Record defect 2 as a Backlog Entry.
2. **What does a plain `deliver stop` do?** (Reserved: it changes a command's default.)
   - (a) It drains to the Task boundary, carries, parks each running item `held`, then stops the owner. `--now` stops at once. **Recommended**: the default loses no work, and an instant stop stays one flag away.
   - (b) It stays immediate, and `--drain` opts in to the lossless stop.
   - (c) It stays as it is. Only `deliver park` holds losslessly.
3. **The Rule Challenge on the Task Carry-Forward definition** (F6). (Reserved.) Options above, change recommended.
4. **When does a hold carry?**
   - (a) At the hold, onto the Item Branch (F3). **Recommended**: the work survives a reclaimed Run Worktree, and the resume needs no extra step.
   - (b) At the Delivery Retry, as today. The hold only records the Stopped Run.
5. **How long does a draining stop wait?**
   - (a) Until the in-flight Task settles, bounded by the Run Budget, and `--now` or a second `deliver stop` stops at once. **Recommended**.
   - (b) A fixed limit, for example 15 minutes, after which the in-flight Task is discarded.
6. **Adopt the 2026-12-03 Backlog Entry (F7)?**
   - (a) Yes: `--fresh` and `--skip-run <id>` on `deliver retry`. **Recommended**: same carry path, and holds make plan revisions more common.
   - (b) No, and keep it separate.
7. **Place in the queue.**
   - (a) Right after 0438 merges, before 0433, 0434 and 0436, and before any Spec from the 0439 and 0440 Ideas. **Recommended**: it removes a cost the maintainer named today, and F1 is a defect that sends partial work to review. Estimate: 3–4 Tasks plus QA, about 4–6 hours of Runs, or 8 hours with one retry.
   - (b) After 0436, with the 0439 and 0440 Specs.
   - The order is the maintainer's to set.
