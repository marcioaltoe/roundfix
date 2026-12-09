---
status: approved
granted: 2026-12-09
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

Approved by the Praetor within the maintainer's decisions of 2026-12-09, ai-memory message `01a25bec-6fed`, answering the request `01a25be5-c70e`. Verbatim:

```text
Autorizado para a 0441, dentro das DECISÕES DE MARCIO de 09/12 (11:27: consertar o Roundfix; fila 0438→0439A→0440B→0441→0444):
- caminhos protegidos: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/deliver.md`;
- regenerações: `make skills-sync`, o teste com `-record-skill-versions` e o teste com `-record-skill-coverage`;
- operações: implement, commit, push, pull_request e merge, sem release.
Até o merge da 0441.
```

The maintainer authorized the delivery queue, implementations and their merges on 2026-12-07 (DECISÃO DE MARCIO `01a2524d`) and Specs running one after another on the droplet on 2026-12-08 07:42 BRT (DECISÃO DE MARCIO `01a2553e`). No release is authorized here; a release goes by its own decision request.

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
