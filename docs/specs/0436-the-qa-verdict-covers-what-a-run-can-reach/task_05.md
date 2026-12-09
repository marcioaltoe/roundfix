---
task: task_05
spec: 0436-the-qa-verdict-covers-what-a-run-can-reach
status: pending
type: docs
complexity: medium
---

# Task 05: The two Baseline clauses describe the rows a Run can reach

## Overview

The Baseline clause on the order of a delivery and the clause on outside evidence still describe the Pull Request row that the gate no longer writes and a declaration that names neither an owner nor a deadline. This Task rewords both, each keeping its identity, so an adopter receives the new wording at its next Baseline update as a change of the clause it already holds. It then regenerates the module version record, the Baseline digests and this repository's own guides.

## Requirements

1. MUST reword `clause.autonomous.loop-01-qa-once` in the autonomous-work module and `clause.spec.project-constraints-06-outside-evidence` in the spec-workflow module to the text of the TechSpec's API Contract 12, keeping the code spans of the current text and the bytes of every other sentence of both clauses.
2. MUST keep each clause's `id` and add no `replaces` key; no other clause of any module changes.
3. MUST change the literal of the reworded sentence in the Baseline's authoring-evidence clause test, in place, so the test pins the new text; every new or changed top-level test calls `t.Parallel()` first.
4. MUST record the module versions with `go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1`, then run `make baseline-digests`, then `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --yes --format text`, in that order, and keep the bytes each command writes. Each command writes only the outputs the Spec's `_authorization.md` lists for it under `## Sanctioned regeneration`; when `make baseline-digests` or the Baseline update rewrites a file this Task's Context does not declare, stop and report the file, as the TechSpec's Risks say.
5. MUST NOT change a Governed Path other than these paths of the Spec's `_authorization.md`: `internal/baseline/assets/modules/autonomous-work.json`, `internal/baseline/assets/modules/spec-workflow.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `docs/agents/autonomous-work.md`, `docs/agents/spec-routing.md` and `docs/agents/setup-context.json`. The `_authorization.md` list bounds the Governed Paths and no other path; this Task also changes the ordinary paths its Context declares, which are not Governed Paths: the clause test, `internal/baseline/module-versions.json` and the derived files under `internal/baseline/testdata/`.
6. MUST NOT change the Makefile, the CI workflows, `go.mod`, `.roundfixrc.yml` or any other Baseline clause.

## Subtasks

- [ ] Reword the clause on the order of a delivery.
- [ ] Reword the clause on outside evidence.
- [ ] Change the literal of the clause test.
- [ ] Record the module versions, regenerate the digests and update this repository's Baseline.

## Acceptance Criteria

- [ ] The autonomous-work guide says that with no Pull Request open the gate writes no Pull Request row, and that the older rule holds for a report already written.
- [ ] The Spec routing guide says that a declaration under Unreachable Acceptance names the owner who proves it and the deadline in days counted from the merge.
- [ ] Both clauses keep their ids and gain no `replaces` key; the Baseline package tests pass with the regenerated digests.
- [ ] The derived files are the bytes the sanctioned commands write, and no undeclared file changed.

## Context

- instruction: `docs/agents/specific-repository.md`
- interface: `internal/baseline/assets/modules/autonomous-work.json`
- interface: `internal/baseline/assets/modules/spec-workflow.json`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/authoring_evidence_clauses_test.go`
- interface: `internal/baseline/assets/profiles/standard-typescript-monorepo.json`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/catalog.diagnostics.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/unsatisfied-blocking-capabilities.golden.json`
- interface: `docs/agents/autonomous-work.md`
- interface: `docs/agents/spec-routing.md`
- interface: `docs/agents/setup-context.json`

## Consumers

- The text of the two Baseline clauses and the derived Baseline digests — consumers: `./internal/baseline`

## Verification

- `tr -s '[:space:]' ' ' < docs/agents/autonomous-work.md | grep -qF -- "With no Pull Request open the gate writes no Pull Request row" || { printf 'missing phrase in %s: %s\n' docs/agents/autonomous-work.md "With no Pull Request open the gate writes no Pull Request row" >&2; exit 1; }; tr -s '[:space:]' ' ' < docs/agents/spec-routing.md | grep -qF -- "naming the owner who proves it and the deadline in days counted from the merge" || { printf 'missing phrase in %s: %s\n' docs/agents/spec-routing.md "naming the owner who proves it and the deadline in days counted from the merge" >&2; exit 1; }` — expected: exit 0.
- `tr -s '[:space:]' ' ' < internal/baseline/authoring_evidence_clauses_test.go | grep -qF -- "the gate writes no Pull Request row" || { printf 'missing phrase in %s\n' internal/baseline/authoring_evidence_clauses_test.go >&2; exit 1; }; go test -count=1 ./internal/baseline` — expected: exit 0.

## References

- `_prd.md` → Core Feature 16, Decisions (2026-12-09, the two Baseline clauses).
- `_techspec.md` → API Contracts 12 and 13, Build Order 5, Risks & Considerations.
- ADR-0467, ADR-0258.
