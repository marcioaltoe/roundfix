---
spec: 0444-an-amended-plan-resumes-delivery
status: active
created: 2026-12-09
surfaces: [cli, docs]
type: feat
---

# A Delivery Retry resumes delivery after the plan was amended

A Supervisor who amends a Spec's plan during delivery, because a Run showed the plan was wrong, pays for the amendment three times. A Delivery Retry refuses whole when one settled Task's Binding Text moved, and the ways out are five Git steps by hand or a new queue. The amendment goes to the default branch through a pull request and its checks first, and from there it does not reach the Item Branch, so the next Run fails on the defect already fixed. The per-item retry limit counts every retry, also the ones whose Runs settled new Tasks, and only a new queue raises it. On one machine, 69 of the 201 Implement Runs of 14 days started after an amendment of their Spec's plan, so this is the normal way a delivery recovers. After this Spec the Supervisor commits the amendment on the Item Branch and runs `roundfix deliver retry <slug>`: the retry checks the amended plan before the Run, carries the Tasks settled before the first one the amendment refuses, and runs the rest again. A plan fix that is already on the default branch reaches the Item Branch at the retry. A retry that follows progress is not counted, and `roundfix deliver limits --max-retries <n>` changes the limit of a queue in delivery.

## Sources

The Spec adopts two Backlog Entries, indexed in its `references/_index.md`:

- the entry of 2026-12-03, a Delivery Retry that cannot drop a stopped Run's Tasks whose plan was revised, which the Praetor's message `01a25bcf-53b0` assigned to this Spec;
- the entry of 2026-12-01, a Delivery Retry that keeps the Item Branch behind the fix on the default branch.

Three open Backlog Entries about the Delivery Queue stay apart: the entry of 2026-12-09 about parking an item by hand, which Spec 0438 adopts, and the entries of 2026-11-26 and 2026-12-07 about an item of a cancelled Spec and an item delivered outside the queue, which concern taking an item off a queue and not the retry after an amendment.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; a Fresh Retry, a Plan Sync and a Plan Amendment are facts of one queue item, keyed by that item and by the commits Git already names, and the retry limit is a value of the queue. Source: `docs/agents/domain.md`, `docs/agents/spec-routing.md`.
- Authentication and HTTP: not applicable — the work reads and writes the local queue store, the local Run Database and local Git worktrees, and refreshes the default branch with the Git access a Base Update already uses; no endpoint, credential or policy is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0485, ADR-0486 and ADR-0487 are this Spec's decisions. ADR-0485 amends ADR-0170 and ADR-0284 for the Delivery Retry, by the maintainer's answer to the Rule Challenge below. ADR-0170: "Each Run's set is carried whole or refused whole." ADR-0486 amends ADR-0367 in part. ADR-0367: "Delivery Revalidation, before an item's first Run and on a retry of an item". Every proof of Task Carry-Forward stays, and the Reconcile Command, the Implement Command's Preflight and the carry a Queue Owner makes for a held item keep the whole-set refusal. The Plan Sync merges and never rebases, as ADR-0192 and ADR-0435 decided for the merges a delivery already makes. ADR-0192: "refreshed default branch into the item branch, never rebases it". It is no Correction Sign, and a Plan Amendment commit is one until a Correction covers it, as ADR-0422 decided; ADR-0417 leaves the requirement of a declared Correction to each repository's setting. The retries already uncounted stay uncounted: ADR-0245 for `runtime-infrastructure`, ADR-0370 for `disk-full`, ADR-0237 for a merge made outside the queue, and ADR-0472 for the `held` Park Class. ADR-0245: "retry from that park is not counted against the queue's retry limit." The queue deadline and the Queue Token Ceiling stay fixed at the start of the queue, as ADR-0199 decided. ADR-0199: "The token ceiling is a Delivery Queue Limit with the deadline's boundary:". ADR-0398 and ADR-0450 keep the way back of a parked item and the live Queue Owner a Delivery Retry ends with. ADR-0450: "A Delivery Retry ends with a live Queue Owner". An accepted ADR changed in part keeps its status and gains the header and the notice the lifecycle of `docs/agents/docs-layout.md` gives. ADR-0423 and ADR-0424 stand unchanged beside ADR-0417: an undeclared Plan Amendment commit meets the merge step of a repository that requires a Defect Class, and the retry names the command group that declares it. Listed only because each cites a decision above or the Idea cites it, and not applicable to this Spec, for the reason the TechSpec's ADR Alternatives gives: ADR-0233, ADR-0250, ADR-0256, ADR-0274, ADR-0279, ADR-0327, ADR-0334, ADR-0335, ADR-0345, ADR-0346, ADR-0365, ADR-0394, ADR-0395, ADR-0420, ADR-0426 and ADR-0452. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed and not yet authorized: the Roundfix skill's `deliver` reference and its `SKILL.md` pair, which are plugin declarations, and the two Baseline-owned guides that state the amendment route, with the Setup Manifest and the Baseline module sources, profile and golden guides they are generated from, which are Governed Paths. The Spec-contained record is `proposed` and authorizes nothing until the Supervisor records the maintainer's grant, which the Open Question returns as reserved, so no tooling Task is decomposed before that. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0444-an-amended-plan-resumes-delivery/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/deliver.md`, `docs/agents/spec-routing.md`, `docs/agents/autonomous-work.md`, `docs/agents/setup-context.json`, `internal/baseline/assets/modules/spec-workflow.json`, `internal/baseline/assets/modules/autonomous-work.json`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`. The list bounds Governed Paths only, as the TechSpec measured them with `speccheck.GovernedPath` on 2026-12-09.

