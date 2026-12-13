---
task: task_14
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: backend
complexity: high
verification: independent
---

# Task 14: Keep the guard bound to the governing project and its current settings

## Overview

Protect the shared settings a person maintains while installing or removing the guard. Decide each covered call from the first repository responsible for the artifact. These are standing Codex findings from gZdT1M, round 1 on `52537618af28f31c804af49ffe559ed78f9c07e1`, after QA of `8cf3683f`.

## Requirements

1. MUST address F1 (2026-12-13, unsafe settings paths). Anchor planning, reads, same-directory temporary creation, cleanup and atomic replacement to the intended checkout with the repository-root capability used for generated authors or an equivalent. Refuse unsafe parent or leaf paths, links, non-regular files and changed directory identity, including during apply and undeclared removal. A prior pathname check alone is insufficient. Keep planning read-only, handle genuinely absent paths, and use confined reads for the guard's read-only Doctor check. Never print settings contents.
2. MUST address F2 (2026-12-13, stale plans). Bind plans to existence, file identity, contents and permissions. Revalidate on apply and as close as possible to publication, including the absence case. Refuse intervening creation, loss, same-byte replacement, mode-only or content changes with a fresh-install diagnostic. Preserve the newer state and clean up temporary files on every exit. Serialize cooperating Roundfix writers where supported, identify the coverage and residual external-editor race in the Result, and make no claim of filesystem compare-and-swap. Preserve mode, atomic visibility and unchanged file identity on a no-op.
3. MUST address F3 (2026-12-13, activation before authors). Complete settings and generated-file preflight before any installer write. Publish a new or replacement guard only after successful skill and author installation. Remove the guard before deleting its supporting authors when withdrawing the declaration. On failure or cancellation leave no newly active guard without authors and retain authors if guard removal failed. Distinguish preflight refusal from late failure, without promising rollback of unrelated installation writes. Preserve API Contract 2 including typed settings errors, file, reason, remedy, stderr and exit 2 for skills install or 1 for the Baseline skills stage. Never report a failed publication as success.
4. MUST address F4 (2026-12-13, irrelevant session configuration). Discover and evaluate the target checkout first. Stop on either its refusal or its silent decision for an exact declared author. Consult a distinct session checkout only if needed. Distinguish no governing candidate from a governing silent decision. A genuine error resolving a required candidate still ends silently. Preserve Guard invariants 1–8, including Run Marker and early name checks, sibling checkouts, external Spec Roots and the exact denial reason.
5. MUST address F5 (2026-12-13, equivalent folders). At the CLI boundary resolve the configured Spec Root and actual target parent consistently, including directory aliases and relative input. Resolve existing ancestors and keep valid uncreated suffixes. Preserve repository boundaries, direct Spec folder depth and archive exclusions. Leave ambiguous, invalid or unreadable state silent. Never open the target file or change the pure decision's I/O contract. Keep the same five kinds, exact author identities and Write/Edit scope.
6. MUST address F10 (2026-12-13, inserted members). Match local sibling indentation and line endings when inserting missing `hooks` or `PreToolUse`, including nested objects whose style differs from the root. Keep compact objects compact and preserve the final newline state. Use two spaces for a new file. Preserve unrelated bytes, mode, strict parsing, old-entry replacement, duplicate handling, idempotence and Entry invariant 5 on removal.
7. MUST use deterministic tests with disposable, test-owned directories and inert bytes only. Check boundaries through controlled fixtures and ordered operations, without live reproductions, external targets, timing races, privileged assumptions or production test switches. Strengthen `TestEditIsIdempotentAndRoundTrips` beyond state inspection. In `TestInstallNeverWritesOrRemovesThroughALinkOutOfTheRepository` update only the earlier shared-parent refusal diagnostic if settings preflight now reports it first. Keep all preservation assertions and the agents-only cases. Add the named regression tests below in the ordinary owning test files. Keep every bounded test unchanged.
8. MUST explain project confinement, install order, stale refusal and retry in the setup reference and affected guides. Distinguish a preflight failure from a settings change during installation. Document the first governing repository and equivalent folders without expanding enforcement. Check both reference copies in `TestGuardInstallationGuidance`. Use only the three governed interfaces `.agents/skills/roundfix/references/setup.md`, `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md` within the original grant. The entry files change only for recorded skill versions. Run `make skills-sync`, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, `make skills-sync`, `make baseline-digests` and `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`. Expect only the listed mirrors, version record and guide fingerprints as fallout. Check the guide record with the same test without its record flag.
9. MUST check Context with the speccheck package’s `GovernedPath` before editing and measure actual outputs against `_authorization.md`. Keep `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset. Launch no Claude Code session. Install only in disposable fixtures. Keep this project's settings, generated agents, permissions, profiles, models, fallbacks, releases and authority unchanged. Use separate temporary logs outside the repository and clean them and all fixtures even on failure. Report any additional required grant or output by exact path before touching it and continue independent work.

## Subtasks

- [ ] Characterize both installation paths and the decision paths. Record which regression assertions fail before repair.
- [ ] Confine and revalidate settings operations, preserve local formatting and order publication with author changes.
- [ ] Resolve candidates lazily and check folder identity before the pure decision.
- [ ] Exercise both command surfaces, update the installation and hook guidance and record focused evidence by finding.

## Acceptance Criteria

- [ ] F1 and F2 tests cover declared and undeclared planning, parent and leaf refusals, changes after planning, every stale dimension and successful fresh retry. Compare whole snapshots including mode and absence of temporary residue. Doctor remains read-only. No-op apply preserves identity.
- [ ] F3 tests exercise first install, replacement, withdrawal and controlled failures at author write and guard removal. Verify the ordering even when a failure occurs after successful preflight. Show the actual guard and author state after each, zero installer writes on rejected preflight and both full diagnostic streams and exits. A successful reinstall is stable.
- [ ] F4 and F5 tests prove the lower-priority loader is unused for both decisions, even with invalid session config, and used when necessary. Cover genuine required errors, no owner, sibling and external roots, both spellings of one directory, absent file and folder, unrelated and archived paths. Compare complete denial output and silent calls including both streams and exit.
- [ ] F10 tests compare independently specified full bytes after add, reinstall, replacement and removal across compact, tab, four-space, mixed nesting, CRLF, no-final-newline and empty inputs. Require exact add/remove restoration with existing arrays, empty or populated. When containers were absent, compare the exact retained empty containers required by Entry invariant 5 and all original bytes separately. Do not derive expectations from the editor.
- [ ] Only the three governed interfaces in Requirement 8 and ordinary Context paths change. The mirrors, version record and guide fingerprints validate. Report changed paths, writer coverage and any residual race.

## Context

- instruction: `docs/agents/specific-repository.md`
- interface: `internal/authoringguard/entry.go`
- interface: `internal/authoringguard/entry_test.go`
- interface: `internal/authoringguard/guard.go`
- interface: `internal/authoringguard/guard_test.go`
- interface: `internal/cli/hook.go`
- interface: `internal/cli/hook_test.go`
- interface: `internal/cli/authoring_write_guard_test.go`
- interface: `internal/cli/doctor.go`
- interface: `internal/cli/doctor_write_guard_test.go`
- interface: `skills/skills.go`
- interface: `skills/authoring.go`
- interface: `skills/authoring_test.go`
- interface: `skills/roundfix_layout_test.go`
- interface: `.agents/skills/roundfix/references/setup.md`
- interface: `skills/roundfix/references/setup.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/user-guide/commands/skills.md`
- interface: `docs/user-guide/commands/baseline.md`
- interface: `docs/user-guide/commands/hook.md`
- interface: `docs/user-guide/configuration.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- Settings edit and installation — consumers: `./internal/authoringguard`, `./skills`
- Hook decisions and installation reports — consumers: `./internal/cli`

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/authoringguard -run '^(TestGuardSettingsStayWithinTheProject|TestGuardSettingsRejectStalePlans|TestGuardEntryUsesLocalIndentation|TestPlanFileAppliesAtomically|TestEditKeepsEveryByteOutsideTheEntry|TestEditIsIdempotentAndRoundTrips)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestGuardSettingsStayWithinTheProject TestGuardSettingsRejectStalePlans TestGuardEntryUsesLocalIndentation TestPlanFileAppliesAtomically TestEditKeepsEveryByteOutsideTheEntry TestEditIsIdempotentAndRoundTrips; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f"` — Confined plans, stale refusals and exact bytes.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./skills -run '^(TestInstallOrdersGuardPublication|TestInstallNeverWritesOrRemovesThroughALinkOutOfTheRepository|TestInstallAppliesTheDeclarationAndASecondRunChangesNothing|TestInstallRemovesOnlyItsOwnLeftOverSubagents)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestInstallOrdersGuardPublication TestInstallNeverWritesOrRemovesThroughALinkOutOfTheRepository TestInstallAppliesTheDeclarationAndASecondRunChangesNothing TestInstallRemovesOnlyItsOwnLeftOverSubagents; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f"` — Installation order on both success and failure.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/cli -run '^(TestGuardSettingsRefusalStreams|TestDoctorConfinesGuardInspection|TestHookStopsAtTheGoverningRepository|TestHookComparesResolvedSpecFolders|TestHookAuthoringWriteDecidesForASiblingCheckout|TestDoctorReportsTheAuthoringWriteGuard|TestBaselineUpdateReportsTheWriteGuardEntry)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestGuardSettingsRefusalStreams TestDoctorConfinesGuardInspection TestHookStopsAtTheGoverningRepository TestHookComparesResolvedSpecFolders TestHookAuthoringWriteDecidesForASiblingCheckout TestDoctorReportsTheAuthoringWriteGuard TestBaselineUpdateReportsTheWriteGuardEntry; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f"` — Independent CLI regressions for refusal, resolution and reporting.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./skills -run '^(TestGuardInstallationGuidance|TestAuthorialSkillSync|TestEveryOwnedSkillVersionIsRecorded)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestGuardInstallationGuidance TestAuthorialSkillSync TestEveryOwnedSkillVersionIsRecorded; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f"` — Both setup references describe stale plans and fresh installation.

