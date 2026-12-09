---
spec: 0441-a-paused-item-loses-no-settled-task
status: active
created: 2026-12-09
surfaces: [cli, docs]
type: feat
---

# A stopped or held Delivery Queue item loses no settled Task

A Supervisor who needs a Delivery Queue to step aside loses work today. `roundfix deliver stop` ends the Queue Owner's process tree, the interrupted Run is reclaimed as Failed, and a Failed Run's settled Tasks are not carried forward, so the next Run executes them again: on 2026-12-09 this cost one Spec about 40 minutes, and a later stop would have cost about 1h30. A machine restart or a dead owner costs the same. The one stop that waits for the Tasks in flight, the Stop Command's Stop Request, is misread by the queue: the Run exits `0` as Stopped, the Queue Owner reads that exit as a Clean Run and moves the item to `reviewing` without the Run's work. And no command holds one running item while the queue goes on. After this Spec a stop, a kill or a dead owner costs at most the Tasks in flight: `roundfix deliver stop` keeps every settled Task on the Item Branch, and the next owner start resumes at the first Task that is not settled. A Supervisor also holds one running item with `roundfix deliver park` while the queue keeps running; the item parks when its Tasks in flight settle, with every settled Task on the Item Branch.

## Sources

The Spec adopts no source. Two open Backlog Entries share part of this context and stay apart:

- `docs/backlog/2026-12-03-deliver-retry-cannot-drop-a-stopped-runs-tasks-whose-plan-was-revised.md`: a Delivery Retry that leaves a Run out of the carry after the plan was revised. Spec 0444, the amended plan, owns it; see Decisions.
- `docs/backlog/2026-12-01-deliver-retry-after-a-spec-consistency-park-keeps-the-item-branch-behind-the-fix-on-main.md`: it concerns the base of the Item Branch, not settled Tasks.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; a Hold Request is keyed by the queue item it holds, and the blockers are fixed strings. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work reads and writes the local queue store, the local Run Database and local Git worktrees; no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0476 and ADR-0477 are this Spec's decisions. ADR-0476 amends ADR-0472, which the Spec this one requires decided. ADR-0477 amends ADR-0450 after the maintainer answered the Rule Challenge recorded below with change: inside a Delivery Queue, Task Carry-Forward accepts an Interrupted Run. The design keeps ADR-0373 for an owner whose identity cannot be read. ADR-0373: "A proven owner identity mismatch means the owner is gone for every liveness reader". It keeps the proofs and the whole-set refusal of Task Carry-Forward from ADR-0170 and ADR-0284. It keeps ADR-0384 for a Task that waits for a Verification Capacity when a Stop Request arrives. ADR-0384: "leaves the Task resumable, as a wait for the Run's own capacity does". It keeps ADR-0022, by which a Stop Request travels through the Run Database, and ADR-0395, ADR-0398 and the rest of ADR-0450 for the Queue Owner's record, the way back of a parked item and the live owner a Delivery Retry ends with. ADR-0450: "A Delivery Retry ends with a live Queue Owner". ADR-0056, ADR-0279, ADR-0346, ADR-0385, ADR-0406 and ADR-0452 are listed only to record why they do not apply: each cites a listed ADR for a matter this Spec leaves as it is, namely the Verification capacities and where Verifications run, the status report of an owner proven gone, and the skills a Run Agent loads. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation authorized: the Roundfix skill's `deliver` reference and its `SKILL.md` pair, which are plugin declarations. The Spec-contained record is `approved`, granted on 2026-12-09 by the Praetor's `01a25bec-6fed` within the maintainer's decisions of that day, as Decisions records it. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0441-a-paused-item-loses-no-settled-task/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/deliver.md`. The list bounds Governed Paths only; the TechSpec measured it.

## Goals

