---
task: task_02
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: completed
type: backend
complexity: high
---

# Task 02: `roundfix baseline skills list` prints the Required Skills List, and the guide and the skill name it

## Overview

This Task adds the `list` command to `roundfix baseline skills`. It prints the Required Skills List that task_01 builds, as text by default or as the `roundfix/baseline-required-skills/v1` JSON document. The command is registered in the help, and the usage error of the group names it. The documentation contracts bind the command to its documents, so this Task also writes the user guide section, the Roundfix skill's Baseline reference, the Skill Coverage Map entry and the records that follow; the repository gate stays green when the Task settles. The slice is verifiable on its own through the command tests and the documentation contract tests.

## Requirements

1. MUST add `runBaselineSkillsList(ctx context.Context, args []string, stdout, stderr io.Writer) int` in a new file `internal/cli/baseline_skills_list.go` and dispatch `list` to it from the `skills` case of `runBaselineCommand` in `internal/cli/baseline_profile.go`, as API Contract 1 states. The command's input is `Catalog.RequiredSkillsList` (task_01); it takes no `--repo`, checks no repository, reads no environment, opens no connection and writes no file (invariant 5).
2. MUST accept `--format text|json`, with `text` as the default, and `--help`/`-h`. The JSON form is written with the encoder the group's other JSON outputs use: two-space indent, one trailing newline (invariant 4). The text form reuses `printBaselineProfileList`: `<module>:` followed by one `  - <skill>` line per skill, and `<module>: none` for a module without skills, with no header. An unknown or missing `--format` value, or any other argument, prints a two-line usage error on stderr in the shape of Surface Transcript 3, which gives the exact lines for an unknown format, prints nothing on stdout, and exits 2 (invariant 6). A failed write of stdout prints one line on stderr and exits 1.
3. MUST change the usage error of `roundfix baseline skills` without a command, or with an unknown one, to `baseline skills requires the restore, reconcile or list command` (API Contract 4), in both places `baseline_profile.go` prints it. MUST update the tests that pin the old error to the new text: `TestBaselineGroupUsageTranscripts` in `internal/cli/baseline_group_usage_test.go`, and `TestCommandHelpArgumentBoundaries` in `internal/cli/command_help_test.go`, which builds the string by concatenation (`"restore or reconcile"`). No test is renamed or removed.
4. MUST register the command in the three help texts of `internal/cli/cli.go`: the root usage line `roundfix baseline skills list [--format <text|json>]`, the `baseline` group usage (which `roundfix baseline skills --help` prints, so `TestEveryGroupUsageErrorPointsAtItsCommands` keeps passing), with the `skills` line naming the third purpose, and its own `commandUsage` case, whose output begins as Surface Transcript 5 shows.
5. MUST add, in a new file `internal/cli/baseline_skills_list_test.go`, tests that run in-process through `runCLI` with `setCommandEnvironmentForTest` on two temporary directories, so the run sits outside any repository:
   - `TestBaselineSkillsListTranscriptJSONForm` asserts Surface Transcript 1, including its fixed head and tail, `"skills": []` for `external-triage`, an empty stderr and exit 0;
   - `TestBaselineSkillsListJSONEqualsTheCatalogList` asserts that the decoded document equals `Catalog.RequiredSkillsList()` and that two runs print the same bytes;
   - `TestBaselineSkillsListTranscriptTextForm` asserts Surface Transcript 2, including `external-triage: none`;
   - `TestBaselineSkillsListTranscriptUnknownFormat` asserts Surface Transcript 3, every line of stderr in order, an empty stdout and exit 2;
   - `TestBaselineSkillsListTranscriptHelp` asserts Surface Transcript 5.
   Surface Transcript 4 is asserted by the updated `TestBaselineGroupUsageTranscripts`. No golden of the whole list is kept.

   All five top-level `TestBaselineSkillsList*` tests MUST call `t.Parallel()` as their first statement, as required by the Parallel Test Package rule in [docs/agents/specific-repository.md](../../agents/specific-repository.md).
   `setCommandEnvironmentForTest` stores isolated per-test overrides in a `sync.Map`, so the five tests MUST run without a `// Sequential:` exception.
   Before handoff, run `go test -count=1 -tags docscontract ./internal/testfixture -run '^TestEveryTestInAParallelTestPackageRunsInParallel$'` and confirm the contract test passes.