## References

- `_prd.md` → User Stories 1–6, Core Features 7–21 and 24, Success Metric 2, Decisions on verification and activation.
- `_techspec.md` → Interfaces, Data Models, API Contracts 1–3, Surface Transcripts 1–4, Testing Approach and Build Order 1–3.
- ADR-0493 and ADR-0494. See Tasks 01–05 for the original contracts.


## Result

Skills loaded: implement-task, coding-guidelines, systematic-debugging, no-workarounds, golang-cli, golang-context, golang-concurrency, golang-error-handling, golang-structs-interfaces, golang-testing, testing-boss, tech-writer, evidence-gate, agentic-cli-design.

Implemented the Task slice; status and settlement remain Daemon-owned. No declared Verification command, repository Verification, commit, push, PR, live hook proof or Claude Code session was run. All installations used disposable test-owned fixtures. `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` remained unset.

### Characterization and implementation evidence

- F1/F2: Before repair, `go test ./internal/authoringguard -run '^TestGuardSettings'` rejected the new assertions: all five stale dimensions (creation, loss, same-byte replacement, mode, contents) were accepted, as were both declared and undeclared parent links. Planning now reads through `os.Root`, refuses linked/non-regular parents and leaves, and captures checkout, directory and file identity, bytes and permissions without writing. Apply checks its opened checkout and pathname identity, revalidates before work and immediately before publication, creates temporary files and renames/cleans through the anchored settings directory, and preserves the original mode. No-op apply revalidates and retains the file identity. Doctor uses the same confined read-only snapshot. `TestGuardSettingsStayWithinTheProject`, `TestGuardSettingsRejectStalePlans`, supplementary undeclared/no-op/non-regular cases, and the strengthened existing atomic/no-op test exercise these boundaries with inert bytes and ordered filesystem operations, including fresh retry and residue checks.
- F3: All settings and generated-author preflight finishes before installer writes. A missing shared `.claude` directory is prepared and bound after preflight, before authors need it. New/replacement guard publication follows successful skill and author writes; withdrawal removes the guard before author deletion. Settings publication errors retain `WriteGuardError`, including late stale refusal. `TestInstallOrdersGuardPublication` covers first install, replacement, withdrawal, rejected preflight with an unchanged whole snapshot, cancellation, controlled author-write failure and controlled guard-removal failure after preflight, plus stable successful retry. `TestGuardSettingsRefusalStreams` compares complete stdout/stderr and exits 2 and 1 for skills install and Baseline skills-stage failure reporting. The earlier shared-parent diagnostic alone changed in `TestInstallNeverWritesOrRemovesThroughALinkOutOfTheRepository`; its preservation assertions and agents-only cases remain.
- F4/F5: Target repository discovery and evaluation precede lazy session discovery. A governing denial or exact-author silent decision stops traversal; required resolution/configuration errors remain silent. Configured Spec Root and actual target parent resolve existing ancestors consistently and retain absent suffixes, without opening the target. `TestHookStopsAtTheGoverningRepository` explicitly refuses any session-project environment lookup for either governing outcome, with invalid lower-priority configuration also present. Alias, relative, absent-folder/file, archive and unrelated-path cases compare full output through `TestHookComparesResolvedSpecFolders`; session fallback/external root, required errors and no owner have supplementary coverage. The existing sibling-checkout test remains unchanged. The pure decision and its denial text remain unchanged.
- F10: Missing members use direct sibling indentation and local line endings; compact objects stay compact and existing final-newline bytes stay intact. `TestGuardEntryUsesLocalIndentation` specifies complete expected bytes for compact, tab, four-space, mixed nesting, CRLF, empty/populated arrays and no-final-newline cases after add, reinstall, replacement and removal. `TestEditIsIdempotentAndRoundTrips` now asserts exact retained-container bytes, including the absent-file two-space default, beyond Inspect state. Existing strict parsing, duplicate ownership and unrelated-byte tests remain.
- Guidance: The canonical setup reference and four affected guides explain confinement, preflight versus late refusal, ordering, fresh retry, the governing repository and equivalent folders. `TestGuardInstallationGuidance` checks both canonical and embedded mirror references. Entry-file edits contain only generated version changes.

