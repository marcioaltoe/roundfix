---
spec: 0433-the-review-selection-runs-on-sol-low
status: active
created: 2026-12-07
surfaces: [cli, docs]
type: feat
---

# The review selection runs on Sol at low effort

The Recommended Profile of 2026-12-08 keeps `review` on `gpt-6-luna` at `max`, because the maintainer wanted a measurement before choosing its model. The measurement ran on 2026-12-07 over eight merged Pull Requests with a known defect, and the maintainer chose `gpt-6.2-sol` at `low` from its table (decision 01a2531d). This Spec ships the snapshot that recommends the chosen selection and moves this repository's own `review` profile to it. The measurement is in [references/review-measurement.md](references/review-measurement.md) and the decisions are in [references/sources.md](references/sources.md).

## Project Constraints

- Identifier strategy: not applicable — the work adds no identifier, record or stored entity; it changes one recommended selection and the places that state it. Source: `docs/agents/spec-routing.md`.
- Authentication and HTTP: not applicable — Roundfix is a local command-line tool, and the change opens no connection. Source: `docs/agents/specific-repository.md`.
- Active ADR obligations: applicable — the snapshot stays inside ADR-0180, ADR-0235 and ADR-0416, and this Spec adds ADR-0463, which amends ADR-0461. ADR-0069, ADR-0181, ADR-0217, ADR-0231 and ADR-0238 do not apply: they bind the Baseline semantic analysis, where a configuration is compared with the recommendation, Cursor selections, the Jev ceiling and the light tier, which this Spec does not change. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: the Roundfix skill, which is a plugin declaration, and the `review` profile of this repository's Project Config. express maintainer authorization: granted 2026-12-07 in the maintainer's decisions 01a252e5 and 01a2531d, quoted in the operative record. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0433-the-review-selection-runs-on-sol-low/_authorization.md`; bounded files: `.roundfixrc.yml`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/profiles.md`.

## Goals

- The `review` selection Roundfix recommends is the one the maintainer chose from the measurement, and no selection it recommends names a Luna model.
- Every place where Roundfix states or derives the recommendation states the same snapshot.
- This repository reviews with the chosen selection.
- No other repository changes by itself: each one sees the difference in the Update Check and adopts it when it chooses.

## User Stories

1. As a maintainer, I want the pre-PR review to run on the selection that found the most defects in the measurement, so that review catches more of what a later fix would repair.
2. As a maintainer of a repository with its own `review` profile, I want the Update Check and `roundfix profiles check` to compare it with the new snapshot, so that I see what to adopt and nothing changes without me.

## Core Features

1. The Recommended Profile carries the snapshot date 2026-12-09 and this `review` selection. ADR-0463: "The snapshot of 2026-12-09 recommends `codex / gpt-6.2-sol / low` for `review`, with the fallback `codex / gpt-6.1-sol / high`."

   | Agent Work Category | Preferred Selection | Fallback Selection |
   | --- | --- | --- |
   | `review` | `codex / gpt-6.2-sol / low` | `codex / gpt-6.1-sol / high` |

   Every other Agent Work Category keeps the selection and the rationale of the snapshot of 2026-12-08.

2. The `review` profile keeps both selections on the Codex runtime. ADR-0180: "must use the pre-PR review provider's runtime."
3. The preferred `review` selection shows one rationale line that names the review measurement and its date, and no figure. ADR-0180: "The recommendation carries a rationale and a date, not a benchmark figure."
4. The Model Catalog describes `gpt-6.2-sol` as the built-in review default and no longer describes `gpt-6-luna` so. No identifier leaves the catalog.
5. Everything that states the Recommended Profile states this snapshot in the same release: what `roundfix profiles show` prints, the built-in profiles and the generated configuration, the comparisons of the Update Check and of `roundfix profiles check`, the model reference document with its date, its rationale and the summary of the measurement, the user guides, and the Roundfix skill's profile reference. ADR-0180: "A model retirement is handled in one place: a new snapshot in a release." Dated measurement records and earlier ADRs keep the names they recorded.
6. This repository's `review` profile is the chosen selection with its fallback, and the comment that describes it says so. Every other profile of this repository keeps its bytes.
7. A repository that configures its own `review` profile keeps it. The Update Check and `roundfix profiles check` name it as different from the snapshot, as they do today for any configured profile.

