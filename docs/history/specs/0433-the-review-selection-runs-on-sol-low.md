---
schema: roundfix/archive-record/v1
spec: 0433-the-review-selection-runs-on-sol-low
title: The review selection runs on Sol at low effort
status: archived
created: "2026-12-07"
archived: "2026-12-10"
disposition: qa-override
source: docs/specs/0433-the-review-selection-runs-on-sol-low
source_revision: c1a10abd815e099c28b870acb0e7bb23626de364
qa_task: task_02
qa_report: ""
qa_verdict: ""
unproven: []
qa_override: true
qa_override_approval: Praetor 10/12 04:19 BRT (ai-memory 01a25ece) + DECISÃO DE MARCIO 01a25813
qa_override_reason: 'QA report 2026-12-10 of run_20261210T063738Z_e7878b065b19f55b: the verdict was fail by F1, an environment finding: profiles validate --category review timed out preparing the Codex adapter inside the QA sandbox, without network or authentication. Supplied proof of R4 on the droplet (/home/dev/qa-0433-r4-supplied.txt, copied into this record): the Run binary exits 0 with codex / gpt-6.2-sol / low passed (review preferred) and codex / gpt-6.1-sol / high passed (review fallback). R3 (read-only Go cache in the QA sandbox) and R9 (no Pull Request before delivery) are blocked by environment. R1, R2 and R5 to R8 passed, the Daemon make verify-changed included.'
qa_override_qa_outcome: missing
qa_override_qa_task_status: pending
qa_override_revision: c1a10abd815e099c28b870acb0e7bb23626de364
adrs:
  - ADR-0463
  - ADR-0461
sources: []
regeneration:
  - command: make skills-sync
    outputs:
      - skills/roundfix/references/profiles.md
  - command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
    outputs:
      - .agents/skills/roundfix/SKILL.md
      - skills/roundfix/SKILL.md
      - skills/testdata/owned-skill-versions.json
  - command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
    outputs:
      - docs/references/behavior-surfaces.json
promoted: []
type: feat
---

# The review selection runs on Sol at low effort

The 2026-12-09 snapshot moves review to codex / gpt-6.2-sol / low, with codex / gpt-6.1-sol / high as its fallback, and leaves every other category unchanged.

## Supplied QA evidence

Row R4, `./bin/roundfix profiles validate --category review` with the Run binary of run_20261210T063738Z_e7878b065b19f55b, run by the Supervisor on the droplet on 2026-12-10 outside the QA sandbox (exit 0):

```text
Profiles validate passed.
1. codex / gpt-6.2-sol / low — passed
   - review preferred source=project
2. codex / gpt-6.1-sol / high — passed
   - review fallback[1] source=project
```
