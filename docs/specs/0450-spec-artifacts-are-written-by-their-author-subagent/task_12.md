---
task: task_12
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: pending
type: qa
complexity: high
---

# Task 12: Run the final QA gate

## Overview

Execute the `qa-gate` skill as this Spec's authored terminal gate, after every other Task settled. The gate proves the Authoring Write Guard through the built product and a real Claude Code session, the installation's byte-preserving edit, the Doctor line and the rule texts, and closes the glossary check.

## Requirements

1. MUST execute the `qa-gate` skill and write the dated QA report in this Spec folder.
2. MUST reproduce Surface Transcripts 1, 2, 3 and 4 of the TechSpec through the built `roundfix` binary at the repository root, each compared line by line with the TechSpec.
3. MUST prove Success Metric 1: in a headless Claude Code session on Sonnet, in a scratch repository that declares the four authoring phases, with the built `roundfix` first on `PATH` and the skills installed, the session's own `Write` or `Edit` is refused for 5 of the 5 kinds of Authoring Artifact, and a session started as an Author Subagent writes 5 of 5. When the Run's machine cannot drive a signed-in Claude Code, record the row as blocked by the environment, name the supervising session as the owner of that evidence, and do not mark it passed.
4. MUST prove Success Metric 2 through the built binary: on a settings file that holds a person's permission rules and hooks, a first installation, a second installation and a removal leave 0 bytes outside Roundfix's entry changed.
5. MUST check the Doctor Command's `authoring-write-guard` line in a scratch repository for the present, missing, other-form and unreadable cases, and that a repository without a declaration prints no such line.
6. MUST check that the owned skills, the Baseline root block and this repository's guides state Core Features 2 to 6 and 22, and that no skill or guide tells a session with Author Subagents to write an Authoring Artifact itself.
7. MUST carry Success Metric 3 as Unreachable Acceptance, with the owner the PRD names.
8. MUST run the glossary check of `docs/agents/domain.md` for the terms this Spec added or changed: **Authoring Artifact**, **Authoring Write Guard**, **Author Subagent**, **Harness Permission File** and **Declared Skill Header**.
9. MUST keep the host toolchains under a fresh `HOME`: test-suite runs keep the session's own `HOME` and `TMPDIR`; a row that runs the built product under a fresh temporary `HOME` passes `GOMODCACHE` and `GOCACHE`, read before `HOME` changes, unchanged; a requirement that forbids reading the real home directory names those locations as its exception. The headless Claude Code row of Requirement 3 uses the session's own `HOME`, because it needs the machine's Claude Code sign-in.
10. MUST compare any file it holds byte-identical with the Delivery Base, the merge base of the audited head with the default branch.

## Subtasks

- [ ] Build the product and reproduce the four transcripts.
- [ ] Run the headless Claude Code session for Success Metric 1.
- [ ] Prove Success Metric 2 and the Doctor line.
- [ ] Audit the texts and the glossary; write the QA report.

## Acceptance Criteria

- [ ] The QA report records each row with its evidence, and every blocked row with its reason and owner.

## Verification

- `newest="$(find 'docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals 1 to 5, User Stories 1 to 6, Success Metrics 1, 2 and 3, Unreachable Acceptance, Open Question 6, `## Glossary`.
- `_techspec.md` → Surface Transcripts 1 to 4, API Contracts 1, 2 and 3, Testing Approach (QA, Success Metric 1).
