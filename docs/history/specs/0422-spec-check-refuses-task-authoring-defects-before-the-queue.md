---
schema: roundfix/archive-record/v1
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
title: '`spec check` refuses Task authoring defects before the queue'
status: archived
created: "2026-12-01"
archived: "2026-12-01"
disposition: partial
source: docs/specs/0422-spec-check-refuses-task-authoring-defects-before-the-queue
source_revision: 78f1412928969e427940de997c32ead0258bfd8c
qa_task: task_05
qa_report: qa-report-2026-12-01.md
qa_verdict: partial
unproven: []
adrs:
  - ADR-0093
  - ADR-0200
sources: []
regeneration: []
promoted:
  - docs/references/2026-11-20-spec-check-called-honest-a-verification-the-daemon-refused-as-vacuous.md
relinked:
  - docs/backlog/2026-11-24-the-verification-extractor-reads-code-spans-in-an-expected-sub-bullet-as-a-command.md
pull_request: "975"
type: fix
---

# `spec check` refuses Task authoring defects before the queue

Reported by legatus on 2026-12-01: the Delivery Queue of its Spec 0001 stopped four times in one day on defects in the task files, none of them in code. `roundfix spec check` passed all four before the queue, and `roundfix deliver start` runs no `spec check` at all. The four defects were: a QA Task that did not name a Surface Transcript the TechSpec declared, which parked the item at settlement with `SC-TRANSCRIPT-UNGATED`, with `SC-COVERAGE-UNTASKED` waiting behind it; a `go test -run` Verification on a package an earlier Task creates, which exits zero when no test matches and so was refused as vacuous by the Daemon's pre-work probe, while the authoring probe, on a tree without the package, called it honest; a Requirement that allowed changing "only" two named files, while the same Task's Context and Requirements asked it to create others, so the Agent stopped in its preflight without writing code; a memory ceiling proved by `go test` in one Task and broken by `make verify` in the next, because one measured the test binary with the race detector and the other did not, and the Task never said which build it measured.
