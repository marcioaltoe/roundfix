---
spec: 0451-the-baseline-lists-and-trims-its-required-skills
prd: _prd.md
created: 2026-12-11
---

# The Context-Driven Baseline lists and trims its required skills — Technical Spec

## Executive Summary

The Required Skills List is built from the embedded catalog by one small function, printed by a new `list` command of `roundfix baseline skills`, and staged as a release asset by one new step of the release job that runs the binary the job just built. The cut is an edit of seven module files with the records and derived files the repository already regenerates by command. No new package, seam or dependency is added. The main trade-off: the release step runs the `linux-amd64` binary on the job's Linux runner and treats its output as the output of every platform's binary, instead of comparing the five binaries, because all five embed the same modules from one commit. A second trade-off: the two tests whose names say the `backend` module takes seven Inngest skills are renamed. The grant covers the resulting update to the governed `docs/references/coverage-record.json`. Keeping names that state a false count was the alternative.

## Project Constraints

- Identifier strategy: applicable — the only identifier is `roundfix/baseline-required-skills/v1`, held in one Go constant and carried under the key `schema`. A module is named by the `id` its file carries, which the catalog loader already requires to equal the file's basename. Source: `docs/agents/domain.md`, `docs/agents/cli.md`.
- Authentication and HTTP: not applicable — the command reads only the embedded catalog and opens no connection, and the release step runs a local binary and writes a local file that the existing upload takes. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — the design follows ADR-0495: "Each release publishes the same bytes as the asset". It changes ADR-0380: "Requiring only some of the seven: rejected, because the catalog's setup". It changes ADR-0322: "The module requires the nine Python skills of". It keeps ADR-0350: "Nothing outside the Retired Skills set is ever deleted." It keeps ADR-0191: "Roundfix never deletes an installed skill tree." It keeps ADR-0448: "For every Skill Activation, each skill of its bundle is in the". It follows ADR-0250: "A Baseline module's version names one content, and the record step". It keeps ADR-0031: "The same workflow uploads the binaries as GitHub Release assets, keeping the Upgrade Command's existing channel fed." Five more records cite ADR-0191 or ADR-0350 and are listed only to record that they do not apply, each for the reason its line under `## ADR Alternatives` gives. ADR-0204: "A later composition is one snapshot declaration and one profile." ADR-0206: "A skill removed without a named replacement is still dropped and never followed by a similar name or purpose". ADR-0360: "The Catalog Skill Bump is the only writer." ADR-0364: "A required external skill is checked only for presence." ADR-0393: "accept the numbers 1 and 2". Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: applicable — the maintainer expressly authorized the Governed Path changes on 2026-12-11 at 13:05 BRT. DECISÃO DE MARCIO in ai-memory message `01a265da-211a-7353-9adb-54aa27b33e24` answered request `01a26599-9dbb-7be0-b53e-693ffafd1161` with “Autorizar as duas (Recomendado)”, as relayed by the Praetor. The approved record grants `implement`, `commit`, `push`, `pull_request` and `merge`. Its Sanctioned regeneration section grants seven commands, each limited to its listed outputs on derived files. Release and tagging remain outside the grant. The overlay probe at `ce16b100` confirmed all sixteen Governed Paths. Express maintainer authorization is recorded in [the approved authorization record](_authorization.md). Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`. Bounded files: `.github/workflows/release.yml`, `internal/baseline/assets/modules/backend.json`, `internal/baseline/assets/modules/frontend.json`, `internal/baseline/assets/modules/go.json`, `internal/baseline/assets/modules/python.json`, `internal/baseline/assets/modules/rust.json`, `internal/baseline/assets/modules/tui-surface.json`, `internal/baseline/assets/modules/typescript.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/skill-dispatch.md`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/baseline.md`, `docs/agents/skill-dispatch.md`, `docs/agents/setup-context.json`, `docs/references/coverage-record.json`.

## System Architecture

Four existing areas change; nothing new is structural.