- A stop of the queue, a kill or a dead Queue Owner costs at most the Tasks in flight: every Task the interrupted Run settled is kept.
- A Supervisor holds one running Delivery Queue item without stopping the queue, and the hold costs at most the Tasks in flight.
- A Run of a queue item that ends Stopped never reaches the pre-PR review as if it were complete.
- When a stop or a hold takes effect, every settled Task of the Run is on the Item Branch and no longer depends on the Run Worktree.
- The next Run of a stopped or held item executes only the Tasks that are not settled, and the Supervisor sees beforehand at which Task it resumes.

## User Stories

1. As a Supervisor, I want to hold one running item while the Queue Owner keeps running, so that urgent work on the same machine goes first without a stop of the whole queue.
2. As a Supervisor, I want a held item to keep every Task that settled, so that making way costs minutes and not the hours the Run already spent.
3. As a Supervisor, I want a Run that I stopped with a Stop Request to park its item instead of going to review, so that a partial Spec never reaches the pre-PR review.
4. As a Supervisor, I want `roundfix deliver status` to show a hold that is pending and the Task a stopped or held item resumes at, so that I know when the machine is free and what the next Run will run.
5. As the maintainer, I want the settled work of a stopped or held item to survive the loss of its Run Worktree, so that a cleanup or a disk fault does not send the Spec back to its first Task.
6. As a Supervisor, I want `roundfix deliver stop` to keep every Task that settled, so that stopping a queue at once to free the machine costs only the Task in progress.
7. As the maintainer, I want the settled Tasks of a Run whose owner died or was killed to be kept, so that a restart of the machine does not send every running Spec back to its first Task.

## Core Features

1. A Delivery Queue item whose Run ends Stopped does not advance. The Queue Owner reads the Run's terminal outcome and not only its exit code, parks the item in the `held` Park Class and records no candidate for it. With a Hold Request the blocker is `held: <text>`; without one it is `held: stopped by a Stop Request`.
2. `roundfix deliver park <slug> --reason <text>` on an item at `running` whose Queue Owner is proven running records a **Hold Request** for the item and a Stop Request for its Run, writes no item stage, says that the hold takes effect when the Tasks in flight settle, and exits `0`. The owner keeps running.
3. The Queue Owner honours a Hold Request when the item's Run ends. A Run that ends Stopped, or that completed with no Task left, parks the item as `held: <text>`. A Run that ends with any other outcome parks the item as that outcome does today, and the Hold Request ends. After the park the owner goes on to the next item, as after any park.
4. A Hold Request outlives its owner. When the owner stops or dies before the Run ends, the next owner parks the item as `held: <text>` instead of resuming it.
5. `roundfix deliver status` shows a pending Hold Request on its item, with its reason and the statement that it waits for the Tasks in flight, until the hold takes effect or ends.
6. The park refuses, with exit `2` and no write: a second park of an item whose Hold Request is pending, naming that request; with a running owner, an item at any stage other than `running`, naming its stage and `roundfix deliver stop`; and a recorded owner that is alive with an unreadable identity, with the diagnostic and exit code Spec 0438 gives it. The park of an item of a stopped queue is the one Spec 0438 delivers, unchanged.
7. When an item parks `held`, the Queue Owner performs Task Carry-Forward from the item's Runs onto the Item Branch as part of taking the hold, under the proofs the act already demands, and each carried Task is stamped with the Run and the commit that established it. From then on the settled Tasks do not depend on the Run Worktree.
8. A carry that is refused at the hold changes nothing on the Item Branch and keeps the Run Worktree. The item still parks `held`, its blocker carries the reason of the refusal so `roundfix deliver status` shows it, and the Delivery Retry performs the carry as it does today.
9. `roundfix deliver status` names, for each held item and for each item at `running` of a queue whose owner is not running, the first Task that is not completed on the Item Branch, or says that no Task remains. `roundfix deliver retry <slug>` returns a held item without counting a retry, as Spec 0438 decided; the new Run starts no Agent turn for a Task completed on the Item Branch, and a held item with no Task left goes on to the pre-PR review.
10. `roundfix deliver stop` stays immediate, parks nothing and keeps the settled Tasks. After the owner's process tree has ended, and also when no owner was running, the command reclaims the Run of each item at `running` whose owner process is proven gone and performs Task Carry-Forward from it onto the Item Branch. The item stays at `running`. The line the command prints for it says that its settled Tasks are kept and names the Task at which the next owner start resumes; for an item whose Hold Request is pending it says that the next owner start holds the item. A carry refused at the stop changes nothing, and the line gives the reason.
11. Inside a Delivery Queue, Task Carry-Forward accepts an **Interrupted Run**, a Run reclaimed as Failed because its owner process was proven gone, under the proofs the act already demands: a Task is carried when it settled with a passing Verification verdict, has exactly one settlement commit on the Run Branch and its declared inputs did not move. The Task that was in flight is never carried, and the whole-set refusal stays. A Delivery Retry carries from such a Run, and so do the stop of feature 10 and the hold of feature 7.
12. The Queue Owner performs that carry before it starts a Run for an item, so `roundfix deliver resume`, `roundfix deliver start` and the owner a Delivery Retry starts continue an interrupted item at the first Task that is not completed on the Item Branch. A carry refused there parks the item `held` with the reason, and no Run starts.
13. ADR-0472 carries `amended_by: [ADR-0476]` and a dated notice that says what ADR-0476 changed, and ADR-0450 carries the same for ADR-0477. The tests Spec 0438 wrote for the refusal of a park while a proven owner runs and for the stop line move to the contract of features 2, 6 and 10 as declared breaks, and the two Surface Transcripts of Spec 0438 that show that refusal and the stop of one running item are restated by this Spec's TechSpec.
14. The Roundfix skill's `deliver` reference and the user guide's `deliver` page say all of the above, and say that a Task waiting for a Verification Capacity when the Stop Request arrives is not settled and runs again. The Task Carry-Forward definition in `CONTEXT.md` changes with the work that depends on it.

