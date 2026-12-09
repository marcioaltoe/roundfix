---
type: fix
status: open
created: 2026-12-07
spec: null
reason: null
---

# The Delivery Queue cannot drop an item delivered outside it

## Symptom

In the Indexus, Spec 0089 was delivered outside the Delivery Queue: merged (`e085671`, PR #402), archived under `docs/history/specs/` and released in v0.17.0. `roundfix deliver status` still shows the item as `running`, with no owner, a `Decision needed` line from task_02 and the hint `run roundfix deliver resume`. A resume would run a merged Spec again in a worktree that no longer exists and open a conflicting Pull Request. `roundfix deliver` offers `plan`, `start`, `status`, `resume`, `retry` and `stop`, and none of them removes an item. The coordinator's rounds report the item as making no progress.

Source: the Praetor's message `01a25352-6d7b-7233-b58d-d601d3640311` (2026-12-07), no urgency, after Specs 0429–0434.

## Expected

One of two, chosen when the Spec is planned:

- (a) the queue recognizes that an item's Spec is archived (`docs/history/specs/<slug>.md`, or the archive record under an external Spec Root, on the delivery target) and settles the item as done with that reason; or
- (b) a command removes an item already delivered from the queue and records the reason.

A resume never starts a Run for a Spec whose archive record is on the delivery target.

## Addendum 2026-12-08

The Praetor asked again (`01a2582f-6525-7e20-a212-9571022234c2`, 2026-12-08, no urgency, after Specs 0431–0435). The item's worktree now points at a repository that no longer exists. Option (a) may run in `roundfix gc`, and (b) may be `roundfix deliver forget <slug>`. Either way, `roundfix deliver status` stops printing the `Decision needed` line of an item with no owner whose Spec is archived, because the line wakes the coordinator's rounds for nothing.
