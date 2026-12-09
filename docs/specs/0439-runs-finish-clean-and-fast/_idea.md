---
spec: 0439-runs-finish-clean-and-fast
created: 2026-12-09
status: promoted
leverage: compounding
---

# Runs finish Clean and fast: measure where a Run's time goes, stop the loops, then cut

## Overview

**Problem.** Most Implement Runs end Unresolved, and the Runs that do close take long. On the droplet, 2 of 29 Runs ended Clean in 48 hours. On the Mac mini, 27 of 71 did. Verification takes 38% to 47% of a Run's time. The same failing command can return Run after Run with nothing stopping it. The maintainer called these Run problems "old" and accepted "a complete refactor from some point" if that is what it takes (request below).

**Who it is for.** The Supervisor sessions and the maintainer, who pay for every Unresolved Run in Agent turns, machine time and Delivery Retries, and every adopter repository whose Delivery Queue runs on the mini.

**Why it is valuable.** An Unresolved Run costs a full Agent cycle and gives back no delivery. On this Mac, Runs that ended Unresolved took about 139 hours of Run time from 06/11 to 09/12. Runs that ended Clean took about 120 hours. Every point of Clean rate gained returns to every Spec of every repository.

**How ambitious V1 should be.** First make the cost visible and stop the loops that are already proven wasteful. Only then cut the code where the measurement points. The refactor is a measured step, not the opening move.

## Problem

**The request.** The maintainer wrote on 09/12/2026 at 11:09 BRT (ai-memory `01a25b23-7b30`):

> "Então talvez o que a gente tenha que fazer é melhorar a performance e aí aproveitar esse tempo do droplet para melhorar a performance do Roundfix para a gente ter mais produtividade. Esses problemas de runs, isso aí é antigo e o Roundfix sempre teve isso, nem que seja uma refatoração completa a partir de algum ponto aí."

Scope: plan only (Idea and PRD) for now.

**Scenario 1: a loop nobody stops.** Spec 0432 ran 7 consecutive Runs that ended Unresolved, and the same verification `grep` failed in 9 of 10 attempts. The Daemon already recognizes the repetition. `classifyRepeatedFailure` hashes the command and its normalized diagnostic (ADR-0136) and finds the same signature in an earlier Run of the Spec. It then only adds a `Repeated` note to the repair prompt (`internal/daemon/task_engine.go:1991-2027`, `internal/runevent/event.go:100`). Nothing compares attempt 1 with attempt 2 inside one Run. A Delivery Retry starts the Spec again until `MaxRetries` (`internal/delivery/engine.go:635`), and no retry checks the signature.

**Scenario 2: time that nobody can split.** No Run Event carries a duration. The time per attempt can be derived only from `daemon.verification` phases (waiting, started, command-passed, failed) and `agent.*` events. A slot wait exists only as a queue blocker text (`WaitRunSlot`, `internal/delivery/engine.go:264`). The QA gate has no duration of its own. `roundfix runs list` (`internal/cli/runs.go:73-139`) shows state and elapsed time. `roundfix runs causes` (`internal/runcause/report.go:124-291`) shows failed attempts, corrective Tasks and feedback rounds. Neither computes a Clean rate, attempts until close, or time per phase. The breakdowns below came from the Pantheon's own reading of the records, not from a Roundfix report. `runs causes` on this Mac reports 0 items for this repository since 07/12, because these Runs ran on the droplet and nothing gathers records across machines.

**Scenario 3: work that runs again for nothing.**

- **The profile preflight.** Every Run and every queue item proves each runtime profile again in a disposable ACP session, with retries on setup timeouts, and caches nothing (`internal/cli/profile_preflight.go:53`, ADR-0298). One Batch of Spec 0139 of another repository ran 11 pre-work probes.
- **The repository Verification.** It runs at every Task settlement (ADR-0342). It also runs as the repository precondition before the Agent, and once in the QA gate. The Daemon has no rule to skip a tree it already verified.
- **The adopter suite.** In `quaestor-legacy`, `make verify` takes 800 to 1,150 s: 9,459 pytest tests run serially, without `-n`.

