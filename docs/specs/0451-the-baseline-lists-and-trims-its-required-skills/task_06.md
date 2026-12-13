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
11. MUST include task_08 and task_09 in Q1. Keep the round-1 identities F1a, F1b, F2 and F3. For Codex Pre-PR Review round 2 (2026-12-13), plan fresh observations R2F1a (absent), R2F1b (installed and locked), R2F2 (dispositions) and R2F3 (guide passage) even if related rows carry. Run the task_09 disk checks and both public adopter flows in Q5. Missing or skipped cases prove nothing.
12. MUST verify round-2 F2 (2026-12-13) in each new report. Preserve the Daemon-seeded `## Row carry-forward` section verbatim, including every prior ID, order and `Disposition` of `carried` or `re-run: <reason>`. Write current row outcomes solely in `## Results`. Keep seeded carried Results and their establishing citations unchanged. Execute every re-run and new row. Leave historical reports, evidence and Daemon-owned snapshots untouched.
13. MUST verify round-2 F3 (2026-12-13) by bounding each row's typed inputs to what it reads. The guide-only F3 check and its fresh R2F3 observation each depend solely on `docs/user-guide/commands/baseline.md`. Apply the Q1 input rules before execution and audit the declarations at closure.
14. MUST cover Codex Correction Review `cAcWTr` (2026-12-13, head `ff30fc5963d3de9b224dc97f411d2d1479d89161`) and task_10 in Q1. Check F1 (catalog inputs), F2 (Q4 and Q8 paths) and F3 (Delivery Base) before execution and at closure. In Q5 record fresh, distinct Results for F4 as CRF4a (absent) and CRF4b (installed and locked) and for F5 as CRF5 (named disk checks and isolated approvals). Use the same fresh captures for overlapping checks.
15. MUST include task_11 in Q1 and freshly verify Q8-F1 (2026-12-13, Run `run_20261213T072048Z_b055c9a82df801f0`, failed report `878fdb2d`) in Q8 on every audited head. Preserve that historical failure. Task Carry-Forward and earlier reviews supply no proof of the correction. Keep the current-head Correction Review obligation separate from QA.

## QA recovery run order

Run `run_20261213T030557Z_6ff980ec8eba4ce4` (QA report `qa-report-2026-12-13-01.md`, commit `2fa2efa2`) hit a read-only filesystem at the default Go build cache `/home/dev/.cache/go-build` before the named Q2–Q4 tests ran. Q1 and Q5–Q9 remained incompletely verified. Q10 passed in that Run. Use this diagnostic only to triage the checks. Never copy, replay or cite earlier evidence, scripts or executables as fresh proof. Task Carry-Forward proves none of these rows.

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

For each executed row, save the command, stdout, stderr, exit, comparison and independent confirmation under `qa/evidence/<report name>/` and update the dated report immediately. For each focused test command below, retain verbose output and check exit 0 and a named `--- PASS:` for every selected test. A skip or empty selection proves nothing. Tests supplement the public flows.

### Q1 — open the matrix

Save the original seeded disposition table for R2F2 comparison before updating the report. Confirm the terminal node and completed dependencies. Expand Requirement 1 against the TechSpec Coverage Map, every implementation Task's criteria and Result, including all three task_07 assertions, and the skill's mandatory rows. Check coverage in both directions, including Q16 (task_01's quoted Go documentation and Core Feature 6's ADR-0350 evidence). Resolve `head` to the audited revision and `base` to its Delivery Base with `git merge-base "$head" "$default_branch_head"`. Check the mechanical audit against the grant and actual scope, using `git diff-tree --no-commit-id --name-only -r <commit>` for Task commits the skill requires auditing by hand.

Plan re-runs and new rows as pending in the seeded report with provenance and expected observations. Follow Q2–Q9 for rows due to run. Count a validated seeded carry once without executing that row again. Start with re-runs. In Q2 keep F1a for the unexpected argument after help and F1b for the invalid format followed by a valid one. In Q5 keep F2 for the real skills stage. In Q8 keep F3 for the adopter passage. Never repurpose a prior ID.

Save the full matrix before execution. For every pending row declare one nonempty fenced YAML `inputs:` list under the matching `### <row-id>`. Give every input a supported `kind` and concrete `ref`. Use `repository_path` for the actual files read, including compiled sources, embedded assets, test inputs and module manifests where applicable. Use exact paths or narrowly bounded patterns covering only those files. Check that each matches. No bracket expressions (the matcher reads them literally), recursive wildcards, repository-wide globs, report or evidence output trees. Split unrelated checks. Never expand inputs after observation.

