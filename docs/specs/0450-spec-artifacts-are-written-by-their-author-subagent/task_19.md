---
task: task_19
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: backend
complexity: high
---

# Task 19: Defer the Authoring Write Guard during project skills installation

## Overview

A skills refresh can publish a guard before the Supervisor knows whether a Run can write its Task record. Let a project defer the guard while refreshing skills and authors through either installation route. Keep ordinary adopters on the current installation and removal policy.

## Requirements

1. MUST address Codex round 2 F3 of 2026-12-13 on `f75cf91b3335c5a56b46aff62a4a906a62968312` under Marcio’s decision 129. Decision 125 covered planning alone. Before implementation or consuming delivery, verify the separate antecedent grant from PR #1099 in both this Run’s `HEAD` and its current Delivery Base.

   The Supervisor replayed the production settlement checks without writing files. The checks selected the merge base of `HEAD` with the fetched `refs/remotes/origin/main` as the Delivery Base. That merge base was the grant commit below. The checks reported no prospective findings for `.roundfixrc.yml` or `docs/agents/specific-repository.md`. The old local `main` is outside that calculation. Historical QA head `b76b5648` retains Delivery Base `56cc33c4173f7ca790541e888eb08f6822d7d115`, whose grant excludes `.roundfixrc.yml`.

   Recompute the Delivery Base in the new Run. Run this Bash block from the repository root. It reads existing Git objects and refs.

   ```bash
   (
     set -eo pipefail
     grant=a809e0c8f00b1804a723ae7e99c0824ace89eb38
     record=docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/_authorization.md
     digest=b0a8be0f56f1da444b07b030833ffa513a8f08e70858c76784f5d4f2dd6c8fef
     base=$(git merge-base HEAD refs/remotes/origin/main)
     git merge-base --is-ancestor "$grant" HEAD
     git merge-base --is-ancestor "$grant" "$base"
     printf '%s  %s\n' "$digest" "$record" | shasum -a 256 -c -
     for rev in "$grant" HEAD "$base"; do
       git cat-file blob "$rev:$record" | cmp - "$record"
     done
     printf 'Delivery Base %s\n' "$base"
     sed -n -e '/^status:/p' -e '/^consuming:/p' \
       -e '/^  - \.roundfixrc\.yml$/p' -e '/^  - docs\/agents\/specific-repository\.md$/p' \
       -e '/^operations:$/,/^---$/p' -e '/^## Decision 129$/,/^## How the list was measured$/p' \
       -e '/^## Limits$/,$p' "$record"
   )
   ```

   Check the verbatim output for `status: approved`, `consuming: 0450-spec-artifacts-are-written-by-their-author-subagent` and exactly `implement`, `commit`, `push`, `pull_request` and `merge` under `operations`. Require both governed paths and enforce Decision 129 and Limits in full. Decision 129 restricts the change in `.roundfixrc.yml` to the boolean `skills.defer_claude_authoring_guard: true` and grants the matching local hold in `docs/agents/specific-repository.md`. A planning copy, a later main tip alone or a grant in the consuming change is insufficient. Stop before any protected write or consuming delivery on a failed check, missing proof, changed record, conflict or scope drift. Never edit the grant.