**Scenario 4: processes and queues nobody owns.**

- **Queues.** On the mini, 10 of 12 Delivery Queues had no owner process. The queue records only `OwnerPID` and `OwnerIdentity` (`internal/store/delivery.go:46-52`), with no lease and no heartbeat. A queue item records no time of entry into its stage, so an item stuck in `running` under a live owner looks the same as one that is progressing.
- **Sessions.** One orphan Agent session lived 541 minutes. Today an Agent turn has no idle or overall timeout: `RunPrompt` waits until the Run Budget or a stop (`internal/agent/acpx_runner.go:1441-1578`). Roundfix reaps only disposable profile-proof sessions (`internal/agent/unclosed_proof_session_reaper.go`). `roundfix doctor` reports process residue and kills nothing (ADR-0127).

**Already planned elsewhere.** The day's 0432 history found five other defects, and two Specs already take them:

- A task too large for one turn.
- An Agent that never ran the whole package.
- Repair turns that did not rerun the failing test.
- A queue that could not park an item.
- A pre-PR review parked on a no-findings note.

Spec 0437 takes the whole-test-unit rule of `implement-task`. Spec 0438 takes no-defect review notes, parking a queue item by hand, the 30-minute idle turn and QA decision lines. This Idea builds on both and repeats none of them.

### Market Data

Roundfix is internal tooling with no market question; the judge rated `market_question` no (0.08). No web research was run and no Secondbrain digest was sent. The data below is the operational evidence.

| Measure (Pantheon, 48 h, 07/12 11:00 to 09/12 10:57 BRT; outside evidence relayed in the brief of 09/12) | Droplet (Linux, roundfix only) | Mac mini (all repos) |
| --- | --- | --- |
| Runs / Clean | 29 / 2 (7%) | 71 / 27 (38%) |
| Run duration median / p90 | 15 / 34 min | 22 / 56 min |
| Share: agent / QA / verification / slot wait | 25% / 17% / 47% / 2% | 39% / 3% / 38% / 17% (381 min) |
| Machine idle | 86% | not reported |
| `make verify-changed` median | 332 s | not reported |

The numbers below were measured on this Mac on 09/12 with `roundfix runs list --all --state all --limit 0`. They cover 394 Implement Runs retained from 06/11 to 09/12.

- **Outcomes.** 176 Clean (45%), 197 Unresolved, 10 Failed, 9 Stopped, 1 BudgetExceeded.
- **Duration.** Clean Runs had a median of 31 min and a p90 of 76 min. Unresolved Runs had a median of 34 min and a p90 of 86 min.
- **Runs per target.** Of 180 targets, 90 closed in one Run and 53 took three or more. The worst took 8, 9 and 11 Runs. Spec 0095 of another repository took 9.

## Core Features

