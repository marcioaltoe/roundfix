---
status: accepted
created_at: 2026-12-01T23:36:08Z
updated_at: 2026-12-01T23:36:08Z
deprecated_at: null
superseded_by: null
knowledge: true
---

# deliver start refuses a Spec the strict Spec check refuses

Legatus reported on 2026-12-01 that its Spec 0001 entered the Delivery Queue
and parked at settlement with `SC-TRANSCRIPT-UNGATED`: its TechSpec declared a
Surface Transcript that its pending Task of type `qa` named in no Requirement.
`deliver plan` and Delivery Revalidation already ran the strict Spec check,
but `deliver start` did not.

After checking delivery authorization and before checking machine readiness,
`deliver start` runs the same strict check for every named Spec whose
`requires` names no other Spec of the same command. Findings refuse start
with exit `2`, naming each refusing Spec with its sorted finding codes and
pointing to `roundfix spec check <slug> --strict` for the first refusing Spec.
The refusal creates no Delivery Queue, Run, worktree or branch.

A Spec requiring an earlier Spec of the same command keeps Delivery
Revalidation against its own starting main. We rejected checking every named
Spec at start: an earlier Spec can supply files that the dependent Spec needs
to pass its check. Settlement Checks and the corpus contract remain unchanged
([ADR-0182](0182-a-task-settles-on-the-facts-its-gate-will-check.md),
[ADR-0265](0265-a-spec-proves-what-it-claims-and-every-active-spec-is-held-to-it.md)).
