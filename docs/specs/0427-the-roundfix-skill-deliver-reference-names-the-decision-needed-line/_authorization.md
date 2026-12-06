---
status: approved
granted: 2026-12-06
action: add the Decision needed status line paragraph to the roundfix skill's deliver reference and record the skill's new version
consuming: 0427-the-roundfix-skill-deliver-reference-names-the-decision-needed-line
paths:
  - .agents/skills/roundfix/references/deliver.md
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0427

Approved by the maintainer on 2026-12-06 09:07 BRT, "Sim, Spec seguinte (Recomendado)" (ai-memory message `01a24b4e-0254-7b73-99d1-a96988618dd2`, verbatim in `references/sources.md` section 1).

## Limits

No release, tag or npm publication. The `version:` lines of both roundfix `SKILL.md` files change only through the skill version test. The queue starts through the operator's idle-wait script.