- **Catalog** (`internal/baseline`). `Catalog.RequiredSkillsList()` joins two existing readers, `ModuleIDs()` and `RequiredSkills()`, into the document. The second already reads one module's own requirement, as `internal/baseline/catalog.go` says: "It does not add modules' dependencies implicitly." The embedded catalog is parsed once per process and cached.
- **Baseline Command** (`internal/cli`). The `skills` case of `runBaselineCommand` in `internal/cli/baseline_profile.go` gains `list`, handled by `runBaselineSkillsList` in a new file. Help lives in `internal/cli/cli.go`: the root usage text is the registry the documentation tests read, so the command is added there, in the `baseline` usage, and as its own `commandUsage` case.
- **Release job** (`.github/workflows/release.yml`). One step, `Stage the Required Skills List`, sits between `Cross-compile and stage` and `Compare published packages`. The first step that publishes anything is `Publish to npm`; `GitHub Release` follows it and uploads `release-assets/*` by glob, so a file staged there is uploaded with no other change.
- **Modules** (`internal/baseline/assets/modules`). Seven files lose entries of `requiredSkills` and `skillDispatch`. The Module Version Record, the catalog digests, the plan goldens, one formatter golden with its digest pin, and this repository's own two Baseline files follow by command.

## Implementation Design

### Interfaces

```go
// internal/baseline/required_skills_list.go
const RequiredSkillsListSchema = "roundfix/baseline-required-skills/v1"

type RequiredSkillsList struct {
	Schema  string                 `json:"schema"`
	Modules []RequiredSkillsModule `json:"modules"`
}

type RequiredSkillsModule struct {
	Module string   `json:"module"`
	Skills []string `json:"skills"`
}

func (c *Catalog) RequiredSkillsList() (RequiredSkillsList, error)
```

```go
// internal/cli/baseline_skills_list.go
func runBaselineSkillsList(ctx context.Context, args []string, stdout, stderr io.Writer) int
```

```yaml
- name: Stage the Required Skills List
  if: ${{ github.event_name == 'push' }}
  run: |
    set -euo pipefail
    list="$RUNNER_TEMP/baseline-required-skills.json"
    ./release-assets/roundfix-linux-amd64 baseline skills list --format json > "$list"
    test -s "$list"
    mv "$list" release-assets/baseline-required-skills.json
```

Invariants:

```text
1. The list holds one entry per embedded module, in the order of ModuleIDs().
2. An entry's skills are that module's own requiredSkills, sorted, without the skills of a module it depends on.
3. A module that requires no skill encodes "skills": [], never null.
4. The JSON form is two-space indented with one trailing newline, keys in the order schema, modules, module, skills; two runs print the same bytes.
5. The command takes no --repo, checks no repository, reads no environment, opens no connection and writes no file.
6. A usage error exits 2 and leaves stdout empty.
7. The asset holds the bytes the staged linux-amd64 binary printed, and its step precedes Publish to npm.
8. None of the twenty-two skills joins RetiredSkills(); no Setup Snapshot, Vendored Skill or lock entry changes.
9. No bash-fenced line that begins `roundfix baseline skills list` enters a document the published-example test scans.
```

### Data Models

- **Required Skills List**: the document of API Contract 2. It is computed on each call and stored nowhere in the repository.
- **Module file**: `requiredSkills` and `skillDispatch` lose the entries Core Feature 5 names. Each dispatch entry holds its trigger inline, so no trigger is orphaned. `version` rises to the next free number; versions are sequential integers that the record step chooses.
- **Module Version Record** (`internal/baseline/module-versions.json`): gains one version and digest for each of the seven modules.
- **Coverage record** (`docs/references/coverage-record.json`): two test names change. The record command rewrites the whole record for its three platforms and also adds every test not yet recorded.

### API Contracts

