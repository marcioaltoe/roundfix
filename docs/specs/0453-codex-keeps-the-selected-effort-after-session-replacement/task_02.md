---
task: task_02
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
status: completed
type: qa
complexity: medium
---

# Task 02: Run the final QA gate

## Overview

Execute the qa-gate skill after the runner settles. Check the observed replacement sequence independently of the implementation.

## Requirements

1. MUST run the runner matrix and existing agent tests offline with `go test -count=1 ./internal/agent`. Use the process harness to inspect the emitted arguments, result, receipt and number of submitted prompts.
2. MUST include the outside-evidence row “Failed resume on acpx 0.23.0”. Compare [the Supervisor's independent paired traces](measurement.md) with both harness branches. Match each prompt to its own replacement ID, then compare the last effective pair with the recorded Codex turn_context. The explicit override control loses high and must fail proof. The saved pair succeeds at high.
3. MUST include the outside-evidence row “Requested high from a low default on acpx 0.24.0”. Compare [the isolated Supervisor measurement](measurement.md) with the harness for Interfaces 1–3. Check set and both sessions show projections, strict stream request IDs and the prompted replacement ID against the separate rollout. Require low at session/new and after model replay, then high after effort replay without prompt --model. A high machine default cannot satisfy this row.
4. MUST check Success Metric 1 against missing, stale and skipped evidence, and Success Metric 2 against both failure stages. Verify custom Codex, empty effort and unchanged non-Codex arguments. No live credentials, network or host configuration edits.
5. MUST write the dated QA report under this Spec's qa/ directory with one verdict.
6. MUST independently exercise the F1–F3 controls in Task 03 against the corrective implementation, including unestablished identity, delayed prior-generation reply, original authentication/process and correlated prompt failures, and malformed recognized parameters retaining a decoded identity. Check valid replacement and stable sessions, parsed nonzero and read-only outcomes, prompt counts, receipts and unchanged success and cancellation behavior. Use offline unit observer and process fixture checks, with no live adapter, credentials or network.
7. MUST preserve every approved PRD QA row, including both outside-evidence rows above, and record new evidence in a fresh dated report and evidence directory; leave previous QA reports and evidence intact. Bind the new report and three review dispositions to the corrective commit. Follow the public review and disposition process through merge under the existing grant.
8. MUST retain the pre-PR Pull Request recognition rule: when the QA prompt establishes that no PR is open, record the PR row as `blocked (environment: no open Pull Request)`, count it as environment-blocked and enumerate equivalent evidence for approval, checks/status, unresolved threads, Merge-Ready acceptance and review-artifact ancestry. Do not silently pass or omit the row. When a PR is open, observe those controls read-only; an unresolved PR is not proof that none exists.

9. MUST independently exercise the second-recovery red controls against `0b4098be` and green controls against the Task 04 corrective commit: stale lifecycle acknowledgement after replacement with matching readback; parsed prompt result with exit 4 and a competing protocol error, and separately a provider error; and selection rejection with a synthetic raw-message marker absent from the public error and receipt while typed code and safe context remain visible. Record evidence of each red-to-green transition, one submitted prompt and no receipt on failure. Recheck all prior PRD acceptance, the earlier reproduction matrix and outside-evidence rows, and all prior positive and negative controls offline.
10. MUST record fresh evidence in a new dated report and evidence directory, preserving all previous reports and evidence. Identify the Task 04 commit and bind all three findings at `2536ece6` once as fixed by that commit after fresh QA acceptance and before the single official Correction Review under the unchanged `max_rounds: 2` ceiling. The normal delivery owns configured review, archive, repository gate and CI; a new review blocker requires recording its cause and stop condition before further action.

## Subtasks

- [ ] Compare both versions’ traces with the process harness.
- [ ] Check failures, prompt counts and unaffected paths.
- [ ] Exercise second-recovery red-to-green controls and retain prior controls and outside evidence.
- [ ] Record evidence and the verdict.

## Acceptance Criteria

- [ ] The report shows the ID and effective pair for each measured branch and accounts for every failure boundary.
- [ ] Both Success Metrics have command results and a single verdict covers the matrix.
- [ ] Fresh independent evidence exercises each F1–F3 failure and positive control, showing original errors where applicable, no failure receipt and no repeated submitted prompt, while preserving the approved PRD rows and outside evidence.
- [ ] The fresh report identifies the corrective commit, records the three dispositions and the applicable pre-PR or open-PR evidence, and leaves earlier QA evidence unchanged; public review and dispositions remain required through merge.

- [ ] Fresh QA records the three second-recovery red-to-green controls, their failure precedence and bounded diagnostics, and all earlier acceptance and evidence; it identifies the corrective commit and preserves report history.

## Context

- instruction: `.agents/skills/qa-gate/SKILL.md`

## Consumers

None. The QA gate changes no Shared Contract.

## Verification

- `newest="$(find 'docs/specs/0453-codex-keeps-the-selected-effort-after-session-replacement/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Core Feature 1, Core Feature 2, Success Metric 1, Success Metric 2
- `_techspec.md` → Build Order 2, Testing Approach, Risks & Considerations

## Invalidation

- Date: `2026-12-13`
- QA Report: `qa/qa-report-2026-12-13.md`
- Dependencies not completed: `task_03`

## Invalidation

- Date: `2026-12-13`
- QA Report: `qa/qa-report-2026-12-13-01.md`
- Dependencies not completed: `task_04`
