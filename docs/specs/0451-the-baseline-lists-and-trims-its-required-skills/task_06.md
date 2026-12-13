---
task: task_06
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: completed
type: qa
complexity: high
---

# Task 06: Run the final QA gate

## Overview

Execute the `qa-gate` skill as this Spec's authored terminal gate, after every other Task settled. The gate proves through the built product that `roundfix baseline skills list` prints the Required Skills List in both formats and refuses an unknown one, that the release step stages the bytes the binary prints, that no Baseline module requires or dispatches any of the twenty-two skills, and that an adopter's update deletes nothing and leaves the Doctor Command ready. It writes the dated QA report in the Spec folder.

## Requirements

1. MUST execute the `qa-gate` skill and derive its QA matrix from the PRD's Goals, User Stories 1 to 5, Core Features 1 to 13 and the Success Metrics, and from the evidence of task_01 to task_05 and from the three new assertions in task_07.
2. MUST build the product once with `make build` at the audited Run Worktree root. From outside any repository, invoke that worktree's `./bin/roundfix` by absolute path to reproduce all five TechSpec Surface Transcripts. Compare stdout, stderr and exit code separately for Surface Transcript 1 (the JSON form), Surface Transcript 2 (the text form), Surface Transcript 3 (an unknown format), Surface Transcript 4 (the group without a command) and Surface Transcript 5 (the command's help), allowing only each transcript's declared elisions.
3. MUST prove through the built binary that the JSON form decodes with `schema` equal to `roundfix/baseline-required-skills/v1`, holds one entry per embedded module sorted by name with each module's skills sorted, encodes `external-triage` with `"skills": []`, prints the same bytes on two runs, and names none of the twenty-two skills of Core Feature 5.
4. MUST prove that the step `Stage the Required Skills List` of the release workflow precedes `Compare published packages` and `Publish to npm`, and that the tests task_03 added pass: the staged asset equals the binary's output, and a binary that fails or prints nothing fails the step and leaves no asset. The Upgrade Command selects the asset for no platform.
5. MUST prove, in a disposable adopter repository created under a fresh temporary directory, that `roundfix baseline update` offers none of the twenty-two as a Missing Required Skill, deletes no installed copy and no lock entry of them and lists none as retired, that the adopter's skill dispatch guide holds no entry for any of them, and that `roundfix doctor` reports the Repository Skill Set ready. A row that runs the built product uses a fresh temporary `HOME`; every command under it receives `GOMODCACHE` and `GOCACHE` read before `HOME` changes, the exception named by the qa-gate skill's section "A fresh home keeps the host toolchains". Test-suite runs keep the session's `HOME` and `TMPDIR`.
6. MUST prove that this repository's Baseline is current, that its skill dispatch guide holds no entry for `bubbletea` or `golang-lint`, and that its installed copies and lock entries of both are unchanged against the Delivery Base.
7. MUST prove that no Setup Snapshot, Vendored Skill, `skills-lock.json` entry, `CHANGELOG.md`, version file, tag or release changed against the Delivery Base, and that the Retired Skills set is unchanged.
8. MUST read the user guide of the Baseline Command and the Roundfix skill's Baseline reference for the `list` section and the adopters' passage of Core Feature 12, and the decision record 0496 with the amendments of ADR-0380 and ADR-0322, and check them against the PRD.
9. MUST check Q12–Q15 individually against Success Metrics 1 to 4 in the PRD's `## Unreachable Acceptance`. When the declared reason holds (the published release, the catalog's repository or an adopter's repository is needed), record `blocked (declared: Success Metric N)` with the matching number, reason and `satisfied-by` action. Count these rows in `rows_blocked_declared`. Handle Q11 separately using the current Pull Request fact and the QA skill's equivalent evidence for each control. When the prompt confirms no open Pull Request, name `Pull Request row` in provenance, record `blocked (environment: no open Pull Request)` and count it in `rows_blocked_environment`.
10. MUST run the glossary check of `docs/agents/domain.md`: the Required Skills List and the changed Retired Skill are defined in `CONTEXT.md`, and no other term the Spec coined, changed or dropped is left undefined.
11. MUST include task_08 in Q1. Preserve Daemon-seeded carried rows unchanged and run the rows marked for re-run. Plan separate pending observations with typed inputs for the new F1–F3 cases below, even when a related row was carried. Use earlier reports only for diagnosis. Record each new case from this Run before counting it as passed. Missing, skipped or unexercised cases cannot establish acceptance.

