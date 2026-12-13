---
task: task_06
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: pending
type: qa
complexity: high
---

# Task 06: Run the final QA gate

## Overview

Execute the `qa-gate` skill as this Spec's authored terminal gate, after every other Task settled. The gate proves through the built product that `roundfix baseline skills list` prints the Required Skills List in both formats and refuses an unknown one, that the release step stages the bytes the binary prints, that no Baseline module requires or dispatches any of the twenty-two skills, and that an adopter's update deletes nothing and leaves the Doctor Command ready. It writes the dated QA report in the Spec folder.

## Requirements

1. MUST execute the `qa-gate` skill and derive its QA matrix from the PRD's Goals, User Stories 1 to 5, Core Features 1 to 13 and the Success Metrics, and from the evidence of task_01 to task_05 and from the three new assertions in task_07.
2. MUST build the product once (`go build -buildvcs=false -o <tmp>/roundfix ./cmd/roundfix`) and reproduce, through that binary and outside any repository, the five Surface Transcripts of the TechSpec: Surface Transcript 1 (the JSON form), Surface Transcript 2 (the text form), Surface Transcript 3 (an unknown format), Surface Transcript 4 (the group without a command) and Surface Transcript 5 (the command's help), comparing stdout, stderr and exit code with each transcript and its declared elisions.
3. MUST prove through the built binary that the JSON form decodes with `schema` equal to `roundfix/baseline-required-skills/v1`, holds one entry per embedded module sorted by name with each module's skills sorted, encodes `external-triage` with `"skills": []`, prints the same bytes on two runs, and names none of the twenty-two skills of Core Feature 5.
4. MUST prove that the step `Stage the Required Skills List` of the release workflow precedes `Compare published packages` and `Publish to npm`, and that the tests task_03 added pass: the staged asset equals the binary's output, and a binary that fails or prints nothing fails the step and leaves no asset. The Upgrade Command selects the asset for no platform.
5. MUST prove, in a disposable adopter repository created under a fresh temporary directory, that `roundfix baseline update` offers none of the twenty-two as a Missing Required Skill, deletes no installed copy and no lock entry of them and lists none as retired, that the adopter's skill dispatch guide holds no entry for any of them, and that `roundfix doctor` reports the Repository Skill Set ready. A row that runs the built product uses a fresh temporary `HOME`; every command under it receives `GOMODCACHE` and `GOCACHE` read before `HOME` changes, the exception named by the qa-gate skill's section "A fresh home keeps the host toolchains". Test-suite runs keep the session's `HOME` and `TMPDIR`.
6. MUST prove that this repository's Baseline is current, that its skill dispatch guide holds no entry for `bubbletea` or `golang-lint`, and that its installed copies and lock entries of both are unchanged against the Delivery Base.
7. MUST prove that no Setup Snapshot, Vendored Skill, `skills-lock.json` entry, `CHANGELOG.md`, version file, tag or release changed against the Delivery Base, and that the Retired Skills set is unchanged.
8. MUST read the user guide of the Baseline Command and the Roundfix skill's Baseline reference for the `list` section and the adopters' passage of Core Feature 12, and the decision record 0496 with the amendments of ADR-0380 and ADR-0322, and check them against the PRD.
9. MUST carry Success Metrics 1 to 4 as `rows_blocked_environment` with the reason the PRD's `## Unreachable Acceptance` gives: each needs the published release, the catalog's repository or an adopter's repository.
10. MUST run the glossary check of `docs/agents/domain.md`: the Required Skills List and the changed Retired Skill are defined in `CONTEXT.md`, and no other term the Spec coined, changed or dropped is left undefined.

## Subtasks

- [ ] Derive the QA matrix and build the product.
- [ ] Reproduce the five Surface Transcripts and the list's properties.
- [ ] Prove the release step and the asset's selection.
- [ ] Prove the adopter's update, the Doctor Command and this repository's Baseline.
- [ ] Read the documents and run the glossary check.
- [ ] Write the dated QA report.

## Acceptance Criteria

- [ ] Every row of the QA matrix passes or is recorded as blocked by the environment with its reason.
- [ ] The QA report is written in the Spec folder.

## Verification

- `newest="$(find 'docs/specs/0451-the-baseline-lists-and-trims-its-required-skills/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals, User Stories 1 to 5, Core Features 1 to 13, Success Metric 1, Success Metric 2, Success Metric 3, Success Metric 4, Unreachable Acceptance.
- `_techspec.md` → Surface Transcripts 1 to 5, Invariants 1 to 9, API Contracts 1 to 4, Coverage Map, Testing Approach.
- ADR-0495, ADR-0380, ADR-0322, ADR-0350, ADR-0191.
