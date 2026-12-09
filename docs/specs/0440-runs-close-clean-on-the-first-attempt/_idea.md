---
spec: 0440-runs-close-clean-on-the-first-attempt
created: 2026-12-09
status: promoted
leverage: compounding
---

# Runs close Clean on the first attempt: a provable plan, a turn that hands back green, and every failure named to its owner

## Overview

**Problem.** Most Implement Runs do not reach Clean. From 02/12 to 09/12, 71 of 193 Runs did (37%). The three largest causes are declared Task Verification failing, the repository Verification failing at settlement, and a failing QA verdict. Together they account for 93 Runs and 52.5 hours. Spec 0439 measures where a Run's time goes and stops repeated loops. It does not change why a first attempt fails. This Idea is the third front named by the maintainer: the quality of the plan, of the Agent turn and of the QA gate.

**Who it is for.** The maintainer and the Supervisor sessions, who pay for every Unresolved Outcome with a Delivery Retry, an Agent cycle and machine time. Also every adopter repository whose Delivery Queue runs on the mini or the droplet.

**Why it is valuable.** A Run that settles Clean the first time needs no retry, no repair turn, no second QA gate and no hand reading of logs. The Runs that did not reach Clean took 72.3 hours in the week. The Clean ones took 38.0 hours.

**How ambitious V1 should be.** Attack the three dominant causes at the point where each defect is born, and give every failure a Cause Class that names its owner, so each lever can be measured on 0439's ledger. No change of executor and no outside tool.

## Problem

**The decision.** The maintainer decided on 09/12/2026 at 11:27 BRT (ai-memory `01a25b33-f190`, relayed by the Praetor):

> "o Roundfix fica; a 0438 e a 0439 seguem como estão. O Roundfix escreve a Ideia da 3ª frente — qualidade do plano (verificação declarada por Task, tamanho de Task, contradições, pré-verificação vácua) e do turno do agente (cumprir o make verify do repo antes de fechar, não rodar só o filtro, regressão em outro arquivo) e do QA (os 21 reprovados) — junto da 0439, com a meta medida: Runs Clean de primeira de 37% (02–09/12) para acima de 70% em 30 dias, medida no registro de tempo da 0439. Inclua a classificação das causas (hoje 60% unclassified) e o tratamento de Repeated Failure, que hoje é marcado e ignorado. Só a Ideia por PR, para o Praetor fechar; nada entra na fila antes. Sem troca de executor e sem prova de conceito com ferramenta externa."

**What failed, measured.** The Supervisor's read-only report covers 02/12 00:00 UTC to 09/12 14:21 UTC, on the mini and the droplet. It counts the first Task that settled failed in each Run that did not reach Clean.

| Cause | Runs | Hours | Where the defect is born |
| --- | --- | --- | --- |
| Declared Task Verification failed | 38 | 16.9 | Plan and Agent. Spec 0432 had one Task too large and one Task that contradicted the TechSpec. The Agent ran only a `-run` filter. |
| Repository Verification failed at settlement | 34 | 18.4 | Agent and repository. A sample of 36 logs: 11 lint, format, knip or architecture rules; 4 tests that know the migration list; 2 flaky; the rest real regressions in another file. |
| QA verdict fail | 21 | 17.2 | Plan and implementation. Spec 0429 failed QA in 7 Runs in a row. |
| QA partial not accepted (environment rows) | 8 | 4.4 | Roundfix QA acceptance rule. Spec 0436 takes it. |
| Plan refused: Vacuous Verification (7) or Spec Consistency Check (1) | 8 | 1.5 | Plan, written by Roundfix's authoring skills. |

The report also found these patterns:

- **Repeated Failure.** On the mini, 64 of 89 failed Runs belong to 25 series in which the same Task failed in two or more Runs in a row (30.9 h). The Daemon marked a Repeated Failure in 14 Runs and went on.
- **Unclassified causes.** `roundfix runs causes` leaves 130 of 215 items `unclassified` (60%). It put none in `environment` or `implementation-defect`.

**Measured for this Idea on the mini** (`sqlite3 -readonly ~/.roundfix/roundfix.db`, same window):

- **Task attempts.** 340 Task attempts settled. 184 passed with no Verification Feedback (54%). Of the 156 that failed their first Verification, the one repair rescued 56 (36%).
- **First Runs.** Of the 72 Specs whose first Run started in the window, 36 reached Clean on that first Run (50%). 10 had not reached Clean by the end of the window.
- **QA failures.** 16 Runs on the mini failed the QA verdict. The reports of 10 could still be read, from surviving worktrees and from repository history:

