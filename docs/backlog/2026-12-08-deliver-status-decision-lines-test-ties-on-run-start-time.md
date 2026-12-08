---
type: fix
status: open
created: 2026-12-08
spec: null
reason: null
---

# The decision-lines test of deliver status ties on Run start time

## Symptom

`TestDeliverStatusPrintsEachDecisionNeeded` (`internal/cli/deliver_decision_lines_test.go`) failed once on CI for PR #1007 (run 47971346182, job 147157935024, 2026-12-08 02:34 UTC) with an extra line `Decision needed: silent stale: Old?`. The test creates an old Run and a new Run for the same item one after the other and expects the selection to follow Run start order ("Selection follows Run start order, not this stale pointer"). When both Runs get the same start timestamp, the stale Run can be selected. A rerun of the job is expected to pass; the PR changed only documents.

## Expected

The selection breaks a start-time tie deterministically (for example by Run creation sequence), or the test gives the two Runs distinct start times, so the test cannot pick the stale Run.