### Focused checks and remaining signal

- Final whole-package run: `go test -count=1 ./internal/authoringguard ./skills ./internal/cli`. `internal/authoringguard` passed (0.045s), `skills` passed (6.559s). `internal/cli` ran whole and reported one failure (377.380s): unchanged bounded `TestBaselineMacroJourneysPublicCLI/cross-clone_apply`, `internal/cli/baseline_release_gate_test.go:467`, got exit 3 with `Baseline Plan preimage is stale at ".agents/skills/context7/SKILL.md"`. No Task regression reported a failure. The bounded test and Baseline implementation were left unchanged. This whole-package result is not a passing CLI gate.
- `go test -count=1 -tags docscontract ./internal/docscontract`: passed (239.667s) against the final stable tree.
- `GOOS=windows go build ./internal/authoringguard` and `GOOS=darwin go build ./internal/authoringguard`: both exit 0 after the final implementation edit.
- Required generators ran successfully in order: `make skills-sync`; `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`; `make skills-sync`; `make baseline-digests`; `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`. Roundfix is recorded as 0.1.316. Baseline regeneration retained no final Baseline-file changes. The guide record was checked successfully with the same docscontract test without its record flag.
- Early broad runs overlapped subsequent implementation edits and reported suiteguard boundary changes and intermediate stale-parent failures. Those are superseded by the final stable whole-package results above; no passing claim relies on those early runs.
- Follow-up outside this slice: investigate the unchanged bounded cross-clone Baseline preimage failure named above. Its cause was not established here; repairing its fixture or implementation is separate work, and no bounded test was modified.

