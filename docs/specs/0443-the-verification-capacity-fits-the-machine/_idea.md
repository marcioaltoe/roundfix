---
spec: 0443-the-verification-capacity-fits-the-machine
created: 2026-12-09
status: proposed
leverage: quick-win
---

# The Machine Verification Capacity fits the machine

## Overview

**Problem.** The Machine Verification Capacity (`runs.max_verifying`) is `1` on every machine unless an operator raises it by hand (ADR-0384). The `1` came from one measured case on one twelve-core MacBook. No one measured it on other machines, and Roundfix never says that a machine could take more.

**Who.** Every machine that runs Runs and Delivery Queues for more than one repository: the maintainer's Mac mini, the droplet, the MacBook, and adopters' machines.

**Why it matters.** Each repository's Verification waits for the other repositories' Verifications even when the machine has room. On the mini this cost 11.3 hours in seven days. The maintainer: "To cansado de limitar o desenvolvimento pelo roundfix tb" (09/12/2026, through the Praetor, ai-memory `01a25b7c`).

**Ambition.** A quick win. When the operator sets no value, the capacity is computed from the machine's logical CPUs and memory. `roundfix doctor` shows the computed value, the configured value and the waits it measured. An explicit operator value still wins, with no surprise.

## Problem

**The default was chosen on one case and one machine.** On 2026-11-10 the Vortex Delivery Queue stopped three times on time-sensitive tests. Each time, a Roundfix Run verified on the same twelve-core MacBook, and `go test` took every core, with load at 14/36/34 (`docs/references/2026-11-10-vortex-verifications-of-different-repositories-collide-on-one-machine.md`). Two Specs answered that case. ADR-0384 added the machine capacity with default `1`. ADR-0385 added the Verification Core Budget, which exports `GOMAXPROCS` and `ROUNDFIX_VERIFICATION_CORES` so that a Verification no longer takes every core. So the root cause of the Vortex case, an uncapped `go test`, now has its own guard. The `1` stayed anyway.

**The `1` costs real time on a machine with room.** Mini, measured over 02/12 to 09/12 (`delays-report.md`, events `took the Machine Verification Capacity after waiting`):

- 93 waits, totalling 11.3 hours;
- up to 23 minutes per wait.

Today, Spec 0139 of quaestor-legacy and Spec 0102 of Indexus competed for the single slot. The machine had 10 logical CPUs and 16 GB, load 2.2 and 77% memory free. The maintainer raised the mini to `2` by hand on 09/12. Before that, on 13/11, he had kept it at `1` for two reasons:

- the mini also serves production MCPs and APIs;
- the Linux Lane overflowed colima's 3 GB with one Verification.

ADR-0452 retired the Linux Lane on 24/11, so the second reason is gone. The first reason is real, and a computed value must respect it (see Risks).

**Changing the constant alone reaches no existing machine.** `roundfix init --scope user` and `roundfix setup` write `max_verifying: 1` into every User Config they create (`internal/config/config.go`, `defaultConfigYAML`). The mini's file carries it explicitly. A new default would apply only where the key is absent. So the shape must also say:

- what setup writes from now on;
- how an operator learns that an explicit `1` is below what the machine can take.

**The capacity and the core budget pull against each other.** The budget is half the logical CPUs divided by `runs.max_verifying`. On the mini with `2`, each Verification gets `10/2/2 = 2` cores, down from 5. More Verifications at once each run on fewer cores. The suites that read the budget get slower, and the ones that do not read it are unaffected:

- Go suites read `GOMAXPROCS` and slow down;
- quaestor-legacy's serial pytest is unaffected;
- Indexus's vitest is unaffected unless it opts in.

`roundfix doctor` only warns when the product exceeds the CPUs (`internal/cli/doctor_verification_cores.go`). Today nothing helps an operator choose the pair.

### Market Data