| What the QA report found | Reports | Where it should have been caught |
| --- | --- | --- |
| The repository Verification was already red when QA started, so the gate stopped before building its matrix (0091, 0095) | 2 | At the last Task's settlement, or by a check of the integrated tree before QA |
| The gap was already written in a Task's `## Result`, and the Task still settled completed (0086 hash and answer-key mismatch, 0047 knip export, 0095 NFC-e dates) | 3 | At that Task's settlement |
| The plan was wrong: a requirement contradicted data the repository keeps (0024), and an Unreachable Acceptance declaration went stale (0095) | 2 | At authoring |
| A green test proved less than the requirement (0033, a redirected request still loads), or one Task removed what another needed (0091 Annex XIII) | 2 | The test the Task declared, and a cross-file regression check |
| The user guide was left in contradiction with the delivered behaviour (0136) | 1 | A Task requirement to update the guide |

**Why the turn hands back red.** The Agent is told not to run the repository Verification:

- `implement-task` step 3 of the Daemon-assigned handoff forbids running "the repository's selected Verification, its incremental Verification, or the full test suite" (`.claude/skills/implement-task/SKILL.md:176-180`).
- The Task prompt says the same (`internal/agent/spec_prompt.go:38-51`). ADR-0257 records why: in October, agents ran the full suite 74 times, and the Daemon's gate then failed only 6 times in 125.
- So the Daemon finds a red repository Verification only after the turn. That failure spends the one repair that ADR-0038 allows.
- The repair prompt gives the diagnostic's path and the failure line, not its content. It forbids rerunning the declared Verification (`internal/agent/agent.go:472-556`).
- Spec 0437 (ADR-0470) now asks the Agent to run each touched test unit whole. It still keeps the repository Verification out of the turn.

**Why a plan reaches a Run broken.** Several checks are missing at authoring:

- **Vacuous Verification.** `roundfix spec check --run-verification` proves only that each declared command fails before the work (`internal/cli/spec_check.go:428-538`). It never shows that the failure is for the reason the Task names.
- **Probe fidelity.** The authoring probe and the Daemon can disagree at the same commit (Backlog Entry `docs/backlog/2026-12-01-the-authoring-probe-still-calls-honest-a-command-the-daemon-refuses-as-vacuous.md`).
- **Task size.** Nothing checks it. `write-tasks` states it as prose: "More than ~7 subtasks or files means split it."
- **Contradictions.** The only contradiction check, `SC-REQUIREMENT-CONTRADICTORY`, compares MUST and MUST NOT clauses about one subject. Nothing compares a Task with its TechSpec, which is how Spec 0432 stopped with `Decision needed` on 09/12.

**Why causes stay unclassified.** The Cause Class table is in `internal/runcause/signatures.json`.

- Its `implementation-defect` signature reads only Go output (`--- FAIL:`, `[build failed]`, `undefined:`). Its lint signature names only Go linters.
- The adopter repositories with the most Runs are TypeScript (vitest, bun, knip, eslint) and Python (pytest, ruff). Their failures match nothing and land in `unclassified`.
- No class says who owns the fix: the plan, the Agent, the repository, Roundfix or the environment.

**Repeated Failure today.** `classifyRepeatedFailure` (`internal/daemon/task_engine.go:1991-2027`) finds the same normalised signature (ADR-0136) in an earlier Run of the Spec. It then only adds a line to the repair prompt and to the event. No outcome, park or retry reads it. A second Run therefore starts its first attempt with the same plan and the same prompt as the Run that failed.

### Market Data

Roundfix is internal tooling with no market question: the judge rated `market_question` no (0.08). No web research was run, and no Secondbrain digest was sent. The evidence is the operational record above.

## Core Features

