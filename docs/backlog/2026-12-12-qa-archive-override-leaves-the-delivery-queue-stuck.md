---
type: fix
status: open
created: 2026-12-12
spec: null
reason: null
---

# An uncommitted QA Archive Override stalls the Delivery Queue

## Symptom

After `roundfix archive --qa-override` succeeds in the item worktree,
`roundfix deliver retry` can finish review and still park at `review-stale`.
The recovery hint suggests merging a remote branch even when none exists.

## Where

The Archive Command removes the Spec folder and writes the Archive Record
without committing either change. In `internal/cli/deliver_workflow.go`,
`Archive` refuses a dirty worktree before checking the record. A later review
correction can also leave the record pointing at an earlier revision.

## Expected

Give the operator a supported way to complete the approved archive and resume
delivery. Check the record against the reviewed revision, preserve the QA
decision and refuse unrelated changes. When the record is stale, explain how
to regenerate it. Cover both an unchanged head and a review correction.

## Evidence

Spec 0448 parked after review closed at `855b798c`. The worktree held 19
deleted Spec files and one untracked Archive Record for `e0b8daa4`.
Regenerating the record at the reviewed head changed only `source_revision`
and `qa_override_revision`. The archive commit was `72e527cf`.