### Writer coverage, residual race and scope

Cooperating settings `PrepareDirectory` and `Apply` operations lock the stable checkout directory with nonblocking Unix flock. A contending writer refuses rather than waiting indefinitely. Windows has snapshot validation without that directory lock. Planning and Doctor remain read-only and do not lock or create a lock file. The lock covers settings operations, not the complete skill/author installation. An external editor can still change a name after final revalidation and before atomic rename; this implementation makes no filesystem compare-and-swap claim and promises no rollback of unrelated installation writes.

The `speccheck.GovernedPath` overlay probe classified every Context path before editing and then classified the two added platform helpers. The only changed Governed Paths are `.agents/skills/roundfix/references/setup.md`, `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md`, all within `_authorization.md`; the latter pair changed only for recorded versions. No additional grant was used. Settings, generated agents, permissions, profiles, models, fallbacks, releases, authority records, other Task files and `_tasks.md` remain unchanged. The pre-existing Daemon status transition from pending to in_progress was preserved.

Changed ordinary implementation/test paths: `internal/authoringguard/entry.go`, `internal/authoringguard/entry_test.go`, `internal/authoringguard/settings_lock_unix.go`, `internal/authoringguard/settings_lock_windows.go`, `internal/cli/hook.go`, `internal/cli/hook_test.go`, `internal/cli/doctor.go`, `internal/cli/doctor_write_guard_test.go`, `internal/cli/authoring_write_guard_test.go`, `skills/skills.go`, `skills/authoring.go`, `skills/authoring_test.go`, `skills/roundfix_layout_test.go`. The two lock helpers are new ordinary source paths for Daemon path recording.

Changed documentation/generated ordinary paths: `skills/roundfix/references/setup.md`, `skills/testdata/owned-skill-versions.json`, `docs/user-guide/commands/skills.md`, `docs/user-guide/commands/baseline.md`, `docs/user-guide/commands/hook.md`, `docs/user-guide/configuration.md`, `docs/references/behavior-surfaces.json`, and this Task's Result. The generated guide record changed only the four guide fingerprints. Temporary logs were kept outside the repository and automatically removed; the overlay probe and its fixtures were also removed. `git diff --check` reported no whitespace errors before handback.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/authoringguard/settings_lock_unix.go`
- `internal/authoringguard/settings_lock_windows.go`