| #   | Feature | Priority | Description |
| --- | ------- | -------- | ----------- |
| F1  | Every failure names its owner | Critical | `runs causes` classifies TypeScript and Python failures (test runners, linters, dead-export and architecture checks, migration-list tests, timeouts) and maps each Cause Class to an owner: plan, Agent, repository, Roundfix or environment. Target: fewer than 15% unclassified. 0439's report reads the owner per Run. |
| F2  | The turn hands back green | Critical | Before handing back, the Agent runs what the repository Verification would reject in its slice: the repository's convention checks (lint, format, dead exports, architecture) and every touched test unit whole (Spec 0437). The full suite stays with the Daemon. Bounded by ADR-0257; see Rule challenges. |
| F3  | A Result that admits a gap does not settle completed | High | A Task whose `## Result` records an acceptance criterion as unmet, deferred or blocked returns as Verification Feedback, or stops with `Decision needed`. The gap is no longer first found by QA (3 of the 10 QA reports). |
| F4  | A repeat repair changes something | High | When a failure carries a Repeated Failure, the repair turn and the first attempt of the next Run receive the earlier attempt's diagnostic excerpt, what that repair changed, and the Cause Class with its owner. They must state what they do differently. When the owner is the plan or the environment, the failure goes to 0439's park and is not repaired again. |
| F5  | The plan arrives provable | High | `spec check` adds three checks. Each Task's declared command must fail on the unchanged tree for the reason the Task names: the missing symbol, file or test, not a broken command. A Task above a size bound (files, requirements, acceptance criteria) is flagged. A Task that contradicts its TechSpec or PRD on a named subject is flagged. The authoring probe must agree with the Daemon's pre-work probe (adopts the 2026-12-01 Backlog Entry). |
| F6  | The integrated tree is checked before QA | Medium | When the last implementation Task settles, the repository Verification of the whole Spec tree runs before the QA session starts. A red result returns to the Task that broke it, not to QA. This answers the 2 of 10 QA reports where QA found the tree already red. |
| F7  | Authoring writes what QA checks | Medium | `write-tasks` requires a guide-update requirement when the PRD changes user-visible behaviour, and requires every Unreachable Acceptance declaration to name the condition that clears it. These are the 0136 and 0095 cases. |

## Integration with Existing Features

| Integration point | How |
| --- | --- |
| Spec 0439 F1/F2 (time ledger, delivery report) | The ledger and report measure this Idea's KPI. F1 here adds the owner column the report reads. |
| Spec 0439 F3 (stop at the 2nd identical failure) | 0439 decides **whether** a Run stops and the item parks. This Idea decides **what** the repair and the next attempt do differently, and **which owner** the park names (F1, F4). |
| Spec 0437 (whole test units, ADR-0470) | F2 builds on it and does not restate it. |
| Spec 0436 (QA verdict covers what a Run can reach) | Owns the QA partial and environment rows (8 Runs). Excluded here. |
| Spec 0438 (review notes, hand park, idle turn, QA decision lines) | Untouched. F3's `Decision needed` reaches `deliver status` through 0438's decision lines. |
| ADR-0136, ADR-0214 | F1 extends the deterministic signature table. No model judges a cause. |
| ADR-0038 (one repair) | Kept. F4 changes the content of the one repair, not how many repairs there are. |
| ADR-0148, ADR-0406 (one prober) | F5 extends the same prober. It does not add a second one. |

### Sources that share this context

These are candidates to adopt at the PRD. None was moved at this stage.

- `docs/backlog/2026-12-01-the-authoring-probe-still-calls-honest-a-command-the-daemon-refuses-as-vacuous.md`: the same prober and the same Vacuous Verification cause. It belongs with F5.
- `docs/backlog/2026-12-07-spec-check-refuses-an-interface-path-an-ancestor-task-creates.md`: a `spec check` accuracy problem in the plan Spec. Its context should be confirmed at the PRD.

## KPIs

| KPI | Target | How to measure |
| --- | ------ | -------------- |
| Run Clean rate: Clean Implement Runs over all Implement Runs, both machines | > 70% within 30 days of the last 0440 Spec's delivery (baseline 37%, 02–09/12) | 0439's delivery report, 14-day rolling window. It is the same row as 0439's first KPI, and this Idea answers for moving it. |
| First-Run Clean per Spec | > 80% (baseline 50% on the mini; droplet not measured) | 0439 report: first Implement Run per repository and Spec slug |
| Task attempts that pass with no Verification Feedback | > 75% (baseline 54% on the mini) | `daemon.task` events per Run and Task |
| `runs causes` items `unclassified` | < 15% (baseline 60%) | `roundfix runs causes --format json` per repository |
| Runs failed by the repository Verification at settlement | ≤ 10 per week across all repositories (baseline 34) | Owner column of F1 in 0439's report |
| QA fails whose gap was already in a Task Result or in a red tree at QA start | 0 (baseline 5 of the 10 readable reports) | QA reports' findings, sampled weekly until F1 classifies QA findings |

## Feature Assessment

