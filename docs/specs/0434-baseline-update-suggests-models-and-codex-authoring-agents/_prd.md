---
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: active
created: 2026-12-07
surfaces: [cli, docs]
type: feat
---

# The Baseline update suggests the recommended models, and a repository that authors only with Codex gets Codex authoring agents

A maintainer who applies the Baseline update in a repository is not told that the models, efforts and fallbacks of its Project Config drifted from what Roundfix recommends, and a repository that works only with Codex cannot hold its Authoring Phases to a declared model, because the **Authoring Model Declaration** accepts only Claude. This Spec makes `roundfix baseline update` show each difference with the command or the block that adopts it, without writing anything, and it adds the Codex harness to the declaration, so that the **Author Subagent** of each phase, the **Research Subagent** and the Reader Subagent are generated as Codex agents on the models the maintainer fixed. It is delivered after Specs 0431 and 0432, whose reader entry and Doctor comparison it extends. Neither is delivered when this plan is written: the Task Graph's `requires` names Specs 0431, 0432 and 0433, so the Run of this Spec starts only after the reader entry of Spec 0431 and the comparison of ADR-0462, which Spec 0432 delivers, are delivered.

What exists and what is new:

| Subject | Today | This Spec |
| --- | --- | --- |
| Profiles: model, effort and fallback | `roundfix profiles check`, a Doctor count and the Update Check name each differing profile with its adopt command | The same items in `roundfix baseline update` |
| Authoring block not declared | Doctor, the Update Check and skill installation print the recommended Claude block | A repository that declares the Codex harness is no longer told to add the Claude block; `roundfix baseline update` prints the advice too |
| Authoring block declared and different | Doctor names each phase and field, for Claude only (Spec 0432) | The same items in `roundfix baseline update` with the block that adopts them, for both harnesses |
| Codex harness of the declaration | Refused by name | Declared, recommended, generated and compared |

## Project Constraints

