---
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: active
created: 2026-12-07
surfaces: [cli, docs]
type: feat
---

# Every adopting repository gets its authoring agents for Claude Code and for Codex, and the Baseline update suggests the recommended models

A maintainer who wants a project to work with Codex as the session that authors, as it works with Claude Code, cannot have it today: the **Authoring Model Declaration** accepts only Claude, so a Codex session holds no Authoring Phase to a declared model, and a repository that declares nothing gets no **Author Subagent** at all. A maintainer who applies the Baseline update is also not told that the models, efforts and fallbacks of the Project Config drifted from what Roundfix recommends. This Spec makes skill installation generate, in every adopting repository and from one source, the Claude Code subagents and one **Codex Role** for each of them, each harness on its declared block or else on the **Recommended Authoring Declaration** of the installed Roundfix. The authoring skills choose by the harness they run in. `roundfix baseline update` shows each model, effort and fallback that differs from the recommendation, with what adopts it, and writes nothing.

This PRD replaces the plan of 2026-12-07, which gave Codex agents only to a repository that authors with Codex alone and rested on a premise a measurement refuted on 2026-12-10. The maintainer's decisions of 2026-12-11, under `## Decisions`, fix the new shape. Specs 0431, 0432 and 0433, which the first plan waited for, are delivered. This Spec is delivered after Specs 0451 and 0450, which change the skill installation and the skills this Spec changes again, so its Task Graph names both in `requires`. Spec 0436 stays behind this Spec.

What exists and what is new:

