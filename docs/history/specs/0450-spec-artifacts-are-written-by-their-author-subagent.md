---
schema: roundfix/archive-record/v1
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
title: Spec artifacts are written by their Author Subagent
status: archived
created: "2026-12-11"
archived: "2026-12-13"
disposition: partial
source: docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent
source_revision: 9748ba1e3ae295ec1a56492c16a73ccda8fe334a
qa_task: task_12
qa_report: qa-report-2026-12-13-07.md
qa_verdict: partial
unproven:
  - on or after 14 December 2026 BRT, the Supervisor uses the available environment to run the headless Sonnet matrix in a disposable repository with the built product and installed skills, without disrupting ongoing Runs. The Supervisor records whether Claude Code refused all five session writes and allowed all five Author Subagent writes to land
  - the adopter's supervising session reads its Phase Record seven days after the reinstall and reports the count to the maintainer
adrs:
  - ADR-0493
  - ADR-0447
  - ADR-0444
  - ADR-0401
  - ADR-0408
  - ADR-0494
  - ADR-0465
sources:
  - 2026-12-11-spec-artifacts-are-written-only-by-their-author-subagent-and-the-baseline-lists-and-trims-its-required-skills.md
  - repository-activation.md
  - run-exemption-proof.md
regeneration:
  - command: make skills-sync
    outputs:
      - skills/implement-task/SKILL.md
      - skills/roundfix/SKILL.md
      - skills/roundfix/references/deliver.md
      - skills/roundfix/references/modes.md
      - skills/roundfix/references/phase.md
      - skills/roundfix/references/settle.md
      - skills/roundfix/references/setup.md
      - skills/roundfix/references/spec-delivery.md
      - skills/roundfix/references/spec.md
      - skills/write-idea/SKILL.md
      - skills/write-prd/SKILL.md
      - skills/write-prd/references/clarification-record.md
      - skills/write-tasks/SKILL.md
      - skills/write-techspec/SKILL.md
  - command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
    outputs:
      - .agents/skills/implement-task/SKILL.md
      - .agents/skills/roundfix/SKILL.md
      - .agents/skills/write-idea/SKILL.md
      - .agents/skills/write-prd/SKILL.md
      - .agents/skills/write-tasks/SKILL.md
      - .agents/skills/write-techspec/SKILL.md
      - skills/implement-task/SKILL.md
      - skills/roundfix/SKILL.md
      - skills/testdata/owned-skill-versions.json
      - skills/write-idea/SKILL.md
      - skills/write-prd/SKILL.md
      - skills/write-tasks/SKILL.md
      - skills/write-techspec/SKILL.md
  - command: go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1
    outputs:
      - internal/baseline/assets/modules/autonomous-work.json
      - internal/baseline/assets/modules/spec-workflow.json
      - internal/baseline/module-versions.json
  - command: make baseline-digests
    outputs:
      - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/AGENTS.md
      - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md
      - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md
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
  - command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text
    outputs:
      - AGENTS.md
      - docs/agents/autonomous-work.md
      - docs/agents/setup-context.json
      - docs/agents/spec-routing.md
  - command: go run -buildvcs=false ./cmd/roundfix skills install --target project
    outputs:
      - .claude/settings.json
promoted: []
pull_request: "1100"
type: feat
---

# Spec artifacts are written by their Author Subagent

Qualifying declared partial. The Archive Record may carry this report and verdict with both declarations' satisfied-by outcomes unproven, subject to Daemon acceptance. This gate does not archive anything. No new durable knowledge was promoted; deferred native proof and prior history remain in their existing records.
