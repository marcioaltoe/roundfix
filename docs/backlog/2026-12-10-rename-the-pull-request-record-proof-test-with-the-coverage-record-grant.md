---
type: chore
status: open
created: 2026-12-10
spec: null
reason: null
---

# Rename the pull request record proof test with the coverage record grant

## Symptom

Since Spec 0445 the pull request write keeps the Archive Record body, but the
test that proves it is still named
`TestDeliveryRecordProofAllowsOnlyTheRenderedOutcomeShortening`
(`internal/cli/deliver_record_pull_request_test.go`). A name such as
`TestDeliveryRecordProofAcceptsTheKeptRecordBody` says what it checks.

## Why it left Spec 0446

The Praetor asked on 2026-12-10 06:03 BRT (ai-memory `01a25f30`) to join the
rename to Spec 0446. On 2026-12-10 06:48 BRT the 0446 Run failed task_01 on
`TestCoverageEquivalence`: the name is listed in
`docs/references/coverage-record.json`, a Governed Path that 0446's
authorization (`paths: []`) does not grant. The Praetor took the rename out of
0446 (06:5x BRT) and left a Governed Path grant to the maintainer.

## Wanted

- A Spec whose authorization grants `docs/references/coverage-record.json`
  renames the test and updates the record in the same Task.

## Lesson for plans

A plan that renames, removes or adds a test must check whether
`docs/references/coverage-record.json` names it. When it does, the Task
changes a Governed Path and the Spec needs that grant before delivery.
