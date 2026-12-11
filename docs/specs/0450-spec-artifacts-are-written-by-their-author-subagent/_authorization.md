---
status: proposed
action: write the Authoring Write Guard's entry into this repository's Claude Code settings file, write the rule that a session with Author Subagents writes no Authoring Artifact into the owned authoring skills, the implement-task skill and the Roundfix skill, into the Baseline's root block for the Spec workflow and its autonomous-work module, into the files derived from them and into this repository's guides
consuming: 0450-spec-artifacts-are-written-by-their-author-subagent
paths:
  - .claude/settings.json
  - .agents/skills/write-idea/SKILL.md
  - .agents/skills/write-prd/SKILL.md
  - .agents/skills/write-techspec/SKILL.md
  - .agents/skills/write-tasks/SKILL.md
  - .agents/skills/implement-task/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/modes.md
  - .agents/skills/roundfix/references/phase.md
  - .agents/skills/roundfix/references/settle.md
  - .agents/skills/roundfix/references/deliver.md
  - .agents/skills/roundfix/references/spec-delivery.md
  - skills/write-idea/SKILL.md
  - skills/write-prd/SKILL.md
  - skills/write-techspec/SKILL.md
  - skills/write-tasks/SKILL.md
  - skills/implement-task/SKILL.md
  - skills/roundfix/SKILL.md
  - internal/baseline/assets/templates/root/spec-workflow.md
  - internal/baseline/assets/modules/autonomous-work.json
  - docs/agents/spec-routing.md
  - docs/agents/autonomous-work.md
  - docs/agents/specific-repository.md
  - docs/agents/setup-context.json
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0450

This record is proposed. It grants nothing: no Governed Path changes and no delivery operation starts under it.

No decision of the maintainer names these paths or these operations yet. The decision of 2026-12-11 in ai-memory message `01a264d7`, "Spec nova que impõe", decides that the rule is enforced; it names no Governed Path and no operation, so it is not a grant. The Praetor's closing in message `01a2656d` is not the maintainer's answer.

The `paths` list is the list of the PRD stage, taken from the research of that phase. It is not measured. The TechSpec measures the final list as `docs/agents/specific-repository.md` requires, over every file its Build Order names and every file the regeneration commands rewrite, and replaces this list before the supervising session asks the maintainer. Known to be missing from it: the Baseline files derived from the root block and from the guides that change, such as formatter goldens and profile digests, and the Baseline source of the Spec routing guide.

## Sanctioned regeneration

Proposed with the rest. The commands that record a Baseline module version and rebuild the Baseline digests join this section when the TechSpec has measured their outputs.

```yaml
command: make skills-sync
outputs:
  - skills/write-idea/SKILL.md
  - skills/write-prd/SKILL.md
  - skills/write-techspec/SKILL.md
  - skills/write-tasks/SKILL.md
  - skills/implement-task/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/modes.md
  - skills/roundfix/references/phase.md
  - skills/roundfix/references/settle.md
  - skills/roundfix/references/deliver.md
  - skills/roundfix/references/spec-delivery.md
```

## Limits

- No release. The release ships once, after Spec 0448, this Spec and Spec 0451 are merged, and it is asked for separately.
- No Harness Permission File other than this repository's shared Claude Code settings file, and in that file only the entry of ADR-0493.
- No change to Project Config, to the declared models, efforts or fallbacks, or to a third-party skill.
