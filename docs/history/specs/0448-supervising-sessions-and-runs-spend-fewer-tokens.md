---
schema: roundfix/archive-record/v1
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
title: Supervising sessions and Runs spend fewer tokens
status: archived
created: "2026-12-10"
archived: "2026-12-12"
disposition: qa-override
source: docs/specs/0448-supervising-sessions-and-runs-spend-fewer-tokens
source_revision: 855b798c55e57bc612b394f5a340de4e33f7712a
qa_task: task_11
qa_report: ""
qa_verdict: ""
unproven: []
qa_override: true
qa_override_approval: DECISÃO DE MARCIO 01a269d6-535b (12/12/2026 07:39 BRT); confirmada em 01a269d9 (12/12/2026 07:49 BRT)
qa_override_reason: 'QA-01: Verification Rerun and Turn Usage lack the _In code_ line in CONTEXT.md; documentation defect only; the two lines enter later by an ordinary docs PR'
qa_override_qa_outcome: missing
qa_override_qa_task_status: pending
qa_override_revision: 855b798c55e57bc612b394f5a340de4e33f7712a
adrs:
  - ADR-0198
  - ADR-0462
  - ADR-0491
  - ADR-0492
sources: []
regeneration:
  - command: make skills-sync
    outputs:
      - skills/roundfix/SKILL.md
      - skills/roundfix/references/deliver.md
      - skills/roundfix/references/events.md
      - skills/roundfix/references/implement.md
      - skills/roundfix/references/modes.md
      - skills/roundfix/references/review.md
      - skills/roundfix/references/runs.md
      - skills/roundfix/references/spec-delivery.md
  - command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
    outputs:
      - .agents/skills/roundfix/SKILL.md
      - skills/roundfix/SKILL.md
      - skills/testdata/owned-skill-versions.json
  - command: go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1
    outputs:
      - internal/baseline/assets/modules/autonomous-work.json
      - internal/baseline/module-versions.json
  - command: make baseline-digests
    outputs:
      - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md
      - internal/baseline/assets/profiles/standard-typescript-monorepo.json
      - internal/baseline/testdata/catalog.diagnostics.golden.json
      - internal/baseline/testdata/catalog.digest
      - internal/baseline/testdata/catalog.normalized.json
      - internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json
      - internal/baseline/testdata/plan-characterization/clean-adoption.golden.json
      - internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json
      - internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json
  - command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
    outputs:
      - docs/references/behavior-surfaces.json
      - docs/references/skill-coverage.json
  - command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text
    outputs:
      - docs/agents/autonomous-work.md
      - docs/agents/setup-context.json
promoted: []
pull_request: "1092"
type: feat
---

# Supervising sessions and Runs spend fewer tokens

The maintainer spent 100% of one Claude account's tokens and 80% of a second one within days.
