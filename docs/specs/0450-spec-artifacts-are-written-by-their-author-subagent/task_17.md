---
task: task_17
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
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
- `task_14.md` → Requirements 1–6 and Result. ADR-0444 and ADR-0493.


## Result

Skills loaded: implement-task, coding-guidelines, golang-concurrency, golang-error-handling, golang-testing, golang-cli, agentic-cli-design, systematic-debugging, no-workarounds, testing-boss, tech-writer, evidence-gate.

Implemented within six of the eight permitted Go interfaces; the platform lock implementations remain unchanged. No additional production path was needed. The pre-existing Daemon change from pending to in_progress remains untouched.

- F4 reproduction: `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test ./internal/flowpermissions -run TestClaudeSettingsWritersShareLock -count=1` refused neither apply nor removal while the actual guard lock was held: both failed with “permissions writer ignored held guard lock”. This ran after exposing the existing lock but before repairing the permissions writer.
- F4 implementation: `LockSettingsRoot` exposes the existing platform lock to both guard publication methods and Claude permission apply/removal, preserving the Flow Command List import boundary. Permissions recomputes its plan after acquisition, compares the supplied digest and rechecks before rename. The exact-input/absence digest is unchanged. Guard identity, absence, mode and byte revalidation remains inside the shared critical section and immediately before replacement.
- F4 acceptance evidence: `TestClaudeSettingsWritersShareLock` exercises contention through independent handles, unchanged bytes and mode, no temporary residue, retry after release, and contention during missing-parent preparation. Its guard_first and permissions_first cases cover addition and removal, stale confirmation/guard refusal and fresh retries. They assert retained personal rules, unrelated hooks, exact hook bytes and the resulting permission state. Nonblocking directory exclusion was observed on this Linux host only. Windows uses the same interface but has no directory flock: Windows runtime exclusion remains unproved. Noncooperating editors can still change settings between the last snapshot check and rename; this is not filesystem compare-and-swap.
- F5 reproduction: `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test ./internal/authoringguard ./internal/cli -run 'TestGuardEntryUsesLocalIndentation/split|TestHookCanonicalizesExternalSpecRootAliases' -count=1` produced `../../private/var/specs/example/_prd.md` for the logical checkout instead of the independently expected `../specs/example/_prd.md`.
- F5 implementation and acceptance evidence: directory resolution retains native absolute-path, directory and resolution-error checks before canonicalization. Both lazily discovered checkout roots are canonicalized before deduplication and configuration loading; the same roots drive scope and refusal display. The alias fixture models var → private/var with a real checkout and sibling external Spec Root. It checks logical/physical session and target paths, project-directory/cwd fallback, absent/present Spec folders, full denial JSON, author silence and missing external-root silence. Existing governing-checkout tests retain target-first terminal denial and silent-author behavior. The session-only test now normalizes both expected relative-path operands for host aliases. No target file is opened.
- F6 reproduction: the same initial command failed split_root and split_nested: hooks received six spaces instead of two, and nested PreToolUse received eight instead of four.
- F6 implementation and acceptance evidence: objectStyle measures the first direct key after the opening brace, independent of continuation indentation. The two new table rows supply full expected add/removal bytes and also exercise reinstall and replacement against those independent expectations. Existing tab, four-space, mixed, compact, CRLF, newline and seeded-array round-trip rows remain intact.

Focused regression command after the repairs: `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test ./internal/authoringguard ./internal/flowpermissions ./internal/cli -run 'TestGuardEntryUsesLocalIndentation|TestClaudeSettingsWritersShareLock|TestHookCanonicalizesExternalSpecRootAliases' -count=1` — all three packages passed.

Whole-unit and cross-build evidence is recorded below. The first whole-unit attempt encountered the sandbox's read-only default Go cache before tests could run; subsequent checks use a disposable cache under /tmp. Every test/build invocation kept ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF unset. No Claude Code process, installer, activation, dependency, grant, checkout settings or permissions change was made. Declared Verification and repository Verification remain for the Daemon.


