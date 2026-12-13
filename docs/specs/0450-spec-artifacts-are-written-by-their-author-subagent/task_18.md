---
task: task_18
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: backend
complexity: high
---

# Task 18: Serialize Claude settings writers on Windows

## Overview

On Windows the guard installer and Claude permission writer can both validate the same settings snapshot and then overwrite one another's updates. The Windows lock currently returns success without excluding either writer. Both contention checks return early there, so a passing parent test can hide the lost update.

## Requirements

1. MUST complete only the Windows portion of Codex round 2 F4 of 2026-12-13 at `f75cf91b3335c5a56b46aff62a4a906a62968312`. Limit edits to the three ordinary Go interfaces below. In `internal/authoringguard/entry.go` change only the `LockSettingsRoot` contract comment. In `internal/flowpermissions/plan_test.go` extend the existing `TestClaudeSettingsWritersShareLock`. Report any need for another path before editing it. Leave Unix locking, callers, public commands, policy, grants, configuration, file formats, dependencies and CI unchanged.
2. MUST implement nonblocking, process-shared exclusion in Windows `lockSettingsRoot` with the existing Windows bindings from the pinned x/sys module. Name one Win32 mutex in the machine-wide `Global` namespace from the volume serial and file ID of the directory opened through `root.Open(".")`. Prefer `FileIdInfo` with the full 128-bit ID for ReFS. Use a fallback only where it provides stable, unambiguous identity and all writers agree. Refuse unavailable identity. Aliases must share the mutex across sessions. Separate roots must proceed independently. Replacing settings or creating its parent must leave the key stable. Use ordinary OS security. Create no lock file or persistent state. Write nothing outside the checkout. Keep paths and settings contents out of object names and raw payloads out of diagnostics.
3. MUST create or open without initial ownership, with rights to wait and release. A valid handle with `ERROR_ALREADY_EXISTS` still requires a zero-timeout `WaitForSingleObject`. Reject invalid handles, access failures, contention and unexpected wait results without writing. An abandoned wait confers ownership. Release and refuse, or proceed only through full existing revalidation. Pin the calling goroutine with runtime.LockOSThread before waiting and keep it pinned through `ReleaseMutex`. Document nonblocking acquisition and the caller's duty to keep the root open and release once on the acquiring goroutine. On every exit release only owned mutexes, close every acquired handle and balance each pin with runtime.UnlockOSThread, including failure paths.
4. MUST preserve the shared lock across authoritative checks and publication through rename for guard FilePlan.PrepareDirectory, FilePlan.Apply and Claude flowpermissions.Apply for addition and removal. Keep planning, preview and Doctor read-only. Preserve exact-byte and absence snapshots, file and parent identity checks, mode, no-op file identity, atomic replacement and cleanup. Retain digest authority, `ErrPreviewChanged`, stale guard refusal and the final recheck before rename. Never write on unreadable state or silently refresh a stale confirmation. The remaining race with a noncooperating editor after the last check stays explicit.
5. MUST remove both Windows bypasses. Hold the real lock in a dedicated goroutine and signal acquisition before attempting operations from the test goroutine through independent handles. Same-thread recursive acquisition cannot establish contention. Signal release, join the holder and propagate errors even on early test exit. Use no sleeps, platform skips, test hooks or external setup. Use inert disposable fixtures only, keep `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset and start no Claude Code. Leave repository settings and activation untouched.

## Subtasks

- [ ] Record the Windows no-op and both early returns against the [prior F4 observation](qa/qa-report-2026-12-13-04.md). Distinguish source evidence from runtime reproduction.
- [ ] Extend the existing contention cases with synchronized ownership, missing-parent preparation and checkout identity checks.
- [ ] Implement the Windows mutex and update the shared contract comment. Trace ownership and cleanup for each wait outcome.
- [ ] Record named host outcomes and non-test builds separately by platform. Run the focused writer test natively on Windows only if already available.

## Acceptance Criteria

- [ ] `contention/prepare` refuses guard preparation while held, leaves the empty root untouched and permits preparation and publication after release.
- [ ] `contention/apply` and `contention/remove` each refuse a valid confirmed permission write and guard Apply while held. Compare exact bytes, file identity and the preexisting mode observed by stat, including on Windows. Keep the Unix mode check. Require no temporary residue and successful retries after release.
- [ ] `contention/checkout_identity` opens two spellings of one disposable root independently (for example, append a literal separator and dot without cleaning it away). Verify the same directory identity, refusal through the alias, successful acquisition on a second root while the first is held and successful reacquisition through the alias after release.
- [ ] `guard_first` and `permissions_first` retain both actions, stale refusal without mutation and fresh retries preserving exact hook bytes, personal rules, unrelated hooks and the confirmed permission state. No selected case skips or returns early on Windows.
- [ ] Source inspection confirms a process-shared Windows lock and balanced thread and handle lifetimes. Linux, Darwin and Windows non-test packages build. Report exclusion only on hosts where the real cases ran. On Linux, Windows evidence is build-only and runtime exclusion remains unproved.

## Context

- interface: `internal/authoringguard/settings_lock_windows.go`
- interface: `internal/authoringguard/entry.go`
- interface: `internal/flowpermissions/plan_test.go`

## Consumers

- Shared Claude settings publication — consumers: `./internal/authoringguard`, `./internal/flowpermissions`

## Verification

- `grep -qF 'windows.WaitForSingleObject(' internal/authoringguard/settings_lock_windows.go && grep -qF 'windows.ReleaseMutex(' internal/authoringguard/settings_lock_windows.go || exit 1; awk '/^func TestClaudeSettingsWritersShareLock\(/ {inside=1} inside && /runtime\.GOOS[[:space:]]*==[[:space:]]*"windows"/ {bad=1} /^}/ {inside=0} END {exit bad}' internal/flowpermissions/plan_test.go || exit 1; f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/authoringguard ./internal/flowpermissions -run '^(TestClaudeSettingsWritersShareLock|TestGuardSettingsRejectStalePlans|TestGuardSettingsRevalidateUndeclaredAndNoOpPlans)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestClaudeSettingsWritersShareLock TestGuardSettingsRejectStalePlans TestGuardSettingsRevalidateUndeclaredAndNoOpPlans TestClaudeSettingsWritersShareLock/contention/prepare TestClaudeSettingsWritersShareLock/contention/checkout_identity TestClaudeSettingsWritersShareLock/contention/apply TestClaudeSettingsWritersShareLock/contention/remove TestClaudeSettingsWritersShareLock/guard_first/apply TestClaudeSettingsWritersShareLock/guard_first/remove TestClaudeSettingsWritersShareLock/permissions_first/apply TestClaudeSettingsWritersShareLock/permissions_first/remove; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }; for os in linux darwin windows; do GOOS="$os" go build -buildvcs=false ./internal/authoringguard ./internal/flowpermissions || exit 1; done` — Reject the original stub and bypasses even on Linux. Require actual host cases and non-test builds for all three targets. Cross-builds establish source compatibility only.