2. MUST stay within the TechSpec’s Exact F3 implementation files. Recheck ordinal 0501 against the tree and other active claims before writing. Report a collision without renumbering. The governed changes are `.roundfixrc.yml` for the true boolean under the existing skills mapping and `docs/agents/specific-repository.md` for the dated local hold. Preserve every other setting, model, effort and fallback. Leave actual Claude settings, permissions, generated agents, dependencies, workflows, CI, versions and catalog untouched.
3. MUST implement Project installation policy in the existing overlay. Accept `defer_claude_authoring_guard` under `skills` as a YAML boolean scalar, default false. Reject quoted booleans, nulls, numbers, other strings, sequences and mappings before installation with `skills.defer_claude_authoring_guard must be a boolean`. Keep unknown keys invalid. Ignore user skills before validation and warn once. Update the expected supported keys in the `skills_key` case of `TestTheAuthoringModelDeclarationRefusesWhatItDoesNotKnow` and preserve its other cases.
4. MUST pass the declaration and boolean independently from one Project Config load at the resolved root to the same installer for `roundfix skills install --target project` and the applied skills stage of `roundfix baseline update`. Cover a nested caller and a Baseline target distinct from the caller. Preserve declaration readers, cancellation, errors, preview, directory overrides, non-project targets and `--no-skills`. Add no override, remote or name check, file heuristic or inference from proof.
5. MUST skip guard planning, inspection, directory preparation, locking and both publication sites when true, even without a declaration. Keep ordinary skills, Declared Skill Headers, generated author installation and cleanup, lock recording and independent failures. Report `deferred` from the successful project installation even when it is the sole authoring result. Never treat it as a file action, a disabled guard or evidence of installation. Preserve Doctor’s physical findings and hook decisions.
6. MUST retain Entry invariants and failure order for absent and false. Preflight before installation writes, confine access, retain writer exclusion, refuse stale snapshots and require a fresh retry. Publish additions and replacements after successful skills and authors. Remove the owned entry before author cleanup on withdrawal. Preserve personal permissions, hooks and the Flow Command List. Keep settings contents out of reports.
7. MUST write the accepted amendment with lifecycle metadata and the narrow publication exception. Keep ADR-0493 accepted, add `amended_by: [ADR-0501]` and a dated `Amended by ADR-0501 (YYYY-MM-DD)` notice beside the affected text in the same change. Preserve the deny-only rule and ADR-0494. In the three existing guides explain project precedence, both routes, default and withdrawal, exact reports, the Doctor warning that reinstall cannot clear during deferral, and the Baseline skip. Sweep guides and both skill copies for conflicting instructions and report conflicts outside scope. Include the setup reference and its mirror in the scope report because both describe unconditional removal on withdrawal. Leave both copies unchanged.
8. MUST regenerate the existing Behavior Surface Record (`docs/references/behavior-surfaces.json`) after the source edits and before Verification. Marcio’s decision 132 adds only this ordinary derived output. Run the grant’s exact command `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`. Stop and report to the Supervisor if any of the four required fingerprints is missing or unchanged, if the record differs in any other way or if regeneration changes another file. Never hand-edit the record or weaken or bypass the gate.
9. MUST use inert disposable repositories and isolated product homes. Keep `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset. Start no Claude Code and run neither installer against this repository. The Supervisor owns the real Run Exemption Proof from 2026-12-14 BRT onward, independent of migration and preserving ongoing Runs. Even success leaves the hold in place. Lifting it and writing the entry through either route require separate express activation authority. No release or rollout.

## Subtasks

- [ ] Verify the antecedent grant, scope and ordinal. Record the current two installation paths and reproduce the risk in disposable fixtures.
- [ ] Cover the project overlay and route both commands through the shared policy.
- [ ] Exercise installer preservation, failure ordering and convergence with deferral on and off.
- [ ] Verify exact reports and negative controls through both CLI paths.
- [ ] Apply the local hold and ADR amendment, align the three guides and account for the measured delta.
- [ ] Regenerate the Behavior Surface Record and compare the resulting diff with the four fingerprints in Exact F3 implementation files.

## Acceptance Criteria

- [ ] The Task delta matches Context. The governed delta is the single boolean in `.roundfixrc.yml` and the matching rule in `docs/agents/specific-repository.md`. Compare the existence, bytes and mode of `.claude/settings.json` and checked-in agents with the Delivery Base. The original settings grant remains unused.
- [ ] The four new tests in Targeted acceptance for Task 19 pass by name. Both routes use the target project even with a nil declaration. A true or invalid value in User Config cannot defer installation. Invalid project values prevent installation.
- [ ] For each route with true, with and without phases, compare absence or exact bytes, SHA-256 and mode before and after every call for missing, personal, already guarded and invalid settings. Withdrawal preserves even a preinstalled entry. Replay the same inputs with just the project switch changed to prove what caused the report. Test an unrelated installation failure without a false success report.
- [ ] Each successful deferred text call prints `Authoring Write Guard: .claude/settings.json deferred` exactly once on stdout with exit 0. Baseline JSON decodes to the path and action of API Contract 2 even without headers or authors. No skipped, non-project or ordinary install reports deferral.
- [ ] For each route with the key absent and explicitly false, verify creation, addition, replacement, unchanged reinstall, refusal without mutation and withdrawal. Compare all bytes outside the entry, including exact restoration in a seeded array. Repeat removal and require no guard report. Lifting deferral in fixtures resumes normal behavior.
- [ ] After each successful repeat compare installed skill hashes, generated files and cleanup, headers, lock entries and fixture Project Config. Check expected stderr notices and both failure exits against API Contract 2.
- [ ] Regeneration changes only the existing fingerprints for `config keys`, `guide docs/user-guide/configuration.md`, `guide docs/user-guide/commands/skills.md` and `guide docs/user-guide/commands/baseline.md`. All four change and `TestTheSkillCoverageMapIsCurrent` passes without the record flag.
- [ ] The amendment, dated notice, rule and guides agree on the hold and default. Record all named outcomes, actual paths and any remaining discrepancies. F3 stays standing for official disposition on the fix and fresh QA evidence.

## Context

- interface: `.roundfixrc.yml`
- interface: `docs/agents/specific-repository.md`
- interface: `docs/adr/0493-the-skills-installation-keeps-one-deny-only-hook-entry-in-a-projects-claude-code-settings-file.md`
- creates: `docs/adr/0501-a-project-may-defer-installation-of-its-authoring-write-guard.md`
- interface: `internal/config/authoring.go`
- interface: `internal/config/authoring_test.go`
- interface: `internal/cli/authoring_models.go`
- interface: `internal/cli/cli.go`
- interface: `internal/cli/baseline_update.go`
- interface: `internal/cli/authoring_models_test.go`
- interface: `skills/skills.go`
- interface: `skills/authoring_test.go`
- interface: `docs/user-guide/configuration.md`
- interface: `docs/user-guide/commands/skills.md`
- interface: `docs/user-guide/commands/baseline.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- Project installation policy — consumers: `./internal/config`, `./internal/cli`, `./skills`
- Guard reports and guide fingerprints — consumers: `./internal/cli`, `./internal/docscontract`

