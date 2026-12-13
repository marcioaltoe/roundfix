---
task: task_12
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: qa
complexity: high
---

# Task 12: Run the final QA gate

## Overview

Run the `qa-gate` skill after every implementation Task settles. Exercise the built product locally and report the two declared evidence gaps. Leave this repository's guard inactive.

## Requirements

1. MUST execute the `qa-gate` skill and write the dated QA report in this Spec folder. Keep `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset and launch no Claude Code session.
2. MUST rebuild `roundfix` from the candidate and reproduce Surface Transcripts 1, 2, 3 and 4 with that binary. Compare stdout and stderr line by line and check each exit code against the TechSpec. Run Transcripts 1 to 3 at the root of a disposable checkout of the audited candidate with its unchanged Project Config. Run Surface Transcript 4 only in a separate disposable fixture repository declaring all four phases, after installing once there. Require the second installation to report `Authoring Write Guard: .claude/settings.json unchanged`.
3. MUST mark the actual headless Sonnet write matrix `blocked (declared: Success Metric 1)`. Cite the PRD's Unreachable Acceptance reason and owner. From 14 December 2026 BRT onward, the Supervisor checks all five session refusals and all five Author Subagent writes in a disposable repository. Use the available environment regardless of migration status and preserve ongoing Runs. Local hook calls cannot establish this result.
4. MUST prove Success Metric 2 with the built binary in a disposable fixture containing the Flow Command List, a person's permission rules and unrelated hooks. Compare bytes after the first installation, second installation and removal by reinstalling without the declaration. Require zero changes outside Roundfix's entry and exact restoration on removal.
5. MUST check the Doctor Command's `authoring-write-guard` line in a scratch repository for the present, missing, other-form and unreadable cases, and that a repository without a declaration prints no such line.
6. MUST check that the owned skills, the Baseline root block and this repository's guides state Core Features 2 to 6 and 22, and that no skill or guide tells a session with Author Subagents to write an Authoring Artifact itself.
7. MUST retain `blocked (declared: Success Metric 3)` with the PRD's existing reason and owner. The adopter's supervising session reads its Phase Record seven days after reinstall and reports the count to the maintainer.
8. MUST run the glossary check of `docs/agents/domain.md` for the terms this Spec added or changed: **Authoring Artifact**, **Authoring Write Guard**, **Author Subagent**, **Harness Permission File** and **Declared Skill Header**.
9. MUST keep the session's own `HOME` and `TMPDIR` for test suites. Run the built product under a fresh temporary `HOME`, passing through `GOMODCACHE` and `GOCACHE` read before the change. Those locations are the only exceptions to isolation from the real home directory.
10. MUST compare this repository's `.claude/settings.json` byte for byte with the Delivery Base, the merge base of the audited head with the default branch. Use that base for every repository byte invariant. Keep all installation and removal writes in disposable fixtures.
11. MUST check the indexed Run Exemption Proof record against Task 06's deferred status, command and owner, Tasks 15 and 16's preserved history and Task 21's final collector. Confirm the hermetic checks pass and the opt-in test skips without opt-in. Reject any claim of live success or repository activation.
12. MUST audit the grant and changed paths and require every local row to pass. Apply normal QA settlement for a qualifying declared `partial` only. No failed, skipped or finding-blocked QA row qualifies. The expected opt-in test skip is evidence for the local check. Neither declaration excuses any other missing evidence. Use no QA Archive Override.
13. MUST rerun the local prerequisites and collect fresh independent evidence for Codex round 2 findings F1, F2, F4, F5 and F6 dated 2026-12-13 at head `f75cf91b3335c5a56b46aff62a4a906a62968312` (`review-f75cf91b.json`). Identify the repaired candidate separately. Use disposable fixtures for every product exercise. Preserve earlier reports, evidence, Results and carry-forward provenance. Reconcile Tasks 16–18 against the original grant and actual Git deltas.
14. MUST retain the fixed disposition of `f75cf91b:F3` at `79563739`. Decision 125 covered planning alone. Decisions 129 and 132 covered Task 19 and its derived record. Verify the actual fix commit and repeat the independent checks on the audited candidate. The later `3dd92fbf:F3` concerns native tool evidence. QA supplies evidence and leaves disposition to the Supervisor. Keep the configured current-candidate review, the existing two-round ceiling, Correction Review conditions, resolution of standing findings and all delivery checks and approvals.
15. MUST audit Task 19 separately against the original Item’s Delivery Base and the antecedent amendment. Prove from Git that the amendment landed separately on main and was present at that base before the protected write. Compare the operative record and frozen grant, consumer, five operations, paths and limits. Preserve the earlier 33-path audit. The amendment adds one Governed Path for the boolean and confirms the existing local rule. A planning copy or a grant introduced by the consuming change cannot supply authority.
16. MUST repeat both installation routes and ordinary adoption in separate disposable checkouts with the rebuilt binary as specified below. Apply the TechSpec’s Project installation policy, API Contracts 2 and 3 and Final QA in Task 12. Keep Transcript 4 in its ordinary adopter fixture with deferral absent or false. Require new observations even for carried rows. Keep all earlier reports, including the [prior declared partial](qa/qa-report-2026-12-13-05.md), its Windows limitation and the whole-package failures recorded by Tasks 15–17 visible.
17. MUST confirm that the Supervisor retains the real Run Exemption Proof from 2026-12-14 BRT onward under the recorded runner, adapter and native event requirements, independent of migration and without disrupting ongoing Runs. This proof remains distinct from the headless matrix. Even a successful proof leaves deferral in place. Lifting it and writing the entry by either route require separate express activation authority. No activation or release belongs to this gate.
18. MUST verify `3dd92fbf:F1` and `3dd92fbf:F2` from the Codex Correction Review of 2026-12-13 with fresh locked-root and effective YAML policy observations under decision 144.
19. MUST verify `3dd92fbf:F3` and `3dd92fbf:F4` from that review with fresh hermetic native event and path checks, both source digests and all live prerequisites still deferred.
20. MUST verify direct project installation in its own new numbered Results row and log for `3dd92fbf:F5` (Codex Correction Review, 2026-12-13).
21. MUST verify applied Baseline text in a second new numbered Results row and log for `3dd92fbf:F5`.
22. MUST verify applied Baseline JSON in a third new numbered Results row and log for `3dd92fbf:F5`.
23. MUST verify the actual fixing commits, current Delivery Base, decision 144 scope and candidate evidence as specified below. Preserve every earlier report, Result, invalidation, carry-forward record and historical limitation, including the prior Clean Run and [Report 06](qa/qa-report-2026-12-13-06.md) at `3dd92fbf` auditing `79563739`. Its qualifying declared partial is historical.

### Independent checks and evidence

After preconditions, record the Daemon's static result and supplied Pull Request fact. Preserve the seeded `auditing_binary` and `auditor_staleness` lines. For each row record the command or source, expectation, observation and outcome. Keep both streams and the exit of each product call.

Run the local audit independently of the build. Start the disposable fixtures and hook rows as soon as the binary is built. No row waits for focused tests. Continue independent checks after failures. During suites collect logs outside the checkout to keep the tree stable, then attach evidence to the dated report.

Preserve every seeded carry-forward disposition and its provenance. Leave carried rows intact and execute all re-run rows. Add fresh local evidence for each 2026-12-13 gZdT1M finding F1–F10 on the repaired candidate, even when a prior row is carried. Keep earlier reports separate. Record each finding's inputs, named test results, observations and disposition. A missing local proof blocks qualification.

- F1–F3 and F10. Exercise installation, reinstall and exact restoration directly with the rebuilt binary as below and run all five Doctor cases separately. Compare actual guard bytes, mode, generated author presence and removal. Check confined operations, stale refusals and retry, both failure orders, error streams and independent formatting expectations against Task 14. Distinguish byte-exact restoration of the seeded array from retained empty containers under Entry invariant 5. Use only controlled disposable fixtures and inert data.
- F4–F5. Check both decisions at the first governing checkout, required-error silence and equivalent, missing and excluded folders against Task 14. Repeat all four built-product transcripts. Keep the outside-evidence comparison.
- F6. Compare the original indexed deferral in Git with the current record and hashes below. Require only the candidate digest to move. Inspect the dormant runner's use of captured events and the pending activation note. Check positive native Write and Edit fixtures for the exact prompted path, same tool call ID through successful completion and exact bytes before either probe outcome. Require inconclusive fixtures to fail the proof. Preserve the prior quota fact and all retry conditions.
- F7–F9. Repeat the wording sweep across changed sources, guides, mirrors and rendered goldens. Check the conditional reinstall and project hold for real proof and separate authorization. Inspect actual disposable generated definitions with partial and full declarations against the four skill briefs, including the requested phase, matching-author precedence and unchanged role metadata. Check both Settle repair routes. Repeat the glossary and grant audits including Tasks 13–15, actual deltas and sanctioned outputs against the original 33 Governed Paths. Compare checked-in agents and settings with the Delivery Base and the working tree with HEAD.

#### Round 2 evidence at `f75cf91b`

Keep the two review rounds distinct. For each row below record the inputs, expected and observed behavior, named results and exit status, including skips. Inspect the repaired code and actual fixture outputs independently of the Task Results. A carried row or earlier report cannot supply these observations.

- F1. Compare the rule metadata with the independent expectation of 2 and check that the Baseline test changed only that literal. Require both the parent and `the_rule` to pass.
- F2. Compare the fixture with Task 16's supplied frozen [v0.84.0 renderer reference](https://github.com/agentclientprotocol/claude-agent-acp/blob/v0.84.0/src/tool-calls/renderer.ts#L152-L217) or locally matched adapter evidence. Use the recorded sequence offline. A native start with ID can precede input, the same-session same-ID path refinement omits status, and an explicit successful result completes the call. Check both tools and probe outcomes, incomplete and conflicting streams, wrong bytes and unsuccessful results. Compare the nine lines to the reviewed revision and recompute both hashes. Only the candidate digest may change. Keep the real proof deferred.
- F3. Attach the new route evidence and scope audit below to the dated report. Identify the reviewed head, Task 19 commit, audited head and rebuilt product separately. Preserve the Supervisor's fixed disposition.
- F4. Check the shared critical section from revalidation through rename. Require fresh named passes under `TestClaudeSettingsWritersShareLock` for `apply` and `remove` in `contention`, `guard_first` and `permissions_first`, plus `contention/prepare` and `contention/checkout_identity`. Verify independent contenders, alias exclusion, distinct-root progress, unchanged bytes and observed modes, no residue, stale refusals and retries preserving both updates. Inspect Task 18's Windows identity, wait, thread ownership and cleanup paths and confirm neither contention branch bypasses Windows. Repeat `GOOS="$os" go build -buildvcs=false ./internal/authoringguard ./internal/flowpermissions` for each of `linux`, `darwin` and `windows`. Record host observations separately from each build. Preserve the earlier Linux observation and the race with noncooperating editors. On Linux report Windows as build-only, with runtime exclusion unproved. Record any native Windows run separately only if already available.
- F5. Require `macos_alias`. Repeat the external Spec Root case with the rebuilt hook in a disposable checkout reached by physical and symlink paths. Compare both full responses to the same checkout-relative refusal, including stderr and exit. Verify silence for an allowed author and preserve foreign checkout priority.
- F6. Require `split_root` and `split_nested`. Compare actual inserted keys to the first sibling key's indentation when its value starts on another line. Check exact surrounding bytes, reinstall, replacement and removal against independent expectations.

#### Correction Review at `3dd92fbf`

For Requirements 18, 19 and 23, use the [decision 144 scope](_techspec.md#decision-144-scope-and-finding-identities). Match provider, reviewed base and head before using a finding ID. Record actual Git commit IDs and inspected deltas for F1 and F2 in Task 20 and F3 and F4 in Task 21. Check ancestry in the audited build. Distinguish the introducing commits, planning changes and Task settlements. Declare `commit_range` inputs for the scope audit. Compare with the current Delivery Base as well as each Task's parent. Reconcile the five planning paths, Task 20's four writer and policy files (plus a justified loader change if needed), Task 21's collector and candidate digest, and normal 0450 QA outputs. Account for Daemon-owned state separately. Reject additional scope, diagnostic overlays, grant changes, regeneration or new protected edits. Recheck the 34 Governed Paths, five operations and decisions 129 and 132.

Repeat the following checks from the integrated tree under the checking setup. Apply the focused batch's exit, per-name PASS and no-skip rules. Inspect the actual assertions and negative controls, including each new subtest in Tasks 20 and 21. Compare with the recorded failing observations before repair. Keep every original batch below.

```sh
unset ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF
go test -count=1 -v ./internal/flowpermissions -run '^(TestClaudeSettingsUseLockedRoot|TestPermissionPathBoundary)$'
go test -count=1 -v ./internal/config -run '^TestEffectiveSkillsPolicy$'
go test -count=1 -v ./internal/agent -run '^(TestHookProofAcceptsPostToolUseDiff|TestHookProofValidatesNativePaths)$'
```

- `3dd92fbf:F1`. Trace the locked root through both reads, validation, writes, cleanup and rename. Check redirected names with different and matching snapshots, missing settings, both actions, stale refusals and retries. Verify both trees, observed modes and preserved personal and guard bytes alongside the existing contention checks.
- `3dd92fbf:F2`. Check the real loader and repeat direct and merged policies in disposable route fixtures. Require strict project booleans before coercion, ignored malformed user skills, a single warning, explicit and merge-sequence precedence, preserved declarations, unrelated keys and aliases. Check invalid winning values fail before installation.
- `3dd92fbf:F3`. Replay both tools with and without the pinned statusless final diff. Require matching identity, established path, ordered explicit completion and exact new text. Check that missing facts, repeated input, second results, errors, changed state or conflicting data remain inconclusive.
- `3dd92fbf:F4`. Check relative and absolute input, location and diff paths against the exact target. Require Unix brackets and Windows separator cases, strict identifiers and refusal of wrong directories, malformed, redacted or contradictory evidence. Separate parser coverage, builds and actual native observations. Leave native Windows behavior unproved where unavailable.

Inspect the unchanged dormant live test and [activation prerequisites](references/repository-activation.md) offline. Preserve the Run's acpx runner, pinned 0.84.0 adapter, existing sign-in, Sonnet with medium effort, runtime-default access, disposable directory, cancellation on context end or five minutes and cleanup. The future Supervisor observation requires the activation candidate, date, command, Claude Code and adapter versions, test output and successful session with native Run Events. A regular `prompted.txt` must hold exactly `proof` without a newline before reading the probe. Require the exact Run Marker in a regular probe for `marker-seen` or genuine absence for `hooks-not-loaded`. Reject all other outcomes, including a quota refusal. Keep all three live cases unobserved. Neither this audit nor the separate headless matrix supplies a safe verdict.

#### Checking environment

In each checking shell or tool for `make build`, product calls or the focused batch, run this setup once at the audited root. Reuse one writable temporary `GOCACHE` throughout. Explicitly pass both exported paths to new tools or repeat setup there. Never rely on the read-only default.

```bash
unset ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF
GOMODCACHE="$(go env GOMODCACHE)" || exit 1
GOCACHE="$(mktemp -d)" || exit 1
export GOMODCACHE GOCACHE
test -w "$GOCACHE" || exit 1
bin="$PWD/bin/roundfix"
```

Keep the original module cache, `HOME` and `TMPDIR` for builds and suites. Run `make build` once. Use only that absolute binary. Prepend its directory to PATH only for a fixture subprocess needing that binary. For each product row use the following Bash prefix with a fresh home outside the checkout. Record `"${rf[@]}" --version` as `user_flow_binary`. Clean up temporary directories after their last use.

```bash
home="$(mktemp -d)" || exit 1
rf=(/usr/bin/env HOME="$home" GOMODCACHE="$GOMODCACHE" GOCACHE="$GOCACHE" "$bin")
```

#### Hook transcripts and outside evidence

At the disposable candidate checkout's root feed the TechSpec inputs to `env -u ROUNDFIX_RUN_ID "${rf[@]}" hook authoring-write` for Transcripts 1 and 2 and `env ROUNDFIX_RUN_ID=run-1 "${rf[@]}" hook authoring-write` for Transcript 3. Give each transcript, including 4 below, its own row. Compare all lines of both streams in order, including empty streams, and the exit. Allow only the TechSpec's stated variations.

For the outside-evidence row, cite the Claude Code [Hooks reference, How hooks work](https://code.claude.com/docs/en/hooks#how-hooks-work) from the TechSpec's Decisions. Use this published passage offline.

> Claude Code reads the JSON decision, blocks the tool call, and shows Claude the reason.

Compare fresh Transcript 1 to the documented `PreToolUse` decision. Require exit 0, empty stderr and one JSON line with only `hookSpecificOutput` containing `hookEventName: PreToolUse`, `permissionDecision: deny` and the exact four-line `permissionDecisionReason` of API Contract 1. Reject approval or input changes. Require silence for 2 and 3. This checks only the local deny-only response. Actual harness enforcement remains deferred.

#### Installation and removal

Start in an empty temporary directory outside the checkout. Seed the Flow Command List from a read-only preview. The personal rule and unrelated hooks precede the new entry. Require successful setup before installing.

```bash
git init -q
mkdir .claude
printf '%s\n' 'skills:' '  authoring:' '    claude:' '      idea: {model: fable}' '      prd: {model: fable}' '      techspec: {model: fable}' '      tasks: {model: opus}' > .roundfixrc.yml
settings=.claude/settings.json
"${rf[@]}" permissions --harness claude --format json > preview.json
jq -ec '.harnesses[0] | select(.harness=="claude" and (.add|length)>0 and (.addGuards|length)>0) |
  {permissions:{allow:(.add+["Read"]),ask:.addGuards},
   hooks:{Stop:[{hooks:[{type:"command",command:"echo personal"}]}],
          PreToolUse:[{matcher:"Read",hooks:[{type:"command",command:"echo read"}]}]}}' preview.json > original