## References

- `_prd.md` → User Stories 3 and 4, Core Features 15–18, Success Metric 2 and Non-Goals / Out of Scope.
- `_techspec.md` → Hook Entry Edit, Entry invariants, API Contract 2, Testing Approach and Build Order step 2.
- `task_17.md` → F4 requirements and Result. ADR-0444, ADR-0446 and ADR-0493.
- Microsoft Learn, [Mutex Objects](https://learn.microsoft.com/en-us/windows/win32/sync/mutex-objects), [Kernel Object Namespaces](https://learn.microsoft.com/en-us/windows/win32/termserv/kernel-object-namespaces), [WaitForSingleObject](https://learn.microsoft.com/en-us/windows/win32/api/synchapi/nf-synchapi-waitforsingleobject) and [FILE_ID_INFO](https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info) (Supervisor-verified references).

## Result

Skills loaded: implement-task, coding-guidelines, golang-concurrency, golang-error-handling, golang-testing, testing-boss, no-workarounds, systematic-debugging, context7-cli, tech-writer, evidence-gate.

Implemented the bounded Windows F4 slice in the three declared Go files. The Task status and graph remain Daemon-owned; no commit, publication, repository activation, live Claude proof, or cross-project message was performed.

Starting evidence: source inspection found `lockSettingsRoot` returned a successful no-op and both contention blocks in `TestClaudeSettingsWritersShareLock` returned early on Windows. This corroborates the Windows limitation in [the prior F4 observation](qa/qa-report-2026-12-13-04.md), Codex round 2 at `f75cf91b3335c5a56b46aff62a4a906a62968312`. It is source evidence, not a Windows runtime reproduction.

The Windows lock now uses the pinned x/sys bindings to query `FileIdInfo` through `root.Open(".")` and name one machine-wide `Global` mutex from the volume serial and full 128-bit file ID. There is no fallback: unavailable identity refuses the write, preventing per-writer key disagreement and ReFS ID truncation. Names contain no path or settings data; no lock file, persistent state, dependency or configuration was added. Default OS security applies.

Ownership/cleanup inspection:

- Directory-open or identity-query failure refuses before waiting; the opened directory is closed on every later return. Open-error diagnostics omit the path.
- Create/open requests only synchronization and mutex modification rights, with zero initial-owner flags. Null/invalid handles refuse. A valid handle plus `ERROR_ALREADY_EXISTS` proceeds to the wait; other errors close the handle and refuse.
- The goroutine is pinned immediately before the zero-timeout wait. `WAIT_OBJECT_0` returns a release closure that releases ownership, closes the handle and unpins on the acquiring goroutine. The shared contract comment requires keeping root open and releasing exactly once there.
- `WAIT_ABANDONED` confers ownership: release it, close the handle, unpin and refuse with a fresh-plan diagnostic. Contention, failed and unexpected waits close and unpin without releasing an unowned mutex. Failure cleanup errors are joined into the refusal.

Acceptance evidence on Linux:

| Criterion | Implementation and focused evidence |
| --- | --- |
| `contention/prepare` | Dedicated synchronized holder refuses preparation, proves the root stays empty, then joins before preparation and publication retries. Named case PASS. |
| `contention/apply`, `contention/remove` | Both real writers refuse while the holder owns the lock. Tests compare exact bytes, `os.SameFile`, the full preexisting stat mode on every OS, the retained Unix 0600 assertion, and absence of temporary residue. Permission and fresh guard retries succeed after joining the holder. Both named cases PASS. |
| `contention/checkout_identity` | Independently opened root and literal separator-dot alias have the same directory identity; alias refuses under contention, another disposable root acquires independently, and alias reacquires after release. Named case PASS. |
| `guard_first`, `permissions_first` | Both apply/removal cases retain stale refusal without byte mutation and fresh retries, exact hook bytes, personal rules, unrelated hooks and the confirmed permission state. All four named cases PASS. No selected case skips or returns early on Windows. |
| Lock scope and platform evidence | Inspection of guard PrepareDirectory/Apply and permission Apply confirms unchanged deferred release around authoritative revalidation, digest checks, temporary-file publication and final rename. Exact-byte/absence snapshots, identity/mode/no-op protections and unreadable/stale refusal remain unchanged. The explicit final-check-to-rename race with noncooperating editors remains. Whole affected packages PASS on Linux; non-test builds PASS for Linux, Darwin and Windows, separately. Runtime exclusion is observed only on Linux. |

Focused commands and outcomes (all Go commands after the initial cache refusal use `GOCACHE=/tmp/roundfix-task18-cache`):

- Initial `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/flowpermissions -run '^TestClaudeSettingsWritersShareLock$'`: environment refusal before tests, default Go cache is read-only.
- Same focused command with the temporary GOCACHE: exit 0, all eight named leaf cases PASS, no skips; apply/removal log nonblocking directory exclusion on `linux`.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/roundfix-task18-cache go test -count=1 ./internal/authoringguard ./internal/flowpermissions`: exit 0; whole packages PASS (0.039s and 0.195s). This is the final whole-unit run after implementation edits.
- `env GOCACHE=/tmp/roundfix-task18-cache GOOS=<target> GOARCH=amd64 go build -trimpath -buildvcs=false ./internal/authoringguard ./internal/flowpermissions`: separate exits 0 for `linux`, `darwin`, `windows`. These are non-test builds; Darwin and Windows runtime behavior was not exercised.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/roundfix-task18-cache GOOS=windows GOARCH=amd64 go test -c -o /tmp/roundfix-task18-flowpermissions.test.exe ./internal/flowpermissions`: exit 0; Windows test binary compiles, not executed.
- `gofmt` on the three Go files and `git diff --check`: exit 0.

Microsoft primary documentation checked for [CreateMutexExW](https://learn.microsoft.com/en-us/windows/win32/api/synchapi/nf-synchapi-createmutexexw), [WaitForSingleObject](https://learn.microsoft.com/en-us/windows/win32/api/synchapi/nf-synchapi-waitforsingleobject), and [FILE_ID_INFO](https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info); the checked-in module cache confirms the pinned binding signatures and valid-handle/ERROR_ALREADY_EXISTS behavior.

Windows runtime exclusion, cross-session alias behavior and abandoned-owner behavior remain unproved on this Linux host; no native Windows host was available in this Run. No declared Verification command or repository Verification was run; settlement belongs to the Daemon.
