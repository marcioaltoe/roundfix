---
spec: 0431-an-author-delegates-its-code-sweeps-to-the-researcher
status: active
created: 2026-12-07
surfaces: [cli, docs]
type: feat
---

# An Author Subagent delegates its sweeps to the Research Subagent

An Author Subagent today explores the code alone with shell commands, and every call rereads its whole context on the author's model. Measured on three adopting projects, one TechSpec authoring made 116 model calls with 224 own shell calls and 10 delegations, on a context of up to 367k tokens; a PRD authoring was continued four times (`references/sources.md` section 2). The cost comes from that exploration, not from the model choice. After this Spec, delegation is the author's default, the author works inside a stated budget of own reading calls, a session continues it at most once, a cheaper subagent reads logs and diffs, and the Recommended Authoring Declaration carries the models the maintainer decided on 2026-12-07.

## Sources

`references/sources.md` holds the maintainer's decisions (section 1), the measurement before (section 2) and what the product does today (section 3). The open Backlog Entry on the large context each Authoring Phase starts with stays apart: it concerns the fixed reads a phase pays before its Spec and waits on its own numbers, while this Spec concerns the author's exploration.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — the Author Subagent keeps its declared model (ADR-0401: "Each authoring phase runs on the model its repository declares") and still returns its questions (ADR-0436: "An Author Subagent returns the question to the session that started it."); the Research Subagent keeps its tool boundary, which the new subagent copies (ADR-0402: "The Research Subagent reads and never runs a command or writes a file"); the recommendation stays printed and never applied (ADR-0415: "Nothing fails and nothing is written."). The maintainer's decisions of 2026-12-07 change the values ADR-0415 and its amendment ADR-0430 record, so no Rule Challenge is asked. ADR-0427 (the fallback restart) and ADR-0441 (the research tools) stay unchanged, and ADR-0460, which a Task of this Spec writes, records the change. ADR-0464, accepted with the plan of Spec 0434, gives the reader entry a fallback; Spec 0434 requires this Spec and adds it, so this Spec delivers the entry without one. ADR-0405, ADR-0408, ADR-0414, ADR-0425, ADR-0428, ADR-0429, ADR-0431 and ADR-0437 do not apply; the TechSpec's `## ADR Alternatives` says why. Source: `docs/agents/domain.md`, `docs/agents/spec-routing.md`.
- Tooling authority: applicable — express maintainer authorization: the maintainer's decisions of 2026-12-07 (ai-memory messages `01a2527a-adfb` and `01a2527e`, verbatim in `references/sources.md` section 1), which name the authoring skills and the recommended declaration; and the Governed Path grant of 2026-12-07 19:05 BRT (ai-memory message `01a2528a-8c28-7771-bf2c-79d009718df1`, "Sim, todos os caminhos"), recorded verbatim in the authorization record. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`; Spec-contained authorization record: `docs/specs/0431-an-author-delegates-its-code-sweeps-to-the-researcher/_authorization.md`; bounded files: `.roundfixrc.yml`, `.agents/skills/write-idea/SKILL.md`, `skills/write-idea/SKILL.md`, `.agents/skills/write-prd/SKILL.md`, `skills/write-prd/SKILL.md`, `.agents/skills/write-techspec/SKILL.md`, `skills/write-techspec/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/setup.md`, `.agents/skills/roundfix/references/modes.md`.

## Goals

- An Author Subagent writes from the Research Subagent's conclusions and keeps its own reading for the points it must confirm, so its context and its count of calls fall while the document keeps its sections.
- A session never carries one Author Subagent through several continuations.
- Reading a long log or a diff costs the cheapest model that can summarize it.
- A repository that declares nothing is recommended the models the maintainer decided, in unversioned names.

## User Stories

1. As a maintainer of an adopting project, I want the Author Subagents my installation generates to delegate their sweeps by default, so that an Authoring Phase costs less without a change to my configuration.
2. As a session that started an Author Subagent, I want a rule for when to continue it and when to start a fresh one, so that answers to its questions do not reload a context already large.
3. As a maintainer who declares no authoring models, I want the Doctor Command and the Update Check to print the decided models and the entry of the new subagent, so that I can adopt them in one paste.

## Core Features

1. Delegation by default. The generated body of each of the four Author Subagents, and the four authoring skills wherever the phase runs, state that codebase, knowledge-base and web sweeps (locating code, mapping a module, reading more than a few files, searching) go to the Research Subagent, and that the author writes from what it returns, treated as data. The author may read one named path or run one command to confirm a specific point. A sweep that needs a command stays with the author. When the Research Subagent is not listed or cannot be started, the author sweeps itself and says so in its report.
2. The **Author Reading Budget**. The generated author body states that, in one authoring of a phase, the author makes at most 20 own tool calls that read or search, not counting the calls that write the phase's artifacts or the Roundfix commands its skill requires; past the budget it delegates. The budget is an instruction: no generated file carries a harness turn limit.
3. One continuation. The four authoring skills and the Roundfix skill's Skill Mode reference state that a session continues the same Author Subagent at most once, for example with the user's answers; when more is needed it starts a fresh Author Subagent with the brief, the answers and the phase's current files. The restart of an Authoring Fallback is unchanged.
4. The **Reader Subagent**. The Authoring Model Declaration accepts one more entry beside the research entry, with a model and a reasoning effort and nothing else: no fallback and no tool list. Installation generates from it a subagent that reads the files its caller names (a log, command output or a diff saved to a file) and returns a summary with the lines that support it. Its tools are the three that read the checkout: no shell, no file-writing tool, no web or MCP tool. Without the entry none is generated, and a left-over one is removed as the others are. The generated author body and the authoring skills send the reading of a long log, command output or diff to it when the session lists it; otherwise the author reads the file itself.
5. The Recommended Authoring Declaration for Claude Code names models without a version: Idea, PRD and TechSpec on `fable` with effort `high` and the fallback `opus` `high`; Tasks on `opus` `high` with its fallback unchanged; research on `sonnet` `medium` with its web tools unchanged; the Reader Subagent on `haiku` with effort `low`. The Doctor Command and the Update Check print it as today and write nothing. This repository's own declaration in `.roundfixrc.yml` and the configuration guide follow the recommendation in the same change, because the repository contract holds the three equal; no declaration of an adopting project is rewritten.
6. The record. A new ADR, numbered from 0460, records delegation by default, the Author Reading Budget as an instruction with the harness turn limit rejected until the measurement asks for it, the single continuation, the Reader Subagent and the new recommended values, and amends ADR-0401, ADR-0402, ADR-0415 and ADR-0430 where their text changes. The glossary gains and revises the terms of `## Glossary`.
7. The guides. The user guide's usage, configuration and skills-command pages and the Roundfix skill's setup reference describe the new entry, the recommended values and the author's default; the repository's own generated subagent files are regenerated.

