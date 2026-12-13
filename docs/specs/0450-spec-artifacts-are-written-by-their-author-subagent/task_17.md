---
task: task_17
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: pending
type: backend
complexity: high
verification: independent
---

# Task 17: Preserve shared settings and resolve equivalent checkout paths

## Overview

Two Roundfix writers can replace the same Claude settings from competing snapshots. Coordinate publication, give aliases of one checkout the same refusal path and keep inserted keys aligned with their siblings.

## Requirements

1. MUST address Codex round 2 findings F4, F5 and F6 of 2026-12-13 at head `f75cf91b3335c5a56b46aff62a4a906a62968312` (review-f75cf91b.json). Limit edits to the eight ordinary Go interfaces below. Use disposable fixtures with inert data, keep `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset and start no Claude Code. Leave the installer, policy, public commands, documentation, dependencies, grants and this checkout's settings and permissions unchanged. Report any additional required path before writing it.
2. MUST address F4 by sharing the existing stable checkout-directory lock across `FilePlan.PrepareDirectory`, `FilePlan.Apply` and the Claude branch of `flowpermissions.Apply` for apply and removal. Reuse the lock behind `lockSettingsRoot` through one production interface. Keep the Flow Command List import boundary. Acquire before the authoritative read, hold through temporary-file publication and rename, and release on every exit. Lock contention must fail without a write or false success. Planning, preview and Doctor must write nothing. Create no persistent lock file, configuration or permission.
3. MUST revalidate the guard's planned identity, absence, mode and bytes inside its critical section and again before replacement. For permissions, recompute the plan under the lock and compare the supplied digest before writing. Preserve `planDigest`, which already hashes the exact input bytes or absence. Refuse stale confirmation with `ErrPreviewChanged`. Never silently rebase a confirmation onto changed bytes. Preserve path checks, modes, cleanup, atomic replacement, unchanged-file identity on no-op, unrelated bytes, confirmation and refusal semantics, the list itself and Codex and OpenCode behavior.
4. MUST retain nonblocking Unix directory locking and the Windows build and snapshot checks. Windows currently lacks directory flock. Keep both writers on the same platform-specific interface. State exactly where exclusion was observed, what remains unproved on Windows and the residual race with noncooperating editors. Cross-compilation supplies no runtime evidence. Keep the existing source constraints and build affected non-test packages for Linux, Darwin and Windows.
5. MUST address F5 at the hook boundary. Use `config.CanonicalizeResolvedPath` consistently for the target and session checkout roots, resolved Spec Root and target parent. Validate native absolute directory paths and resolution errors before relying on canonical paths. Deduplicate before loading equivalent checkouts and use the same canonical root for configuration, scope and checkout-relative refusal text. Keep `resolveHookDirectory` error handling, `ResolveSpecsRootOrAbsent`, valid missing suffixes and silent failure for missing external roots, dangling aliases and required resolution errors. Never open the target.
6. MUST retain lazy target-first discovery. A governing foreign checkout's denial or silent author decision is final. If the target checkout does not govern, consider the session via `CLAUDE_PROJECT_DIR` or cwd. Preserve Run Marker bypass, native path checks, direct folder depth, archive exclusions, exact author identities, fail-open behavior and the pure decision.
7. MUST address F6 in `objectStyle`. Measure indentation from the first direct member's key line even when its value starts on a more deeply indented line. Apply this locally when adding `hooks` or nested `PreToolUse`. Preserve tabs, four spaces, mixed nesting, compact JSON, LF or CRLF, final newline state, the new-file default, strict parsing and every byte outside the edit.

## Subtasks

- [ ] Reproduce each failure before its repair. Use the existing helpers and record observed results by finding.
- [ ] Share the settings lock and test the two real writers against one disposable `.claude/settings.json` using `writeFixture`, `previewFixture` and `readFixture`.
- [ ] Exercise session aliases with `hookFixture`, `hookCall` and `hookRefusal`. Normalize checkout paths before comparison and display.
- [ ] Extend the existing indentation table and check complete output bytes through the edit cycle.

## Acceptance Criteria

- [ ] F4 — `TestClaudeSettingsWritersShareLock/contention` holds the actual guard lock on a test checkout and calls the other writer with a valid digest. On a host with directory locking require refusal, unchanged bytes and mode, no residue, then successful retry after release. Check guard contention on the same lock. Use ordered operations and independent handles without sleeps, timing races or test switches.
- [ ] F4 — In `guard_first`, publish a guard after the preview and verify that the stale digest cannot overwrite it. In `permissions_first`, publish confirmed changes after guard planning and require stale guard refusal. Fresh retries preserve both updates, including exact hook bytes, personal rules and unrelated hooks. Cover permission removal as well as addition. On platforms with exclusion, neither writer can report success while losing the other's update.
- [ ] F5 — `TestHookCanonicalizesExternalSpecRootAliases/macos_alias` models `var` linking to `private/var` under a temporary directory. Use a real checkout fixture and a sibling external Spec Root configured in `.roundfixrc.yml`, with target `example/_prd.md`. Exercise logical and physical session paths via project directory and cwd, including an absent Spec folder. Require identical full denial JSON with the independently expected relative path, empty stderr and exit 0. Check author silence, foreign checkout priority and missing-root behavior. Keep `TestHookUsesTheSessionOnlyWhenNeeded` portable across host aliases.
- [ ] F6 — Add `split_root` and `split_nested` to `TestGuardEntryUsesLocalIndentation` with continuation indentation distinct from the key. Specify expected bytes independently for add, reinstall, replacement and removal. Retain existing tab, four-space, compact and round-trip cases, including exact restoration of a seeded array and retained empty containers under Entry invariant 5.

## Context

- interface: `internal/authoringguard/entry.go`
- interface: `internal/authoringguard/entry_test.go`
- interface: `internal/authoringguard/settings_lock_unix.go`
- interface: `internal/authoringguard/settings_lock_windows.go`
- interface: `internal/flowpermissions/plan.go`
- interface: `internal/flowpermissions/plan_test.go`
- interface: `internal/cli/hook.go`
- interface: `internal/cli/hook_test.go`
- instruction: `internal/flowpermissions/boundary_test.go`
- instruction: `internal/config/config.go`
- instruction: `internal/authoringguard/guard.go`

## Consumers

- Shared Claude settings publication — consumers: `./internal/flowpermissions`, `./internal/authoringguard`
- Hook refusal path — consumers: `./internal/cli`

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/flowpermissions -run '^(TestClaudeSettingsWritersShareLock|TestPlan|TestPermissionPlanEdges|TestOnlyTheCommandAndTheReportsUseTheList)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestClaudeSettingsWritersShareLock TestPlan TestPermissionPlanEdges TestOnlyTheCommandAndTheReportsUseTheList TestClaudeSettingsWritersShareLock/contention TestClaudeSettingsWritersShareLock/guard_first TestClaudeSettingsWritersShareLock/permissions_first; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }; for os in darwin linux windows; do GOOS="$os" go build -buildvcs=false ./internal/authoringguard ./internal/flowpermissions || exit 1; done` — F4 checks contention and both publication orders on the host. Cross-builds check source compatibility only.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/cli -run '^(TestHookCanonicalizesExternalSpecRootAliases|TestHookUsesTheSessionOnlyWhenNeeded|TestHookStopsAtTheGoverningRepository|TestHookComparesResolvedSpecFolders|TestHookAuthoringWriteDecidesForASiblingCheckout)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestHookCanonicalizesExternalSpecRootAliases TestHookUsesTheSessionOnlyWhenNeeded TestHookStopsAtTheGoverningRepository TestHookComparesResolvedSpecFolders TestHookAuthoringWriteDecidesForASiblingCheckout TestHookCanonicalizesExternalSpecRootAliases/macos_alias; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }` — F5 compares full hook responses across checkout aliases and preserves candidate ordering.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/authoringguard -run '^(TestGuardEntryUsesLocalIndentation|TestEditKeepsEveryByteOutsideTheEntry|TestEditIsIdempotentAndRoundTrips|TestGuardSettingsRejectStalePlans|TestGuardSettingsRevalidateUndeclaredAndNoOpPlans|TestPlanFileAppliesAtomically)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestGuardEntryUsesLocalIndentation TestEditKeepsEveryByteOutsideTheEntry TestEditIsIdempotentAndRoundTrips TestGuardSettingsRejectStalePlans TestGuardSettingsRevalidateUndeclaredAndNoOpPlans TestPlanFileAppliesAtomically TestGuardEntryUsesLocalIndentation/split_root TestGuardEntryUsesLocalIndentation/split_nested; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }` — F6 checks inserted key alignment, preserved bytes and stale plans.

## References

- `_prd.md` → User Stories 1–4, Core Features 8–13 and 15–18, Success Metric 2 and Non-Goals / Out of Scope.
- `_techspec.md` → Guard and Entry invariants, API Contracts 1 and 2, Testing Approach and Build Order steps 1 and 2.
- `task_14.md` → Requirements 1–6 and Result. ADR-0348, ADR-0444 and ADR-0493.