cp original "$settings"
sed 's/]}}$/, {"matcher":"Write|Edit","hooks":[{"type":"command","command":"roundfix hook authoring-write || exit 0","timeout":10}]}]}}/' original > expected
```

Run `"${rf[@]}" skills install --target project` at each step in this fixture. Require exit 0 each time.

1. Require `entry added` and `cmp expected "$settings"`. Save `cp "$settings" first`.
2. Reinstall unchanged. Compare Surface Transcript 4 in full, including the unchanged line and empty stderr. Require `cmp expected "$settings"` and `cmp first "$settings"`.
3. Run `printf '{}\n' > .roundfixrc.yml` before reinstalling. Require `entry removed` and `cmp original "$settings"`. Preserve full stdout and stderr. Expect the standard held-model-or-effort notices for all four newly undeclared skills. Only the second installation requires empty stderr.

#### Installation evidence for `f75cf91b:F3` and `3dd92fbf:F5`

Rebuild after both fixes. Record the audited commit in `build`, the absolute product path, `user_flow_binary` and executables used. Plan Requirements 20, 21 and 22 as three fresh `pending` rows under `## Results`, each with a distinct unused numeric ID, its own status, provenance naming its Requirement and matching `### Row <id>` detail. Use 24, 25 and 26 respectively if free. Respect seeded IDs. Preserve the prior combined Row 22 as history and execute any seeded re-run separately. Neither a carried row nor a shared summary satisfies a route.

