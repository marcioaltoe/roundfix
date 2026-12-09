---
type: feat
status: open
created: 2026-12-09
spec: null
reason: null
---

# Run and delivery worktrees and branches stay behind after the merge

## Symptom

An adopter's checkout fills with Roundfix leftovers. On 2026-12-09 the
maintainer counted 13 worktrees and 21 local branches in the Fiscus checkout of
the MacBook. Almost all belonged to Runs and delivery items of Specs already
merged (0119, 0121, 0126) or to stopped Runs (0116, of 2026-12-08). Nothing
removes them after the merge or when an item leaves the Delivery Queue, and
`roundfix status` does not show what is left.

Relayed by the Praetor (ai-memory `01a25b6e-4a90`, 2026-12-09 12:3x BRT),
linked to the third front (Spec 0440, Runs close clean on the first attempt).

## Wanted

- After the merge of a delivery, or when an item leaves the Delivery Queue,
  Roundfix removes the Run Worktrees, the delivery item worktree and their
  local branches.
- A branch with commits that are not on the default branch is kept as an
  archive tag before its branch is deleted, so no work is lost.
- `roundfix status` shows the worktrees and branches that remain and why each
  one stays.

## What exists today

- `roundfix reconcile` (dry-run by default) inspects the terminal Spec Runs of
  the current repository; `roundfix reconcile --apply` releases the Run
  Worktrees and Run Branches it proves safe or superseded, and
  `--discard-superseded` discards Run Branches proven superseded. It covers
  Run Worktrees only, not the delivery item worktrees (`roundfix/deliver-…`).
- `roundfix gc` prunes journals and run artifacts, not worktrees or branches.

## Related

- `2026-11-24-a-specialized-agent-updates-the-baseline-skills-and-dependencies-and-branches-are-cleaned-to-main.md`
  asks for a checkout with only `main`, local and remote; this entry is the
  Run and delivery part of that cleanup.
