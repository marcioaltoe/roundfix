---
task: task_04
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: backend
complexity: high
---

# Task 04: Install and remove the guard's entry with the skills installation

## Overview

Make `roundfix skills install --target project`, and the skills stage of `roundfix baseline update`, write the guard's entry into `.claude/settings.json` where Project Config declares an authoring phase under `skills.authoring.claude`, remove it where none is declared, and report what they did. The plan is made before any file of the installation is written, so a settings file the edit cannot handle stops the whole installation. The user guide pages of both commands and the configuration page describe the step.

## Requirements

1. MUST plan the entry in `skills.Install` beside `prepareAuthoringInstall`, before any file is written, with `authoringguard.PlanFile(repoRoot, declared)` where `declared` is true when `skills.authoring.claude` declares at least one of the four authoring phases, and apply it beside `authoring.apply`.
2. MUST add the field `WriteGuard *WriteGuardReport` with the JSON name `writeGuard` and the members `path` and `action` to `skills.AuthoringInstall`, omitted when the action is empty.
3. MUST print, in `roundfix skills install --target project` after the generated subagents, the line `Authoring Write Guard: .claude/settings.json <what>`, where `<what>` is `created`, `entry added`, `entry replaced`, `entry removed` or `unchanged`, and no line where nothing is declared and no entry exists (API Contract 2).
4. MUST print the same line in the text output of `roundfix baseline update` and the member `skills.authoring.writeGuard` in its JSON output, with `skills.authoring` present whenever that member is.
5. MUST fail, before any file of the installation is written, on a settings file the edit refuses: `roundfix: skills install failed: .claude/settings.json <reason>; fix the file, then run roundfix skills install --target project again` on stderr with exit code 2; in `roundfix baseline update` the skills stage fails with the same text and exit code 1.
6. MUST describe the step, its report and its failure in `docs/user-guide/commands/skills.md`, `docs/user-guide/commands/baseline.md` and `docs/user-guide/configuration.md`, including how a repository leaves the guard (remove the declaration and reinstall), and re-record the surface record with the `-record-skill-coverage` step: `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`.
7. MUST document the report line in the Roundfix skill's `references/setup.md`, run `make skills-sync` and the `-record-skill-versions` step, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`.
8. MUST NOT change `.agents/skills/roundfix/references/baseline.md`, a Governed Path outside the grant; the PRD's `## Skills` section records why the `roundfix baseline` surfaces need no skill text, and this Task reviews that entry against the skill coverage map.
9. MUST NOT write any other Harness Permission File and MUST NOT change `roundfix permissions` (ADR-0493, ADR-0444).
10. MUST update the existing report expectations as part of the output contract change.
    - In `internal/cli/authoring_models_test.go`, update `TestBaselineUpdateAppliesTheAuthoringModelDeclaration` to expect `WriteGuard` with path `.claude/settings.json` and action `created` on first install. Update its text and exact JSON assertions for the guard report, including the `unchanged` action in the JSON after narrowing the declaration.
    - In `internal/cli/published_skill_test.go`, update `TestBaselineUpdateReportsAWithheldHeader` to expect `skills.authoring.writeGuard` with path `.claude/settings.json` and action `created`. Add `Authoring Write Guard: .claude/settings.json created` after the generated subagents in `TestThePublishedSkillSurfaceTranscripts/transcript_6`.

## Subtasks

- [ ] Plan and apply the entry in `skills.Install`.
- [ ] Add the report field, the text line and the JSON member.
- [ ] Fail before any write on a file the edit refuses.
- [ ] Document the step in the three guide pages and the setup reference; re-record the surface record, the mirror and the skill version.

## Acceptance Criteria

- [ ] `TestSkillsInstallReportsTheWriteGuardEntryUnchanged` asserts Surface Transcript 4 in a workspace that already holds the entry.
- [ ] `TestSkillsInstallAddsTheWriteGuardEntryAndKeepsAPersonsSettings` proves that a settings file with a person's permission rules and hooks keeps every byte outside the entry, and that the line says `entry added`; a missing file is reported `created`.
- [ ] `TestSkillsInstallRemovesTheWriteGuardEntryWithoutADeclaration` proves removal with the line `entry removed`, and no line where nothing is declared and no entry exists.
- [ ] `TestSkillsInstallRefusesASettingsFileItCannotEdit` proves the error text, exit code 2 and that no file of the installation was written.
- [ ] `TestBaselineUpdateReportsTheWriteGuardEntry` proves the text line and the `skills.authoring.writeGuard` member of the JSON output.

## Context

