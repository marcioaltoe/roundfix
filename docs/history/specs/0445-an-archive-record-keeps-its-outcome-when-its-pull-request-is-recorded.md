---
schema: roundfix/archive-record/v1
spec: 0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded
title: An Archive Record keeps its outcome when its pull request is recorded
status: archived
created: "2026-12-10"
archived: "2026-12-10"
disposition: qa-override
source: docs/specs/0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded
source_revision: 93cddce6dabd3d0dc9664682c806cb1e4e27e07a
qa_task: task_02
qa_report: ""
qa_verdict: ""
unproven: []
qa_override: true
qa_override_approval: Praetor 10/12 05:44 BRT (ai-memory 01a25f1b) + DECISÃO DE MARCIO 01a25813
qa_override_reason: 'QA verdict fail by F1, an environment finding: the empty /tmp/.git the Codex sandbox mounts (backlog #1053). R3 supplied outside the sandbox with the Run code, exit 0: docs/history/specs/0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded-qa-evidence.md. R9 is the Pull Request row.'
qa_override_qa_outcome: missing
qa_override_qa_task_status: pending
qa_override_revision: 93cddce6dabd3d0dc9664682c806cb1e4e27e07a
adrs:
  - ADR-0488
  - ADR-0398
sources:
  - 2026-12-10-the-archive-record-outcome-is-cut-to-an-ellipsis-when-the-frontmatter-is-long.md
regeneration:
  - command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
    outputs:
      - docs/references/behavior-surfaces.json
promoted: []
pull_request: "1059"
type: fix
---

# An Archive Record keeps its outcome when its pull request is recorded

An Archive Record shortens its outcome to the bytes its front matter leaves under the 2048-byte target. A QA Archive Override adds an approval and a reason to the front matter, so on 2026-12-10 the archive of Spec 0433 wrote the outcome "The Recommended Profile of 2026-12-08 keeps …", and the pre-PR review parked the item on it.
