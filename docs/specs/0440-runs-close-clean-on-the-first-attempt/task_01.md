---
task: task_01
spec: 0440-runs-close-clean-on-the-first-attempt
status: pending
type: backend
complexity: high
---

# Task 01: A repository declares its Hand-Back Check as a Baseline decision, and this repository declares its own

## Overview

The Baseline catalog gains the required decision `handback.check`, beside `verification.gate` and `verification.incremental`, with no default and no suggestion. `roundfix baseline plan` and `roundfix baseline update` report a manifest without it as a missing decision with exit 3 instead of failing with exit 2, refuse a value equal to a selected Verification tier, and the agent-instructions guide renders the declared command on the line after the two tiers. This repository declares `make fmt-check vet` through the Managed Refresh, and the user guide, the Roundfix skill's `baseline` reference and the glossary describe the decision.

## Requirements

1. MUST add the decision `handback.check` to the catalog as the TechSpec's Data Models state: type string, no `default`, no `suggestion`, one `renderBindings` entry for `guide.agent-instructions` with the token `handback.check`; list it in `requiredDecisions` of the core module and in each of the five built-in profiles; and add the token to the template index. Its value is a command or the literal `none`.
2. MUST render the decision in the agent-instructions guide template on the line after the two Verification tiers: the declared command when one is declared, or a sentence that no Hand-Back Check is declared when the value is `none`. The line says the check runs the repository's convention checks and no test suite, and that a command of seconds pays, as the TechSpec's "Time added and saved" reads. The line never calls the check a Verification.
3. MUST change `ResolveManifestInput` so that a required decision with no suggestion is reported as a new decision with no suggested value, as API Contract 1 states: `roundfix baseline plan` and `roundfix baseline update` end with exit 3, state `action_required`, category `decision`, write nothing, and the update prints `New decision: handback.check (<summary>)` with no suggested value; `--adopt-suggested` does not answer it. The exit-2 failure "has no suggested value" no longer happens for such a decision.
4. MUST add the blocking divergence `handback.check.equals-tier` to the profile alignment: a value equal to the selected `verification.gate` or `verification.incremental`, compared after trimming and collapsing whitespace, is refused, and its next action names the tier as `selected repository Verification` or `selected incremental Verification`. `none` and a distinct command align. No other check reads the command (API Contract 1, PRD Core Feature 2).
5. MUST keep the existing profile decision gap for a Custom Baseline Profile that does not list the decision, with the repair its text already names (ADR-0372).
6. MUST assert Surface Transcript 1 of the TechSpec in one named test, `TestBaselineUpdateRefusesAHandBackCheckEqualToTheRepositoryVerificationTranscript`, which runs the product binary on this repository's tree, compares every line of stdout and stderr, in order, and the exit code 3, with only the transcript's declared controlled variations, and shows that no file of the tree changed. The test reads the live repository, so it lives in a `docscontract` file declared `//verify:always`.
7. MUST add the other tests named in the Verification below on the model of the incremental Verification decision tests: the decision declared without a default or a suggestion, every built-in profile requiring it, exit 3 with no suggestion, `--adopt-suggested` leaving it unanswered, both equality refusals, `none`, the rendered line in both forms, and the one gap of a profile without the decision. Update the fixtures of the four granted Baseline test files so that they answer every required decision.
8. MUST run the regeneration commands of `_authorization.md` that this Task needs, in the order the record gives them: `make skills-sync`, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, `go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1`, `make baseline-digests`, then the Managed Refresh with `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text --decision handback.check='make fmt-check vet'`, and last the `-record-skill-coverage` step, `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`. Keep the bytes each command writes and write none of its outputs by hand.
9. MUST measure the files those commands and the Managed Refresh rewrite again on this Task's base, because the TechSpec measured them with an approximate edit on an older tree. When one of them, or a test or guide that pins the changed text, is a Governed Path outside the `paths:` of `_authorization.md`, such as `internal/cli/baseline_documentation_contract_test.go` or the `setup-context-driven` skill, the Task MUST NOT edit it: it restores that file, writes a Decision Needed Line that names the path and the command, and hands back, as the maintainer's grant of 2026-12-09 requires.
10. MUST declare this repository's Hand-Back Check as `make fmt-check vet` through the Managed Refresh above, so that `docs/agents/setup-context.json` records `handback.check` under that key, adds no entry to its `verification` array, and `docs/agents/agent-instructions.md` names the command (PRD Core Feature 10).
11. MUST describe the Hand-Back Check, its declaration at adoption and at update, the refusal of a value equal to a tier and the literal `none` in `docs/user-guide/context-driven-development.md` and in the Roundfix skill's `baseline` reference; in the skill's `SKILL.md`, raise its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys, and leave the rest of that file as it is.
12. MUST write the glossary entry **Hand-Back Check** in `CONTEXT.md` through the domain-modeling skill: the one command a repository declares that runs its convention checks and no test suite, which the Agent runs before it hands back and which is never a Verification.
13. MUST NOT change a Makefile, a CI workflow, `go.mod`, a lint configuration or `.roundfixrc.yml`, and MUST NOT change a Governed Path the Spec's `_authorization.md` does not list. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.
14. Before handing back, MUST run whole the Go packages `./internal/baseline`, `./internal/cli` with the `docscontract` tag and `./skills`, and `./internal/docscontract` with the `docscontract` tag (the implement-task skill's handback rule).

## Subtasks

- [ ] Add the decision to the catalog, the core module, the five profiles, the template and its index.
- [ ] Report a required decision with no suggestion as a missing decision, and add the tier-equality divergence.
- [ ] Add the Surface Transcript test and the decision tests, and answer the decision in the granted fixtures.
- [ ] Run the regenerations and the Managed Refresh in the record's order, measuring every path they rewrite.
- [ ] Document the decision in the user guide and the skill's `baseline` reference, raise the skill version, and write the glossary entry.

## Acceptance Criteria

- [ ] Surface Transcript 1 holds byte for byte, exit code 3 included, and the tree has no changed file after it.
- [ ] A manifest without `handback.check` makes `roundfix baseline plan` and `roundfix baseline update` end with exit 3, state `action_required`, category `decision`, and write nothing, with or without `--adopt-suggested`; the update prints `New decision: handback.check (` with no suggested value.
- [ ] A value equal to either selected tier, with any extra whitespace, is refused naming that tier; `none` and a distinct command resolve the decision.
- [ ] The rendered agent-instructions guide names a declared command, or says none is declared, on the line after the two tiers; this repository's guide names `make fmt-check vet` and its `setup-context.json` records `handback.check` with no new `verification` entry.
- [ ] A Custom Baseline Profile without the decision gets one profile decision gap, and no built-in profile has one.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the Roundfix skill's `SKILL.md` pair and `baseline` reference, `internal/baseline/assets/decisions.json`, the core module, the five profiles, the template index and guide template, the two formatter goldens, `docs/agents/agent-instructions.md`, `docs/agents/spec-routing.md`, `docs/agents/setup-context.json`, `internal/baseline/plan_test.go`, `internal/cli/baseline_plan_test.go`, `internal/cli/baseline_human_test.go` and `internal/cli/baseline_release_gate_test.go`.
- [ ] The glossary, the user guide, both copies of the skill's `baseline` reference, the version record, the module version record, the coverage map review and the surface record hold the text and the entries of Requirements 8 to 12.

## Context

- instruction: `internal/baseline/incremental_verification_test.go`
- instruction: `internal/cli/baseline_incremental_verification_test.go`
- interface: `internal/baseline/assets/decisions.json`
- interface: `internal/baseline/assets/modules/core.json`
- interface: `internal/baseline/assets/profiles/go-cli-tui.json`
- interface: `internal/baseline/assets/profiles/go-cli-typescript-monorepo.json`
- interface: `internal/baseline/assets/profiles/python.json`
- interface: `internal/baseline/assets/profiles/rust-cli.json`
- interface: `internal/baseline/assets/profiles/standard-typescript-monorepo.json`
- interface: `internal/baseline/assets/templates/index.json`
- interface: `internal/baseline/assets/templates/guides/agent-instructions.md`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/agent-instructions.md`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`
- interface: `internal/baseline/update.go`
- interface: `internal/baseline/profile_alignment.go`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/testdata/catalog.diagnostics.golden.json`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/unsatisfied-blocking-capabilities.golden.json`
- interface: `internal/baseline/plan_test.go`
- interface: `internal/baseline/profile_decision_gap_test.go`
- creates: `internal/baseline/handback_check_test.go`
- interface: `internal/cli/baseline_plan_test.go`
- interface: `internal/cli/baseline_human_test.go`
- interface: `internal/cli/baseline_release_gate_test.go`
- creates: `internal/cli/baseline_handback_check_test.go`
- creates: `internal/cli/baseline_handback_check_docscontract_test.go`
- interface: `docs/agents/agent-instructions.md`
- interface: `docs/agents/spec-routing.md`
- interface: `docs/agents/setup-context.json`
- interface: `.secondbrain-export`
- interface: `docs/user-guide/context-driven-development.md`
- interface: `.agents/skills/roundfix/references/baseline.md`
- interface: `skills/roundfix/references/baseline.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The Baseline catalog, its decision list and its profiles, and the exit code and output of `roundfix baseline plan` and `roundfix baseline update` for a missing decision — consumers: `./internal/baseline`, `./internal/cli`
- This repository's Baseline guides and Setup Manifest, and the Roundfix skill text with its version record and the surface record — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/baseline > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestHandBackCheckDecisionIsDeclaredWithoutADefaultOrASuggestion TestEveryBuiltInProfileRequiresTheHandBackCheckDecision TestAHandBackCheckEqualToASelectedTierIsABlockingDivergence TestAHandBackCheckOfNoneOrADistinctCommandAligns TestAgentInstructionsRenderTheDeclaredHandBackCheck TestAProfileWithoutTheHandBackCheckDecisionHasOneGap TestResolveManifestInputReportsARequiredDecisionWithoutASuggestion TestIncrementalVerificationDecisionIsDeclaredWithoutADefault TestNoBuiltInProfileHasADecisionGap TestEveryBaselineModuleVersionIsRecorded; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -tags docscontract -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestBaselineUpdateRefusesAHandBackCheckEqualToTheRepositoryVerificationTranscript TestBaselineUpdateNamesTheMissingHandBackCheckDecision TestBaselineUpdateAdoptSuggestedLeavesTheHandBackCheckUnanswered TestBaselinePlanWithoutTheHandBackCheckDecisionExitsThree TestBaselineUpdateRefusesAHandBackCheckEqualToTheIncrementalVerification TestBaselineUpdateNamesTheMissingIncrementalDecision TestBaselinePlanWithoutIncrementalDecisionExitsThree TestBaselineUpdateSurfaceTranscriptThisRepositoryIsCurrent; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `grep -qF '"handback.check"' internal/baseline/assets/decisions.json && grep -qF '"handback.check"' internal/baseline/assets/modules/core.json && grep -qF '"handback.check"' docs/agents/setup-context.json && cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md && cmp .agents/skills/roundfix/references/baseline.md skills/roundfix/references/baseline.md && grep -qF 'handback.check' skills/roundfix/references/baseline.md && grep -qF 'handback.check' docs/user-guide/context-driven-development.md` — expected: exit 0.
- `tr -s '[:space:]' ' ' < docs/agents/agent-instructions.md | grep -qF -- "make fmt-check vet" || { printf 'missing phrase in %s: %s\n' docs/agents/agent-instructions.md "make fmt-check vet" >&2; exit 1; }; tr -s '[:space:]' ' ' < docs/user-guide/context-driven-development.md | grep -qF -- "Hand-Back Check" || { printf 'missing phrase in %s: %s\n' docs/user-guide/context-driven-development.md "Hand-Back Check" >&2; exit 1; }; tr -s '[:space:]' ' ' < skills/roundfix/references/baseline.md | grep -qF -- "Hand-Back Check" || { printf 'missing phrase in %s: %s\n' skills/roundfix/references/baseline.md "Hand-Back Check" >&2; exit 1; }` — expected: exit 0.
- `grep -F -- '**Hand-Back Check**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Hand-Back Check\*\*(:| —( |$))'` — expected: exit 0.
- `grep -qF 'handback.check' skills/roundfix/references/baseline.md || exit 1; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Stories 1 and 5, User Experience (Declaring the check), Core Feature 1, Core Feature 2, Core Feature 10, Core Feature 22, Core Feature 23, Success Metric 1.
- `_techspec.md` → System Architecture (Baseline catalog), Data Models, API Contract 1, Surface Transcript 1, Coverage Map, Testing Approach (Baseline), Build Order 1, Risks & Considerations.
- ADR-0480, ADR-0372, ADR-0256.
- Delegated Decision of 2026-12-09: What shape does the Hand-Back Check decision take in the Baseline catalog?
- Delegated Decision of 2026-12-09: Which command does this repository declare as its Hand-Back Check?
- Delegated Decision of 2026-12-09: Where does a repository declare its Hand-Back Check?
