---
task: task_15
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: pending
type: backend
complexity: high
verification: independent
---

# Task 15: Keep installed author instructions consistent with the activation prerequisites

## Overview

A repository must know when to install, which skill the selected author runs and what evidence a future activation needs. Resolve the remaining standing Codex findings from gZdT1M, round 1 on `52537618af28f31c804af49ffe559ed78f9c07e1`. The Run Exemption Proof remains deferred.

## Requirements

1. MUST address F6 (2026-12-13, file existence mistaken for native tool evidence). Retain the opt-in test and capture its runner's Run Events. Require a successful session and unambiguous structured ACP evidence of native Write or Edit on exactly the fixture's `prompted.txt`. Correlate start and successful completion in order by the same nonempty tool call ID in that session. Resolve relative paths against the disposable directory. Require the exact prompted bytes before interpreting the probe. Only then distinguish the exact Run Marker from a genuinely absent probe. Any other probe, missing or conflicting evidence, redaction of required fields, wrong target, mismatched identity, incomplete or failed call is inconclusive and must fail the proof. Shell output, prose, summaries, generic edit labels and file existence cannot supply the event.
2. MUST use the same evidence check in `TestHookProofRequiresNativeToolEvidence` with hermetic fixture events and in `TestAClaudeAgentSessionHookSeesTheRunMarker`. Preserve Task 06's runner, pin, opt-in skip, Sonnet, medium effort, runtime-default permissions, prompt confinement, cancellation and cleanup. Use inert data and no credentials. Log no raw payload, file contents or secrets. Run only local tests with `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset. Keep the real proof and headless matrix with the Supervisor from 2026-12-14 BRT onward, independent of migration and without disturbing ongoing Runs.
3. MUST refresh only the `candidate` SHA-256 in the [indexed record](references/run-exemption-proof.md) for the changed test. Verify its Task 06 index row and exact nine-line record including the unchanged runner digest. Preserve the original record and candidate through Git and cite that revision and former digest in the Result. The weekly quota refusal belongs to that prior attempt. Keep the command as data, the dated decision, local checks, owner, retry terms and deferred verdict intact. Update the [pending activation note](references/repository-activation.md) to require the successful native Write or Edit, exact path, same tool call ID, completion and prompted bytes in addition to all prior evidence. No live result, eligibility or activation follows from fixtures.
4. MUST address F7 (2026-12-13, unconditional reinstall). Correct the root template and `clause.spec.open-authoring-question-02-record` at source. Keep the reinstall command after Baseline update, conditional on the repository's “activation prerequisites”. Preserve the guard rule, Claude Code scope and fallback guidance. Keep template reference tokens, module references and index consistent. State the local hold in the repository-specific guide under its own mandatory dated rule. Roundfix itself must wait for the real successful Run Exemption Proof and separate authorization for activation, including through the Baseline skills stage. Keep the date and owner from the pending note. Give portable text no project-specific rule or Spec link.
5. MUST strengthen the render contract in `authoring_root_statement_test.go` before regeneration. Retain `TestTheSpecWorkflowRootBlockStatesHowAnAuthoringPhaseKeepsItsModel` and add `TestGuardReinstallWaitsForActivationPrerequisites` for the embedded template, routing clause, plan postimages and corresponding formatter goldens. Reject the old unconditional instruction even alongside the new one. Keep IDs, update the template, block and affected guide/rule versions as required by ADR-0431 and module conventions, and use the module recorder for the next module version. Check the refreshed project files and a read-only replan for persistence.
6. MUST address F8 (2026-12-13, generated instructions force the wrong phase). Align the generated Claude author description and body, four canonical skills' Declared model sections and the follow-up dispatcher in `roundfix/references/modes.md` step 5. Preserve the selected role's identity, own-phase default, model, effort, fallback, tools, marker, name, path and order. Only when the requested phase has no declared author may the first declared author in idea, prd, techspec, tasks order run it. Require a bounded handoff explicitly naming one valid requested phase, the one Spec or request, decisions and user presence. Load the corresponding write-* skill and record the requested phase. Never infer another phase from a filename, accept an arbitrary skill path, switch away from a matching author, delegate the phase onward or grant the parent a write. Return invalid or conflicting requests without writing. Preserve Idea approval, cross-artifact duties, questions, failed-start and continuation rules.
7. MUST update the exact author description and `authorContractBody` expectations of `TestGeneratedSubagentsMatchTheirContract`, retaining complete byte comparisons, including unchanged Research and Reader output. Extend the existing `partial_declaration` checks of `TestTheAuthoringSkillsDelegateADeclaredPhase` in both copies. Test generated output and actual disposable project installations in `TestInstalledAuthorsHonorTheRequestedPhase`. Compare the emitted instructions with the requested-phase contract, including the absence of contradictory own-skill-only instructions. Preserve discovery, typed and activated routes, Codex and OpenCode, and all existing model choices.
8. MUST address F9 (2026-12-13, unavailable Verification repair). In the canonical Settle reference keep the exact amendment handoff when any author is listed. Only a session listing none may repair an authorized unsatisfiable Verification inline. Retain discovery, re-read on retry, the no-skip rule and all Settle behavior. Check both copies and both branches in `TestSettleRoutesVerificationRepairByAuthorAvailability`, rejecting unconditional delegation or unconditional inline editing. Leave QA settlement text intact.
9. MUST measure source and derived paths in a disposable copy before refreshing. For owned skills run `make skills-sync`, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `make skills-sync`. After Baseline source edits run `go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1`, `make baseline-digests`, then `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text`. Check actual deltas per command against its exact sanctioned outputs. Use no other generator, direct derived edit, release metadata change or project installation. Recheck the source and both regenerated copies for stale wording.
10. MUST stay inside the original 33-path grant. The governed subset is the ten canonical and mirrored skill entry files, two canonical references, root template, template index, Spec workflow module, two formatter goldens, profile digest file and three agent files under Governed interfaces below. Use the speccheck package’s `GovernedPath` on the full list. Keep bounded tests, shared settings, checked-in agents, permissions, configuration, profiles and release state unchanged. If another path or output is required, identify it and stop that write while continuing independent corrections. Keep logs and fixtures outside the checkout and clean up on every exit.