## Verification

- `grep -q '^func TestDeferClaudeAuthoringGuardProjectConfig(' internal/config/authoring_test.go || exit 1; f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/config -run '^(TestDeferClaudeAuthoringGuardProjectConfig|TestTheAuthoringModelDeclarationRefusesWhatItDoesNotKnow|TestUserConfigIgnoresTheAuthoringModelDeclaration)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestDeferClaudeAuthoringGuardProjectConfig TestTheAuthoringModelDeclarationRefusesWhatItDoesNotKnow TestUserConfigIgnoresTheAuthoringModelDeclaration TestTheAuthoringModelDeclarationRefusesWhatItDoesNotKnow/skills_key; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }` — Prove strict project decoding and user isolation.
- `grep -q '^func TestInstallDefersClaudeAuthoringGuard(' skills/authoring_test.go || exit 1; f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./skills -run '^(TestInstallDefersClaudeAuthoringGuard|TestInstallOrdersGuardPublication)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestInstallDefersClaudeAuthoringGuard TestInstallOrdersGuardPublication; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }` — Prove preservation and ordinary publication order.
- `grep -q '^func TestSkillsInstallDefersClaudeAuthoringGuard(' internal/cli/authoring_models_test.go || exit 1; grep -q '^func TestBaselineUpdateDefersClaudeAuthoringGuard(' internal/cli/authoring_models_test.go || exit 1; f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/cli -run '^(TestSkillsInstallDefersClaudeAuthoringGuard|TestBaselineUpdateDefersClaudeAuthoringGuard|TestSkillsInstallReportsTheWriteGuardEntryUnchanged|TestSkillsInstallRemovesTheWriteGuardEntryWithoutADeclaration|TestSkillsInstallAddsTheWriteGuardEntryAndKeepsAPersonsSettings|TestSkillsInstallRefusesASettingsFileItCannotEdit|TestBaselineUpdateReportsTheWriteGuardEntry|TestGuardSettingsRefusalStreams)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestSkillsInstallDefersClaudeAuthoringGuard TestBaselineUpdateDefersClaudeAuthoringGuard TestSkillsInstallReportsTheWriteGuardEntryUnchanged TestSkillsInstallRemovesTheWriteGuardEntryWithoutADeclaration TestSkillsInstallAddsTheWriteGuardEntryAndKeepsAPersonsSettings TestSkillsInstallRefusesASettingsFileItCannotEdit TestBaselineUpdateReportsTheWriteGuardEntry TestGuardSettingsRefusalStreams; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }` — Require both routes and the unchanged adopter contracts.
- `grep -qE '^[[:space:]]+defer_claude_authoring_guard:[[:space:]]+true[[:space:]]*$' .roundfixrc.yml && grep -qF 'defer_claude_authoring_guard' docs/agents/specific-repository.md && grep -q '^amended_by: .*ADR-0501' docs/adr/0493-the-skills-installation-keeps-one-deny-only-hook-entry-in-a-projects-claude-code-settings-file.md && grep -q '^Amended by ADR-0501' docs/adr/0493-the-skills-installation-keeps-one-deny-only-hook-entry-in-a-projects-claude-code-settings-file.md && grep -q '^status: accepted$' docs/adr/0501-a-project-may-defer-installation-of-its-authoring-write-guard.md || exit 1; for page in docs/user-guide/configuration.md docs/user-guide/commands/skills.md docs/user-guide/commands/baseline.md; do grep -qF 'defer_claude_authoring_guard' "$page" || exit 1; done; f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v -tags docscontract ./internal/docscontract -run '^(TestTheSkillCoverageMapIsCurrent)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestTheSkillCoverageMapIsCurrent; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f" || { cat "$f"; exit 1; }` — Check the local hold, amendment, guides and derived fingerprints without recording.