- **Bazel** sizes local execution from the host, as resource expressions over `HOST_CPUS` and `HOST_RAM` (for example `HOST_CPUS*.5`), not from a fixed constant (bazel.build command-line reference).
- **Gradle** defaults `org.gradle.workers.max` to the CPU count. Users report that a CPU-only default overcommits memory: 32 workers × 6 GiB is 192 GiB (gradle/gradle#14431). That is the argument for a memory bound beside the core bound.
- **Jest.** Teams fix flaky CI tests by bounding Jest's `maxWorkers` to a share of the cores ("50%"). This is the same mechanism as the Vortex case.

## Core Features

| #   | Feature | Priority | Description |
| --- | ------- | -------- | ----------- |
| F1  | Computed default | Critical | With no `runs.max_verifying` in User Config, the capacity is computed from the machine: at least 1, bounded by a core rule and by a memory rule (Open Question 1). On the mini it gives 2, the value the maintainer chose by hand. An explicit value, including `0` (off), still wins. |
| F2  | Setup stops pinning `1` | Critical | `roundfix init --scope user` and `roundfix setup` no longer write `max_verifying: 1`. They write the key as a comment that names the computed value, so a new machine gets the computed default. An older binary that reads the same User Config finds no key and keeps its own `1`; it does not fail. |
| F3  | Doctor shows the three numbers | High | The `verification-capacity` line of `roundfix doctor` names the configured value and its source (User Config or computed), the computed value, and the last 7 days of capacity waits from the recorded Run Events (count, total, longest). It warns when an explicit value is below the computed one while waits were recorded, and when it is above the computed one. In both cases it names the edit. It never rewrites User Config. |
| F4  | Capacity and core budget stay coherent | High | The capacity and the Verification Core Budget are chosen as one pair. The core rule of F1 never yields a budget below a floor per Verification (Open Question 2). `doctor`'s `verification-cores` line keeps its over-commit warning. |
| F5  | Contract and guides follow | Medium | ADR-0384 (and ADR-0385 if F4 changes its formula), the **Machine Verification Capacity** glossary entry and `docs/user-guide/configuration.md` state the computed default and the old `1` written by setup. |

## KPIs

| KPI | Target | How to measure |
| --- | ------ | -------------- |
| Capacity wait on the mini | From 11.3 h to < 4 h per 7 days, at a comparable Run count | Sum of `took the Machine Verification Capacity after waiting` events, 7 days before and after (the same query as `delays-report.md`, or Spec 0439 F1 when it exists) |
| Longest single wait | From 23 min to < 10 min | Same events, maximum |
| Collisions caused by the higher capacity | 0 Runs whose repository Verification fails with a timeout in a test the Task did not touch while another Verification held a unit | `runs causes` and the `verification/` logs of failed Runs, 14 days after release |
| Machines left at the old pinned `1` without reason | 0 after the operator reads `doctor` | `doctor` warning count on the mini, the MacBook and the droplet |
| Production impact on the mini | Load stays < 8 on 10 CPUs (1-minute average) while 2 Verifications run | Pantheon's host metrics, during the 14 days after release |

## Feature Assessment

| Criteria        | Question                                            | Score |
| --------------- | --------------------------------------------------- | ----- |
| Impact          | How much more valuable does this make the product?  | Strong: removes up to 11 h of weekly waits on the busiest machine, with no manual tuning |
| Reach           | What % of users would this affect?                  | Strong: every machine with more than one repository; zero effect on machines with one |
| Frequency       | How often would users encounter this value?         | Must do: every Verification of every Run and queue gate |
| Differentiation | Does this set us apart or just match competitors?   | Maybe: matches what build tools (Bazel, Gradle) already do |
| Defensibility   | Is this easy to copy or does it compound over time? | Maybe: compounds only with Spec 0439's time ledger (measured tuning) |
| Feasibility     | Can we actually build this?                         | Must do: the capacity, the budget and the doctor lines exist; the change is a default, a template and a doctor line |

## Integration with Existing Features

| Integration point | How |
| --- | --- |
| ADR-0384 Machine Verification Capacity | Its default changes from `1` to computed. Entry files, arrival order and reclaim by proof are untouched. |
| ADR-0385 Verification Core Budget | Divides by the capacity. F4 keeps the pair coherent. |
| `roundfix doctor` `verification-capacity` and `verification-cores` lines | F3 extends the first. The second keeps its warning. |
| `roundfix init --scope user`, `roundfix setup` | F2 changes the template they write. |
| Spec 0442 (verification priority, Idea in progress) | Same component and same ADR. 0442 decides **who** takes a free unit first. This Idea decides **how many** units exist. See Open Question 4. |
| Spec 0441 (lossless pause, Idea in progress) | No overlap. Pausing a Run to give way matters less when the machine has a second unit, but it is still needed when a second unit is not enough. |
| Spec 0439 F1 (time ledger) | Would measure this Idea's KPI better. This Idea does not wait for it: the wait events already exist. |

## Trade-off Insights

- **Recommended approach:**
  - F1 to F5 as one small Spec: two implementation Tasks plus the QA gate.
    - Task 1: the computed default, the setup template and the contract (F1, F2, F4, F5).
    - Task 2: doctor (F3).
  - A fixed rule, with no live load sampling.
  - The explicit value always wins.
- **Key trade-offs:**
  - **Computed versus measured.** A fixed rule is predictable and testable. A live-load rule adapts to production services, but load is a lagging signal, and an adaptive gate can admit a second suite just before a production spike. The fixed rule plus doctor's measured waits gives the operator the evidence without moving the gate under them.
  - **Capacity versus core budget.** More units means fewer cores each. Go suites on the mini go from 5 to 2 cores at capacity 2. The wall time of one Verification may grow while the total wait falls.
- **Risks identified:**
  - **Production co-tenancy.** The computed value cannot see the mini's production MCPs and APIs. Only the operator's explicit value or a reserve in the rule protects them (Open Question 1).
  - **The Vortex collision can return.** Suites that do not read the budget, such as the Vortex vitest at a fixed 4 workers or serial pytest, still collide when two run together. The KPI watches for this. The fix there is the adopter's opt-in to `ROUNDFIX_VERIFICATION_CORES`, which is not Roundfix's change.
  - **Mixed binaries on one Roundfix Home.** An adopter on Roundfix 0.141 shares `~/.roundfix/config.yml`. With the key absent, it uses its own `1` while a new binary uses 2. The entry files are shared, so the old process just waits longer; it never over-admits. A string value such as `auto` would make old binaries refuse the whole User Config, which is why F2 uses an absent key, not a new word.
  - **The droplet's core and memory counts were not read in this study.** Its computed value is unverified.
- **Dissenting view:**
  - **Keep `1` and only add the doctor hint.** Only the operator knows whether production lives on the machine. The mini case was solved by hand in minutes, and a wrong computed value costs Runs that fail on timeouts, the very failure ADR-0384 was written for.
  - **Answer.** The `1` is also a guess, and its cost (11.3 h per week) is measured while its benefit on this machine is not. The explicit value keeps the operator's veto.
- **Stretch goal (V2+):** an adaptive capacity that admits one more Verification when the last N Verifications ran with load below a threshold, using Spec 0439's time ledger as evidence. It needs weeks of ledger data first.

## Opportunity Scan

1. **More ambitious: an adaptive admission gate.**
   - **What.** Admit another Verification while the 1-minute load per CPU stays below a threshold and free memory stays above a floor.
   - **Why it is powerful.** It sees production load.
   - **Scale and score.** Medium scale. Impact Strong, Feasibility Maybe: lagging signals, hard to test, and it changes the reclaim and arrival-order contract of ADR-0384.
2. **Simpler: change the constant to `2` and add the doctor hint.**
   - **What.** A new constant plus the hint.
   - **Why it is powerful.** One line.
   - **Scale and score.** Small scale. Impact Maybe: wrong on 4-core and 32-core machines alike, and it still reaches no machine whose setup wrote `1`.
3. **Adjacent: verification priority (Spec 0442).**
   - **What.** The urgent item takes the next free unit.
   - **Why it is powerful.** It solves the 0139-versus-0102 case even at capacity 1.
   - **Scale and score.** Already its own Idea. Strong, but it reorders the waits and does not remove them.

**Chosen direction:** original, with the memory bound and the doctor evidence. It is the smallest change that reaches existing machines (F2, F3) and is right across machine sizes (F1). The adaptive gate stays as the V2+ stretch, after Spec 0439 records the data it needs.

## Out of Scope (V1)

- **Live-load admission.** Lagging signal and a contract change to ADR-0384's queueing; V2+ after Spec 0439's ledger.
- **Rewriting an existing User Config.** Roundfix never edits the operator's file. `doctor` names the edit (F3).
- **Priority among waiters.** Owned by Spec 0442.
- **Making adopters' test runners read the budget.** That is protected tooling in each adopter (ADR-0385); each repository opts in.
- **A Project Config key.** The capacity stays machine-wide and User Config only (ADR-0384).
- **Pausing a Run without losing its work.** Owned by Spec 0441.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: yes (0.90)
- unverified_assumption: no (0.17)
- market_question: no (0.08)
- verdict: indicated
- stage: ran
- shape: changed — "computed or measured by doctor" became computed by a fixed rule with the explicit value winning, and doctor reports the measured waits and the gap. Two parts were added because changing the default alone would reach no existing machine: setup stops pinning `1`, and the core budget is kept coherent with the capacity.

## Rule challenges

None.

Two rules are touched, and neither needs a Rule Challenge:

- **ADR-0384** (`docs/adr/0384-a-machine-verification-capacity-bounds-the-verifications-of-every-repository.md`, "`1` by default") and the **Machine Verification Capacity** glossary entry. The maintainer's request asks for this change directly (ai-memory `01a25b7c`, 09/12/2026: the default moves from a fixed `1` to a value computed from the machine), so the change is already decided.
- **ADR-0385's formula** stays as it is unless Open Question 2 chooses otherwise. Neither answer contradicts a rule the goal cannot work around.

## Decisions

- 2026-12-09: the Idea stage runs by the maintainer's decision, relayed by the Praetor (ai-memory `01a25b7c`). No person was present in this session, so every open choice below waits with a recommendation.
- 2026-12-09: the maintainer raised the mini's `runs.max_verifying` to `2` by hand (Praetor). This Idea treats that as the reference the computed value must reproduce on the mini.
- No ai-memory messages were pending for this project when the stage started. The digest of external research was not sent to the Secondbrain owner, because this session's brief forbids sending messages. The Supervisor session can send it.

## Estimate and queue position

- **Cost.** Two implementation Tasks plus the QA gate.
  - The touched code is small: the config default and template (`internal/config/config.go`), `internal/corebudget` if the formula changes, and the two doctor lines (`internal/cli/doctor_verification_cores.go`, `internal/cli/machine_verification_status.go`).
  - One ADR amendment, the glossary entry and the user guide.
- **Estimate.** 4 to 8 hours of Runs, with one retry. This is an estimate from the Roundfix Runs of 0422 to 0428 on the mini (7 of 7 Clean), not a measurement of this Spec.
- **Risk.** Low for the code. Medium for the operational outcome: production co-tenancy, and adopters' suites that ignore the budget. The KPIs above watch both.
- **Queue position (recommendation; the priority is the maintainer's).**
  - After 0438, whose plan PR #1035 is open, and after 0432, 0433, 0434 and 0436, which are already planned.
  - Before 0439 and 0440, which are larger.
  - Together with 0442 if they merge (Open Question 4).
  - **Why not first.** The mini is already at `2` by hand, so the urgent pain is relieved. What remains is every other machine, the setup template, and the evidence in `doctor`.
  - **The 14/12 return.** If the droplet's Roundfix queue returns to the mini on 14/12 at the `1` recorded in decision `01a25b2a`, which predates today's raise, the order should move up. See Open Question 5.

## Open Questions

1. **The rule that computes the capacity.**
   - **(A) Recommended:** `max(1, min(floor(half the logical CPUs / 2), floor(memory GB / 6)))`. Each Verification keeps at least 2 cores, and each needs about 6 GB. It gives:
     - mini (10 CPUs, 16 GB): 2;
     - twelve-core MacBook: 3, or less with little memory;
     - a 4-core machine: 1.
   - **(B)** Cores only: `max(1, floor(logical CPUs / 5))`. Simpler, but no memory guard (Gradle's failure).
   - **(C)** A fixed reserve for co-tenants: one core in four is never counted.
   - Default until answered: A. Not reserved. The PRD may adopt it under following.
2. **The core budget at the higher capacity.**
   - **(A) Recommended:** keep ADR-0385's formula (half of the CPUs divided by the capacity). Rule 1(A) already guarantees at least 2 cores each.
   - **(B)** Divide all CPUs minus a reserve by the capacity, so each Verification keeps more cores. This amends ADR-0385 and raises the load on co-tenants.
   - Default: A. Not reserved.
3. **What `doctor` does about an explicit value set by an old setup.**
   - **(A) Recommended:** warn when it differs from the computed value and waits were recorded, and name the edit.
   - **(B)** Warn only, with no wait evidence.
   - **(C)** Stay silent: an explicit value is the operator's.
   - Default: A. Not reserved.
4. **One Spec with 0442 or two.** Both change the Machine Verification Capacity contract (ADR-0384). Spec routing prefers to fold a small source of the same context into a Spec being planned.
   - **(A) Recommended:** plan 0443 inside 0442 when the two together stay within four implementation Tasks; otherwise keep two Specs, delivered in sequence, with 0443 first.
   - **(B)** Always two Specs.
   - **Reserved.** It changes the scope of another Spec, so it is the maintainer's or the Praetor's call.
5. **The mini's value after the droplet returns on 14/12.** Decision `01a25b2a` (09/12 11:17 BRT) says the queue returns to the mini "com max_verifying=1". The raise to `2` came later the same day.
   - **(A) Recommended:** keep `2`, because it is the more recent decision.
   - **(B)** Return to `1` on 14/12.
   - **Reserved:** an operational decision of the maintainer, through the Praetor.
6. **The droplet's computed value.** Its CPU and memory counts were not read in this study.
   - **(A) Recommended:** read them at the PRD and record the computed value there.
   - **(B)** Treat the droplet as out of scope.
   - Default: A. Not reserved.