- Identifier strategy: not applicable — the work adds no identifier, record or stored entity; it adds one configuration section, generated files and a report. Source: `docs/agents/spec-routing.md`.
- Authentication and HTTP: not applicable — Roundfix is a local command-line tool, and the comparison reads local configuration and opens no connection. Source: `docs/agents/specific-repository.md`.
- Active ADR obligations: applicable — the work stays inside ADR-0402, ADR-0416 and ADR-0462, quoted where the Core Features rely on them, and this Spec adds ADR-0464 and ADR-0465, which amend ADR-0401, ADR-0407, ADR-0415, ADR-0427, ADR-0428, ADR-0429, ADR-0430 and ADR-0181. ADR-0371, ADR-0430, ADR-0431 and ADR-0441 also apply: the `--update` Skill Mode still shows and applies the update, the fallbacks and the research tools of the Claude recommendation stay, and the root instruction about the Author Subagent keeps its text. The Recommended Profile keeps every selection. Source: `docs/agents/domain.md`. ADR-0425 also applies: `roundfix phase start` keeps the model the session passes. ADR-0407, ADR-0428 and ADR-0429 apply and are amended where the phase commands change: the commands also answer for the `research` entry and the reader entry and for Codex, Roundfix also reads the limit line Codex writes, and a fallback entry of the Phase Record may name a reading role, which keeps its fallback until the Spec ends as a phase does; phase entries and `roundfix phase start` keep their contract. ADR-0405, ADR-0408, ADR-0414 and ADR-0444 do not apply: the Spec installs no user-level copy, writes no Declared Skill Header for Codex, marks no session boundary and writes no harness permission file; the Codex rules file of ADR-0444 stays with `roundfix permissions`. ADR-0410, ADR-0418 and ADR-0420, which cite ADR-0407, do not apply either: the status view, the model a phase entry holds and the corrections record are unchanged.
- Tooling authority: applicable — protected tooling mutation proposed: six owned skills, which are plugin declarations. This repository's Project Config, every Baseline asset, every harness permission file and every historically bounded test file stay untouched. express maintainer authorization: granted 2026-12-07 in the maintainer's decision 01a25342-e389, quoted in the operative record, which the Supervisor writes. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0434-baseline-update-suggests-models-and-codex-authoring-agents/_authorization.md`; bounded files: `.agents/skills/write-idea/SKILL.md`, `skills/write-idea/SKILL.md`, `.agents/skills/write-prd/SKILL.md`, `skills/write-prd/SKILL.md`, `.agents/skills/write-techspec/SKILL.md`, `skills/write-techspec/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/modes.md`, `.agents/skills/roundfix/references/setup.md`, `.agents/skills/roundfix/references/phase.md`, `.agents/skills/roundfix/references/baseline.md`, `.agents/skills/setup-context-driven/SKILL.md`, `skills/setup-context-driven/SKILL.md`.

## Goals

- A person who applies the Baseline update sees every profile and every authoring field that differs from the recommendation, with what adopts it.
- The comparison never writes: a repository's models change only by its maintainer's decision.
- A repository that declares only the Codex harness gets its Author Subagents as Codex agents on the recommended Codex models, and its Research Subagent and Reader Subagent when a Codex agent file is proven to keep them reading, without editing a skill.
- Every report about the declaration treats each declared harness on its own and never recommends Claude to a repository that authors only with Codex.
- The Claude declaration, its generated files and the models of its recommendation keep every value; the recommendation gains only the fallbacks of the research and reader entries.

## User Stories

1. As a maintainer applying the Baseline update, I want to see each model, effort and fallback of my Project Config that differs from the recommendation, with the command or the block that adopts it, so that I decide the update at that moment.
2. As a maintainer, I want that comparison to write nothing, so that the authoring models of a repository change only when I decide.
3. As a maintainer of a repository that works only with Codex, I want to declare the Codex harness and get the Author Subagents, and the Research Subagent and the Reader Subagent when Codex can keep them reading, on the recommended Codex models, so that authoring runs on declared models without anyone editing a skill.
4. As an Agent in a Codex session, I want the authoring skills and the phase commands to name the Codex subagent, model and fallback of a phase, so that I hand the phase over as a Claude session does.

## Core Features

1. The comparison. Whenever `roundfix baseline update` runs in a repository, it compares the effective Agent Selection Profiles with the Recommended Profile, and each declared harness of the Authoring Model Declaration with the **Recommended Authoring Declaration** of that harness: the model, the reasoning effort and the fallback. ADR-0465: "`roundfix baseline update` shows each Agent Selection Profile and each field of the Authoring Model Declaration that differs from the recommendation, with both values and the command or the block that adopts it."
2. What it shows. A profile that differs appears as the Update Check reports it, a Profile Deviation included, with its adopt command. An authoring difference names the harness, the entry and the field with the declared and the recommended value, names as not declared an entry or a fallback the recommendation has and the declaration leaves out, and is followed by the block that adopts it and the next step: edit the declaration and install the skills again. The research tools are not compared. ADR-0462: "Comparing the research tools." With nothing to adopt, one line says so.
3. Where and at what cost. The comparison appears in the preview and in the result of the command, in the human and in the machine-readable output. ADR-0465: "The comparison writes nothing and changes neither the Baseline plan, its confirmation nor the exit code." Project Config and User Config keep every byte.
4. The skills that apply the update. The Roundfix skill's `--update` Skill Mode shows each difference once and asks once which profile adopt command to run. ADR-0416: "The `--update` Skill Mode offers the commands, never runs them unasked." For an authoring difference it shows the block and leaves the file to the person. The skill that adopts and updates the Baseline shows what the command printed and never writes Project Config.
5. The Update Check keeps its report: differing profiles, and the advice for a repository that declares no authoring block. It names no difference of a declared block. ADR-0462: "The same report in the Update Check."
6. The Codex harness. Project Config accepts the Authoring Model Declaration for the harness `codex` with the entries `idea`, `prd`, `techspec` and `tasks`, and with `research` and the reader entry when the first Task proves a reading setting; each has a model, a reasoning effort and an optional fallback. Without that setting, a `research` or reader entry under the Codex harness is refused by name. The `research` entry and the reader entry accept a fallback in the Claude harness too. A tool list under the Codex research entry is refused by name, because a Codex agent file carries none. Every other harness name is still refused by name. ADR-0464: "Project Config accepts `skills.authoring.codex` with the entries of `skills.authoring.claude`, the two reading roles only when a measurement proves that a Codex agent file keeps them reading, and installation generates one Codex custom agent for each declared entry, under the subagent name the Claude file of that entry uses."
7. The recommendations. For Codex, from the maintainer's decision 01a25331-146c, ADR-0464: "Each of the four Authoring Phases has the fallback `gpt-6.1-sol` at the effort of its own phase." For the two reading entries, when they are generated, ADR-0464: "the Codex recommendation gives each of them `gpt-6.1-sol` at the effort of its own entry". For Claude, from the maintainer's decision 01a25356-2d1c, the models stay and research gains the fallback `haiku` / `medium` and the reader entry the fallback `sonnet` / `low`.

   | Entry | Model and effort | Fallback |
   | --- | --- | --- |
   | `idea`, `prd`, `techspec` | `gpt-6.2-sol` / `xhigh` | `gpt-6.1-sol` / `xhigh` |
   | `tasks` | `gpt-6.2-sol` / `high` | `gpt-6.1-sol` / `high` |
   | `research` | `gpt-6.1-terra` / `medium` | `gpt-6.1-sol` / `medium` |
   | reader | `gpt-6-luna` / `low` | `gpt-6.1-sol` / `low` |

8. Generation. Skill installation for a project, and the skills stage of `roundfix baseline update`, generate one Codex custom agent for each declared Codex entry and one for each fallback it declares, in the folder where Codex reads a project's agents, with the declared model and effort, the role instructions of the Claude file of that entry and the generated marker. A second run changes nothing, an entry that is no longer declared loses its file, and a file without the marker is neither overwritten nor removed. ADR-0401: "Generated files carry a marker." A Codex agent file is TOML, so its marker is a comment on its first line, and the file of a fallback carries the key of its entry followed by `.fallback` (ADR-0464, amending ADR-0401). A repository that declares only the Claude harness gets the bytes it gets today, and one that declares both gets both sets.
9. The reading boundary. ADR-0402 binds the Codex Research Subagent and Reader Subagent as it binds the Claude ones and keeps its text. ADR-0402: "The Research Subagent reads and never runs a command or writes a file". The first Task measures, on the installed Codex, that a session lists a generated agent and starts it on the model of its file, and which setting of an agent file keeps a reading agent from running a command or writing a file. A setting counts only when it takes the capability away and does not merely instruct the agent: the record names, for each of the two clauses, never runs a command and never writes a file, the key of the agent file that enforces it and the command that proved it, with the agent told to do both. When the first Task finds such a setting it ends without completing; the Supervisor sends the record to the Praetor to check against ADR-0402 and writes the answer under `## Decisions`. Only after a check that confirms the setting does the second Task generate the two reading agents with it. Without a setting, or with a check that refuses it, Codex generates neither and the authors of a Codex session sweep and read the files themselves (the maintainer's decision 01a25356-2d1c).
10. The phase commands. The commands that print a phase's model and its fallback answer for the harness of the session that asks: in a Codex session they print the model, the effort and the fallback of the Codex declaration. When a usage limit ends a Codex Author Subagent, the phase restarts on the declared fallback and nobody edits a file. The commands answer for the `research` entry and the reader entry too, in both harnesses, so that a sweep or a reading restarts on its declared fallback. In Codex the line names the agent to start, the fallback agent after a limit, because the agent file holds the model. Roundfix reads the usage-limit line as Codex writes it: a line that names a limit is a model's own limit, and the line without a name is a limit every model shares, which switches nothing. A fallback of a reading role is recorded as a phase's is and holds until the Spec ends. ADR-0464 amends ADR-0407, ADR-0427, ADR-0428 and ADR-0429 for these changes.
11. The skills. The four authoring skills and the Roundfix skill's references state, where a Codex session differs from a Claude one, how it starts the phase's Author Subagent and how it switches to the fallback; they name the same subagents and no model. An adopter edits no skill to author with Codex.
12. The reports. Doctor, the Update Check and skill installation report the declaration of each declared harness: applied or not, and in Doctor each field that differs, as ADR-0462 decided for Claude. ADR-0464: "A repository that declares `skills.authoring.codex` and no `skills.authoring.claude` authors only with Codex, and no report recommends the Claude block to it." For a repository that declares no harness, the advice keeps the Claude block and adds that a repository that authors only with Codex declares the Codex harness, naming the key and the guide that holds its block.
13. The documentation. The configuration guide holds both recommended blocks; the model reference document gains the Codex equivalence of each authoring role, with its date and the decision it comes from; the guides of the Baseline update, the Doctor Command and skill installation describe the comparison and the Codex agents; the glossary's definitions of the four terms this Spec changes say that they exist per harness.