| Subject | Today | This Spec |
| --- | --- | --- |
| Authoring agents for Claude Code | Generated only from a declared Claude block | Generated in every repository; without a block, on the Claude recommendation |
| Authoring agents for Codex | None; the Codex harness is refused by name | Codex Roles in every repository, on a declared Codex block or on the Codex recommendation |
| A harness with no block | Doctor and the Update Check warn and print a block to add | No warning; each report says that the harness follows the recommendation |
| A declared block that differs | Doctor names each phase and field, for Claude only | The same in `roundfix baseline update`, with the block that adopts it, for both harnesses |
| Profiles: model, effort and fallback | `roundfix profiles check`, a Doctor count and the Update Check name each differing profile | The same items in `roundfix baseline update` |
| Fallback of the `research` and reader entries | Refused by name | Accepted in both harnesses and part of each recommendation |
| Whether Codex trusts the folder | Not read | Doctor warns when the repository holds Codex Roles and the folder is not trusted |

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. A Codex Role is known by a name derived from the subagent name installation already generates, and a harness by its key in Project Config. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work changes what local commands write and report, and Doctor reads one fact of a local configuration file. No endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — the Spec changes five accepted decisions, each by the maintainer's decisions of 2026-12-11 recorded under `## Decisions`, and stays inside the others. ADR-0499 and ADR-0500 record the changes and are written with this PRD as `proposed`; a Task of this Spec accepts them and marks each changed decision through the lifecycle of `docs/agents/docs-layout.md`. It changes ADR-0401: "Nothing is declared by default, and a repository that declares nothing keeps every byte Roundfix writes today." It changes ADR-0415, under which, with no declared block, "the Doctor Command and the Update Check warn and print the Recommended Authoring Declaration". It changes ADR-0464 in two places: a generated Codex agent no longer goes "under the subagent name the Claude file of that entry uses", and no repository "authors only with Codex, and no report recommends the Claude block to it". It changes the list of ADR-0447, which names "the generated Author and Research Subagents" among the files a Roundfix update changes in an adopter and gains the Codex Roles. It changes one consequence of ADR-0444 for Codex, under which a person trusts the folder "and Roundfix cannot read that state": Doctor reads it. It stays inside ADR-0465, ADR-0462, ADR-0416 and ADR-0402, quoted where the Core Features rely on them. It keeps ADR-0493, under which installation and the Baseline update "write the entry only when Project Config declares `skills.authoring.claude`", and ADR-0494: "Codex gives its pre-tool hook no identity of the calling agent, so Codex and OpenCode keep the written rule." It keeps the root instruction of ADR-0431: "The statement says it does not apply to Codex or OpenCode, so `AGENTS.md` stays the one instruction file and `CLAUDE.md` its link." The changes ADR-0464 made to ADR-0407, ADR-0427, ADR-0428, ADR-0429 and ADR-0430 stand: the phase commands answer for the reading roles and for Codex, and every role may declare a fallback. One of them rests on a premise nobody measured, that in Codex the model of a role's file wins over a model passed when the role starts, so the TechSpec settles how a Codex fallback starts after the measurement of Core Feature 9. ADR-0371, ADR-0441, ADR-0425, ADR-0405, ADR-0408 and ADR-0460 also apply and keep their text: the `--update` Skill Mode still shows and applies the update, the research tools of the Claude recommendation stay, `roundfix phase start` keeps the model the session passes, no user-level copy is installed, the Declared Skill Header keeps its rules, and the Author Subagent keeps its reading budget. It stays inside ADR-0181, as ADR-0465 amended it: the comparison runs where a person runs the Baseline update, and ADR-0181: "It is read-only and offline." ADR-0293, ADR-0410, ADR-0414, ADR-0418, ADR-0420 and ADR-0446 do not apply, and each is accounted for only because it cites, or is cited by, an ADR listed here: ADR-0293 decides the access mode of an Agent Session of a Run, which this Spec does not change, and ADR-0500 names it only because it too left the user's Codex configuration unedited; ADR-0410 decides the status view of the Follow-up Command, which this Spec does not change; ADR-0414 decides when a Supervisor session ends, which this Spec does not change; ADR-0418 decides what a phase entry holds, which this Spec does not change, because what `roundfix phase start` records for a Codex session is a Non-Goal; ADR-0420 decides where the corrections record lives, which this Spec does not change; and ADR-0446 decides how `roundfix permissions` writes a Harness Permission File, which this Spec does not write. Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: applicable — protected tooling mutation proposed: 17 files of six owned skills, which are plugin declarations. The generated role files and subagent files match no Governed Path. This repository's Project Config, every Baseline asset, every Harness Permission File and the user's Codex configuration stay untouched. The authorization is proposed; the maintainer's grant is requested by the Supervisor before the Spec is queued, and until it is given the record authorizes nothing. The grant of 2026-12-07, in the maintainer's decision 01a25342-e389, covered the first plan only, and the decision 01a2672f of 2026-12-11 asks that the rewritten plan's protected paths be entered and granted again. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0434-baseline-update-suggests-models-and-codex-authoring-agents/_authorization.md`; bounded files: `.agents/skills/write-idea/SKILL.md`, `skills/write-idea/SKILL.md`, `.agents/skills/write-prd/SKILL.md`, `skills/write-prd/SKILL.md`, `.agents/skills/write-techspec/SKILL.md`, `skills/write-techspec/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/modes.md`, `.agents/skills/roundfix/references/setup.md`, `.agents/skills/roundfix/references/phase.md`, `.agents/skills/roundfix/references/baseline.md`, `.agents/skills/roundfix/references/release.md`, `.agents/skills/setup-context-driven/SKILL.md`, `skills/setup-context-driven/SKILL.md`.

## Goals

- Every adopting repository holds, after one skill installation or Baseline update, the authoring agents of Claude Code and of Codex, with no edit of its Project Config.
- A Codex session in a trusted folder hands each Authoring Phase to its Codex Role on the declared or recommended model, as a Claude Code session hands it to its subagent.
- A block a repository declares is generated exactly as declared, and Roundfix never changes it.
- Everything Roundfix generates for Codex is inside the repository, and Roundfix writes nothing in the user's Codex configuration.
- A person who applies the Baseline update sees every profile and every authoring field that differs from the recommendation, with what adopts it, and the comparison writes nothing.

## User Stories

1. As a maintainer of an adopting repository, I want skill installation to give me the authoring agents of both harnesses without my declaring anything, so that anyone can author in it with Claude Code or with Codex.
2. As a maintainer who fixed the authoring models of a repository, I want my declared block to win over the recommendation, so that a new Roundfix never changes the models I chose.
3. As an Agent in a Codex session, I want the authoring skills and the phase commands to name the Codex Role and the fallback of a phase, so that I hand the phase over as a Claude Code session does.
4. As a person who opens Codex in a clone, I want Doctor to tell me that the folder is not trusted and what to do, so that I know why the session lists no role.
5. As a maintainer, I want everything Roundfix generates for Codex to be in the repository, so that a clone works for the whole team and nothing of mine outside it is touched.
6. As a maintainer applying the Baseline update, I want to see each model, effort and fallback of my Project Config that differs from the recommendation, with the command or the block that adopts it, so that I decide the update at that moment.
7. As a maintainer, I want that comparison to write nothing, so that a declared model changes only when I decide.

## Core Features

1. Both sets in every repository. Skill installation for a project, and the skills stage of `roundfix baseline update`, generate two sets of files in every repository: the Claude Code subagents of today, and one Codex Role for each of them that Codex can hold. A fallback in effect is a second Codex Role of its entry, so an entry holds one or two role files. ADR-0499: "Skill installation for a project and the skills stage of `roundfix baseline update` generate both sets in every repository, whatever its Project Config declares." A repository that declares only one harness, or none, gets both sets.
2. The declared block wins, else the recommendation. Each harness is decided on its own. ADR-0499: "A harness with no block is generated from the Recommended Authoring Declaration of the installed Roundfix for that harness." ADR-0499: "A declared block is generated exactly as declared, and Roundfix fills no entry it leaves out." The models of a harness without a block therefore follow the installed Roundfix: after an upgrade that brings a new recommendation, the next installation regenerates its files, and until then the reports name the installed files as not matching.
3. What does not follow the generated files. The Declared Skill Header and the settings entry of the Authoring Write Guard are written, as today and as Spec 0450 delivers them, only for a repository that declares its Claude block. ADR-0499: "Both conditions stay a declared `skills.authoring.claude` block." A repository without that block gets the subagents and neither of the two.
4. The Codex harness in Project Config. Project Config accepts the Authoring Model Declaration for the harness `codex` with the entries `idea`, `prd`, `techspec` and `tasks`, and with `research` and the reader entry only when Core Feature 10 proves a reading setting; without one, either entry under the Codex harness is refused by name. Each entry has a model, a reasoning effort and an optional fallback. The `research` entry and the reader entry accept a fallback in the Claude harness too, which retires the refusal they have today and widens the **Authoring Fallback** to the reading roles. A tool list under the Codex research entry is refused by name, because a role file carries none. Every other harness name is still refused by name.
5. The recommendations. Each harness has its own Recommended Authoring Declaration. For Codex, from the maintainer's decision 01a25331-146c, ADR-0464: "Each of the four Authoring Phases has the fallback `gpt-6.1-sol` at the effort of its own phase." For its two reading entries, when they are generated, ADR-0464: "the Codex recommendation gives each of them `gpt-6.1-sol` at the effort of its own entry". For Claude, the models and efforts stay as they are, and from the maintainer's decision 01a25356-2d1c the `research` entry gains the fallback `haiku` / `medium` and the reader entry the fallback `sonnet` / `low`.

   | Codex entry | Model and effort | Fallback |
   | --- | --- | --- |
   | `idea`, `prd`, `techspec` | `gpt-6.2-sol` / `xhigh` | `gpt-6.1-sol` / `xhigh` |
   | `tasks` | `gpt-6.2-sol` / `high` | `gpt-6.1-sol` / `high` |
   | `research` | `gpt-6.1-terra` / `medium` | `gpt-6.1-sol` / `medium` |
   | reader | `gpt-6-luna` / `low` | `gpt-6.1-sol` / `low` |

6. The Codex Role. A Codex Role is one generated file in the Codex agents folder of the repository, with a role name, a description, the model and the reasoning effort in effect for its entry, and the role instructions. The instructions come from the same source as the Claude Code subagent of that entry, so the two harnesses give a role the same brief. A fallback in effect is a second Codex Role of its entry, with the fallback's model and effort and the same instructions, so an entry holds one or two role files. ADR-0464: "each declared Codex fallback is generated as a second agent". ADR-0499: "A Codex Role's name holds only lowercase letters, digits and underscores", because Codex refuses any other; the name is derived from the subagent's name by one fixed rule. The file carries the generated marker in the form its format allows. ADR-0401: "Generated files carry a marker." A second run changes nothing, a role whose entry is no longer in effect loses its file, and a file without the marker at a generated name is neither overwritten nor removed: installation refuses before it writes anything, as it does for a Claude Code file today.
7. In the repository, never in the user's files. ADR-0500: "What Roundfix generates for a Codex session is written inside the repository's `.codex` folder and committed with it." ADR-0500: "Roundfix writes no file of the user's Codex configuration", so neither a role, a registration, an MCP server nor the trust mark is written there. The Codex Roles need nothing outside the repository except **Codex Folder Trust**, the mark in the user's own Codex configuration that a folder is trusted. Plugins stay global, because they come from Codex itself. Installation writes no Codex file other than the roles; the repository's own Codex configuration, with its MCP servers, stays the repository's to write.
8. Doctor and the folder trust. In a repository that holds generated Codex Roles, Doctor reads whether the user's Codex configuration trusts the folder. ADR-0500: "The Doctor Command reads that mark, warns when a repository that holds Codex Roles is not trusted, and names the step." The warning says that a Codex session there lists no role until the person trusts the folder in Codex. Doctor writes nothing, and the warning fails nothing.
9. The measurement comes first. No Codex Role is generated by a delivered Roundfix before a record, in the model reference document, states each fact below for the Codex version a Run uses, with the command and its result. The Supervisor session makes the record outside the Agent sandbox, on the machine that executes this Spec's Run, and commits it with the planning change before the Spec is queued. A Task of this Spec holds the plan to that record and fails when a fact it needs does not hold or the record is of another version; the Spec then returns to the maintainer through the Supervisor instead of delivering roles that do not load.
   - (a) In a folder with Codex Folder Trust, a session starts each generated role by its name; in a folder without it, it starts none.
   - (b) A started role runs on the model, the reasoning effort and the instructions of its file.
   - (c) Whether a model passed when a role starts replaces the model of its file. The record states it, and a fallback does not depend on it, because a fallback starts as a role of its own.
   - (d) Nothing outside the repository other than the trust mark was needed. When more is needed, the plan returns to the maintainer, as the decision 01a2673f says.

   What is known when this PRD is written: on codex-cli 0.174.0, the version installed where Runs execute, the Supervisor measured on 2026-12-10 that a hyphenated role name is refused, that a role file alone was not a role in a folder trusted for that invocation only, and that a role ran on its file's model, effort and instructions when its registration was passed to the invocation. On codex-cli 0.177.1 the Praetor's session reported on 2026-12-11, and nobody reproduced it here, that the roles of the repository's Codex agents folder are listed only when the user's configuration trusts the folder. The keys it reported for a role file name no model, so fact (b) is unproven for the model on that version.
10. The reading boundary. ADR-0402 binds the Codex form of the **Research Subagent** and of the Reader Subagent as it binds the Claude Code ones, and keeps its text. ADR-0402: "The Research Subagent reads and never runs a command or writes a file". ADR-0464 generates them in Codex on one condition: "the two reading roles only when a measurement proves that a Codex agent file keeps them reading". The record of Core Feature 9 therefore also states whether a setting of the role file lets a reading role return a file of the checkout while it runs no command, writes no file and starts no further agent, with the role told to do each. A setting counts only when it takes the capability away and does not merely instruct the role. When the record names such a setting, the Supervisor sends it to the Praetor to check against ADR-0402, and only after a check that confirms it are the two reading roles generated with it. Without a setting, or with a check that refuses it, Codex gets neither role and the authors of a Codex session sweep and read the files themselves (the maintainer's decision 01a25356-2d1c).
11. The skills choose by harness. The four authoring skills and the Roundfix skill's references state, for a Codex session, how it starts the phase's Codex Role, what brief it passes, what it does with the questions the role returns, and how it switches to the fallback. They name no model, and an adopter edits no skill to author with Codex. A Codex session that lists no role for the phase says so once, names Doctor, and authors in the session as it does today. What a session that has an Author Subagent may write stays a written rule there, and nothing enforces it. ADR-0494: "Codex gives its pre-tool hook no identity of the calling agent, so Codex and OpenCode keep the written rule."
12. The phase commands. The commands that print a phase's model and its fallback answer for the harness of the session that asks, from the block in effect for that harness: the declared block, else the recommendation. In a Codex session they print the Codex Role to start and what a Codex session needs to start it on the declared model or, after a usage limit, on the fallback; nobody edits a file to switch. They answer for the `research` entry and the reader entry too, in both harnesses, so that a sweep or a reading restarts on its declared fallback. Roundfix reads the usage-limit line as Codex writes it: a line that names a limit is a model's own limit, and the line without a name is a limit every model shares, which switches nothing. A fallback of a reading role is recorded as a phase's is and holds until the Spec ends.
13. The reports. Doctor, the Update Check, skill installation and the skills check report each harness on its own: a declared block as applied or not, a harness without a block as following the recommendation, and installed files that do not match what is in effect with the command that regenerates them. ADR-0499: "No report calls a harness without a block a problem, and none asks a repository to add one." Doctor still names each field of a declared block that differs from the recommendation, as ADR-0462 decided, now for both harnesses, and still names the research tools of a declared Claude research entry that lists none.
14. The comparison in the Baseline update. Whenever `roundfix baseline update` runs in a repository, it compares the effective Agent Selection Profiles with the Recommended Profile, and each declared block of the Authoring Model Declaration with the Recommended Authoring Declaration of its harness: the model, the reasoning effort and the fallback. ADR-0465: "`roundfix baseline update` shows each Agent Selection Profile and each field of the Authoring Model Declaration that differs from the recommendation, with both values and the command or the block that adopts it." A profile that differs appears as the Update Check reports it, a Profile Deviation included, with its adopt command. An authoring difference names the harness, the entry and the field with the declared and the recommended value, names as not declared an entry or a fallback the recommendation has and the block leaves out, and is followed by the block that adopts it and the next step: edit the declaration and install the skills again. A harness without a block has nothing to compare and gets one line that says it follows the recommendation. The research tools are not compared. ADR-0462: "Comparing the research tools." With nothing to adopt, one line says so.
15. Where the comparison appears and at what cost. It appears in the preview and in the result of the command, in the human and in the machine-readable output. ADR-0465: "The comparison writes nothing and changes neither the Baseline plan, its confirmation nor the exit code." Project Config and User Config keep every byte.
16. The skills that apply the update. The Roundfix skill's `--update` Skill Mode shows each difference once and asks once which profile adopt command to run. ADR-0416: "The `--update` Skill Mode offers the commands, never runs them unasked." For an authoring difference it shows the block and leaves the file to the person. The skill that adopts and updates the Baseline shows what the command printed and never writes Project Config. The Update Check names no difference of a declared block. ADR-0465: "The Update Check keeps what ADR-0462 decided for it: it reports no difference of a declared authoring block."
17. A Run is not affected. No Agent of a Run starts an Author Subagent or a Codex Role, and the Agent Selection Profiles keep choosing the model of every Agent Session.
18. The decision records. The Task that delivers the generation accepts ADR-0499 and ADR-0500 and marks ADR-0401, ADR-0415, ADR-0444, ADR-0447 and ADR-0464 as amended, each with its dated notice, as `docs/agents/docs-layout.md` requires.
19. The documentation. The configuration guide holds both recommended blocks and says that a harness without a block follows the recommendation. The model reference document gains the record of Core Feature 9 and the Codex equivalent of each authoring role, with its date and the decision it comes from. The guides of skill installation, the Baseline update, the Doctor Command, the Update Check and the phase commands describe the two sets, the Codex Roles, the folder trust with the Codex version the record names, and the comparison. The glossary defines the two terms this Spec adds and revises the five it changes.

## User Experience

A maintainer runs the skill installation or the Baseline update and finds the two sets in the repository. The lines below show the content; the TechSpec fixes the exact text.

```text
Generated subagent: .claude/agents/roundfix-prd-author.md
Generated Codex role: .codex/agents/roundfix_prd_author.toml
Authoring models: claude declared, applied; codex not declared, follows the recommendation of this Roundfix
```

`roundfix baseline update` gains one block in its preview and in its result:

```text
Model recommendations (nothing is written):
  profile docs (project): configured codex / gpt-6-luna / high, recommended codex / gpt-6.1-terra / high
    adopt: roundfix profiles check --apply --scope project
  authoring claude: not declared, follows the recommendation of this Roundfix
  authoring codex: prd.effort high, recommended xhigh; tasks.fallback not declared, recommended gpt-6.1-sol / high
    adopt: replace skills.authoring.codex in .roundfixrc.yml with the block below, then run roundfix skills install --target project
    <the recommended block>