For Correction Review F1, derive compiled and embedded inputs from `go list -deps -json ./cmd/roundfix` and the relevant test packages with their build tags. For Q2a, Q2b, Q3 and every other observation using the validated catalog, include every shipped `EmbedFiles` entry from `go list -json ./internal/baseline`, relative to that package under `internal/baseline/`, including `internal/baseline/assets/templates/index.json`. Check coverage against the actual build. Binary-dependent rows may also use the exact audited Delivery Base to head `commit_range` to force fresh observation across candidate or base changes. Retain the scoped source inputs.

Check each seeded carry against the establishing inputs and the actual dependencies at both revisions. If any input is unproven or changed, preserve the seed and plan a distinct fresh row for that observation. Only the fresh result can establish the claim. Never rely on a prior catalog pass across an unvalidated change.

Use `commit_range` for actual Task commit, authorization and changed-scope comparisons. Record the Daemon's current Q10 once with exact provenance `repository Verification` and the audited change range for that verification. Do not rerun it. Use `Pull Request row` for Q11 and `live_service` for live state. Use `external_repository` for another repository and `elapsed_time` for a time window where applicable. Keep the current Pull Request fact and assess approval, checks and status, unresolved threads, Merge-Ready acceptance and review-artifact ancestry separately against the claimed head. Record missing evidence explicitly. Never infer absence from an unresolved lookup.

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

For Correction Review F2, declare the workflow and actual implementation, harness, selection and build inputs. Q4 reads no ADR.

In `.github/workflows/release.yml`, check that `Stage the Required Skills List` follows `Cross-compile and stage` immediately and precedes `Compare published packages` and `Publish to npm`. The `requiredSkillsHarness` cases must show exact JSON arguments and byte-preserving staging, then failure with no asset on nonzero exit or empty output. Expect no platform or checksum selection of the JSON asset.

```sh
go test -count=1 -v ./internal/verifyselect -run '^(TestTheReleaseVerifiesBeforeItBuildsOrPublishes|TestReleaseComparesPublishedPackagesAfterTheBuildAndBeforePublishing|TestTheReleaseRunsTheLinuxAmd64BinaryOnAnX64Runner|TestReleaseStagesTheRequiredSkillsListTheBinaryPrints|TestReleaseFailsWhenTheBinaryCannotPrintTheRequiredSkillsList|TestReleaseFailsWhenTheBinaryPrintsNoRequiredSkillsList)$'
go test -count=1 -v ./internal/cli -run '^TestSelectPlatformAssetResolvesReleaseNamingScheme$'
```

### Q5 — update two disposable adopters

Run `go test -count=1 -v ./internal/cli -run '^TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules$'`. Require named passes for the parent, `absent` and `installed_and_locked`, both nested `after_owned_hashes` and `approved_update` checks, `absent/absent_on_disk` and `installed_and_locked/installed_on_disk`. Retain the verbose output for R2F1a and R2F1b.

For CRF5, inspect `internal/cli/baseline_update_skills_that_left_test.go` alongside the full run. Confirm the named callback owns final validation, failure stops that variant before preview and only a skipped callback triggers the parent fallback. Confirm each variant tracks callback entry and checks the final state exactly once. Check both parent guards and require a named `approved_update` pass in each separate selection with the sibling checks excluded.

```sh
go test -count=1 -v ./internal/cli -run '^TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules$/^absent$/^approved_update$'
go test -count=1 -v ./internal/cli -run '^TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules$/^installed_and_locked$/^approved_update$'
```

Trace the fixture from owned entries through `baseline.RecordInstalledOwnedSkills` and the fresh absence check before optional insertion. Confirm that the final decode reads the very bytes saved as `beforeLock` from disk and checks no directory, file or key in R2F1a and exact file contents and complete expected hash entry in R2F1b. Verify that preview makes no stage call and both digest approvals reach `runBaselineUpdateSkillsStage` once offline with verified results. Check full lock and tree equality against those original snapshots after each operation and Doctor readiness in both variants.

For Correction Review F3, each of Q5, R2F1a, R2F1b and any other public fixture row (including CRF4a and CRF4b) must declare `kind: commit_range` with `ref` equal to the two full audited SHAs in `$base..$head` order, expanded before execution. Re-observe both flows every pass. After detached checkout and before fixture changes, verify that each clone's HEAD equals Q1's selected Delivery Base.

