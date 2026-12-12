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

1. MUST verify every Acceptance Criterion of Task 01. Build Roundfix from the QA candidate and inspect `roundfix profiles show --json` from that checkout with the existing home. For each `roundfix/profiles/v2` entry under review, require `source` equal to `project` and an empty `inherited_from`. Check the six effective `preferred` tuples and the effective `fallbacks[0]` for `frontend`.
2. MUST verify the outside-evidence row “Implementation selections match the shipped Recommended Profile”. Compare those seven effective selections and both effective review tuples with the [2026-12-09 Current shipped snapshot](../../references/model-selection.md#current-shipped-snapshot). Record the source and observed tuples in the row's evidence.
3. MUST verify the scope against the Delivery Base, including the authorized Project Config edit, the two expected model literals, and the retained Claude, Terra, review, and authoring values. Run the named test with all its subtests and record the repository Verification as `qa-gate` directs. Use the Daemon's result in a Run.
4. MUST verify Success Metric 2 with the test result and the readiness evidence the QA environment can obtain. Run `roundfix profiles validate` against the QA candidate when the configured ACP adapters are available. The command uses disposable ACP Sessions through the repository's existing runtime setup. Record an environment block with its cause and apply the QA rules for equivalent evidence when the Run cannot perform the proof.
5. Include a Pull Request row only when a Pull Request is open. The Supervisor obtains successful `roundfix profiles validate` evidence and a passing full repository profile test on the same Pull Request candidate, records both outcomes against its revision on the Pull Request, and verifies the existing required checks for that head. Missing or stale readiness evidence leaves the delivery control pending.
6. MUST perform the glossary check from `docs/agents/domain.md` and confirm the Spec uses existing domain terms. Write the dated QA Report using the verdict and evidence rules in `qa-gate`.

## Subtasks

- [ ] Inspect effective Project Config tuples and compare them with the shipped snapshot.
- [ ] Audit the authorized diff, run the repository profile test, and account for repository Verification.
- [ ] Record the glossary check, evidence, and verdict. Identify the readiness and same-candidate test evidence owed at delivery if still pending.

## Acceptance Criteria

- [ ] The QA Report records evidence for the effective tuples, authorized scope, preserved settings, and full repository profile test.
- [ ] The report includes the named outside-evidence row and cites the shipped snapshot.
- [ ] The report records the glossary check and identifies any readiness or same-candidate test evidence still owed at delivery.

## Context

- instruction: `.agents/skills/qa-gate/SKILL.md`
- instruction: `docs/agents/domain.md`
- instruction: `docs/user-guide/commands/profiles.md`
- instruction: `docs/references/model-selection.md`

## Verification

- `newest="$(find 'docs/specs/0454-roundfix-runs-use-gpt-6-2-sol/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- [_prd.md](./_prd.md) → Goals 1–2, Core Features 1–2, Success Metric 1, Success Metric 2, Non-Goals.
- [_techspec.md](./_techspec.md) → Testing Approach 1–3, Build Order, Glossary.
