---
task: task_01
spec: 0430-a-machine-restricts-the-runtimes-its-runs-select
status: completed
type: backend
complexity: medium
---

# Task 01: runs.allowed_runtimes restricts every resolved profile

## Overview

This Task delivers `_techspec.md` → Build Order 1: the User Config key, the profile filter in `ResolveProfile`, their tests and the guide. It answers the maintainer's decision of `references/sources.md` section 1.

## Requirements

1. MUST add `runs.allowed_runtimes` to `internal/config/config.go` as `_techspec.md` → System Architecture describes: read from User Config, removed from Project Config with API Contract 1's warning, refusing an unknown runtime name and a duplicate.
2. MUST filter the profile `ResolveProfile` returns in `internal/config/profiles.go` as Core Features 2 and 3 say, failing with API Contract 2's text when no allowed selection remains, and leaving every profile unchanged when the list is absent or empty.
3. MUST add `internal/config/allowed_runtimes_test.go` with `TestAllowedRuntimesRestrictEveryResolvedProfile`, calling `t.Parallel()` first, covering every case `_techspec.md` → Testing Approach lists for `internal/config`.
4. MUST add `internal/cli/profiles_allowed_runtimes_test.go` with `TestProfilesValidateListsOnlyAllowedRuntimes`, calling `t.Parallel()` first: `roundfix profiles validate` over a User Config restricted to `codex` and a Project Config with a `claude` fallback lists no Claude tuple, using the fake proof the package's profile tests already use.
5. MUST document the key in `docs/user-guide/configuration.md`: a row in the settings table beside `runs.slot_wait` and a short section after Machine Verification Capacity with API Contracts 1 and 2; then run `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, never editing `docs/references/behavior-surfaces.json` by hand, and record the Coverage Review of the surfaces `config keys` and `guide docs/user-guide/configuration.md` in `docs/references/skill-coverage.json` with the reasons the PRD's `## Skills` section gives.

## Subtasks

- [ ] Add the key and its validation.
- [ ] Filter the resolved profile.
- [ ] Add the tests and the guide.

## Acceptance Criteria

- [ ] A restricted machine resolves, validates and runs only allowed selections, refuses an empty category before a Run, and an unrestricted machine is unchanged.

## Context

- interface: `internal/config/config.go`
- interface: `internal/config/profiles.go`
- creates: `internal/config/allowed_runtimes_test.go`
- creates: `internal/cli/profiles_allowed_runtimes_test.go`
- interface: `docs/user-guide/configuration.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`

## Consumers

- the resolved Agent Selection Profile — consumers: `./internal/config`, `./internal/cli`, `./internal/daemon`

## Verification

- `f="$(mktemp)"; for run in './internal/config TestAllowedRuntimesRestrictEveryResolvedProfile' './internal/cli TestProfilesValidateListsOnlyAllowedRuntimes'; do set -- $run; go test -count=1 -timeout 30m -v -run "^($2)\$" "$1" > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -q -- "--- PASS: $2 " "$f" || { echo "missing test: $2"; exit 1; }; done; tr -s '[:space:]' ' ' < docs/user-guide/configuration.md | grep -qF 'runs.allowed_runtimes in Project Config is ignored' && go test -count=1 -timeout 20m ./internal/config ./internal/daemon && go test -count=1 -timeout 30m ./internal/cli` — expected: exit 0; both tests pass by name, the guide carries the warning, and the consuming packages pass.

## References

- `_prd.md` → Goals; Core Features 1–4; Success Metrics 1–3; Decisions
- `_techspec.md` → System Architecture; API Contract 1; API Contract 2; Testing Approach; Build Order 1
- ADR-0050

## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-error-handling, golang-structs-interfaces, golang-testing, testing-boss, tech-writer, evidence-gate, systematic-debugging.

Implemented User Config runtime allowlist decoding, unknown/duplicate rejection, Project Config stripping with warning, and filtering after invocation overrides. Empty categories return the specified error. Absent/empty lists preserve profiles. Added guide documentation and coverage reviews.

Focused evidence: `go test ./internal/config -run TestAllowedRuntimesRestrict -count=1` passed, exercising fallback removal, promotion, empty-category refusal, unrestricted behavior and source preservation. This does not establish the entire acceptance criterion or consuming CLI behavior.

Verification feedback repair: diagnostic identified the absent CLI test. Added TestProfilesValidateListsOnlyAllowedRuntimes using the existing exact-proof fake, asserting successful validation, Codex-only output and Codex-only proof requests. Added loader cases for User Config decoding, empty lists, unknown and duplicate names, and exact Project Config warning with no restriction applied. Moved guide section after Machine Verification Capacity.

Focused repair check: `go test ./internal/config ./internal/cli -run 'Test(AllowedRuntimesRestrict|ProfilesValidateListsOnly)' -count=1`; config passed (CLI initially exposed a missing fixture directory). Required coverage recorder `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` passed and regenerated behavior surfaces. Coverage reviews retain the PRD's unchanged-skill reasons. Daemon owns declared Verification and status.

CLI focused check after creating the isolated User Config directory: `go test ./internal/cli -run TestProfilesValidateListsOnly -count=1` passed. Config and CLI evidence jointly exercises restriction at resolution and validation; pre-Run consuming-package checks remain Daemon-owned.

## Carry-forward provenance

- Source Run: `run_20261208T230214Z_39d91375d80d912a`
- Source commit: `e04d7d288c80f6a05af635b0703ad5e444260004`