6. MUST document the command in the user guide page of the Baseline Command: the synopsis line goes inside the page's existing `text` synopsis block, and a new section describes `list`: its two formats, the JSON shape and the schema identifier `roundfix/baseline-required-skills/v1`, the ordering of modules and skills, a module without skills, and that each release publishes the asset `baseline-required-skills.json` holding the bytes the command prints for `--format json`. Invariant 9 applies: no `bash`-fenced line that begins `roundfix baseline skills list` enters any document; examples use a `text` fence or inline code.
7. MUST name `roundfix baseline skills list` in the Roundfix skill's Baseline reference `.agents/skills/roundfix/references/baseline.md`, where it lists the `restore` and `reconcile` commands, in inline code or a `text` fence, so `TestEveryCommandIsNamedInTheRoundfixSkill` passes. Then MUST run, in this order and keeping the bytes each writes: `make skills-sync`, which writes the mirror `skills/roundfix/references/baseline.md`; `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, the `-record-skill-versions` step, which raises the version of both `SKILL.md` files of the Roundfix skill and records it in `skills/testdata/owned-skill-versions.json`. No other text of either `SKILL.md` changes.
8. MUST add to `docs/references/skill-coverage.json`, by hand, the entry `command baseline skills list` in the shape of the entry `command baseline skills restore`: `skills` lists `.agents/skills/roundfix/references/baseline.md`; `sources` lists `docs/user-guide/commands/baseline.md`, `internal/cli/baseline_profile.go` and `internal/cli/baseline_skills_list.go`, and never `internal/cli/cli.go`; `review` is dated and says what the reference states. Then MUST run the `-record-skill-coverage` step, `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, keeping the bytes it writes to `docs/references/behavior-surfaces.json`.
9. MUST keep this repository's Baseline current. When `TestBaselineUpdateSurfaceTranscriptThisRepositoryIsCurrent` or `TestTheSetupManifestIsCurrent` fails after the skill change, MUST run the Managed Refresh `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text`, keeping its bytes; it may change only `docs/agents/setup-context.json` in this Task.
10. MUST NOT change a Baseline module, the release workflow, `CONTEXT.md`, a Setup Snapshot, a Vendored Skill, `skills-lock.json`, or any of the six governed tests of `internal/cli` that `_authorization.md` names (among them `cli_test.go` and `baseline_documentation_contract_test.go`). MUST NOT rename or remove a test.
11. MUST include the coverage declarations in the same commit as the new map entry. After adding the entry, check Specs 0450 and 0452 separately. Only for a still-active Spec that triggers SC-SKILLS-UNTASKED for `command baseline skills list` solely through the shared Baseline guide, add one line under its PRD’s `## Skills`, beside the declaration for restore. Use the corresponding line below. Leave all other PRD content and both Specs’ Tasks untouched.
   - For 0450 use `- unchanged: command baseline skills list — the shared Baseline guide describes the Authoring Write Guard report during baseline update. The required skills list and its output stay unchanged.`
   - For 0452 use `- unchanged: command baseline skills list — the shared Baseline guide documents the Coordination Protocol decisions. These decisions leave the required skills list and its output unchanged.`

## Subtasks

- [ ] Add the handler, its dispatch and the new usage error.
- [ ] Register the command in the root usage, the group usage and its own help.
- [ ] Add the command tests and update the two tests that pin the old error.
- [ ] Write the guide section and name the command in the Roundfix skill's Baseline reference.
- [ ] Run `make skills-sync` and the skill version record; add the Skill Coverage Map entry and run the skill coverage record.
- [ ] Check the new map entry against active Specs 0450 and 0452 and add only the necessary Skills declarations.
- [ ] Run the Managed Refresh only when this repository's Baseline is no longer current.

## Acceptance Criteria

- [ ] `roundfix baseline skills list --format json` prints the document of API Contract 2 on stdout and exits 0, outside any repository; two runs print the same bytes and the decoded document equals the catalog's list.
- [ ] The text form lists every module in the same order and prints `<module>: none` for a module without skills.
- [ ] An unknown `--format` exits 2 with an empty stdout and the two stderr lines of Surface Transcript 3.
- [ ] `roundfix baseline skills` without a command names `restore`, `reconcile` and `list`.
- [ ] The root help, the group help and the command's help describe `list`; the Roundfix skill and the user guide name it; the documentation contracts, the skill version record and the Skill Coverage Map pass.
- [ ] With the new map entry present, `roundfix spec check --strict` reports neither SC-SKILLS-UNTASKED nor SC-SKILLS-MALFORMED for the list command in either active Spec. Only the affected PRDs gain a single Skills declaration each.

## Context

- instruction: `docs/agents/cli.md`
- instruction: `docs/adr/0495-the-baseline-publishes-the-skills-each-module-requires-as-one-list-that-a-command-prints-and-each-release-ships.md`
- creates: `internal/cli/baseline_skills_list.go`
- creates: `internal/cli/baseline_skills_list_test.go`
- interface: `internal/cli/baseline_profile.go`
- interface: `internal/cli/cli.go`
- interface: `internal/cli/baseline_group_usage_test.go`
- interface: `internal/cli/command_help_test.go`
- interface: `docs/user-guide/commands/baseline.md`
- interface: `.agents/skills/roundfix/references/baseline.md`
- interface: `skills/roundfix/references/baseline.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/_prd.md`
- interface: `docs/specs/0452-the-baseline-states-the-praetor-protocol/_prd.md`
- interface: `docs/references/skill-coverage.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/agents/setup-context.json`

## Consumers