## Goals

- A Supervisor who amended the plan of a Spec in delivery returns the item with one command, without a pull request on the default branch first, a new queue or Git steps by hand.
- After an amendment, the Tasks settled before the first one it refuses are not executed again.
- A Run that a Delivery Retry starts reads a plan that was checked before the Run and that is not older than the one the default branch holds for the item's Spec.
- A retry that follows a Run that made progress does not consume the item's retry allowance, and a retry that follows a Run without progress still does.
- A Supervisor changes the retry limit of a queue in delivery without stopping it.

## User Stories

1. As a Supervisor, I want to commit a Plan Amendment on the Item Branch and retry, so that the delivery does not wait for a pull request on the default branch and its checks.
2. As a Supervisor, I want a Delivery Retry to carry the Tasks settled before the Task I amended and to run that Task and the later ones again, so that an amendment costs only the work it touches.
3. As a Supervisor, I want the retry to check the amended plan before the Run and to tell me what it carried and what runs again, so that a wrong amendment costs a refusal and not a Run.
4. As a Supervisor, I want `roundfix deliver retry <slug> --fresh`, so that I can restart a Spec's Tasks on purpose when the proofs would carry work I know is wrong.
5. As a Supervisor, I want a Delivery Retry to bring a plan fix that is already on the default branch onto the Item Branch, and `roundfix deliver status` to show that it is missing, so that the new Run does not fail on the defect already fixed.
6. As the maintainer, I want each Plan Amendment to appear in the delivery pull request and to be named until a Correction of Defect Class `plan` covers it, so that I review the plan change and its cause is counted.
7. As a Supervisor, I want a retry after a Run that settled new Tasks not to be counted, and to change the retry limit of a queue in delivery, so that a delivery that advances is not stopped by its limit.
8. As the maintainer, I want a retry after a Run that settled nothing new to keep counting, so that a delivery that loops still stops and waits for a person.

## Core Features

