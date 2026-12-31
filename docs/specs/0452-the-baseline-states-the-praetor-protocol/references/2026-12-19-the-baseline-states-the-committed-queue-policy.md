---
type: feat
status: promoted
created: 2026-12-19
spec: 0452-the-baseline-states-the-praetor-protocol
reason: null
---

# The Baseline states the committed queue policy

## Opportunity

Praetor ADR 0005 defines a commitment point for each product queue. The current Vault instructions carry the common policy as a temporary test. Marcio's decision 427 places rules shared across projects in the Roundfix Baseline so adopters receive them through the Baseline update.

## Value

Adopters can apply the same starting, blocking and reporting rules from their repository instructions. They can supply their own board and legal-basis policy through Baseline answers.

## Shape

- Propose a separate Spec in the next Roundfix queue review, with 0452 as a prerequisite for changes to the coordination guide. Spec 0452 establishes the opt-in module and explicitly excludes changes to Delivery Queue policy. The new work also reaches the autonomous-work guide, beyond the current 0452 grant.
- State the commitment point, start order and machine turn. A Spec or Backlog Entry waits in Backlog until queue review selects it. A session with an empty queue stops and informs its Coordinator. Only a qualifying hotfix or a new review changes a committed queue.
- List prerequisites in the PRD. The board tracks them as subtasks, and the Spec enters To do after they complete. Record an accepted ADR conflict during authoring for one batched decision per ADR. In a committed Run the Spec governs, and the Run records the divergence for the next review.
- In the coordination guide, derive the proposed deadline from a sourced customer, legal or measured need. Mark Done when the Spec merges to the default branch. Report release and deploy separately. Use adopter answers for the board and any legal-basis requirement, following the 0452 approach.
- Reconcile the related Backlog Entry format (`docs/backlog/2026-12-19-backlog-entries-carry-context-decisions-and-legal-basis.md`) and [Rule Challenge](../../../backlog/2026-11-24-a-rule-or-adr-must-not-block-the-project-and-is-revised-in-the-spec-phases.md) items at queue review so the approved Specs cover each change once.
- Notify the Praetor when the Baseline update is available. The Praetor coordinates adopter updates and removal of the temporary global section.

## Decisions and evidence

- Marcio's decisions 406–423 and 427, recorded in the Praetor decision index for 2026-12. Praetor ADR 0005, `docs/adr/0005-committed-delivery-queue.md`, is on its default branch in `954ffbb`. The Vault trial is PR #10, commit `d08a08d`, as reported by the Praetor.
- Cross-project request `01a29060-14a2-77d3-a2dd-94c2e79d2398`, dated 2026-12-19.
- Proposal sent to the Praetor in ai-memory `01a2906e-41dd-78d0-bad1-db508deb1c05`.
- Roundfix Spec 0452 documents the approved scope in `_prd.md` and the protected paths in `_authorization.md`. Its eleven Tasks are pending at triage. The successor has no due date or queue position before the product review.

## Board event semantics

The Praetor reported the new board live at 19:35 BRT on 2026-12-19 in ai-memory `01a29073-55f0-78c2-9083-377f4be9c24e`. Praetor PR #194, commit `2382c96`, documents the behavior in `.agents/skills/praetor/references/quadro-specs.md`.

- Preserve the existing `SPEC PARA O QUADRO` format. `autorizada` and `nova` with phase `a fazer` leave a comment without moving a card to To do. The Coordinator's queue closure implements that transition.
- `iniciada` moves a card to Doing. A start outside To do alerts the Coordinator.
- Reconciliation moves a card to Done after the Spec merges to the default branch, when all its Task files there are complete or its Archive Record is present. `concluída` adds the summary. Release and deploy remain separate facts.

Carry the event effects into the 0452 coordination guide follow-up and the Spec Event Announcement steps of the Spec skills. The board's Roundfix historical-card exception remains adopter behavior.
