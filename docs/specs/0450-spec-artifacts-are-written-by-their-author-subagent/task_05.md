---
task: task_05
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: pending
type: backend
complexity: medium
---

# Task 05: Report a missing guard entry in the Doctor Command

## Overview

Add the Doctor Guard Check: one line, `authoring-write-guard`, after `authoring-models`, printed only where `skills.authoring.claude` declares an authoring phase. It reads `.claude/settings.json` with `authoringguard.Inspect` and says whether the entry is present, missing, of another form or unreadable, with `roundfix skills install --target project` as the next action. It writes nothing.

## Requirements

1. MUST add the check of API Contract 3 to the Doctor Command, as a check of its own after `authoring-models`, with exactly the four line texts the contract gives (`ok (...)` naming Claude Code 2.1.69 or newer, and the three `warn (...)` lines).
2. MUST print no `authoring-write-guard` line where `skills.authoring.claude` declares no authoring phase.
3. MUST NOT add a problem to `skills.InspectAuthoring`, which the Update Check and `roundfix skills check` read; neither of them changes.
4. MUST NOT write any file.
5. MUST describe the line in `docs/user-guide/commands/doctor.md` and in the Roundfix skill's `references/setup.md`, run `make skills-sync` and the `-record-skill-versions` step, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, and re-record the surface record with the `-record-skill-coverage` step: `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`.
6. MUST update the declared-authoring Doctor expectations in `TestTheChecksNameTheRecommendedResearchToolsWhenResearchDeclaresNone` in `internal/cli/authoring_research_tools_test.go` and `TestDoctorRecommendsAnAuthoringDeclarationWhenNoneIsDeclared` in `internal/cli/authoring_recommendation_test.go`. The focused reproduction on the kept Task 05 worktree for `run_20261212T221143Z_eb862a5e0a9b84fb` showed that both expect `claude-auto-compact` immediately after `authoring-models`. Assert the API Contract 3 sequence `authoring-models`, `authoring-write-guard`, then `claude-auto-compact`. Preserve the no-author check and unrelated assertions.
7. MUST keep both directed Doctor guard tests, reuse the existing hermetic health fixture (`configureAuthoringDoctorFixture`), and call `t.Parallel()` as the first statement in applicable isolated tests. Wait for the whole checks to finish and use their final results.

## Subtasks

- [ ] Add the check and its four lines.
- [ ] Add the tests for the four states and for no declaration.
- [ ] Update the two existing Doctor order expectations.
- [ ] Document the line; re-record the surface record, the mirror and the skill version.

## Acceptance Criteria

- [ ] `TestDoctorReportsTheAuthoringWriteGuard` asserts each of the four lines of API Contract 3 for a file that holds the entry, lacks it, holds another form and is not strict JSON, and that the file's bytes did not change.
- [ ] `TestDoctorOmitsTheAuthoringWriteGuardWithoutADeclaration` asserts that no `authoring-write-guard` line is printed.

## Context

- interface: `internal/cli/doctor.go`
- interface: `internal/cli/health.go`
- interface: `internal/cli/authoring_research_tools_test.go`
- interface: `internal/cli/authoring_recommendation_test.go`
- creates: `internal/cli/doctor_write_guard_test.go`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/setup.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/roundfix/references/setup.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/user-guide/commands/doctor.md`
- interface: `docs/references/skill-coverage.json`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The Doctor Command's output — consumers: `./internal/cli`
- The surface record — consumers: `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestDoctorReportsTheAuthoringWriteGuard TestDoctorOmitsTheAuthoringWriteGuardWithoutADeclaration; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `grep -qF 'authoring-write-guard' docs/user-guide/commands/doctor.md && go test -count=1 -tags docscontract ./internal/docscontract && go test -count=1 ./skills` — expected: exit 0.

## References

- `_prd.md` → Goal 5, User Story 6, Core Features 20 and 23.
- `_techspec.md` → Build Order 3, System Architecture: Doctor Guard Check, API Contract 3, Testing Approach.
- ADR-0465, ADR-0371.
