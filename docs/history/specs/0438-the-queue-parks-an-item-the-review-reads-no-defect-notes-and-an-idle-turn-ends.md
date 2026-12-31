---
schema: roundfix/archive-record/v1
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
title: Review Notes keep no-defect entries from parking a review
status: archived
created: "2026-12-09"
archived: "2026-12-31"
disposition: partial
source: docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
source_revision: edf67ab24d94531fb99aba8efef2fabc93b9e81d
qa_task: task_05
qa_report: qa-report-2026-12-31.md
qa_verdict: partial
unproven: []
adrs:
  - ADR-0471
  - ADR-0472
  - ADR-0473
sources:
  - 2026-12-08-the-pre-pr-review-counts-a-no-defect-note-as-a-finding.md
regeneration:
  - command: make skills-sync
    outputs:
      - skills/roundfix/SKILL.md
      - skills/roundfix/references/deliver.md
      - skills/roundfix/references/review.md
  - command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
    outputs:
      - .agents/skills/roundfix/SKILL.md
      - skills/roundfix/SKILL.md
      - skills/testdata/owned-skill-versions.json
  - command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
    outputs:
      - docs/references/behavior-surfaces.json
promoted: []
pull_request: "1121"
type: fix
---

# Review Notes keep no-defect entries from parking a review

A pre-PR review parked Spec 0429 on an entry that stated no defect, and a later review of Spec 0437 blocked when a leading `No findings.` verdict was followed by a note. Review Notes preserve that context without counting it as a defect, while real findings remain actionable and a located finding behind a leading no-findings verdict still blocks. This revision covers the Review Notes work implemented in `task_01` and its eventual terminal QA.