Before each execution put one fenced YAML `inputs:` list under that row's detail. Repeat the common inputs in **each** row as separate `kind: repository_path` entries with repository-relative `ref` values. Include all compiled sources, embedded assets and fixture inputs the observation depends on. Bind at least the following files explicitly in all three rows.

- `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/task_12.md`, `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/_techspec.md`, `.roundfixrc.yml`, `go.mod` and `go.sum`.
- `internal/config/config.go` and `internal/config/authoring.go` for loading and policy.
- `skills/skills.go`, `skills/authoring.go` and `internal/authoringguard/entry.go` for installation and guard publication.
- `internal/cli/cli.go` and `internal/cli/authoring_models.go` for dispatch, policy projection and reporting.

In **both** Baseline rows also include `internal/cli/baseline_update.go`, the Baseline implementation including `internal/baseline/plan.go` and `internal/baseline/apply.go`, and the Baseline assets exercised. These inputs grant no edit authority. Link directly from each detail to its own new relative log in this report's evidence directory.

Give direct install, Baseline text and Baseline JSON separate rows and logs. Use clean disposable Git fixtures outside the audited tree and the isolated product prefix above. Seed inert personal settings as in Installation and removal, existing owned skill lock entries and a valid adopted Baseline with offline inputs. Use independent copies for the two Baseline formats so the first call cannot consume the second case. Record the starting inputs and every change between calls.