Cross-build checks: `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task17-go-cache GOOS=<os> go build -buildvcs=false ./internal/authoringguard ./internal/flowpermissions ./internal/cli` exited 0 separately for linux, darwin and windows. These are non-test source-compatibility checks only, with no Darwin or Windows runtime evidence.


Whole-unit command: `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task17-go-cache go test ./internal/authoringguard ./internal/flowpermissions ./internal/cli` (output redirected to /tmp/task17-package-tests.log). Authoringguard and flowpermissions passed. CLI returned a baseline fixture failure: TestBaselineMacroJourneysPublicCLI/cross-clone_apply reported stale preimage at .agents/skills/context7/SKILL.md (baseline_release_gate_test.go:467). The CLI repository boundary guard additionally detected my Result-section edit during its run. A whole CLI-package rerun with an unchanged worktree follows; no implementation change was made after these unit checks started. The baseline fixture failure is outside this Task's eight permitted Go interfaces; no baseline file was edited.


Final whole-unit outcomes (implementation unchanged throughout):

- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task17-go-cache go test ./internal/authoringguard ./internal/flowpermissions ./internal/cli` — authoringguard passed (0.068s), flowpermissions passed (0.304s); CLI failed as described above.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task17-go-cache go test -v ./internal/cli` (output redirected to /tmp/task17-cli-rerun.log) — exited 1 after 398.159s. The only failing test was again TestBaselineMacroJourneysPublicCLI/cross-clone_apply, with the same stale context7 preimage diagnostic at baseline_release_gate_test.go:467. No repository boundary violation occurred on this rerun. Every TestHook test passed, including all five hook test groups named in this Task's Verification and macos_alias. No suppression, skip or baseline repair was introduced.
- `git diff --check` — clean before handback.

Follow-up outside this Task's slice: investigate the repeatable baseline cross-clone fixture failure at internal/cli/baseline_release_gate_test.go:467, where apply reports a stale .agents/skills/context7/SKILL.md preimage. This failure remains visible for the Supervisor; its owning baseline interfaces are outside the eight permitted paths, and no expansion was attempted. The Task status and checkboxes are left for Daemon settlement. No commits, pushes, pull requests or cross-project messages were made.


### Verification feedback repair — attempt 1

The Daemon's repository Verification identified one missing first-statement Parallel call in TestHookCanonicalizesExternalSpecRootAliases. The fixture keeps command dependencies and workspace paths scoped to its testing.T, as the neighboring parallel hook tests do. Added t.Parallel() as the test's first statement; no sequential exemption, ceiling change or production change was needed. Task status remains Daemon-owned.

Focused repair evidence:

- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task17-go-cache go test ./internal/cli -run TestHookCanonicalizesExternalSpecRootAliases -count=1` — passed.
- An initial untagged testfixture invocation selected no contract test; it supplies no contract evidence. The required docscontract build tag was then read from the owning test source.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task17-go-cache go test -tags docscontract ./internal/testfixture -run TestEveryTestInAParallelTestPackageRunsInParallel -count=1` — passed.

Whole-unit checks follow with no intervening worktree edits. Neither make verify-changed nor a declared Task Verification command was rerun.


Feedback repair whole-unit outcomes after the last code edit:

- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task17-go-cache go test -tags docscontract ./internal/testfixture` — passed (10.243s), including the repository parallel-test contract.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task17-go-cache go test -v ./internal/cli` — exited 1 (389.728s). All TestHook tests passed. The sole test failure remained TestBaselineMacroJourneysPublicCLI/cross-clone_apply at baseline_release_gate_test.go:467, reporting the previously recorded stale context7 preimage. The repository boundary check reported no violation. No implementation or Task-record edit occurred during either whole-unit run.
- Local outputs: /tmp/task17-feedback-contracts.log and /tmp/task17-feedback-cli.log. The Daemon diagnostic was inspected directly; its body is not embedded here.

The repair adds only the missing first-statement t.Parallel() in the already permitted hook_test.go. Existing baseline follow-up remains outside this Task's slice. No further code changes followed these whole-unit checks; the Daemon retains configured Verification and settlement.