## User Experience

`roundfix baseline update` gains one block in its preview and in its result. The wording below shows the content; the TechSpec fixes the exact text.

```text
Model recommendations (nothing is written):
  profile docs (project): configured codex / gpt-6-luna / high, recommended codex / gpt-6.1-terra / high
    adopt: roundfix profiles check --apply --scope project
  authoring codex: prd.effort high, recommended xhigh; tasks.fallback not declared, recommended gpt-6.1-sol / high
    adopt: replace skills.authoring.codex in .roundfixrc.yml with the block below, then run roundfix skills install --target project
    <the recommended block>
```

- A repository whose profiles and declarations equal the recommendation sees one line: nothing to adopt.
- A repository that declares only the Codex harness never sees the Claude block.
- The preview, the confirmation and the exit code are those of the same update without the block.

## Non-Goals / Out of Scope

- Writing Project Config or User Config, and a command that applies the authoring block.
- Changing the models of the Claude recommendation, the Claude generated files or this repository's own Project Config; this repository does not declare the Codex harness.
- A difference of a declared authoring block in the Update Check, at session start or in the skills check.
- A key or a record that silences an authoring difference.
- A Codex variant of the Recommended Profile, or Codex-only fallbacks for profiles. A machine limits the runtimes of its Runs through its own configuration.
- The OpenCode harness and any other.
- A Declared Skill Header for Codex, user-level Codex agents, and any Codex configuration or permission file.
- The root instruction of ADR-0431 and every Baseline module.
- A tool list for the Codex research entry and for the reader entry.
- Measuring the Codex models in use and correcting the map.