| Route and distinct log | Command from the fixture root | Evidence of execution |
| --- | --- | --- |
| Direct project install, `direct-project.log` | `"${rf[@]}" skills install --target project` | Installed targets, skill bytes, headers and generated authors for the declaration |
| Baseline text, `baseline-text.log` | `"${rf[@]}" baseline update --repo . --yes --no-history --format text` | Applied skills stage, installed files and guard line |
| Baseline JSON, `baseline-json.log` | `"${rf[@]}" baseline update --repo . --yes --no-history --format json` | Applied skills stage, installed files and decoded guard object |

For every invocation save the command, route, policy, declaration, fixture state, expected and observed results, full stdout, stderr and exit separately. Require exit 0 on every success. Before and after each call record absence explicitly or save the settings bytes, SHA-256 and observed mode and compare them. Never substitute an empty file for absence. Record the installed skill hashes, Declared Skill Headers, generated author bytes or cleanup, owned lock entries and Project Config. Repeat every success and compare these outputs for convergence. Reject preview, skipped refresh or a success line alone as evidence for an applied stage.

1. Set `defer_claude_authoring_guard: true` under `skills`. Cross declared and undeclared phases with missing settings, personal entries, an existing guard and invalid JSON. Require exit 0, unchanged existence, bytes and mode, including on withdrawal with an entry present. Verify ordinary installation and cleanup independently. Require exactly one `Authoring Write Guard: .claude/settings.json deferred` on text stdout. In Baseline JSON require the object at skills → authoring → writeGuard to equal `{"path":".claude/settings.json","action":"deferred"}`, including a repeat with no other authoring result. Check stderr notices separately.
2. Replay identical starting fixtures changing just the project boolean to false, then omitting it. With a declaration require creation for absence, addition for personal settings, replacement for an earlier guard and unchanged reinstall for a current entry. Check the single current group against Data Models, exact text and decoded actions against API Contract 2 and every byte outside the entry. Unsafe settings must fail preflight without installation writes or a deferred success. Check the reason and retry diagnostic, exit 2 for direct install and 1 for Baseline.
3. For each ordinary policy withdraw the declaration after installation. Require removal of the owned entry, exact restoration of seeded personal bytes, unchanged permissions and unrelated hooks, and no guard result on repeat. Apply Entry invariant 5 to containers the installer created. In a separate fixture withdraw under deferral, verify preservation, then lift deferral and verify normal removal. This toggle must change the action even when the declaration is absent.
4. Confirm a true or malformed user value cannot cause deferral and produces the existing warning once. Reject a non-boolean project value before installation. Exercise a non-project target under the disposable home and repeat Baseline with `--no-skills`. Neither may act on the guard or report deferral. Repeat all five Doctor cases below with the hold on, checking the same physical results without writes. Reinstall cannot clear the missing-entry warning during deferral.
5. Reconcile the actual Task 19 delta, including any derived outputs, with Exact F3 implementation files and the antecedent grant. Check the single true boolean in `.roundfixrc.yml`, the dated hold in `docs/agents/specific-repository.md`, accepted ADR-0493 with its dated notice and amendment link, ADR-0501 and the three existing guides. Repeat the wording sweep across guides and both skill copies. Report any discrepancy. Compare repository settings and checked-in agents for existence, bytes and tracked mode against the Delivery Base and check the working tree against HEAD. Keep the settings grant unused.

