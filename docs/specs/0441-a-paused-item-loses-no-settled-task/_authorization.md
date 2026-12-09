---
status: proposed
action: keep the settled Tasks of a Delivery Queue item when roundfix deliver stop, a kill or a dead Queue Owner interrupts its Run, carry them onto the Item Branch at a stop, at a hold, at a Delivery Retry and before a Run, hold a running item at a Task boundary with roundfix deliver park, park a queue item whose Run ends Stopped as held, name the Task a stopped or held item resumes at, and write the Roundfix skill text that describes them
consuming: 0441-a-paused-item-loses-no-settled-task
paths:
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/deliver.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0441

Proposed, not granted. This record authorizes nothing until the Supervisor records the maintainer's grant: `status: approved`, the `granted` date and the decision quoted verbatim below this line. The PRD returns the grant as Reserved Question 3.

The paths above are the PRD's reading of the Governed Paths the Spec touches: the Roundfix skill's `deliver` reference, which states the queue commands, and the `SKILL.md` pair whose version rises with it. The TechSpec measured them on 2026-12-09 with `speccheck.GovernedPath`, in a `go test -overlay` probe over every path its Build Order names, and found these three and no other. Ordinary paths that are not Governed Paths, such as Go sources and tests, the user guide, the skill mirror of the reference, `CONTEXT.md` and the decision records, are not bounded here.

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

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, Baseline asset, release, tag, `CHANGELOG.md` or version file changes. No Governed Path beyond the list above. The Spec requires Spec 0438 and enters the queue where the maintainer's decision `01a25bbc-3498` places it.
