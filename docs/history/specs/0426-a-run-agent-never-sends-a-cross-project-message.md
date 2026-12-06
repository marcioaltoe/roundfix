---
schema: roundfix/archive-record/v1
spec: 0426-a-run-agent-never-sends-a-cross-project-message
title: A Run Agent never sends a cross-project message
status: archived
created: "2026-12-05"
archived: "2026-12-05"
disposition: partial
source: docs/specs/0426-a-run-agent-never-sends-a-cross-project-message
source_revision: 7f8d16f6faf5532cb9ee7185d8b924e247ecd9b1
qa_task: task_04
qa_report: qa-report-2026-12-05.md
qa_verdict: partial
unproven: []
adrs: []
sources: []
regeneration: []
promoted: []
pull_request: "989"
type: fix
---

# A Run Agent never sends a cross-project message

The Agent of a Run has sent a cross-project message through ai-memory from inside its Task at least five times in ten days. Most of these were decision requests to the coordinating session, from Roundfix, Quaestor and quaestor-legacy Runs, on Claude and on Codex. The answer always reached the Supervisor's inbox and never the Run, which kept going without it. The coordinator relayed it, and the Supervisor reconciled it at a Run boundary. Nothing an Agent of a Run reads forbids the message, and the Baseline's message clause obliges one for every defect the session observes, with no exception for a Daemon-assigned turn.
