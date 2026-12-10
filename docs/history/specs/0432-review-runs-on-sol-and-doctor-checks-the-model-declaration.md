---
schema: roundfix/archive-record/v1
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
title: Review leaves Luna and the Doctor Command checks the model declaration
status: archived
created: "2026-12-07"
archived: "2026-12-10"
disposition: qa-override
source: docs/specs/0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
source_revision: 92d57e492d90ac05efd25ffd6dfaf263775efc75
qa_task: task_05
qa_report: ""
qa_verdict: ""
unproven: []
qa_override: true
qa_override_approval: 'DECISÃO DE MARCIO 01a25813 (ai-memory): QA parcial só por ambiente, com a prova suprida'
qa_override_reason: 'QA report 2026-12-10 of run_20261210T004235Z_881daf0dd71840ee is partial with 6 rows passed, 0 finding-blocked and 2 environment-blocked. Q3 (task_05 Requirement 5): the QA ran profiles validate under a fresh HOME without Codex authentication; the Supervisor supplied it on the droplet on 2026-12-10 with the Run binary, a HOME holding only the ACP and Codex credentials: codex / gpt-6.2-sol / high passed in a repository without profiles, and codex / gpt-6.1-terra / high passed for the chore profile of this repository (exit 0 both; /home/dev/qa-0432-q3-supplied.txt and qa-0432-q3-supplied-repo.txt). Q8: no Pull Request is open before delivery; the queue opens it, and review, required checks and delivery authorization still apply.'
qa_override_qa_outcome: missing
qa_override_qa_task_status: pending
qa_override_revision: 92d57e492d90ac05efd25ffd6dfaf263775efc75
adrs:
  - ADR-0461
  - ADR-0462
sources: []
regeneration:
  - command: make skills-sync
    outputs:
      - skills/roundfix/references/profiles.md
      - skills/roundfix/references/setup.md
  - command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
    outputs:
      - .agents/skills/roundfix/SKILL.md
      - skills/roundfix/SKILL.md
      - skills/testdata/owned-skill-versions.json
  - command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
    outputs:
      - docs/references/behavior-surfaces.json
promoted:
  - docs/references/sources.md
relinked:
  - docs/specs/0433-the-review-selection-runs-on-sol-low/references/sources.md
pull_request: "1049"
type: feat
---

# Review leaves Luna and the Doctor Command checks the model declaration

The Recommended Profile of 2026-11-17 puts `review` and `chore` on Luna models that the maintainer now considers outdated, and no report tells a repository that its Authoring Model Declaration, or the auto-compact window Claude uses for its models, drifted from the standard. This Spec ships a new snapshot that recommends no Luna model outside `review`, which keeps its selection until a follow-up Spec, planned after the maintainer chooses from the review measurement (decision 01a252e5), changes it, and it makes the Doctor Command point out, as warnings, a declaration that differs from the Recommended Authoring Declaration and a Claude auto-compact window that is missing or above the **Recommended Auto-Compact Window**. The evidence for each model and for the auto-compact rule is in [references/sources.md](../../references/sources.md).