| Criteria        | Question                                            | Score |
| --------------- | --------------------------------------------------- | ----- |
| Impact          | How much more valuable does this make the product?  | Must do. The three causes hold 93 of the 122 Runs that did not reach Clean. |
| Reach           | What % of users would this affect?                  | Must do. Every repository and every Run, on both machines. |
| Frequency       | How often would users encounter this value?         | Must do. Every Task attempt. |
| Differentiation | Does this set us apart or just match competitors?   | Strong. The plan is proven before the Run, and the gates are what set Roundfix apart. Today they are also its main source of Unresolved Runs. |
| Defensibility   | Is this easy to copy or does it compound over time? | Strong. Every classified failure points at the next lever, and every authoring check runs on every future Spec. |
| Feasibility     | Can we actually build this?                         | Strong for F1, F3, F4 and F6, which extend existing tables and one prompt. Maybe for F5's "fails for the named reason" and contradiction checks, which must stay deterministic. F2 depends on a Rule Challenge. |

Leverage: **compounding**. F1 makes every later lever measurable by owner, and F5 and F7 act on every Spec authored after them.

## Trade-off Insights

- **Recommended approach.** Classify first, then fix where the defect is born, in three Specs:
  - **Spec A: failures name their owner.** F1 and F4, the classification and the repeat repair. It is small and measurable at once, and it gives 0439's report its owner column.
  - **Spec B: the turn hands back green.** F2, F3 and F6. It attacks the largest share: 34 repository-Verification Runs and part of the 38 Task-Verification Runs.
  - **Spec C: the plan arrives provable.** F5 and F7. It covers the authoring skills and `spec check`.
- **Key trade-offs.**
  - F2 trades Agent minutes for fewer settlement failures. ADR-0257 measured the opposite in October, with the Go repository, where the Daemon's gate failed 6 times in 125. Now the adopters' gate fails in 34 of 193 Runs. Limiting F2 to convention checks and touched units, never the full suite, keeps most of ADR-0257's saving.
  - F3 can turn an honest "done with a caveat" into a stop. The bound: only an acceptance criterion the Result itself marks unmet.
  - F5's "fails for the named reason" can raise false flags on generic test commands. It starts as a finding, not a refusal, until measured.
  - F6 adds one repository Verification per Spec. 0439's F6 may skip a duplicate run on an identical tree, so the two must agree on the same-tree rule.
- **Risks identified.**
  - The 70% target mixes in causes this Idea does not own: owner death, manual stops and QA environment rows (0436, 0439). If those stay, 70% needs the three owned causes to fall by about two thirds.
  - The droplet ran only Roundfix's own Specs at 7% Clean. Its causes may differ from the mini's, and its records are not on this Mac.
  - Classifying in TypeScript and Python adds pattern upkeep per adopter toolchain.
  - The QA sample is 10 of 16 reports from one machine. The other 6 worktrees were reclaimed.
- **Dissenting view.** "Fix the plan first. The Agent fails because the plan is ambiguous or too large, and adding checks to the turn treats a symptom." The 0432 history supports this: one Task too large and one contradiction produced 7 or more Unresolved Runs. The measured split does not: 34 Runs failed on repository conventions and regressions in other files, with plans that were fine, and 3 QA fails came from Results that admitted the gap. This dissent supports the alternative order C → B → A. It stays as input to the PRD's risks.
- **Stretch goal (V2+).** Before a Run starts, `spec check` estimates the plan's chance of a first-Run Clean from the classified history of the same repository and Cause Classes, and names the Task most likely to fail.

## Opportunity Scan

**The original.** "Raise first-attempt Clean through plan, turn and QA quality, with cause classification and Repeated Failure handling."

- Its ceiling is high: the owned causes are 76% of the Runs that did not reach Clean.
- Its risk is breadth: it is seven levers over three components.

**Alternative 1, more ambitious: a pre-flight Run.**

- What: before the real Run, a dry Agent pass runs each Task's plan against the tree, without committing, and returns plan defects.
- Why powerful: it catches plan defects that static checks cannot.
- Scale: massive. It doubles Agent cost per Spec.
- Score: Impact Strong, Reach Must do, Frequency Must do, Differentiation Strong, Defensibility Strong, Feasibility Maybe.

**Alternative 2, simpler: classification and the repeat repair only (Spec A).**

