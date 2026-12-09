---
type: fix
status: promoted
created: 2026-12-01
spec: 0444-an-amended-plan-resumes-delivery
reason: null
---

# `deliver retry` after a Spec-consistency park keeps the item branch behind the fix on main

## Symptom

On 2026-12-01 at about 00:45 BRT, Legatus Spec 0001 parked with `Settlement check failed: spec consistency: SC-TRANSCRIPT-UNGATED`. Once that was fixed, `SC-COVERAGE-UNTASKED` would have come next. The session fixed the Spec documents with a PR on main (legatus `7f81fe2`) and ran `roundfix deliver retry`. The retry reused the item branch, still at `9d1e10d`, without bringing in main, so the new Run would have failed on the same check. The session had to run `deliver stop`, fast-forward the item branch to main by hand, and then `deliver resume`.

Both codes already exist in `roundfix spec check` (`internal/speccheck/citations.go`). Not measured: why they did not refuse the Spec before `deliver start`. Possible causes: the check was not run before queueing, it ran with an older binary, or the settlement check sees a state the pre-queue check does not.

## Expected

- After a park for Spec consistency, `deliver retry`, or an explicit mode of it, brings in the Spec fix that is already on main. Otherwise, `deliver status` says that the item branch is behind that fix and names the command that brings it in.

## Scope

The refusal of such a Spec before it enters the queue belongs to Spec `0422-spec-check-refuses-task-authoring-defects-before-the-queue` (the maintainer's decision `01a2338e-397d`, 2026-12-01). This entry keeps only the retry.

## Source

Praetor, cross-project message `01a22fba-6b24` of 2026-12-01 (~01:00 BRT), relaying the Legatus Spec 0001 delivery. Nature: reported.