## User Experience

`roundfix profiles show`, in a repository that configures no profile, ends with the `review` block:

```text
Category: review
Profile source: built-in
Profile inherited from: —
Preferred Selection: codex / gpt-6.2-sol / low
Fallback Chain:
  1. codex / gpt-6.1-sol / high
Recommendation status: current
Recommended profile (snapshot 2026-12-09):
```

- A repository whose Project Config still configures `review` on `gpt-6-luna` sees `differs` for `review` in `roundfix profiles check`, and the Update Check names the profile.
- Nothing else a user sees changes.

## Non-Goals / Out of Scope

- Changing any selection other than `review`, or any Project Config other than this repository's `review` profile. Every adopter takes the snapshot after the release that carries it, through the Update Check and `roundfix profiles check --apply`.
- Choosing the release that carries the snapshot.
- Removing a Luna identifier, or any other, from the Model Catalog.
- Measuring another candidate, such as Sol at a higher effort, or turning the measurement into a command.
- Reducing the noise of the review, or changing how a review validates its findings.
- The Baseline decision that names a repository's preferred backend selection, and the guidance generated from it.
- The open Backlog Entry about a continued reviewer session that resumes on the Codex default model: it is a defect of the session resume, with another root cause.

## Success Metrics

1. Success Metric: in a repository that configures no profile, `roundfix profiles show` prints `review` as `codex / gpt-6.2-sol / low` then `codex / gpt-6.1-sol / high` under the snapshot 2026-12-09, and no selection it prints names a Luna model.
2. Success Metric: in a repository whose Project Config configures `review` as `codex / gpt-6-luna / max`, `roundfix profiles check` reports `review` as `differs`, exits 0, and the Project Config has the same bytes after the command.
3. Success Metric: this repository's Project Config holds `codex / gpt-6.2-sol / low` then `codex / gpt-6.1-sol / high` for `review`, and `roundfix profiles check` run in this repository reports `review` as `current`.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: no (0.20)
- unverified_assumption: no (0.25)
- market_question: no (0.12)
- verdict: not indicated
- stage: not run
- shape: not applicable

## Rule challenges

None.

## Glossary

None.

## Decisions

- 2026-12-07: Is the review model and effort fixed before a measurement, and may the change touch the protected paths? — "Medir e decidir (Recomendado)"; scope: "O modelo e o esforço da revisão ficam em aberto até a medição [...] Marcio escolhe o perfil final pela tabela; não fixe o modelo antes disso." The same answer authorizes the protected paths, the `review` profile of `.roundfixrc.yml` included (the maintainer's decision 01a252e5, 20:44 BRT).
- 2026-12-07: "Roundfix, modelo da revisão de código (8 PRs com defeito conhecido): Sol low achou 2/8 conhecidos + 17 reais, 16 ruídos, ~5,8 créditos e ~103 s por PR; Terra medium/high 0/8, 5 e 7 reais, 2 e 3 ruídos, ~1,4 crédito e ~48 s por PR; as três deixaram passar 6/8. Qual fica na revisão?" — "Sol low (Recomendado)": `gpt-6.2-sol` at `low`, with the fallback `gpt-6.1-sol` at `high` on the same runtime. Scope: a follow-up Spec changes the `review` selection in the Recommended Profile and in the `review` profile of this repository's `.roundfixrc.yml`, inside the path authorization of decision 01a252e5; no other project changes by itself, and each receives the new recommendation through the Update Check (the maintainer's decision 01a2531d, 21:47 BRT).

Autonomous route: no person present; decisions taken from the maintainer's decisions 01a252e5 and 01a2531d of 2026-12-07 and the Supervisor's brief of the same day.

See ADR-0463. The maintainer's decision 01a2531d asks for the change, so the amendment of ADR-0461 was not put as a Rule Challenge. The snapshot date 2026-12-09, the day after the snapshot of Spec 0432, comes from the Supervisor's brief.

## Open Questions

1. Resolved on 2026-12-07: the Supervisor adopted the recorded option, ADR-0463 amending ADR-0461, because `docs/agents/docs-layout.md` defines an amendment only through a later accepted ADR.
