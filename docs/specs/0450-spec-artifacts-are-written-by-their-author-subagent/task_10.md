---
task: task_10
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: docs
complexity: high
---

# Task 10: State the rule in the Baseline and refresh this repository's guides

## Overview

Make adopters learn the rule from the Context-Driven Baseline: the root block for the Spec workflow tells each root instruction file that, where Author Subagents are declared for Claude Code, a session writes no Authoring Artifact, that the Authoring Write Guard refuses the attempt, and that the repository reinstalls its skills after the update that brings the text (Core Feature 22). The spec-workflow and autonomous-work modules state the rule where they tell a Supervisor what it writes. The Task raises the versions, regenerates the derived files with the sanctioned commands and refreshes this repository's own guides.

## Requirements

1. MUST add to the root block template `internal/baseline/assets/templates/root/spec-workflow.md` the sentences "Where Author Subagents are declared for Claude Code, a session writes no Authoring Artifact; the Authoring Write Guard refuses the attempt." and an instruction to run `roundfix skills install --target project` after the Baseline update that brings this text; keep the block's id and raise the template's version in `internal/baseline/assets/templates/index.json` and the block's version as ADR-0431 prescribes.
2. MUST state the rule in the record clause of `internal/baseline/assets/modules/spec-workflow.json` and in the clauses of `internal/baseline/assets/modules/autonomous-work.json` that tell a Supervisor what it writes (the clause that says the Supervisor authors Specs, and `clause.autonomous.supervisor-prohibition`): a Supervisor with Author Subagents hands every Authoring Artifact to them. When the guidance of `clause.autonomous.supervisor-prohibition` changes, MUST update the sentence `internal/baseline/catalog_test.go` pins for it.
3. MUST NOT write the Authoring Model Declaration and MUST NOT change the Update Check (ADR-0465, ADR-0371, Core Feature 23).
4. MUST raise the module versions with the record command `go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1`, then run `make baseline-digests`, then the Managed Refresh `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text`, exactly as the authorization record's `## Sanctioned regeneration` lists them; MUST NOT change a Governed Path outside the record's `paths`.
5. MUST add to `docs/agents/specific-repository.md` the rule that in this repository only an Author Subagent writes an Authoring Artifact, with the Authoring Write Guard as its enforcement in Claude Code.
6. SHOULD rebase on Spec 0448 if it merged first: both Specs raise the module version of `autonomous-work.json`, so the record command and `make baseline-digests` run again on the rebased tree.

### If a write is refused

Try each write normally. If the Go build cache refuses writes, use a writable
temporary cache for Agent checks and regeneration. Set
`GOCACHE="$(mktemp -d)" || exit 1` and `export GOCACHE` in the checking shell.
Keep `GOMODCACHE` unchanged.

Only if the sandbox refuses a required repository write, ask through the
runtime's normal approval tool with `require_escalated` for that one command.
Name the exact affected paths in Context and cite `_authorization.md`.
Limit direct edits to the template and index in Requirement 1, the two
modules and conditional catalog test change in Requirement 2, and the
repository guide in Requirement 5. Keep Governed Paths within the grant.

For a refused regeneration, request only the affected command exactly as
written in Requirement 4. Run those three commands in order, recording
module versions first, then running `make baseline-digests`, then the
Managed Refresh. Limit each to its listed outputs under Sanctioned
regeneration. Never hand-edit derived files.

No approval carries over. If approval is refused, stop and report the
command, paths and refusal as `Decision needed`. Do not bypass the refusal,
change profiles or sandbox policy, use `chmod` or `sudo`, or request full
access.

## Subtasks

- [ ] Add the rule to the root block template and raise its versions.
- [ ] Add the rule to the two modules and update the catalog test's pinned sentence.
- [ ] Record the module versions and regenerate the digests and goldens.
- [ ] Refresh this repository's guides and add the repository rule.

## Acceptance Criteria

- [ ] The root block template, `AGENTS.md` and `docs/agents/spec-routing.md` hold the sentence of Requirement 1.
- [ ] `docs/agents/autonomous-work.md` states that a Supervisor with Author Subagents hands every Authoring Artifact to them.
- [ ] `docs/agents/specific-repository.md` holds the repository rule.
- [ ] The tests of `./internal/baseline` pass, the formatter goldens and the profile digest included.

## Context

- interface: `internal/baseline/assets/templates/root/spec-workflow.md`
- interface: `internal/baseline/assets/templates/index.json`
- interface: `internal/baseline/assets/modules/spec-workflow.json`
- interface: `internal/baseline/assets/modules/autonomous-work.json`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/catalog_test.go`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/AGENTS.md`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`
- interface: `internal/baseline/assets/profiles/standard-typescript-monorepo.json`
- interface: `internal/baseline/testdata/catalog.diagnostics.golden.json`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `AGENTS.md`
- interface: `docs/agents/spec-routing.md`
- interface: `docs/agents/autonomous-work.md`
- interface: `docs/agents/setup-context.json`
- interface: `docs/agents/specific-repository.md`

## Consumers

- The Baseline catalog, the root block and the module texts — consumers: `./internal/baseline`

## Verification

- `for f in internal/baseline/assets/templates/root/spec-workflow.md AGENTS.md docs/agents/spec-routing.md; do tr -s '[:space:]' ' ' < "$f" | grep -qF -- "a session writes no Authoring Artifact; the Authoring Write Guard refuses the attempt." || { printf 'missing phrase in %s\n' "$f" >&2; exit 1; }; done; for f in docs/agents/autonomous-work.md docs/agents/specific-repository.md; do tr -s '[:space:]' ' ' < "$f" | grep -qF -- "Authoring Artifact" || { printf 'missing phrase in %s\n' "$f" >&2; exit 1; }; done; go test -count=1 ./internal/baseline` — expected: exit 0.

## References

- `_prd.md` → Goal 5, Core Features 22, 23 and 24.
- `_techspec.md` → Build Order 6, System Architecture: Baseline Texts, Risks & Considerations (Spec 0448; the owed measurement).
- ADR-0431, ADR-0465, ADR-0371, ADR-0494.

## Result

Skills loaded: implement-task, tech-writer, knowledge-workspace, evidence-gate

- The root template and refreshed AGENTS.md and spec-routing.md contain the guard rule and installation instruction; `rg` confirmed both refreshed guides.
- The refreshed autonomous-work guide states that a Supervisor with Author Subagents hands every Authoring Artifact to them; `rg` confirmed both clauses.
- The repository-specific guide states the Author Subagent and guard rule; `rg` confirmed it.
- The module version record and `make baseline-digests` passed; the latter restored the inadvertently changed docs-layout golden after the rule was moved to the correct record clause. The Managed Refresh succeeded after escalation for its Git-private transaction directory. `go test ./internal/baseline` passed with a temporary Go build cache, including the formatter goldens and profile digest. Changed paths were inspected; the out-of-grant golden is no longer changed.

## Carry-forward provenance

- Source Run: `run_20261213T031558Z_bbaa819405dbb1bc`
- Source commit: `c3b018455d3dc0f95a6c718249dea1973a3b006a`
