---
task: task_02
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: backend
complexity: high
---

# Task 02: Refuse the session's write with roundfix hook authoring-write

## Overview

Add the Guard Command, `roundfix hook authoring-write`, which Claude Code runs before each `Write` and `Edit` call. It reads the hook input, ends silently under the Run Marker, finds the repositories that may govern the target, loads their Project Config and calls the Guard Decision of task_01. Because a new command is part of the public command surface, this Task also names it in the Roundfix skill and the user guide, adds its Named Exclusion to the Flow Command List and records the skill coverage, so the repository gate stays green on this Task alone.

## Requirements

1. MUST add the command group `hook` with the subcommand `authoring-write`, dispatched from the root switch, with a root usage line and help for `roundfix hook --help`, `roundfix hook -h`, `roundfix hook authoring-write --help` and `-h`, following `docs/agents/cli.md`. The command takes no flag but `--help`; an argument it does not know exits 2.
2. MUST end with exit 0, no output and before reading stdin when `ROUNDFIX_RUN_ID` is non-empty (Guard invariant 1).
3. MUST read the hook input through a new `hookInput func() io.Reader` member of `commandDependencies`, as `profilesConfigureInput` is, and let the call through (exit 0, empty stdout and stderr) on any input that is not one JSON object, any error, and any Project Config that does not parse (Guard invariants 2 and 6).
4. MUST build the candidates of Guard invariant 4: the repository that contains the target (found from the nearest existing ancestor directory, a relative path read against the input's `cwd`, or the process directory when the input has none), then the repository of `CLAUDE_PROJECT_DIR`, else of the input's `cwd`; each candidate's Spec Root through the config package's `Load` and `ResolveSpecsRootOrAbsent`, its declared phases from `skills.authoring.claude` and its Author Subagent names from `skills.AuthoringPhases()`.
5. MUST print a refusal as one line on stdout, the JSON object of API Contract 1, with exit 0 and an empty stderr; MUST print nothing when it lets a call through; MUST never read or write the target (Guard invariants 7 and 8).
6. MUST add a Named Exclusion for `roundfix hook` with its reason to the Flow Command List, and update the tests and the guide that show the list's left-out lines: `internal/cli/permissions_test.go` and `docs/user-guide/commands/permissions.md`.
7. MUST name the literal `roundfix hook authoring-write` in the Roundfix skill's `SKILL.md`, add `hook` to the command column of the setup row of its reference index and update the pinned row in `skills/flow_permissions_reference_test.go`; MUST document the command in `references/setup.md`. MUST NOT add a new reference file (the index holds exactly 22, and a new one is a Governed Path outside the grant). `SKILL.md` MUST stay within its 20,500-byte budget; it has about 430 bytes of room.
8. MUST add `docs/user-guide/commands/hook.md` (input, output, exit codes, the oldest supported Claude Code 2.1.69, and the limits of Core Feature 14: not a boundary, shell commands are not read, hooks can be turned off, a project's hooks load for a session started at the repository root and not for one started elsewhere, and a person who sets `ROUNDFIX_RUN_ID` turns the guard off), its row in the index of `docs/user-guide/commands.md`, and the literal `roundfix hook authoring-write` in that top-level page.
9. MUST add the Behavior Surfaces `command hook authoring-write` and `guide docs/user-guide/commands/hook.md` to `docs/references/skill-coverage.json`, covered by the Roundfix skill's setup reference, and re-record the surface record with the `-record-skill-coverage` step: `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`.
10. MUST run `make skills-sync` and the `-record-skill-versions` step, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, after the skill edits.
11. MUST NOT add a test to `internal/cli/cli_test.go`, a Governed Path outside the grant.
12. MUST read `ROUNDFIX_RUN_ID` and `CLAUDE_PROJECT_DIR` through the existing context-scoped `commandDependenciesForContext(ctx).getenv`, whose production default is `os.Getenv`. Keep the Run Marker check before reading stdin and preserve the command's public behavior. Each of the five top-level `TestHookAuthoringWrite*` tests MUST call `t.Parallel()` as its first statement and supply both values per invocation through `commandDependencies.getenv`. Do not use `t.Setenv` or add a `Sequential:` exception for these tests. Use the existing dependency injection without adding a new hook.

## Subtasks

- [ ] Add the command, its usage and help, and the stdin seam.
- [ ] Resolve the candidates and call the Guard Decision.
- [ ] Add the Named Exclusion and update the left-out lines.
- [ ] Name the command in the Roundfix skill, its setup reference and the user guide.
- [ ] Record the skill coverage, the surface record, the mirror and the skill version.
- [ ] Before handing off, run the focused repository contract `go test -count=1 -tags docscontract ./internal/testfixture -run '^TestEveryTestInAParallelTestPackageRunsInParallel$'` and record the result.

## Acceptance Criteria

- [ ] `TestHookAuthoringWriteRefusesTheSessionOnAnAuthoringArtifact` asserts the complete Surface Transcript 1 byte for byte on stdout, including the entire JSON refusal reason and the trailing newline, plus empty stderr and exit 0.
- [ ] `TestHookAuthoringWriteLetsAnAuthorSubagentThrough` asserts the complete Surface Transcript 2 with empty stdout and stderr and exit 0.
- [ ] `TestHookAuthoringWriteLetsARunThrough` asserts the complete Surface Transcript 3 with empty stdout and stderr and exit 0, and proves stdin is not read under the Run Marker (the hermetic half of the Run Exemption Proof).
- [ ] `TestHookAuthoringWriteLetsEveryOtherCallThrough` exercises five separate cases and asserts empty stdout, empty stderr and exit 0 in each. Cover malformed JSON, a wrong hook event, a non-Authoring Artifact, a repository with no Authoring Model Declaration, and an invalid Project Config. Give each case otherwise applicable input and configuration so it reaches the branch it is meant to exercise.
- [ ] `TestHookAuthoringWriteDecidesForASiblingCheckout` uses two distinct repository roots. Set `CLAUDE_PROJECT_DIR` to the session repository, which has a valid Project Config without an Authoring Model Declaration. Target an Authoring Artifact in the other repository, which declares Author Subagents. Assert the refusal uses the target repository's author and its repository-relative artifact path, with empty stderr and exit 0.
- [ ] The refusal follows the Claude Code hook contract, evidence the Spec did not author: the Claude Code hooks documentation (<https://code.claude.com/docs/en/hooks>, section "PreToolUse decision control", read on 2026-12-11) says of `permissionDecision`: "`"deny"` prevents the tool call." and of `permissionDecisionReason`: "For `"deny"`, shown to Claude."; and of `agent_type`: "Present when the session uses `--agent` or the hook fires inside a subagent. For subagents, the subagent's type takes precedence over the session's `--agent` value."
- [ ] `TestEveryCommandPathPrintsItsHelp`, `TestFlowCommandList`, the docscontract command tests and the skill coverage test pass with the new command.

## Context

- instruction: `docs/agents/cli.md`
- interface: `internal/cli/cli.go`
- creates: `internal/cli/hook.go`
- creates: `internal/cli/hook_test.go`
- interface: `internal/cli/permissions_test.go`
- interface: `internal/flowpermissions/list.go`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/setup.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/roundfix/references/setup.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `skills/flow_permissions_reference_test.go`
- creates: `docs/user-guide/commands/hook.md`
- interface: `docs/user-guide/commands.md`
- interface: `docs/user-guide/commands/permissions.md`
- interface: `docs/references/skill-coverage.json`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The root usage and the command help — consumers: `./internal/cli`
- The Flow Command List and its left-out lines — consumers: `./internal/flowpermissions`, `./internal/cli`, `./skills`
- The skill coverage map and the surface record — consumers: `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestHookAuthoringWriteRefusesTheSessionOnAnAuthoringArtifact TestHookAuthoringWriteLetsAnAuthorSubagentThrough TestHookAuthoringWriteLetsARunThrough TestHookAuthoringWriteLetsEveryOtherCallThrough TestHookAuthoringWriteDecidesForASiblingCheckout TestEveryCommandPathPrintsItsHelp; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `grep -Fq 'Words: []string{"roundfix", "hook"}, Reason:' internal/flowpermissions/list.go && go test -count=1 ./internal/flowpermissions ./skills` — expected: exit 0.
- `test -f docs/user-guide/commands/hook.md || exit 1; for f in .agents/skills/roundfix/SKILL.md docs/user-guide/commands.md; do tr -s '[:space:]' ' ' < "$f" | grep -qF -- "roundfix hook authoring-write" || { printf 'missing phrase in %s\n' "$f" >&2; exit 1; }; done; go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Goals 1 and 3, User Stories 1, 2 and 5, Core Features 8, 9, 10, 11, 12, 13, 14 and 21.
- `_techspec.md` → Build Order 1, System Architecture: Guard Command, Guard invariants, API Contract 1, Surface Transcripts 1, 2 and 3, Integration Points, Testing Approach, Risks & Considerations (the marker is not a secret).
- ADR-0493, ADR-0494, ADR-0283.

## Result

Skills loaded: implement-task, coding-guidelines, agentic-cli-design, golang-cli, golang-testing, testing-boss, tech-writer, evidence-gate, systematic-debugging, golang-structs-interfaces, golang-error-handling.

Implemented the `hook` command group and `authoring-write` command, root usage and both help paths. The new stdin dependency defaults to os.Stdin. The command reads the Run Marker and project directory through the existing context-scoped getenv dependency. It bypasses stdin under the marker, accepts exactly one JSON object, checks the artifact basename before filesystem/config work, resolves target and session repositories in order, loads configured Spec Roots and declared author names, and delegates to authoringguard.Decide. Errors remain silent and fail open. Filesystem inspection starts at the target's parent; the target is never read or written.

Acceptance evidence:

- `TestHookAuthoringWriteRefusesTheSessionOnAnAuthoringArtifact` compares the complete JSON refusal, full four-line reason and trailing newline; its helper also asserts exit 0 and empty stderr. The transcript's path is constructed inside a temporary repository, without depending on the live Spec directory.
- `TestHookAuthoringWriteLetsAnAuthorSubagentThrough` asserts empty output for the Tasks author writing a PRD.
- `TestHookAuthoringWriteLetsARunThrough` supplies a reader that panics if read, proving the hermetic Run exemption while asserting empty output.
- `TestHookAuthoringWriteLetsEveryOtherCallThrough` covers malformed JSON, a different event, a non-artifact, no author declaration and invalid Project Config, with otherwise applicable fixture configuration and paths.
- `TestHookAuthoringWriteDecidesForASiblingCheckout` uses distinct session and target repositories and asserts the target author's complete refusal with a repository-relative path.
- All five top-level hook tests start with t.Parallel(); every invocation injects both environment values. No t.Setenv or Sequential exception was added.
- Independently read https://code.claude.com/docs/en/hooks, including PreToolUse decision control and common input fields: deny blocks the call, the deny reason is shown to Claude, and a subagent's agent_type takes precedence over the session agent type. The command emits that documented hookSpecificOutput denial contract.
- Added the Named Exclusion, updated permission transcript expectations and the guide, named the literal command in the Roundfix skill and command index, and documented input, output, exit codes, minimum Claude Code version and all declared limits in the hook guide. The setup reference remains one of the existing 22 references; its index row and pinned test now name hook. The skill entry is 20,493 bytes, within 20,500.
- Added both requested coverage surfaces and regenerated behavior-surfaces.json with the required recorder. Ran make skills-sync and the required owned-skill version recorder after skill edits; canonical and mirrored skill content agree.

Focused and whole-unit checks on the final implementation:

- `GOCACHE=/tmp/roundfix-task02-cache go test ./internal/cli`: passed (whole package; final run 369.389s).
- `GOCACHE=/tmp/roundfix-task02-cache go test ./internal/flowpermissions ./skills`: passed (whole packages).
- `GOCACHE=/tmp/roundfix-task02-cache go test -tags docscontract ./internal/docscontract`: passed (whole package).
- Combined focused hook, help, root-help, Flow Command List and permission-transcript tests: passed after the final root-help assertion update.
- `GOCACHE=/tmp/roundfix-task02-cache go test -count=1 -tags docscontract ./internal/testfixture -run '^TestEveryTestInAParallelTestPackageRunsInParallel$'`: passed after the last hook test edit.
- Required skill coverage and owned-skill version recorder commands: passed. `make skills-sync`: passed. `git diff --check`: passed.

Check limitations and repair history:

- The default Go cache was read-only in the sandbox; implementation checks used the writable temporary cache above.
- Earlier overlapping whole-package checks observed intermediate source edits and reported suite-guard violations. An early run also found the root-help adjacency assertion and an oversized intermediate skill entry. Those were corrected; the final whole-package results above supersede those runs.
- `make baseline-digests` was attempted as required by repository guidance. Its stable-source rerun still failed at strict TestCatalogCompatibility: embedded catalog normalized bytes differ from the compatibility fixture. No Baseline derived files remain changed. This unresolved regeneration failure is recorded for the Supervisor; no Baseline implementation or test was changed to conceal it.

Initial inspection found no hook command implementation. Final changed-path review found only Task-declared paths; the pre-existing task-file status edit was preserved. No other Task or manifest was edited. Declared Verification was left to the Daemon; no commit, push, PR or cross-project message was made.

## Carry-forward provenance

- Source Run: `run_20261212T202504Z_81617debb6f8e489`
- Source commit: `3c3bd7c971fe88303aa7ececd7a8fdfbe6a8c50c`
