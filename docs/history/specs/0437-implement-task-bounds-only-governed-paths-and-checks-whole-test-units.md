---
schema: roundfix/archive-record/v1
spec: 0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units
title: implement-task bounds only Governed Paths and checks whole test units
status: archived
created: "2026-12-09"
archived: "2026-12-09"
disposition: partial
source: docs/specs/0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units
source_revision: 073f43f44338ec6388d034f51f6d0aad3befdd63
qa_task: task_02
qa_report: qa-report-2026-12-09.md
qa_verdict: partial
unproven: []
adrs:
  - ADR-0470
sources:
  - 2026-12-08-implement-task-reads-the-tooling-allowlist-as-the-task-scope.md
  - 2026-12-09-implement-task-refuses-the-ordinary-paths-of-a-tooling-task.md
  - 2026-12-09-a-task-agent-focused-check-misses-tests-its-name-filter-does-not-match.md
regeneration:
  - command: make skills-sync
    outputs:
      - skills/implement-task/SKILL.md
      - skills/write-tasks/SKILL.md
  - command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
    outputs:
      - skills/testdata/owned-skill-versions.json
promoted: []
pull_request: "1034"
type: fix
---

# implement-task bounds only Governed Paths and checks whole test units

The changed skills consistently bound Governed Paths only and require whole test units before handback; installation, contracts and unchanged-base evidence confirm the correction. The sole unmet row is the pre-PR Pull Request row, yielding a qualifying partial for Supervisor settlement.
