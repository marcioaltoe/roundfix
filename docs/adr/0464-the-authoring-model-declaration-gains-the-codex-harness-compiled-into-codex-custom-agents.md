---
status: accepted
knowledge: true
created_at: 2026-12-08T01:20:00Z
updated_at: 2026-12-08T02:14:00Z
deprecated_at: null
superseded_by: null
---

# The Authoring Model Declaration gains the Codex harness, compiled into Codex custom agents

ADR-0401 supports only the harness `claude` and left the others to a later
decision, so in a repository that works only with Codex nothing holds an
Authoring Phase, a research sweep or a file reading to a declared model. On
2026-12-07 the maintainer asked that such a repository have the authoring
skills ready on equivalent Codex models, without editing a skill, and fixed
the models.

Project Config accepts `skills.authoring.codex` with the entries of `skills.authoring.claude`, the two reading roles only when a measurement proves that a Codex agent file keeps them reading, and installation generates one Codex custom agent for each declared entry, under the subagent name the Claude file of that entry uses.
The authoring skills therefore name one subagent per role, whichever harness
runs the session.
A repository that declares `skills.authoring.codex` and no `skills.authoring.claude` authors only with Codex, and no report recommends the Claude block to it.
The Recommended Authoring Declaration for Codex is `gpt-6.2-sol` at `xhigh` for Idea, PRD and TechSpec, `gpt-6.2-sol` at `high` for Tasks, `gpt-6.1-terra` at `medium` for research and `gpt-6-luna` at `low` for the Reader Subagent.
Each of the four Authoring Phases has the fallback `gpt-6.1-sol` at the effort of its own phase.
On 2026-12-07 the maintainer gave a fallback to every role, in the words
"Autorizar e dar reserva a todos".
The `research` entry and the reader entry accept a fallback in both harnesses, and the Codex recommendation gives each of them `gpt-6.1-sol` at the effort of its own entry.
On the same day the maintainer answered "Sim" to a fallback for them in the Claude recommendation: research falls back to `haiku` at `medium` and the Reader Subagent to `sonnet` at `low`.
Codex gives the model of an agent file precedence over one passed when the agent starts, so each declared Codex fallback is generated as a second agent, named after the agent of its entry with the suffix `-fallback`, and the phase commands name the agent to start.
A Codex agent file is TOML, so its marker is the comment `# roundfix:generated skills.authoring.codex.<key>` on the first line of the file, and the file of a declared fallback carries the key `<key>.fallback`.
`roundfix phase model` and `roundfix phase fallback` take `research` and `reader` besides the four Authoring Phases, and for Codex their line names the agent to start, with no model and no effort, where for Claude Code it prints the model and effort.
Roundfix reads the usage-limit line as Codex writes it too: `You’ve hit your usage limit for <name>` names a model's own limit, and the same line without a name is a limit every model shares.
A limit is a model's own when the model's name contains the limit's name, both compared on their letters and digits only and without letter case.
A fallback of the `research` entry or of the reader entry is recorded in the Phase Record as a fallback entry that names `research` or `reader`, which are not Authoring Phases, and the rule of ADR-0428 covers them: until the Spec ends, every role whose declared model is the limited model starts on its own fallback.
The models of the Claude recommendation stay, and a measurement in use may
correct the Codex values through a later decision.
The Codex harness generates agent files only: the Declared Skill Header stays
a mechanism of Claude Code.
This decision leaves ADR-0402 as it is. The Research Subagent and the Reader Subagent are generated in Codex only with a setting of the agent file that a measurement on the installed Codex proves keeps them from running a command or writing a file; without one, in the maintainer's words "Não gerar no Codex", Codex generates neither and the authors sweep and read the files themselves.
This amends ADR-0401, ADR-0407, ADR-0415, ADR-0427, ADR-0428, ADR-0429 and ADR-0430.

## Considered Options

- **A Project Config key that says "Codex only".** Rejected: the declaration
  already names the harness that authors, and a second key could disagree
  with it.
- **Codex's built-in agents.** Rejected: none runs on the model a repository
  declares for a phase.
- **Other subagent names in Codex.** Rejected: every authoring skill would
  name two subagents per role.
- **A Codex variant of the Recommended Profile.** Left out: the maintainer's
  request is about the skills.
- **Leaving the model out of the Codex agent file and passing it when the
  agent starts.** Rejected: a session that passes none would run the phase on
  its own model.
- **Rewriting the generated file when a phase falls back.** Rejected: it
  changes a file of the checkout during authoring.
- **Reading Codex's line without a name as the declared model's limit.**
  Rejected: the line names no model, and ADR-0427 switches only when the
  limit named is the declared model's.
- **Comparing a limit's name with a model's name character by character.**
  Rejected: Codex prints the name its server gives the limit, which may
  differ from the model identifier in case and punctuation.

## Consequences

- A Codex entry with a fallback has two generated files, and a session starts
  the one that `roundfix phase model` or `roundfix phase fallback` names.
- ADR-0427 rejected a generated fallback subagent for each phase, for Claude
  Code, where the starting call carries the model; that stays so for Claude.
- The root instruction of ADR-0431 keeps its text: it describes a limit of
  Claude Code, and the authoring skills carry the Codex route.
- A repository may declare both harnesses; each is generated and compared on
  its own.
- A fallback entry of the Phase Record may name `research` or `reader`. Phase
  entries and `roundfix phase start` are unchanged, and outside a Spec a
  reading role has no fallback.
- When the name Codex prints is not contained in the declared model's name,
  or Codex prints the line without a name, the role stops as before.
- Installation writes under `.codex/` only inside `.codex/agents/`;
  `roundfix permissions` still writes its Codex rules file under ADR-0444.