- What: F1 and F4 alone.
- Why powerful: it ships in days, gives each failure an owner, and makes the next lever choose itself from data.
- Scale: small.
- Score: Impact Maybe, Reach Must do, Frequency Strong, Differentiation Maybe, Defensibility Strong, Feasibility Must do.
- On its own it moves the KPI little.

**Alternative 3, adjacent: fix the adopters' gates.**

- What: route the measured repository causes to each adopter: the 4 migration-list tests, the 2 flaky tests, and the slow serial suite.
- Why powerful: it removes failures that no turn or plan can avoid.
- Scale: small per repository.
- Score: Impact Strong, Reach Maybe, Frequency Strong, Differentiation Pass, Defensibility Pass, Feasibility Must do.
- It belongs to those repositories, through the Praetor (Open Question 7).

### Recommendation

**Proceed with: the original in three Specs, ordered A → B → C**, with Alternative 3 routed out.

**Rationale.**

- Classification is cheapest, and every other lever needs it to prove its effect.
- The turn levers attack the largest measured share.
- The plan levers act on every future Spec, but need careful deterministic checks.
- Alternative 1 stays the V2 path if C's static checks leave plan defects uncaught.

**Chosen direction:** waiting for the Praetor's close (Open Question 1).

## Out of Scope (V1)

- **Changing the executor or runtime, or a proof of concept with an outside tool.** The maintainer excluded both on 09/12.
- **What 0439 owns:** the time ledger and report, the stop and park at the second identical failure, ownerless queues, orphan sessions, reuse of proven work and the Run-loop refactor. This Idea reads the ledger and feeds the park's owner. It builds none of them.
- **What 0436, 0437 and 0438 own:** QA partial and environment rows, the whole-test-unit rule, review notes, hand park, the idle turn and QA decision lines.
- **Adopter repositories' own gates.** Flaky tests, migration-list tests and serial suites belong to those repositories. Roundfix only classifies them as owner `repository`.
- **A model judging failure causes.** ADR-0214 keeps classification deterministic.
- **More than one repair turn inside a Run.** ADR-0038 stays. F4 changes only what the repair receives.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: unsure (0.69)
- unverified_assumption: no (0.19)
- market_question: no (0.08)
- verdict: undecided
- stage: ran
- shape: changed — waiting for the Praetor's close. The Idea proposes turning "plan, turn and QA quality plus classification and Repeated Failure" into three ordered Specs: owner classification with the repeat repair, the turn that hands back green, and the provable plan. Adopter gate defects are routed to their own repositories.

## Rule challenges

- rule: ADR-0257, `docs/adr/0257-inside-a-run-the-daemon-is-the-only-full-gate-and-the-baseline-states-each-rule-once.md`, and step 3 of the Daemon-assigned handoff in `.claude/skills/implement-task/SKILL.md` (a Baseline-owned skill)
- imposes: inside a Run, the Task Agent runs only focused checks on the packages it touches, and never the repository's selected Verification, its incremental Verification or the full suite. The Daemon is the only full gate.
- prevents:
  - an Agent that runs the repository's lint, format, dead-export and architecture checks before handing back (11 of 36 sampled settlement failures);
  - catching a regression in another file before the one repair is spent;
  - the maintainer's "cumprir o make verify do repo antes de fechar".
- reading: the rule exists because in October the Go repository's agents ran the full suite 74 times and caught almost nothing the Daemon's gate missed. The fact it did not have: the adopters' gate now fails in 34 of 193 Runs (18.4 h), mostly on conventions and other-file regressions. The rule looks right about the full suite and out of date about cheap convention checks.
- options:
  - change (Recommended): the Agent runs a repository-declared pre-handback check (convention checks plus touched units, never the full suite) before handing back. Consequence: some Agent minutes per Task; ADR-0257 is amended; the Baseline skill changes through its owner.
  - keep: F2 is dropped. The Daemon instead runs the convention subset mid-turn as Verification Feedback, which needs an ADR-0038 reading.
  - retire: the Agent runs the full repository Verification before handing back. Consequence: ADR-0257's measured cost returns.
- asked: 2026-12-09, idea
- answer: change, 2026-12-09 ~14:25 BRT (DECISÃO DE MARCIO, ai-memory `01a25bc1-a418`, answering `01a25bbd-0f85`): "Gostei da opção de checagem curta antes, se for possível, e focar primeiro na performance do Roundfix".
- effect: F2 is a requirement of Spec B. Spec B amends ADR-0257 and the `implement-task` skill: before handing back, the Agent runs a repository-declared short check (convention checks plus the touched test units, never the full suite).

