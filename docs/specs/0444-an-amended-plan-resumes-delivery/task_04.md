---
task: task_04
spec: 0444-an-amended-plan-resumes-delivery
status: pending
type: docs
complexity: medium
---

# Task 04: The routing and autonomous-work guides state the Plan Amendment route through the Baseline

## Overview

The Baseline that owns the routing guide and the autonomous-work guide gains the rule of a Plan Amendment: a change of a delivering Spec's plan is committed on the Item Branch, declared as a Correction of Defect Class `plan` and returned with `roundfix deliver retry <slug>`, and the default branch's plan is left as it is until the delivery pull request merges. The autonomous-work guide's sentence on carrying before amending names the same route for a parked queue item. The change is made in the two module sources and reaches this repository's guides, the formatter goldens and an adopter's plan through the three Baseline regenerations of the grant. It is verifiable alone through the Baseline package tests and the rendered guides.

## Requirements

1. MUST add to `internal/baseline/assets/modules/spec-workflow.json` the rule `rule.spec.plan-amendment` with one mandatory clause whose text is the `spec-routing, rule.spec.plan-amendment, mandatory` text of the TechSpec's Implementation Design, listed last in the rules of `guide.spec-routing`. The rule MUST NOT be listed under the profile's `requiredRules` and the clause MUST NOT be added to a required rule such as `rule.spec.artifacts`, because that needs a Source Baseline row (TechSpec, Risks & Considerations).
2. MUST reword, in `internal/baseline/assets/modules/autonomous-work.json`, the sentence on carrying before amending of `clause.autonomous.loop-01-qa-once` to the `autonomous-work, clause.autonomous.loop-01-qa-once` text of the TechSpec's Implementation Design, keeping the clause id, its force and every other sentence.
3. MUST then run the three Baseline regenerations of `_authorization.md`, in this order, after the hand edit and keeping the bytes each writes: `go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1`, which raises the two module versions (the Task names the next version and never a number); `make baseline-digests`; and `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --yes --format text`. Each command may write only the outputs the record lists for it.
4. MUST add, in the new test file the Context declares, `TestTheSpecWorkflowModuleCarriesThePlanAmendmentRule` (the rule's id, its one mandatory clause, its place last in `guide.spec-routing`, and its absence from `requiredRules`), `TestThePlanAmendmentRouteIsWrittenWhereverTheGuidesAreWritten` (the planned guides of an adopter, the formatter goldens and this repository's `docs/agents/spec-routing.md` and `docs/agents/autonomous-work.md` each hold the route once) and `TestAnAdopterOfTheEarlierRouteReceivesOnlyTheTwoGuidesAndTheManifest` (Success Metric 9: an update of a repository adopted at the previous module versions changes the two guides and the Setup Manifest and nothing else, and the Baseline then reports both guides current), modelled on `internal/baseline/secondbrain_indexus_clauses_test.go`; and update the force or text the existing clause tests pin for `clause.autonomous.loop-01-qa-once` as declared breaks of this Task.
5. MUST keep every Governed Path it changes within the grant of `_authorization.md`; the Governed Paths it changes are `docs/agents/spec-routing.md`, `docs/agents/autonomous-work.md`, `docs/agents/setup-context.json`, `internal/baseline/assets/modules/spec-workflow.json`, `internal/baseline/assets/modules/autonomous-work.json`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md` and `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`, and it changes no rule of the Baseline beyond the two of Requirements 1 and 2.
6. MUST NOT change the Makefile, CI, `go.mod`, lint configuration, `.roundfixrc.yml` or any skill.

## Subtasks

- [ ] Write the three Baseline tests and see them fail.
- [ ] Add `rule.spec.plan-amendment` to the spec-workflow module and reword the loop clause of the autonomous-work module.
- [ ] Run the module version record, the digest regeneration and the Baseline update, in that order.
- [ ] Update the clause tests that pin the reworded sentence.

## Acceptance Criteria

- [ ] The routing guide of this repository, its formatter golden and an adopter's planned guide each state the Plan Amendment rule once, as a mandatory rule listed last.
- [ ] The autonomous-work guide in the same three places names `roundfix deliver retry <slug>` and the Plan Amendment rule for a parked queue item, and no longer tells a Supervisor to carry before amending such an item.
- [ ] An update of a repository at the previous module versions changes only the two guides and the Setup Manifest, and the Baseline reports both guides current.
- [ ] The derived Baseline records are the bytes the three regenerations wrote, and no Governed Path outside the grant changes.

## Context

Builds on task_02, which delivers the Delivery Retry route the rule states. Specs 0438 and 0441 change no Baseline module this Task edits.

- instruction: `docs/adr/0486-a-plan-amendment-rides-on-the-item-branch-and-a-delivery-retry-checks-the-amended-plan-before-the-run.md`
- instruction: `internal/baseline/secondbrain_indexus_clauses_test.go`
- instruction: `internal/baseline/open_authoring_question_clauses_test.go`
- interface: `internal/baseline/assets/modules/spec-workflow.json`
- interface: `internal/baseline/assets/modules/autonomous-work.json`
- interface: `internal/baseline/assets/profiles/standard-typescript-monorepo.json`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/catalog.diagnostics.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `internal/baseline/clause_characterization_test.go`
- interface: `internal/baseline/loop_clause_test.go`
- interface: `internal/baseline/loop_and_go_clauses_test.go`
- creates: `internal/baseline/plan_amendment_rule_test.go`
- interface: `docs/agents/spec-routing.md`
- interface: `docs/agents/autonomous-work.md`
- interface: `docs/agents/setup-context.json`
- interface: `.secondbrain-export`

## Consumers

- The Baseline catalog, its module versions and the rendered guides — consumers: `./internal/baseline`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/baseline > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestTheSpecWorkflowModuleCarriesThePlanAmendmentRule TestThePlanAmendmentRouteIsWrittenWhereverTheGuidesAreWritten TestAnAdopterOfTheEarlierRouteReceivesOnlyTheTwoGuidesAndTheManifest TestEveryBaselineModuleVersionIsRecorded; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -qF -- 'rule.spec.plan-amendment' internal/baseline/assets/modules/spec-workflow.json && for p in docs/agents/spec-routing.md internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- 'declare it as a Correction of Defect Class' || { printf 'missing Plan Amendment rule in %s\n' "$p" >&2; exit 1; }; done` — expected: exit 0.
- `for p in docs/agents/autonomous-work.md internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- 'amend as the Plan Amendment rule of' || { printf 'missing amendment route in %s\n' "$p" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Goal (first), User Story 1, Core Feature 18, Success Metric 9, Decisions 12.
- `_techspec.md` → Implementation Design (the Baseline text of Build Order step 4), System Architecture (Baseline rule), Risks & Considerations, Testing Approach (Baseline), Build Order 4.
- ADR-0486.