| #   | Feature | Priority | Description |
| --- | ------- | -------- | ----------- |
| F1  | Run time ledger | Critical | Every attempt of a Run records how long it spent in each phase: Agent turn, Task Verification, repository Verification, QA gate, pre-work probes, verification capacity wait and Run slot wait. Each record names the machine and the repository. |
| F2  | Delivery report | Critical | One read-only report, per repository and per machine, over a date window. It shows the Clean rate, Runs and Delivery Retries until a Spec closes, first-Run Clean, the time split from F1, probes per Batch, and the top repeated failure signatures. It answers the eight questions below from records, not from hand counts. |
| F3  | Repeated failure stops early | Critical | A Run stops early when a Task fails Verification again with the same signature it failed with in the previous Run of the same Task, and the Task's plan inputs did not change. The item parks with a Park Class that names the signature and says the plan or the environment must change. Delivery Retry still brings it back (ADR-0398). |
| F4  | Ownerless and stuck queues are visible | High | Delivery Queue items record when they entered their stage and when they last progressed. `deliver status` and the F2 report then name a queue that has items to advance but no owner process, and an item that has not progressed past a bound under a live owner. |
| F5  | Agent sessions die with their Run | High | When a Run ends, every Agent session it started is closed. Sessions of a Run that died hard are found by a record that ties each session to its Run, and are ended only when Roundfix can prove the process is that session (ADR-0266). This builds on Spec 0438's idle turn. |
| F6  | Proven work is not proven again | Medium | A profile proof is reused across Runs on the same machine for a bounded window. A repository Verification is not run again on a tree identical to one that already passed it in the same Run. Both are measured with F1 before and after. |
| F7  | Refactor at the measured hot spot | Medium | Once F1 and F2 show where time and failures concentrate, cut the Run loop at that point. The leading candidate is the Verification attempt pipeline inside `internal/daemon/task_engine.go`: precondition, pre-work probe, settlement checks and repair. The expected gain is stated before the cut and measured after it. |

## The eight questions

For each question: what is known, what must be measured, and how. "F1" and "F2" refer to the features above.

1. **Clean rate per Spec and attempts until close.**
   - Known: 7% Clean on the droplet and 38% on the mini (Pantheon). On this Mac, 45% Clean overall, half of all targets needed two Runs or more, and 53 of 180 needed three or more.
   - Not recorded: attempts until close, first-Run Clean, and the Delivery Retries linked to the Runs they started.
   - How: F2 groups Runs by Spec slug and queue item, counting `RetryCount` and the `daemon.outcome` reason, which `runs causes` does not read today.
2. **The repeated-failure loop.**
   - Known: the signature already exists (ADR-0136), and the Daemon detects a repeat across Runs and only informs the repair prompt. Spec 0432 failed 9 of 10 times on one `grep`.
   - Must measure: how many Unresolved Runs repeat the last Run's signature for the same Task, across all repositories.
   - How: F2 reads the `RepeatedFailure` already on the outcome. F3 stops the loop at the second identical Run.
3. **Time per attempt by phase and repository.**
   - Known only from the Pantheon's derivation (above). No Roundfix record holds durations.
   - How: F1 timestamps in one place, at `verificationAttemptRequest` and `publishTaskEvent` (`internal/daemon/engine.go:204-248`), which every Verification step already passes through. It adds the Agent turn's start and end, the QA gate span and the Run slot wait. ADR-0098 bounds the precision to one event batch.
4. **Does every attempt need the full `make verify`?**
   - Known: no. A repository chooses its command with `defaults.verification`. Roundfix itself uses `make verify-changed`, which runs no package tests at a Task settlement and the Complete Suite Run once after the archive.
   - The 800 to 1,150 s figure is `quaestor-legacy`'s own `make verify` with serial pytest. That is that repository's Makefile, not Roundfix.
   - Open in Roundfix: the repository command runs at the precondition, at each settlement and in QA, with no rule to skip a tree that already passed.
   - How: F1 counts repository Verification runs per Run and their seconds. F6 tests the skip. The adopter's `pytest -n` goes to that repository (Open Question 6).
5. **Pre-work probes per Batch.**
   - Known: each Task runs the repository precondition and a probe of every declared command before its Agent turn (`task_engine.go:942-1004`). Each Run also proves every runtime profile, with no cache (`profile_preflight.go:53`). One Batch ran 11 probes. Probe counts and durations are not recorded; they exist only as `batch-NNN-probe-N.log` files.
   - How: F1 records count and seconds, and F2 shows probes per Batch. F6 reuses profile proofs.
6. **Orphan sessions.**
   - Known: one session lived 541 min. Turns have no idle timeout until Spec 0438. Only proof sessions are reaped, and nothing ties an acpx session name to its Run.
   - How: F5 records that tie, and F2 counts sessions alive after their Run ended, with their age.
