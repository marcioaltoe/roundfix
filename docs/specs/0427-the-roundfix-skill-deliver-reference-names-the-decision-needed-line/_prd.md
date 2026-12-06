---
spec: 0427-the-roundfix-skill-deliver-reference-names-the-decision-needed-line
status: active
created: 2026-12-06
surfaces: [docs]
type: fix
---

# The roundfix skill's deliver reference names the Decision Needed Line

Spec 0426 made `roundfix deliver status` print `Decision needed: <slug> <task>: <question>` and documented the line in the deliver guide. The roundfix skill's deliver reference, which a Supervisor session reads when it follows a Delivery Queue, describes every other status line and says nothing of this one, because its protected path was outside Spec 0426's authorization. After this Spec the reference carries the same paragraph as the guide, its mirror matches, and the skill's version is recorded.

## Sources

The Spec adopts [the roundfix skill's deliver reference that does not name the Decision Needed Line](references/2026-12-05-the-roundfix-skill-deliver-reference-does-not-name-the-decision-needed-line.md). `references/sources.md` holds the maintainer's decision (section 1) and the guide's paragraph (section 2).

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0458 (a Run Agent sends no cross-project message and records the decision it needs) applies unchanged; the paragraph describes the line it decided. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected paths authorized by the maintainer's decision of 2026-12-06 (`references/sources.md` section 1). Spec-contained authorization record: `docs/specs/0427-the-roundfix-skill-deliver-reference-names-the-decision-needed-line/_authorization.md`; bounded files: `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`. Source: `docs/agents/agent-instructions.md`.

## Goals

- A Supervisor reading the roundfix skill learns what a `Decision needed:` status line is and what to do with it.

## Core Features

1. The deliver reference, in both copies, gains the guide's paragraph about the `Decision needed:` line, right after the `Run:` lines.
2. The roundfix skill's version is recorded by the skill version test.

## Non-Goals / Out of Scope

- Any change to the guide, to the status output or to another skill.
- A release.

## Success Metrics

1. Success Metric: both copies of the deliver reference hold the `Decision needed: <slug> <task>: <question>` line once, and they are byte-identical.
2. Success Metric, outside evidence: the paragraph says what the guide's paragraph quoted in `references/sources.md` section 2 says.
3. Success Metric: the skill version record and the skill coverage map pass their tests.

## Acceptance evidence

Success Metric 2 rests on the deliver guide's paragraph, committed to `main` by Spec 0426 and quoted in `references/sources.md` section 2.

## Unreachable Acceptance

None.

## Decisions

- 2026-12-06: Put the `Decision needed` paragraph in the roundfix skill's deliver reference, with the skill's version change, in a following Spec? — "Sim, Spec seguinte (Recomendado)" (ai-memory message `01a24b4e-0254-7b73-99d1-a96988618dd2`, from the Praetor, 09:07 BRT; verbatim in `references/sources.md` section 1).

Autonomous route: no person present; decisions taken from the maintainer's decision above and the adopted entry.

## Open Questions

None.
