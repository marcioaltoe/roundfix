# Sources — Spec 0431

No person was present at authoring. The Supervisor session relayed every decision below in its brief of 2026-12-07; the ai-memory messages hold the originals.

## 1. The maintainer's decisions

Message `01a2527a-adfb` (2026-12-07 19:03 BRT, routed by the Praetor), verbatim:

> Identificado o problema quero que passe para roundfix implementar uma solução com urgencia. Quero equilibro entre qualidade, performance e custo. Delegar a pesquisa deveria ser parte do baseline de roundfix, por isso criamos o agente research.

Message `01a2527e` (2026-12-07 18:52 BRT as the Supervisor relayed it; it complements the one above), verbatim excerpts:

> Concordo com todos os modelos [...] para o Claude Code [...] teria que ser Fable, Opus, Sonnet e Haiku, sem versão do modelo

> Podemos abrir mão do fable ou de effort, desde que seja justificável.

Message `01a2527a-5f3f` (2026-12-07 19:00 BRT) put the delegation rule in force for this Spec's own authoring.

What the Supervisor recorded from them:

1. Delegation is the default of the generated Author Subagents and of the four authoring skills, in every project that installs them. The author may still read one named path or run one command to confirm a point. With no Research Subagent to start, the author sweeps itself and says so.
2. The generated author body states a budget of at most 20 own tool calls for reading and searching, not counting the phase's artifacts and the Roundfix commands the skill requires. It is an instruction, not a `maxTurns` cap: that cap counts delegation turns too and returns partial output the session then resumes.
3. The session continues the same Author Subagent at most once, then starts a fresh one with the brief, the answers and the phase's current files. The restart after a usage limit is unchanged.
4. The recommended declaration for Claude Code, in unversioned names: Idea, PRD and TechSpec on `fable`, effort `high`, fallback `opus` `high`; Tasks on `opus` `high`; research on `sonnet` `medium`; a new generated subagent that reads logs and diffs on `haiku`, read-only as the researcher. `xhigh` only where a gain was measured. Dropping `fable` or lowering an effort needs a measurement (document quality, calls, context, cost, before and after).
5. Measurement: before is section 2; after is this Spec's own authoring and the first Spec a project authors after the release, read by the Supervisor from the harness transcripts and recorded in `references/measurement.md`.
6. The review profile change and the doctor configuration check belong to Spec 0432.
7. The Supervisor suggested the key `reader`, the name `roundfix-reader`, effort `low`, the tools `Read`, `Grep` and `Glob`, and no fallback for the new subagent.

## 2. The measurement before (the Praetor, message `01a25279`, 2026-12-07 18:59 BRT)

Read from the harness transcripts of three adopting projects, which the Praetor's message names.

| project | Author Subagent | model calls | own shell calls | delegations | largest context | duration | continuations |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A | TechSpec (its Spec 0138) | 116 | 224 | 10 | 367k tokens | 43 min | not reported |
| B | TechSpec (its Spec 0178) | 72 | 68 | 3 | 360k tokens | 26 min | 0 |
| B | PRD (its Spec 0178) | 31 | not reported | not reported | 287k tokens | not reported | 4 |
| C | PRD and TechSpec (its Specs 0049, 0050) | not reported | not reported | not reported | above 200k tokens | not reported | several |

The Praetor's reading: the cost comes from the author exploring the code alone with shell commands, each call rereading 300k tokens or more on the author's model, and not from the model choice.

## 3. What the product does today (read at `dfddde3a`)

- `skills/authoring.go` generates the subagent files, for Claude Code only. The author body has four numbered items; the third sends sweeps to `roundfix-researcher` only "when this session lists" it and states no budget. No `maxTurns` is written.
- The four authoring skills carry the sentence "When it returns questions, ask the user and continue it with the answers." and no limit on continuing.
- `internal/config/authoring_recommendation.go` holds the Recommended Authoring Declaration: `idea` on `fable` `xhigh` with fallback `opus` `xhigh`; `prd` and `techspec` on `fable` `high` with fallback `opus` `xhigh`; `tasks` on `opus` `high` with fallback `sonnet` `high`; `research` on `sonnet` `medium` with `tools: [WebSearch, WebFetch]`. `roundfix doctor` and `roundfix update check` print it and write nothing. A repository contract test holds this repository's `.roundfixrc.yml` and `docs/user-guide/configuration.md` equal to it.
- `speccheck.GovernedPath` governs `.roundfixrc.yml`, every path under `.agents/skills/` and each `skills/<name>/SKILL.md`. It does not govern `.claude/agents/`, `skills/authoring.go`, `skills/testdata/`, `CONTEXT.md`, `docs/adr/` or `docs/user-guide/`.
- The Phase Record holds the phase, the Spec, the model, the runner and the session id, and no call count or context size.
- The open Backlog Entry `docs/backlog/2026-11-16-a-new-session-and-each-authoring-phase-start-with-a-large-context.md` concerns the fixed reads each phase pays before its Spec, and waits on per-phase numbers.
