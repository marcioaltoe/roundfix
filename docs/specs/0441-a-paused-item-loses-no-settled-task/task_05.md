---
task: task_05
spec: 0441-a-paused-item-loses-no-settled-task
status: pending
type: qa
complexity: high
---

# Task 05: Run the final QA gate

## Overview

Executes `qa-gate` as this Spec's authored terminal gate after every other Task settles, through the built `roundfix` binary and the test seams the Tasks named, and writes the dated QA report.

## Requirements

1. MUST build the product with `go build -buildvcs=false` and run each product row under a fresh temporary `HOME`, passing `GOMODCACHE` and `GOCACHE`, read before `HOME` changes, unchanged; test suites and the repository Verification keep the session's own `HOME` and `TMPDIR`.
2. MUST reproduce each Surface Transcript of the TechSpec with only its declared variations. Each needs a seeded queue item or a live Queue Owner, so record the output of the test that asserts it whole: Surface Transcript 1 with `TestDeliverPark0441SurfaceTranscript1`, Surface Transcript 2 with `TestDeliverPark0441SurfaceTranscript2`, Surface Transcript 3 with `TestDeliverPark0441SurfaceTranscript3`, Surface Transcript 5 with `TestDeliverStop0441SurfaceTranscript5` and Surface Transcript 6 with `TestDeliverStatus0441SurfaceTranscript6`, of task_04; Surface Transcript 4 with `TestDeliverStop0441SurfaceTranscript4` and Surface Transcript 7 with `TestDeliverStatus0441SurfaceTranscript7`, of task_02.
3. MUST prove Success Metrics 1, 10 and 11 with the tests task_01 names, including the built-binary tests and the Delivery Base characterization task_01 recorded, and Success Metric 7 with `TestQueueCarryRefusedLeavesTheItemBranchAndTheRunWorktree` and `TestEngineHoldAppendsARefusedCarry`.
4. MUST prove Success Metrics 8 and 9 with the built-binary tests task_02 names and its recorded characterization, and Success Metric 12 with `TestDeliverStop0441SurfaceTranscript5`.
5. MUST prove Success Metrics 2 to 6 with the tests task_03 and task_04 name: the pending hold, the item held with every settled Task completed on the Item Branch and the provenance of Task Carry-Forward, the `Resume:` line, the uncounted retry, a request honoured after the last Task and by the next owner, and the refusals that write nothing.
6. MUST prove the outside-evidence row of task_03 against evidence this Spec did not author: the passage of the Kubernetes documentation that task_03 quotes, from <https://kubernetes.io/docs/concepts/overview/working-with-objects/finalizers/>, section "How finalizers work", retrieved on 2026-12-09, "Each time a finalizer condition is satisfied, the controller removes that key from the resource's `finalizers` field." Show with `TestEngineHonoursAHoldTwiceWithoutHarm` and `TestUpdateDeliveryQueueItemKeepsTheHoldRule` that the Hold Request is cleared when it is honoured and that honouring it again does no harm. The row records that source.
7. MUST show invariant 2: `roundfix reconcile <run> --carry-forward` and the Implement Command's Preflight refuse an Interrupted Run as on the Delivery Base, with `TestReconcileCarryForwardRefusesAnInterruptedRun` and the unchanged accepted outcomes of the worktree package compared with the Delivery Base.
8. MUST hold, against the Delivery Base, the bytes of `Makefile`, `go.mod`, `.roundfixrc.yml`, `CHANGELOG.md`, the CI workflows under `.github/workflows/` and every file under `internal/baseline/assets/`, and show that the Governed Paths the Spec changed are exactly those of its `_authorization.md`.
9. MUST run the glossary check of `docs/agents/domain.md` over the terms this Spec adds and changes: **Hold Request**, **Interrupted Run**, **Task Carry-Forward** and **Park Class**.
10. MUST prove Success Metric 13 with `TestQueueCarryCarriesAReturnCommitFromAnInterruptedRun`, `TestQueueCarryRepeatsOverAReturnedTaskWithoutHarm` and `TestQueueCarryOfAStoppedRunLeavesAnEarlierReturnedTaskAsWorkToAttempt` of task_01 and `TestDeliverStopNamesAReturnedTaskAsTheResumeTask` of task_02: a returned Task is recorded `failed` on the Item Branch with its Return Commit after the carry at a stop, at a hold and before a Run, is named as the resume Task, and a second carry from the same Run changes nothing and refuses nothing (ADR-0483).

## Acceptance Criteria

- [ ] Surface Transcripts 1 to 7 reproduce as Requirement 2 says.
- [ ] Success Metrics 1 to 13 hold with the evidence each requirement names.
- [ ] The outside-evidence row holds and records its source.
- [ ] Invariant 2, the byte invariants, the Governed Path scope and the glossary check hold.
- [ ] The dated QA report is written in the Spec folder.

## Verification

- `newest="$(find 'docs/specs/0441-a-paused-item-loses-no-settled-task/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals, User Stories 1-7, Core Features 1-14, Success Metrics 1-13.
- `_techspec.md` → Surface Transcripts 1-7, API Contracts 1-10, invariants 1-8, Testing Approach, Build Order 5.
- ADR-0476, ADR-0477, ADR-0472, ADR-0450, ADR-0373, ADR-0384, ADR-0483.