Run these additional focused checks under the same setup. Attach each exit and log, require every selected name to PASS and reject skips, including a missing or skipped `skills_key` case. Keep the original focused batches below.

```bash
go test -count=1 -v ./internal/config -run '^(TestDeferClaudeAuthoringGuardProjectConfig|TestTheAuthoringModelDeclarationRefusesWhatItDoesNotKnow|TestUserConfigIgnoresTheAuthoringModelDeclaration)$'
go test -count=1 -v ./skills -run '^(TestInstallDefersClaudeAuthoringGuard|TestInstallOrdersGuardPublication)$'
go test -count=1 -v ./internal/cli -run '^(TestSkillsInstallDefersClaudeAuthoringGuard|TestBaselineUpdateDefersClaudeAuthoringGuard)$'
```

Require `roundfix spec check 0450-spec-artifacts-are-written-by-their-author-subagent --strict` to pass and the Daemon to bind the new evidence. Never write snapshots by hand. After settlement the Supervisor runs `roundfix qa-report accept <path>` on the new report, requires exit 0 and inspects the Daemon-generated Evidence Snapshots for all three row IDs, declared inputs and matching content at the audited commit. Reject missing dependencies, combined observations, borrowed logs or stale snapshots even if acceptance exits 0. The Supervisor then verifies the actual QA Report commit for `3dd92fbf:F5` and binds it and the four implementation findings to their respective fixes and evidence. Keep the configured Codex policy and queue order. The Correction Review is spent. Record any `ceiling-closed` outcome without a third round, another Correction Review, reset or automatic dismissal.

