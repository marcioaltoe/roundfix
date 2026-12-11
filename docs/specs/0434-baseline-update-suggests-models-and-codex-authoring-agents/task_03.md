---
task: task_03
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: backend
complexity: high
---

# Task 03: Generate both sets of authoring agents in every repository

## Overview

`roundfix skills install --target project` and the skills stage of `roundfix baseline update` write, in every repository and for each harness, the files of the block in effect: the Claude Code subagents of today, and one Codex Role per entry under `.codex/agents/`, plus `<role>_fallback` for an entry whose fallback is in effect. A second run changes nothing, a file whose entry left the block is removed, and an unmarked file at a generated path refuses installation before anything is written. The Task also generates and commits this repository's eight Codex Roles with the built command, accepts ADR-0499 and ADR-0500, marks the five decisions they amend, and updates the guides and the glossary that describe the generated files.

## Requirements

1. MUST make a project installation receive one `AuthoringDeclaration` per harness from `authoringDeclarations`, with `Declared` false and the recommendation's entries for a harness without a block, and make the skills stage of `roundfix baseline update` pass the same two. A user-level installation target receives neither set (invariant 9).
2. MUST add `CodexRoleName`, which replaces every hyphen of the subagent name with an underscore, and `GeneratedCodexRole`, which writes the exact layout of the TechSpec's Data Models: the marker comment on the first line, `name`, `description`, `model`, `model_reasoning_effort` and `developer_instructions`, with every backslash and every double quote of the instructions escaped. The role instructions move into one function that both generators call; the only difference between the harnesses is the role name's spelling.
3. MUST generate `roundfix_<phase>_author` for each phase entry in effect and `roundfix_<phase>_author_fallback` with the marker key `<entry>.fallback`, the fallback's model and effort and the same instructions; generate `roundfix_researcher` and `roundfix_reader` only when the Codex Role record names a confirmed reading setting, and then with it.
4. MUST keep invariant 1: a repository that declares its Claude block gets the bytes of each Claude Code file, Declared Skill Header and settings entry it gets before this Spec; the header and the settings entry of the Authoring Write Guard read only a declared Claude block (invariant 2).
5. MUST own, remove and refuse Codex Role files under the rules of the Claude Code files: a file is owned when its first non-blank line equals the marker of its key; an owned file whose key left the block in effect is removed; an unmarked file at a generated path, or `.codex/agents` as a symbolic link or as a file, is refused with today's sentences before the first file of either folder is written (invariant 3). Nothing under the Codex home is opened for writing, and nothing under `.codex/` outside `.codex/agents/` is written (invariant 4).
6. MUST print the installation lines and the Baseline update line of API Contract 3 exactly, add `Roles` and `RemovedRoles` (JSON `roles`, `removedRoles`) to `AuthoringInstall`, and inspect the generated roles beside the subagents.
7. MUST add a generated `.codex/agents/roundfix_*.toml` to the Adopter Maintenance Paths in `internal/releaseplan/managed.go`, and say so in `docs/user-guide/release-runbook.md` and `docs/user-guide/usage.md`.
8. MUST add `TestTheGeneratorRendersTheMeasuredRoleFile` in the docscontract package: it reads the measured role file of the Codex Role record's sample back by its layout, renders it again through `GeneratedCodexRole` and requires the same bytes (invariant 5).
9. MUST run `go run -buildvcs=false ./cmd/roundfix skills install --target project` after the code is done and keep the eight Codex Roles it writes for this repository, which declares no Codex block: `roundfix_<phase>_author` and `roundfix_<phase>_author_fallback` for `idea`, `prd`, `techspec` and `tasks`. The six `.claude/agents/roundfix-*.md` files keep their bytes. When the record names a confirmed reading setting the command also writes the two reading roles; keep them and say so in the Task's result.
10. MUST change ADR-0499 and ADR-0500 to `status: accepted`, add `ADR-0499` to the `amended_by` header of ADR-0401, ADR-0415, ADR-0447 and ADR-0464 and `ADR-0500` to that of ADR-0444, each with the dated notice after the changed text that `docs/agents/docs-layout.md` requires.
11. MUST update `docs/user-guide/commands/skills.md` for the two sets, the Codex Roles and the new lines; add **Codex Role** to `CONTEXT.md` and revise **Author Subagent**, **Research Subagent** and **Adopter Maintenance Path** there, through domain-modeling; then re-record `docs/references/behavior-surfaces.json` with the `-record-skill-coverage` step after the last guide edit.
12. MUST update the installation and `Baseline update:` transcripts that pin whole outputs in the command tests.

