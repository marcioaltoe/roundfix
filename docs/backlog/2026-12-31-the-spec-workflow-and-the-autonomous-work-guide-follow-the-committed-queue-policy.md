---
type: feat
status: open
created: 2026-12-31
spec: null
reason: null
---

# The Spec workflow and the autonomous-work guide follow the committed queue policy

## Opportunity

Spec 0452 states the committed queue policy in the coordination guide of an adopter that turns the Coordination Protocol on. Four parts of the policy reach files outside its authorization, so the plan leaves them out. Until they change, the guide limits texts that still say something else.

## Value

The Baseline guides, the skills and the PRD template give a session the same instructions as the coordination guide.

## Shape

- **Conflict with an ADR.** The policy says that authoring lists the conflict and goes on, that the user decides once per ADR, and that in a committed Run the Spec governs and the Run records the divergence. ADR-0436 and the Spec workflow guide keep the rule binding until the user answers, and `implement-task` stops and reports. The related entry is [a rule or ADR must not block the project](2026-11-24-a-rule-or-adr-must-not-block-the-project-and-is-revised-in-the-spec-phases.md). The question is with the maintainer in ai-memory `01a2ca33-4cb6-7674-a375-e5b07d65587b`.
- **Autonomous work and follow-up.** The autonomous-work guide and the Roundfix skill's `--follow-up` text tell a session to plan from the backlog. With the protocol on, a session starts only from the Committed Queue, and one with an empty queue stops and tells its Coordinator.
- **Spec Event Announcement.** The steps in the Spec skills say that an announcement places no Spec in the queue, and that the merge into the default branch finishes a Spec there.
- **PRD template.** The template gives Queue Prerequisites and a required legal basis a place of their own. Until then, 0452 lists prerequisites among the open questions.

## Decisions and evidence

- Decision 781 of 2026-12-30, ai-memory `01a2c9f1-10dd-7124-b83f-9cedf18b5535`, limits 0452 to its current protected paths.
- The Praetor closed the amended plan on 2026-12-31 in ai-memory `01a2ca33-ff13-7249-8fdb-7e43019ddc56` and asked for this record before the merge.
- The scope left out is in the Non-Goals and Open Questions of `docs/specs/0452-the-baseline-states-the-praetor-protocol/_prd.md`.
- This entry authorizes no Spec or Run. The next Roundfix queue review sets its position. It needs a grant for the protected paths it touches.
