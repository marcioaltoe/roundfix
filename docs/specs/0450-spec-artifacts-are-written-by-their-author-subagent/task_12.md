---
task: task_12
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: pending
type: qa
complexity: high
---

# Task 12: Run the final QA gate

## Overview

Run the `qa-gate` skill after every implementation Task settles. Exercise the built product locally and report the two declared evidence gaps. Leave this repository's guard inactive.

## Requirements

1. MUST execute the `qa-gate` skill and write the dated QA report in this Spec folder. Keep `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset and launch no Claude Code session.
2. MUST rebuild `roundfix` from the candidate and reproduce Surface Transcripts 1, 2, 3 and 4 with that binary. Compare stdout and stderr line by line and check each exit code against the TechSpec. Run Transcripts 1 to 3 at the repository root. Run Surface Transcript 4 only in a disposable fixture repository declaring all four phases, after installing once there. Require the second installation to report `Authoring Write Guard: .claude/settings.json unchanged`.
3. MUST mark the actual headless Sonnet write matrix `blocked (declared: Success Metric 1)`. Cite the PRD's Unreachable Acceptance reason and owner. From 14 December 2026 BRT onward, the Supervisor checks all five session refusals and all five Author Subagent writes in a disposable repository. Use the available environment regardless of migration status and preserve ongoing Runs. Local hook calls cannot establish this result.
4. MUST prove Success Metric 2 with the built binary in a disposable fixture containing the Flow Command List, a person's permission rules and unrelated hooks. Compare bytes after the first installation, second installation and removal by reinstalling without the declaration. Require zero changes outside Roundfix's entry and exact restoration on removal.
5. MUST check the Doctor Command's `authoring-write-guard` line in a scratch repository for the present, missing, other-form and unreadable cases, and that a repository without a declaration prints no such line.
6. MUST check that the owned skills, the Baseline root block and this repository's guides state Core Features 2 to 6 and 22, and that no skill or guide tells a session with Author Subagents to write an Authoring Artifact itself.
7. MUST retain `blocked (declared: Success Metric 3)` with the PRD's existing reason and owner. The adopter's supervising session reads its Phase Record seven days after reinstall and reports the count to the maintainer.
8. MUST run the glossary check of `docs/agents/domain.md` for the terms this Spec added or changed: **Authoring Artifact**, **Authoring Write Guard**, **Author Subagent**, **Harness Permission File** and **Declared Skill Header**.
9. MUST keep the session's own `HOME` and `TMPDIR` for test suites. Run the built product under a fresh temporary `HOME`, passing through `GOMODCACHE` and `GOCACHE` read before the change. Those locations are the only exceptions to isolation from the real home directory.
10. MUST compare this repository's `.claude/settings.json` byte for byte with the Delivery Base, the merge base of the audited head with the default branch. Use that base for every repository byte invariant. Keep all installation and removal writes in disposable fixtures.
11. MUST check the indexed Run Exemption Proof record against Task 06's deferred status, command, candidate and owner. Confirm the hermetic checks pass and the opt-in test skips without opt-in. Reject any claim of live success or repository activation.
12. MUST audit the grant and changed paths and require every local row to pass. Apply normal QA settlement for a qualifying declared `partial` only. No failed, skipped or finding-blocked QA row qualifies. The expected opt-in test skip is evidence for the local check. Neither declaration excuses any other missing evidence. Use no QA Archive Override.

### Execution order and evidence checkpoints

Record each row separately in the dated report as you go. Capture the
command or source, expected result, observation and outcome for each.

1. Run `make build` in the audited Run Worktree. Use only the resulting
   `./bin/roundfix` for every public CLI row. Invoke it by absolute path
   in fixtures. Prepend its directory to `PATH` only for a fixture subprocess
   that needs to find that same binary. Record its `--version` line as
   `user_flow_binary`. Keep the seeded `auditing_binary` and `auditor_staleness`
   lines unchanged. Apply Requirement 9 throughout. Keep the live switch
   unset and launch no Claude Code session.
2. Run Transcripts 1–3 at the repository root with the TechSpec's Run Marker
   settings. In the disposable fixture, save the original settings, install
   once, then run Transcript 4 as the second install. Compare bytes outside
   the entry after each install. For each of the four transcripts, record
   separate full stdout and stderr comparisons, including empty streams,
   and the exit code.
3. Remove the fixture declaration, reinstall and compare all bytes with the
   original. Record each Doctor case, including silence without a declaration.
   Compare repository settings against the Delivery Base.
4. Check the five glossary definitions, search the skill and guide sources
   for conflicting instructions and audit changed paths against the grant.
   Follow `references/_index.md` to `run-exemption-proof.md`. Match Task 06's
   deferred verdict, owner, command and both source digests. Recheck probe
   settings and the Run Marker. Record both results and the expected opt-in
   skip without running the live command.
5. Finish every local row before deciding the verdict. Use only
   `blocked (declared: Success Metric 1)` and `blocked (declared: Success Metric 3)`
   as declared gaps, each with its own PRD reason and owner. Apply Requirement
   12 without an override.

## Subtasks

- [ ] Rebuild the product and compare all four transcripts.
- [ ] Verify the deferred record and both Unreachable Acceptance declarations.
- [ ] Prove Success Metric 2, check Doctor and compare the repository settings with the Delivery Base.
- [ ] Audit the texts and glossary and write the QA report.

## Acceptance Criteria

- [ ] The report gives evidence for every local row, including four full transcript comparisons, the settings comparisons and all Doctor cases.
- [ ] Both declared rows carry the exact labels, reasons and owners above. The report leaves both outcomes unproven and records any other gap under normal QA policy.

## Verification

- `newest="$(find 'docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals 1 to 5, User Stories 1 to 6, Success Metrics 1, 2 and 3, Unreachable Acceptance, Open Question 6, `## Glossary`.
- `_techspec.md` → Surface Transcripts 1 to 4, API Contracts 1, 2 and 3, Build Order 7, Testing Approach (Final QA in Task 12).