## Success Metrics

1. Success Metric: in a repository where one profile and one authoring field differ from the recommendation, `roundfix baseline update` names exactly those two, each with both values and what adopts it; Project Config has the same bytes afterwards, and the plan and the exit code equal those of the same repository without the differences. With no difference it prints the single line.
2. Success Metric: with the recommended Codex block declared, skill installation generates one Codex agent for each declared entry and one for each declared fallback, with the models and efforts of Core Feature 7, and no Claude agent: twelve files with a proven reading setting, eight without; a second run changes nothing; removing the `tasks` entry removes only its two files; a repository that declares only the Claude harness gets the bytes it got before.
3. Success Metric: in a repository that declares only the Codex harness, Doctor, the Update Check and `roundfix baseline update` print no Claude block and report no missing declaration; after one Codex field is changed, Doctor and `roundfix baseline update` name exactly that field.
4. Success Metric: in that repository, the phase commands asked from a Codex session print `gpt-6.2-sol` at `xhigh` for the PRD and `gpt-6.1-sol` at `xhigh` as its fallback.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: no (0.20)
- unverified_assumption: no (0.23)
- market_question: no (0.09)
- verdict: not indicated
- stage: not run
- shape: not applicable

## Rule challenges

None.

## Glossary

- changes: **Authoring Model Declaration**
- changes: **Recommended Authoring Declaration**
- changes: **Author Subagent**
- changes: **Research Subagent**

## Decisions