## QA recovery run order

Run `run_20261213T030557Z_6ff980ec8eba4ce4` (QA report `qa-report-2026-12-13-01.md`, commit `2fa2efa2`) hit a read-only filesystem at the default Go build cache `/home/dev/.cache/go-build` before the named Q2–Q4 tests ran. Q1 and Q5–Q9 remained incompletely verified. Q10 passed in that Run. Use this diagnostic only to triage the checks. Never copy, replay or cite earlier evidence, scripts or executables as proof for this Run. Task Carry-Forward proves none of these rows.

At the audited Run Worktree root, set `root=$(pwd -P)` and `rf="$root/bin/roundfix"`. Run `make build` once as in Requirement 2. The checking shell does not inherit the cache that Make selects. Immediately after the build, run the following once in that shell before any named `go test` or fresh `HOME` invocation.

```sh
GOMODCACHE=$(go env GOMODCACHE) &&
GOCACHE=$(mktemp -d "${TMPDIR:-/tmp}/roundfix-qa-go.XXXXXXXX") &&
test -w "$GOCACHE" &&
export GOMODCACHE GOCACHE &&
printf 'GOCACHE=%s\nGOMODCACHE=%s\n' "$GOCACHE" "$GOMODCACHE"
```

Run every focused `go test` in Q2–Q8 in that same shell with both variables exported. Keep the session's `HOME` and `TMPDIR` for tests. Pass the same writable `GOCACHE` and original `GOMODCACHE` to every `"$rf"` invocation, setting a fresh temporary `HOME` only for the command as in Requirement 5.

Exports do not persist across separate tool shells. In each new shell, prefix every `go test` and every `"$rf"` command with `GOCACHE='<printed scratch path>' GOMODCACHE='<printed module path>'`, substituting the two paths printed above. Never allocate another build cache or recompute either path under a fresh `HOME`.

If cache setup fails, record the diagnostic and continue independent checks without falling back to the read-only cache. Remove the scratch cache after the last check.

Use only `"$rf"` for every public CLI invocation, including from other directories. Never use a temporary binary, a binary from PATH or another Run's build. Preserve the seeded `auditing_binary` and `auditor_staleness`, record the exact `"$rf" --version` line as `user_flow_binary` and list `bin/roundfix` in `user_flow_executables`.

After the skill's preconditions and Q1 matrix setup, triage the named Q2–Q4 checks first. Record any failure or blocker and continue with the Q5 adopter fixture, its public flow and every other independent check before investigating further. No QA Archive Override is authorized.

For each row, save the command, stdout, stderr, exit, comparison and independent confirmation under `qa/evidence/<report name>/` and update the dated report immediately. For each focused test command below, retain verbose output and check exit 0 and a named `--- PASS:` for every selected test. A skip or empty selection proves nothing. Tests supplement the public flows.

### Q1 — open the matrix

Confirm the terminal node and completed dependencies. Expand Requirement 1 against the TechSpec Coverage Map, each implementation Task's criteria and Result, including all three task_07 assertions, and the skill's mandatory rows. Check coverage in both directions, including the outside-evidence source (Core Feature 6 quotes ADR-0350). Before executing rows, save the full pending matrix in the seeded report with provenance, expected observations and typed `inputs:` per row. Record the current Daemon-supplied repository Verification once as Q10 without rerunning it. Resolve `head` to the audited revision and `base` to its Delivery Base with `git merge-base "$head" "$default_branch_head"`. Check the mechanical audit against the grant and actual scope, using `git diff-tree --no-commit-id --name-only -r <commit>` for Task commits the skill requires auditing by hand.

