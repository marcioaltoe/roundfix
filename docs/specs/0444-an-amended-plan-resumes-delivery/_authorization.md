---
status: proposed
action: carry the Tasks settled before the first refused one on a Delivery Retry, add the Fresh Retry, accept a Plan Amendment on the Item Branch with a Delivery Revalidation before the Run, bring the plan of the default branch onto the Item Branch with a Plan Sync, leave a retry that follows progress out of the retry count, add roundfix deliver limits, and write the Roundfix skill text and the two Baseline-owned guides that describe them
consuming: 0444-an-amended-plan-resumes-delivery
paths:
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/deliver.md
  - docs/agents/spec-routing.md
  - docs/agents/autonomous-work.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0444

Proposed, not granted. This record authorizes nothing until the Supervisor records the maintainer's grant: `status: approved`, the `granted` date and the decision quoted verbatim below this line. The PRD returns the grant as its Reserved Question.

The paths above are the PRD's reading of the Governed Paths the Spec touches: the Roundfix skill's `deliver` reference, which states the queue commands, the `SKILL.md` pair whose version rises with it, and the routing guide and the autonomous-work guide, which state the route of a Plan Amendment and are written from the Baseline. The TechSpec measures them with `speccheck.GovernedPath` over every file the Tasks declare, and this list follows that measure before the grant. Ordinary paths that are not Governed Paths, such as Go sources and tests, the user guide, the skill mirror of the reference, the Skill Coverage Map, the Baseline modules and fixtures the two guides are generated from, `CONTEXT.md` and the decision records, are not bounded here. The TechSpec names the Baseline command that writes the two guides and adds it below as a sanctioned regeneration before the grant.

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces.

```yaml
command: make skills-sync
outputs:
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/deliver.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/testdata/owned-skill-versions.json
```

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
```

## Limits

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, release, tag, `CHANGELOG.md` or version file changes. No Governed Path beyond the list above, and no Baseline change beyond the rule of a Plan Amendment in the two guides. The Spec requires Spec 0438 and Spec 0441 and enters the queue where the maintainer's decision `01a25bbc-3498` places it.