#### Doctor

In a separate disposable Git repository repeat the four-phase config and create `.claude`. Restrict Doctor's PATH to Git so profile checks cannot start Claude Code. Set `git_only="$(mktemp -d)"` and `ln -s "$(command -v git)" "$git_only/git"`. For each case save the input, run `PATH="$git_only" "${rf[@]}" doctor` and `cmp` settings with the saved bytes. Record any nonzero exit from unrelated health checks separately. Compare the full `authoring-write-guard:` line after `authoring-models:` against API Contract 3.

| Settings | Expected guard result |
| --- | --- |
| Data Models group in `hooks.PreToolUse` | present, `ok` with minimum version |
| `{}` | missing, `warn` with reinstall command |
| Same group with matcher `Write` | other-form, `warn` with reinstall command |
| A lone `{` | unreadable, `warn` with repair and reinstall |
| Valid settings and `{}` as Project Config | Doctor runs and omits the guard line |

#### Local audit

- Check the five definitions in Requirement 8 at the start of glossary entries in `CONTEXT.md`. Run `git grep -nEi 'Author Subagent|Authoring Artifact|author here|authored in the session|Authoring Write Guard' -- .agents/skills skills AGENTS.md docs/agents docs/user-guide internal/baseline/assets/templates/root internal/baseline/assets/modules`. Read wrapped passages in context. Check Tasks 07–10's wording and mirrors against Core Features 2–6 and 22, including typed skills, fixes, records, corrections, exhausted fallbacks and reinstall. Report any conflicting instructions.
- For Row 7 repeat Task 13's sweep and cases on both skill copies and all four guide passages. Record the writer for each of the five kinds with the phase declared, only another author declared and none listed. Check the pending phase on failed start or exhausted fallback, who decides and who records, the intact delivery quote with its amendment route, and the separate Spec heading and paragraph. Reject conflicting text even when the expected words also appear.
- Resolve `base="$(git merge-base HEAD origin/main)"` using the audited default branch. Require `git diff --exit-code "$base" HEAD -- .claude/settings.json` and `git diff --exit-code HEAD -- .claude/settings.json`.
- Inspect `git log --reverse --format='%H %s%n%b' "$base"..HEAD`, `git diff --name-status "$base" HEAD` and `git status --short`. Separate administrative Spec changes from Task commits. Reconcile the seeded authorization table with every Task including carry-forwards. Apply qa-gate's rules for uncovered commits and earlier Runs using `git diff-tree --no-commit-id --name-only -r "$commit"`. Check actual paths and current deltas against Context and disclose Recorded paths. Verify Project Constraints, prior grant ancestry, operations, bounded Governed Paths, sanctioned outputs, limits and repair order. Report all discrepancies.
- Follow the Task 06 row in `references/_index.md` (owner `0450`) to `references/run-exemption-proof.md`. Run `shasum -a 256 internal/agent/claude_hook_proof_test.go internal/agent/acpx_runner.go` and match the hashes to `candidate` and `runner` respectively. Compare Task 21’s predecessor and final nine-line records. Require the candidate digest to change and every other byte to survive. Compare the whole record with Task 06 Requirement 5, including the deferred verdict, Supervisor, literal retry command, local outcomes, quota failure, decision and retry conditions. Never execute the recorded command.

#### Focused tests

Use the checking setup once for this batch. Capture each exit and log separately without fail-fast or pipelines. Require exit 0 and a named `--- PASS:` for every selected test except the explicit `--- SKIP: TestAClaudeAgentSessionHookSeesTheRunMarker` for unset opt-in. A missing name, empty selection or other skip fails the check.