### Q2 — reproduce all five transcripts

From an empty temporary directory outside any repository run each command separately. Give each Surface Transcript its own row. Compare both streams line by line with the matching TechSpec block, allowing only its declared elisions. Expect exits 0, 0, 2, 2 and 0 respectively, empty stderr on success and empty stdout on both usage errors.

```sh
"$rf" baseline skills list --format json
"$rf" baseline skills list
"$rf" baseline skills list --format xml
"$rf" baseline skills
"$rf" baseline skills list --help
```

For F1, also run `"$rf" baseline skills list --help --repo .` and `"$rf" baseline skills list --format xml --format json` separately there. Require exit 2 and empty stdout for each. Compare both stderr lines with the unexpected argument `"--repo"` diagnostic and the usage hint for the first case, and with Surface Transcript 3 for the second.

Confirm the default output equals explicit `--format text`. From the worktree root run the focused checks.

```sh
go test -count=1 -v ./internal/cli -run '^(TestBaselineSkillsListTranscriptJSONForm|TestBaselineSkillsListTranscriptTextForm|TestBaselineSkillsListTranscriptUnknownFormat|TestBaselineGroupUsageTranscripts|TestBaselineSkillsListTranscriptHelp)$'
go test -count=1 -v ./internal/cli -run '^TestBaselineSkillsListValidatesAllArguments$'
```

### Q3 — compare the entire list

Repeat Transcript 1 outside the repository and compare both saved stdout files with `cmp`. Decode the first and check Requirement 3 against every `internal/baseline/assets/modules/*.json` file's `id` and sorted direct `requiredSkills` (absent means an empty array). Match all 22 Core Feature 5 names as whole skills against both the output and `skillDispatch[].skill`. Expect zero matches. Compare the seven modules with the Delivery Base for the specified removals, retained entries and version increases.

```sh
go test -count=1 -v ./internal/cli -run '^TestBaselineSkillsListJSONEqualsTheCatalogList$'
go test -count=1 -v ./internal/baseline -run '^(TestRequiredSkillsListPairsEachModuleWithItsOwnSortedSkills|TestRequiredSkillsListEncodesAModuleWithoutSkillsAsAnEmptyList|TestTheRequiredSkillsListNamesNoneOfTheTwentyTwoSkills|TestTheRequiredSkillsCoverTheRenderedDispatch|TestEveryBaselineModuleVersionIsRecorded)$'
```

### Q4 — check staging and selection

In `.github/workflows/release.yml`, check that `Stage the Required Skills List` follows `Cross-compile and stage` immediately and precedes `Compare published packages` and `Publish to npm`. The `requiredSkillsHarness` cases must show exact JSON arguments and byte-preserving staging, then failure with no asset on nonzero exit or empty output. Expect no platform or checksum selection of the JSON asset.

```sh
go test -count=1 -v ./internal/verifyselect -run '^(TestTheReleaseVerifiesBeforeItBuildsOrPublishes|TestReleaseComparesPublishedPackagesAfterTheBuildAndBeforePublishing|TestTheReleaseRunsTheLinuxAmd64BinaryOnAnX64Runner|TestReleaseStagesTheRequiredSkillsListTheBinaryPrints|TestReleaseFailsWhenTheBinaryCannotPrintTheRequiredSkillsList|TestReleaseFailsWhenTheBinaryPrintsNoRequiredSkillsList)$'
go test -count=1 -v ./internal/cli -run '^TestSelectPlatformAssetResolvesReleaseNamingScheme$'
```

### Q5 — update a disposable adopter

Run `go test -count=1 -v ./internal/cli -run '^TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules$'`. For F2 require named passes for `absent` and `installed_and_locked` and each nested `approved_update`. Inspect the fixture to confirm both approvals reach `runBaselineUpdateSkillsStage` offline and assert its execution and verified result, preservation of the exact `golang-lint` tree and lock bytes or their absence, preview and Doctor readiness. A simulated skills stage cannot prove this. Run the independent public flow below with the audited binary.

