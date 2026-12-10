---
spec: 0447-the-repository-verification-runs-after-a-declared-verification-failure
status: active
created: 2026-12-10
surfaces: [cli]
type: fix
---

# The repository Verification at settlement runs after a declared Verification failure

A Task's Verification attempt stops at its first failed command, and the repository Verification at settlement is the attempt's last command, so a declared failure skips it. On 2026-12-10 task_02 of Spec 0438 failed a declared line on attempt 1 in 7 seconds; the one repair turn fixed that line, and attempt 2 found two defects of form in `make verify-changed` with no repair left. The Task failed, and the item's retry starts a new Run for a few lines of form. After this Spec the repository Verification runs on attempt 1 even after a declared line fails, and the one repair turn receives both failures with their origin.

## Sources

The Spec adopts one open Backlog Entry, `references/2026-12-10-a-task-repair-turn-does-not-run-the-repository-verification-before-handback.md`, with its addendum on the 0438 plan amendment that asked the Agent to run a Verification command. The other open entries stay apart: none changes how an attempt runs its commands.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; the change is to which commands an attempt runs and how the repair prompt names them. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — local commands only; no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0490 is this Spec's decision and amends ADR-0159: ADR-0159: "A Task without the declaration keeps the existing first-failure behavior." ADR-0038 keeps one repair: ADR-0038: "allows one repair, and settles the Work Item from the second verdict". ADR-0342 keeps the repository Verification as the attempt's last command: ADR-0342: "appends the configured repository Verification as the attempt's last command". Listed only to record why they do not apply, for the reason the TechSpec's ADR Alternatives gives: ADR-0056, ADR-0182, ADR-0480, ADR-0481, ADR-0482. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0447-the-repository-verification-runs-after-a-declared-verification-failure/_authorization.md`; bounded files: none.

## Goals

- A Task whose declared line and repository Verification both fail on attempt 1 gets both failures in its one repair turn.
- The repair prompt names where each failed command came from.

## Core Features

1. On each attempt of a Task without `verification: independent`, after a declared command fails, the remaining declared commands are skipped as today and the repository Verification at settlement still runs; a temporary failure still ends the attempt at once.
2. The Verification Feedback prompt carries, for each failed command, its origin: `declared Verification` or `repository Verification`.
3. ADR-0159 gains the header and the notice of its amendment by ADR-0490.

## Non-Goals / Out of Scope

- A second repair turn, a configurable attempt count, or any change to `verification: independent`.
- The Task Agent running the repository Verification; the `implement-task` skill and every Governed Path stay unchanged.
- The `roundfix settle` command, the integrated repository Verification before a QA gate (ADR-0482) and Batch Verification of review runs.
- Recovering Spec 0438, which waits for the maintainer.

## Success Metrics

1. Success Metric: in a Task Cycle whose declared check fails and whose repository Verification finds a defect, attempt 1 runs both commands, the repair prompt names both with their origins, and attempt 2 passes with both commands, the shape of Spec 0438 on 2026-12-10.
2. Success Metric: a temporary failure of a declared command still ends attempt 1 without running the repository Verification; an independent Task keeps running every command.
3. Success Metric: the extra cost is the repository Verification's time on a failing attempt 1, measured on the droplet on 2026-12-10 at 6 min 11 s for `make verify-changed`, against about 35 minutes for the new Run it saves.
4. Success Metric, outside evidence: the Run Event Stream of `run_20261210T031946Z_c7f02db2ddd692c7` (Spec 0438, droplet) shows attempt 1 stopping after the failed declared command without the repository Verification, the case this Spec changes.

## Acceptance evidence

Success Metric 4 rests on a Run Event Stream that Spec 0438's Run wrote on the droplet, which this Spec did not author; the QA gate cites the event times recorded in the adopted Backlog Entry and in this PRD, and reproduces the shape with the delivered code.

## Rule challenges

- rule: ADR-0159, `docs/adr/0159-verification-runs-past-a-failure-only-when-declared-independent.md`
- imposes: a Task without `verification: independent` stops its Verification at the first failure
- prevents: the repository Verification running on attempt 1 after a declared failure; the one repair seeing a defect of form
- asked: 2026-12-10, techspec
- answer: change — "a minha decisão das 06:15 cobre a emenda. A regra de Marcio de 30/11 diz que ADR que impede o plano antes da fila é emendada na própria Spec, sem nova pergunta. Siga a opção 1 estreita", 2026-12-10 (the Praetor, ai-memory `01a25f3f`, under the maintainer's rules of 2026-11-25 and 2026-11-30)
- effect: Core Features 1 and 3; ADR-0490 amends ADR-0159, and task_01 writes the amendment notice

## Glossary

- not a term: **origin** — a label of the repair prompt, `declared Verification` or `repository Verification`, from terms the glossary already defines.

## Decisions

Autonomous route: no person present; decisions taken from the Praetor's messages of 2026-12-10 06:15 and 06:24 BRT (ai-memory `01a25f39`, `01a25f3f`), the adopted Backlog Entry, and the code read at `cef2f0df`.

1. The repository Verification runs past a declared failure; the declared lines do not. See ADR-0490.
2. The declared break is `TestSettlementChecksRunAfterAFailedCommand`, which asserts that a declared failure skips the repository Verification.
3. One implementation Task and the QA gate; no release.

## Open Questions

None.
