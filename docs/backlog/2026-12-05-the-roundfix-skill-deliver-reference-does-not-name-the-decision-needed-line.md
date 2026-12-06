---
type: docs
status: open
created: 2026-12-05
spec: null
reason: null
waiting_on: the maintainer's decision on the protected paths .agents/skills/roundfix/references/deliver.md, skills/roundfix/SKILL.md and .agents/skills/roundfix/SKILL.md
since: 2026-12-05
---

# The roundfix skill's deliver reference does not name the Decision Needed Line

## Symptom

Spec 0426 adds a `Decision needed: <slug> <task>: <question>` line to `roundfix deliver status` and documents it in `docs/user-guide/commands/deliver.md`. The roundfix skill's deliver reference, `.agents/skills/roundfix/references/deliver.md` with its mirror `skills/roundfix/references/deliver.md`, describes every other status line and stays silent about this one, because that path and the version line of both roundfix `SKILL.md` files are protected and were outside the maintainer's decision of 2026-12-05 for Spec 0426.

## Expected

The deliver reference gains one paragraph naming the Decision Needed Line and saying that the Supervisor brings the question to whoever decides it, and the skill version is recorded with `-record-skill-versions`.

## Source

The coordinator's answer of 2026-12-05 21:45 BRT (ai-memory message `01a248ce-2dc3-75c0-a0ce-d8a2257f95da`): the paragraph and the version line wait for the maintainer, and Spec 0426 ships with the guide alone. Nature: reported.