## References

- [PRD](_prd.md) → Goal 2, User Stories 3, 4 and 6, Core Features 7, 15–20, 24 and 25, Success Metric 2, Decisions 125 and 129 and Verification of F3 under decision 129.
- [TechSpec](_techspec.md) → Project installation policy, Entry invariants, API Contracts 2 and 3, Targeted acceptance for Task 19, Final QA in Task 12, Exact F3 implementation files, Build Order step 7 and decision 132.
- [Authorization](_authorization.md) → Decision 129, Sanctioned regeneration and Limits. [Pending activation](references/repository-activation.md) remains separate.


## Result

Skills loaded: implement-task, coding-guidelines, agentic-cli-design, golang-cli, golang-error-handling, golang-structs-interfaces, golang-testing, testing-boss, systematic-debugging, no-workarounds, tech-writer, domain-modeling, evidence-gate.

Implemented the project-only deferral policy through the shared config loader,
direct project installation and applied Baseline skills stage. The installer
skips guard planning, inspection, directory preparation and both publications
under deferral, independently of the declaration. Skills, headers, generated
authors and cleanup still run. Deferred success output waits for lock recording
and the remaining route work, so a late failure cannot report successful
deferral. Default and false keep the existing guard algorithm and ordering.

Authorization and scope evidence:

- Ran Requirement 1's read-only ancestry/digest/blob checks before protected
  writes. Delivery Base: `a809e0c8f00b1804a723ae7e99c0824ace89eb38`.
  The grant is an ancestor of both HEAD and that base. The record matched
  SHA-256 `b0a8be0f56f1da444b07b030833ffa513a8f08e70858c76784f5d4f2dd6c8fef`
  and all three committed blobs. Its output was approved for this consuming
  Spec, both governed paths, and exactly implement/commit/push/pull_request/merge.
  Decision 129 and Limits were read and retained; the grant was not edited.
- Rechecked ADR-0501 against the ADR tree and active Spec claims. Only this
  Spec claimed the prospective ordinal; no collision was present.
- The governed delta is one true boolean under the existing skills mapping
  and the dated local hold under the existing activation-hold heading.
  All models, efforts and fallbacks retain their bytes.
- Compared `.claude/settings.json` and every tracked `.claude/agents` file
  against the Delivery Base using `git ls-tree`, `git hash-object`, filesystem
  permission mode checks and `git diff`. Existence, bytes and tracked modes
  match. No installation ran against this checkout and no Claude Code started.
  All exercised installations use disposable fixtures and isolated product
  homes; `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` was unset for all Go checks.

Acceptance evidence:

1. The diff stays in the 16 Exact F3 implementation paths plus this Task's
   Result (the pre-existing daemon status change is preserved). No settings,
   agents, dependencies, workflows, catalog, versions or other Task changed.
