---
spec: 0435-the-http-route-candidate-collection-skips-test-files
status: active
created: 2026-12-08
surfaces: [cli]
type: fix
---

# The HTTP route candidate collection skips test files and names what exceeds its bound

A repository whose backend tests call HTTP methods cannot update its Baseline. In Vortex, `roundfix baseline update` fails before the plan with `HTTP candidate source bytes exceed 2097152`, because the collection counts integration tests as route sources, and the message names no file, so the operator cannot tell what to change. After this Spec the collection reads no test, and a repository that still exceeds a bound is told which bound, by how much and which files counted.

## Sources

The adopted Backlog Entry `references/2026-11-24-the-baseline-check-in-the-release-plan-refuses-a-candidate-source-above-2-mb.md` holds the three reports from Vortex and, in its addendum of 2026-12-08, the Supervisor's measurement. No other open Backlog Entry or Finding shares the context. The entry's follow-up, the answer to the Vortex project, stays with the Supervisor session after the delivery; no Task sends it.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the collection reads local source files of a repository, and no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0466 is this Spec's decision. Repositories still own their HTTP contract, ADR-0063: "requires each repository to persist an HTTP Contract Decision"; a route candidate records a fact and sets no policy. Source: `docs/agents/domain.md`.
- Tooling authority: not applicable — no protected tooling mutation is proposed: the work changes Go source and tests under `internal/baseline` and `internal/cli`, and `CONTEXT.md`. Source: `docs/agents/agent-instructions.md`.

## Goals

- A repository whose backend tests call HTTP methods gets its Baseline plan.
- An operator whose route sources exceed a bound learns from the refusal which bound, the measured total and which files to look at.

## Core Features

1. The collection of route candidates reads no file inside a directory named `tests`, `test`, `__tests__` or `e2e`, and no file whose name holds `.test.` or `.spec.`, at any depth under the backend package.
2. When the route sources still exceed a bound, the refusal names each bound it exceeded with its value, the measured number of files and bytes, and the five largest files that counted, each with its size.
3. For that refusal, `roundfix baseline update` and `roundfix baseline plan` give a Next action that says which files count and which test paths the collection skips; `roundfix release plan` shows the refusal in its Baseline check.
4. The bounds keep their values: 256 files and 2,097,152 bytes.

## Skills

- unchanged: command baseline apply — the Roundfix skill's baseline reference describes no HTTP route candidate collection; the bound refusal carries its own Next action and the user guide's baseline page describes it.
- unchanged: command baseline assets sync — the Roundfix skill's baseline reference describes no HTTP route candidate collection; the bound refusal carries its own Next action and the user guide's baseline page describes it.
- unchanged: command baseline capabilities check — the Roundfix skill's baseline reference describes no HTTP route candidate collection; the bound refusal carries its own Next action and the user guide's baseline page describes it.
- unchanged: command baseline plan — the Roundfix skill's baseline reference describes no HTTP route candidate collection; the bound refusal carries its own Next action and the user guide's baseline page describes it.
- unchanged: command baseline profile init — the Roundfix skill's baseline reference describes no HTTP route candidate collection; the bound refusal carries its own Next action and the user guide's baseline page describes it.
- unchanged: command baseline profile show — the Roundfix skill's baseline reference describes no HTTP route candidate collection; the bound refusal carries its own Next action and the user guide's baseline page describes it.
- unchanged: command baseline profile validate — the Roundfix skill's baseline reference describes no HTTP route candidate collection; the bound refusal carries its own Next action and the user guide's baseline page describes it.
- unchanged: command baseline skills reconcile — the Roundfix skill's baseline reference describes no HTTP route candidate collection; the bound refusal carries its own Next action and the user guide's baseline page describes it.
- unchanged: command baseline skills restore — the Roundfix skill's baseline reference describes no HTTP route candidate collection; the bound refusal carries its own Next action and the user guide's baseline page describes it.
- unchanged: command baseline starters — the Roundfix skill's baseline reference describes no HTTP route candidate collection; the bound refusal carries its own Next action and the user guide's baseline page describes it.
- unchanged: command baseline update — the Roundfix skill's baseline reference describes no HTTP route candidate collection; the bound refusal carries its own Next action and the user guide's baseline page describes it.
- unchanged: guide docs/user-guide/commands/baseline.md — the page gains the bound refusal and its Next action; the Roundfix skill's baseline reference describes no HTTP route candidate collection and an Agent follows the Next action the refusal prints.

## Non-Goals / Out of Scope

- A flag, a setting or a profile field that raises, removes or tunes a bound, or that excludes a path.
- Changing which file extensions or which call shapes yield a candidate, the root the collection walks, or the bound of one file.
- A user-guide change beyond the bound refusal of the baseline page (Praetor decision `01a255b5-4690`): no page describes the collection.
- A release, and the answer to the Vortex project.

## Success Metrics

1. Success Metric: a generated backend whose test directories and test files alone hold more than 2,097,152 bytes of route calls resolves its alignment, and no candidate names a test path.
2. Success Metric: a generated backend whose other route sources exceed 2,097,152 bytes is refused, and the refusal names the byte bound, the measured files and bytes, and exactly the five largest files, largest first.
3. Success Metric: a generated backend with 257 route sources outside tests is refused, and the refusal names the count bound with the same measures.
4. Success Metric: on the backend of Success Metric 2, `roundfix baseline update` fails as today, with category `invalid` and no file change, and its Next action names the backend package and the skipped test paths; the JSON result of `roundfix baseline plan` carries the same Next action; `roundfix release plan` prints the refusal, with the five files, in its `baseline:` line.
5. Success Metric, outside evidence: a generated backend with Vortex's measured shape, 174 route sources and 2,247,791 bytes of which four files under `packages/backend/tests/integration/` hold 77,000, 62,000, 61,000 and 55,000 bytes, resolves its alignment. The Task's Result records that the same test fails before the change with `HTTP candidate source bytes exceed 2097152`.

## Acceptance evidence

Success Metric 5 rests on the measurement of the Vortex checkout at `07a29af1d`, a repository this Spec did not build, recorded in the addendum of 2026-12-08 of the adopted Backlog Entry.

## Glossary

- adds: **HTTP Route Candidate**

## Decisions

Autonomous route: no person present; decisions taken from the Supervisor's brief of 2026-12-08, the Vortex message `01a25597-7ecd`, the Supervisor's measurement of the Vortex checkout and the code read at `b087399f`.

The decisions of that brief:

1. A test is not a route source: the walk skips the directories `tests`, `test`, `__tests__` and `e2e` and the files `*.test.*` and `*.spec.*`.
2. A bound still exceeded is reported with the bound, the measured total, the five largest files that counted and a Next action that says which files counted. The bounds keep their values, with no flag and no larger bound: the bounded collection is deliberate. No ADR recorded it before this Spec; ADR-0466 does.
3. The regression tests are a backend whose tests alone exceed 2 MiB, which passes, and a backend whose other sources exceed it, which fails naming the files.
4. The outside evidence is the Vortex measurement.
5. No Governed Path and no release.

## Open Questions

None.
