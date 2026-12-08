---
task: task_06
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: qa
complexity: high
---

# Task 06: Run the final QA gate

## Overview

Executes `qa-gate` as this Spec's authored terminal gate after every other Task settles, through the built `roundfix` binary, and writes the dated QA report.

## Requirements

1. MUST build the product with `go build -buildvcs=false` and run each product row under a fresh temporary `HOME`, passing `GOMODCACHE` and `GOCACHE`, read before `HOME` changes, unchanged; test suites and the repository Verification keep the session's own `HOME` and `TMPDIR`.
2. MUST reproduce Surface Transcript 1 and Surface Transcript 2 of the TechSpec through the built binary.
3. MUST prove Success Metrics 1 to 4 of the PRD in fixture repositories through the built binary: Success Metric 1 with a byte comparison of `.roundfixrc.yml` before and after `roundfix baseline update` and the same `planDigest` and exit code with and without the differences; Success Metric 2 by listing `.codex/agents/` after a first and a second `roundfix skills install --target project`; Success Metric 3 in a repository that declares the Codex harness and not the Claude one; Success Metric 4 with `--harness codex`.
4. MUST check the record task_01 wrote in the model reference document: each fact (a) to (e) with its command, the Codex version and the date; the reading setting it names appears in the generated `research` and reader files, the record names the key behind each clause of ADR-0402 and the Praetor's check, and the PRD's `## Decisions` holds that check, or, with `none`, no Codex reading agent is generated, the Codex harness refuses both entries and ADR-0402 keeps its bytes against the Delivery Base. The live Codex boundary is not reached again; the record is the evidence.
5. MUST prove two rows against outside evidence: the Codex documentation "Subagents | ChatGPT Learn" (<https://learn.chatgpt.com/docs/agent-configuration/subagents>, read 2026-12-07), "If a custom agent file sets `model` or `model_reasoning_effort`, the value in the file takes precedence.", against the generated fallback files; and Codex's `codex-rs/protocol/src/error.rs`, "You’ve hit your usage limit for {limit_name}. Switch to another model now,", against `roundfix phase fallback --harness codex` given that line. A third row gives it Codex's line without a name, "You’ve hit your usage limit.", and expects exit `3` with the reason that a usage limit is shared by every model.
6. MUST prove that the Claude recommendation kept every model and gained exactly research's fallback `haiku` / `medium` and the reader's fallback `sonnet` / `low`; and hold, against the Delivery Base, the bytes of `.roundfixrc.yml`, every file under `internal/baseline/assets/`, the generated `.claude/agents/roundfix-*.md` files, `Makefile`, `go.mod` and the CI workflows; and show that the diff of the six changed skills removes or edits no line other than their version lines (invariant 7).
7. MUST run the glossary check of `docs/agents/domain.md` over the terms this Spec changed: **Authoring Model Declaration**, **Recommended Authoring Declaration**, **Author Subagent**, **Research Subagent** and **Authoring Fallback**.
8. MUST prove the fallback of a reading role through the built binary, in a fixture repository that declares the Claude `research` entry with a fallback: `roundfix phase fallback research` given a limit line of the declared model prints the fallback and exits `0`, `roundfix phase model research` then answers with that fallback for the same Spec and with the declared model for another Spec, and `roundfix phase start research` is refused.

## Acceptance Criteria

- [ ] Both Surface Transcripts reproduce through the built binary.
- [ ] Success Metrics 1 to 4 hold, with Project Config bytes unchanged.
- [ ] The characterization record, both outside-evidence rows and the line without a name hold.
- [ ] A reading role keeps its fallback until the Spec ends.
- [ ] The byte invariants and the glossary check hold.
- [ ] The dated QA report is written in the Spec folder.

## Verification

- `newest="$(find 'docs/specs/0434-baseline-update-suggests-models-and-codex-authoring-agents/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → User Stories 1-4, Success Metrics 1-4, Core Features 1-13, Decisions (01a25356-2d1c).
- `_techspec.md` → Surface Transcripts 1-2, Data Models (invariants 1-8), API Contracts 1-5, Testing Approach.
- ADR-0402, ADR-0416, ADR-0428, ADR-0429, ADR-0462, ADR-0464, ADR-0465.
