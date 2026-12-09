---
status: proposed
action: add the Hand-Back Check as a Baseline decision and write it into the implement-task skill, the Baseline clauses and this repository's own declaration, write the Result Gap rule into the implement-task skill, and write the Roundfix skill text that describes the Hand-Back Check, the Result Gap and the Integrated Repository Verification before the QA gate
consuming: 0440-runs-close-clean-on-the-first-attempt
paths:
  - .agents/skills/implement-task/SKILL.md
  - skills/implement-task/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/implement.md
  - .agents/skills/roundfix/references/deliver.md
  - .agents/skills/roundfix/references/baseline.md
  - internal/baseline/assets/modules/core.json
  - internal/baseline/assets/modules/spec-workflow.json
  - docs/agents/agent-instructions.md
  - docs/agents/spec-routing.md
  - docs/agents/setup-context.json
  - skills/baseline_skill_contract_test.go
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0440

Proposed, not granted. This record authorizes nothing until the Supervisor records the maintainer's grant: `status: approved`, the `granted` date and the decision quoted verbatim below this line. The PRD returns the grant as Reserved Question 1.

The paths above are the PRD's reading of the Governed Paths the Spec touches:

- the `implement-task` skill pair, which tells a Daemon-assigned Agent what to run before handing back and how to write a Result Gap;
- the Roundfix skill references that state the `implement`, `deliver` and `baseline` commands, and the `SKILL.md` pair whose version rises with them;
- the Baseline modules that hold the Verification tier clauses and the list of Verification decisions, and the three files of this repository that the Baseline writes from them: the two guides that carry the clauses and the record of this repository's Baseline decisions, where its own Hand-Back Check is declared;
- the contract test that pins the `implement-task` text.

The TechSpec measures the list with `speccheck.GovernedPath` over every file the Tasks declare, and this list follows that measure before the grant. It may add the fixtures and digests the Baseline modules regenerate, and the `qa-gate` skill pair if the text of its precondition changes. Ordinary paths that are not Governed Paths, such as Go sources and tests, the user guide, the skill mirrors of the references, `CONTEXT.md` and the decision records, are not bounded here.

## Sanctioned regeneration

Each command below may write only its listed outputs; the bytes are those the command produces.

```yaml
command: make skills-sync
outputs:
  - skills/implement-task/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/implement.md
  - skills/roundfix/references/deliver.md
  - skills/roundfix/references/baseline.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - .agents/skills/implement-task/SKILL.md
  - skills/implement-task/SKILL.md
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

No Makefile, CI workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, release, tag, `CHANGELOG.md` or version file changes. This repository's own Hand-Back Check is declared from commands its Makefile already has. No Governed Path beyond the list above. The Spec enters the queue where the maintainer's decision `01a25bbc-3498` places it, after Specs 0437, 0438 and the first Spec of Idea 0439.