## Decisions

- 2026-12-09: the Idea stage runs by the maintainer's decision (ai-memory `01a25b33-f190`, 09/12/2026 11:27 BRT, quoted in Problem), which asked for this Idea. The judge still ran on the request, and its verdict, undecided, is recorded above.
- 2026-12-09: the Supervisor's brief states that no person is present and that the Praetor closes the Idea through a Pull Request. So every question the skill would ask is placed in Open Questions, with options and a recommendation, and none is decided by the author. `write-idea` and `spec-routing.md` otherwise say an absent user leaves the feature as a waiting Backlog Entry. The brief and the maintainer's decision were followed, and the Praetor's close stands in for the draft approval.
- 2026-12-09: the companion boundary with 0439 is set by the brief. 0439 owns the time ledger, the stop and park at the second identical failure, ownerless queues, orphan sessions, reuse of proven work and the refactor. 0440 owns what a repeat repair does differently and the Cause Class with its owner.
- 2026-12-09: this project's ai-memory inbox held no pending message when the stage began.

- 2026-12-09: the maintainer answered the Rule Challenge on ADR-0257 with change (ai-memory `01a25bc1-a418`), which also answers Open Question 2. The same decision lets the adopter projects stop at one point of the queue to update Roundfix and the Baseline when the performance Specs bring a large gain, replacing the 12:51 freeze.

## Open Questions

Each question below is an Idea-stage question and waits for the Praetor, who asks the maintainer. Questions 1, 2 and 7 are reserved: the Idea stage, a Rule Challenge, and sending findings to another project. A default applies only once that answer is given.

1. **Direction and order.** (Reserved: the Idea stage.)
   - (a) Three Specs, A (owner classification, repeat repair) → B (turn hands back green, Result gaps, integrated tree before QA) → C (provable plan, authoring requirements), each at most 4 Tasks plus QA, starting after 0439's ledger Spec. **Recommended**: the cheapest lever first, and it measures the rest.
   - (b) The same three Specs ordered C → B → A, plan first, as in the dissent.
   - (c) One Spec with F1–F4 only, and plan checks later.
2. **Does the decision of 09/12 already decide F2?** (Reserved: Rule Challenge on ADR-0257.)
   - (a) No: put the Rule Challenge above to the maintainer, with change recommended. **Recommended**: "cumprir o make verify" can be met either by the Agent or by the Daemon mid-turn, and ADR-0257 holds measured contrary evidence.
   - (b) Yes: read the decision as change, and amend ADR-0257 in Spec B.
3. **The metric's exact definition.**
   - (a) Run Clean rate over all Implement Runs, both machines (the maintainer's 37%), with first-Run Clean per Spec and first-attempt Task pass reported beside it. **Recommended**: it is the number the maintainer set, it is 0439's first KPI, and every retry that fails counts against it.
   - (b) First-Run Clean per Spec (50% on the mini), the literal "de primeira".
   - (c) Exclude Runs stopped by hand and owner deaths from the denominator, since 0439 owns those causes.
4. **What happens to a Result that admits a gap (F3)?**
   - (a) It returns as Verification Feedback, using the one repair. When the repair still leaves the gap, the Task settles failed with `Decision needed`. **Recommended**.
   - (b) It stops with `Decision needed` at once, with no repair.
   - (c) It only warns in `deliver status`.
5. **How strict are the new plan checks (F5) at first?**
   - (a) As `spec check` findings that `--strict` refuses, so a Run cannot start on them, with a size bound set from measured Tasks that failed. **Recommended**.
   - (b) Warnings only for 30 days, then strict.
6. **Where the Cause Class owner lives (F1).**
   - (a) In the signature table: each class names one owner (plan, Agent, repository, Roundfix, environment), read by `runs causes` and by 0439's park. The `roundfix/runs-causes/v1` output gains a field and stays compatible. **Recommended**.
   - (b) A separate owner map in 0439's report only.
7. **The adopters' gate defects (migration-list tests, flaky tests).** (Reserved: it sends findings to other projects.)
   - (a) The Praetor relays the measured logs to indexus and the others, and Roundfix classifies them as owner `repository`. **Recommended**.
   - (b) Leave them as they are and measure.
8. **Grouping of open sources.**
   - (a) Spec C adopts the 2026-12-01 probe-fidelity Backlog Entry, and the PRD checks the 2026-12-07 interface-path entry. **Recommended**: same prober, same cause.
   - (b) Keep them separate.