- 2026-12-07: What does the Baseline update do with the models of a project, and what does a project that uses only Codex get? — "Para o roundfix, quero que quando estiver aplicando a atualização de baseline nos projetos ele valide os modelos no arquivo .roundfixrc.yml e se estiverem diferentes do recomendado que sugira a atualização. PAra o caso de um perfil de uso somente da openai/codex, deixar o uso das skills prontas para modelos equivalentes no codex." (the maintainer's decision 01a2532e-ea73). Its scope: the comparison covers models and efforts of the profiles and of the authoring declaration, suggests and never writes; the plan says what Spec 0432 and the Update Check already cover; the Governed Paths are requested in the plan.
- 2026-12-07: Which Codex models are equivalent? — Idea, PRD and TechSpec on `gpt-6.2-sol` at `xhigh`; Tasks on `gpt-6.2-sol` at `high`; the researcher on `gpt-6.1-terra` at `medium`; the reader on `gpt-6-luna` at `low`; fallbacks on `gpt-6.1-sol` at the effort of each role. The Claude authoring models do not change, and a later measurement in use may correct the map (the maintainer's decision 01a25331-146c).

- 2026-12-07: Do the research and reader entries get a fallback, and are the Governed Paths of the plan granted? — "Autorizar e dar reserva a todos" (the maintainer's decision 01a25342-e389, answering the request 01a2533e). Its scope: the `research` entry and the reader entry also accept a fallback, in both harnesses; the Codex recommendation gives research `gpt-6.1-sol` at `medium` and the reader `gpt-6.1-sol` at `low`; the Claude recommendation keeps its values; every Governed Path the plan requested is granted; and this repository's Project Config, the Baseline assets, the Makefile, the CI workflows and `go.mod` stay out of scope.
- 2026-12-07: Does the Claude recommendation also give the `research` entry and the reader entry a fallback? — "Sim" (the maintainer's decision 01a25356-2d1c, answering the request 01a2534f). Its scope: the Claude Recommended Authoring Declaration gains research `sonnet` at `medium` with the fallback `haiku` at `medium`, and the reader `haiku` at `low` with the fallback `sonnet` at `low`; the main Claude authoring models do not change.
- 2026-12-07: What does Codex get when no setting of an agent file keeps a reading agent from running a command or writing a file? — "Não gerar no Codex" (the maintainer's decision 01a25356-2d1c, answering the request 01a2534f). Its scope: when the first Task proves no such setting, Codex generates no Research Subagent and no Reader Subagent and the authors sweep themselves, and ADR-0402 stays as it is; when it proves one, both are generated with it and the Supervisor tells the Praetor.
- delegated: 2026-12-07, prd
  - question: Does the Update Check also name a difference of a declared authoring block?
  - options: no, the Update Check keeps its report; yes, it names each difference
  - adopted: no, the Update Check keeps its report — a session runs it before its first task, an authoring difference has no pin, and ADR-0462 already rejected it
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-07, prd
  - question: Does a repository that authors only with Codex also get Codex-only fallbacks in its profiles?
  - options: no, out of scope; a Codex variant of the Recommended Profile
  - adopted: no, out of scope — the maintainer's decision speaks of the skills, and a machine limits the runtimes of its Runs through its own configuration
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-07, prd
  - question: Is the root instruction of ADR-0431 reworded to name the Codex agents?
  - options: no, the skills carry the Codex route; yes, the Baseline clause names both harnesses
  - adopted: no, the skills carry the Codex route — the instruction describes a limit of Claude Code, and a reworded Baseline clause reaches every adopter
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-07, prd
  - question: Does this repository declare the Codex harness for itself?
  - options: no; yes, with the recommended Codex block
  - adopted: no — its Project Config changes only by the maintainer's decision
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-07, prd
  - question: Who measures the Codex agent files, and when?
  - options: the first Task of the Build Order, as a characterization; the TechSpec author, before the design
  - adopted: the first Task of the Build Order, as a characterization — the proof needs a live Codex session, and a result that breaks ADR-0402 goes back to the maintainer as a Rule Challenge instead of being decided
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-07, techspec
  - question: Does the Codex harness take the generated fallback agent that ADR-0427 rejected?
  - options: yes, for Codex only, a declared Codex fallback is a second generated agent; no, the session passes the fallback model at the start, as for Claude
  - adopted: yes, for Codex only — the maintainer's decisions 01a25331-146c and 01a25342-e389 give every Codex role a fallback, and in Codex the model of the agent file wins over a model passed at the start
  - under: Project Config
  - answer: none yet

Autonomous route: no person present; decisions taken from the maintainer's decisions 01a2532e-ea73 and 01a25331-146c of 2026-12-07 and the Supervisor's brief of the same day.

Settled from those sources: a repository says that it authors only with Codex by declaring the Codex harness and not the Claude one, the smallest form the brief names; the comparison lives in `roundfix baseline update`, the command the decision's words name, and in the skills that run it.

See ADR-0464 and ADR-0465. The maintainer's decisions ask for these changes, so the amendments of ADR-0401, ADR-0407, ADR-0415, ADR-0427, ADR-0428, ADR-0429, ADR-0430 and ADR-0181 were not put as Rule Challenges. The amendments of ADR-0407, ADR-0428 and ADR-0429 follow from the decisions 01a25331-146c and 01a25342-e389: a fallback for the `research` entry and the reader entry needs the phase commands and the Phase Record to carry it, and a Codex fallback needs Roundfix to read the limit line Codex writes and to name the Codex agent to start.

Corrected on the Praetor's review 01a25369-673e of 2026-12-07, which decided nothing new: ADR-0464 names every decision it amends, ADR-0407, ADR-0428 and ADR-0429 included; it fixes the marker of a Codex agent file; a reading setting waits for the Praetor's check before the reading agents are generated; and the plan states that `requires` makes the Run wait for Specs 0431, 0432 and 0433.

- 2026-12-10: Does the Codex premise of Build Order step 1 hold? — No. The Supervisor measured it on codex-cli 0.174.0 outside the Agent sandbox (`docs/references/model-selection.md` → Codex agent files): a file under `.codex/agents/` is not an agent and a hyphenated name is refused. By the maintainer's decision of 2026-12-10 16:00 BRT (ai-memory `01a26150`), relayed by the Praetor, the measurement is recorded and this plan is rewritten before the Spec is queued again, with the Claude part and the recommendation only or with another Codex design; the Spec 0436 stays behind it until the new plan says otherwise.

## Open Questions

None.

Closed on 2026-12-07 and recorded under `## Decisions`: the Claude fallback of the research and reader entries, the Codex reading agents without a proven setting, the generated fallback agent of ADR-0427 for Codex, the Update Check, the fallback of the research and reader entries, the profiles of a repository that authors only with Codex, the root instruction of ADR-0431, this repository's own declaration, who measures the Codex agent files, and the grant of the Governed Paths.
