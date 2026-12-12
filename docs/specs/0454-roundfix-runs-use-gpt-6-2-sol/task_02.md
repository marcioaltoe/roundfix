---
task: task_02
spec: 0454-roundfix-runs-use-gpt-6-2-sol
status: pending
type: qa
complexity: low
---

# Task 02: Run the final QA gate

## Overview

Execute `qa-gate` to audit the profile correction and its evidence before delivery. Record the observed tuples, the bounded diff, and the test result in the dated QA Report.

## Requirements

1. MUST verify every Acceptance Criterion of Task 01 and the PRD's Run-verifiable Success Metrics. Inspect the six Preferred Selection blocks and the first frontend Fallback Selection directly in Project Config using portable file reads. Record the model predicate result and the full `TestRepositoryProfilesFollowTheRecommendedProfile` result separately. The test supplies parsed evidence for the Project Config source, runtimes, efforts, and Fallback Chain order.
2. MUST verify the outside-evidence row “Implementation selections match the shipped Recommended Profile”. Compare the seven Project Config tuples and both review tuples in the checkout with the [2026-12-09 Current shipped snapshot](../../references/model-selection.md#current-shipped-snapshot). Record the source and observed tuples in the row's evidence.
3. MUST verify the scope against the Delivery Base, including the authorized Project Config edit, the two expected model literals, and the retained Claude, Terra, review, and authoring values. Record the repository Verification as `qa-gate` directs. Use the Daemon's result in a Run.
4. Report Run-verifiable evidence under the repository's QA Report contract. The Supervisor owns the current-head test and `roundfix profiles validate` evidence for [manual delivery](./_tasks.md#supervisor-delivery).
5. MUST perform the glossary check from `docs/agents/domain.md` and confirm the Spec uses existing domain terms. Write the dated QA Report using the verdict and evidence rules in `qa-gate`.

## Subtasks

- [ ] Inspect Project Config tuples and compare them with the shipped snapshot.
- [ ] Audit the authorized diff, run the repository profile test, and account for repository Verification.
- [ ] Record the glossary check, Run evidence, and verdict.

## Acceptance Criteria

- [ ] The QA Report records the model predicate and full repository profile test as separate evidence, with the observed tuples, authorized scope, and preserved settings.
- [ ] The report includes the named outside-evidence row and cites the shipped snapshot.
- [ ] The report records the glossary check and identifies the Supervisor's current-head delivery control.

## Context

- instruction: `.agents/skills/qa-gate/SKILL.md`
- instruction: `docs/agents/domain.md`
- instruction: `docs/references/model-selection.md`

## Verification

- `newest="$(find 'docs/specs/0454-roundfix-runs-use-gpt-6-2-sol/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- [_prd.md](./_prd.md) → Goals 1–2, Core Features 1–2, Success Metric 1, Success Metric 2, Delivery Acceptance, Non-Goals.
- [_techspec.md](./_techspec.md) → Testing Approach 1–3, Delivery Acceptance, Build Order, Glossary.
