---
task: task_04
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
status: pending
type: qa
complexity: high
---

# Task 04: Run the final QA gate

## Overview

Executes `qa-gate` as this Spec's authored terminal gate after every other Task settles, through the built `roundfix` binary and the test seams the Tasks named, and writes the dated QA report.

## Requirements

1. MUST build the product with `go build -buildvcs=false` and run each product row under a fresh temporary `HOME`, passing `GOMODCACHE` and `GOCACHE`, read before `HOME` changes, unchanged; test suites and the repository Verification keep the session's own `HOME` and `TMPDIR`.
2. MUST reproduce each Surface Transcript of the TechSpec with only its declared variations: Surface Transcript 3, a park without a reason, through the built binary in a scratch Git repository the gate creates under a temporary directory; Surface Transcripts 1, 2, 4 and 5, which need a seeded queue item or a live Queue Owner, through the tests task_03 names, `TestDeliverPark0438SurfaceTranscript1`, `TestDeliverPark0438SurfaceTranscript2`, `TestDeliverPark0438SurfaceTranscript4` and `TestDeliverStop0438SurfaceTranscript5`, recording each test's output.
3. MUST prove Success Metrics 1 and 2 with the tests task_01 names, and record the Pre-PR Review Record each writes: its `outcome`, its `findingItems` ids and its `notes`.
4. MUST prove Success Metric 3: the held item keeps its retry count, branch, worktree and Run; status shows `Park: <slug> held: run roundfix deliver retry <slug> to return it to the queue`; the owner advances the next item and leaves the held one parked; a Delivery Retry returns it with its retry count unchanged; the park is refused with no write while a live owner is recorded.
5. MUST prove Success Metric 4 with Surface Transcript 5.
6. MUST prove Success Metric 5 with the tests task_02 names: the injected idle limit ends the turn with an Idle Turn error, a cancelled context still ends it as a stop, the next selection takes the work when there is one, and without one the Task settles failed and the delivery workflow reports `task_01 was idle for 30m0s` as runtime infrastructure.
7. MUST prove Success Metric 6 with the tests task_02 names: the question in the QA Report reaches the settlement event and `roundfix deliver status` for an item at `reviewing`, and a decision line inside a fenced block or the frontmatter does not.
8. MUST prove Success Metric 7, the outside-evidence row, against evidence this Spec did not author: `TestReviewBlocksEveryPreambleBesideNoFindings` and `TestReviewBlocksContentBesideANoFindingsVerdict` of `internal/cli` keep their bytes against the Delivery Base, compared with `git diff --exit-code` over their function bodies, and pass; each of their cases blocks with the reason the Supervisor recorded on the droplet in the adopted Backlog Entry `references/2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop.md`, or with the reason it held at the Delivery Base. The row records that source.
9. MUST hold, against the Delivery Base, the bytes of `Makefile`, `go.mod`, `.roundfixrc.yml`, the CI workflows under `.github/workflows/` and every file under `internal/baseline/assets/`, and show that the Governed Paths the Spec changed are exactly those of its `_authorization.md`.
10. MUST run the glossary check of `docs/agents/domain.md` over the terms this Spec adds and changes: **Review Note**, **Idle Turn**, **Decision Needed Line** and **Park Class**.

## Acceptance Criteria

- [ ] Surface Transcripts 1 to 5 reproduce as Requirement 2 says.
- [ ] Success Metrics 1 to 6 hold with the evidence each requirement names.
- [ ] The outside-evidence row on the hidden-finding guard tests holds and records its source.
- [ ] The byte invariants, the Governed Path scope and the glossary check hold.
- [ ] The dated QA report is written in the Spec folder.

## Verification

- `newest="$(find 'docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals, Core Features 1-9, Success Metrics 1-7, Acceptance evidence.
- `_techspec.md` → Surface Transcripts 1-5, API Contracts 1-9, invariants 1-7, Testing Approach, Build Order 4.
- `references/2026-12-08-the-pre-pr-review-counts-a-no-defect-note-as-a-finding.md`, `references/2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop.md`, `references/2026-12-08-a-run-agent-turn-has-no-idle-timeout-and-qa-decision-lines-are-not-read.md`.
- ADR-0471, ADR-0472, ADR-0473, ADR-0174, ADR-0458.
