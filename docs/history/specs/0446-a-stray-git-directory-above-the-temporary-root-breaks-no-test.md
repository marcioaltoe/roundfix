---
schema: roundfix/archive-record/v1
spec: 0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test
title: A stray .git directory above the temporary root breaks no test
status: archived
created: "2026-12-10"
archived: "2026-12-10"
disposition: partial
source: docs/specs/0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test
source_revision: c9b4ebbbcf54c20928c776c062a452f667ce41fd
qa_task: task_02
qa_report: qa-report-2026-12-10.md
qa_verdict: partial
unproven: []
adrs:
  - ADR-0362
  - ADR-0489
sources:
  - 2026-12-10-the-qa-report-git-root-search-breaks-on-a-stray-git-directory-above-it.md
regeneration: []
promoted: []
pull_request: "1063"
type: fix
---

# A stray .git directory above the temporary root breaks no test

The delivered checks accept reports outside Git beneath a stray empty .git directory while regression evidence preserves refusal for broken linked worktrees and corrupt HEAD metadata. The absent Pull Request remains the sole QA limitation.