1. On a Delivery Retry, Task Carry-Forward takes the settled Tasks of each Run in the order they settled and carries each one, under every proof the act already demands, until the first Task a proof refuses. That Task and every Task of the Run settled after it are not carried and run again. The retry is not refused for it and goes on.
2. A Delivery Retry that carried names, for each Run, the Tasks it carried, the first refused Task with the reason a refusal gives today, including the moved inputs and the amending commits, and the Tasks that run again.
3. A refusal that concerns a whole Run or the act itself, and not one Task's proof, still refuses the retry as today. When it concerns a Run, the refusal gains a next action that names `roundfix deliver retry <slug> --fresh` and says that the Tasks settled only in the Runs it leaves out run again.
4. `roundfix deliver retry <slug> --fresh` performs a **Fresh Retry**: a Delivery Retry that performs no Task Carry-Forward. It returns the parked item as any Delivery Retry does, and the new Run executes every Task that is not completed on the Item Branch. It removes no Run, no Run Worktree and no branch, and a Task already completed on the Item Branch stays completed.
5. A Fresh Retry lasts. Every Run of the item's Spec that had ended when the Fresh Retry was made stays out of the Task Carry-Forward of every later Delivery Retry of the item; a later retry carries only from Runs that started after it. The Fresh Retry names each Run it left out.
6. A **Plan Amendment** is a change of the plan of a Spec whose delivery has started: its PRD, TechSpec, Task Graph or a Task file. It is committed on the Item Branch, in the item's worktree, and a Delivery Retry accepts it there. The default branch keeps the plan it has until the delivery pull request merges, and that pull request carries the amendment.
7. When the plan on the Item Branch changed since the item's last Run ended, by a Plan Amendment or by a Plan Sync, a Delivery Retry that returns the item to an Implement Run runs Delivery Revalidation before the Run, although the item has already run. A failed revalidation refuses the retry with the codes it found, as it refuses the retry of an item that has not run, and its next action is to amend the plan on the Item Branch and retry. Task Carry-Forward then reads the amended plan, and feature 1 applies.
8. A Delivery Retry names each Plan Amendment commit it accepted. For a commit that no standing Correction covers it says so and names `roundfix corrections declare` with the Defect Class `plan`. It declares nothing itself and does not refuse for a missing Correction; a repository that requires declared Corrections by its own setting keeps that requirement where it has it.
9. Before Delivery Revalidation and Task Carry-Forward, a Delivery Retry that returns an item with an Item Branch to an Implement Run refreshes the default branch. When the default branch holds commits that change a file of the item's Spec folder and that the Item Branch does not contain, the retry merges the default branch into the Item Branch: a **Plan Sync**. It merges and never rebases, it resolves by itself only what a Base Update resolves by itself, and it is neither a Correction nor a Correction Sign. A default branch that moved only outside the Spec folder is not merged, and the retry of an item that returns to a later stage is unchanged.
10. A Plan Sync that conflicts in a path it cannot resolve by itself refuses the retry, names the conflicting paths and gives the next action a conflict of a delivery pull request already gives: merge the default branch into the Item Branch in the item's worktree, resolve the paths, commit and retry.
11. A refused Delivery Retry keeps no Plan Sync: the Item Branch is at the commit it had before the retry, the item is parked as it was, and no retry is counted. A Delivery Retry that made a Plan Sync and went on names it, with the default-branch commit it merged.
12. `roundfix deliver status` shows, for each parked item whose Item Branch lacks commits to its Spec folder that the default branch holds, a line that says the Item Branch is behind the Spec's plan on the default branch, naming that branch, and that `roundfix deliver retry <slug>` brings it. The status view reads the default branch as the repository last fetched it and fetches nothing.
13. A Delivery Retry is not counted against the per-item retry limit when a Run of the item ended since the item's previous Delivery Retry, or since the item first started when it has none, and that Run settled at least one Task that no earlier Run of the item had settled. Every other retry is counted as today. The retries already uncounted stay uncounted: from a `runtime-infrastructure` park, from a `disk-full` park, of a merge made outside the queue, and from the `held` Park Class of Spec 0438.
14. Every accepted Delivery Retry says whether it was counted, with the item's retry count and the queue's limit. An uncounted retry names its reason; for progress, the Run and the number of Tasks it newly settled.
15. `roundfix deliver limits --max-retries <n>` sets the per-item retry limit of the repository's Delivery Queue, whether a Queue Owner runs or not. It changes no item stage, no retry count and no other limit, prints the limit it replaced and the new one, and exits `0`. From then on `roundfix deliver status` shows the new limit, and the retry of an item whose count is below it is accepted.
16. `roundfix deliver limits` refuses, with exit `2` and no write: a repository without a Delivery Queue, a call without `--max-retries`, and a value below `1`. The refusal of a Delivery Retry at the retry limit keeps its reason and gains a next action that names `roundfix deliver limits --max-retries <n>`.
17. ADR-0170 and ADR-0284 carry ADR-0485 in `amended_by`, and ADR-0367 carries ADR-0486, each with a dated notice that says what the amending ADR changed.
18. The routing guide states the amendment route as a rule: a Plan Amendment is committed on the Item Branch, declared as a Correction of Defect Class `plan` and returned with a Delivery Retry, which checks it, and the default branch's plan is left as it is until the delivery pull request merges. The autonomous-work guide's sentence on carrying before amending says the same route for a parked queue item. Both change through the Baseline that owns them, and adopter repositories receive them with a Baseline update.
19. The Roundfix skill's `deliver` reference and the user guide's `deliver` page say all of the above, the Skill Coverage Map and the Behavior Surface record gain the `deliver limits` command, and the glossary holds the terms the Glossary section declares.

