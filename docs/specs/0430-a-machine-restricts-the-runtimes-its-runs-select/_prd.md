---
spec: 0430-a-machine-restricts-the-runtimes-its-runs-select
status: active
created: 2026-12-07
surfaces: [cli, docs]
type: feat
---

# A machine restricts the runtimes its Runs select

A maintainer can require a machine to run Agent work only on certain ACP Runtimes, as the maintainer did for the development droplet on 2026-12-07: its implementation queue proceeds only with Codex. Today the machine cannot say so. The repository's Project Config declares a Claude fallback, Project Config overrides User Config, and a Codex session that fails before its first prompt activates the Claude fallback (ADR-0050). The only guard is an outside watcher that stops the queue after a Run already started on Claude. After this Spec, the User Config key `runs.allowed_runtimes` lists the runtimes this machine's Runs may select; every Agent Selection Profile drops the selections of other runtimes before preflight, and a category left without a selection is refused before a Run exists.

## Sources

`references/sources.md` holds the maintainer's decision (section 1) and what the product does today (section 2). No open Backlog Entry or Finding covers it.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: not applicable — ADR-0050 (configured fallbacks activate after notification) keeps its decision unchanged: a fallback the machine does not allow is simply absent from the profile it reads. Source: `docs/agents/domain.md`.
- Tooling authority: not applicable — no repository tooling configuration, script, ignore file, plugin declaration or version pin changes. Source: `docs/agents/agent-instructions.md`.

## Goals

- A machine's owner states, in User Config, the runtimes the machine's Runs may select, and no Run on that machine selects another.

## Core Features

1. `runs.allowed_runtimes`, a list of runtime names, read from User Config only; a Project Config value is ignored with the warning `config: runs.allowed_runtimes in Project Config is ignored; set runs.allowed_runtimes in User Config`. Absent or empty, every runtime stays allowed.
2. Profile resolution drops each selection, preferred or fallback, whose runtime the list does not name; when the preferred is dropped, the first allowed fallback becomes the preferred. Preflight, `roundfix profiles validate` and every Run see the restricted profile.
3. A category left with no allowed selection fails resolution with `profile <category> has no selection whose runtime runs.allowed_runtimes allows (<list>)`, so `roundfix deliver start` and `roundfix implement` refuse before a Run exists.
4. An unknown runtime name in the list fails configuration validation.

## Skills

- unchanged: config keys — the key is machine configuration an operator sets once in User Config, documented in the configuration guide; the roundfix skill's references describe Agent work, not this setting.
- unchanged: guide docs/user-guide/configuration.md — the guide gains one row and one section on a User-Config-only key; no skill instruction changes with it.

## Non-Goals / Out of Scope

- Changing ADR-0050's activation rule for allowed selections.
- Restricting models or reasoning efforts.
- A release.

## Success Metrics

1. Success Metric: with User Config `runs.allowed_runtimes: [codex]` and a Project Config whose `backend` profile is `codex` with a `claude` fallback, the resolved `backend` profile has no `claude` selection, and `roundfix profiles validate` lists no Claude tuple.
2. Success Metric: with the same User Config and a category whose only selections are `claude`, `roundfix profiles validate` and `roundfix deliver start` fail naming the category and the list, and no Run is created.
3. Success Metric: the key in Project Config is ignored with the warning, and an absent key leaves every profile unchanged.
4. Success Metric, outside evidence: on the droplet `dev-runs-test`, whose `profiles validate` of `references/sources.md` section 2 proved two Claude tuples, the same command with `runs.allowed_runtimes: [codex]` proves only Codex tuples.

## Acceptance evidence

Success Metric 4 rests on the droplet measurement of `references/sources.md` section 2, a machine this Spec did not build.

## Unreachable Acceptance

None.

## Decisions

- 2026-12-07: Should a machine be able to require Codex for its Runs, cutting the fallback at its source? — "a fila de implementação só deve seguir com o uso do Codex" (ai-memory message `01a25256-0d48-78b0-90a7-5e17918ee9a0`, verbatim in `references/sources.md` section 1); the Praetor asked for this Spec on 2026-12-07 18:36 BRT.

Autonomous route: no person present; decisions taken from the maintainer's decision, the Praetor's request and the code read at `dfddde3a`.

## Open Questions

None.