## User Experience

To free the machine at once, the Supervisor runs `roundfix deliver stop`. The command returns when the owner's process tree has ended and the settled Tasks are carried. It prints the stop line and one line for each item it interrupted; for an item at `running` the line says that its settled Tasks are kept and names the Task the next owner start resumes at. `roundfix deliver resume` then goes on from that Task. After a machine restart or a dead owner the Supervisor runs `roundfix deliver resume` and gets the same result, because the owner carries before it starts the Run.

To hold one item while the queue goes on, the Supervisor runs `roundfix deliver park <slug> --reason <text>` from the repository whose queue holds the item. With no owner running, the command parks the item at once, as Spec 0438 delivers it. With an owner running and the item at `running`, the command returns at once with exit `0` and three facts: the Hold Request was recorded, it takes effect when the Tasks in flight settle, and `roundfix deliver status` shows it meanwhile.

While the hold is pending, `roundfix deliver status` shows the item at `running` with a line that names the pending Hold Request and its reason. When the last Task in flight settles, the Run ends Stopped, the owner carries the settled Tasks onto the Item Branch and parks the item. Status then shows the item parked as `held: <text>`, its `held` Park Class line with `roundfix deliver retry <slug>` as the next action, and the Task it resumes at. The owner starts the next queued item without a restart.

Error states: a refused park prints the Preflight refusal Spec 0438 uses, with its reason and exit `2`, and changes nothing. A carry refused at the hold shows its reason on the held item's status and loses nothing. A carry refused at a stop is printed with its reason and tried again before the next Run; refused there, the item parks `held` with the reason. A Run that fails before it stops parks the item under the failure's own blocker, and the pending line disappears.

## Non-Goals / Out of Scope