```bash
go test -count=1 -v ./internal/agent -run '^(TestTheHookProbeSettingsHoldAWriteEditHandler|TestAClaudeAgentSessionHookSeesTheRunMarker)$'
go test -count=1 -v ./internal/cli -run '^(TestHookAuthoringWriteRefusesTheSessionOnAnAuthoringArtifact|TestHookAuthoringWriteLetsAnAuthorSubagentThrough|TestHookAuthoringWriteLetsARunThrough|TestHookAuthoringWriteLetsEveryOtherCallThrough|TestHookAuthoringWriteDecidesForASiblingCheckout|TestSkillsInstallAddsTheWriteGuardEntryAndKeepsAPersonsSettings|TestSkillsInstallReportsTheWriteGuardEntryUnchanged|TestSkillsInstallRemovesTheWriteGuardEntryWithoutADeclaration|TestSkillsInstallRefusesASettingsFileItCannotEdit|TestBaselineUpdateReportsTheWriteGuardEntry|TestDoctorReportsTheAuthoringWriteGuard|TestDoctorOmitsTheAuthoringWriteGuardWithoutADeclaration)$'
go test -count=1 -v ./internal/authoringguard -run '^(TestKindNamesTheFiveAuthoringArtifacts|TestDecideRefusesTheSessionOnAnAuthoringArtifact|TestDecideLetsTheAuthorSubagentsThrough|TestDecideRefusesEveryOtherAgent|TestDecideLetsOtherFilesThrough|TestDecideUsesTheFirstCandidateThatGovernsTheTarget|TestEditKeepsEveryByteOutsideTheEntry|TestEditIsIdempotentAndRoundTrips|TestEditRefusesAFileItCannotEditSafely|TestInspectReportsTheEntryState|TestPlanFileAppliesAtomically)$'
go test -count=1 -v ./skills -run '^(TestTheAuthoringSkillsDelegateADeclaredPhase|TestTheAuthoringSkillsSwitchToTheDeclaredFallback|TestTheAuthoringSkillsTreatAnOpenAuthoringQuestionAlike|TestTheRoundfixSkillRecordsEachPhaseAndStatesThePhaseBoundary|TestAuthorialSkillSync|TestEveryOwnedSkillVersionIsRecorded)$'
go test -count=1 -v ./internal/baseline -run '^(TestCatalogMutation|TestCatalogDigest|TestEveryBaselineModuleVersionIsRecorded)$'
go test -count=1 -v -tags docscontract ./internal/docscontract -run '^(TestTheDeliverGuideAndReferenceDescribeTheRecoveryLines|TestTheSkillCoverageMapIsCurrent)$'
```

In the same isolated batch run these additional candidate tests with the same per-name PASS and cleanup requirements.

```bash
go test -count=1 -v ./internal/authoringguard -run '^(TestGuardSettingsStayWithinTheProject|TestGuardSettingsRejectStalePlans|TestGuardEntryUsesLocalIndentation|TestGuardSettingsRevalidateUndeclaredAndNoOpPlans)$'
go test -count=1 -v ./internal/flowpermissions -run '^(TestClaudeSettingsWritersShareLock|TestPlan|TestApply|TestPermissionPlanEdges|TestOnlyTheCommandAndTheReportsUseTheList)$'
go test -count=1 -v ./internal/cli -run '^(TestGuardSettingsRefusalStreams|TestDoctorConfinesGuardInspection|TestHookStopsAtTheGoverningRepository|TestHookComparesResolvedSpecFolders|TestHookUsesTheSessionOnlyWhenNeeded|TestHookCanonicalizesExternalSpecRootAliases)$'
go test -count=1 -v ./internal/agent -run '^(TestHookProofRequiresNativeToolEvidence|TestHookProofAcceptsPinnedRendererUpdates)$'
go test -count=1 -v ./skills -run '^(TestInstallOrdersGuardPublication|TestGuardInstallationGuidance|TestInstalledAuthorsHonorTheRequestedPhase|TestGeneratedSubagentsMatchTheirContract|TestSettleRoutesVerificationRepairByAuthorAvailability|TestTheRoundfixSkillGathersDecisionsBeforeADelegatedPhase|TestTheAuthorBodyDelegatesItsSweepsByDefault)$'
go test -count=1 -v ./internal/baseline -run '^(TestGuardReinstallWaitsForActivationPrerequisites|TestTheSpecWorkflowRootBlockStatesHowAnAuthoringPhaseKeepsItsModel|TestTheSpecWorkflowModuleCarriesTheOpenAuthoringQuestionClauses)$'
```

Require the Task 13 subtests for partial declarations in both copies of all four skills and for the guide amendment in the focused logs. Match probe-settings PASS, Run Marker PASS and opt-in SKIP to the indexed results. Finish every local row before applying Requirement 12. Preserve the supplied Pull Request fact and both declared gaps in Requirements 3 and 7, each with its own PRD reason and owner.

