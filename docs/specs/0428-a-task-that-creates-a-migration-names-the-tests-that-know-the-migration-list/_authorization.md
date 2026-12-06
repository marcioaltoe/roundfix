---
status: proposed
action: refuse in spec check a Task that creates a migration while a test that knows the migration list is named nowhere, and teach write-tasks to find the consumers of a migration, a command's output and a contract; record the rule in ADR-0459
consuming: 0428-a-task-that-creates-a-migration-names-the-tests-that-know-the-migration-list
paths:
  - .agents/skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/spec.md
  - .agents/skills/write-tasks/SKILL.md
  - internal/docscontract/testdata/corpus-golden.json
  - internal/spec/archive_layout_characterization_test.go
  - internal/speccheck/coherence.go
  - skills/baseline_skill_contract_test.go
  - skills/roundfix/SKILL.md
  - skills/write-tasks/SKILL.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0428

Requested from the maintainer on 2026-12-06 (ai-memory messages `01a24ba8-b0dd-7dd1-b95b-93ccca108450`, `01a24ba8-e1e3-72a0-bbeb-fb4bf08aed80` and `01a24bab-28ae-7f73-a335-aad6cdd74b62`); not yet granted.

## Limits

No release, tag or npm publication. The `version:` lines of the `SKILL.md` files change only through the skill version test. The queue starts through the operator's idle-wait script.