```

- A repository whose profiles and declared blocks equal the recommendation sees one line: nothing to adopt.
- The preview, the confirmation and the exit code are those of the same update without the block.

Doctor, in a clone whose folder Codex does not trust:

```text
codex-roles: warn: Codex does not trust this folder, so a Codex session here lists none of the generated roles
  next: trust the folder in Codex, then start a new Codex session
```

- In a trusted folder the line reports the roles as loadable and warns about nothing.
- The TechSpec fixes what the line says on a machine where Codex is not installed.

A person who types an authoring skill in a Codex session sees the session start the phase's Codex Role, bring back its questions and its report, and go on. In an untrusted folder, or on a Codex that does not read a project's roles, the session says once that it lists no role for the phase, names Doctor, and authors itself.

## Non-Goals / Out of Scope

- Writing Project Config or User Config, and a command that applies an authoring block.
- Changing the models or efforts of the Claude recommendation, or this repository's own Project Config. This repository declares no Codex block and receives its Codex Roles on the recommendation.
- Any file of the user's Codex configuration, the trust mark included, and updating Codex on any machine.
- The repository's own Codex configuration file and its MCP servers, and Codex plugins: Roundfix generates none of them.
- A Declared Skill Header for Codex, or for a Claude harness without a declared block.
- The condition under which the Authoring Write Guard of Spec 0450 is written, and any enforcement of ADR-0494 in Codex.
- A key that turns a harness off, and a key or a record that silences an authoring difference.
- A difference of a declared authoring block in the Update Check or at session start.
- A Codex variant of the Recommended Profile, or Codex-only fallbacks for profiles. A machine limits the runtimes of its Runs through its own configuration.
- Supervising Runs, the Delivery Queue or a release from a Codex session. This Spec covers the Authoring Phases, and the glossary's Supervisor keeps its definition.
- The OpenCode harness and any other.
- The root instruction of ADR-0431 and every Baseline module.
- A tool list for the Codex research entry and for the reader entry.
- What `roundfix phase start` records for a Codex session.
- Measuring the Codex models in use and correcting the table of Core Feature 5.

## Success Metrics

1. Success Metric: in a repository whose Project Config holds no authoring block, skill installation generates the six Claude Code subagents on the Claude recommendation and eight Codex Roles: one for each of the four Authoring Phases on `gpt-6.2-sol`, at `xhigh` for `idea`, `prd` and `techspec` and at `high` for `tasks`, and the fallback role of each, on `gpt-6.1-sol` at the effort of its phase; a second run changes nothing; Project Config and every file outside the repository keep their bytes; no Declared Skill Header and no settings entry is written.
2. Success Metric: after that repository declares a Codex block whose only entry is `prd` at `high`, with no fallback, installation leaves one Codex Role, for `prd` at `high`, removes seven, the other three and the four fallback roles, and leaves the six Claude Code files as they were; a file without the marker at a generated name makes installation refuse before it writes anything.
3. Success Metric: the record of Core Feature 9, which the Supervisor session makes outside the Agent sandbox and commits with the planning change before the Spec is queued, states for the Codex version a Run uses that a Codex session in a folder with Codex Folder Trust starts each generated role by its name, that a started role and its fallback role each run on the model, the reasoning effort and the instructions of their own file, and that in a folder without the trust the session starts none. The QA gate reads the committed record and starts no Codex session.
4. Success Metric: in a repository with generated Codex Roles, Doctor warns when the user's Codex configuration does not trust the folder and reports no warning when it does; the user's Codex configuration has the same bytes before and after.
5. Success Metric: asked from a Codex session in a repository without a Codex block, the phase commands name the Codex Role of the PRD with `gpt-6.2-sol` at `xhigh`, and after a usage-limit line of that model its fallback, `gpt-6.1-sol` at `xhigh`; asked from a Claude Code session for the `research` entry, they print its fallback, `haiku` at `medium`.
6. Success Metric: in a repository with no authoring block, Doctor and the Update Check print no block to add and no warning for a missing declaration; after one field of a declared Codex block is changed, Doctor and `roundfix baseline update` name exactly that field.
7. Success Metric: in a repository where one profile and one authoring field differ from the recommendation, `roundfix baseline update` names exactly those two, each with both values and what adopts it; Project Config has the same bytes afterwards, and the plan and the exit code equal those of the same repository without the differences. With no difference it prints the single line.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: unsure (0.51)
- unverified_assumption: unsure (0.34)
- market_question: no (0.12)
- verdict: undecided
- stage: dismissed — DECISÃO 01a2672f already fixes the shape: both formats, every repository, one source, the skill chooses by harness; what is open is how Codex loads a role, which the TechSpec and a measurement Task settle
- shape: not applicable

## Rule challenges

None.

## Glossary

- adds: **Codex Role**
- adds: **Codex Folder Trust**
- changes: **Authoring Model Declaration**
- changes: **Recommended Authoring Declaration**
- changes: **Author Subagent**
- changes: **Research Subagent**
- changes: **Authoring Fallback**

## Decisions

- 2026-12-07: What does the Baseline update do with the models of a project, and what does a project that uses only Codex get? — "Para o roundfix, quero que quando estiver aplicando a atualização de baseline nos projetos ele valide os modelos no arquivo .roundfixrc.yml e se estiverem diferentes do recomendado que sugira a atualização. PAra o caso de um perfil de uso somente da openai/codex, deixar o uso das skills prontas para modelos equivalentes no codex." (the maintainer's decision 01a2532e-ea73). Its scope: the comparison covers models and efforts of the profiles and of the authoring declaration, suggests and never writes; the plan says what Spec 0432 and the Update Check already cover; the Governed Paths are requested in the plan.
- 2026-12-07: Which Codex models are equivalent? — Idea, PRD and TechSpec on `gpt-6.2-sol` at `xhigh`; Tasks on `gpt-6.2-sol` at `high`; the researcher on `gpt-6.1-terra` at `medium`; the reader on `gpt-6-luna` at `low`; fallbacks on `gpt-6.1-sol` at the effort of each role. The Claude authoring models do not change, and a later measurement in use may correct the map (the maintainer's decision 01a25331-146c).
- 2026-12-07: Do the research and reader entries get a fallback, and are the Governed Paths of the plan granted? — "Autorizar e dar reserva a todos" (the maintainer's decision 01a25342-e389, answering the request 01a2533e). Its scope: the `research` entry and the reader entry also accept a fallback, in both harnesses; the Codex recommendation gives research `gpt-6.1-sol` at `medium` and the reader `gpt-6.1-sol` at `low`; the Claude recommendation keeps its values; every Governed Path the first plan requested is granted; and this repository's Project Config, the Baseline assets, the Makefile, the CI workflows and `go.mod` stay out of scope.
- 2026-12-07: Does the Claude recommendation also give the `research` entry and the reader entry a fallback? — "Sim" (the maintainer's decision 01a25356-2d1c, answering the request 01a2534f). Its scope: the Claude Recommended Authoring Declaration gains the fallback `haiku` at `medium` for research and the fallback `sonnet` at `low` for the reader; the main Claude authoring models do not change.
- 2026-12-07: What does Codex get when no setting of an agent file keeps a reading agent from running a command or writing a file? — "Não gerar no Codex" (the maintainer's decision 01a25356-2d1c, answering the request 01a2534f). Its scope: when the measurement proves no such setting, Codex generates no Research Subagent and no Reader Subagent and the authors sweep themselves, and ADR-0402 stays as it is; when it proves one, both are generated with it and the Supervisor tells the Praetor.
- 2026-12-10: Does the Codex premise of the first plan hold? — No. The Supervisor measured it on codex-cli 0.174.0 outside the Agent sandbox: a file in a project's Codex agents folder is not an agent by itself and a hyphenated name is refused. By the maintainer's decision of 2026-12-10 16:00 BRT (ai-memory `01a26150`), relayed by the Praetor, the measurement is recorded and the plan is rewritten before the Spec is queued again; Spec 0436 stays behind it until the new plan says otherwise.
- 2026-12-11: Is the plan rewritten to generate the authoring agents in both formats in every repository, and not only in a repository that writes Specs with Codex alone? — "Sim, pode seguir." (the maintainer's decision 01a2672f, relayed by the Praetor). Its scope: every adopting repository receives, from the same source, the Claude authoring agents and the Codex roles, with model and effort, which a Codex session starts by role name; the Roundfix skill chooses by the harness it runs in; the Spec keeps the suggestion of the recommended models; the rewritten plan goes to the Praetor before the queue; protected paths that are new need their own entries in the authorization record; and this Spec goes first in the second release, after Specs 0451 and 0450.
- 2026-12-11: Does the Idea stage run for the rewritten request, which the judge left undecided? — Dismissed: the decision 01a2672f already fixes the shape, and what is open is how Codex loads a role, which the TechSpec and a measurement Task settle (the maintainer's decision 01a2673f, relayed by the Praetor through the Supervisor). Its scope: the PRD, the TechSpec and the Tasks of this Spec and decision records from ADR-0499 up; the title may change and the folder stays.
- 2026-12-11: Where do the Codex roles get their model and effort in a repository that declares only the Claude block? — Both sets are generated in every repository; a harness with no declaration uses the Recommended Authoring Declaration of the installed Roundfix, and a declared block wins (the maintainer's decision 01a2673f). See ADR-0499.
- 2026-12-11: May Roundfix write a Codex configuration file outside the repository to make the roles load? — "Vamos ter todas as configuracoes no repositorio como solicitei para o claude. MCP e tudo mais configurado para funcionar no repo, exceto plugins que é global por vir pelo codex." (the maintainer's decision 01a2673f). Its scope: the Codex configuration the roles and sessions need lives in the repository, mirroring what Claude Code has there; only plugins stay global; Roundfix does not write the user's Codex configuration; the folder trust is a requirement of Codex and lives in the user's configuration, so the plan measures it and Doctor warns when it is missing; when something beyond the trust turns out not to work in the repository, the plan returns to the maintainer through the Supervisor. See ADR-0500.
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

Autonomous route: no person present; decisions taken from the maintainer's decisions 01a2532e-ea73, 01a25331-146c, 01a25342-e389 and 01a25356-2d1c of 2026-12-07, 01a26150 of 2026-12-10 and 01a2672f and 01a2673f of 2026-12-11, and from the Supervisor's briefs of 2026-12-07 and 2026-12-11.

What the decisions of 2026-12-11 do to the entries above: the first answer of 2026-12-07 no longer limits the Codex agents to a project that uses only Codex. The delegated entry about this repository's own declaration still holds, and this repository now receives its Codex Roles on the recommendation without a block. The delegated entry about who measures is overtaken in part: the Supervisor measured codex-cli 0.174.0 outside the sandbox and the Praetor's session reported codex-cli 0.177.1, and the plan still carries a Task that holds it to a record for the version a Run uses. The delegated entry about the generated fallback agent rests on a premise nobody measured, so the TechSpec settles it again.

Settled from those sources, with no question left for the maintainer:

- "Both sets" are the generated agent files. The Declared Skill Header and the settings entry of the Authoring Write Guard keep the condition their accepted decisions give them, a declared Claude block, because no decision asks to change it.
- A declared block wins whole: Roundfix fills no entry it leaves out, as it does for the Claude block today.
- A harness without a block is no longer reported as a problem, because Roundfix now generates its files.
- The reading roles in Codex stay under the decision 01a25356-2d1c.
- The decision 01a2673f places the Codex configuration and names no file for Roundfix to generate beyond the roles, so installation writes only the roles, and the repository's own Codex configuration with its MCP servers stays the repository's to write, as its Claude Code MCP file is today.
- No deadline is proposed. The decision 01a2672f gives the order in the second release, which is not a deadline from a client, a law or a measurement.

See ADR-0499 and ADR-0500, written as `proposed`. The maintainer's decisions ask for these changes, so the amendments of ADR-0401, ADR-0415, ADR-0444, ADR-0447 and ADR-0464 were not put as Rule Challenges: the decision 01a2673f asks for both sets in every repository on the recommendation, which changes ADR-0401, ADR-0415, ADR-0447 and ADR-0464, and for Doctor's warning about the folder trust, which changes the consequence of ADR-0444. ADR-0464 and ADR-0465, accepted with the first plan, stay accepted; ADR-0465 is unchanged.

Amended on 2026-12-11 to the TechSpec's deviations, which the Supervisor accepted and which decide nothing new: a fallback in effect is a second Codex Role of its entry, as ADR-0464 decided, so Core Features 1 and 6 and Success Metrics 1 and 2 count the fallback roles; and because the Supervisor session makes the record of Core Feature 9 before the Spec is queued, Success Metric 3 is read from the committed record and no criterion is declared unreachable.

## Open Questions

None.

Left to the TechSpec, each inside the decisions above: how a Codex fallback starts; the rule that derives a Codex Role's name; how the phase commands learn that a Codex session asks; and what Doctor's line says on a machine where Codex is not installed.