## User Experience

**An amendment on the Item Branch.** A Run parks its item because the plan was wrong. The Supervisor edits the plan in the item's worktree, commits, declares the Correction with the Defect Class `plan`, and runs `roundfix deliver retry <slug>`. The retry runs Delivery Revalidation on the amended plan. It then prints, for the Run it carries from, the Tasks it carried, the first Task it refused with the moved inputs and the amending commits, and the Tasks that run again. It names the amendment commits, and says of any that no Correction covers that it is uncovered and how to declare it. The item returns, and the Queue Owner starts a Run at the first Task that is not completed on the Item Branch. The amendment reaches the default branch with the delivery pull request, where its diff is read.

**A deliberate restart.** When the Supervisor knows that carried work would be wrong although its Binding Text did not move, or a refusal concerns a whole Run, `roundfix deliver retry <slug> --fresh` carries nothing. It names the Runs it left out and returns the item. When the new Run stops later with settled Tasks, a plain retry carries them and does not look at the Runs the Fresh Retry left out.

**A plan fix on the default branch.** `roundfix deliver status` shows the parked item with a line that its Item Branch is behind the Spec's plan on the default branch. The Supervisor runs `roundfix deliver retry <slug>`. The retry names the Plan Sync and the commit it merged, runs Delivery Revalidation, carries and returns the item. The status line is gone.

**The retry limit.** Each accepted retry ends with one line that says whether it was counted and shows the count and the limit. A retry at the limit is refused and names `roundfix deliver limits --max-retries <n>`. The Supervisor runs it with a higher number, sees the old and the new limit, and retries. The Queue Owner is not stopped at any point.

Error states: every refusal of a Delivery Retry keeps the form it has today, with the reason, the item's stage and blocker and the statement that nothing changed, and that statement stays true after a Plan Sync was tried. A failed Delivery Revalidation names its codes and leaves the amendment commits where the Supervisor made them. A Plan Sync conflict names the paths. `roundfix deliver limits` refuses in the Preflight form the `deliver` commands use, with exit `2`.

## Non-Goals / Out of Scope