Independently exercise the audited binary in two disposable adopters. For each, set `adopter` to a new path under a fresh temporary directory. Run `git clone --no-hardlinks --no-checkout "$root" "$adopter"` and `git -C "$adopter" checkout --detach "$base"`. Keep the installed and locked base copy for R2F1b. Prepare R2F1a without the optional `golang-lint` tree, harness entry or lock key only in its disposable fixture. Leave required skills intact. Commit the absent fixture preparation in that disposable clone with a fixture-local Git identity to start preview from a clean tree. Before preview, read the filesystem and decode the lock independently to prove each state. Inventory all 22 names, their installed bytes and full entries, including absences.

For CRF4a and CRF4b, independently record existence and type with `lstat` for `golang-lint` under each of `.agents/skills`, `.claude/skills` and `.codex/skills` before preview, after preview, after approval and after the converged preview. In CRF4a require missing paths throughout. Even an empty directory or dangling link fails. In CRF4b verify the installed directory and preserve each harness path's base state, including any absent path. Only a missing path proves absence. File and lock equality cannot prove directory state.

From each clone run `"$rf" baseline update --repo . --no-history --format json`. Require exit 3, `state: plan_ready` and a nonempty `planDigest`. Review the plan before applying it only in that clone with `"$rf" baseline update --repo . --no-history --format json --yes`. Require exit 0, `approvedPlanDigest` equal to that clone's preview digest and a verified skills stage.

Re-read and compare the inventory after preview and after approval. Require zero cut names in `skills.missing`, `skills.retired`, `skills.deleted` and the updated dispatch guide. Run `"$rf" doctor` for `skills: ok`, record unrelated diagnostics separately and preview again for exit 0, `current` and no file changes. Keep separate captures for each state.

### Q6 — check this repository without applying

At the audited root run `"$rf" baseline update --repo . --no-skills --no-history --format text` and `go test -count=1 -v -tags docscontract ./internal/cli -run '^TestBaselineUpdateSurfaceTranscriptThisRepositoryIsCurrent$'`. Expect `Baseline update: current` and `File changes: 0`. Check `docs/agents/skill-dispatch.md` for neither name in Requirement 6 and compare both installed trees and lock entries in Q7.

### Q7 — audit preserved scope

Inspect `git diff --name-status "$base" "$head"` and the worktree delta. Expect no changes under `internal/baseline/assets/setups/`, in any Vendored Skill under `.agents/skills/` (identify them from the base lock), or in `skills-lock.json`, `internal/baseline/retired_skills.go`, `CHANGELOG.md`, `internal/app/version.go` or `dist/npm/roundfix/package.json`. Confirm both Q6 trees exist at both revisions. Check `git tag --merged "$head" --no-merged "$base"` and the delivery record for no new tag or release. Run `go test -count=1 -v ./internal/baseline -run '^TestTheCutRetiresNoSkill$'` for all 22 names.

### Q8 — read the published guidance and decisions

For R2F3 and any re-run of F3 use exactly one input per row.

```yaml
inputs:
  - kind: repository_path
    ref: docs/user-guide/commands/baseline.md
```

Read only the adopter passage for the literal invocations `roundfix upgrade`, `roundfix baseline update` and `roundfix doctor`, in order, with preview and approval, readiness and a second preview planning no change. Record the passage as evidence. Command titles or matches elsewhere cannot satisfy this row. Keep the broader Q8 comparisons separate.

For Correction Review F2, declare Q8's guide, both skill references, actual code and contract inputs, and exactly these three ADR paths.

- `docs/adr/0322-a-python-profile-imports-the-published-upstream-python-preset.md`
- `docs/adr/0380-a-skill-the-catalog-replaces-is-followed-to-its-replacements-and-retired.md`
- `docs/adr/0496-the-baseline-stops-requiring-twenty-two-unused-skills-without-retiring-them.md`

For Q8-F1, plan fresh Q8 evidence before execution. If Q8 is seeded carried, retain it verbatim and use a distinct fresh row for this comparison. Declare the expanded `$base..$head` as a `commit_range` and the actual `repository_path` inputs under Q1, including the audited build and catalog inputs, `internal/baseline/assets/modules/backend.json`, `internal/baseline/retired_skills.go`, `docs/user-guide/commands/baseline.md`, `.agents/skills/roundfix/references/baseline.md`, `skills/roundfix/references/baseline.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md` and `skills/testdata/owned-skill-versions.json`. Declare the files searched for stale claims and the Task file, PRD, TechSpec and workflow where read. Bind the tests to their actual sources, dependencies and embedded files under Q1. Include the docscontract tag for the documentation tests, all guide pages and skill references they read, config and CLI sources, `docs/references/skill-coverage.json` and `docs/references/behavior-surfaces.json`. Declare each read on the row that makes it. Keep F3 and R2F3 guide-only.

