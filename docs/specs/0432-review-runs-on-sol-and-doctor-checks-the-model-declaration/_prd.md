---
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
status: active
created: 2026-12-07
surfaces: [cli, docs]
type: feat
---

# Review leaves Luna and the Doctor Command checks the model declaration

The Recommended Profile of 2026-11-17 puts `review` and `chore` on Luna models that the maintainer now considers outdated, and no report tells a repository that its Authoring Model Declaration, or the auto-compact window Claude uses for its models, drifted from the standard. This Spec ships a new snapshot that recommends no Luna model outside `review`, which keeps its selection until a follow-up Spec, planned after the maintainer chooses from the review measurement (decision 01a252e5), changes it, and it makes the Doctor Command point out, as warnings, a declaration that differs from the Recommended Authoring Declaration and a Claude auto-compact window that is missing or above the **Recommended Auto-Compact Window**. The evidence for each model and for the auto-compact rule is in [references/sources.md](references/sources.md).

## Project Constraints

- Identifier strategy: not applicable — the work adds no identifier, record or stored entity; it changes recommended values and two reports. Source: `docs/agents/spec-routing.md`.
- Authentication and HTTP: not applicable — Roundfix is a local command-line tool, and both new checks read local files and open no connection. Source: `docs/agents/specific-repository.md`.
- Active ADR obligations: applicable — the snapshot and the checks stay inside ADR-0180, ADR-0220, ADR-0235 and ADR-0415, quoted where the Core Features rely on them, and this Spec adds ADR-0461 and ADR-0462, which amend ADR-0180, ADR-0069 and ADR-0415. ADR-0181, ADR-0405, ADR-0416, ADR-0430 and ADR-0441 also apply: Doctor compares only when a person runs it, it reads the Claude settings in the folder it already resolves for user skill copies, the Update Check names each profile that differs from the new snapshot, the fallback of each Authoring Phase is compared and the research tools are not. ADR-0217, ADR-0231, ADR-0238, ADR-0344, ADR-0386, ADR-0395, ADR-0401 and ADR-0444 do not apply: they bind Cursor selections, the Jev ceiling, the light tier, the profile proof, user skill copies older than the binary, the Delivery Queue, how a phase runs on its declared model and the permission file `roundfix permissions` writes, which this Spec does not change; reading the Claude settings does not contradict ADR-0444. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: the Roundfix skill, which is a plugin declaration, one historically bounded test file and the `chore` profile of this repository's Project Config; the grant also covers the `review` profile, which this Spec leaves unchanged. express maintainer authorization: granted 2026-12-07 in the maintainer's decision 01a252e5, quoted in the operative record. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0432-review-runs-on-sol-and-doctor-checks-the-model-declaration/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/profiles.md`, `.agents/skills/roundfix/references/setup.md`, `skills/roundfix/SKILL.md`, `internal/cli/cli_test.go`, `.roundfixrc.yml`.

## Goals

- No selection Roundfix recommends outside `review` names a Luna model, and `review` keeps its selection for the follow-up Spec.
- Every place where Roundfix states or derives the recommendation states the same snapshot.
- The Doctor Command tells a repository which phase and field of its Authoring Model Declaration differ from the recommendation.
- The Doctor Command tells a user which Claude model the repository uses has no auto-compact window, or one above the recommended size.
- Neither check fails a command or writes a file.

## User Stories

1. As a maintainer, I want `chore` off Luna and the implementation selections on the latest Sol, so that no work besides review runs on a model I consider outdated while I choose the review model from a measurement.
2. As a maintainer of a repository with its own profiles, I want the Update Check and `roundfix profiles check` to compare them with the new snapshot, so that I see what to adopt.
3. As a maintainer, I want `roundfix doctor` to name each phase and field of my Authoring Model Declaration that differs from the recommendation, so that I notice a drift.
4. As a user of Claude, I want `roundfix doctor` to name each Claude model my repository uses whose auto-compact window is missing or larger than recommended, so that I set it.

## Core Features

1. The Recommended Profile carries the snapshot date 2026-12-08 and these selections. ADR-0461: "The snapshot of 2026-12-08 therefore recommends no Luna model outside `review`."

   | Agent Work Category | Preferred Selection | Fallback Selection |
   | --- | --- | --- |
   | `general`, `backend`, `data`, `infra`, `test`, `qa` | `codex / gpt-6.2-sol / high` | `claude / opus / high` |
   | `frontend` | `claude / opus / high` | `codex / gpt-6.2-sol / xhigh` |
   | `review`, unchanged | `codex / gpt-6-luna / max` | `codex / gpt-6.1-sol / high` |
   | `docs`, `chore` | `codex / gpt-6.1-terra / high` | `claude / sonnet / high` |

   The `review` selections keep their 2026-11-17 values; a follow-up Spec, planned after the maintainer chooses from the review measurement (decision 01a252e5), changes them. ADR-0461: "The `review` selection keeps its 2026-11-17 values in that snapshot."

2. The `review` profile keeps both selections on the Codex runtime. ADR-0180: "must use the pre-PR review provider's runtime."
3. The Model Catalog gains `gpt-6.2-sol` and `gpt-6.2-astra`, which the Codex account lists and the catalog lacks. No identifier leaves the catalog.
4. The Baseline semantic analysis selects `gpt-6.2-sol` and then `gpt-6.1-sol`, both at `xhigh`. ADR-0461: "The Baseline semantic analysis selects `gpt-6.2-sol` and then `gpt-6.1-sol`, both at `xhigh`."
5. Everything that states the Recommended Profile states this snapshot in the same release: what `roundfix profiles show` prints, the built-in profiles and the generated configuration, the comparisons of the Update Check and of `roundfix profiles check`, the model reference document with its date, rationale and rate figures, the user guides, and the Roundfix skill's profile reference. ADR-0180: "A model retirement is handled in one place: a new snapshot in a release." Dated measurement records and earlier ADRs keep the names they recorded.
6. When a repository declares `skills.authoring.claude`, the Doctor Command compares it with the Recommended Authoring Declaration: the model and the reasoning effort of `idea`, `prd`, `techspec`, `tasks` and `research`, and the fallback model and effort of the four Authoring Phases. It warns and names each phase and field that differs, with the declared and the recommended value, and names as not declared a phase or a fallback the declaration leaves out. ADR-0462: "Doctor warns when a declared model, reasoning effort or fallback differs from the Recommended Authoring Declaration, and names each phase and field."
7. The research `tools` list is not compared. The existing warning for a research entry without a `tools` key stays as it is.
8. When the Authoring Model Declaration or an effective Agent Selection Profile of the repository names a Claude model, the Doctor Command reads the user's Claude settings and finds, for each of those models, the auto-compact window those settings give it: the model's own entry, or else the window set for every model. It warns and names each model whose window is not set, is not a token count, or is above the Recommended Auto-Compact Window of 300,000 tokens, with the value found. A settings file that is absent counts as no window for every model, and one that cannot be read is reported as such. With every window at or under the recommended size the check reports that nothing is off.
9. Both checks warn and never fail: the exit code of `roundfix doctor` does not change because of them. ADR-0220: "A definite answer fails; an unanswered question warns." Both name the next action and neither writes: the declaration and the Claude settings keep every byte. ADR-0462: "Both checks only warn, and Doctor reads the Claude settings without ever writing them."
10. The Doctor guide, the Roundfix skill's setup reference and the glossary describe the two checks, and the glossary defines the Recommended Auto-Compact Window.

## User Experience

`roundfix doctor` keeps its one line per check. The wording below shows the content; the TechSpec fixes the exact text.

```text
authoring-models: warn (claude: prd.effort xhigh, recommended high; tasks.fallback not declared, recommended sonnet/high; next: edit skills.authoring in Project Config and run roundfix skills install --target project)
claude-auto-compact: warn (claude-fable-5-2 not set; claude-opus-5-5 500000, recommended 300000 or less; next: run /autocompact 300k in Claude on each model)
claude-auto-compact: ok (3 models at or under 300000)
```

- A repository whose declaration equals the recommendation sees the `authoring-models` line it sees today.
- A repository that uses no Claude model sees no auto-compact warning.
- `roundfix profiles show` prints the new snapshot date and selections, and the Update Check names each configured profile that differs from them, as it does today for the earlier snapshot.

## Non-Goals / Out of Scope

- Changing a Project Config, except this repository's `chore` profile, which the maintainer granted on 2026-12-07 (01a252e5). Otherwise this repository and every adopter take the snapshot after the release through the Update Check and `roundfix profiles check --apply`, and regenerate the Author Subagents with `roundfix skills install --target project`.
- The Baseline decision that names a repository's preferred backend selection, and the guidance generated from it. No code or test ties it to the Recommended Profile, and changing it is a change of the Baseline.
- Removing a Luna identifier, or any other, from the Model Catalog.
- The same reports in the Update Check or in `roundfix skills check`.
- A key or a record that silences either warning.
- Writing Claude's settings, cleaning unused entries from them, or reading any Claude settings other than the user's file.
- Setting the auto-compact window in the generated Author Subagent and Research Subagent files, and proving the window a subagent gets at run time.
- Changing the `review` selection, in the Recommended Profile or in this repository's `review` profile: a follow-up Spec, planned after the maintainer chooses from the review measurement (decision 01a252e5), changes it.
- The open Backlog Entry about a continued reviewer session that resumes on the Codex default model: it is a defect of the session resume, with another root cause.

## Success Metrics

1. Success Metric: in a repository that configures no profile, `roundfix profiles show` prints `review` unchanged, as `codex / gpt-6-luna / max` then `codex / gpt-6.1-sol / high`, under the snapshot 2026-12-08, and no other selection it prints names a Luna model.
2. Success Metric: with a declaration that differs from the recommendation in one field, `roundfix doctor` names exactly that phase and field with both values and exits as it did without the difference; with the recommended declaration it names none.
3. Success Metric: with user Claude settings where one used model has no window and another has 500000, `roundfix doctor` names exactly those two models, and the settings file has the same bytes after the command; with every used model at 300000 or less it warns about none.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: no (0.27)
- unverified_assumption: no (0.14)
- market_question: no (0.05)
- verdict: not indicated
- stage: not run
- shape: not applicable

## Rule challenges

None.

## Glossary

- adds: **Recommended Auto-Compact Window**
- changes: **Recommended Authoring Declaration**
- changes: **Doctor Command**

## Decisions

- 2026-12-07: Which model does review use, and do the projects stay on Luna? — "pode padronizar tudo também com uma versão de um modelo que não seja da Anthropic, pode ser até o Sol, e um fallback também do GPT mais atual, que ali qualidade e custo. Pode sair do Luna também. Já está bem ultrapassado esse 5.6." (the maintainer's decision 01a2527e, item 5).
- 2026-12-07: What tells a repository that it left the standard? — a check in each repository, `roundfix doctor` or an equivalent, compares the models, the effort of each phase and Claude's auto-compact with the standard and points out what is off; the plan proves whether the per-model auto-compact window also reaches subagents (decision 01a2527e, item 6).
- 2026-12-07: How do the projects take the change? — after the release each project runs `roundfix skills install --target project` (decision 01a2527e, item 8).
- 2026-12-07: Is the review model and effort fixed before a measurement, and may this Spec change its protected paths? — "Medir e decidir (Recomendado)"; scope: "O modelo e o esforço da revisão ficam em aberto até a medição: rode a revisão no Sol (low) e no Terra (gpt-6.1-terra, medium e high) sobre os mesmos 5 a 10 PRs já mesclados com defeitos conhecidos. [...] Marcio escolhe o perfil final pela tabela; não fixe o modelo antes disso." The same answer authorizes the protected paths, the `review` and `chore` profiles of `.roundfixrc.yml` included (the maintainer's decision 01a252e5, 20:44 BRT). Applied after the Praetor's review of the plan: the `review` selection leaves this Spec, and a follow-up Spec, planned after the maintainer chooses from the review measurement (decision 01a252e5), changes it.

Autonomous route: no person present; decisions taken from the maintainer's decision 01a2527e of 2026-12-07 and the Supervisor's brief of the same day.

- delegated: 2026-12-07, prd
  - question: Which Sol, which effort and which fallback does `review` use?
  - options: `gpt-6.2-sol` at `high` with fallback `gpt-6.1-sol` at `high`; `gpt-6.2-sol` at `xhigh`; `gpt-6.2-astra` at `high`
  - adopted: `gpt-6.2-sol` at `high` with fallback `gpt-6.1-sol` at `high` — the latest Sol at the balance of cost and quality, a fallback at the same rate on the same runtime, and Astra costs four times the rate
  - under: Project Config
  - answer: 2026-12-07, changed — "Medir e decidir (Recomendado)"; "O modelo e o esforço da revisão ficam em aberto até a medição" (01a252e5)
- delegated: 2026-12-07, prd
  - question: What happens to the other selections that name `gpt-6.1-sol` or Luna?
  - options: every Codex selection on `gpt-6.1-sol` moves to `gpt-6.2-sol`, except the fallback of a `gpt-6.2-sol` selection, and `chore` moves to `gpt-6.1-terra` at `high`; only `review` changes
  - adopted: every Codex selection on `gpt-6.1-sol` moves to `gpt-6.2-sol`, except the fallback of a `gpt-6.2-sol` selection, and `chore` moves to `gpt-6.1-terra` at `high` — the latest Sol costs the same, Terra is the cheapest listed model that is not Luna, and the snapshot date is 2026-12-08
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-07, prd
  - question: What does the check in each repository report, and how?
  - options: Doctor warnings for a declaration that differs and for Claude's auto-compact window against 300000; a new command; checks that fail
  - adopted: Doctor warnings for a declaration that differs and for Claude's auto-compact window against 300000 — Doctor fails only on a definite answer, 300000 is the maintainer's own auto-compact size, and Doctor reads the user's Claude settings without writing them
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-07, prd
  - question: How is the subagent question proven, and do the generated subagents get an auto-compact window?
  - options: record the proof from the Claude Code documentation and leave the generated files as they are; also set the window in the generated files
  - adopted: record the proof from the Claude Code documentation and leave the generated files as they are — the documentation states no rule by which a per-model window reaches a subagent, and the generated files belong to the subagent proposal of 2026-12-11
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-07, prd
  - question: Who recommends cleaning the unused model entries of the user's Claude settings?
  - options: the Supervisor, in a message to the project that maintains those settings; a Task of this Spec
  - adopted: the Supervisor, in a message to the project that maintains those settings — the file is outside this repository
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-07, prd
  - question: How do the other repositories receive the snapshot and the declaration?
  - options: each adopts through the Update Check, `roundfix profiles check --apply` and `roundfix skills install --target project`; this Spec changes them
  - adopted: each adopts through the Update Check, `roundfix profiles check --apply` and `roundfix skills install --target project` — a Spec changes only its own repository
  - under: Project Config
  - answer: none yet

- delegated: 2026-12-07, prd
  - question: Which model is the second selection of the Baseline semantic analysis?
  - options: `gpt-6.1-sol` at `xhigh`; keep `gpt-5.6-sol` at `xhigh`
  - adopted: `gpt-6.1-sol` at `xhigh` — the Codex account no longer lists `gpt-5.6-sol`, and `gpt-6.1-sol` is the previous Sol at the same rate
  - under: Project Config
  - answer: none yet

See ADR-0461 and ADR-0462. The maintainer's decision of 2026-12-07 asks for both changes, so neither amendment was put as a Rule Challenge.

## Open Questions

1. The second selection of the Baseline semantic analysis. Settled: the Supervisor adopted `gpt-6.1-sol` at `xhigh`, recorded above as a Delegated Decision, and Core Feature 4 stands as written.
2. This repository's own configured profiles. Settled: the maintainer granted `.roundfixrc.yml` for the `review` and `chore` profiles on 2026-12-07 (01a252e5). The first step of the TechSpec's Build Order changes `chore`; `review` changes in the follow-up Spec.
3. How a model name of the declaration or of a profile, such as `opus`, is matched to a model entry of the Claude settings. Settled by the TechSpec's auto-compact matching rule: an entry matches when its key is that name or a Claude model identifier of that family.