7. **Queues without an owner, and queues stuck in an active stage.**
   - Known: 10 of 12 queues on the mini had no owner. `deliver status` proves only that a recorded owner is gone (ADRs 0279, 0373, 0450). Items carry no timestamps, so a stuck item is invisible.
   - How: F4 adds time in stage and last progress. F2 counts ownerless queues with items that can advance, and items over the bound per stage.
8. **A/B of the same commit on the mini and the droplet.**
   - Known: no record names the machine. `store.Run` has `HeadSHA`, `Agent`, `Model` and `ReasoningEffort`, but no host.
   - How: F1 adds the machine label. After F1 ships, the Pantheon or Supervisor runs the same Spec at the same commit, same profile and same Task Graph on both machines, and F2 compares the phase splits. The droplet runs whole Runs; this is a measurement, not a Linux Lane of the Delivery Queue (ADR-0452).

## Where a refactor would start

The Run loop concentrates in a few files. Line counts are non-test lines, measured from the worktree on 09/12:

| File | Lines |
| --- | --- |
| `internal/cli/cli.go` | 6,370 |
| `internal/daemon/task_engine.go` | 4,581 |
| `internal/cli/deliver_workflow.go` | 2,982 |
| `internal/agent/acpx_runner.go` | 2,335 |
| `internal/delivery/engine.go` | 2,216 |
| `internal/daemon/engine.go` | 1,923 |

`task_engine.go` holds many jobs in one file:

- the Task scheduler and worker;
- the verification gate and capacity;
- the pre-work probes and the repair turn;
- commit preparation and stage-path filtering;
- the whole QA gate (`runQAGate`, about 460 lines at `:3087-3550`).

**The recommended first cut.** Extract one Verification attempt pipeline: precondition, probe, Task Verification, settlement checks, repair and repeat detection. Give it a single timing point and a single stop decision, so that F1, F3 and F6 live in one unit. The QA gate moves out second.

**The gain to measure.**

- The verification share of attempt time on the droplet falls from 47% to below 30%.
- Runs that repeat the previous Run's signature fall to zero.
- Wall minutes per Clean Spec fall.

Each is measured on the same commit, before and after, with F1 and F2. A full rewrite is not recommended until F2 has two weeks of data that point at a structural cause. See the dissent below.

## KPIs

| KPI | Target | How to measure |
| --- | ------ | -------------- |
| Clean rate of Implement Runs, per machine | > 70% on each machine (from 7% on the droplet and 38% on the mini) | F2 over a rolling 14-day window |
| Runs until a Spec closes | median 1, p90 ≤ 2 (today 53 of 180 targets needed 3 or more) | F2, Runs and Delivery Retries per Spec slug |
| Runs that repeat the previous Run's failure signature on the same Task with unchanged plan inputs | 0 started after the second | F2 over the `RepeatedFailure` records; F3 enforces it |
| Verification share of attempt time on the droplet | < 30% (from 47%) | F1 phase split, droplet, 14-day window |
| Run slot wait share on the mini | < 5% (from 17%) | F1 slot-wait span, mini, 14-day window |
| Agent sessions alive more than 30 min after their Run ended, and queues with advanceable items but no owner for more than 10 min | 0 | F2 counts both from F4 and F5 records |

## Feature Assessment

| Criteria        | Question                                            | Score |
| --------------- | --------------------------------------------------- | ----- |
| Impact          | How much more valuable does this make the product?  | Must do. Unresolved Runs are about half of all Run time on this Mac. |
| Reach           | What % of users would this affect?                  | Must do. Every repository that runs Roundfix Runs, on both machines. |
| Frequency       | How often would users encounter this value?         | Must do. Every Run, dozens a day. |
| Differentiation | Does this set us apart or just match competitors?   | Strong. A delivery loop that stops its own repeated failures and reports its own cost. |
| Defensibility   | Is this easy to copy or does it compound over time? | Strong. The ledger accumulates. Each later change is measured against it. |
| Feasibility     | Can we actually build this?                         | Strong. The signature, the event journal and one verification path already exist. The refactor is the risk. |

