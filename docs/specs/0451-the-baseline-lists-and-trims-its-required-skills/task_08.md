---
task: task_08
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: pending
type: backend
complexity: medium
verification: independent
---

# Task 08: Correct the Required Skills List validation and adopter checks

## Overview

Close the three findings from Codex Pre-PR Review round 1 at `6ec00c171a260984666bf613637eac20f96451cc`. A caller must be able to trust the exit code of `baseline skills list`, and an adopter must be able to follow the guide and keep every optional copy through an approved update.

## Requirements

1. MUST address F1 (2026-12-13), invalid arguments hidden by help or a later format. Validate every token and each `--format` value before rendering help or the list. Reject unexpected arguments, missing values and unsupported formats with exit 2, empty stdout and the existing two-line usage diagnostic for the error. Keep the grammar, valid help, last valid format when all values are valid, ordinary output and write failures of API Contract 1.
2. MUST address F2 (2026-12-13), the simulated skills stage in `TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules`. Keep the test and both variants. In each disposable Go adopter, install all currently required owned and external skills locally and prepare their lock state. Isolate configuration and use an offline source so even an unexpected restore cannot discover or fetch a remote. Exercise preview and an actual approved update with skills enabled. Replace `runBaselineUpdateTestCommand` here with the real update path. Observe the approved call for this repository through the existing stage seam, forwarding the request to `runBaselineUpdateSkillsStage` and returning its actual result and error. Assert the call, approved digest and verified result. The success stub, a skipped stage or preview alone must fail the regression.
3. MUST address F3 (2026-12-13), command titles without invocations. In “Skills the Baseline no longer requires”, give `roundfix upgrade`, `roundfix baseline update` with preview, review and approval, then `roundfix doctor` for Repository Skill Set readiness and a second update preview with no changes. Keep the twenty-two names by module and the adopter's choice to remove the folder, harness entry and lock entry by hand. No Roundfix command removes these copies.
4. MUST review the command and guide entries in the Skill Coverage Map. Record the reason the existing skill reference still applies where needed. After the final edits run the sanctioned `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` and keep only its generated Behavior Surface changes. Stay within the listed interfaces. Leave tooling, snapshots, versions, skills, profiles, grants and release files unchanged.

## Subtasks

- [ ] Reproduce both F1 failures through `runCLI` outside a repository in `TestBaselineSkillsListValidatesAllArguments`. Correct validation and rerun the existing surface tests.
- [ ] In each F2 variant put the approved operation and its stage assertions in an `approved_update` subtest. Compare the fixture before and after preview and apply, then check Doctor with real skill readiness.
- [ ] Correct the adopter passage, check the guide and both skill copies for conflicting wording, and refresh the coverage record as authorized above.

## Acceptance Criteria

- [ ] `--help --repo .` and `--format xml --format json` both fail as usage errors. The new test compares exit and both streams for those cases, unexpected flags and operands around help, an invalid format before help and after a valid format, and a trailing `--format` with and without help. Valid `-h` and `--help` still print help. Repeated valid formats in both orders print the same bytes as the final format alone. All five Surface Transcripts remain intact.
- [ ] Both `absent` and `installed_and_locked` prove the production stage ran on approval. Preview changes no bytes and offers no missing `golang-lint`. Apply neither restores, retires nor deletes it. Compare the complete lock file and skill tree byte for byte, including absence of both copy and entry in the absent variant. Doctor reports `skills: ok` in both. Unrelated Doctor checks may stay isolated.
- [ ] The adopter passage alone gives the three literal commands in order and retains the approval, validation and optional removal instructions. The documentation contracts pass.

## Context

- interface: `internal/cli/baseline_skills_list.go`
- interface: `internal/cli/baseline_skills_list_test.go`
- interface: `internal/cli/baseline_update_skills_that_left_test.go`
- interface: `docs/user-guide/commands/baseline.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`
- instruction: `internal/cli/baseline_update.go`
- instruction: `internal/cli/baseline_update_test.go`

## Consumers

- Required Skills List command output and diagnostics — consumers: `./internal/cli`
- Baseline guide and Behavior Surface fingerprints — consumers: `./internal/docscontract`

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./internal/cli -run '^(TestBaselineSkillsListValidatesAllArguments|TestBaselineSkillsListTranscriptJSONForm|TestBaselineSkillsListJSONEqualsTheCatalogList|TestBaselineSkillsListTranscriptTextForm|TestBaselineSkillsListTranscriptUnknownFormat|TestBaselineSkillsListTranscriptHelp|TestBaselineGroupUsageTranscripts|TestEveryGroupUsageErrorPointsAtItsCommands|TestEveryCommandPathPrintsItsHelp|TestCommandHelpArgumentBoundaries)$' > "$f" 2>&1 || { cat "$f" >&2; exit 1; }; for t in TestBaselineSkillsListValidatesAllArguments TestBaselineSkillsListTranscriptJSONForm TestBaselineSkillsListJSONEqualsTheCatalogList TestBaselineSkillsListTranscriptTextForm TestBaselineSkillsListTranscriptUnknownFormat TestBaselineSkillsListTranscriptHelp TestBaselineGroupUsageTranscripts TestEveryGroupUsageErrorPointsAtItsCommands TestEveryCommandPathPrintsItsHelp TestCommandHelpArgumentBoundaries; do grep -qF -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — require the new regression and all nine existing surface tests to pass.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./internal/cli -run '^TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules$' > "$f" 2>&1 || { cat "$f" >&2; exit 1; }; for t in TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules/absent TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules/absent/approved_update TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules/installed_and_locked TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules/installed_and_locked/approved_update; do grep -qF -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — require both approved updates and their parent cases to pass.
- `awk '/^### Skills the Baseline no longer requires$/ { section=1; next } section && /^#/ { exit } section { text=text " " $0 } END { gsub(/[[:space:]]+/, " ", text); u=index(text,"roundfix upgrade"); b=index(text,"roundfix baseline update"); d=index(text,"roundfix doctor"); exit !(u && u<b && b<d) }' docs/user-guide/commands/baseline.md || { echo 'adopter passage lacks ordered upgrade, baseline update and doctor invocations' >&2; exit 1; }; f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v -tags docscontract ./internal/docscontract -run '^(TestEveryCommandIsNamedInTheRoundfixSkill|TestTheSkillCoverageMapIsCurrent)$' > "$f" 2>&1 || { cat "$f" >&2; exit 1; }; for t in TestEveryCommandIsNamedInTheRoundfixSkill TestTheSkillCoverageMapIsCurrent; do grep -qF -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — require the ordered commands within the adopter section and both documentation tests.

## References

- `_prd.md` → User Stories 1, 3 and 4, Core Features 1–3, 5–7 and 12, Success Metric 3.
- `_techspec.md` → API Contracts 1, 2 and 4, Surface Transcripts 1–5, Testing Approach (Command and The cut), Build Order 2, 5 and 6.
- ADR-0495 and ADR-0350.
