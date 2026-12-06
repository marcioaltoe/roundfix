---
status: approved
granted: 2026-12-05
action: tell every Run Agent, through the Daemon prompts, the implement-task and qa-gate skills and the Baseline message clause, that it sends no cross-project message and records a decision it needs on a Decision needed line that the Daemon journals and deliver status prints; record the rule in ADR-0458
consuming: 0426-a-run-agent-never-sends-a-cross-project-message
paths:
  - .agents/skills/implement-task/SKILL.md
  - .agents/skills/qa-gate/SKILL.md
  - docs/agents/agent-instructions.md
  - docs/agents/setup-context.json
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/agent-instructions.md
  - internal/baseline/assets/modules/core.json
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - skills/implement-task/SKILL.md
  - skills/qa-gate/SKILL.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0426

Approved by the maintainer on 2026-12-05 15:57 BRT, "Sim, completa (Recomendado)" (ai-memory message `01a2479c-03b3-70f1-956a-2b67b53eef80`, verbatim in `references/sources.md` section 1).

The regenerated `docs/agents/setup-context.json` and `internal/baseline/assets/profiles/standard-typescript-monorepo.json` were placed in that scope by the coordinator on 2026-12-05 21:42 BRT, only as produced by `roundfix baseline update` and the profile digest test (ai-memory message `01a248ca-eb50-7933-867b-44866965aca0`, verbatim in `references/sources.md` section 4).

## Limits

No release, tag or npm publication: a release goes through its own request. The queue starts through the operator's idle-wait script, only while Quaestor's queue is idle. The user-level `CLAUDE.md` is not edited here; the coordinator carries its line through its own curation.