- A `roundfix deliver stop` that waits for the Task boundary. The maintainer decided that a stop never waits by default; a flag that waits is not part of this delivery, and `roundfix deliver park` is the hold that waits.
- A `roundfix deliver stop` that parks the items it interrupts. ADR-0472 rejected it, and the answer to Open Question 5 keeps it out.
- Accepting an Interrupted Run in the Reconcile Command and the Implement Command's Preflight. Outside a Delivery Queue it is still refused.
- Carrying a Task that had not settled when its Run was interrupted, and carrying part of a refused set.
- Holding an item at `queued`, `reviewing` or any later stage while its owner runs; the answer to Open Question 4 keeps `queued` out.
- Withdrawing a pending Hold Request, and a park that waits for the hold to take effect before it returns.
- Holding in the middle of a Task. A Task in flight finishes and settles, or, when it waits for a Verification Capacity, stays unsettled and runs again.
- A Delivery Retry that carries nothing or leaves one Run out, and the carry of the Tasks settled before a refused one. Spec 0444 owns both.
- Queue priority and automatic pre-emption, a change of the Machine Verification Capacity or of ADR-0384, and the detection of dead owners and orphan sessions, which Spec 0439 owns.
- A machine-readable form of `roundfix deliver status`, a change to the Stop Command, the Reconcile Command or the Implement Command's Preflight, an update of the adopter repositories, and a release.

## Success Metrics

1. Success Metric: through the built binary, a queue item whose Run receives a Stop Request from the Stop Command while one Task is in flight ends with the Run Stopped and the item parked as `held: stopped by a Stop Request`; the item never shows `reviewing` and no candidate is recorded. The same sequence at the Delivery Base, recorded first as a characterization, moves the item to `reviewing`.
2. Success Metric: with a proven live Queue Owner and an item at `running`, `roundfix deliver park <slug> --reason <text>` exits `0`, the item's stage is still `running`, and `roundfix deliver status` shows the pending Hold Request with `<text>`; after the Task in flight settles, the Run is Stopped, status shows the item as `held: <text>` with `roundfix deliver retry <slug>` as its next action, and the same owner process starts the next queued item.
3. Success Metric: at the moment metric 2's item shows `held`, and before any Delivery Retry, the Item Branch holds every Task the Run settled as completed, each with the provenance of Task Carry-Forward naming the Stopped Run; removing the Run Worktree after that changes neither the Item Branch nor what the retry runs.
4. Success Metric: for metric 2's item, `roundfix deliver status` names the first Task not completed on the Item Branch; `roundfix deliver retry <slug>` returns the item with its retry count unchanged, and the new Run starts an Agent turn only for the Tasks that were not completed, in order from the named one.
5. Success Metric: a pending Hold Request whose Run completes its last Task parks the item as `held: <text>`, and its Delivery Retry moves it to the pre-PR review without a Task turn; a pending Hold Request whose owner is stopped before the Run ends is honoured by the next owner, which parks the item as `held: <text>` and starts no Run for it.
6. Success Metric: with a running owner, the park of an item at `queued` and a second park of an item whose Hold Request is pending each exit `2` and write nothing; the park of an item whose recorded owner is alive with an unreadable identity prints the diagnostic and exit code it printed at the Delivery Base.
7. Success Metric: when the carry at the hold is refused, by a changed item worktree or a failed proof, the item still parks `held`, the Item Branch is where it was, the Run Worktree exists, status shows the refusal's reason, and `roundfix deliver retry <slug>` after the cause is removed carries the settled Tasks.
8. Success Metric: through the built binary, `roundfix deliver stop` with one item at `running` whose Run has settled one Task and has another in flight ends the owner and prints the stop line and one line for the item, which says its settled Tasks are kept and names the second Task. The item is still at `running`, the Run is Failed, and the Item Branch holds the first Task as completed with the provenance of Task Carry-Forward naming that Run. The same sequence at the Delivery Base, recorded first as a characterization, leaves the Item Branch without that Task.
9. Success Metric: after metric 8, `roundfix deliver status` names the second Task for the item, and `roundfix deliver resume` starts an owner whose new Run starts an Agent turn only for the Tasks that were not completed, from the named one.
10. Success Metric: when the owner's process tree is killed without a stop command while a Run has one Task settled and another in flight, `roundfix deliver resume` starts an owner that reclaims the Run, carries the settled Task onto the Item Branch and starts the new Run at the next Task. With the item parked first by `roundfix deliver park`, `roundfix deliver retry <slug>` carries the same Task.
11. Success Metric: a carry refused before a Run, by a failed proof, parks the item `held` with the reason and starts no Run. `roundfix reconcile <run> --carry-forward` on an Interrupted Run refuses as it did at the Delivery Base.
12. Success Metric: `roundfix deliver stop` with a Hold Request pending on the item at `running` prints a line for it that says the next owner start holds the item, and the next owner parks it as `held: <text>` without starting a Run.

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
- answer: 2026-12-09, change — the maintainer, in ai-memory `01a25bd7-bac0-7782-a0d9-e32fc6942273`, as the Supervisor relays it: the retry carries the Tasks that settled verified in the Run of a dead owner, provided each one's commit is on the branch and the plan did not change; the rest run again; a stop and a dead owner keep the same set.
- effect: Core Features 10 to 12 and ADR-0477, which amends ADR-0450. A Task of this Spec changes the Task Carry-Forward definition in `CONTEXT.md` together with the carry it describes.

