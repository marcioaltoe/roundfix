---
status: approved
granted: 2026-12-06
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

Approved by the maintainer on 2026-12-06 11:58 BRT, "Sim, completa (Recomendado)" (ai-memory message `01a24bdd-3e7d-7260-b867-19bc3495ca3f`, verbatim in `references/sources.md` section 1), answering the request `01a24ba8-b0dd-7dd1-b95b-93ccca108450` and its addenda `01a24ba8-e1e3-72a0-bbeb-fb4bf08aed80` and `01a24bab-28ae-7f73-a335-aad6cdd74b62`. `skills/baseline_skill_contract_test.go` changes only to require the new code in the write-tasks skill.

## Limits

No release, tag or npm publication. The `version:` lines of the `SKILL.md` files change only through the skill version test. The queue starts through the operator's idle-wait script.
