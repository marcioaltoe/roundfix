---
task: task_05
spec: 0444-an-amended-plan-resumes-delivery
status: pending
type: qa
complexity: high
---

# Task 05: Run the final QA gate

## Overview

Executes `qa-gate` as this Spec's authored terminal gate after every other Task settles, through the built `roundfix` binary and the test seams the Tasks named, and writes the dated QA report.

## Requirements

1. MUST build the product with `go build -buildvcs=false` and run each product row under a fresh temporary `HOME`, passing `GOMODCACHE` and `GOCACHE`, read before `HOME` changes, unchanged; test suites and the repository Verification keep the session's own `HOME` and `TMPDIR`.
2. MUST reproduce each Surface Transcript of the TechSpec with only its declared variations. Each needs a seeded queue item, a parked item with a Run or a live Queue Owner, so record the output of the test that asserts it whole: Surface Transcript 1 with `TestDeliverRetry0444SurfaceTranscript1`, Surface Transcript 2 with `TestDeliverRetry0444SurfaceTranscript2`, Surface Transcript 3 with `TestDeliverRetry0444SurfaceTranscript3`, Surface Transcript 4 with `TestDeliverRetry0444SurfaceTranscript4`, Surface Transcript 5 with `TestDeliverRetry0444SurfaceTranscript5`, Surface Transcript 6 with `TestDeliverLimits0444SurfaceTranscript6`, Surface Transcript 7 with `TestDeliverLimits0444SurfaceTranscript7`, Surface Transcript 8 with `TestDeliverStatus0444SurfaceTranscript8` and Surface Transcript 9 with `TestDeliverRetry0444SurfaceTranscript9`. Reproduce Surface Transcript 7 also through the built binary in a repository with a Delivery Queue.
3. MUST prove Success Metrics 1 and 3 with the built-binary tests task_01 names and the Delivery Base characterization it recorded, and record again at the Delivery Base the whole-set refusal of the retry of Success Metric 1 and the unknown `--fresh` flag of Success Metric 3.
4. MUST prove Success Metrics 2, 4 and 5 with the built-binary tests task_02 names and its recorded characterization, including the restore of the Item Branch with no merge in progress after each refusal and no Correction Sign for the Plan Sync merge.
5. MUST prove Success Metrics 6, 7 and the first clause of 8 with the built-binary tests task_03 names and its recorded characterization, including the same Queue Owner process still running after `roundfix deliver limits` and `roundfix deliver limits` refused as an unknown command at the Delivery Base.
6. MUST prove the rest of Success Metric 8 and invariant 3: `roundfix reconcile <run-id> --carry-forward` on a Run with one refused Task refuses the whole set as at the Delivery Base (`TestReconcileCarryForwardStillRefusesTheWholeSet`), the queue carry of a held item keeps the whole-set refusal (`TestQueueCarryOfAHeldItemStillRefusesTheWholeSet`), and the retry of an item with no amended plan, an unchanged default branch and every settled Task accepted carries what it carried at the Delivery Base.
7. MUST prove Success Metric 9 with the Baseline tests task_04 names and by reading this repository's `docs/agents/spec-routing.md` and `docs/agents/autonomous-work.md`.
8. MUST prove the outside-evidence row of task_01 against evidence this Spec did not author: the Git documentation of `git cherry-pick` that task_01 quotes, from <https://git-scm.com/docs/git-cherry-pick>, section DESCRIPTION, Git 2.56, retrieved on 2026-12-09, "When it is not obvious how to apply a change, the following happens: 1. The current branch and HEAD pointer stay at the last commit successfully made." Show with `TestDeliveryRetryCarriesTheSettledPrefixOfARun` and `TestDeliveryRetryRunsAgainTheRefusedTaskAndTheTasksAfterIt` that the retry keeps the Tasks carried before the first refused one and stops carrying there. The row records that source.
9. MUST hold, against the Delivery Base, the bytes of `Makefile`, `go.mod`, `.roundfixrc.yml`, `CHANGELOG.md` and the CI workflows under `.github/workflows/`, and show that the Governed Paths the Spec changed are exactly those of its `_authorization.md` and that every Baseline-derived file changed is among the outputs of its sanctioned regenerations.
10. MUST run the glossary check of `docs/agents/domain.md` over the terms this Spec adds and changes: **Fresh Retry**, **Plan Sync**, **Plan Amendment**, **Task Carry-Forward**, **Delivery Retry**, **Delivery Revalidation**, **Delivery Queue Limit** and **Delivery Queue**.
11. MUST prove the two rules that keep the carry coherent with Specs 0440 and 0441, and the refusal that keeps a Fresh Retry from leaving out a Run that is still running. Invariant 12: a returned Task whose settlement commit is in the prefix is `failed` on the Item Branch after the retry and never completed, and a malformed Return Commit cuts the prefix or refuses the retry (`TestDeliveryRetryCarriesAReturnCommitWithThePrefix`, `TestDeliveryRetryCutsThePrefixAtATaskWhoseReturnCommitIsMalformed`, `TestDeliveryRetryRefusesAMalformedReturnCommitWithNoTaskToCutAt`). API Contract 2: after a Fresh Retry over a Run still Active with a dead owner, the queue's carry before a Run carries nothing from it (`TestFreshRetryLeavesOutAnActiveRunWhoseOwnerIsGone`). Invariant 13: a Fresh Retry over a Run still Active with a live owner is refused as Surface Transcript 9 shows, with the next action that names `roundfix stop <run>` and `roundfix deliver stop`, reclaims no Run and records no left-out Run, and is accepted once the owner is gone; the Fresh Retry of an item that is not parked is refused for its stage as at the Delivery Base (`TestFreshRetryRefusesWhileARunOfTheSpecHasALiveOwner`, `TestDeliverRetry0444SurfaceTranscript9`, `TestEngineFreshRetryOfAnItemThatIsNotParkedIsRefusedForItsStage`, `TestEngineFreshRetryRefusedForALiveRunWritesNothing`).

## Acceptance Criteria

- [ ] Surface Transcripts 1 to 9 reproduce as Requirement 2 says.
- [ ] Success Metrics 1 to 9 hold with the evidence each requirement names, with the Delivery Base characterizations recorded.
- [ ] The outside-evidence row holds and records its source.
- [ ] Invariant 3, the byte invariants, the Governed Path scope and the glossary check hold.
- [ ] Invariant 12, the reclaim of API Contract 2 and the refusal of invariant 13 hold with the tests Requirement 11 names.
- [ ] The dated QA report is written in the Spec folder.

## Verification

- `newest="$(find 'docs/specs/0444-an-amended-plan-resumes-delivery/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals, User Stories 1-8, Core Features 1-19, Success Metrics 1-9.
- `_techspec.md` → Surface Transcripts 1-9, API Contracts 1-8, invariants 1-13, Testing Approach, Build Order 5.
- ADR-0485, ADR-0486, ADR-0487, ADR-0170, ADR-0284, ADR-0367, ADR-0139, ADR-0450, ADR-0477, ADR-0483.