2. `TestDeferClaudeAuthoringGuardProjectConfig` covers absent/false/true with
   and without declarations, rejected scalar and collection values, and true
   or invalid user values ignored with one warning. The unknown-key test only
   changes its expected skills-key list; its other cases remain intact.
3. `TestInstallDefersClaudeAuthoringGuard` and both new route tests compare
   settings absence or exact bytes, SHA-256 and mode for missing, personal,
   guarded and invalid settings, with and without declarations. Repeats retain
   their installed tree, headers, author presence/cleanup, lock hashes and
   Project Config. The same route fixtures replay with only true changed to
   false. Withdrawal preserves an installed entry during deferral.
4. Route tests require the exact deferred text line once, success exit 0,
   the decoded Baseline JSON path/action even as the sole authoring result,
   nested direct callers and distinct Baseline callers/targets. Controls cover
   explicit directories, non-project installation, preview, `--no-skills`,
   invalid policy, independent installation errors and late lock failures.
   Existing uncovered-header notices remain expected on first withdrawal.
5. Both routes replay absent and explicit false through creation, addition,
   replacement, unchanged reinstall, strict refusal without mutation and
   withdrawal. A seeded personal hook array is restored byte for byte; a
   second withdrawal produces no guard report. Existing publication-order
   tests continue to exercise ordinary preflight, cancellation, late failures
   and fresh retry.
6. New fixture assertions compare installed lock hashes and author/header
   presence after repeats; all stderr and failure observations remain separate
   from successful text/JSON reports. An applied Baseline command fixture runs
   the real owned-skill installer, with external restoration kept inert.
7. Ran the exact authorized `go test -count=1 -tags docscontract
   ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$'
   -record-skill-coverage` regeneration after source edits, with a writable
   `/tmp/task19-go-cache` and the live switch unset. It exited 0. A parsed
   before/after comparison confirms exactly the four required existing
   fingerprints changed: config keys and the three named guides. No other
   record field or generated file changed. The record was never hand-edited.
8. ADR-0493 remains accepted with `amended_by: [ADR-0501]` and its dated notice;
   accepted ADR-0501, the local hold and all three guides agree on the narrow
   publication exception, default, withdrawal, reports, Doctor warning and
   Baseline skips. The real proof and express activation authority remain
   outstanding; fixture success does not lift the hold. F3 remains standing
   for official disposition and fresh Task 12 QA.

Focused checks (whole units; Daemon Verification was not executed):

- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task19-go-cache go test -count=1 ./internal/config ./skills ./internal/cli`:
  config passed (1.992s), skills passed (2.484s). This early CLI run reported
  fixture-expectation failures and repository-boundary changes while
  implementation edits were still being made (355.625s). The fixture
  corrections are described below; this run is superseded by the final run
  against stable source bytes.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task19-go-cache go test -count=1 -tags docscontract ./internal/docscontract`:
  passed (224.194s), including the coverage comparison without the record flag.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task19-go-cache go test -count=1 ./internal/cli`:
  passed (373.471s) after the last implementation/test edit. This is the final
  whole CLI unit run, superseding the earlier iterations.
- `env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF GOCACHE=/tmp/task19-go-cache go test -count=1 -v ./internal/cli -run 'DefersClaudeAuthoringGuard'`:
  passed (3.180s), with both new CLI tests explicitly reporting PASS and no
  skipped new cases; the final whole-package run supersedes this selection.
- `git diff --check`: passed.

The initial default-cache test attempt could not write the host Go cache;
subsequent checks use the writable isolated cache above. Focused test iterations
also corrected fixture assumptions about the existing withdrawal notice,
optional Project Config, inert external skills and header-aware hash checks.

Scope discrepancies for the Supervisor (left unchanged):

- `docs/user-guide/commands/hook.md:36` still states unconditional guard removal
  on withdrawal.
- `skills/roundfix/references/setup.md:352` and `:362`, and its mirror
  `.agents/skills/roundfix/references/setup.md:352` and `:362`, still describe
  unconditional removal and omit deferral. Both copies are outside Exact F3.

No cross-project message, commit, push, pull request, release or activation
was performed. Task status and the Task Graph remain Daemon-owned.