## Glossary

- adds: **Hold Request**
- adds: **Interrupted Run**
- changes: **Task Carry-Forward**
- changes: **Park Class**

## Decisions

Autonomous route: no person present; decisions taken from the Supervisor's brief of 2026-12-09 for Spec 0441, this Spec's approved Idea, the Praetor's closure `01a25bbe-0c88` of that Idea, the maintainer's answers of 2026-12-09 in ai-memory `01a25bd7-bac0` as the Supervisor relayed them, the plan of Spec 0438 on its plan branch, the Idea of Spec 0444 on its branch and the code read at `db163ee2`.

The maintainer's recorded answers that bound this plan:

- 2026-12-09: Should the hold of an item at a Task boundary, with its settled Tasks carried, be built? — the maintainer, relayed by the Praetor in ai-memory `01a25b7c-c16a`: "Quero que seja avaliado a implementação disso".
- 2026-12-09: Do the adopter repositories receive Roundfix or Baseline updates now? — DECISÃO DE MARCIO, ai-memory `01a25b80`, 12:51 BRT, as the brief relays it: no update in the adopter projects for now; a plan may change Roundfix and its Baseline-owned skills, and adopters receive it later.
- 2026-12-09: What does Roundfix work on meanwhile? — DECISÃO DE MARCIO, ai-memory `01a25bb4`, about 13:30 BRT: "Enquanto isso, roundfix foca em performance. E os projetos vão precisar melhorar suite de testes para não termos absurdos."
- 2026-12-09: In what order do the Specs run, and which plans are written now? — DECISÃO DE MARCIO, ai-memory `01a25bbc-3498`, about 14:02 BRT: 0437 and 0432 continue; then 0438 → 0439 A → 0440 B → 0441 → 0444 → 0439 B → the rest of 0440 → 0436 → 0442/0443 → 0433 → 0434. "Escreva os planos da 0439 A, 0440 B, 0441 e 0444 enquanto a 0438 roda, sem parar a fila."
- 2026-12-09: Does a plain `roundfix deliver stop` wait for the Task boundary? — DECISÃO DE MARCIO, ai-memory `01a25bd7-bac0-7782-a0d9-e32fc6942273`, as the Supervisor relays it: "O stop não deveria manter as tasks fechadas e só parar o trabalho até solicitar a retomada ?" The Praetor's reading, which the Supervisor gave as the scope: the stop interrupts at once and does not wait for the Task boundary, keeps the Tasks already settled and verified, and the item waits for a resume request, `roundfix deliver resume` or `roundfix deliver retry`, which continues from the first Task that is not settled; only the Task in progress is redone, and waiting for the boundary, if offered at all, is a flag and never the default.
- 2026-12-09: The Rule Challenge on the Task Carry-Forward definition, recorded above — DECISÃO DE MARCIO, the same message, as the Supervisor relays it: change, the first option. The settled, verified Tasks of a dead owner's Run are carried, provided each one's commit is on the branch and the plan did not change, and the rest run again; this is in the first delivery; a stop and a dead owner keep the same set.
- 2026-12-09: Open Question 3, the authorization of this Spec's delivery and of its Governed Paths — the Praetor, ai-memory `01a25bec-6fed`, answering the request `01a25be5-c70e` within the maintainer's decisions of 2026-12-09, as the Supervisor relays it: granted. The three Governed Paths `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md` and `.agents/skills/roundfix/references/deliver.md`; the three regenerations `make skills-sync`, the test with `-record-skill-versions` and the test with `-record-skill-coverage`; the operations `implement`, `commit`, `push`, `pull_request` and `merge`; no release. "Até o merge da 0441." The record is `_authorization.md`, approved with the grant date 2026-12-09.
- 2026-12-09: Open Question 4, does a Hold Request also hold an item at `queued` while the owner runs — the Praetor, ai-memory `01a25bcf-53b0`, as the Supervisor relays it: (b), no. "a retenção vale só para o item rodando; item queued espera a vez ou usa o park da 0438 com a fila parada".
- 2026-12-09: Open Question 5, does `roundfix deliver stop` park the items it interrupts — the Praetor, ai-memory `01a25bec-6fed`, closing it as the reading of the maintainer's answer `01a25bd7-bac0`, as the Supervisor relays it: (a), no. "O stop para na hora e guarda as Tasks fechadas e verificadas. O item não fica estacionado, e o `deliver resume` retoma a fila inteira, cada item a partir da primeira Task não fechada, refazendo só a Task que estava em curso. Isso cumpre a ADR-0472."

