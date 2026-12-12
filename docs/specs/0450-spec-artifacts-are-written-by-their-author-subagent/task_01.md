---
task: task_01
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: backend
complexity: medium
---

# Task 01: Decide one tool call on an Authoring Artifact

## Overview

Create the Guard Decision: a new package that names an Authoring Artifact by its file name and position under a Spec Root, and decides one Claude Code tool call against the repositories that may govern it. The package is pure: it reads no file, imports no other package of this repository and is proven by table tests. The glossary gains the Spec's terms in the same change, because the package implements the definition of an Authoring Artifact.

## Requirements

1. MUST add the package `internal/authoringguard` with the types `Call`, `Author`, `Repository` and `Decision` and the functions `Kind(name string) (phase string, ok bool)` and `Decide(call Call, candidates []Repository) Decision`, as the TechSpec's `Interfaces` section gives them.
2. MUST make `Kind` accept exactly `_idea.md` (idea), `_prd.md` (prd), `_techspec.md` (techspec), `_tasks.md` and every `task_*.md` (tasks), and nothing else; it does no I/O.
3. MUST make `Decide` follow Guard invariants 2 to 8 of the TechSpec that do not need I/O: it decides only a `PreToolUse` call on `Write` or `Edit` with a non-empty path; the first candidate that declares an authoring phase and whose Spec Root is the parent of the target's folder decides; a folder named `_archived` is not a Spec folder; a file under `references/`, the authorization record and a file with one of the five names outside the Spec Root are let through; `agent_type` is compared by equality with the deciding repository's Author Subagent names, never by prefix.
4. MUST make a refusal carry the four-line reason of API Contract 1, with the path relative to the deciding repository's root and the Author Subagent of the file's kind, or the first declared one when that phase is not declared.
5. MUST NOT import any other package of this repository and MUST NOT read the environment or a file: the Run Marker, Project Config and repository discovery belong to the command of task_02.
6. MUST write the glossary entries of the PRD's and the TechSpec's `## Glossary` sections into `CONTEXT.md` through the domain-modeling skill: add **Authoring Artifact** and **Authoring Write Guard**, and change **Author Subagent**, **Harness Permission File** and **Declared Skill Header** so that each states its relation to the guard (the Author Subagent is the only writer of an Authoring Artifact where one is declared; the Harness Permission File holds the guard's entry as the one exception of ADR-0493; the Declared Skill Header decides nothing about who writes).

## Subtasks

- [ ] Add the package with `Kind`, `Decide` and the refusal text.
- [ ] Add table tests for the kinds and for each decision case.
- [ ] Write the five glossary entries.

## Acceptance Criteria

- [ ] `TestKindNamesTheFiveAuthoringArtifacts` passes: the five names map to their phases and `_authorization.md`, `qa-report.md`, `task.md`, `tasks.md` and `_prd.md.bak` are not kinds.
- [ ] `TestDecideRefusesTheSessionOnAnAuthoringArtifact` passes: for each of the five kinds, an empty `agent_type` is refused with the four-line reason naming the kind's Author Subagent.
- [ ] `TestDecideLetsTheAuthorSubagentsThrough` passes: each of the four Author Subagents may write each of the five kinds (ADR-0494).
- [ ] `TestDecideRefusesEveryOtherAgent` passes: the Research Subagent, the Reader Subagent, a built-in subagent, a fork and a name that only begins like an author's (`roundfix-prd-author-x`) are refused.
- [ ] `TestDecideLetsOtherFilesThrough` passes: a file under `references/`, the authorization record, a name outside the Spec Root, an `_archived` folder, an external Spec Root that does not contain the target, another event, another tool, an empty path and a repository that declares no phase are let through.
- [ ] `TestDecideUsesTheFirstCandidateThatGovernsTheTarget` passes: with a sibling worktree first and the session's repository second, the sibling decides.
- [ ] `CONTEXT.md` holds a Glossary Definition line for **Authoring Artifact** and **Authoring Write Guard**.

## Context

- instruction: `.agents/skills/domain-modeling/SKILL.md`
- creates: `internal/authoringguard/guard.go`
- creates: `internal/authoringguard/guard_test.go`
- interface: `CONTEXT.md`

## Consumers

None. The package is new and nothing consumes it before task_02.

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/authoringguard > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestKindNamesTheFiveAuthoringArtifacts TestDecideRefusesTheSessionOnAnAuthoringArtifact TestDecideLetsTheAuthorSubagentsThrough TestDecideRefusesEveryOtherAgent TestDecideLetsOtherFilesThrough TestDecideUsesTheFirstCandidateThatGovernsTheTarget; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `grep -F -- '**Authoring Artifact**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Authoring Artifact\*\*(:| —( |$))' && grep -F -- '**Author Subagent**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Author Subagent\*\*(:| —( |$))'` — expected: exit 0.
- `grep -F -- '**Authoring Write Guard**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Authoring Write Guard\*\*(:| —( |$))' && grep -F -- '**Harness Permission File**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Harness Permission File\*\*(:| —( |$))' && grep -F -- '**Declared Skill Header**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Declared Skill Header\*\*(:| —( |$))'` — expected: exit 0.

## References

- `_prd.md` → Goals 1, User Stories 1 and 2, Core Features 1, 4, 7, 8, 9, 11 and 25, `## Glossary`.
- `_techspec.md` → Build Order 1, System Architecture: Guard Decision, Interfaces (`Call`, `Decide`, Guard invariants), API Contract 1, Testing Approach, `## Glossary`.
- ADR-0493, ADR-0494.

## Result

Skills loaded: implement-task, coding-guidelines, domain-modeling, golang-structs-interfaces, golang-testing, testing-boss, tech-writer, evidence-gate, systematic-debugging.

Implemented the pure Call, Author, Repository, Decision, Kind and Decide interfaces with no repository imports, environment access or file reads.

Acceptance evidence:
- TestKindNamesTheFiveAuthoringArtifacts covers the five artifact kinds and rejected names.
- TestDecideRefusesTheSessionOnAnAuthoringArtifact checks the exact four-line refusal and phase-specific author for every kind on both Write and Edit.
- TestDecideLetsTheAuthorSubagentsThrough checks every declared author against every artifact kind.
- TestDecideRefusesEveryOtherAgent checks research, reader, built-in, fork and author-prefix callers.
- TestDecideLetsOtherFilesThrough covers references, authorization and QA records, outside-root paths, archived folders, external roots, other events/tools, empty paths and absent declarations.
- TestDecideUsesTheFirstCandidateThatGovernsTheTarget checks sibling precedence, repository-relative refusal paths, undeclared-phase fallback and skipping unrelated candidates.
- CONTEXT.md adds Authoring Artifact and Authoring Write Guard definitions and updates Author Subagent, Harness Permission File and Declared Skill Header to state their relation to the guard.

Focused check: `GOCACHE=/tmp/authoringguard-cache go test -race ./internal/authoringguard` exited 0 with the package passing. The initial verification feedback was caused by missing test functions; this revision adds all six test groups. No declared Verification command was rerun. The Daemon retains Task status and final Verification ownership.

## Carry-forward provenance

- Source Run: `run_20261212T165822Z_cd3cae021b8e11d4`
- Source commit: `7998610258653bc486475a3300573f7f4d0f7a53`
