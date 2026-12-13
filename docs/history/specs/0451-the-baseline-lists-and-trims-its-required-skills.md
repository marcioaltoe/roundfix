---
schema: roundfix/archive-record/v1
spec: 0451-the-baseline-lists-and-trims-its-required-skills
title: The Context-Driven Baseline lists and trims its required skills
status: archived
created: "2026-12-11"
archived: "2026-12-13"
disposition: partial
source: docs/specs/0451-the-baseline-lists-and-trims-its-required-skills
source_revision: b30cffbbaaa3b81617ba361791976e2b5d1d64d1
qa_task: task_06
qa_report: qa-report-2026-12-13-06.md
qa_verdict: partial
unproven:
  - the supervising session that prepares the release compares the published asset with the released binary's output and keeps the catalog's message with the pinned commit; the adopters' update reports and any return of a skill are recorded as a Backlog Entry within 30 days of the release
adrs:
  - ADR-0495
  - ADR-0380
  - ADR-0322
sources: []
regeneration:
  - command: go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1
    outputs:
      - internal/baseline/assets/modules/backend.json
      - internal/baseline/assets/modules/frontend.json
      - internal/baseline/assets/modules/go.json
      - internal/baseline/assets/modules/python.json
      - internal/baseline/assets/modules/rust.json
      - internal/baseline/assets/modules/tui-surface.json
      - internal/baseline/assets/modules/typescript.json
      - internal/baseline/module-versions.json
  - command: make baseline-digests
    outputs:
      - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/skill-dispatch.md
      - internal/baseline/assets/profiles/standard-typescript-monorepo.json
      - internal/baseline/testdata/catalog.diagnostics.golden.json
      - internal/baseline/testdata/catalog.digest
      - internal/baseline/testdata/catalog.normalized.json
      - internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json
      - internal/baseline/testdata/plan-characterization/clean-adoption.golden.json
      - internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json
      - internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json
  - command: make skills-sync
    outputs:
      - skills/roundfix/SKILL.md
      - skills/roundfix/references/baseline.md
  - command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
    outputs:
      - .agents/skills/roundfix/SKILL.md
      - skills/roundfix/SKILL.md
      - skills/testdata/owned-skill-versions.json
  - command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
    outputs:
      - docs/references/behavior-surfaces.json
  - command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text
    outputs:
      - docs/agents/setup-context.json
      - docs/agents/skill-dispatch.md
  - command: go test ./internal/spec -run '^TestCoverageEquivalence$' -update-coverage-record -count=1
    outputs:
      - docs/references/coverage-record.json
promoted: []
pull_request: "1098"
type: feat
---

# The Context-Driven Baseline lists and trims its required skills

Qualifying declared partial: every runnable criterion passed, including three validated seeded carries. The Pull Request row is blocked because no Pull Request is open; four post-release Success Metrics remain declared-blocked with their satisfied-by actions unproven. The Archive Record can carry this partial and those unproven obligations after Daemon settlement. Current-head Correction Review remains separate. No archive, commit, push, Pull Request or cross-project mutation was performed.