## Subtasks

- [ ] Rebuild the product and compare all four transcripts.
- [ ] Verify the deferred record and both Unreachable Acceptance declarations.
- [ ] Prove Success Metric 2, check Doctor and compare the repository settings with the Delivery Base.
- [ ] Audit the texts and glossary and write the QA report.
- [ ] Recheck both corrections, audit the actual fixes and record each route with independent inputs and evidence.

## Acceptance Criteria

- [ ] The report gives evidence for every local row, including four full transcript comparisons, the settings comparisons and all Doctor cases.
- [ ] The report separates fresh round 2 observations for F1, F2, F4, F5 and F6 from the first review. It preserves the fixed `f75cf91b:F3` disposition. Activation remains pending.
- [ ] The five Correction Review findings have distinct evidence on the repaired candidate. The three installation rows have different numbers, logs and route-specific inputs. The report identifies the integrated fixes and current Delivery Base and preserves the deferred proof and existing scope limits.
- [ ] Both declared rows carry the exact labels, reasons and owners above. The report leaves both outcomes unproven and records any other gap under normal QA policy.

## Verification

- `newest="$(find 'docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/qa' -type f -name "qa-report-*.md" -print 2>/dev/null | awk "{ report=\$0; name=\$0; parts=split(name, path, \"/\"); name=path[parts]; name=substr(name, 11, length(name)-13); date=substr(name, 1, 10); suffix=substr(name, 11); shape=(length(date) == 10 && substr(date, 5, 1) == \"-\" && substr(date, 8, 1) == \"-\"); for (i=1; i <= 10 && shape; i++) { if (i != 5 && i != 8 && index(\"0123456789\", substr(date, i, 1)) == 0) shape=0 } year=substr(date, 1, 4)+0; month=substr(date, 6, 2)+0; day=substr(date, 9, 2)+0; leap=(year%400 == 0 || (year%4 == 0 && year%100 != 0)); days=(month == 2 ? 28+leap : ((month == 4 || month == 6 || month == 9 || month == 11) ? 30 : 31)); dated=(shape && month >= 1 && month <= 12 && day >= 1 && day <= days); if (!dated) date=\"\"; if (suffix == \"\") { sequenced=1; sequence=-1 } else { sequenced=(length(suffix) > 1 && substr(suffix, 1, 1) == \"-\"); for (i=2; i <= length(suffix) && sequenced; i++) { if (index(\"0123456789\", substr(suffix, i, 1)) == 0) sequenced=0 } sequence=(sequenced ? substr(suffix, 2)+0 : 0) } if (dated && sequenced) printf \"%s\\t%s\\t%s\\t%s\\t%s\\n\", dated, date, sequenced, sequence, report }" | sort -k1,1n -k2,2 -k3,3n -k4,4n -k5,5 | tail -1 | cut -f5-)"; test -n "$newest" || exit 1; awk "BEGIN { whitespace=\" \t\r\n\f\v\" } NR == 1 && \$0 == \"---\" { frontmatter=1; next } frontmatter && \$0 == \"---\" { closed=1; exit } frontmatter && index(\$0, \"verdict:\") == 1 { verdict=substr(\$0, 9); while (length(verdict) > 0 && index(whitespace, substr(verdict, 1, 1)) > 0) verdict=substr(verdict, 2); while (length(verdict) > 0 && index(whitespace, substr(verdict, length(verdict), 1)) > 0) verdict=substr(verdict, 1, length(verdict)-1); verdicts++ } END { exit(closed && verdicts == 1 && length(verdict) > 0 ? 0 : 1) }" "$newest"`

## References

- `_prd.md` → Goals 1 to 5, User Stories 1 to 6, Success Metrics 1, 2 and 3, Unreachable Acceptance, Open Question 6, `## Glossary`.
- `_techspec.md` → Surface Transcripts 1 to 4, API Contracts 1, 2 and 3, Build Order 7–10, Testing Approach (Regression evidence for Tasks 20 and 21, Final QA in Task 12), Decision 144 scope and finding identities.

## Invalidation

- Date: `2026-12-13`
- QA Report: `qa/qa-report-2026-12-13-02.md`
- Dependencies not completed: `task_14`, `task_15`

## Invalidation

- Date: `2026-12-13`
- QA Report: `qa/qa-report-2026-12-13-03.md`
- Dependencies not completed: `task_16`, `task_17`

## Invalidation

- Date: `2026-12-13`
- QA Report: `qa/qa-report-2026-12-13-04.md`
- Dependencies not completed: `task_18`

## Invalidation

- Date: `2026-12-13`
- QA Report: `qa/qa-report-2026-12-13-05.md`
- Dependencies not completed: `task_19`

## Invalidation

- Date: `2026-12-13`
- QA Report: `qa/qa-report-2026-12-13-06.md`
- Dependencies not completed: `task_20`, `task_21`