- The usage error and help of `roundfix baseline skills` and the output of `roundfix baseline skills list` — consumers: `./internal/cli`
- The root usage registry of commands, the Roundfix skill and the Behavior Surface Record — consumers: `./internal/docscontract`
- The Roundfix skill's owned version — consumers: `./skills`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli -run '^(TestBaselineSkillsListTranscriptJSONForm|TestBaselineSkillsListJSONEqualsTheCatalogList|TestBaselineSkillsListTranscriptTextForm|TestBaselineSkillsListTranscriptUnknownFormat|TestBaselineSkillsListTranscriptHelp|TestBaselineGroupUsageTranscripts|TestEveryGroupUsageErrorPointsAtItsCommands|TestEveryCommandPathPrintsItsHelp|TestCommandHelpArgumentBoundaries)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestBaselineSkillsListTranscriptJSONForm TestBaselineSkillsListJSONEqualsTheCatalogList TestBaselineSkillsListTranscriptTextForm TestBaselineSkillsListTranscriptUnknownFormat TestBaselineSkillsListTranscriptHelp TestBaselineGroupUsageTranscripts TestEveryGroupUsageErrorPointsAtItsCommands TestEveryCommandPathPrintsItsHelp TestCommandHelpArgumentBoundaries; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/baseline.md | grep -qF -- "roundfix baseline skills list" || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/baseline.md "roundfix baseline skills list" >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v -tags docscontract ./internal/docscontract -run '^(TestEveryCommandIsNamedInTheRoundfixSkill|TestTheSkillCoverageMapIsCurrent)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestEveryCommandIsNamedInTheRoundfixSkill TestTheSkillCoverageMapIsCurrent; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `tr -s '[:space:]' ' ' < skills/roundfix/references/baseline.md | grep -qF -- "roundfix baseline skills list" || { printf 'missing phrase in %s: %s\n' skills/roundfix/references/baseline.md "roundfix baseline skills list" >&2; exit 1; }; grep -q 'baseline-required-skills.json' docs/user-guide/commands/baseline.md || { echo 'guide does not name the asset' >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- '--- PASS: TestEveryOwnedSkillVersionIsRecorded ' "$f" || { echo 'missing pass: TestEveryOwnedSkillVersionIsRecorded' >&2; exit 1; }` — expected: exit 0.
- `grep -q 'command baseline skills list' docs/references/skill-coverage.json || { echo 'coverage map lacks the command entry' >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v -tags docscontract ./internal/cli -run '^(TestBaselineExamplesParse|TestBaselineUpdateSurfaceTranscriptThisRepositoryIsCurrent)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestBaselineExamplesParse TestBaselineUpdateSurfaceTranscriptThisRepositoryIsCurrent; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Goals (first), User Story 1, Core Features 1, 2, 3 and 11, Success Metric 2.
- `_techspec.md` → System Architecture (Baseline Command), Interfaces, Invariants 4 to 6 and 9, API Contracts 1, 2 and 4, Surface Transcript 1, Surface Transcript 2, Surface Transcript 3, Surface Transcript 4, Surface Transcript 5, Testing Approach (Command), Build Order 2, Risks & Considerations (Step 2 and this repository's Baseline; Merge order), Decisions.
- ADR-0495.

## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-error-handling, golang-testing, testing-boss, agentic-cli-design, tech-writer, evidence-gate, systematic-debugging.

Implemented the repository-independent catalog list command, deterministic indented JSON and text output, argument diagnostics, write-error handling, dispatch, help registration and updated group usage assertions. Added all five required parallel command tests: JSON transcript, catalog equality and deterministic bytes, text transcript including the empty module, exact unknown-format stderr and help transcript.

Documented formats, schema, ordering, empty modules and release asset. Updated the skill reference through an approved escalated tool call, then ran make skills-sync and the owned-version recorder in order. Only version fields changed in the two SKILL.md files. Added the coverage-map entry and ran the coverage recorder successfully. Separate strict checks of 0450 and 0452 identified list-command SC-SKILLS-UNTASKED through the shared guide; each PRD received exactly its prescribed declaration. The subsequent whole documentation-contract package passed, including active-corpus checks.

Fresh focused evidence (GOCACHE=/tmp/roundfix-go-build-1000):
- go test ./internal/cli: passed, 382.634s, final stable-tree run; covers command outputs, help and group assertions.
- go test -tags docscontract ./internal/docscontract: passed, 186.788s, final stable-tree run; covers documentation and active-Spec coverage contracts.
- go test ./skills: passed, 4.986s.
- go test -count=1 -tags docscontract ./internal/testfixture -run '^TestEveryTestInAParallelTestPackageRunsInParallel$': passed.
- Owned-skill version recording and skill coverage recording: passed.
- git diff --check: passed before this Result update.

Earlier whole-package runs overlapped required generated-record and PRD edits: the CLI suite guard detected those changes, and documentation corpus comparisons observed different snapshots. Both units were rerun whole after all implementation edits and passed. Managed Refresh reported the repository current and produced no setup-context.json change.

The initial sandbox write/cache restrictions were resolved using the authorized escalated skill edit and a writable temporary Go cache. No decision remains pending. No declared Verification command, commit, push, PR or Task-status mutation was performed. Daemon settlement remains outstanding.

## Carry-forward provenance

- Source Run: `run_20261212T192203Z_855cb01722e6acaa`
- Source commit: `76f02866837ce77feaf3c6a1ac3fd4b7082daa6d`