Run `"$rf" baseline skills list --format json` outside any repository under Requirement 5. Save exact stdout, stderr and exit. Require exit 0, empty stderr, the schema in Requirement 3 and exactly one `backend` module. Filter its skills to the original `inngest` and all `inngest-*` names. In output order require exactly `["inngest-cli","inngest-durable-functions","inngest-events","inngest-flow-control","inngest-steps"]`. Compare independently with the same selection from the module's sorted direct requirements. Of the original and its seven replacements, only `inngest` belongs to the Retired Skills set. Neither `inngest-middleware` nor `inngest-setup` is required or retired.

Capture each reference's command and retirement passage alongside the guide's. Require `roundfix baseline skills list` and the guide's exact sentence distinguishing seven catalog replacements from five backend requirements in both copies. Repeat the search for contradictory wording across live guides and both skill trees. Save each source and mirror path and SHA-256, compare bytes for each pair, and check both version fields against the Roundfix history. Audit the task_11 commit against its parent for one recorder increment and preserved history. Apart from the Daemon’s Task record, require exactly the five paths in task_11 and only the changes it allows. Run `go test -count=1 -v ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$'` without recording to validate the folder digest. Missing commands, stale claims or drift fail the observation even when the copies agree.

Compare `List required skills` in `docs/user-guide/commands/baseline.md` with Q2–Q4 and the command in `.agents/skills/roundfix/references/baseline.md` and its mirror. Check the guide's `Skills the Baseline no longer requires` against Core Features 5 and 12, including optional manual removal. Read the decision record named in Requirement 8 and both `amended_by` entries and amendment notices in ADR-0380 and ADR-0322 for five of seven Inngest skills, seven of nine Python skills and no retirement. Run `go test -count=1 -v -tags docscontract ./internal/docscontract -run '^(TestEveryCommandIsNamedInTheRoundfixSkill|TestTheSkillCoverageMapIsCurrent)$'`.

### Q9 — check the glossary and close coverage

Run `grep -nA2 -E '^\*\*(Required Skills List|Retired Skill)\*\*:' CONTEXT.md`. Read both definitions against Core Feature 10 and the PRD Glossary. Reconcile every term touched by the diff with Requirement 10.

For R2F2 compare the final disposition table byte for byte with the seed. Reconcile every prior ID with exactly one Result. Check each carried citation against the establishing pass, head, unchanged inputs and available evidence. Compare the establishing and audited revisions using a `commit_range` input. Check each re-run against fresh evidence regardless of the prior outcome. Verify that every new pass has this Run's evidence, every link resolves and the inputs match the actual reads, including the single guide ref. Record discrepancies as failures. Never promote a row to carried or write `evidence_snapshots` yourself.

Finish the sweep of all nine groups before closing. Record any failure or proved blocker where it occurs and continue every independent check. Never declare Q1–Q9 unreachable or substitute Q10 for them. Account for Q11–Q15 under Requirement 9, reconcile coverage, evidence links and all three blocked counts, then derive the verdict from `qa-gate`. A skipped row precludes a qualifying partial.

## Subtasks

- [ ] Derive the QA matrix and build the product.
- [ ] Reproduce the five Surface Transcripts and the list's properties.
- [ ] Prove the release step and the asset's selection.
- [ ] Prove the adopter's update, the Doctor Command and this repository's Baseline.
- [ ] Read the documents and run the glossary check.
- [ ] Write the dated QA report.

## Acceptance Criteria

- [ ] Each pass has fresh evidence or a validated seeded carry. The original dispositions remain intact and R2F1a, R2F1b, R2F2 and R2F3 have distinct Results.
- [ ] Q11 retains all five controls and Q12–Q15 retain the four declared post-release criteria. Every block has its reason and matching count.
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

## Invalidation

- Date: `2026-12-13`
- QA Report: `qa/qa-report-2026-12-13-03.md`
- Dependencies not completed: `task_09`

## Invalidation

- Date: `2026-12-13`
- QA Report: `qa/qa-report-2026-12-13-04.md`
- Dependencies not completed: `task_10`