Leverage: **compounding**. The ledger makes every later performance and reliability change measurable.

## Trade-off Insights

- **Recommended approach.** Measure, stop the proven loops, then cut. The work goes in three Specs, in order:
  - Spec A, the ledger and report: F1 and F2.
  - Spec B, loop and ownership: F3, F4 and F5.
  - Spec C, the cut: F6 and F7, at the hot spot F2 shows.
  - A and B can run in sequence on the droplet. C waits for about two weeks of A's data.
- **Key trade-offs.**
  - Measuring first delays the refactor the maintainer is open to. It means the refactor is aimed and its gain can be proven.
  - F3 trades a few Runs that might have passed on the third try for an early park. ADR-0136 already accepts a false repeat as the cheaper error.
  - F6 trades some repeated proof for speed, and touches the Gate Time Rule (Open Question 3).
- **Risks identified.**
  - F1 adds writes to the Run Event Journal (ADR-0098 batching).
  - F3 can park an item whose failure was environmental. It must not count against the retry allowance (ADR-0335).
  - F6's skip can hide a real regression if "same tree" is defined loosely.
  - Cross-machine data needs the droplet's records gathered. `runs causes` here sees none of them today.
  - The refactor of a 4,581-line file during active delivery collides with every Spec that touches the Daemon.
- **Dissenting view.** "The defects are old and structural; measuring again only defers the refactor." The 0432 day alone showed five distinct defects in one Spec, and the Run loop lives in a handful of files each over 2,000 lines. On this view, a rewrite of the Run loop from `task_engine.go` outward, behind the existing Run Database and Event Journal contracts, would fix classes of defect rather than instances. This dissent stays as input to the PRD's risks. If Spec A's data shows no single hot spot, it becomes the direction.
- **Stretch goal (V2+).** The report predicts a Run's Clean likelihood before it starts, from the repository's history, and suggests a plan change before the Run spends its cycle.

## Opportunity Scan

**The original.** "Improve Run performance, possibly a full refactor."

- Its ceiling is high, but it is unaimed. Without phase times, no one can say whether the 47% verification share is the command, the precondition, repeated settlements or capacity waits.
- A refactor started blind risks moving the cost rather than removing it.

**Alternative 1, more ambitious: rewrite the Run loop.**

- What: a new Run engine behind the Run Database and Event Journal contracts, with one pipeline per attempt and the QA gate separate.
- Why powerful: it removes classes of defect.
- Scale: massive.
- Score: Impact Must do, Reach Must do, Frequency Must do, Differentiation Strong, Defensibility Strong, Feasibility Maybe.

**Alternative 2, simpler: loops and visibility only.**

