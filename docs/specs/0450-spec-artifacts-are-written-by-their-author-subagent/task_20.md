---
task: task_20
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: pending
type: backend
complexity: high
verification: independent
---

# Task 20: Bind Claude settings writes to the locked root and validate effective policy

## Overview

A redirected checkout name can send a confirmed permission update to a different checkout while the first holds the lock. A YAML merge can also bypass the project boolean check or make ignored user settings fail installation. Keep the writer on the checkout it locked and make both stages of configuration loading use the same effective values.

## Requirements

1. MUST address Codex Correction Review findings `3dd92fbf:F1` and `3dd92fbf:F2` of 2026-12-13 under decision 144. Use the existing interfaces in Context. Change `internal/config/config.go` only if the loader needs to carry the same effective mapping through validation and typed decoding. Record why if used. Stop before expanding scope. Keep decisions 129 and 132, the grant, ADRs, real settings, permissions, agents, configuration, Behavior Surface Record and tooling intact.
2. MUST keep Claude apply and removal in `flowpermissions.Apply` on the same open `*os.Root` passed to `authoringguard.LockSettingsRoot`. Use it for both authoritative plan reads, component and target checks, directory creation, mode lookup, temporary file creation, writes, close, cleanup and atomic rename. Never reopen through the external checkout name under lock. Release on every exit after cleanup, then close the root.
3. MUST compare the confirmed preview digest over exact input bytes or absence before mutation and again before replacement. Refuse a mismatch with `ErrPreviewChanged`. Keep the newer file and require fresh confirmation. Retain unreadable and unwritable errors, nonblocking contention, confined directory links, refusal of target links and escapes, no-op identity, file modes and every unrelated byte. Preserve preview, confirmation, the Flow Command List, other harnesses and the guard's lock contract. Document the remaining race with noncooperating editors after the last check.
4. MUST apply the pinned YAML decoder's merge and alias precedence to `skills`, including a top-level `<<` that supplies the entire mapping. Share the effective mapping and scalar tags across `prepareAuthoringConfig`, `validateAuthoringMapping` and strict typed decoding. Explicit keys win in either order. Earlier mappings in a merge sequence win over later ones. Validate the winning Project Config before coercion. Require a scalar tagged `!!bool` for `skills.defer_claude_authoring_guard`, default false when omitted, independently of the Claude declaration. Preserve author validation, unknown-key errors and strict decoding.
5. MUST discard all effective User Config `skills` before validation and typed decoding, even if malformed or hidden behind a direct key that is removed. Emit the existing skills warning once per load when present. Preserve unrelated settings, shared alias data, project precedence and errors outside the ignored mapping.
6. MUST use inert temporary checkouts and homes with `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset. Start no Claude session. Keep repository deferral true. Use ordered operations without sleeps, races or production test switches. Keep existing tests and assertions.

## Subtasks

- [ ] Add the two named regressions in the existing test files. Before each fix, demonstrate the defect with runnable assertions against the old behavior. Record each command, exit and failing observation by reviewed head and finding in the Result.
- [ ] Exercise the real locked operation deterministically by redirecting the checkout alias from A to B after opening and locking A. Check both trees on success and failure.
- [ ] Repair the writer and repeat contention, both publication orders, stale retry and path boundary checks.
- [ ] Exercise the real `config.Load` with direct and merged fixtures, then align validation, filtering and decoding. Record named outcomes and the actual paths changed.

## Acceptance Criteria

- [ ] `TestClaudeSettingsUseLockedRoot/read` distinguishes A and B by their snapshots. A confirmation for A succeeds against A. A digest valid for B alone fails against A without touching either checkout. In `apply` and `remove`, start with matching bytes so a digest comparison alone cannot expose a wrong destination. Only A receives the confirmed changes. Check identity and mode on B, the expected mode on A, and exact bytes for the guard, personal permissions and unrelated hooks on both. Neither tree retains temporary files.
- [ ] In `absent`, create missing directories and settings under A while B stays untouched. In `stale`, change A after preview and separately before publication. Require refusal without overwriting the newer state, release and successful fresh retry. Preserve the original lock and path controls, including alias exclusion, distinct-root progress and both actions in both writer orders. Report actual host observations separately from cross-builds.
- [ ] `TestEffectiveSkillsPolicy/project` loads direct and inherited true, false and omission with and without authors. Reject quoted booleans, `"on"`, null, numbers, sequences and mappings with `skills.defer_claude_authoring_guard must be a boolean`. Reject unsupported keys and malformed declarations through the existing errors.
- [ ] In `user`, ignore direct, inherited and combined user skills, including a bad sequence under a valid direct key. Assert the exact warning once, none without skills, the winning project boolean and declaration, and surviving independent options. In `precedence`, cross valid and invalid winners and shadowed values in both orders and merge sequences. Include aliases reused outside skills. Accept a valid winner even when it shadows an invalid value. Reject an invalid winner even when the fallback is valid.

## Context

- interface: `internal/flowpermissions/plan.go`
- interface: `internal/flowpermissions/plan_test.go`
- interface: `internal/config/authoring.go`
- interface: `internal/config/authoring_test.go`
- interface: `internal/config/config.go`
- instruction: `internal/flowpermissions/boundary_test.go`
- instruction: `internal/authoringguard/entry.go`
- instruction: `internal/authoringguard/settings_lock_unix.go`
- instruction: `internal/authoringguard/settings_lock_windows.go`

## Consumers

- Confirmed Claude permission writes — consumers: `./internal/flowpermissions`
- Effective project skills policy — consumers: `./internal/config`

## Verification

- `unset ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF || exit 1; f="$(mktemp)" || exit 1; trap 'rm -f "$f"' 0; go test -count=1 -v ./internal/flowpermissions -run '^(TestClaudeSettingsUseLockedRoot|TestClaudeSettingsWritersShareLock|TestPermissionPathBoundary|TestPlan|TestApply|TestPermissionPlanEdges|TestOnlyTheCommandAndTheReportsUseTheList)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestClaudeSettingsUseLockedRoot TestClaudeSettingsWritersShareLock TestPermissionPathBoundary TestPlan TestApply TestPermissionPlanEdges TestOnlyTheCommandAndTheReportsUseTheList TestClaudeSettingsUseLockedRoot/read TestClaudeSettingsUseLockedRoot/apply TestClaudeSettingsUseLockedRoot/remove TestClaudeSettingsUseLockedRoot/stale TestClaudeSettingsUseLockedRoot/absent; do grep -qE "^[[:space:]]*--- PASS: $t " "$f" || { cat "$f"; echo "missing PASS for $t" >&2; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }` — Require the redirected-root cases and existing publication, contention and confinement checks to pass.
- `unset ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF || exit 1; f="$(mktemp)" || exit 1; trap 'rm -f "$f"' 0; go test -count=1 -v ./internal/config -run '^(TestEffectiveSkillsPolicy|TestDeferClaudeAuthoringGuardProjectConfig|TestTheAuthoringModelDeclarationRefusesWhatItDoesNotKnow|TestUserConfigIgnoresTheAuthoringModelDeclaration)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestEffectiveSkillsPolicy TestDeferClaudeAuthoringGuardProjectConfig TestTheAuthoringModelDeclarationRefusesWhatItDoesNotKnow TestUserConfigIgnoresTheAuthoringModelDeclaration TestEffectiveSkillsPolicy/project TestEffectiveSkillsPolicy/user TestEffectiveSkillsPolicy/precedence TestTheAuthoringModelDeclarationRefusesWhatItDoesNotKnow/skills_key; do grep -qE "^[[:space:]]*--- PASS: $t " "$f" || { cat "$f"; echo "missing PASS for $t" >&2; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }` — Require the effective policy matrix and the existing strict loading and warning checks to pass.

## References

- [PRD](_prd.md) → User Stories 3 and 4, Core Features 15–18, Success Metric 2 and Verification of F3 under decision 129.
- [TechSpec](_techspec.md) → Settings writer and effective YAML policy (Task 20), Project installation policy, Regression evidence for Tasks 20 and 21, Decision 144 scope and finding identities, Build Order step 8.
- [Task 17](task_17.md) and [Task 18](task_18.md) → Shared writer checks. [Task 19](task_19.md) → Project policy and historical `f75cf91b:F3` fix. ADR-0446 and ADR-0501.