- interface: `skills/skills.go`
- interface: `skills/authoring.go`
- interface: `internal/cli/authoring_models.go`
- interface: `internal/cli/baseline_update.go`
- creates: `internal/cli/authoring_write_guard_test.go`
- interface: `internal/cli/authoring_models_test.go`
- interface: `internal/cli/published_skill_test.go`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/setup.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/roundfix/references/setup.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/user-guide/commands/skills.md`
- interface: `docs/user-guide/commands/baseline.md`
- interface: `docs/user-guide/configuration.md`
- interface: `docs/references/skill-coverage.json`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The output of `roundfix skills install` and the JSON of `roundfix baseline update` — consumers: `./internal/cli`, `./skills`
- The surface record — consumers: `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestSkillsInstallReportsTheWriteGuardEntryUnchanged TestSkillsInstallAddsTheWriteGuardEntryAndKeepsAPersonsSettings TestSkillsInstallRemovesTheWriteGuardEntryWithoutADeclaration TestSkillsInstallRefusesASettingsFileItCannotEdit TestBaselineUpdateReportsTheWriteGuardEntry; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `grep -rqF 'WriteGuardReport' skills && go test -count=1 ./skills` — expected: exit 0.
- `tr -s '[:space:]' ' ' < docs/user-guide/commands/skills.md | grep -qF -- "Authoring Write Guard" || { printf 'missing phrase in %s\n' docs/user-guide/commands/skills.md >&2; exit 1; }; go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## Recovery Evidence

The focused CLI reproduction in `run_20261212T202504Z_81617debb6f8e489.task_04` failed on the three antecedent expectations named in requirement 10 after the guard report was partially implemented.

## References

- `_prd.md` → Goal 2, User Stories 3 and 4, Core Features 15, 16, 17, 18 and 19, Success Metric 2, User Experience, `## Skills`.
- `_techspec.md` → Build Order 2, System Architecture: Installation Step and Installation Report, Data Models, API Contract 2, Surface Transcript 4, Coverage Map deviation on Core Feature 19, Testing Approach.
- ADR-0493, ADR-0444, ADR-0447.

## Result

Skills loaded: implement-task, coding-guidelines, agentic-cli-design, golang-cli, golang-error-handling, golang-structs-interfaces, golang-testing, testing-boss, tech-writer, evidence-gate.

Implemented settings planning before installation writes, application alongside generated authors, optional writeGuard reports, and text reporting for skills install and baseline update. Only the four phase declarations enable the guard. Added scenario tests for unchanged installation, preserving personal settings, removal and absent-entry silence, refused settings, and baseline text/JSON reporting. Updated existing CLI and package expectations for created versus unchanged reports.

Focused evidence: with GOCACHE=/tmp/task04-go-cache, the CLI run selecting the five acceptance tests plus TestBaselineUpdateAppliesTheAuthoringModelDeclaration, TestBaselineUpdateReportsAWithheldHeader and TestThePublishedSkillSurfaceTranscripts passed (3.535s). The whole skills package passed (13.178s). git diff --check passed. The original default cache was read-only; checks use the temporary cache.

Updated all three guide pages and the setup reference; ran make skills-sync. Required skill-version recording passed after sandbox escalation for the explicitly granted .agents skill source. Required skill-coverage recording passed and regenerated behavior-surfaces.json. Reviewed the PRD Skills entry: baseline surfaces retain their existing skill reference; no baseline.md mutation was made. No other Harness Permission File or permissions command was changed.

Whole CLI and documentation-contract package checks were launched; their final results will be recorded when available. Daemon-owned Verification commands were not executed. No commit, push, external message, status field or Task Graph mutation was made.

Baseline settings refusals now retain their typed cause through the skills stage and print the required skills-install stderr diagnostic. After this final implementation edit, the whole skills package passed again (18.237s); the whole CLI check was restarted and remains running in /tmp/task04-cli-final-contract. The documentation-contract package check remains running in /tmp/task04-docs-last. These pending checks are not passing evidence.

Whole documentation-contract outcome: `GOCACHE=/tmp/task04-go-cache go test -tags docscontract ./internal/docscontract` exited nonzero after the default 10-minute timeout while TestStageScopeDefaultSweepIsUnchanged was running (specs/0452-the-baseline-states-the-praetor-protocol). No timeout or verification configuration was changed. Required focused coverage recording had passed earlier. Whole CLI outcome remains pending; do not treat the focused CLI pass as whole-package evidence.

### Verification feedback repair — attempt 1

Loaded systematic-debugging for the reported contract failure. The five new CLI tests omitted the package's required first-statement parallel declaration. Added t.Parallel() to each, matching the existing isolated command-workspace tests; no guard, ceiling, assertion or verification configuration was weakened.

After the final test edit, whole-package checks with GOCACHE=/tmp/roundfix-go-build-1000: `go test ./internal/testfixture` passed (7.336s); `go test ./internal/cli` passed (see /tmp/task04-feedback-cli.log for duration). `git diff --check` passed. The Daemon's make verify-changed and the Task's declared Verification were not rerun. Task status remains Daemon-owned.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `skills/authoring_test.go`
- `skills/published_skill_test.go`

## Carry-forward provenance

- Source Run: `run_20261212T221143Z_eb862a5e0a9b84fb`
- Source commit: `dc17c93041ba6f3366dfd619a10680421dea7103`
