---
task: task_04
spec: 0439-runs-finish-clean-and-fast
status: pending
type: backend
complexity: high
---

# Task 04: The Delivery Report figures are built from ledger rows and rendered as text and JSON

## Overview

A new package `internal/deliveryreport` turns the rows that task_01's read functions return into the Delivery Report value, and renders it as the text of API Contract 3 and the `roundfix/delivery-report/v1` JSON of API Contract 2. It is a pure function with no I/O, so every figure is proven by table-driven unit tests over hand-built rows; the command that reads the database is task_05.

## Requirements

1. MUST add `deliveryreport.Build(input Input) Report` and `Report.WriteText(out io.Writer) error`, and a JSON rendering of the same value, as the TechSpec's Interfaces gives them. `Input` holds the window, the scope, the optional Spec, the Roundfix version, the Machine Label the reporting machine resolves now, the date of the oldest Implement Run kept, the `store.ReportRun` rows, the `store.TimeSpan` rows and, for Runs without a ledger, the Repository Identity of each checkout directory that still resolves.
2. MUST compute every figure of PRD Core Features 17 to 22 by the rules of the TechSpec: invariants 8 to 11; Runs until a Spec closes and its Delivery Retries over every Implement Run of the Spec the input holds, closing at the first Clean Run; the Delivery Retries of a Spec are those Runs, up to and including the closing one, whose ledger records `delivery_retry`, never a count read from a ledger, and a Run without a ledger adds none; a Run without a ledger counted under the reporting machine's label, placed by a ledger with the same checkout directory, else by the resolved identity, else in `unplaced_runs`; a Run state outside the five the PRD names counted under its own name; a rate that nothing divides is null.
3. MUST render the JSON form with exactly the keys of API Contract 2, as one compact object and one newline, with seconds carrying milliseconds and the whole Repository Identity digest.
4. MUST render the text form in the layout of API Contract 3: the header line, `Records exist from <date>.` when the window starts earlier, `No Implement Run started in the window.` for an empty window, per repository its first 16 hexadecimal characters and checkout directories, per Machine Label the Runs, outcomes, Specs, duration, time, Verification, probes, capacity wait and repeated-failure lines, whole seconds, and rates as percentages with one decimal.
5. MUST give the same output for the same input on macOS and Linux: no map iteration order, locale, time zone or path separator reaches the output.
6. MUST add the tests named in the Verification below, table-driven over hand-built rows, with `TestBuildCountsDeliveryRetriesFromTheOriginsOfRuns` holding ledgers whose recorded count disagrees with their origin, covering the empty window, two Machine Labels, two checkouts of one repository, Runs without a ledger and overlapping spans of Tasks that ran at once. `TestWriteTextPrintsTheLayoutOfAPIContract3` compares every line of one fixture's text output.
7. MUST NOT read a file, the Run Database, Git or the clock in this package.
8. Before handing back, MUST run the whole Go package `./internal/deliveryreport` (the implement-task skill's handback rule).

## Subtasks

- [ ] Define `Input` and `Report` and group rows by Repository Identity and Machine Label.
- [ ] Compute outcomes, Spec closure, durations, time by kind with unattributed time, Verification, probes, capacity waits and repeated failures.
- [ ] Render the JSON form and the text form.
- [ ] Add the table-driven tests.

## Acceptance Criteria

- [ ] For any input, the kind shares and the unattributed share of one Machine Label sum to 1 within rounding, even when spans of different Tasks overlap.
- [ ] Unattributed seconds of a terminal Run equal its elapsed time minus the union of its spans clipped to that time, never below zero.
- [ ] No figure sums rows of two Repository Identities or two Machine Labels.
- [ ] A Spec whose Runs record the origins `delivery_queue`, `delivery_retry` with a count of zero, `delivery_queue` with a count of two and `delivery_retry`, closing at the fourth, reports two Delivery Retries; a Run after the closing Run and a Run without a ledger add none.
- [ ] A median and a 90th percentile are nearest-rank values of the ascending list. Outside evidence: the nearest-rank method as published in the Wikipedia article "Percentile", section "The nearest-rank method", which gives the ordinal rank as "n = ⌈P/100 × N⌉" (https://en.wikipedia.org/wiki/Percentile); the test checks lists of 1, 2, 10 and 11 values against that formula.
- [ ] At most ten repeated-failure signatures appear, ordered by Runs, then failures, both descending, then signature.
- [ ] The JSON object holds every key of API Contract 2 and the text form holds every figure of the JSON form.

## Context

- instruction: `docs/adr/0475-a-run-records-where-its-time-went-on-the-machine-that-ran-it-and-each-machine-reports-its-own-runs.md`
- instruction: `internal/runcause/report.go`
- creates: `internal/deliveryreport/report.go`
- creates: `internal/deliveryreport/render.go`
- creates: `internal/deliveryreport/report_test.go`
- creates: `internal/deliveryreport/render_test.go`

## Consumers

None. The package is new; its only consumer, `roundfix runs report`, is written by task_05, whose Verification runs the command's tests.

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/deliveryreport > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestBuildCountsOutcomesAndTheCleanRate TestBuildCountsRunsUntilASpecCloses TestBuildCountsDeliveryRetriesFromTheOriginsOfRuns TestBuildSplitsTimeByKindWithUnattributedTime TestBuildNeverSumsAcrossMachineLabelsOrRepositories TestBuildGroupsTwoCheckoutsOfOneRepository TestBuildCountsRunsWithoutALedger TestBuildRanksRepeatedFailureSignatures TestBuildReportsVerificationProbesAndCapacityWaits TestBuildUsesNearestRankPercentiles TestWriteTextPrintsTheLayoutOfAPIContract3 TestTheJSONFormHoldsTheKeysOfAPIContract2 TestAnEmptyWindowPrintsNoImplementRun; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `GOOS=linux go build -buildvcs=false ./internal/deliveryreport && GOOS=darwin go build -buildvcs=false ./internal/deliveryreport` — expected: exit 0.

## References

- `_prd.md` → User Stories 1, 2, 3, 4, 5 and 6, Core Feature 16, Core Feature 17, Core Feature 18, Core Feature 19, Core Feature 20, Core Feature 21, Core Feature 22, Core Feature 23 and Core Feature 24, Success Metrics 2, 3 and 4.
- `_techspec.md` → System Architecture (Delivery Report), Interfaces (`internal/deliveryreport`), invariants 8 to 11, API Contract 2, API Contract 3, Testing Approach (`internal/deliveryreport`), Build Order 4.
- ADR-0475, ADR-0214.
- Delegated Decision of 2026-12-09: What does a share of time divide by when Tasks ran at once?
- Delegated Decision of 2026-12-09: Under which Machine Label does a Run without a ledger count?
- Delegated Decision of 2026-12-09: When has a Spec closed, for the count of Runs until close?