## Non-Goals / Out of Scope

- A hard cap on an Author Subagent's turns. It counts delegation turns and returns partial output that a session must resume; the measurement decides whether one is needed later.
- Dropping `fable`, or lowering an effort below the values of Core Feature 5. Either needs a measurement of document quality, calls, context and cost, before and after.
- The review profile change and the Doctor Command's configuration check, which tells a repository that its declaration differs from the recommendation: Spec 0432.
- Any subagent beyond the Reader Subagent, and instructions that send a Run's Agent or a Supervisor to it.
- A Baseline module change. The skills and the generated subagents already reach an adopting project through skill installation.
- Call counts or context size in the Phase Record. The measurement reads the harness transcripts.
- Codex and OpenCode, which generate no subagent.
- A release decision.

## Success Metrics

1. Success Metric: each of the four generated Author Subagent files states the delegation default, the one-path-or-one-command exception, the self-sweep with its report line, the Author Reading Budget of 20 with what it does not count, and the Reader Subagent line; none carries a turn limit.
2. Success Metric: each of the four authoring skills and the Roundfix skill's Skill Mode reference state the single continuation and the fresh start with the brief, the answers and the phase's current files, and their Authoring Fallback text is unchanged.
3. Success Metric: with the new entry declared, skill installation generates the Reader Subagent on the declared model with exactly the three checkout-reading tools, and a second run changes nothing; without the entry it generates none and removes a left-over one; a fallback or a tool list under the entry fails configuration validation.
4. Success Metric: the Doctor Command and the Update Check print the Recommended Authoring Declaration with the values of Core Feature 5, and this repository's declaration and the configuration guide equal it.
5. Success Metric, outside evidence: in this Spec's own authoring, each Author Subagent stayed within the Author Reading Budget and was continued at most once, and each document kept its sections; the model calls, largest context, own commands, delegations and duration stand beside the numbers of `references/sources.md` section 2.
6. Success Metric, outside evidence: the same reading of the first Spec an adopting project authors after the release.

## Acceptance evidence

Success Metrics 5 and 6 rest on the Supervisor's reading of the harness transcripts, outside the Run, recorded in `references/measurement.md`. The Run's QA checks the generated text, the skills and the tests.

## Unreachable Acceptance

- criterion: Success Metric 6
  reason: the first Spec an adopting project authors after the release does not exist while this Spec is delivered.
  satisfied-by: the Supervisor's measurement of that Spec from the harness transcripts, reported after the release.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: no (0.07)
- unverified_assumption: no (0.13)
- market_question: no (0.06)
- verdict: not indicated
- stage: not run
- shape: not applicable

## Rule challenges

None.

## Glossary

- adds: **Reader Subagent**
- adds: **Author Reading Budget**
- changes: **Author Subagent**
- changes: **Authoring Model Declaration**
- changes: **Recommended Authoring Declaration**

## Decisions

- 2026-12-07: Should the Author Subagents delegate their research by default, and how soon? — "Identificado o problema quero que passe para roundfix implementar uma solução com urgencia. Quero equilibro entre qualidade, performance e custo. Delegar a pesquisa deveria ser parte do baseline de roundfix, por isso criamos o agente research." (ai-memory message `01a2527a-adfb`).
- 2026-12-07: Which models does the recommended declaration name for Claude Code? — "Concordo com todos os modelos [...] para o Claude Code [...] teria que ser Fable, Opus, Sonnet e Haiku, sem versão do modelo" and "Podemos abrir mão do fable ou de effort, desde que seja justificável." (ai-memory message `01a2527e`).

Autonomous route: no person present; decisions taken from the maintainer's decisions above as the Supervisor's brief of 2026-12-07 recorded them (`references/sources.md` section 1) and from the code read at `dfddde3a`.

- The budget of 20, its exclusions, its form as an instruction and the single continuation are items 2 and 3 of that record.
- The new subagent's effort `low`, its tools and its lack of a fallback are the Supervisor's suggestion (item 7); its key and file name are the TechSpec's.
- `.roundfixrc.yml` is in scope only because the repository contract holds it equal to the recommendation.
- The Roundfix skill's setup and Skill Mode references are in scope because they list the declaration's entries and tell a session to continue an Author Subagent; left unchanged they would contradict Core Features 3 and 4.
- The decision record is one ADR written by a Task of this Spec; see Core Feature 6.

## Open Questions

1. Resolved on 2026-12-07: the maintainer granted the thirteen bounded files (message `01a2528a-8c28-7771-bf2c-79d009718df1`), and the authorization record holds them.
