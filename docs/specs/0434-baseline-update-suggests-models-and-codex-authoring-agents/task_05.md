---
task: task_05
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: docs
complexity: medium
---

# Task 05: The skills state the Codex route and show the model recommendations

## Overview

The four authoring skills and the Roundfix skill's phase and setup references state how a Codex session starts a phase's Author Subagent and switches to its fallback, and how a sweep or a reading restarts on its declared fallback. The `--update` Skill Mode, the Baseline reference and the Baseline skill show the model recommendations block. Every sentence these skills hold today keeps its bytes.

## Requirements

1. MUST add to the `Declared model` section of `write-idea`, `write-prd`, `write-techspec` and `write-tasks`, and to the Roundfix skill's phase and setup references, the Codex route: in a Codex session run `roundfix phase model <phase> --spec <slug> --harness codex` and start the agent it names with no model and no effort; on a usage limit run `roundfix phase fallback` with `--harness codex` and start the fallback agent it names. They name the same subagents and no model.
2. MUST add to the research delegation of those skills, and to the reader delegation where it exists, that the research and reader roles ask for their fallback through the phase commands with `--spec`; outside a Spec, and in a Codex session that lists no generated reading agent, the session sweeps and reads the files itself.
3. MUST add to the `--update` Skill Mode, the Roundfix skill's Baseline reference and the `setup-context-driven` skill that the update shows the model recommendations block once, asks once which profile adopt command to run, and for an authoring difference shows the block and leaves `.roundfixrc.yml` to the person; never write Project Config. ADR-0416: "The `--update` Skill Mode offers the commands, never runs them unasked."
4. MUST keep invariant 7: every sentence the changed skills hold today keeps its bytes; the new text is added sentences.
5. MUST regenerate the mirrors with `make skills-sync`, record each changed skill's version with the `-record-skill-versions` step, and record the Behavior Surface record with the `-record-skill-coverage` step.

## Subtasks

- [ ] The Codex route in the four authoring skills.
- [ ] The Codex route and the reading-role fallbacks in the phase and setup references.
- [ ] The block in the `--update` Skill Mode, the Baseline reference and the Baseline skill.
- [ ] Mirrors, skill versions and the coverage record.
- [ ] Skill text tests beside the delegation and modes tests.

## Acceptance Criteria

- [ ] Each of the four authoring skills names `--harness codex` and the fallback agent route, and names no Codex model.
- [ ] The `--update` Skill Mode, the Baseline reference and the Baseline skill name the model recommendations block and never tell the agent to write `.roundfixrc.yml`.
- [ ] Every mirror under `skills/` equals its source, and the owned-skill version record is current.
- [ ] No sentence of the changed skills is removed or edited, apart from version lines.

## Context

- instruction: `skills/authoring_delegation_test.go`
- instruction: `skills/roundfix_modes_test.go`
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
- interface: `.agents/skills/setup-context-driven/SKILL.md`
- interface: `skills/setup-context-driven/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- creates: `skills/codex_authoring_route_test.go`

## Consumers

- Skill text of the six skills and their mirrors — consumers: `./skills`

## Verification

- `out="$(go test -count=1 -v -run '^(TestTheAuthoringSkillsStateTheCodexRoute|TestTheRoundfixReferencesStateTheCodexRoute|TestTheUpdateFlowShowsTheModelRecommendations)$' ./skills 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestTheAuthoringSkillsStateTheCodexRoute TestTheRoundfixReferencesStateTheCodexRoute TestTheUpdateFlowShowsTheModelRecommendations; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `tr -s '[:space:]' ' ' < skills/write-prd/SKILL.md | grep -qF -- "--harness codex" || { printf 'missing phrase in %s: %s\n' skills/write-prd/SKILL.md "--harness codex" >&2; exit 1; }; tr -s '[:space:]' ' ' < skills/roundfix/references/phase.md | grep -qF -- "--harness codex" || { printf 'missing phrase in %s: %s\n' skills/roundfix/references/phase.md "--harness codex" >&2; exit 1; }; cmp -s .agents/skills/write-idea/SKILL.md skills/write-idea/SKILL.md && cmp -s .agents/skills/write-prd/SKILL.md skills/write-prd/SKILL.md && cmp -s .agents/skills/write-techspec/SKILL.md skills/write-techspec/SKILL.md && cmp -s .agents/skills/write-tasks/SKILL.md skills/write-tasks/SKILL.md && cmp -s .agents/skills/setup-context-driven/SKILL.md skills/setup-context-driven/SKILL.md && cmp -s .agents/skills/roundfix/references/phase.md skills/roundfix/references/phase.md && go test -count=1 ./skills` — expected: exit 0.
- `grep -q 'modelRecommendations' .agents/skills/roundfix/references/baseline.md && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Story 4, Core Features 4 and 11.
- `_techspec.md` → Build Order 4, Data Models (invariant 7), Coverage Map (Skill text).
- ADR-0371, ADR-0416, ADR-0431, ADR-0464.