## Subtasks

- [ ] Pin the event, rendering, dispatch and recovery contracts in their owning tests. Record the prior mismatches.
- [ ] Bind the dormant proof to captured events and reconcile the deferral and activation records.
- [ ] Align generated authors with the four handoffs and restore the no-author repair route.
- [ ] Correct the portable and project guidance, regenerate only sanctioned outputs and record exact changed paths per command.

## Acceptance Criteria

- [ ] F6 tests accept native Write and Edit with the same call identity across events and correct bytes, for each supported probe outcome. Reject every inconclusive case in Requirement 1 even with an existing file, including shell-only, prose-only, wrong-directory same basename, mismatched IDs, conflicting path, wrong bytes and incorrect or empty marker. The opt-in test explicitly skips. The indexed record matches Task 06 with the current digest and all three live cases remain unobserved.
- [ ] F7 checks find the conditional command in both rendered documents and goldens. Roundfix's guide requires real proof and separate authorization. No instruction directs immediate activation here. Replanning retains the corrected text.
- [ ] F8 checks cover each role's own phase, PRD alone serving Idea, TechSpec and Tasks, PRD plus Tasks retaining Tasks, other missing-phase combinations, full and empty declarations, invalid requests and attempted phase substitution. Check the fixed mapping from idea, prd, techspec and tasks to write-idea, write-prd, write-techspec and write-tasks respectively. Verify installed headers, author body, tools, marker, stable order and second-install bytes. Research and Reader stay unchanged.
- [ ] F9 checks find both recovery paths with no conflicting unconditional route. All mirrors and version records validate. Only the governed interfaces enumerated below and ordinary interfaces change, within each command's approved outputs.

## Context

### Governed interfaces

- interface: `.agents/skills/write-idea/SKILL.md`
- interface: `.agents/skills/write-prd/SKILL.md`
- interface: `.agents/skills/write-techspec/SKILL.md`
- interface: `.agents/skills/write-tasks/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/modes.md`
- interface: `.agents/skills/roundfix/references/settle.md`
- interface: `skills/write-idea/SKILL.md`
- interface: `skills/write-prd/SKILL.md`
- interface: `skills/write-techspec/SKILL.md`
- interface: `skills/write-tasks/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `internal/baseline/assets/templates/root/spec-workflow.md`
- interface: `internal/baseline/assets/templates/index.json`
- interface: `internal/baseline/assets/modules/spec-workflow.json`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/AGENTS.md`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`
- interface: `internal/baseline/assets/profiles/standard-typescript-monorepo.json`
- interface: `docs/agents/spec-routing.md`
- interface: `docs/agents/specific-repository.md`
- interface: `docs/agents/setup-context.json`

### Ordinary interfaces and inputs

- instruction: `internal/agent/acpx_runner.go`
- instruction: `internal/agent/agent_test.go`
- instruction: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/_index.md`
- interface: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/run-exemption-proof.md`
- interface: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/repository-activation.md`
- interface: `internal/agent/claude_hook_proof_test.go`
- interface: `skills/authoring.go`
- interface: `skills/authoring_test.go`
- interface: `skills/authoring_delegation_test.go`
- interface: `skills/roundfix_layout_test.go`
- interface: `skills/roundfix/references/modes.md`
- interface: `skills/roundfix/references/settle.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `internal/baseline/authoring_root_statement_test.go`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/testdata/catalog.diagnostics.golden.json`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `AGENTS.md`

## Consumers

