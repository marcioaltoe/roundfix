---
task: task_01
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
status: pending
type: backend
complexity: medium
---

# Task 01: Add the gpt-6.2 models to the Model Catalog and move the Baseline analysis to gpt-6.2-sol

## Overview

First half of the 2026-12-08 snapshot, split from the original task_01 because
one Agent turn could not finish the whole snapshot (Run
`run_20261209T040338Z_485aae597ec453bc`). This Task changes only the Model
Catalog and the Baseline semantic analysis constants, which no
public-documentation contract reads; task_06 moves the Recommended Profile
snapshot with every test, guide and skill text that the contracts tie to it.

## Requirements

1. MUST add `gpt-6.2-sol` and `gpt-6.2-astra` to the Codex Model Catalog in
   the order and with the descriptions of the TechSpec's Data Models; no
   identifier leaves the catalog.
2. MUST set the Baseline semantic analysis to `gpt-6.2-sol` then
   `gpt-6.1-sol`, both at `xhigh`; the two constants stay distinct.
3. MUST update the catalog picker and catalog-prefix tests of
   `internal/agent` and the Baseline analysis tests of `internal/baselineacp`
   that pin the old values, and every other test of the repository that a
   catalog order change breaks. Every new or changed test calls
   `t.Parallel()`.
4. MUST NOT change the Recommended Profile snapshot, its tests, the guides,
   the skills or `.roundfixrc.yml`; task_06 changes them.
5. The `_authorization.md` list bounds Governed Paths only; this Task changes
   the ordinary paths `internal/agent/catalog.go`, `internal/agent/agent_test.go`,
   `internal/agent/catalog_current_test.go`, `internal/baselineacp/analyzer.go`
   and the `internal/baselineacp` tests that pin the analysis models.

## Subtasks

- [ ] Model Catalog entries and their tests.
- [ ] Baseline analysis constants and their tests.

## Acceptance Criteria

- [ ] The catalog opens with `gpt-6.2-sol`, `gpt-6.2-astra`, `gpt-6.1-sol`, and no identifier left it.
- [ ] The Baseline analysis selects `gpt-6.2-sol` then `gpt-6.1-sol` at `xhigh`.

## Context

- interface: `internal/agent/catalog.go`
- interface: `internal/agent/agent_test.go`
- interface: `internal/agent/catalog_current_test.go`
- interface: `internal/baselineacp/analyzer.go`

## Consumers

- Model Catalog and Baseline analysis constants — consumers: `./internal/agent`, `./internal/baselineacp`, `./internal/cli`

## Verification

- `grep -q '"gpt-6.2-astra"' internal/agent/catalog.go && grep -qE 'PreferredModel[^"]*"gpt-6\.2-sol"' internal/baselineacp/analyzer.go && grep -qE 'FallbackModel[^"]*"gpt-6\.1-sol"' internal/baselineacp/analyzer.go && go test -count=1 ./internal/agent ./internal/baselineacp ./internal/cli` — expected: exit 0.
- `grep -q '"gpt-6.2-sol"' internal/agent/catalog.go && out="$(go test -count=1 -v -run '^(TestModelCatalogsExposeOrderedPickerData|TestModelCatalogOpensWithTheCurrentModels)$' ./internal/agent 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestModelCatalogsExposeOrderedPickerData TestModelCatalogOpensWithTheCurrentModels; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'no pass line for %s\n' "$t"; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Core Features 2-3.
- `_techspec.md` → Build Order 1, Data Models, Interfaces (invariants 1-3).
