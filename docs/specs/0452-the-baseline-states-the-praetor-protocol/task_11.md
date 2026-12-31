---
task: task_11
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: qa
complexity: high
---

# Task 11: Run the final QA gate

## Overview

Execute the qa-gate skill as this Spec's authored terminal gate after every other Task settles: both states of the switch on a fixture adopter through the built binary, the committed queue policy in the rendered guide, the three Surface Transcripts, this repository's guides, and the glossary check.

## Requirements

1. MUST build the product with `go build -buildvcs=false -o <tmp>/roundfix ./cmd/roundfix` and run every row against a fixture adopter in a temporary directory, under a fresh `HOME` that receives `GOMODCACHE` and `GOCACHE` read before `HOME` changes; test-suite runs keep the session's own `HOME` and `TMPDIR`.
2. MUST prove Success Metric 1: a fixture adopter that never answered `coordination.enabled` renders zero lines of protocol text after an update, and the update asks no question about the protocol.
3. MUST prove Success Metric 2: a fixture adopter that answered yes with its own values renders a guide with zero occurrences of `default/praetor`, this repository's user name and its watch command, and with the three Coordination Blocks equal to `_prd.md` → Core Feature 10.
4. MUST prove Success Metric 3 on this repository: no coordination rule is stated both in `docs/agents/coordination.md` and in `docs/agents/specific-repository.md`, and a plain Managed Refresh reports `File changes: 0`.
5. MUST prove Success Metric 4 through the built binary: the guide rendered for the fixture adopter that answered yes states the nine rules of `_prd.md` → Core Features 19 to 27, each found by its statement and not by its id, opens them with the definition of the Committed Queue and who holds it (Core Feature 18), and holds zero occurrences of `Todoist`. The same row finds zero occurrences of `Praetor` in that guide, and none of the policy's lines on the fixture adopter that never answered.
6. MUST read that rendered guide whole for a contradiction and record the reading: each of the ten rules of the committed queue policy against the eight rules of the protocol, with a row for the empty queue beside the Inbox Watch and one for the three hotfix cases beside the four harms of the urgent subject. The reading also confirms that the legal-basis rule names no law, tax or product and that the guide says once that Roundfix enforces none of the policy.
7. MUST reproduce through the built binary Surface Transcript 1 (turning the protocol on without its three values), Surface Transcript 2 (a destination that is not `workspace/project`) and Surface Transcript 3 (turning the protocol off after yes), each line in order with only its declared controlled variations.
8. MUST check API Contract 3 (`baseline plan` with the switch on and a value missing exits 3) and API Contract 4 (the interactive flow does not ask an unrecorded switch).
9. MUST carry the outside-evidence row, which rests on published documentation the Spec did not write: the rule that a direct message between sessions is only a notice and never an authorization, so the authorization binds to one Coordination Block from the answered address (`_prd.md` → Core Features 5 and 11), rests on the Claude Code documentation page "Message your other Claude Code sessions" (https://code.claude.com/docs/en/cross-session-messaging), section "How a session treats an incoming message", read on 2026-12-11, which says: "It can't approve anything: a message from another session never counts as your consent, so it can't answer a pending permission prompt on your behalf." The row checks, without the network, that the rendered guide and `clause.core.consume-messages-coordination-decision` state that rule and quote it against this passage.
10. MUST run the glossary check of `docs/agents/domain.md` on the terms this Spec adds and changes: **Coordination Protocol**, **Coordinator**, **Coordination Block**, **Inbox Watch**, **Committed Queue**, **Queue Review**, **Queue Prerequisite** and **Spec Event Announcement**.
11. MUST write the dated QA report under this Spec's `qa/` folder.

## Subtasks

- [ ] Build the binary and prepare the fixture adopter
- [ ] Run the off and on rows
- [ ] Prove the committed queue policy in the rendered guide and read it for contradictions
- [ ] Reproduce the three Surface Transcripts
- [ ] Check this repository's guides
- [ ] Run the glossary check
- [ ] Write the QA report

## Acceptance Criteria

- [ ] Every Success Metric, API Contract and Surface Transcript has a row with evidence.
- [ ] The QA report has one verdict.

## Context

- instruction: `.agents/skills/qa-gate/SKILL.md`

## Consumers

None. The QA gate changes no Shared Contract.

## Verification

- `newest="$(find 'docs/specs/0452-the-baseline-states-the-praetor-protocol/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Success Metrics 1, 2, 3 and 4; Goal 4; User Stories 1 to 7; Core Features 18 to 27; `## Decisions` (sources)
- `_techspec.md` → API Contracts 1 to 4; Surface Transcripts 1, 2 and 3; Build Order 7; Testing Approach; Risks & Considerations → Rules of the policy against rules of the protocol
- ADR-0497
