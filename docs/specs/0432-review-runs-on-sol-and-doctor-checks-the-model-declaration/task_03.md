---
task: task_03
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
status: completed
type: backend
complexity: medium
---

# Task 03: Doctor warns about Claude auto-compact windows above the recommendation

## Overview

Adds the `claude-auto-compact` line to the Doctor Command, printed right after
`authoring-models` when the repository uses a Claude model. It reads the
user's Claude settings, read-only, and warns about each used model whose
auto-compact window is not set, is not a token count, or is above the
Recommended Auto-Compact Window of 300000.

## Requirements

1. MUST add `RecommendedAutoCompactWindow = 300000` beside the Recommended
   Authoring Declaration and `HealthCheckClaudeAutoCompact`, with the
   functions of the TechSpec's Interfaces.
2. MUST collect the used Claude models and match them to settings entries by
   the TechSpec's auto-compact matching rule, every step of it, and MUST
   print the line with the statuses, details and next actions of API
   Contract 3, including the absent file, the unreadable file and the unknown
   home directory.
3. MUST read only `settings.json` in the Claude folder the user-skill report
   resolves (ADR-0405): `$CLAUDE_HOME` when set, else `<home>/.claude`, where
   the home directory is the one Doctor already loads, and MUST NOT write it or any other file
   (invariant 7); it opens no network connection.
4. MUST never return `failed` and never change the exit code of
   `roundfix doctor` (invariant 6).
5. MUST print no `claude-auto-compact` line when no Claude model is used.
6. MUST test `claudeAutoCompactFindings` in
   `TestClaudeAutoCompactFindingsFollowTheMatchingRule`, one case per step of
   the matching rule, and the Doctor line in
   `TestDoctorReportsClaudeAutoCompactWindows`, asserting the whole line, the
   unchanged exit code and that the home and repository keep every byte; and
   MUST update the existing Doctor tests whose expected lines, line count or
   following check change because of the new line, so that the whole
   `./internal/cli` package passes. Surface Transcript 2 belongs to task_07.
7. MUST describe the `claude-auto-compact` line, its statuses and next
   actions in the Doctor guide, and re-record the Behavior Surface record with
   the `-record-skill-coverage` step of `TestTheSkillCoverageMapIsCurrent`.

## Subtasks

- [ ] Constant, check name and used-model collection.
- [ ] Settings reader and matching rule.
- [ ] Doctor wiring after the `authoring-models` line.
- [ ] Table test, Doctor line test and the existing Doctor tests the new line changes.
- [ ] Doctor guide text and the Behavior Surface record.

## Acceptance Criteria

- [ ] With one used model unset and another at 500000, Doctor names exactly those two, and the settings file keeps its bytes.
- [ ] With every used window at or under 300000, the line is `ok`; with no Claude model used, no line is printed.
- [ ] `"auto"` and any value that is not a JSON integer are named as not a token count.

## Context

- interface: `docs/user-guide/commands/doctor.md`
- creates: `internal/cli/claude_auto_compact.go`
- creates: `internal/cli/claude_auto_compact_test.go`
- interface: `internal/cli/health.go`
- interface: `internal/cli/doctor.go`
- interface: `internal/config/authoring_recommendation.go`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The `roundfix doctor` output, whose lines Doctor tests compare — consumers: `./internal/cli`, `./internal/config`

## Verification

- `test -f internal/cli/claude_auto_compact.go && grep -q '"claude-auto-compact"' internal/cli/health.go && go test -count=1 ./internal/cli ./internal/config` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestClaudeAutoCompactFindingsFollowTheMatchingRule|TestDoctorReportsClaudeAutoCompactWindows)$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestClaudeAutoCompactFindingsFollowTheMatchingRule TestDoctorReportsClaudeAutoCompactWindows; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -q 'RecommendedAutoCompactWindow' internal/config/authoring_recommendation.go && grep -q 'claude-auto-compact' docs/user-guide/commands/doctor.md && out="$(go test -count=1 -tags docscontract -v -run '^TestTheSkillCoverageMapIsCurrent$' ./internal/docscontract 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestTheSkillCoverageMapIsCurrent "` — expected: exit 0.

## References

- `_prd.md` → Goals 4 and 5, User Story 4, Core Features 8 and 9, Success Metric 3.
- `_techspec.md` → Build Order 3, API Contract 3, auto-compact matching rule, Interfaces (invariants 6, 7), Integration Points.
- [references/sources.md](references/sources.md) (Claude's auto-compact window); ADR-0462, ADR-0220.

## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-error-handling, golang-structs-interfaces, golang-testing, testing-boss, tech-writer, evidence-gate, agentic-cli-design.

Implemented the read-only `claude-auto-compact` check immediately after the authoring report. It collects authoring and effective-profile Claude selections, normalizes matching names, examines every matching family entry, falls back to the top-level window, and sorts unique findings. The recommendation is exported beside the authoring declaration. Missing settings warn; unreadable or invalid settings warn with repair instructions; unknown home skips. No result can fail Doctor.

Acceptance evidence:
- `TestClaudeAutoCompactFindingsFollowTheMatchingRule` covers normalized suffixes, exact identifiers, family matching, top-level fallback, unset plus 500000 windows, non-integer JSON values, and unique sorted findings.
- `TestDoctorReportsClaudeAutoCompactWindows` asserts the complete warning line, exit 0, and byte snapshots of both home and repository.
- `TestClaudeAutoCompactSettingsStates` covers absent settings, valid windows, invalid JSON, zero, `"auto"`, unknown home and no Claude selections.
- Updated existing Doctor full-output, line-count and authoring/research adjacency expectations for the inserted line.
- Documented statuses, read location and next actions in the Doctor guide; regenerated Behavior Surface fingerprints with the required recording step.

Focused checks:
- `go test ./internal/cli`: passed after the final implementation and expectation edits (289.108s).
- `go test ./internal/config`: passed (3.068s).
- `go test -tags docscontract ./internal/docscontract`: passed (139.780s).
- `go test ./internal/cli -run '^TestClaudeAutoCompactSettingsStates$'`: passed.
- `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`: passed; generated record updated.
- `git diff --check`: passed.

Earlier local CLI runs exposed stale output expectations, which were corrected; superseded local runs were stopped. Declared Verification is reserved for the Daemon. Task status was not edited; no commit, push, PR or cross-project message was made.

### Verification feedback repair — attempt 1

Skills additionally loaded: systematic-debugging, no-workarounds.

The Daemon diagnostic identified missing parallel-test declarations in the three new tests. Added first-statement `t.Parallel()` to the pure matching test and isolated Doctor fixture test. Documented the settings-state test as sequential because `t.Setenv` changes process-wide `CLAUDE_HOME`; this stays within the existing sequential-test ceiling. Grouped the configuration import separately from standard-library imports. No production behavior or verification configuration changed.

Fresh focused evidence after the repair:
- `go test ./internal/cli ./internal/testfixture`: passed both whole units (CLI 280.931s; testfixture 3.833s), including the repository parallel-test contract.
- `git diff --check`: passed.

The failed Daemon command and declared Verification were not rerun. Task status remains Daemon-owned; no commit, push or PR was created.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/cli/authoring_recommendation_test.go`
- `internal/cli/authoring_research_tools_test.go`
- `internal/cli/doctor_test.go`

## Carry-forward provenance

- Source Run: `run_20261209T173014Z_02a173c1e9f25e99`
- Source commit: `acf1611bd83b7a3cf528bcfd2fa0d44d9bd86a3a`