- The prefix rule outside the Delivery Retry. The Reconcile Command's `--carry-forward`, the Implement Command's Preflight and the carry of Spec 0441 keep the whole-set refusal.
- A carry that follows the Task Graph's edges, and leaving one named Run out of the carry.
- Running again a Task already completed on the Item Branch. Task Carry-Forward records such a Task and judges nothing about it, so reopening it stays part of the amendment. This includes the Tasks a carry of Spec 0441 put on the Item Branch.
- Forbidding or refusing a plan change made on the default branch during delivery. The Plan Sync brings it.
- A command that amends, checks and retries in one step, and a retry that declares a Correction or refuses for a missing one.
- Holding or stopping an item, the carry after a stop or after the death of a Queue Owner, and the Task a held item resumes at, which Spec 0441 owns; `roundfix deliver park`, which Spec 0438 owns.
- A Plan Sync outside a Delivery Retry: at `roundfix deliver start`, at `roundfix deliver resume` or while an item runs.
- Changing the queue deadline or the Queue Token Ceiling of a queue in delivery, removing a retry limit, and resetting an item's retry count.
- Stopping a Run that fails the same way on an unchanged plan and measuring time per cause, which Spec 0439 owns; plan, Agent and QA quality, which Spec 0440 owns.
- Carrying across a moved `## Context` path, guide or skill file; these still refuse the Task as today.
- A machine-readable form of `roundfix deliver status`, the review or the checks of the delivery pull request, an update of the adopter repositories, and a release.

## Success Metrics

1. Success Metric: through the built binary, for a parked item whose ended Run settled three Tasks in order and whose second Task's Binding Text was then amended on the Item Branch, `roundfix deliver retry <slug>` exits `0`, carries the first Task with the provenance of Task Carry-Forward, names the second Task as refused with the moved input and the amending commit, names the second and third as running again, and the new Run starts an Agent turn for the second and the third Task and none for the first. The same retry at the Delivery Base, recorded first as a characterization, is refused with the whole-set reason.
2. Success Metric: in metric 1, Delivery Revalidation ran on the amended plan before the Run; the retry names the amendment commit and says that no Correction covers it, and after `roundfix corrections declare` with the Defect Class `plan` for that commit a later retry no longer says so. With an amendment that fails the strict Spec Consistency Check, the retry is refused with the failing codes, the amendment commit is still on the Item Branch, and the item's stage, blocker and retry count are unchanged.
3. Success Metric: `roundfix deliver retry <slug> --fresh` on an item whose ended Run settled Tasks that every proof accepts exits `0`, names the Run it left out, carries no Task, and the new Run starts an Agent turn for the first Task that is not completed on the Item Branch. When that Run ends Stopped with one settled Task and the item parks, `roundfix deliver retry <slug>` without the flag carries that Task and nothing from the Run that was left out. At the Delivery Base the flag is refused as unknown.
4. Success Metric: for a parked item that has run, after the default branch gains a commit that changes a file of the item's Spec folder, `roundfix deliver status` shows the line that the Item Branch is behind the Spec's plan; `roundfix deliver retry <slug>` names the Plan Sync, the Item Branch then contains the default-branch commit through a merge commit, Delivery Revalidation ran before the Run, the status line is gone and status reports no Correction Sign for the merge. With a default-branch commit that changes only files outside the Spec folder, the retry merges nothing and status shows no such line.
5. Success Metric: when the plan a Plan Sync brings fails the strict Spec Consistency Check, the retry is refused with the failing codes; when the merge conflicts in a path that is not a declared derived path, the retry is refused with that path. In both cases the Item Branch is at the commit it had before the retry, the item's worktree holds no merge in progress, the item's stage, blocker and retry count are unchanged, and the refusal says that nothing changed.
6. Success Metric: in a queue started with `--max-retries 1`, the retry of an item whose last Run settled one Task for the first time leaves the retry count at `0` and says that it was not counted and why; the retry after a following Run that settled no new Task raises the count to `1` and says so; the next retry is refused at the limit and names `roundfix deliver limits --max-retries <n>`.
7. Success Metric: `roundfix deliver limits --max-retries 3`, once with a proven running Queue Owner and once with none, exits `0` and prints the old and the new limit, `roundfix deliver status` shows `3` as the retries per item, the same owner process is still running, and the retry refused in metric 6 is then accepted. `roundfix deliver limits` without the flag, with `--max-retries 0`, and in a repository without a Delivery Queue each exit `2` and write nothing. At the Delivery Base `roundfix deliver limits` is refused as an unknown command.
8. Success Metric: a retry from a `runtime-infrastructure` park and a retry from a `held` park are uncounted as at the Delivery Base; `roundfix reconcile <run-id> --carry-forward` on a Run with one refused Task refuses the whole set as at the Delivery Base; and the retry of an item with no amended plan, an unchanged default branch and every settled Task accepted carries what it carried at the Delivery Base.
9. Success Metric: the routing guide and the autonomous-work guide of this repository and of a repository the Baseline is applied to state the amendment route of feature 18, and the Baseline reports both guides current.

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
- answer: change — "Até a 1ª recusada (Recomendado)", 2026-12-09
- effect: Core Features 1 and 2 state the change for the Delivery Retry; ADR-0485 amends ADR-0170 and ADR-0284, feature 17 requires their headers and notices, and the Task that delivers the carry of the settled prefix writes them. `--fresh` stays as the deliberate restart.

