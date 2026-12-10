---
task: task_04
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
status: completed
type: docs
complexity: low
---

# Task 04: Document the two Doctor checks in the skill and the glossary

## Overview

Describes the `authoring-models` differences and the `claude-auto-compact`
line in the Roundfix skill's setup reference, as the Doctor guide states them
after Tasks 02 and 03, and writes the glossary entries the PRD declares.

## Requirements

The amendments of 2026-12-08 that the plan of Spec 0434 recorded (its Codex-harness decision record, numbered after this Spec's ADRs) amended ADR-0401 (the harness `codex` in the Authoring Model Declaration) and ADR-0430 (a fallback for `research`, `haiku` at `medium`, and for the reader entry, `sonnet` at `low`). Spec 0434 delivers those amendments and depends on Spec 0431. Spec 0431 delivers the state before them: Claude Code only, and the reader entry without a fallback. The difference between this Task and the current text of ADR-0401 and ADR-0430 is not a conflict, because it is the decided delivery order; do not stop for it.

1. MUST describe, in the Roundfix skill's setup reference, the
   `authoring-models` difference items and the `claude-auto-compact` line with
   their next actions as API Contracts 2 and 3 state them, and that neither
   check fails Doctor or writes a file.
2. MUST keep both copies of the setup reference identical,
   sync the skill copy with `make skills-sync` and record the skill version
   with
   `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`.
3. MUST write, through domain-modeling, the glossary entry
   **Recommended Auto-Compact Window** and the changes to
   **Recommended Authoring Declaration**, which then cites ADR-0462, and
   **Doctor Command**, which then names the `claude-auto-compact` line, that
   the PRD's Glossary declares.
4. MUST re-record the Behavior Surface record with the
   `-record-skill-coverage` step of `TestTheSkillCoverageMapIsCurrent`, and
   record the Coverage Review of the `command doctor` surface in the Skill
   Coverage Map when the record asks for it.

## Subtasks

- [ ] Skill setup reference, its copy and version record.
- [ ] Glossary entries.
- [ ] Behavior Surface record.

## Acceptance Criteria

- [ ] Both copies of the skill setup reference name `claude-auto-compact` and the difference items.
- [ ] The glossary defines the Recommended Auto-Compact Window and the two changed terms.
- [ ] The skill version and skill coverage tests pass.

## Context

- instruction: `docs/user-guide/commands/doctor.md`
- interface: `.agents/skills/roundfix/references/setup.md`
- interface: `skills/roundfix/references/setup.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `CONTEXT.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`

## Consumers

- The Roundfix skill version record and the Behavior Surface record — consumers: `./skills`, `./internal/docscontract`

## Verification

- `grep -F -- '**Recommended Auto-Compact Window**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Recommended Auto-Compact Window\*\*(:| —( |$))'` — expected: exit 0.
- `grep -q 'ADR-0462' CONTEXT.md && grep -F -- '**Recommended Authoring Declaration**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Recommended Authoring Declaration\*\*(:| —( |$))'` — expected: exit 0.
- `grep -q 'claude-auto-compact' CONTEXT.md && grep -F -- '**Doctor Command**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Doctor Command\*\*(:| —( |$))'` — expected: exit 0.
- `grep -q 'claude-auto-compact' .agents/skills/roundfix/references/setup.md && cmp -s .agents/skills/roundfix/references/setup.md skills/roundfix/references/setup.md && out="$(go test -count=1 -v -run '^TestEveryOwnedSkillVersionIsRecorded$' ./skills 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded "` — expected: exit 0.
- `grep -q 'claude-auto-compact' CONTEXT.md && out="$(go test -count=1 -tags docscontract -v -run '^TestTheSkillCoverageMapIsCurrent$' ./internal/docscontract 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestTheSkillCoverageMapIsCurrent "` — expected: exit 0.

## References

- `_prd.md` → Core Feature 10, Glossary, User Stories 3-4.
- `_techspec.md` → Build Order 4, API Contracts 2 and 3.
- ADR-0462.

## Result

Skills loaded: implement-task, domain-modeling, tech-writer, evidence-gate

- Both setup reference copies describe declaration differences and the auto-compact check and their actions; `make skills-sync` and `cmp` confirmed identical copies.
- The glossary defines Recommended Auto-Compact Window and updates Recommended Authoring Declaration and Doctor Command, citing ADR-0462.
- Recorded the skill version and refreshed the behavior surface fingerprints and Doctor coverage review. The record commands passed; `go test ./skills` passed. `go test -tags docscontract ./internal/docscontract` was started for the whole package and remained running at handoff; the Daemon owns declared Verification.

Verification feedback repair: Added the required final `_Avoid_` list to the Recommended Auto-Compact Window glossary definition. After the edit, `go test -tags docscontract ./internal/docscontract` passed (119.984s).

## Carry-forward provenance

- Source Run: `run_20261210T004235Z_881daf0dd71840ee`
- Source commit: `b63b9e439fdc650cd3d7ceb70cdd4c44e82f4ae8`