For the public flow, set `adopter` to a new path under a fresh temporary directory. Run `git clone --no-hardlinks --no-checkout "$root" "$adopter"` and `git -C "$adopter" checkout --detach "$base"` to start with the prior adoption. Inventory installed copies and lock entries for the 22 names.

From that clone run `"$rf" baseline update --repo . --no-history --format json`. Capture the exit code and JSON together. The initial preview expects exit `3` with `state: plan_ready`. This pair means the plan awaits approval. Check the plan before applying it with `"$rf" baseline update --repo . --no-history --format json --yes` only in that clone.

Then run `"$rf" doctor` and preview again. Check `skills.missing`, `skills.retired`, `skills.deleted` and `docs/agents/skill-dispatch.md` for zero cut names. Compare the inventoried bytes and entries, look for `skills: ok` and confirm no further change. Record unrelated Doctor diagnostics separately.

### Q6 — check this repository without applying

At the audited root run `"$rf" baseline update --repo . --no-skills --no-history --format text` and `go test -count=1 -v -tags docscontract ./internal/cli -run '^TestBaselineUpdateSurfaceTranscriptThisRepositoryIsCurrent$'`. Expect `Baseline update: current` and `File changes: 0`. Check `docs/agents/skill-dispatch.md` for neither name in Requirement 6 and compare both installed trees and lock entries in Q7.

### Q7 — audit preserved scope

Inspect `git diff --name-status "$base" "$head"` and the worktree delta. Expect no changes under `internal/baseline/assets/setups/`, in any Vendored Skill under `.agents/skills/` (identify them from the base lock), or in `skills-lock.json`, `internal/baseline/retired_skills.go`, `CHANGELOG.md`, `internal/app/version.go` or `dist/npm/roundfix/package.json`. Confirm both Q6 trees exist at both revisions. Check `git tag --merged "$head" --no-merged "$base"` and the delivery record for no new tag or release. Run `go test -count=1 -v ./internal/baseline -run '^TestTheCutRetiresNoSkill$'` for all 22 names.

### Q8 — read the published guidance and decisions

For F3 read the adopter passage itself for the literal invocations `roundfix upgrade`, `roundfix baseline update` and `roundfix doctor`, in order, with preview and approval, readiness and a second preview planning no change. Record the passage as evidence. Command titles or matches elsewhere cannot satisfy this row.

Compare `List required skills` in `docs/user-guide/commands/baseline.md` with Q2–Q4 and the command in `.agents/skills/roundfix/references/baseline.md` and its mirror. Check the guide's `Skills the Baseline no longer requires` against Core Features 5 and 12, including optional manual removal. Read the decision record named in Requirement 8 and both `amended_by` entries and amendment notices in ADR-0380 and ADR-0322 for five of seven Inngest skills, seven of nine Python skills and no retirement. Run `go test -count=1 -v -tags docscontract ./internal/docscontract -run '^(TestEveryCommandIsNamedInTheRoundfixSkill|TestTheSkillCoverageMapIsCurrent)$'`.

### Q9 — check the glossary and close coverage

Run `grep -nA2 -E '^\*\*(Required Skills List|Retired Skill)\*\*:' CONTEXT.md`. Read both definitions against Core Feature 10 and the PRD Glossary. Reconcile every term touched by the diff with Requirement 10.

Finish the sweep of all nine groups before closing. Record any failure or proved blocker where it occurs and continue every independent check. Never declare Q1–Q9 unreachable or substitute Q10 for them. Account for Q11–Q15 under Requirement 9, reconcile coverage, evidence links and all three blocked counts, then derive the verdict from `qa-gate`. A skipped row precludes a qualifying partial.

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

## Invalidation

- Date: `2026-12-13`
- QA Report: `qa/qa-report-2026-12-13-02.md`
- Dependencies not completed: `task_08`
