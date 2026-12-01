---
status: proposed
granted: null
action: run the strict Spec check in deliver start, add three Task-authoring detectors to spec check with their stage-table rows and corpus-golden entries, and state the rules in the write-tasks skill, the glossary and two new ADRs
consuming: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
paths:
  - internal/speccheck/coherence.go
  - internal/docscontract/testdata/corpus-golden.json
  - internal/spec/archive_layout_characterization_test.go
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0422

Proposed. The maintainer's decision of 2026-12-01 (ai-memory message `01a2338e-397d-7a82-ab04-2f7683f7d969`) opens and plans this Spec and sends the plan through the Praetor before the queue. It does not yet grant the delivery operations or the three Governed Paths above, which a further decision approves. The Run starts only after Legatus Spec 0001 merges. No release: a release needs its own decision.
