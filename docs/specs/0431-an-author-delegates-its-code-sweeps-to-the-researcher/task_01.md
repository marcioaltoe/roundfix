---
task: task_01
spec: 0431-an-author-delegates-its-code-sweeps-to-the-researcher
status: completed
type: backend
complexity: medium
---

# Task 01: The generated Author Subagent delegates its sweeps and keeps a budget

## Overview

This Task delivers `_techspec.md` → Build Order 1: the new Author Subagent body, the `reader` key in the generator with the Reader Subagent file, their tests, this repository's regenerated author files, the new ADR with its four amendments and the glossary entries. Project Config does not accept `reader` until task_02, so this repository generates no Reader Subagent yet.

## Requirements

The amendments of 2026-12-08 that the plan of Spec 0434 recorded (its Codex-harness decision record, numbered after this Spec's ADRs) amended ADR-0401 (the harness `codex` in the Authoring Model Declaration) and ADR-0430 (a fallback for `research`, `haiku` at `medium`, and for the reader entry, `sonnet` at `low`). Spec 0434 delivers those amendments and depends on Spec 0431. Spec 0431 delivers the state before them: Claude Code only, and the reader entry without a fallback. The difference between this Task and the current text of ADR-0401 and ADR-0430 is not a conflict, because it is the decided delivery order; do not stop for it.

This Task changes none of the thirteen Governed Paths of `_authorization.md`; Tasks 02 to 04 change them. Its declared paths are product code, its tests, ADRs, the glossary and the `.claude/agents/` files that `_authorization.md` → Sanctioned regeneration lists, so the tooling mutation allowlist of the implement-task skill does not bound it: its scope is the paths under `## Context`.

1. MUST write the author body of `_techspec.md` → Interfaces, Author body: items 1 and 2 unchanged, items 3 to 6 as given, for every Author Subagent the generator writes.
2. MUST add `reader` to the generator's authoring keys and generate the Reader Subagent file of `_techspec.md` → Interfaces, with the marker `skills.authoring.claude.reader`, `model` and `effort` as declared and the tools line exactly `Read, Grep, Glob` whatever the entry declares.
3. MUST keep `_techspec.md` → Invariants 1 to 4 and 6: no generated file carries a `maxTurns` line; without a `reader` entry no Reader Subagent is written and a left-over generated one is removed; a second installation changes no file; no existing test function is renamed or removed.
4. MUST update the contract constants of `TestGeneratedSubagentsMatchTheirContract` to the new bodies and add, each calling `t.Parallel()` first, `TestTheAuthorBodyDelegatesItsSweepsByDefault` (the four kinds of sweep, the one-path-or-one-command exception, the self-sweep with its report line, the budget of 20 with what it does not count, the `roundfix-reader` line), `TestNoGeneratedSubagentCarriesATurnLimit`, `TestTheReaderSubagentHoldsOnlyTheCheckoutReadingTools` and `TestInstallWritesTheReaderSubagentOnlyWhenDeclared` (generate, remove a left-over one, a second run unchanged).
5. MUST regenerate this repository's four Author Subagent files with `go run -buildvcs=false ./cmd/roundfix skills install --target project`, never editing them by hand.
6. MUST write the ADR that `_prd.md` → Core Feature 6 describes as `docs/adr/0460-an-author-subagent-delegates-its-sweeps-to-the-research-subagent.md`, taking the next free ordinal when another Spec used 0460 first, and add `ADR-0460` to `amended_by` with a dated notice, as `docs/agents/docs-layout.md` prescribes, in ADR-0401, ADR-0402, ADR-0415 and ADR-0430.
7. MUST write through domain-modeling the glossary entries of `_prd.md` → Glossary in `CONTEXT.md`: add **Reader Subagent** and **Author Reading Budget**; revise **Author Subagent**, **Authoring Model Declaration** and **Recommended Authoring Declaration**.

## Subtasks

- [ ] Write the author body and the Reader Subagent file in the generator.
- [ ] Add the tests and update the contract constants.
- [ ] Regenerate this repository's author files.
- [ ] Write the ADR, its amendments and the glossary entries.

## Acceptance Criteria

- [ ] Every generated Author Subagent states the delegation default, the exception, the self-sweep, the Author Reading Budget and the `roundfix-reader` line, and no generated file carries a turn limit.
- [ ] A declared `reader` entry yields the Reader Subagent with exactly three checkout-reading tools; an undeclared one yields none and removes a left-over one; a second run changes nothing.
- [ ] The ADR, its four amendment notices and the five glossary entries exist.

## Context

- instruction: `docs/agents/docs-layout.md`
- instruction: `docs/agents/domain.md`
- interface: `skills/authoring.go`
- interface: `skills/authoring_test.go`
- interface: `.claude/agents/roundfix-idea-author.md`
- interface: `.claude/agents/roundfix-prd-author.md`
- interface: `.claude/agents/roundfix-techspec-author.md`
- interface: `.claude/agents/roundfix-tasks-author.md`
- creates: `docs/adr/0460-an-author-subagent-delegates-its-sweeps-to-the-research-subagent.md`
- interface: `docs/adr/0401-each-authoring-phase-runs-on-the-model-its-repository-declares.md`
- interface: `docs/adr/0402-the-research-subagent-reads-and-never-runs-a-command-or-writes-a-file.md`
- interface: `docs/adr/0415-doctor-and-the-update-check-recommend-an-authoring-model-declaration-when-none-is-declared.md`
- interface: `docs/adr/0430-the-recommended-authoring-declaration-carries-a-fallback-for-each-authoring-phase.md`
- interface: `CONTEXT.md`

## Consumers

- the generated Author Subagent and Reader Subagent files — consumers: `./skills`, `./internal/cli`

## Verification

- `f="$(mktemp)"; for t in TestTheAuthorBodyDelegatesItsSweepsByDefault TestNoGeneratedSubagentCarriesATurnLimit TestTheReaderSubagentHoldsOnlyTheCheckoutReadingTools TestInstallWritesTheReaderSubagentOnlyWhenDeclared TestGeneratedSubagentsMatchTheirContract; do go test -count=1 -timeout 20m -v -run "^($t)\$" ./skills > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -q -- "--- PASS: $t " "$f" || { echo "missing test: $t"; exit 1; }; done; go test -count=1 -timeout 20m ./skills && go test -count=1 -timeout 30m ./internal/cli` — expected: exit 0; the new tests pass by name and both consuming packages pass.
- `for a in idea prd techspec tasks; do tr -s '[:space:]' ' ' < ".claude/agents/roundfix-$a-author.md" | grep -qF -- "Keep the Author Reading Budget" || { printf 'missing budget in %s\n' "$a" >&2; exit 1; }; done` — expected: exit 0; the regenerated author files carry the budget.
- `test -f docs/adr/0460-an-author-subagent-delegates-its-sweeps-to-the-research-subagent.md && for a in docs/adr/0401-each-authoring-phase-runs-on-the-model-its-repository-declares.md docs/adr/0402-the-research-subagent-reads-and-never-runs-a-command-or-writes-a-file.md docs/adr/0415-doctor-and-the-update-check-recommend-an-authoring-model-declaration-when-none-is-declared.md docs/adr/0430-the-recommended-authoring-declaration-carries-a-fallback-for-each-authoring-phase.md; do grep -q '^amended_by: .*ADR-0460' "$a" || { echo "no amendment in $a"; exit 1; }; done && grep -F -- '**Reader Subagent**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Reader Subagent\*\*(:| —( |$))' && grep -F -- '**Author Reading Budget**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Author Reading Budget\*\*(:| —( |$))' && grep -F -- '**Author Subagent**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Author Subagent\*\*(:| —( |$))' && grep -F -- '**Authoring Model Declaration**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Authoring Model Declaration\*\*(:| —( |$))' && grep -F -- '**Recommended Authoring Declaration**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Recommended Authoring Declaration\*\*(:| —( |$))'` — expected: exit 0; the ADR, its four amendments and the five glossary entries exist.

## References

- `_prd.md` → Goals; User Story 1; Core Features 1, 2, 4 and 6; Success Metrics 1 and 3; Glossary
- `_techspec.md` → Interfaces (Author body, Reader Subagent file); Invariants; Testing Approach; Build Order 1; ADR Alternatives
- ADR-0401, ADR-0402, ADR-0415, ADR-0430

## Result

Skills loaded: systematic-debugging, no-workarounds, implement-task, coding-guidelines, golang-testing, testing-boss, domain-modeling, tech-writer, evidence-gate, roundfix.

- Acceptance criterion 1: generated authors now carry the exact delegation, exception, self-sweep reporting, 20-call budget and Reader instructions. Added explicit coverage for all four sweep kinds and absence of turn limits. Regenerated the four repository authors with `go run -buildvcs=false ./cmd/roundfix skills install --target project` (exit 0); no Reader was generated because this repository has no reader declaration yet.
- Acceptance criterion 2: added reader to the generator key list and its full body contract. Its tool list ignores declared extra tools. Installation coverage exercises absence, declaration, unchanged second installation (bytes, modes and modification times), and removal after undeclaration.
- Focused check: `go test ./skills -run 'Test(TheAuthorBody|NoGenerated|TheReader|InstallWritesTheReader|GeneratedSubagents)' -count=1` exited 0 (`ok roundfix/skills 0.044s`). No existing test function was renamed or removed.
- Acceptance criterion 3: wrote ADR-0460, added its four amendment notices and header references, revised the three existing glossary definitions and added Reader Subagent and Author Reading Budget. ADR-0464's later delivery remains recorded separately.
- `git diff --check` exited 0. The only pre-existing changed path was this Task file; its status was preserved. Declared Verification and repository gates remain for the Daemon; no commit, push or cross-project message was made.

### Verification feedback repair — attempt 1

Inspected the Daemon diagnostic artifact. The amendment headers appended ADR-0460 after higher ordinals, so Baseline regeneration proposed sorting three headers; the two new glossary definitions also lacked required final `_Avoid_` lists. Sorted those amendment references and added the glossary lists, without changing tests or Task status.

Focused evidence after repair:
- `go test -tags docscontract ./internal/docscontract -run '^TestGlossaryAvoidLinesArePlainLists$' -count=1` exited 0.
- `go test -tags docscontract ./internal/cli -run '^TestBaselineUpdateSurfaceTranscript(ThisRepositoryIsCurrent|KeepsTheClaudeInstructionLink)$' -count=1` exited 0. These exercise Baseline's current-repository plan, which now requests no documentation changes.
- Initial untagged invocations selected no tests; only the tagged results above provide evidence.

The full regeneration contract and configured Verification remain for the Daemon's rerun.

## Carry-forward provenance

- Source Run: `run_20261209T013524Z_7e47992b7aef021e`
- Source commit: `770d83dacfff037c99b2e89cd0188ee9930ba172`