1. API Contract: `roundfix baseline skills list [--format <text|json>]`. Input: `--format`, default `text`; `--help` and `-h`. Output: the list on stdout and exit 0. The text form reuses `printBaselineProfileList`: a module prints `<module>:` and one `  - <skill>` line per skill, and a module without skills prints `<module>: none`. Failures: any other argument, a missing or unknown `--format` value: two lines on stderr, nothing on stdout, exit 2; a failed write of stdout: one line on stderr, exit 1.
2. API Contract: the document `roundfix/baseline-required-skills/v1`. Fields: `schema` (the identifier) and `modules`, each with `module` (the module's `id`) and `skills`. Ordering and encoding as invariants 1 to 4. It is written with the encoder the other JSON outputs of the group use, so a reader must parse it as JSON and not match it against the compact line that ADR-0495 shows as the shape.
3. API Contract: the release asset `baseline-required-skills.json`. Produced by the step sketched above, only on a tag push, as the build is. It fails the job when the binary exits non-zero or prints nothing, and the file reaches `release-assets/` only after both checks. The name holds no operating-system or architecture token and neither `checksum` nor `sha256`, so the Upgrade Command selects it neither as a binary nor as a checksum.
4. API Contract: the usage error of `roundfix baseline skills` without a command, or with an unknown one, becomes `baseline skills requires the restore, reconcile or list command`. The `skills` line of the group help names the third purpose.

### Surface Transcripts

1. Surface Transcript: the JSON form.

   ```transcript
   $ roundfix baseline skills list --format json
   stdout:
   {
     "schema": "roundfix/baseline-required-skills/v1",
     "modules": [
       {
         "module": "autonomous-work",
         "skills": [
   ...
       {
         "module": "external-triage",
         "skills": []
       },
   ...
     ]
   }
   stderr:
   exit: 0
   ```

2. Surface Transcript: the text form.

   ```transcript
   $ roundfix baseline skills list
   stdout:
   autonomous-work:
     - <skill>
   ...
   external-triage: none
   ...
   stderr:
   exit: 0
   ```

3. Surface Transcript: an unknown format.

   ```transcript
   $ roundfix baseline skills list --format xml
   stdout:
   stderr:
   roundfix: unsupported --format "xml"; use text or json
   Run 'roundfix baseline skills list --help' for usage.
   exit: 2
   ```

4. Surface Transcript: the group without a command.

   ```transcript
   $ roundfix baseline skills
   stdout:
   stderr:
   roundfix: baseline skills requires the restore, reconcile or list command
   Run 'roundfix baseline skills --help' for usage.
   exit: 2
   ```

5. Surface Transcript: the command's help.

   ```transcript
   $ roundfix baseline skills list --help
   stdout:
   Usage:
     roundfix baseline skills list [--format <text|json>]
   ...
   stderr:
   exit: 0
   ```

The command does not exist yet, so these blocks state the contract instead of copying a run. Transcript 4 was copied from a run of Roundfix 0.157.0 and changed only in the command names.

## Coverage Map

- Goal 1, Story 1 → `Catalog.RequiredSkillsList`, `runBaselineSkillsList`, the release step.
- Goal 2, Story 2 → the release step and its harness test; invariants 4 and 7.
- Goal 3, Stories 3 and 5 → the trim of the seven module files and the derived formatter golden.
- Goal 4, Story 4 → invariant 8, the command-level test of Build Order step 5, the guide passage of step 6.
- Core Feature 1 → `Catalog.RequiredSkillsList`, `runBaselineSkillsList`; invariant 5.
- Core Feature 2 → API Contract 2; invariants 1 to 4; Surface Transcript 1.
- Core Feature 3 → API Contracts 1 and 4; Surface Transcripts 2 to 5; the three usage texts in `internal/cli/cli.go`.
- Core Feature 4 → API Contract 3; the release step; `TestSelectPlatformAssetResolvesReleaseNamingScheme`.
- Core Feature 5 → the trim; the seven test files of Testing Approach.
- Core Feature 6 → no production change: the Retired Skills set, the update preview and the Doctor Command already read only the required skills. One new command-level test proves it.
- Core Feature 7 → the trim of `skillDispatch`; the formatter golden; `TestThePythonProfileRendersThePythonGuide`.
- Core Feature 8 → the module record command.
- Core Feature 9 → the decision record numbered 0496 and the amendments of ADR-0380 and ADR-0322, in Build Order step 4.
- Core Feature 10 → `CONTEXT.md`: the Required Skills List in step 2, Retired Skill in step 6.
- Core Feature 11 → `docs/user-guide/commands/baseline.md`, `.agents/skills/roundfix/references/baseline.md` and its mirror, `docs/references/skill-coverage.json`, `docs/references/behavior-surfaces.json`.
- Core Feature 12 → the guide passage of step 6.
- Core Feature 13 → the Managed Refresh of step 4; `TestBaselineUpdateSurfaceTranscriptThisRepositoryIsCurrent`.
- Success Metric 1 → the release step, whose harness test proves the asset equals the binary's output, and the test that the list names none of the twenty-two. The comparison on the published release is outside a Run.
- Success Metric 2 → `runBaselineSkillsList` at this Spec's merged commit, which prints the list the catalog's maintainer checks. The catalog's message is outside a Run.
- Success Metric 3 → the command-level test of Build Order step 5. The adopters' update reports are outside a Run.
- Success Metric 4 → no component: it is a count taken 30 days after the release.

The PRD's `## Unreachable Acceptance` names the supervising session as the owner of the evidence for all four.

Deviations from the PRD: None.

## Absence Evidence

1. The `list` command of `roundfix baseline skills` — command: `rg -n 'baseline skills list' internal cmd skills .agents/skills/roundfix docs/user-guide .github README.md`; result: no match. The `skills` case of `internal/cli/baseline_profile.go` dispatches only `restore` and `reconcile`.
2. `Catalog.RequiredSkillsList` and its two types — command: `rg -n 'RequiredSkillsList|baseline-required-skills' internal cmd skills .github dist Makefile`; result: no match. The behavior was searched too, with `rg -n 'ModuleIDs\(\)' internal cmd --glob '!*_test.go'`: the only callers are three loops of `internal/baseline/catalog_validate.go` and one summary in `internal/baseline/catalog.go`, and none pairs a module with its required skills for output.
3. The release step and the asset — command: `rg -n 'release-assets' .github/workflows/release.yml`; result: three lines, which create the folder, copy each binary and upload the folder. No step runs a built binary and none writes a file that is not a binary.

## ADR Alternatives

- ADR-0495: the design takes none of its rejected alternatives. The key is `schema`, the list comes from the binary and not from the source tree, and no copy is committed. Its consequence is met as written: "The release job gains one step, and a release publishes one asset that is not a binary".
- ADR-0380: the design takes the alternative it rejected, requiring only some of the seven Inngest skills. The maintainer decided it on 2026-12-11, as the third entry of the PRD's `## Decisions` records, so no Rule Challenge was put. Step 4 amends the record through the lifecycle of `docs/agents/docs-layout.md`.
- ADR-0322: none of its rejected alternatives is taken; the setup stays the upstream preset imported by name. Only its sentence that the module requires nine Python skills changes, by the same decision of the maintainer, and step 4 amends it.
- ADR-0350: the design takes neither rejected alternative. It deletes no copy and adds no skill to the Retired Skills, so the deletion that record governs never runs for the twenty-two.
- ADR-0191: the design stays inside it. No Setup Snapshot is written and no installed skill tree is deleted.
- ADR-0448: the design takes none of its rejected alternatives. None of the twenty-two is in a bundle of `internal/baseline/assets/skill-activations.json`, so every owner still requires its whole bundle.
- ADR-0250: the design takes none of its rejected alternatives. The record step chooses the seven versions and runs before `make baseline-digests`, which does not run it; the coverage record is rewritten for every platform by its own command.
- ADR-0031: the design keeps its channel. The asset is added to the same upload, and Homebrew, which that record deferred, is not involved.
- ADR-0204: not applicable — no setup is composed and no profile is added or changed; the composed snapshots keep listing what their components list.
- ADR-0206: not applicable — the catalog removed none of the twenty-two. The Baseline stops requiring them while the catalog and the Setup Snapshots keep them, so nothing is dropped or followed.
- ADR-0360: not applicable — this Spec runs no Catalog Skill Bump and writes no Vendored Skill, lock entry or Setup Snapshot. The pin of the release is outside it, as the PRD's Non-Goals say.
- ADR-0364: not applicable — it decides how a required skill is checked, and the twenty-two stop being required. The check of the skills that stay is unchanged.
- ADR-0393: not applicable — the design reads and writes no `skills-lock.json`.

## Integration Points

- **GitHub Actions release job**: one step added to the existing job; no new job, action, permission or secret.
- **Release upload**: the existing `gh release create` call uploads the asset through its glob. The call creates a draft, uploads and then publishes, and these are not atomic, which is one more reason to produce the list before any publishing step.
- **Upstream catalog repository**: the reader of the asset. Nothing in this Spec calls it.
- **Upgrade Command**: reads the asset names of a release; covered by API Contract 3.

## Testing Approach

No new seam. Each test attaches to one that exists.

- **Builder** (`internal/baseline`): for every module, the entry equals the raw `requiredSkills` that `Catalog.Module` returns, sorted, which proves invariants 1 and 2 against the files and not against the function under test; a module without skills yields a non-nil empty list.
- **Command** (`internal/cli`): in-process through `runCLI`, with `setCommandEnvironmentForTest` on two temporary directories so the run sits outside any repository, as `baseline_group_usage_test.go` does. The tests assert the fixed head and tail of the JSON form, `"skills": []` for `external-triage`, equal bytes on two runs, the decoded document against the builder, and Surface Transcripts 2 to 5. No golden of the whole list is kept: it would change with every later change of a required skill. `command_help_test.go` and `baseline_group_usage_test.go` change where they pin the old usage error.
- **Release step** (`internal/verifyselect`): `wantOrder` in `verifying_runner_test.go` gains the step, and the adjacency check in `release_workflow_compare_test.go` takes the new step as the predecessor of the comparison. New cases run the step through the existing harness with an executable stub at `release-assets/roundfix-linux-amd64`: the asset equals the stub's output; a stub that exits 1 fails the step and leaves no asset; a stub that prints nothing fails the step. One assertion pins `runs-on: ubuntu-latest` beside the binary's name.
- **Upgrade Command**: `TestSelectPlatformAssetResolvesReleaseNamingScheme` gains the asset in its list and a case that no platform selects it.
- **The cut**: seven test files change with the modules. The renamed tests in `inngest_skills_test.go` and `baseline_update_inngest_migration_test.go` assert five of seven. `python_profile_test.go`, `skill_dispatch_review_test.go`, `person_only_skill_test.go` and `doctor_test.go` drop the skills that left. `catalog_activation_requirement_test.go` holds the required-skill count of each built-in profile, read as 41, 105, 38, 34 and 95 and computed to become 39, 89, 36, 31 and 80; the Task recomputes them.

  In step 5, two new catalog tests verify that the list and rendered dispatch exclude all twenty-two and that none joins the Retired Skills. The command-level test beside `baseline_update_missing_skills_test.go` checks the preview with the skill absent and the approved update with the skill installed and locked. The preview offers no Missing Required Skill, the update preserves the copy and lock entry and lists nothing as retired, and the Doctor Command reports the Repository Skill Set ready in both cases.
- Tests that read a Setup Snapshot or the lock (`upstream_skill_names_test.go`, `python_setup_test.go`, `skills/repository_test.go`, `skills/baseline_skill_contract_test.go`) must pass unchanged; a change there means the Task wrote what only the Catalog Skill Bump may write.

## Build Order

1. `Catalog.RequiredSkillsList` with its types, constant and test. It touches no Governed Path. It is small; `write-tasks` decides whether it earns its own Task or joins step 2.
2. The `list` command (depends on: 1): the handler, the dispatch and the new usage error, the three help texts, the command tests and the two tests that pin the old error. The documentation tests bind the same change to its documents, so this step also writes the synopsis and the section of `docs/user-guide/commands/baseline.md`, the passage of `.agents/skills/roundfix/references/baseline.md`, the entry `command baseline skills list` of `docs/references/skill-coverage.json` by hand, and the Required Skills List in `CONTEXT.md`. Then it runs `make skills-sync`, the skill version record and the skill coverage record, in that order. Invariant 9 applies: the synopsis goes in the guide's `text` block, and the skill reference names the command in inline code or a `text` fence.
3. The release step (depends on: 2): the step in `.github/workflows/release.yml`, the two order tests, the harness cases and the Upgrade Command case.
4. The cut (`task_04`, depends on step 2). Trim all seven modules. In the same Task, write decision record 0496 with `knowledge: true` directly after `status` and amend ADR-0380 and ADR-0322 with their `amended_by` entries and dated notices, as Core Feature 9 requires. Add the new ADR's path by hand in order to the Standard Export List in `.secondbrain-export` when writing the ADR.

   After registering the ADR, run the module record command, `make baseline-digests` and this repository's Managed Refresh in that order. Complete the affected existing assertions and built-in profile counts, including both Inngest test renames, before running the coverage record command. Use the exact commands and their named outputs in the approved [_authorization.md](_authorization.md#sanctioned-regeneration).

   At settlement, the existing assertions must agree with the edited modules, the module versions and generated records must match them, and this repository's Baseline must be current. Both Inngest renames must land with the regenerated coverage record because the comparison reports a missing recorded test as a regression.

   After the edits and regeneration, apply the existing whole-package rule and require explicit passes for the affected existing tests, including both renamed Inngest tests and the retained replacement-deletion test, the module version check, `TestCatalogCompatibility`, `TestCoverageEquivalence` and `TestBaselineUpdateSurfaceTranscriptThisRepositoryIsCurrent`. Keep the checks for the renamed test in the coverage record and the removal of `bubbletea` and `golang-lint` from the skill dispatch guide. Check that decision record 0496 exists and that both amended ADRs name it in `amended_by`.
5. The new assertions (`task_07`, depends on step 4). Add `TestTheRequiredSkillsListNamesNoneOfTheTwentyTwoSkills` and `TestTheCutRetiresNoSkill` in `internal/baseline/required_skills_cut_test.go` and `TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules` in `internal/cli/baseline_update_skills_that_left_test.go`.

   These tests verify behavior already established by step 4. The coverage comparison reports added tests as informational, as `TestCompareCoverageRecordsReportsAddedTestWithoutRegression` in `internal/spec/coverage_test.go` shows, so the coverage record from step 4 remains valid. Apply the existing whole-package rule and require explicit passes for all three named tests before the glossary and adopter guide work proceeds.
6. The documents of the cut (`task_05`, depends on step 5). Update Retired Skill in `CONTEXT.md` with a link to the decision record numbered 0496 from step 4. Add the adopters' passage of Core Feature 12 and update the sentence of `docs/user-guide/commands/baseline.md` that says the `backend` module requires seven `inngest-*` skills. Then run the skill coverage record.
7. The terminal QA gate (`task_06`, depends on steps 3, 5 and 6). `write-tasks` authors the gate with the existing acceptance, the ADR evidence from `task_04`, and explicit evidence from the three new tests in `task_07` alongside the other prior Task evidence.

Steps 3 and 4 share no file and may run in parallel.

## Risks & Considerations

- **Merge order.** Specs 0436, 0440 and 0448 are active with every Task pending, and each rewrites `internal/baseline/module-versions.json`, the catalog digests and plan goldens, the digest pin of `standard-typescript-monorepo.json`, `docs/agents/setup-context.json`, `docs/references/behavior-surfaces.json`, the Roundfix skill's version with `skills/testdata/owned-skill-versions.json`, and `CONTEXT.md`. None edits one of this Spec's seven modules, `docs/agents/skill-dispatch.md`, the coverage record, the release workflow or the Baseline guide page; 0440 also edits the Roundfix skill's Baseline reference. Whichever of the four merges later rebases, takes the default branch's copy of `module-versions.json` and of `owned-skill-versions.json`, never its own, and reruns the commands in the order module record, `make baseline-digests`, `make skills-sync`, skill version record, skill coverage record, Managed Refresh, coverage record. Taking the branch's record instead would drop the digest another Spec recorded. The version of the Roundfix skill is the one semantic collision: two branches claim the same next patch, and the record step moves the later one. Hand merges remain for `CONTEXT.md` and the Baseline reference. The outputs listed in the record were read at commit `ca1081de`; a Spec that merges first can add a plan golden to them, so the session measures again after the rebase.
- **Inferred outputs.** The authorization lists the permitted outputs of `make baseline-digests` and the Managed Refresh. In the 2026-12-11 measurement at `ce16b100`, `make baseline-digests` stayed within the Governed Path boundary and the Managed Refresh wrote only its two listed outputs. A write to a Setup Snapshot or `internal/baseline/assets/source-baselines` stops the Task.
- **A partial grant.** The approved grant includes `docs/references/coverage-record.json`, so step 4 renames both Inngest tests and regenerates the coverage record.
- **Step 2 and this repository's Baseline.** Step 2's Managed Refresh reported the repository current. The approved regeneration order places the refresh in step 4, limited to its two listed outputs. [Task 02 result](task_02.md#result)
- **Runner architecture.** The step runs `roundfix-linux-amd64`, and `ubuntu-latest` is an x64 image by GitHub's convention, not by anything this repository states; the pinned `runs-on` assertion makes a change of runner fail a test instead of a release.
- **Dispatch.** A manual run of the workflow skips the build and therefore the new step, as it skips every push-only step.
- **Restore.** `roundfix baseline skills restore` reads the Setup Snapshot of a built-in profile, so it still restores the twenty-two until the Catalog Skill Bump of the release pins the snapshots; the PRD's Non-Goals place that pin outside this Spec.

## Glossary

- not a term: **release asset** — a file that a release on GitHub carries; used in its plain sense.

## Decisions

- The JSON form is indented with two spaces and ends in one newline, because every `--format json` of `roundfix baseline` is written that way (`internal/cli/baseline_skills_reconcile.go`); the compact line in ADR-0495 gives the shape, not the bytes.
- The builder lives in `internal/baseline` and not in the handler, because the document is the Baseline's contract and the test of the cut reads it without the command.
- The text form reuses `printBaselineProfileList` and prints no header.
- The release step is a step of its own, as ADR-0495 expects, and sits before `Compare published packages` so that the comparison stays directly before `Publish to npm`. Appending the command to `Cross-compile and stage` would have left both order tests untouched and was rejected for hiding the asset inside the build.
- The step runs the staged `linux-amd64` binary; building a sixth binary for the runner, or comparing the output of all five, was rejected as work that proves nothing the shared embedded modules do not already give.
- The two Inngest tests are renamed and the coverage record is regenerated under the approved grant.
- The governed `internal/cli/baseline_documentation_contract_test.go` is not extended to parse a `list` example; invariant 9 keeps the example out of the scanned `bash` fences instead.
- No decision record is written in this phase. ADR-0495 holds the contract, and the number 0496 stays reserved for the record of the cut, written in step 4.
- No Delegated Decision was taken and no Rule Challenge was put in this phase.
- Secondbrain: the Indexus search `pesquisar_acervos` answered on 2026-12-11 and its excerpts were read; `wiki/index.md` and the pages themselves were not opened, which is a limitation. `raw/files/capturas-legadas/secondbrain/2026-10-13-comparar-com-o-merge-base-git-diff-tres-pontos.md` records that a state measured at planning goes stale when another Spec merges first; it is why the merge-order risk asks for a second measurement after the rebase. `raw/files/capturas-legadas/secondbrain/_triaged/2026-10-15-sete-licoes-do-history-do-roundfix.md` records that the Upgrade Command once pulled assets no workflow produced; it is why the asset is produced by a tested step and the Upgrade Command's selection is pinned against it. `projects/roundfix/mirror/docs/user-guide/release-runbook.md` changed nothing.
- Web: Exa was not reachable, neither in this session nor in the Research Subagent's, which is a limitation that `docs/agents/secondbrain.md` asks to record; the Research Subagent read the web with its other search tools on 2026-12-11. https://cli.github.com/manual/gh_release_create shows that a release with assets is created as a draft, uploaded and then published, without atomicity; it supports producing the list before any publishing step. https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax shows that a step's default shell stops on error but adds no `pipefail`; the step sets it, as its neighbours do. https://pkg.go.dev/encoding/json shows that `Encode` ends in a newline and that a nil slice encodes as `null`; it is why invariant 3 exists.
