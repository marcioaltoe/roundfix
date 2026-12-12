---
task: task_06
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: docs
complexity: high
---

# Task 06: The skills state the Codex route and show the model recommendations

## Overview

The four authoring skills and the Roundfix skill's phase and setup references tell a Codex session how to hand an Authoring Phase to its Codex Role, what brief to pass, what to do with the questions it returns and how to switch to the `_fallback` role; they also explain Claude reading fallbacks and in-session reading under Codex. The `--update` Skill Mode, the Baseline reference and the Baseline skill show the model recommendations block, and the release reference names the Codex Roles among the Adopter Maintenance Paths. The Task is verifiable through the skill text tests, the mirrors and the owned-skill version record.

## Requirements

1. MUST add to the `Declared model` section of `write-idea`, `write-prd`, `write-techspec` and `write-tasks`, as Spec 0450 leaves it, and to the Roundfix skill's phase reference, the Codex route the TechSpec's System Architecture states: a Codex session runs `roundfix phase model <phase> --spec <slug> --harness codex`, starts the role the line names through Codex's own agent tool by the role's name with no model and no effort, passes the brief a Claude Code session passes, asks the user the questions the role returns, and on an error that names a usage limit runs `roundfix phase fallback` with `--harness codex` and starts the role that line names. A session that lists no such role says so once, names `roundfix doctor`, and authors in the session. The text names no model.
2. MUST state wherever those skills and references delegate a sweep or a reading that Claude uses the phase commands with `--spec` for the research and reader fallbacks. The Codex session sweeps and reads files itself. Never direct it to start a reading role, ask for its fallback or rely on a role file for isolation.
3. MUST change in the setup reference only the two sentences this Spec makes false, the advice to add a block and the refusal of a research fallback, and state there that skill installation writes both sets in every repository and that Doctor's `codex-roles` line reports Codex Folder Trust.
4. MUST add to the `--update` Skill Mode, the Baseline reference and the `setup-context-driven` skill that the update shows the model recommendations block once, asks once which profile adopt command to run, and for an authoring difference shows the block and leaves `.roundfixrc.yml` to the person; the skills never write Project Config. ADR-0416: "The `--update` Skill Mode offers the commands, never runs them unasked."
5. MUST add to the Roundfix skill's release reference that a generated `.codex/agents/roundfix_*.toml` is an Adopter Maintenance Path, beside the generated `.claude/agents/roundfix-*.md` it names today.
6. MUST keep every other sentence of the changed skills byte for byte: the new text is added sentences. The Roundfix skill's entry file changes only by its version and at most a few words, and stays within the byte budget its layout test holds.
7. MUST regenerate the mirrors under `skills/` with `make skills-sync`, record each changed skill's version with the `-record-skill-versions` step, and re-record `docs/references/behavior-surfaces.json` with the `-record-skill-coverage` step.

## Subtasks

- [ ] The Codex route in the four authoring skills and the phase reference.
- [ ] The reading-role fallbacks wherever a sweep or a reading is delegated.
- [ ] The setup reference's two sentences and the two sets.
- [ ] The block in the `--update` Skill Mode, the Baseline reference and the Baseline skill.
- [ ] The Codex Roles in the release reference.
- [ ] Mirrors, skill versions, the Behavior Surface Record and the skill text tests.

## Acceptance Criteria

- [ ] `TestTheAuthoringSkillsStateTheCodexRoute`: each of the four authoring skills names `--harness codex`, the `_fallback` role and the session that lists no role, and names no Codex model.
- [ ] `TestThePhaseReferenceStatesTheCodexRoute`: the phase reference names `--harness codex` for authoring, reserves reading fallbacks for Claude, directs Codex to read in session without promising isolation, and the setup reference no longer advises adding a block or refuses a research fallback.
- [ ] `TestTheUpdateModeShowsTheModelRecommendations`: the `--update` Skill Mode, the Baseline reference and the Baseline skill name the model recommendations block and never tell the agent to write `.roundfixrc.yml`.
- [ ] Every mirror under `skills/` equals its source, the owned-skill version record is current, and the Roundfix skill's entry file is within its byte budget.

## Context

- instruction: `skills/roundfix_layout_test.go`
- interface: `skills/authoring_delegation_test.go`
- interface: `skills/phase_reference_test.go`
- interface: `skills/roundfix_modes_test.go`
- interface: `.agents/skills/write-idea/SKILL.md`
- interface: `skills/write-idea/SKILL.md`
- interface: `.agents/skills/write-prd/SKILL.md`
- interface: `skills/write-prd/SKILL.md`
- interface: `.agents/skills/write-techspec/SKILL.md`
- interface: `skills/write-techspec/SKILL.md`
- interface: `.agents/skills/write-tasks/SKILL.md`
- interface: `skills/write-tasks/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/modes.md`
- interface: `skills/roundfix/references/modes.md`
- interface: `.agents/skills/roundfix/references/setup.md`
- interface: `skills/roundfix/references/setup.md`
- interface: `.agents/skills/roundfix/references/phase.md`
- interface: `skills/roundfix/references/phase.md`
- interface: `.agents/skills/roundfix/references/baseline.md`
- interface: `skills/roundfix/references/baseline.md`
- interface: `.agents/skills/roundfix/references/release.md`
- interface: `skills/roundfix/references/release.md`
- interface: `.agents/skills/setup-context-driven/SKILL.md`
- interface: `skills/setup-context-driven/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`

The Governed Paths among these are the seventeen of `_authorization.md`: the sixteen of the Tooling authority row and the release reference. The Task changes only those Governed Paths.

## Consumers

- The text of the six owned skills, their mirrors and the owned-skill version record — consumers: `./skills`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; nice go test -count=1 -v -run '^(TestTheAuthoringSkillsStateTheCodexRoute|TestThePhaseReferenceStatesTheCodexRoute|TestTheUpdateModeShowsTheModelRecommendations)$' ./skills > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestTheAuthoringSkillsStateTheCodexRoute TestThePhaseReferenceStatesTheCodexRoute TestTheUpdateModeShowsTheModelRecommendations; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done; nice go test -count=1 -tags docscontract ./skills ./internal/docscontract` — expected: exit 0.
- `tr -s '[:space:]' ' ' < skills/write-prd/SKILL.md | grep -qF -- "--harness codex" || { printf 'missing phrase in %s: %s\n' skills/write-prd/SKILL.md "--harness codex" >&2; exit 1; }; tr -s '[:space:]' ' ' < skills/roundfix/references/phase.md | grep -qF -- "--harness codex" || { printf 'missing phrase in %s: %s\n' skills/roundfix/references/phase.md "--harness codex" >&2; exit 1; }; grep -q 'codex/agents/roundfix_' skills/roundfix/references/release.md && make skills-sync-check` — expected: exit 0.

## References

- `_prd.md` → User Stories 3 and 6, Core Features 11 and 16.
- `_techspec.md` → Build Order 6, System Architecture (the Codex route of the skill text), Coverage Map (Skill text), Testing Approach (Skill text), Risks & Considerations (the entry file's byte budget).
- ADR-0371, ADR-0402, ADR-0416, ADR-0431, ADR-0460, ADR-0494.
