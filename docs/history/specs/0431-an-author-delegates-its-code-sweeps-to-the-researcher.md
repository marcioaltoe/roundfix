---
schema: roundfix/archive-record/v1
spec: 0431-an-author-delegates-its-code-sweeps-to-the-researcher
title: An Author Subagent delegates its sweeps to the Research Subagent
status: archived
created: "2026-12-07"
archived: "2026-12-09"
disposition: qa-override
source: docs/specs/0431-an-author-delegates-its-code-sweeps-to-the-researcher
source_revision: fa53f9ce75c4aee351bd6dcd3c478771eff366c8
qa_task: task_05
qa_report: ""
qa_verdict: ""
unproven: []
qa_override: true
qa_override_approval: ai-memory 01a258af-3dff-7492-bc9f-f1e4d8b17eda (DECISÃO DE MARCIO 2026-12-08 23:43 BRT, answering request 01a258ab-d82e-7d62-a54c-a9ac70e6c003; rule 01a25813)
qa_override_reason: 'QA partial (run_20261209T013524Z_7e47992b7aef021e, report f9fd3779): rows 1-5 and 9 pass; row 6 declared Unreachable Acceptance (post-release measurement). Row 7 skipped, supplied by the Supervisor: every Task commit changes only the thirteen authorized paths, the sanctioned regeneration outputs and ungoverned paths; .roundfixrc.yml changes only skills.authoring; the Daemon granted task_02 and task_04. Row 8 environment, supplied: task_01/task_02 codex gpt-6.1-sol high, task_03/task_04 codex gpt-6.1-terra high, qa codex gpt-6.1-sol high (roundfix runs show). Row 10 environment: the Pull Request opens on deliver retry.'
qa_override_qa_outcome: missing
qa_override_qa_task_status: pending
qa_override_revision: fa53f9ce75c4aee351bd6dcd3c478771eff366c8
adrs: []
sources: []
regeneration:
  - command: make skills-sync
    outputs:
      - skills/roundfix/references/modes.md
      - skills/roundfix/references/setup.md
      - skills/write-idea/SKILL.md
      - skills/write-prd/SKILL.md
      - skills/write-tasks/SKILL.md
      - skills/write-techspec/SKILL.md
  - command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
    outputs:
      - .agents/skills/roundfix/SKILL.md
      - .agents/skills/write-idea/SKILL.md
      - .agents/skills/write-prd/SKILL.md
      - .agents/skills/write-tasks/SKILL.md
      - .agents/skills/write-techspec/SKILL.md
      - skills/roundfix/SKILL.md
      - skills/testdata/owned-skill-versions.json
      - skills/write-idea/SKILL.md
      - skills/write-prd/SKILL.md
      - skills/write-tasks/SKILL.md
      - skills/write-techspec/SKILL.md
  - command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
    outputs:
      - docs/references/behavior-surfaces.json
  - command: go run -buildvcs=false ./cmd/roundfix skills install --target project
    outputs:
      - .claude/agents/roundfix-idea-author.md
      - .claude/agents/roundfix-prd-author.md
      - .claude/agents/roundfix-reader.md
      - .claude/agents/roundfix-researcher.md
      - .claude/agents/roundfix-tasks-author.md
      - .claude/agents/roundfix-techspec-author.md
promoted: []
pull_request: "1022"
type: feat
---

# An Author Subagent delegates its sweeps to the Research Subagent

An Author Subagent today explores the code alone with shell commands, and every call rereads its whole context on the author's model. Measured on three adopting projects, one TechSpec authoring made 116 model calls with 224 own shell calls and 10 delegations, on a context of up to 367k tokens; a PRD authoring was continued four times (`references/sources.md` section 2). The cost comes from that exploration, not from the model choice. After this Spec, delegation is the author's default, the author works inside a stated budget of own reading calls, a session continues it at most once, a cheaper subagent reads logs and diffs, and the Recommended Authoring Declaration carries the models the maintainer decided on 2026-12-07.
