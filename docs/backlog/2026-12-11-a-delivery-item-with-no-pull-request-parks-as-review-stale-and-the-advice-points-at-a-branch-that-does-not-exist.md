---
type: fix
status: open
created: 2026-12-11
spec: null
reason: null
---

# A delivery item with no pull request parks as review-stale, and the advice points at a branch that does not exist

## Symptom

Reported from Indexus on the mini with Roundfix 0.157.0: the Delivery Queue item `0106-a-redacao-vigente-comeca-onde-a-anterior-termina` parked three times as `review-stale`, telling the operator to bring "the commits of the PR branch". The item had no recorded Pull Request and no remote branch. The pre-PR review had finished: round 2 had no findings (head `c0b0ac41`), and round 3 closed at the ceiling (`ceiling-closed`) on the head of that moment (`e59e2012`), which already held main (`fbcc4066`). Merging main and retrying parked it again. The maintainer allowed a push and a Pull Request outside the queue, for that item only.

## Cause, as read

Read on the checkout of 2026-12-11, not on 0.157.0, and not reproduced:

- `ceiling-closed` is accepted as a current review (`internal/cli/deliver_workflow.go:1282`), so the verdict is not the likely cause.
- `review-stale` is also raised by the archive step (`internal/delivery/engine.go:1511`), which fails on a dirty worktree, an inexact archive diff or a moved HEAD (`internal/cli/deliver_workflow.go:1319`, `:1355`, `:1383`). With no Pull Request this is the plausible source. Why the first archive failed is not known.
- The advice of the park assumes a Pull Request (`internal/delivery/park_class.go:116`).

## Expected

- The park names the step that failed and its cause, and advises nothing about a Pull Request that does not exist.
- The archive failure behind it is diagnosed from the item's worktree and fixed.

## Related

A Spec merged outside the queue is handled: prerequisites are read from the archives on the fetched default branch, parked dependents are queued again, and `deliver retry` marks such an item `merged` (`internal/delivery/engine.go:595`, `:2167`).

Source: the Praetor, 2026-12-11 13:33 BRT (ai-memory message `01a265f3-afba-7450-9593-5edb42b9be93`).
