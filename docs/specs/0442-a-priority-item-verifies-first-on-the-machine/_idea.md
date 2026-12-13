---
spec: 0442-a-priority-item-verifies-first-on-the-machine
created: 2026-12-09
status: proposed
leverage: quick-win
---

# A priority item verifies first on the machine

## Overview

**Problem.** Every Verification of every repository on one machine waits in one line for the Machine Verification Capacity, served in arrival order (ADR-0384). An urgent Spec has no way to go ahead of a routine Spec of another repository. Its Runs wait behind every Verification that arrived first, at every Task settlement.

**Who it is for.** The maintainer, who decides which work is urgent. The Supervisor sessions that carry out that decision on a shared machine, the Mac mini first.

**Why it is valuable.** It turns a decision the maintainer already makes ("this one first") into something the machine obeys, without stopping anyone's Run. Today the only tools are a lower `runs.max_verifying`, an outside script that waits for the Quaestor to go idle, or stopping another repository's queue, and on Roundfix 0.141 a stop throws away finished work.

**How ambitious V1 should be.** Small. A priority tier in the existing wait, with a bound against starvation, visible on the status surfaces. There is no preemption of a running Verification and no new scheduler.

## Problem

**The request.** On 09/12/2026, through the Praetor (ai-memory `01a25b7c-c16a`), the maintainer wrote "Quero que seja avaliado a implementação disso" and "To cansado de limitar o desenvolvimento pelo roundfix tb".

**The measured case (Mac mini, 09/12, relayed by the Praetor).** Spec 0139 of `quaestor-legacy` and Spec 0102 of Indexus competed for the single unit of `runs.max_verifying: 1`. 0102 was urgent. The Supervisor tried to hold 0139 between Tasks and could not:

- On Roundfix 0.141, `deliver stop` left the Run Failed.
- The closed Tasks stayed on the Run branch.
- The resumed item started a new Run that redid task_01 from scratch, about 40 minutes. A stop at 12:40 would have lost about 1h30.

The maintainer raised `runs.max_verifying` on the mini to 2 the same day, and the Pantheon applies it. The value 1 had been the maintainer's own choice for the mini on 13/11/2026, to protect the production MCP and API that run there, and to give the Quaestor precedence ("Vamos manter somente 1 vaga pois temos mcp e api em produção tb no mini. E vamos priorizar o quaestor."). That precedence lives today only as an operator script, `start-when-quaestor-idle.sh`, which keeps a Roundfix Spec out of the queue while the Quaestor has a queue owner or an active Run. Nothing in Roundfix knows about it.

**How the wait works today** (`internal/store/machine_verification.go`):

- **Entries and tickets.** Each waiter and holder writes one entry file under `<home>/.roundfix/verification-capacity/`, with a ticket from a shared `sequence` file, inside an advisory lock (`:117-140`, `:230-250`).
- **Grant rule.** A waiter is granted a unit only when the holders plus the waiters with a lower ticket leave one free (`:156-175`). Order is strictly by arrival across every repository; no field orders it otherwise. The entry schema is `roundfix/machine-verification-entry/v1` (`:21`, `:78-91`).
- **Re-queueing.** One acquisition covers one Verification command, never a Run. The pre-work probe, the repository precondition, each Task attempt with its settlement Verification, the exclusive retry, the Integrated Repository Verification, the QA Task's repository Verification and the queue's repository gate each queue again at the back (`internal/daemon/task_engine.go:2102-2180`, `internal/cli/deliver_workflow.go:1755-1800`). So an urgent Spec of four Tasks waits behind the line 6 to 8 times.
- **What it does not count.** The wait has no timeout and does not run the Run Budget (ADR-0384). An entry whose schema differs is unreadable and not counted (`:317-320`), so a schema bump would let an older binary on the same machine start a second suite beside a holder.

**Measured cost of the wait.** Over 7 days on the mini (02/12 to 09/12, capacity 1), there were 93 waits and 11.3 h of waiting in total: 7.3 min on average and 23 min at most per wait. These are the `took the Machine Verification Capacity after waiting` events (Supervisor report, `delays-report.md` of the session scratchpad). The `quaestor-legacy` suite alone takes 687 to 1,314 s per run. So a priority tier saves an urgent Spec up to one holder-plus-line wait per acquisition. The rough ceiling is 20 min per acquisition and about 1 to 2 h per four-Task Spec when the line is full. A non-urgent Spec pays the same amount back.

**What the case really lost.** It lost more to the hold than to the wait. This Idea does not repeat what is already on `main` or planned:

- **On `main` since v0.18.0.** `deliver retry` carries forward closed Tasks of the item's last Run (`internal/delivery/engine.go:803`). Only Runs that ended Stopped, Unresolved or Budget Exceeded qualify (`internal/worktree/worktree.go:203-205`); a Run that ended **Failed** is not carried. Since v0.32.0 a restart continues the item branch ("Continuing item branch", `internal/cli/deliver.go:525`). Whether `deliver stop` on current `main` still ends the item's Run Failed was not verified here. If it does, the 0.141 loss repeats on `main`, and that defect belongs with Spec 0438 or 0439 (reuse proven work), not here.
- **Planned in Spec 0438** (plan PR #1035). `roundfix deliver park <slug> --reason` holds one item while no owner runs, and `deliver stop` names the items it interrupted.
- **Not planned anywhere.** Nothing planned lets an urgent item go first while the other item keeps running. That gap is this Idea.

### Market Data

This is internal tooling with no market question; the judge rated `market_question` no (0.08). No web research was run and no Secondbrain digest was sent. The pattern is common in schedulers: priority classes with aging against starvation, as in Slurm's multifactor priority, Kubernetes PriorityClass, and CI runners with job priority. It is named here only as prior art, not as a measured comparison.

## Core Features

| #   | Feature | Priority | Description |
| --- | ------- | -------- | ----------- |
| F1  | Priority mark on a Delivery Queue item | Critical | The Supervisor marks one item of its queue as priority, with a reason. Every Verification its Runs start and its repository gate wait in the priority tier. The mark ends when the item merges, parks or is cancelled, or by an explicit clear. |
| F2  | Priority tier in the machine wait | Critical | A priority waiter goes ahead of every non-priority waiter. Within a tier, the order stays by arrival. A unit already held is never taken back: no Verification is interrupted. |
| F3  | Starvation bound | Critical | A non-priority waiter that has waited longer than a fixed bound is served as if it were priority. This keeps a stream of priority acquisitions from holding another repository's item indefinitely. |
| F4  | Visible tier | High | `roundfix runs list`, `roundfix deliver status` and `roundfix doctor` show each waiter's tier, the mark's reason and who set it. The waiting Run's Run Event names its tier. |
| F5  | Standing repository priority | Medium | An operator-only User Config key names repositories whose items are always priority on this machine, such as the Quaestor on the mini. It replaces the `start-when-quaestor-idle.sh` convention for the verification step. Reserved: Open Question 3. |
| F6  | Front of its own queue | Medium | A marked item that has not started moves ahead of the other not-started items of its own Delivery Queue. A running item is never interrupted. Reserved: Open Question 4. |

## Integration with Existing Features

| Integration point | How |
| --- | --- |
| Machine Verification Capacity (ADR-0384) | The grant rule changes from "lower ticket" to "higher tier, then lower ticket". The arrival-order clause changes; dead-holder reclaim, budget pause and stop behavior stay. |
| Verification Core Budget (ADR-0385) | Unchanged. Priority changes who runs, not how many. |
| `deliver park` (Spec 0438) | Complementary. Park holds an item by hand; priority lets the urgent item go first while the other keeps running. |
| Older binaries sharing the Roundfix Home | The tier must ride as an optional field of the v1 entry, never a schema bump. A bump would make older binaries stop counting the entries and run two suites at once. An older binary ignores the tier, so against it the priority is a race at each grant, never a collision. |

## KPIs

| KPI | Target | How to measure |
| --- | ------ | -------------- |
| Wait of a priority waiter while the line holds non-priority waiters | at most the remaining time of the current holders | `daemon_status` "took … after waiting" events of marked items against holder release times, over 14 days on the mini |
| Longest wait of a non-priority waiter | no longer than the starvation bound plus one Verification | The same events, for unmarked items |
| Runs or Tasks lost to a hold made only to give way | 0 after release | Supervisor record and `deliver stop` usage on the mini, 14 days |
| Two Verifications holding one unit at once | 0 | Capacity entries read by `doctor`; a test with an older-binary entry beside a priority waiter |
| Marks without a reason | 0 | Refused by the command |

## Feature Assessment

| Criteria        | Question | Score |
| --------------- | -------- | ----- |
| Impact          | How much more valuable does this make the product? | Maybe: about 20 min per contended acquisition. It matters for urgent work while the capacity is full, and less so at `max_verifying: 2`. |
| Reach           | What % of users would this affect? | Strong: every repository on a shared machine; the mini hosts 6 queues. |
| Frequency       | How often would users encounter this value? | Maybe: only when urgent work meets a full line; 93 waits in 7 days, few of them urgent. |
| Differentiation | Does this set us apart or just match competitors? | Pass: a scheduler commonplace. |
| Defensibility   | Is this easy to copy or does it compound over time? | Maybe: it turns a manual convention (Quaestor first) into a rule the machine obeys. |
| Feasibility     | Can we actually build this? | Must do: a local change to one grant rule, one entry field and the status surfaces. |

Leverage: **Quick Win**, sized at two implementation Tasks plus the QA gate.

## Trade-off Insights

- **Recommended approach.** Add F1 to F4 as one Spec, with F5 and F6 decided by the maintainer. The tier is an optional field of the v1 entry. The starvation bound is fixed, not configurable.
- **Key trade-offs.**
  - Priority helps only while the capacity is full. At `max_verifying: 2` most of today's contention disappears, at the cost of two suites sharing the mini's cores, which the Verification Core Budget then halves.
  - Priority makes the non-urgent item slower by the same minutes it saves the urgent one.
- **Risks identified.**
  - **Mixed binaries.** Adopters on older Roundfix ignore the tier, so priority is best-effort until every binary on the machine updates. The mini runs several versions today, 0.141 among them.
  - **Abuse.** Any Supervisor can mark its own item, and the mark slows other repositories. Who may mark is a process rule that Roundfix cannot enforce, only record.
  - **A Rule Challenge** on ADR-0384's arrival order is open (below).
- **Dissenting view.**
  - Do nothing in Roundfix. Raise `runs.max_verifying` where the machine allows it, which was done on the mini today. Use 0438's park when one item must wait, and fix the Failed-on-stop loss so a hold costs nothing. That covers the measured case without a new concept. It is the strongest alternative, and it is Option (b) of Open Question 1.
- **Stretch goal (V2+).** A reserved unit for a production repository: a capacity slot that only the named repository's Verifications may take. It is a stronger form of Quaestor-first, worth it only if F5 proves too weak.

## Opportunity Scan

- **Original: a priority tier with aging (F1 to F4).** It does what was asked with the least change to the capacity model. Score: Maybe/Strong, quick win.
- **More ambitious: a reserved unit per production repository.** Part of `runs.max_verifying` is kept for a named repository, so the Quaestor never waits behind anyone. It also enforces Quaestor-first without the outside script. It costs capacity when the Quaestor is idle, and it needs a second capacity concept. Score: Maybe; kept as the V2 stretch.
- **Simpler: no priority; fix the hold.** Make `deliver stop` end the item's Run Stopped so carry-forward keeps closed Tasks. That is Spec 0438 or 0439 territory. Add only a doctor note that recommends `runs.max_verifying` from the machine's cores and free memory. Score: Strong for the measured loss, Pass for urgency.
- **Adjacent: priority across the whole machine, not only the verification step.** A marked item also goes first for `runs.max_active` Run Slots (ADR-0304) and the pre-PR review capacity (ADR-0365). It is broader and touches three capacities, and nothing measured shows those waits hurt. Score: Maybe.

**Chosen direction:** reserved for the maintainer (Open Question 1). Recommended: the original. Fold F5 in only if the maintainer wants Quaestor-first enforced by Roundfix. Run the simpler alternative's fix on `deliver stop` in 0438 or 0439 either way.

## Out of Scope (V1)

- **Preempting or pausing a running Verification.** A suite killed midway wastes its whole run, and ADR-0384 frees a unit only by proof the holder is gone.
- **Priority for Run Slots and the pre-PR review capacity.** No measurement shows those waits matter. This is the adjacent alternative.
- **Fixing the Failed Run that `deliver stop` leaves, and its lost Tasks.** That is reuse of proven work, owned by Spec 0438 (stop and park) and Spec 0439 (reuse proven work).
- **Choosing `runs.max_verifying` per machine.** It is operator configuration; the Pantheon applies it.
- **Authenticating who marks.** Roundfix has no identity of the caller beyond the session. The rule of who may mark is process, written in the skill.
- **A reserved capacity unit.** That is V2.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: yes (0.96)
- unverified_assumption: no (0.25)
- market_question: no (0.08)
- verdict: indicated
- stage: ran
- shape: changed — waiting for the Praetor's close. It is proposed as narrowing "priority in the verification wait and maybe the queue order" to a priority tier with aging in the machine wait. Queue order and the standing repository priority are left as reserved options, and the hold loss is sent to 0438 and 0439.

## Rule challenges

- rule: ADR-0384, `docs/adr/0384-a-machine-verification-capacity-bounds-the-verifications-of-every-repository.md`, and the definition of **Machine Verification Capacity** in `CONTEXT.md`
- imposes: "waiters are served in arrival order: a waiter takes a unit only when the holders and the waiters ahead of it leave one free"
- prevents:
  - a waiter going ahead of an earlier one;
  - a standing repository precedence on the machine;
  - any order other than tickets.
- reading: the rule exists so that no waiter can lose every race, which is ADR-0384's rejected advisory-lock option. A tier with a starvation bound keeps that guarantee. The rule is current, not badly written; the request asks to evaluate a change to it.
- asked: 2026-12-09, idea
- answer: waiting
- effect: on change, the PRD states the new order (tier, then arrival, with the starvation bound) as a requirement, and a Task amends ADR-0384 and the `CONTEXT.md` definition together with the grant rule. On keep, this Spec is shelved (`status: parked`), the ADR gets its Kept Line, and the simpler alternative stands.

## Decisions

- 2026-12-09: the Idea stage ran because the judge found it indicated (above).
- 2026-12-09: the brief from the Supervisor session states that no person is present and that the Praetor closes the Idea. So every question the skill would ask is in Open Questions, with options and a recommendation, and none is decided by the author. The Rule Challenge waits with it.
- 2026-12-09: the scope comes from the maintainer's request (ai-memory `01a25b7c-c16a`, quoted in Problem): evaluate a verification priority.
- 2026-12-09: the ai-memory inbox of this project held no pending message when the stage began.
- 2026-12-09: no open Backlog Entry or Finding names verification priority. The `deliver park` entry of 2026-12-09 is already adopted by Spec 0438 and is not taken here.

## Open Questions

Every question below is reserved and waits for the Praetor, who asks the maintainer (`docs/agents/spec-routing.md`). The default applies only once that answer is given.

1. **Direction, and the Rule Challenge on ADR-0384.** (Reserved.)
   - (a) Change the arrival order to a tier with aging, and build F1 to F4. **Recommended**: it gives the maintainer's "this one first" without stopping anyone, at the cost of two Tasks.
   - (b) Keep ADR-0384. Rely on `runs.max_verifying: 2`, 0438's park, and a fix that keeps closed Tasks after a stop. Park this Idea.
   - (c) Build the reserved unit for a production repository instead (V2 stretch).
2. **Who may mark an item priority.** (Reserved: it binds every repository on the machine.)
   - (a) Any Supervisor may run the command, but the Roundfix skill says to mark only on a maintainer decision (a `DECISÃO DE MARCIO` block). The mark records its reason and the session. **Recommended**: Roundfix records, and the process decides. The skill text is a Governed Path and needs a tooling grant in the PRD.
   - (b) Only the operator, through a User Config key that lists marked Specs. No command.
   - (c) Anyone, with no process rule.
3. **Quaestor-first (F5).** (Reserved.)
   - (a) Add an operator-only User Config key naming repositories that are always priority, in the same tier as a marked item, and retire the outside script for the verification step. **Recommended**: it turns the 13/11 decision into a rule the machine obeys.
   - (b) Leave Quaestor-first to the script, and use only the per-item mark.
   - (c) A standing priority above a marked item, so Quaestor production work goes first even over another urgent item.
4. **Queue order (F6).**
   - (a) A marked item that has not started moves to the front of the not-started items of its own queue. **Recommended**: it is the "if it makes sense" part of the request, and it costs one line of order.
   - (b) Machine wait only; queue order stays as `deliver start` wrote it.
5. **The starvation bound.**
   - (a) Fixed at 30 minutes of waiting, more than one `quaestor-legacy` suite (median 908 s). **Recommended**.
   - (b) A User Config key, defaulting to 30 minutes.
   - (c) No bound, priority is absolute.
6. **When the mark ends.**
   - (a) At merge, park or cancel of the item, or by explicit clear. **Recommended**.
   - (b) After a fixed time, such as 24 h, as well.

### Cost, risk and estimate

- **Effort.** Two implementation Tasks plus the QA gate.
  - Task 1: the tier and the starvation bound in the grant rule, as an optional v1 field, with the ADR-0384 amendment and the `CONTEXT.md` change.
  - Task 2: the mark command, its end, the status surfaces and the skill text, plus F5 or F6 if chosen.
- **Estimate.** About 3 to 5 h of Runs on the mini at today's Clean rate (42%), including one Delivery Retry.
- **Risk.** Low in code: one grant rule and one optional field. Medium in operation: mixed binaries make priority best-effort, and a mark slows other repositories.

### Queue position (recommendation; the priority is the maintainer's)

After 0438, because the park and the stop that names interrupted items are the complement this Spec leans on. Behind 0432, 0433, 0434 and 0436, which are already planned and fix Run quality. Ahead of 0439 and 0440, which are larger and compounding; this one is a quick win that does not touch their files. If the maintainer answers (b) to Question 1, it leaves the queue.
