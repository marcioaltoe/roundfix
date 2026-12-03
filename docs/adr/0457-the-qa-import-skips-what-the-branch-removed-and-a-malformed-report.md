---
status: accepted
knowledge: true
created_at: 2026-12-02T17:49:29Z
updated_at: 2026-12-02T17:49:29Z
deprecated_at: null
superseded_by: null
---

# The QA import skips what the branch removed and a malformed report

Vortex reported on 2026-11-26 that its Spec 0222's QA report repeated its
front matter and three sections. After the item branch removed the whole
`qa/` directory and reopened the QA Task, the next Run imported the malformed
report and an earlier failed report again. Its new report's Row carry-forward
table named rows outside its own Results. The account is outside evidence
from Vortex, ai-memory message `01a2168c-7b8e-7580-9d8e-8f08971b2f10`.

## Decision

The QA Report Import skips a candidate when the Run's head history holds a
commit newer than the candidate's commit that deleted any of the candidate's
`qa/` report or evidence paths. It continues to the next candidate, as it does
for a commit already in history. Absence from the head tree alone proves
nothing: an unintegrated pass is normally absent, which is why the import
exists. Commit order across the separate histories uses the committer dates.

Before writing any candidate file into the worktree, the import shape-checks
every added or modified report among its files, newest and older alike. If
any report is malformed, it refuses the whole candidate, imports no file and
searches no older candidate. The existing precondition-refusal rule also
continues to refuse the whole candidate.

## Considered Options

- Skip every report absent from the head tree. Rejected: that would remove
  the unintegrated failed-pass import that ADR-0194 exists to provide.
- Import a mixed candidate without its malformed report. Rejected: the
  evidence and newest report were written beside that report and can carry
  its rows. ADR-0355 already refuses a whole candidate for a refusal report.

## Consequences

This amends [ADR-0194](0194-the-daemon-records-what-a-qa-row-observed-and-hands-a-failed-pass-to-the-next.md)
without superseding it. A branch's removal is respected, and malformed older
reports cannot enter the next pass through a valid newest report. A refused
candidate gives up its otherwise usable evidence and requires fresh QA work;
[ADR-0097](0097-a-qa-row-carries-forward-only-on-declared-unmoved-evidence.md)'s
carry-forward rules remain unchanged.