## Glossary

- adds: **Fresh Retry**
- adds: **Plan Sync**
- adds: **Plan Amendment**
- changes: **Task Carry-Forward**
- changes: **Delivery Retry**
- changes: **Delivery Revalidation**
- changes: **Delivery Queue Limit**
- changes: **Delivery Queue**

## Decisions

Autonomous route: no person present; decisions taken from the Supervisor's brief of 2026-12-09 for Spec 0444 and its correction of the same day, this Spec's approved Idea, the Praetor's closures `01a25bbe-0c88` and `01a25bcf-53b0` of that Idea, the plan of Spec 0438 on its plan branch, the PRD of Spec 0441 on its branch and the code read at the head of this plan's branch.

The maintainer's recorded answers that bound this plan:

- 2026-12-09: What does Roundfix work on meanwhile? — DECISÃO DE MARCIO, ai-memory `01a25bb4`, about 13:30 BRT: "Enquanto isso, roundfix foca em performance. E os projetos vão precisar melhorar suite de testes para não termos absurdos."
- 2026-12-09: In what order do the Specs run, and which plans are written now? — DECISÃO DE MARCIO, ai-memory `01a25bbc-3498`, about 14:02 BRT: 0437 and 0432 continue; then 0438 → 0439 A → 0440 B → 0441 → 0444 → 0439 B → the rest of 0440 → 0436 → 0442/0443 → 0433 → 0434. "Escreva os planos da 0439 A, 0440 B, 0441 e 0444 enquanto a 0438 roda, sem parar a fila."
- 2026-12-09: When do the adopter repositories receive Roundfix and the Baseline? — DECISÃO DE MARCIO, ai-memory `01a25bcf-22bf`, about 14:43 BRT, as the brief relays it: one adopter update stop after 0438 → 0439 A → 0440 B → 0441 → 0444, with release v0.157.0, target about 12 to 13/12. It replaces the freeze of ai-memory `01a25b80`.
- 2026-12-09: Rule Challenge on ADR-0170 and ADR-0284: keep the whole-set refusal, carry up to the first refused Task, or retire it? — DECISÃO DE MARCIO, ai-memory `01a25bd9-fda4`, as the Supervisor relays it: "Até a 1ª recusada (Recomendado)". The retry carries the settled Tasks in sequence up to the first one the check refuses, and from there on everything runs again; `--fresh` stays as the deliberate restart.
- 2026-12-09: May a plan amendment made during delivery ride on the Item Branch instead of a pull request on the default branch first? — DECISÃO DE MARCIO, ai-memory `01a25bd9-fda4`, as the Supervisor relays it: "Sim, como padrão (Recomendado)". The amendment is committed on the Item Branch by default, revalidated by the Spec Consistency Check and recorded as a `plan` Correction; the maintainer reviews it in the delivery pull request, where the plan diff is visible; the rule goes into the routing guide and the Roundfix skill's `deliver` reference. The Praetor still closes an amendment before the retry, from the diff on the branch.

