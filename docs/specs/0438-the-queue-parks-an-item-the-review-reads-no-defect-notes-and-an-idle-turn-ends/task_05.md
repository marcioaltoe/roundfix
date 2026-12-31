---
task: task_05
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
status: completed
type: qa
complexity: high
---

# Task 05: Run the final QA gate

## Overview

Execute `qa-gate` as the terminal gate for Review Notes after Task 01 settles, and write the dated QA report. The configured official pre-PR review follows QA. No live reviewer is needed for this proof.

## Requirements

1. MUST capture the current-base control and revalidate the retained settlement as described in the TechSpec Testing Approach and Build Order, recording the effective Delivery Base, commands, inputs, exits, outputs and records. If the base behaves differently from the historical incidents, record and assess the observed behavior.
2. MUST run the three Review Notes tests named by Task 01 and the two named guard tests, and compare the complete bodies of `TestReviewBlocksEveryPreambleBesideNoFindings` and `TestReviewBlocksContentBesideANoFindingsVerdict` against the effective Delivery Base. Both guards must pass and retain their bytes.
3. MUST exercise the public review command through the repository's hermetic `newReviewCommandFixture` and scripted `reviewCommandRunner`, using controlled reviewer answers. Record the actual command output, exit and persisted Pre-PR Review Record and answer for each case. A findings verdict with a no-defect entry alone and a leading clean verdict with benign notes must exit 0, be `reviewed`, and retain notes; include a located no-defect note. A no-defect entry alongside a genuine finding must exit 1, retain the note and report only the finding as `F1`. A located genuine defect following a leading clean verdict must refuse with `unclassifiable agent output: no-findings verdict does not account for other content`. Include preamble and second-verdict refusals, and inspect note ordering across segments.
4. MUST run the existing reviewed-record and disposition safeguards named in the TechSpec Testing Approach, including `TestReviewNeverReusesACleanVerdict`, `TestReviewRecordRoundTripsEachOutcome` and the head-bound disposition tests, showing that notes do not enter validation, disposition or correction lineage and genuine findings retain their existing behavior.
5. MUST verify Core Feature 4: the review skill reference, its mirror and the user guide describe Review Notes and the record `notes` field. MUST check the named outside-evidence row against the adopted no-defect backlog entry and the recorded 0437 historic false block in the queue incident reference, both predating this Spec. Record the sources and distinguish those incidents from proof of the delivered head.
6. MUST hold, against the Delivery Base, the bytes of `Makefile`, `go.mod`, `.roundfixrc.yml`, the CI workflows under `.github/workflows/` and every file under `internal/baseline/assets/`, and audit changed Governed Paths against the exact authorized list and limits. Run the glossary check of `docs/agents/domain.md` for **Review Note**.
7. MUST preserve the `qa-gate` verdict and report mechanics, required repository verification, and record consumption of the single authorized continuation against the original item history. A subsequent failure returns to diagnosis for a separate decision. Test suites and repository Verification retain the session's `HOME` and `TMPDIR`. If a product row runs a built binary, build with `go build -buildvcs=false`, use a fresh temporary `HOME`, and pass `GOMODCACHE` and `GOCACHE` read before changing `HOME` unchanged.

## Acceptance Criteria

- [ ] No-defect entries and benign notes following a leading clean verdict are persisted as Review Notes with the command outputs, exits and records required above.
- [ ] A genuine finding remains actionable as `F1`, and a located defect following a leading clean verdict is refused; the guard tests retain their Delivery Base bytes and pass.
- [ ] The existing record, disposition and correction safeguards hold, including ordered notes across segments.
- [ ] **Outside evidence — 0429 and 0437:** the adopted no-defect backlog records the 0429 park, and the queue incident reference records the 0437 false block and diagnostic; QA records both sources and evaluates current behavior independently.
- [ ] The base control, authorized path and byte audit, glossary check, continuation history and required verification are recorded in the dated QA report.

## Verification

- `newest="$(find 'docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals, Core Features 1–4 (including Core Feature 4), Success Metrics 1–3 (including Success Metric 3) and Acceptance evidence.
- `_techspec.md` → API Contracts, invariants, Testing Approach and Build Order.
- `references/2026-12-08-the-pre-pr-review-counts-a-no-defect-note-as-a-finding.md`, `references/2026-12-09-the-delivery-queue-cannot-park-an-item-and-resumes-a-running-item-after-stop.md`.
- ADR-0471, ADR-0174, ADR-0196.
