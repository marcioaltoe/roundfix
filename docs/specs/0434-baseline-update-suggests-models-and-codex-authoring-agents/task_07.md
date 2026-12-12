---
task: task_07
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: qa
complexity: high
---

# Task 07: Run the final QA gate

## Overview

Execute the `qa-gate` skill as this Spec's authored terminal node, after every other Task has settled. The gate exercises the built `roundfix` binary through the CLI surface and the skill text through the docs surface, derives its matrix from the PRD's Success Metrics and the Task evidence, and writes the dated QA report in the Spec folder.

## Requirements

1. MUST build the product once with `go build -buildvcs=false -o <scratch>/roundfix ./cmd/roundfix` and run every command row through that binary, in a scratch copy of a fixture repository or of this checkout, never against the user's own configuration.
2. MUST run each command row that executes the built product under a fresh temporary `HOME`, passing unchanged the `GOMODCACHE` and `GOCACHE` read before `HOME` changes, as the qa-gate skill's section "A fresh home keeps the host toolchains" lists them; test-suite runs keep the session's own `HOME` and `TMPDIR`. The row of Success Metric 4 sets `CODEX_HOME` to a temporary directory, and its configuration file's bytes are compared before and after.
3. MUST reproduce Surface Transcripts 1, 2 and 3 of the TechSpec through the built product, every line and the exit code.
4. MUST cover Success Metrics 1, 2, 4, 5, 6 and 7 through the built product: `roundfix skills install --target project` in a repository with no authoring block and then with a Codex block whose only entry is `prd` at `high` (seven roles removed, as the TechSpec's Deviations from the PRD state); `roundfix doctor` with and without Codex Folder Trust; `roundfix phase model` and `roundfix phase fallback` for a Codex authoring phase and for `research` under Claude; Doctor and `roundfix update check` with no block and with one changed field; and `roundfix baseline update` with one differing profile and one differing authoring field, and with none.
5. MUST take Success Metric 3 from the committed Codex Role record, as the metric states, through the command of task_01 run with `-codex-version "$(codex --version)"`; it starts no Codex session, and a missing record, another version or a failing fact fails the row.
6. MUST check that the generated Codex Roles in this checkout carry their markers, that nothing under `.codex/` outside `.codex/agents/` changed against the Delivery Base, the merge base of the audited head with the default branch, and that `.roundfixrc.yml` and every Baseline asset are byte-identical to the Delivery Base.
7. MUST probe the high-risk inputs: an unmarked file at a generated path of each folder, `.codex/agents` as a symbolic link, an unknown harness under `skills.authoring`, each of `research` and `reader` under `codex` in separate declarations, and the shared usage-limit line.
8. MUST run the glossary check of `docs/agents/domain.md`: **Codex Role** and **Codex Folder Trust** are defined in `CONTEXT.md`, and **Authoring Model Declaration**, **Recommended Authoring Declaration**, **Author Subagent**, **Research Subagent**, **Authoring Fallback** and **Adopter Maintenance Path** describe what the Spec delivered.
9. MUST write the dated QA report in the Spec folder with each row's evidence.

## Subtasks

- [ ] Derive the QA matrix from the PRD and the Task evidence.
- [ ] Run the command rows through the built product under a fresh home.
- [ ] Reproduce the three Surface Transcripts.
- [ ] Take Success Metric 3 from the record.
- [ ] Probe the high-risk inputs and run the glossary check.
- [ ] Write the QA report.

## Acceptance Criteria

- [ ] Every Success Metric has a row with a verdict and evidence; Success Metric 3 cites the record and the result of the task_01 command on the Run machine.
- [ ] QA records both rejected Codex declarations. With valid configuration, `phase model` and `phase fallback` each refuse both Codex reading roles as API Contract 4 specifies, with no start instruction or fallback write. Inspect the installed files and reports before and after the partial declaration. No Codex reading role or reading fallback is generated, requested as missing or recommended. Claude retains both roles.
- [ ] The three Surface Transcripts match the TechSpec byte for byte through the built product.
- [ ] The user's Codex configuration, Project Config and every Baseline asset keep their bytes.

## Verification

- `newest="$(find 'docs/specs/0434-baseline-update-suggests-models-and-codex-authoring-agents/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → User Stories 1 to 7, Success Metrics 1 to 7.
- `_techspec.md` → Surface Transcripts 1, 2 and 3, Build Order 7, Deviations from the PRD.
- ADR-0499, ADR-0500.