The Praetor's closures, inside the decision `01a25bbc-3498`. Ai-memory `01a25bbe-0c88`, about 14:20 BRT on 2026-12-09: "Ideias FECHADAS na direção recomendada … 0439 em três Specs começando pelo registro; 0441 completa; 0444 numa só Spec; as perguntas não reservadas seguem a opção recomendada de cada Ideia. Comece hoje pelos planos da 0439 A e da 0441, com as reservadas como requisito condicional ou fora da primeira entrega." Ai-memory `01a25bcf-53b0`, about 14:47 BRT, as the brief relays it: Spec 0444 owns the Backlog Entry of 2026-12-03.

The decisions taken from those sources:

1. Direction: one Spec with the Idea's four features, by the closure and the maintainer's two answers. Nothing of the Idea is left conditional.
2. The Idea's question 1, option (a), by the closure `01a25bcf-53b0`: this Spec adopts the Backlog Entry of 2026-12-03, and Spec 0441 adopts nothing. The Idea's F2 adopts the entry of 2026-12-01.
3. The prefix is taken in each Run, and the amended rule is the Delivery Retry's. ADR-0170 already carries Run by Run, and a Run's Tasks are built only on the Tasks that same Run settled before them or on Tasks already completed on the Item Branch. ADR-0170: "Each Run's set is carried whole or refused whole." The maintainer's answer and the Idea's F1 name the retry, so the Reconcile Command, the Implement Command's Preflight and the carry of Spec 0441 keep the whole-set refusal. A refusal that concerns a whole Run or the act, and not a Task's proof, has no prefix to keep and refuses as today. See ADR-0485. The Supervisor may ask for the same rule in the Reconcile Command before the Task Graph is written.
4. The Fresh Retry leaves out every ended Run and lasts. The Backlog Entry of 2026-12-03 offered a flag that carries nothing or a record that leaves one named Run out; with the prefix rule, what is left for the flag is the deliberate restart, and without the lasting effect the next plain retry would carry the work the Supervisor set aside.
5. A Plan Amendment that no Correction covers does not refuse the retry. A Correction is declared by whoever corrects and is never inferred, the amendment commit is already a Correction Sign that the status view shows, and ADR-0417 leaves the requirement to each repository's setting. CONTEXT.md: "declared by the person or session that corrects it with a Defect Class". See ADR-0486.
6. The Plan Sync stays, although the Item Branch is now the first route: the case of 2026-12-01 was a fix that had already landed on the default branch, and nothing forbids a plan change there. The Idea's question 5, option (a), by the closure: the retry merges by itself when the default branch changed the item's Spec folder, and a conflict refuses. The Idea wrote that the item "parks with the conflicting paths"; the item is already parked when a retry runs, so the retry is refused and the item stays parked as it was. CONTEXT.md: "or fails and parks the item again as it was".
7. A refused retry keeps no Plan Sync, because every refusal of a Delivery Retry states today that Roundfix changed nothing. A Plan Amendment is the Supervisor's own commit and stays.
8. The Idea's question 4, option (a), by the closure: progress is a Task settled that no earlier Run of the item settled. The progress of a Run is credited to one retry, the first after that Run ended, so that the retries of an item parked after its Run, at the review or the checks, count as today. A Task settled again after an amendment or a Fresh Retry is not progress, which keeps a loop of amendments counted. See ADR-0487.
9. The changes of the glossary definitions of the Delivery Queue, the Delivery Queue Limit and Delivery Revalidation are no Rule Challenge, because the request asks for them. The Idea records the request as a limit that "cannot be raised without a new queue" and a retry that "does not bring that fix onto the Item Branch", and the definitions describe that behavior. CONTEXT.md: "A queue's fixed optional deadline, per-item retry allowance or Queue Token Ceiling." CONTEXT.md: "The check of a queued Spec against the refreshed default branch immediately before its first Run." The change of the Task Carry-Forward definition follows the maintainer's answer to the Rule Challenge.
10. `roundfix deliver limits` sets the limit and does not only raise it, because a lower value harms nothing: an item at or above it is refused at its next retry, as at any limit. The deadline and the Queue Token Ceiling stay out, because ADR-0199 answers a reached ceiling only with a new queue and the request names the retry limit alone.
11. The status view fetches nothing. It reads local records today, and the retry is what refreshes the default branch, so a status line may lag a merge that was not fetched and the retry does not.
12. The autonomous-work guide changes with the routing guide, although the maintainer's answer names only the routing guide and the skill: its sentence tells a Supervisor to carry before amending a parked item's Spec, which the new route reverses, and two guides must not state opposite routes. Both guides are owned by the Baseline, which this repository owns, so the rule changes in the Baseline and adopters receive it at the update stop of decision `01a25bcf-22bf`.
13. Boundary with Spec 0441, as the Supervisor relays the maintainer's decision `01a25bd7-bac0` for it: that Spec keeps the settled Tasks of an item after a stop, a hold or the death of its Queue Owner, with the plan unchanged, and carries them onto the Item Branch under the whole-set refusal. This Spec carries after a Plan Amendment, up to the first refused Task. A carry of Spec 0441 that is refused changes nothing and leaves the Run to the Delivery Retry, where this Spec's rule applies. The Plan Sync and the counting apply to the retry of a held item as to any other, and the `held` retry stays uncounted.
14. The Spec requires Spec 0438 and Spec 0441: the Task Graph manifest names both under `requires`, and the TechSpec Build Order states it. Spec 0438 delivers the `held` Park Class this Spec lists among the uncounted retries, and Spec 0441 changes the same retry, status view, skill reference and glossary entries. The queue order of decision `01a25bbc-3498` places this Spec after both. The Supervisor may drop the requirement of Spec 0441 before the Task Graph is written.
15. Size: four implementation Tasks and the QA gate as a reference. One delivers the carry of the settled prefix and the Fresh Retry, with the notices on ADR-0170 and ADR-0284; one the Plan Amendment on the Item Branch, the Plan Sync, the Delivery Revalidation before the Run and the status line, with the notice on ADR-0367; one the retry counting and `roundfix deliver limits`; one the rule in the two guides through the Baseline. Each writes the skill text, the user guide and the glossary entries of its part.
16. No release operation is asked of this Spec's delivery. The release v0.157.0 of decision `01a25bcf-22bf` follows the five Specs and is the Supervisor's to make.
17. The Idea's measures after release, retries refused whole after an amendment, settled Tasks redone, hand steps to bring a fix onto the Item Branch, plan pull requests on the default branch during delivery and queues started to escape the limit, are read from Supervisor reports and are not acceptance criteria of this Spec.
18. The ai-memory inbox of this project was listed at the start of this phase and held no message.

See ADR-0485, ADR-0486 and ADR-0487.

## Open Questions

One Reserved Question waits for the maintainer. It gates the tooling Tasks and the delivery itself, and no requirement depends on which option is taken.

1. The authorization of this Spec's delivery and of its Governed Paths. Reserved: an authorization.
   - (a) Recommended: the maintainer grants `implement`, `commit`, `push`, `pull_request` and `merge` and the eleven bounded files of the Tooling authority row, under the queue decision `01a25bbc-3498`, as Spec 0438 was granted.
   - (b) The grant leaves the two guides out; the amendment route is then stated only in the skill reference and the user guide, feature 18 waits for a following Spec, and the guides go on stating the old route.
   - (c) The grant leaves the skill text out too; the Spec then cannot meet the rule that a command's reference changes with the command, and waits.
   - Default until answered: the record stays `proposed` and nothing is delivered.