## Subtasks

- [ ] One declaration per harness into installation and the skills stage of the Baseline update.
- [ ] The Codex Role generator, its shared instructions, ownership, removal, refusal and inspection.
- [ ] The installation and Baseline update lines, and the pinned transcripts.
- [ ] The Adopter Maintenance Path and the release guides.
- [ ] This repository's eight Codex Roles from the built command.
- [ ] ADR acceptance and the five amendment notices.
- [ ] The skills guide, the glossary and the Behavior Surface Record.

## Acceptance Criteria

- [ ] `TestInstallGeneratesBothSetsOnTheRecommendation`: in a temporary repository with no authoring block, installation writes the six Claude Code subagents on the Claude recommendation and eight Codex Roles on the Codex recommendation, a second run changes no byte, Project Config keeps its bytes, and no Declared Skill Header or settings entry is written (Success Metric 1).
- [ ] `TestInstallKeepsADeclaredCodexBlockAndRemovesTheRest`: after a Codex block whose only entry is `prd` at `high` is declared, one Codex Role remains, seven are removed, and the six Claude Code files keep their bytes (Success Metric 2).
- [ ] `TestInstallRefusesAnUnmarkedFileBeforeWriting`: an unmarked file at a generated path of either folder, and `.codex/agents` as a link or as a file, refuse installation with no file of either folder written.
- [ ] `TestGeneratedCodexRoleNamesUseUnderscores`: every generated role name matches `^[a-z0-9_]+$`. Outside evidence: codex-cli 0.174.0 refused a hyphenated name with "agent_name must use only lowercase letters, digits, and underscores", as recorded in `docs/references/model-selection.md` and this Spec's `references/2026-12-10-codex-agent-file-characterization.md`.
- [ ] `TestACodexRoleIsAnAdopterMaintenancePath`: a generated `.codex/agents/roundfix_*.toml` is managed, and another file under `.codex/` is not.
- [ ] `TestTheGeneratorRendersTheMeasuredRoleFile` passes.
- [ ] The eight committed Codex Roles carry the marker of their key on the first line, and ADR-0499 and ADR-0500 are accepted with the five amended decisions marked.

## Context

