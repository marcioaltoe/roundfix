---
type: fix
status: promoted
created: 2026-12-03
spec: 0444-an-amended-plan-resumes-delivery
reason: null
---

# `deliver retry` cannot drop a stopped Run's Tasks after the plan was revised

## Symptom

On 2026-12-03, in the Quaestor's delivery of Spec `0027-leitor-da-efd-detecta-codificacao`, a Run settled `task_01` (commit `badeecb`) with a design that was then refused. The Supervisor revised `task_01.md` and `_techspec.md` on the item branch (`72874e8`), stopped the Run with `roundfix stop`, and resumed. The new Run failed its pre-work Verification on a plan defect, fixed in `bd8cf1a`, and the item parked `run-unresolved`. Then `roundfix deliver retry` refused:

```text
carry forward: carry-forward refused the whole set: Task task_01 declared input(s) moved: _prd.md, _techspec.md, task_01.md; amended by 72874e8, bd8cf1a
```

The retry collects every terminal Implement Run of the Spec on the item branch whose state is `stopped`, `unresolved` or `budget_exceeded` (`internal/cli/deliver_workflow.go`, `deliveryCarryForwardRuns`). Each settled Task whose inputs moved refuses the whole set. There is no way to leave a Run out of it. Discarding its Run Worktree makes the retry refuse with "Worktree is gone". The amendment commands the refusal prints bring the refused Task's commit back onto the item branch. `implement`, by contrast, notes a non-carriable Task and goes on. The only way out was a new queue, started with `deliver start`.

## Expected

The Supervisor can tell the retry to start the Spec's Tasks afresh: a flag that carries nothing, or a record that excludes a named terminal Run from Task Carry-Forward. Or the retry treats a settled Task whose inputs moved as `implement` does, noting it and running it again, when the Supervisor revised the plan on purpose.

## Source

Reported by the Quaestor session on 2026-12-03 in two cross-session messages, with the refusal quoted above, and read in the code by the Roundfix Supervisor. Nature: reported.