- Native tool evidence — consumers: `./internal/agent`
- Generated author definitions and routing — consumers: `./skills`
- Baseline render contract — consumers: `./internal/baseline`

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/agent -run '^(TestHookProofRequiresNativeToolEvidence|TestTheHookProbeSettingsHoldAWriteEditHandler|TestAClaudeAgentSessionHookSeesTheRunMarker)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestHookProofRequiresNativeToolEvidence TestTheHookProbeSettingsHoldAWriteEditHandler; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; grep -qF -- "--- SKIP: TestAClaudeAgentSessionHookSeesTheRunMarker " "$f" && awk '/--- SKIP:/ {n++} END {exit n!=1}' "$f"` — Hermetic event and settings checks pass with only the opt-in skip.
- `d=docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references; r="$d/run-exemption-proof.md"; test -s "$r" || exit 1; grep -Eq '[|] *0450 *[|][^|]*[|] *run-exemption-proof[.]md *[|] *$' "$d/_index.md" || exit 1; t="$(shasum -a 256 < internal/agent/claude_hook_proof_test.go)" || exit 1; a="$(shasum -a 256 < internal/agent/acpx_runner.go)" || exit 1; printf '%s\n' "verdict: deferred" "owner: Supervisor" "candidate: sha256:${t%% *}" "runner: sha256:${a%% *}" "command: ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1 go test -count=1 -v ./internal/agent -run '^TestAClaudeAgentSessionHookSeesTheRunMarker$'" "local: probe settings PASS, opt-in test SKIP, Run Marker PASS" "prior attempt: weekly quota exhausted before prompted file verification" "decision: Marcio 2026-12-12 22:25 BRT" "retry: no earlier than 2026-12-14 BRT, use the available environment regardless of migration status and preserve ongoing Runs" | cmp - "$r" || exit 1; awk '{s=s " " $0} END {gsub(/[[:space:]]+/," ",s); exit !(index(s,"native Write or Edit") && index(s,"same tool call ID") && index(s,"prompted bytes"))}' "$d/repository-activation.md"` — Exact current deferral and pending positive evidence.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./skills -run '^(TestInstalledAuthorsHonorTheRequestedPhase|TestGeneratedSubagentsMatchTheirContract|TestTheAuthoringSkillsDelegateADeclaredPhase|TestTheAuthoringSkillsSwitchToTheDeclaredFallback|TestTheRoundfixSkillGathersDecisionsBeforeADelegatedPhase|TestTheAuthorBodyDelegatesItsSweepsByDefault)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestInstalledAuthorsHonorTheRequestedPhase TestGeneratedSubagentsMatchTheirContract TestTheAuthoringSkillsDelegateADeclaredPhase TestTheAuthoringSkillsSwitchToTheDeclaredFallback TestTheRoundfixSkillGathersDecisionsBeforeADelegatedPhase TestTheAuthorBodyDelegatesItsSweepsByDefault; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f"` — Generated and installed authors agree with both skill copies.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./skills -run '^(TestSettleRoutesVerificationRepairByAuthorAvailability|TestAuthorialSkillSync|TestEveryOwnedSkillVersionIsRecorded)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestSettleRoutesVerificationRepairByAuthorAvailability TestAuthorialSkillSync TestEveryOwnedSkillVersionIsRecorded; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f"` — Both repair routes, mirrors and skill versions.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; env -u ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF go test -count=1 -v ./internal/baseline -run '^(TestGuardReinstallWaitsForActivationPrerequisites|TestTheSpecWorkflowRootBlockStatesHowAnAuthoringPhaseKeepsItsModel|TestCatalogDigest|TestEveryBaselineModuleVersionIsRecorded)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestGuardReinstallWaitsForActivationPrerequisites TestTheSpecWorkflowRootBlockStatesHowAnAuthoringPhaseKeepsItsModel TestCatalogDigest TestEveryBaselineModuleVersionIsRecorded; do grep -qF -- "--- PASS: $t " "$f" || { cat "$f"; exit 1; }; done; awk '/--- SKIP:/ {bad=1} END {exit bad}' "$f"` — Rendered instructions and recorded catalog.
- `for p in AGENTS.md docs/agents/spec-routing.md; do awk '{s=s " " $0} END {gsub(/[[:space:]]+/," ",s); exit !(index(s,"activation prerequisites") && index(s,"roundfix skills install --target project") && !index(s,"After the Baseline update that brings this text, run"))}' "$p" || exit 1; done; awk '{s=s " " $0} END {gsub(/[[:space:]]+/," ",s); exit !(index(s,"Run Exemption Proof") && index(s,"separate authorization"))}' docs/agents/specific-repository.md` — The project receives conditional guidance and retains its local hold.

## References

- `_prd.md` → User Stories 1–5, Core Features 2–7, 10, 22–24, Success Metrics 1 and 3, Unreachable Acceptance and Decisions on verification and activation.
- `_techspec.md` → Rule Texts, Baseline Texts, Run Exemption Proof, Testing Approach, Live evidence and pending activation, Build Order 4–7.
- Tasks 06–10 and 13, ADR-0431, ADR-0493 and ADR-0494.
