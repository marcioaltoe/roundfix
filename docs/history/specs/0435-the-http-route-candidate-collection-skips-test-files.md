---
schema: roundfix/archive-record/v1
spec: 0435-the-http-route-candidate-collection-skips-test-files
title: The HTTP route candidate collection skips test files and names what exceeds its bound
status: archived
created: "2026-12-08"
archived: "2026-12-09"
disposition: partial
source: docs/specs/0435-the-http-route-candidate-collection-skips-test-files
source_revision: da8ab8fe0990b25487933ee9e982b5c603859411
qa_task: task_03
qa_report: qa-report-2026-12-09-01.md
qa_verdict: partial
unproven: []
adrs:
  - ADR-0466
sources: []
regeneration: []
promoted: []
pull_request: "1021"
type: fix
---

# The HTTP route candidate collection skips test files and names what exceeds its bound

The built CLI excludes tests from route collection and reports bounded production sources with actionable diagnostics. Functional QA passes; Pull Request controls remain unavailable in this environment.
