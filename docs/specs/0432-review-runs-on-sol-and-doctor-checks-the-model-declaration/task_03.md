---
task: task_03
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
status: pending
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
   the matching rule; the Doctor line in
   `TestDoctorReportsClaudeAutoCompactWindows`, asserting the whole line, the
   unchanged exit code and that the home and repository keep every byte; and
   Surface Transcript 2 of the TechSpec, every line and the exit code, in
   `TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow`.
7. MUST describe the `claude-auto-compact` line, its statuses and next
   actions in the Doctor guide, and re-record the Behavior Surface record with
   the `-record-skill-coverage` step of `TestTheSkillCoverageMapIsCurrent`.

## Subtasks

- [ ] Constant, check name and used-model collection.
- [ ] Settings reader and matching rule.
- [ ] Doctor wiring after the `authoring-models` line.
- [ ] Table test, Doctor line test and Surface Transcript 2 test.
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
- `out="$(go test -count=1 -v -run '^(TestClaudeAutoCompactFindingsFollowTheMatchingRule|TestDoctorReportsClaudeAutoCompactWindows|TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow)$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestClaudeAutoCompactFindingsFollowTheMatchingRule TestDoctorReportsClaudeAutoCompactWindows TestDoctorTranscriptNamesTheDifferingFieldAndTheLargeWindow; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -q 'RecommendedAutoCompactWindow' internal/config/authoring_recommendation.go && grep -q 'claude-auto-compact' docs/user-guide/commands/doctor.md && out="$(go test -count=1 -tags docscontract -v -run '^TestTheSkillCoverageMapIsCurrent$' ./internal/docscontract 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestTheSkillCoverageMapIsCurrent "` — expected: exit 0.

## References

- `_prd.md` → Goals 4 and 5, User Story 4, Core Features 8 and 9, Success Metric 3.
- `_techspec.md` → Build Order 3, API Contract 3, auto-compact matching rule, Interfaces (invariants 6, 7), Surface Transcript 2, Integration Points.
- [references/sources.md](references/sources.md) (Claude's auto-compact window); ADR-0462, ADR-0220.