- What: F3, F4 and F5 without the ledger or the refactor.
- Why powerful: it stops the proven waste (Spec 0432's 7 Runs, the 541-min session, 10 ownerless queues) within days.
- Scale: small.
- Score: Impact Strong, Reach Must do, Frequency Strong, Differentiation Maybe, Defensibility Maybe, Feasibility Must do.

**Alternative 3, adjacent: fix the adopters' verification.**

- What: make each adopter's own `make verify` fast and parallel, as with `quaestor-legacy`'s serial pytest, and leave Roundfix as it is.
- Why powerful: it is the largest single verification cost on the mini.
- Scale: small per repository.
- Score: Impact Strong, Reach Maybe, Frequency Strong, Differentiation Pass, Defensibility Pass, Feasibility Must do. It belongs to each adopter's repository, not to Roundfix.

### Recommendation

**Proceed with: Hybrid.** That is Alternative 2's loop stops together with the original's refactor, gated by a ledger (F1, F2) that makes both measurable.

**Rationale.**

- The loops are proven waste and cheap to stop.
- The time split is unknown in Roundfix's own records.
- The refactor pays only when aimed.
- Alternative 3 is routed to the adopters (Open Question 6).
- Alternative 1 stays as the dissent and becomes the direction if Spec A finds no single hot spot.

**Chosen direction:** hybrid, as recommended. It waits for the Praetor's close (Open Question 1).

## Integration with Existing Features

| Integration point | How |
| --- | --- |
| Run Event Journal and `daemon.verification` and `daemon.task` events | F1 adds phase spans and a machine label at the one publishing path. |
| `roundfix runs causes` and `roundfix runs list` | F2 extends or sits beside them, read-only, keeping `roundfix/runs-causes/v1` intact. |
| Repeated failure signature (ADR-0136) | F3 turns the existing cross-Run detection into a stop. |
| Delivery Queue Park Class, Delivery Retry (ADR-0398) | F3 parks with a named class, and a retry returns the item. F4 adds stage timestamps. |
| Spec 0438 (idle turn, hand park, review notes, QA decision lines) | F5 builds on its idle turn. F4 builds on its hand park. Nothing is repeated. |
| Spec 0437 (whole test units in `implement-task`) | Its effect on repair turns is measured by F2, not changed. |
| `roundfix doctor` process residue (ADR-0127) | F5's Run-to-session record lets residue name its Run. |

### Sources that share this context

Candidates to adopt at the PRD. None was moved at this stage.

- `docs/backlog/2026-12-07-the-delivery-queue-cannot-drop-an-item-delivered-outside-it.md`: queue items nobody advances. Belongs with F4 in Spec B.
- `docs/backlog/2026-11-26-a-delivery-queue-item-of-a-cancelled-spec-stays-listed-as-parked.md`: the same queue-item state. Spec B.
- `docs/backlog/2026-11-19-the-fallback-probe-and-the-health-checker-agent-probe-are-dead-code.md`: probe code. Belongs with F6 and F7 in Spec C.
- Not grouped: `docs/backlog/2026-11-25-the-product-starts-most-of-the-suites-git-processes-and-the-cli-package-is-one-test-binary.md`, which is this repository's own test-suite time. It waits on Spec 0421 and belongs to the baseline test performance Spec the maintainer asked for on 08/12.

## Out of Scope (V1)

- **What Specs 0437 and 0438 already fix**: the whole-unit rule of `implement-task`, no-defect review notes, hand park, the 30-minute idle turn and QA decision lines. They are planned and must not be duplicated.
- **Adopter repositories' own verification**, such as `quaestor-legacy`'s serial pytest without `-n`. It is that repository's Makefile; Roundfix only reports it.
- **This repository's test-suite time.** It belongs to the baseline test performance Spec of 08/12 and the backlog entry waiting on Spec 0421.
- **A Linux Lane or Linux verification in the Delivery Queue.** ADR-0452 retired it. The droplet A/B is a measurement of whole Runs, not a lane.
- **Hardware, machine size or model and runtime selection changes.** The droplet is 86% idle, so hardware is not the bottleneck, and model choice has its own Specs (0432, 0433).
- **A full rewrite of the Run loop in V1.** It is held as the dissent until Spec A's data exists.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: yes (0.94)
- unverified_assumption: no (0.14)
- market_question: no (0.08)
- verdict: indicated
- stage: ran
- shape: changed — waiting for the Praetor's close; proposed as changing "improve performance, possibly a full refactor" into three ordered Specs (ledger and report, loop stop and ownership, aimed cut) with the full rewrite kept as dissent

## Rule challenges

None.

No rule blocks the recommended direction at this stage. Three rules bind later steps and are listed in the Open Questions:

- The Gate Time Rule of `docs/agents/specific-repository.md` ("Continuous integration and gate time") for F6's skip.
- ADR-0342 (every Task settles on the repository Verification) for F6.
- ADR-0038 (one Verification repair) for any change to attempts inside a Run.

## Decisions

- 2026-12-09: the Idea stage ran because the judge found it indicated (above).
- 2026-12-09: the brief from the Supervisor session states that no person is present and that the Praetor closes the Idea before the PRD. So this Idea was written with every question the skill would ask placed in Open Questions, with options and a recommendation, and none decided by the author. `write-idea` and `spec-routing.md` otherwise say an absent user leaves the feature as a waiting Backlog Entry. The brief's instruction was followed and the Praetor's close stands in for the draft approval.
- 2026-12-09: the scope comes from the maintainer's request (ai-memory `01a25b23-7b30`, quoted in Problem): Run performance and reliability, possibly reaching a refactor, plan only.
- 2026-12-09: the ai-memory inbox of this project held no pending message when the stage began.

## Open Questions

Every question below is an Idea-stage question. Under `docs/agents/spec-routing.md` it is reserved and waits for the Praetor, who asks the maintainer. The default applies only once that answer is given.

1. **Direction.** (Reserved: the Idea stage.)
   - (a) Hybrid in three Specs, ledger first. **Recommended**, because the time split is unknown and the loops are proven waste.
   - (b) Refactor first, from `task_engine.go`, with measurement inside it.
   - (c) Ledger and loop stops only, with no refactor planned.
2. **How the repeated-failure loop stops.**
   - (a) Park the item when a Run's Task fails with the same signature as that Task's previous Run and its plan inputs did not change, with a Park Class that does not consume the retry allowance when the signature is environmental. **Recommended**: it keeps ADR-0038's single repair and ADR-0398's way back.
   - (b) Also skip the repair turn inside the Run when attempt 1 repeats the previous Run's signature. This touches ADR-0038 and needs a Rule Challenge in the PRD.
   - (c) Warn only, in status and in the report.
3. **Verification run again on an identical tree (F6).**
   - (a) Measure first with F1. Then, in Spec C's PRD, request the Gate Time Rule's Measured Dossier as a Rule Challenge, together with the needed ADR-0342 change, before skipping a repository Verification on a tree that already passed in the same Run. **Recommended**: the repository rule requires the dossier for any change of verification shape.
   - (b) Keep every repository Verification as it is and measure only.
   - (c) Skip only the precondition when the previous settlement passed on the same tree.
4. **Profile proof reuse.**
   - (a) Reuse a passing profile proof on the same machine for 30 minutes, and prove again on any profile or runtime change. **Recommended**: it removes a per-Run cost that never changes between two Runs minutes apart.
   - (b) Prove once per queue owner start.
   - (c) Keep proving per Run.
5. **Who runs the mini and droplet A/B.**
   - (a) Roundfix ships the machine label and phase spans in Spec A. The Praetor and Pantheon then run the same commit, profile and Task Graph on both machines and read F2. **Recommended**: a measurement needs no new command.
   - (b) Spec A adds a command that replays a Spec at a commit for comparison.
6. **The adopters' slow verification (`quaestor-legacy` serial pytest).** (Reserved: it sends repository findings to another project.)
   - (a) The Praetor relays the measured finding to that project, and Roundfix only reports verification seconds per repository. **Recommended**.
   - (b) Roundfix detects and warns about serial suites in `doctor`.
7. **Grouping of open sources.**
   - (a) Spec B adopts the two Delivery Queue item backlog entries, and Spec C adopts the dead probe code entry. **Recommended**: same component, same context.
   - (b) Leave them as separate entries.
8. **Orphan Agent sessions (F5).**
   - (a) At Run end, and in `roundfix gc`, end sessions that a recorded Run-to-session link and a proven process identity tie to a terminal Run (ADR-0266). **Recommended**.
   - (b) Report them in `doctor` and kill nothing, as ADR-0127 does today.
9. **When the refactor (F7) starts.**
   - (a) After 14 days of Spec A data on both machines, at the hot spot it names. **Recommended**.
   - (b) Right after Spec A ships, at the Verification attempt pipeline, without waiting for data.