- instruction: `docs/agents/docs-layout.md`
- instruction: `docs/references/model-selection.md`
- interface: `skills/authoring.go`
- interface: `skills/authoring_inspect.go`
- interface: `skills/skills.go`
- interface: `skills/authoring_test.go`
- interface: `skills/authoring_inspect_test.go`
- interface: `internal/cli/cli.go`
- interface: `internal/cli/authoring_models.go`
- interface: `internal/cli/baseline_update.go`
- interface: `internal/cli/authoring_models_test.go`
- interface: `internal/cli/published_skill_test.go`
- interface: `internal/cli/owned_skills_lock_test.go`
- interface: `internal/cli/baseline_update_test.go`
- interface: `internal/releaseplan/managed.go`
- interface: `internal/releaseplan/managed_test.go`
- creates: `internal/docscontract/codex_role_layout_test.go`
- creates: `.codex/agents/roundfix_idea_author.toml`
- creates: `.codex/agents/roundfix_idea_author_fallback.toml`
- creates: `.codex/agents/roundfix_prd_author.toml`
- creates: `.codex/agents/roundfix_prd_author_fallback.toml`
- creates: `.codex/agents/roundfix_techspec_author.toml`
- creates: `.codex/agents/roundfix_techspec_author_fallback.toml`
- creates: `.codex/agents/roundfix_tasks_author.toml`
- creates: `.codex/agents/roundfix_tasks_author_fallback.toml`
- interface: `docs/adr/0499-every-adopting-repository-gets-its-authoring-agents-for-claude-code-and-for-codex-on-its-declared-block-or-on-the-recommendation.md`
- interface: `docs/adr/0500-what-roundfix-generates-for-codex-lives-in-the-repository-and-roundfix-never-writes-the-users-codex-configuration.md`
- interface: `docs/adr/0401-each-authoring-phase-runs-on-the-model-its-repository-declares.md`
- interface: `docs/adr/0415-doctor-and-the-update-check-recommend-an-authoring-model-declaration-when-none-is-declared.md`
- interface: `docs/adr/0444-roundfix-writes-a-harness-permission-file-only-as-a-list-the-user-saw-and-confirmed.md`
- interface: `docs/adr/0447-in-an-adopter-a-change-to-the-files-roundfix-manages-or-to-a-context-md-needs-no-release.md`
- interface: `docs/adr/0464-the-authoring-model-declaration-gains-the-codex-harness-compiled-into-codex-custom-agents.md`
- interface: `docs/user-guide/commands/skills.md`
- interface: `docs/user-guide/release-runbook.md`
- interface: `docs/user-guide/usage.md`
- interface: `CONTEXT.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The installation lines, the `Baseline update:` authoring line, the JSON of `AuthoringInstall` and the generated file layout — consumers: `./skills`, `./internal/cli`, `./internal/releaseplan`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; nice go test -count=1 -tags docscontract -v -run '^(TestInstallGeneratesBothSetsOnTheRecommendation|TestInstallKeepsADeclaredCodexBlockAndRemovesTheRest|TestInstallRefusesAnUnmarkedFileBeforeWriting|TestGeneratedCodexRoleNamesUseUnderscores|TestACodexRoleIsAnAdopterMaintenancePath|TestTheGeneratorRendersTheMeasuredRoleFile)$' ./skills ./internal/releaseplan ./internal/docscontract > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestInstallGeneratesBothSetsOnTheRecommendation TestInstallKeepsADeclaredCodexBlockAndRemovesTheRest TestInstallRefusesAnUnmarkedFileBeforeWriting TestGeneratedCodexRoleNamesUseUnderscores TestACodexRoleIsAnAdopterMaintenancePath TestTheGeneratorRendersTheMeasuredRoleFile; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done; nice go test -count=1 -tags docscontract ./skills ./internal/releaseplan ./internal/docscontract ./internal/cli` — expected: exit 0.
- `for r in idea prd techspec tasks; do head -n 1 ".codex/agents/roundfix_${r}_author.toml" | grep -qxF -- "# roundfix:generated skills.authoring.codex.$r" || { printf 'missing or unmarked role of %s\n' "$r" >&2; exit 1; }; head -n 1 ".codex/agents/roundfix_${r}_author_fallback.toml" | grep -qxF -- "# roundfix:generated skills.authoring.codex.$r.fallback" || { printf 'missing or unmarked fallback role of %s\n' "$r" >&2; exit 1; }; done; git diff --quiet HEAD -- .claude/agents` — expected: exit 0.
- `grep -q '^status: accepted' docs/adr/0499-every-adopting-repository-gets-its-authoring-agents-for-claude-code-and-for-codex-on-its-declared-block-or-on-the-recommendation.md && grep -q '^status: accepted' docs/adr/0500-what-roundfix-generates-for-codex-lives-in-the-repository-and-roundfix-never-writes-the-users-codex-configuration.md && grep -q '^amended_by: .*ADR-0499' docs/adr/0401-each-authoring-phase-runs-on-the-model-its-repository-declares.md && grep -q '^amended_by: .*ADR-0499' docs/adr/0415-doctor-and-the-update-check-recommend-an-authoring-model-declaration-when-none-is-declared.md && grep -q '^amended_by: .*ADR-0500' docs/adr/0444-roundfix-writes-a-harness-permission-file-only-as-a-list-the-user-saw-and-confirmed.md && grep -q '^amended_by: .*ADR-0499' docs/adr/0447-in-an-adopter-a-change-to-the-files-roundfix-manages-or-to-a-context-md-needs-no-release.md && grep -q '^amended_by: .*ADR-0499' docs/adr/0464-the-authoring-model-declaration-gains-the-codex-harness-compiled-into-codex-custom-agents.md` — expected: exit 0.
- `grep -F -- '**Codex Role**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Codex Role\*\*(:| —( |$))' && grep -q 'codex/agents' docs/user-guide/commands/skills.md && grep -q 'codex/agents' docs/user-guide/release-runbook.md && grep -F -- '**Author Subagent**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Author Subagent\*\*(:| —( |$))' && grep -F -- '**Research Subagent**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Research Subagent\*\*(:| —( |$))' && grep -F -- '**Adopter Maintenance Path**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Adopter Maintenance Path\*\*(:| —( |$))'` — expected: exit 0.

## References

- `_prd.md` → User Stories 1, 2 and 5, Core Features 1, 2, 3, 6, 7, 17, 18 and 19, Success Metrics 1 and 2.
- `_techspec.md` → Build Order 3, API Contract 3, Interfaces (`skills`, `authoringDeclarations`), Data Models (the Codex Role layout, invariants 1 to 5 and 9), Coverage Map, Deviations from the PRD, Testing Approach (Generator), Integration Points.
- ADR-0401, ADR-0408, ADR-0415, ADR-0444, ADR-0447, ADR-0464, ADR-0493, ADR-0499, ADR-0500.