The Praetor's closure, ai-memory `01a25bbe-0c88`, about 14:20 BRT on 2026-12-09, inside the decision `01a25bbc-3498`: "Ideias FECHADAS na direção recomendada … 0439 em três Specs começando pelo registro; 0441 completa; 0444 numa só Spec; as perguntas não reservadas seguem a opção recomendada de cada Ideia. Comece hoje pelos planos da 0439 A e da 0441, com as reservadas como requisito condicional ou fora da primeira entrega."

The decisions taken from those sources:

1. Direction: the Idea's option (a), one Spec, by the closure. The delivery holds the Idea's F1 to F4, and, by the maintainer's two answers of 2026-12-09, the stop that keeps the settled Tasks and the Idea's F6, the carry from a Run whose owner is gone. The Idea's F5, a stop that waits for the Task boundary, is not built: the maintainer decided that a stop never waits by default.
2. The carry happens when the work stops and not only at the Delivery Retry: the Idea's question 4, option (a), by the closure, for the hold, and the maintainer's answer for the stop. The request asks for it, so widening the ways Task Carry-Forward is reached is no Rule Challenge: the Idea records the request as "Hold an item at a Task boundary, carry its settled Tasks to the Item Branch, and resume without redoing a Task". The definition gains the hold of a queue item, the stop of a queue and the start of a queue item's Run as ways the act is reached, and keeps its proofs. CONTEXT.md: "refuses the whole set rather than carrying part of it". Every carry still follows a command a person or a Supervisor ran: a park, a Stop Request, a stop, or the command that started the Queue Owner. CONTEXT.md: "it is never automatic".
3. The park with a running owner amends ADR-0472, as the Praetor's architecture review of Spec 0438 asked in ai-memory `01a25bbc-3498`, which this Spec's Idea records: ADR-0472 keeps that park "rejected for now", and Spec 0441 allows it at a Task boundary, restates the two Surface Transcripts of Spec 0438 that the change moves, and lifts the prohibition its third Task wrote for a running owner. The refusal of an owner alive with an unreadable identity stays. See ADR-0476. ADR-0472 is not on this plan's branch, because the plan of Spec 0438 had not merged when this PRD was written; feature 13 therefore requires its `amended_by` header and dated notice, to be written when both are on one branch.
4. The Stopped Run read as Clean is in scope, by the brief, and is fixed for every Stopped Run of a queue item, whoever sent the Stop Request. The code read confirms the defect: the queue maps the implement exit `0` to a Clean outcome without reading the Run's state, and a Stopped Run does not integrate. CONTEXT.md: "its local work preserved and any kept Run Worktree available to Task Carry-Forward".
5. The 2026-12-03 Backlog Entry is not adopted here. This Spec's Idea recommended adopting it and the Idea of Spec 0444, written after it, recommended that Spec 0444 own it and that this Spec drop the retry flags; the closure took the recommended option of each Idea, and a source has one owner. The Supervisor's brief of 2026-12-09 for the TechSpec accepts that reading.
6. A pending Hold Request whose Run completes, the Hold Request that outlives its owner, the refusal of a second park and the fixed blocker of a Stopped Run without a Hold Request follow from the command's contract, that the item parks until a Delivery Retry, and from the reason ADR-0472 gives for the hold, that an interrupted item must not surprise a Supervisor.
7. The term "pause" is not used: CONTEXT.md lists it under what the Stop Request definition avoids. The request before it takes effect is the Hold Request, and the state it reaches is the `held` Park Class of Spec 0438.
8. The Spec requires Spec 0438: the Task Graph manifest names `requires: [0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends]` and the TechSpec Build Order states it. The queue order of decision `01a25bbc-3498` places the Spec after 0440 B and before 0444. No release is asked.
9. Size: four implementation Tasks and the QA gate as a reference. One reads a Stopped Run as a hold and carries from an Interrupted Run at a hold, at a Delivery Retry and before a Run; one makes `roundfix deliver stop` keep the settled Tasks and names the resume Task in the status view; one keeps the Hold Request in the store and makes the Queue Owner honour it; one adds the Hold Request to the park, the status view and the stop line and closes the skill text, the user guide, the glossary and the notice on ADR-0472.
10. The Idea's measures after release, settled Tasks executed again after a hold and holds that needed a manual carry, both zero over 30 days, are read from Supervisor reports and are not acceptance criteria of this Spec.
11. The ai-memory inbox of this project was listed at the start of the PRD phase and held no message.
12. A stop parks nothing, and the item it interrupted stays at `running` in the stopped queue. The maintainer's words ask that the work stop until it is resumed, and the reading names `roundfix deliver resume` as a resume request: that command starts an owner, which resumes an item at `running` and skips a parked one. ADR-0472 also rejected a stop that parks every interrupted item, and no answer asks to change that. The reading's words "leaves the item parked" are therefore read as the queue standing still. The answer to Open Question 5 confirms this reading.
13. The Queue Owner carries before it starts a Run. For a dead owner no command runs at the moment of the death, so the first command that can keep the settled Tasks is the one that resumes the queue. The reading says that the resume request "continues from the first unsettled Task", and the maintainer's second answer says that a stop and a dead owner keep the same set. The alternative, to park the item so that only a Delivery Retry carries, would cost one retry for each item after every restart of a machine; ADR-0477 records it as rejected. The Supervisor may reverse this before the Task Graph is written.
14. An Interrupted Run is accepted only inside a Delivery Queue, as the QA-Only Failed Run is: the maintainer's answer names the retry, and the Reconcile Command and the Implement Command's Preflight keep their accepted outcomes.

## Open Questions

None remain. Each question below is answered, and its answer is a dated line of Decisions.

1. Does a plain `roundfix deliver stop` wait for the Task boundary? Answered on 2026-12-09: no. The stop is immediate and keeps the settled Tasks; see Decisions.
2. The Rule Challenge on the Task Carry-Forward definition. Answered on 2026-12-09: change; see Rule challenges.
3. The authorization of this Spec's delivery and of its Governed Paths. Answered on 2026-12-09: granted, the recommended option (a); see Decisions and `_authorization.md`.
4. Does a Hold Request also hold an item at `queued` while the owner runs? Answered on 2026-12-09: (b), no; with a running owner the park holds only an item at `running`, and Spec 0438's refusal stays for every other stage. See Decisions.
5. Does `roundfix deliver stop` park the items it interrupts? Answered on 2026-12-09: (a), no; the item stays at `running` with its settled Tasks carried, and `roundfix deliver resume` goes on at the first Task that is not settled. See Decisions.
