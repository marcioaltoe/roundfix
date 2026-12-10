---
type: fix
status: open
created: 2026-12-10
spec: null
reason: null
---

# The QA Report Git root search breaks on a stray .git directory above it

## Symptom

On 2026-12-10 the Delivery Queue parked Spec 0433 on task_01 (Run
`run_20261210T061710Z_f1e5d35983dc3a9f`, droplet). Both attempts failed the
same two tests, which the Task does not touch:

- `TestRunQAReportAcceptCommandAcceptsAQualifyingPartial`
- `TestQAReportAcceptMatchesEachDeclaredRowToItsCriterion`

with `roundfix: QA Report eligibility refused: resolve QA Report Git root: git
rev-parse --show-toplevel: fatal: not a git repository (or any of the parent
directories): .git: exit status 128`.

They failed on the droplet's default branch too, and passed on the mini. An
empty directory `/tmp/.git` (owner dev, created 06:18:33 UTC during the Run, by
a process not identified) was the cause. Removing it made both tests pass, and
the retried Run went on.

Relayed by the Praetor (cross-session message, 2026-12-10 03:38 BRT): add it
to the backlog, open no Spec now.

## Cause

`internal/spec/qa_evidence_links.go` and `internal/spec/qa_evidence_binding.go`
run `git rev-parse --show-toplevel` from the report's folder. When Git says
"not a git repository", they walk every ancestor up to `/` and refuse if any
ancestor holds a `.git` entry, reading it as a broken worktree. A QA Report
under `t.TempDir()` therefore fails whenever any directory above the temporary
folder holds a stray `.git`, empty or not. The same applies to a real report
outside Git on a machine with such a directory.

## Wanted

- The ancestor search stops at a bound: the worktree root of the repository
  the command runs in, or the first directory Git itself would consider.
  A `.git` above that bound does not refuse an out-of-Git report.
- Or the tests that place a QA Report outside Git set
  `GIT_CEILING_DIRECTORIES` to their temporary root, so a stray `.git` above it
  cannot reach them. The production search keeps its rule.
- A test with a `.git` directory placed above the temporary report proves the
  chosen behavior.
