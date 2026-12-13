---
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: active
created: 2026-12-11
surfaces: [cli, docs]
type: feat
---

# Spec artifacts are written by their Author Subagent

A project session opens on a cheap model and is meant to hand each Authoring Phase to its Author Subagent, which runs on the declared model in a context of its own. Today that is a rule the skills state, with exceptions: a fix or a refactor is authored in the session, a skill a person types runs where it is, and the session writes small records into a PRD and corrections into a Task file itself. In one adopter, over seven days, the PRD skill used 170M tokens, the TechSpec skill 89M, the Tasks skill 76M and the Roundfix skill 43M, because a skill the session activates runs on the session's model and in the session's context. This Spec removes the exceptions and makes the rule hold in Claude Code: a session that tries to write one of a Spec's authoring files is refused before the file changes and is told which Author Subagent to start. By default, a repository gets the refusal by declaring Author Subagents and reinstalling its skills.

Review finding F3 showed that either project installation path could write the guard entry while Roundfix itself still awaits proof that a Run can write its own Task record. A project must be able to refresh skills and Author Subagents while leaving its shared Claude Code settings untouched. Deferring that write leaves the authoring rule in force.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. The guard knows a caller by the name of an Author Subagent, which installation already generates, and a file by its path under the Spec Root. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work changes what local commands write and report and adds a local command that a harness runs before a tool call. No endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — the original decision of 2026-12-11 amends three accepted ADRs. It changes ADR-0444: "Nothing else in Roundfix writes such a file"; ADR-0493 adds the one exception and was written with this PRD. It changes ADR-0408: "A fix or a refactor is authored in the session." It changes ADR-0401: "a skill the user typed runs where it is, on its header"; ADR-0494 amends both and was written with this PRD. Decision 129 requires a narrow amendment to ADR-0493: "The declaration is the ask." The declaration remains sufficient by default. An explicit project deferral suspends only installation, replacement and removal of the entry. ADR-0493 stays accepted and retains "The entry only denies." The proposed amendment is ADR-0501, to be written during implementation at `docs/adr/0501-a-project-may-defer-installation-of-its-authoring-write-guard.md` after rechecking that the number is free. Add `amended_by` and a dated notice to ADR-0493 in the same change. The Spec follows ADR-0494: "Any Author Subagent may write any of the five kinds." It keeps ADR-0465: "The comparison writes nothing and changes neither the Baseline plan, its confirmation nor the exit code."; the Authoring Model Declaration stays the adopter's to write. It keeps ADR-0371: "The Baseline runs the check through an instruction, not a harness hook."; the Update Check does not change. It adds text to the root block of ADR-0431 and leaves the block's id as it is. It uses the Run Marker of ADR-0283 as the sign of a Run. The declared models, efforts and fallbacks decided in ADR-0415, ADR-0427, ADR-0430, ADR-0460, ADR-0462 and ADR-0464 do not change. ADR-0181, ADR-0273, ADR-0319, ADR-0380, ADR-0404, ADR-0405, ADR-0414, ADR-0416, ADR-0418, ADR-0425, ADR-0429, ADR-0441 and ADR-0446 are listed because they cite an ADR above or the adopted Backlog Entry cites them; none applies, as the TechSpec's `## ADR Alternatives` records. The TechSpec read whether the Claude Code settings file joins the Adopter Maintenance Paths of ADR-0447: by its default the file does not, that ADR stays as it is, and the question went back to the supervising session as an Open Authoring Question of the techspec phase. Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: applicable — the maintainer's express authorization of 2026-12-11 (ai-memory `01a265da`) covers the original skills, mirrors, Baseline, derived files and guides. Marcio's express authorization in decision 129 of 2026-12-13 adds exactly one Governed Path, `.roundfixrc.yml`, solely to set `skills.defer_claude_authoring_guard: true` in Roundfix. It confirms the existing `docs/agents/specific-repository.md` grant for the local hold pending proof and separate activation authority. The original settings grant stays unused. Preserve the existence, bytes and mode of `.claude/settings.json` against the Delivery Base, including any guard entry. The copied amendment supports planning only until the Supervisor proves that the separate grant amendment has landed in the ancestry of `main` before any protected write or consuming delivery. No other governed change is authorized by F3. Source: `docs/agents/agent-instructions.md`, `docs/agents/spec-routing.md`, `docs/agents/specific-repository.md`; Spec-contained authorization record: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/_authorization.md`; bounded files: `.claude/settings.json`, `.roundfixrc.yml`, `.agents/skills/write-idea/SKILL.md`, `.agents/skills/write-prd/SKILL.md`, `.agents/skills/write-prd/references/clarification-record.md`, `.agents/skills/write-techspec/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `.agents/skills/implement-task/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/modes.md`, `.agents/skills/roundfix/references/phase.md`, `.agents/skills/roundfix/references/settle.md`, `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/references/spec-delivery.md`, `.agents/skills/roundfix/references/spec.md`, `.agents/skills/roundfix/references/setup.md`, `skills/write-idea/SKILL.md`, `skills/write-prd/SKILL.md`, `skills/write-techspec/SKILL.md`, `skills/write-tasks/SKILL.md`, `skills/implement-task/SKILL.md`, `skills/roundfix/SKILL.md`, `internal/baseline/assets/templates/root/spec-workflow.md`, `internal/baseline/assets/templates/index.json`, `internal/baseline/assets/modules/spec-workflow.json`, `internal/baseline/assets/modules/autonomous-work.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/AGENTS.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `docs/agents/spec-routing.md`, `docs/agents/autonomous-work.md`, `docs/agents/specific-repository.md`, `docs/agents/setup-context.json`.

## Goals

- In a Claude Code session of a repository with declared Author Subagents and the guard installed, a write to one of a Spec's authoring files by anyone but an Author Subagent is refused before the file changes, and the refusal tells the session what to do next.
- By default, reinstalling skills adds or removes the guard according to the project's declaration and preserves every other settings entry. A project that defers the guard can refresh its skills and authors without changing any settings.
- A Run is not affected: its Agent's write to its own Task file lands as before.
- No skill or guide tells a session that has Author Subagents to write one of those files itself; the declared models, efforts and fallbacks stay as they are.
- An adopter learns the rule and the reinstall step from the Context-Driven Baseline, and the Doctor Command shows a repository that declares Author Subagents and lacks the refusal.

## User Stories

1. As the maintainer who opens project sessions on Sonnet, I want the session unable to write a Spec's authoring files itself, so that authoring always runs on the declared model and in the author's own context.
2. As a Supervisor session, I want a refusal that names the Author Subagent to start and what to hand it, so that I route the write and do not try another tool.
3. As the maintainer of an adopter, I want the refusal to arrive when I reinstall the skills after a Baseline update, with my own settings entries left as they were, so that I never edit the settings file by hand.
4. As the maintainer of an adopter that stops declaring Author Subagents, I want the next installation to remove the refusal, so that no session is refused in a repository with no author to hand a phase to.
5. As the Agent of a Run, I want the write to my own Task file to land, so that a Run settles as it does today.
6. As a person diagnosing a repository, I want the Doctor Command to say that Author Subagents are declared and the refusal is missing, with the command that restores it, so that I know why a session still wrote a file.

## Core Features

The rule, in every Agent harness whose session lists Author Subagents:

1. An **Authoring Artifact** is one of five files directly inside a Spec folder under the resolved Spec Root: `_idea.md`, `_prd.md`, `_techspec.md`, `_tasks.md` and each `task_*.md`. Nothing else is one: not the authorization record, a file under `references/`, a QA report or an Archive Record, and not a file with one of those names outside the Spec Root, such as a test fixture.
2. Where a session lists the Author Subagent of an Authoring Phase, the session writes no Authoring Artifact. Every creation and every edit goes through an Author Subagent, on a feature, a fix and a refactor alike, and whether the agent activated the authoring skill or a person typed it. This is the change of ADR-0401 and ADR-0408 that ADR-0494 records.
3. What a session writes into a PRD or a Task file itself today goes through an Author Subagent too: a Delegated Decision, the user's later answer, the lines the follow-up and unattended Skill Modes record, the Tooling authority row after a grant, a corrective Task added to a Task Graph, and a Task's Verification corrected at settlement or during a delivery. The session gives the Author Subagent the exact text or the decision; the Author Subagent writes it.
4. Any of the four Author Subagents may write any of the five kinds. The skills keep saying which phase writes what, so the PRD phase still sets the status of an Idea and the TechSpec phase still writes the minimal PRD of a fix or a refactor.
5. When no Author Subagent can start, because the declared model and its fallback are both out of reach or the subagent cannot be started, the phase waits and the session reports the error. The choice to author in the session at the user's word leaves the skills for a session that lists Author Subagents. The models, the efforts, the fallbacks and the commands that print them do not change.
6. A session that executes a Task itself, outside a Run, is a session: it hands the record of that Task, its status, its checked boxes and its `## Result`, to an Author Subagent, or the Task goes to a Run. This is the default of Open Question 1.
7. A repository that declares no Author Subagents, and a session that lists none, keep the behavior they have today.

The guard, in Claude Code:

8. The **Authoring Write Guard** is the check Claude Code runs before a tool call that creates or edits a file by its path. In a repository whose Project Config declares `skills.authoring.claude` and whose guard entry is installed, it refuses the call, before the file changes, when the target is an Authoring Artifact and the caller is not an Author Subagent.
9. The caller is an Author Subagent when the harness names one of the repository's four generated Author Subagents as the agent making the call. That includes a session a person started as that agent, which runs on the author's declared model. The session itself, the Research Subagent, the Reader Subagent, a built-in subagent, a fork of the session and any other subagent are not.
10. A call made in a process that carries the Run Marker is never refused, so the Agent of a Run writes the record of its own Task as before.
11. The refusal is text the model reads. It names the file, says that in this repository an Authoring Artifact is written only by an Author Subagent, names the Author Subagent to start for that kind of file (the Idea's for `_idea.md`, the PRD's for `_prd.md`, the TechSpec's for `_techspec.md`, the Tasks one for `_tasks.md` and a `task_*.md`), says what to hand it, and says not to write the file through a shell command or another tool.
12. The guard only denies. It never approves a call, never asks and never changes one, and it prints nothing when it lets a call through. When it cannot run or cannot decide, the call goes on as if there were no guard: a machine without a Roundfix that knows the command is neither guarded nor blocked. This is the default of Open Question 2.
13. A call on any other file is let through without a visible delay.
14. The guard is not a boundary, and every surface that describes it says so. It does not read shell commands, a person can turn hooks off, and Claude Code loads a project's hooks only for a session started at the repository root. There the rule of Core Features 2 to 6 still binds as a written rule.

Both project installation paths follow the same policy. Core Features 16 to 18 apply when `skills.defer_claude_authoring_guard` is absent or `false`.

15. `roundfix skills install --target project` and the skills stage of `roundfix baseline update` read both `skills.authoring.claude` and `skills.defer_claude_authoring_guard` from the same Project Config. Reject a non-boolean YAML value for the latter. Ignore `skills` in User Config. With deferral set to `true`, skip planning and writing the guard entry whether or not the project declares Author Subagents. Install skills and authors as usual. Leave an absent shared settings file absent. Preserve the existence, bytes and mode of any existing file, including invalid JSON and any existing guard entry. Deferral never disables an installed guard.
16. By default, a project declaring `skills.authoring.claude` gets exactly one entry that runs the guard in the project's shared Claude Code settings file. Create the file if absent, add the entry if missing, replace an earlier form and leave a current entry unchanged. Preserve every other byte, including personal hooks and permissions. This is the only write these commands make to a Harness Permission File.
17. Outside deferral, where Project Config does not declare `skills.authoring.claude`, the same commands write no entry and remove the one a former declaration left, changing no other byte.
18. Outside deferral, when the settings file cannot be parsed, or the entry cannot be placed without changing what a person wrote, the installation writes nothing to that file, reports the file and the reason as an error and does not report success.
19. Both commands name the settings file and report the guard action in their existing text output. The Baseline update also reports it in JSON at `skills.authoring.writeGuard.action`. Only a project that explicitly defers gets `deferred`, even when a guard entry exists. Keep the usual created, added, replaced, removed and unchanged actions elsewhere. The Baseline's `--no-skills` option and non-project targets retain their behavior.
20. The Doctor Command reports a repository that declares `skills.authoring.claude` and whose settings file lacks the entry, holds another form of it or cannot be parsed, and names `roundfix skills install --target project` as the next action. It writes nothing. The guide explains that Doctor reports the actual file state and reinstalling cannot clear a missing-entry warning while deferral is in force.
21. The command the entry runs is part of the public command surface: the user guide and the Roundfix skill name it, and its name, input, output and exit codes follow `docs/agents/cli.md`.

Reaching adopters, and the texts:

22. The Baseline's root block for the Spec workflow tells each root instruction file that, where Author Subagents are declared for Claude Code, the session writes no Authoring Artifact, that the installed guard refuses the attempt, and that the repository reinstalls its skills after the update that brings this text once the project's activation prerequisites are met.
23. The Authoring Model Declaration stays the adopter's to write. The Baseline update, the Doctor Command and the Update Check keep recommending it, as today, and none of them writes it.
24. The owned skills, their references and the guides state Core Features 2 to 6 wherever they tell a session to write an Authoring Artifact today, and the user guide describes the guard, its limits, how a repository gets it and how it leaves. The configuration, skills and Baseline guides explain the project-only setting, its default and how to resume normal removal outside deferral.
25. `CONTEXT.md` gains the two terms of the `## Glossary` section and the two changed definitions. ADR-0493 and ADR-0494 were written with this PRD, with the notices in ADR-0444, ADR-0401 and ADR-0408. Under decision 129, Task 19 must amend ADR-0493's installation rule in the same change as the deferral and bind Roundfix's local rule to the existing proof and activation requirements.

## User Experience

With the guard installed, a session that tries to write an Authoring Artifact sees the tool call refused and reads why. The exact wording belongs to the TechSpec; the content is this:

```text
Refused: docs/specs/0450-example/_prd.md is an Authoring Artifact.
In this repository only an Author Subagent writes it.
Start roundfix-prd-author and hand it the request, each decision with its
date and the user's words, the Spec folder and whether a person is present.
Do not write this file with a shell command or another tool.
```

The session then starts the Author Subagent, as the phase's skill says. A person sees the refusal in the transcript as a denied tool call followed by the subagent's start.

When a project defers the guard, the installer reports `deferred` beside the shared settings path, even on repeat runs. This says only that the installer left the guard alone. Doctor still shows whether the entry is present.

By default, a person who reinstalls the skills of a repository that declares Author Subagents reads one more line in the installation's report, naming the settings file and what happened to it. On the first installation the line says the entry was added, or the file created; on a later one it says unchanged. A person who removes the declaration and reinstalls reads that the entry was removed.

Outside deferral, a person whose settings file is not valid reads an error that names the file and the reason, and the file is as it was. After fixing it, the same command adds the entry.

The Doctor Command shows one line for the guard beside what it reports on the Authoring Model Declaration: present, or missing with the command to run.

To remove an existing guard, a project outside deferral withdraws the Claude author declaration and reinstalls. While deferral is in force, withdrawing the declaration leaves the entry untouched.

## Non-Goals / Out of Scope

- The command that lists the required skills of the Baseline's modules, the release asset with that list, the removal of twenty-two skills from the modules and the pin of the Catalog Revision. They belong to Spec 0451.
- The release. It ships once, after Spec 0448, this Spec and Spec 0451 are merged, and it is not an operation of this Spec.
- Enforcement in Codex and OpenCode. Codex gives its pre-tool hook no identity of the calling agent, so both keep the written rule.
- Reading shell commands, or tools of other servers that write files, to find a write to an Authoring Artifact.
- A change to the declared models, efforts or fallbacks of the Author Subagents, or to the Recommended Authoring Declaration.
- Writing the Authoring Model Declaration into an adopter's Project Config.
- A force option or deferral inferred from a remote, repository name, file presence or proof result. Only this repository opts in as part of F3.
- Activation in Roundfix, changes to its real Claude settings or permissions, or a release under decision 129.
- The Declared Skill Header. It is still written as today and decides nothing about who writes.
- A guard on any other file of a Spec: the authorization record, the references, the QA reports, the Archive Record. A session still writes the authorization record itself.
- Any other write to a Harness Permission File at installation. `roundfix permissions` and the Flow Command List do not change, and no file of the user's own is written.
- The Daemon and the commands that write a Task file without a tool call of a session, and the behavior of a Run.
- Making the guard a security boundary.
- What an Author Subagent reads when it starts. The open Backlog Entry of 2026-11-16 about that context stays apart.

## Success Metrics

1. Success Metric: in the QA's Claude Code session on Sonnet, in a repository that declares Author Subagents and has the guard installed, the session's own write is refused for 5 of the 5 kinds of Authoring Artifact, and an Author Subagent's write lands for 5 of 5.
2. Success Metric: after the installation runs on a settings file that already holds a person's entries, 0 bytes outside Roundfix's entry differ, on the first installation, on a second one and on the removal. With deferral on, both paths must preserve file existence, every byte and the file mode in all four settings cases.
3. Success Metric: in the seven days after an adopter that declares Author Subagents reinstalls its skills, every entry of its Phase Record for an Authoring Phase started in Claude Code names the Author Subagent, and not the session, as what ran the phase.

## Unreachable Acceptance

- criterion: Success Metric 1
  reason: Marcio deferred the live headless Claude Code write matrix to the Supervisor from 14 December 2026 BRT onward, regardless of the server migration
  satisfied-by: on or after 14 December 2026 BRT, the Supervisor uses the available environment to run the headless Sonnet matrix in a disposable repository with the built product and installed skills, without disrupting ongoing Runs. The Supervisor records whether Claude Code refused all five session writes and allowed all five Author Subagent writes to land

- criterion: Success Metric 3
  reason: it needs seven days of real sessions in an adopter after the release, which a Run cannot reach
  satisfied-by: the adopter's supervising session reads its Phase Record seven days after the reinstall and reports the count to the maintainer

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: no (0.24)
- unverified_assumption: no (0.23)
- market_question: no (0.07)
- verdict: not indicated
- stage: not run
- shape: not applicable

## Rule challenges

- rule: ADR-0444, `docs/adr/0444-roundfix-writes-a-harness-permission-file-only-as-a-list-the-user-saw-and-confirmed.md`
- imposes: Roundfix writes a project's Harness Permission File in one case only, the Flow Command List a person saw and confirmed with `roundfix permissions`, and `roundfix baseline update` and `roundfix skills install` never apply it. Its options refuse a write at installation or at a Baseline update.
- prevents: installation writing the hook that enforces the rule into the project's Claude Code settings file, the only project file where Claude Code reads a hook that governs the main session; adopters receiving the enforcement by reinstalling their skills, as the decision of 2026-12-11 says; installation removing the hook when a repository stops declaring Author Subagents
- asked: 2026-12-11, prd
- answer: change — closed by the Praetor in ai-memory message `01a2656d` on 2026-12-11, without a new question to the maintainer, as following from the maintainer's decision `01a264d7` of 2026-12-11, "Spec nova que impõe", and from the maintainer's rule of 2026-11-25 and 2026-11-30 that an ADR that stops a plan is amended in the same Spec. These are the Praetor's words of closing and not an answer the maintainer gave to this question.
- effect: ADR-0493 amends ADR-0444 in the change that adds this PRD, with the exception named and narrow: one entry of Roundfix's own, which only denies, written and removed by the skills installation, only where `skills.authoring.claude` is declared. Core Features 15 to 20 state the change, and the Tasks that build them change the glossary and the guides that repeat the rule.

## Glossary

- adds: **Authoring Artifact**
- adds: **Authoring Write Guard**
- changes: **Author Subagent**
- changes: **Harness Permission File**

## Skills

- unchanged: command baseline apply — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant
- unchanged: command baseline assets sync — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant
- unchanged: command baseline capabilities check — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant
- unchanged: command baseline plan — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant
- unchanged: command baseline profile init — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant
- unchanged: command baseline profile show — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant
- unchanged: command baseline profile validate — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant
- unchanged: command baseline skills reconcile — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant
- unchanged: command baseline skills restore — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant
- unchanged: command baseline skills list — the shared Baseline guide describes the Authoring Write Guard report during baseline update. The required skills list and its output stay unchanged.
- unchanged: command baseline starters — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant
- unchanged: command baseline update — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant
- unchanged: guide docs/user-guide/commands/baseline.md — the Roundfix skill's baseline reference already sends a person to the skills stage of `roundfix baseline update`; the new report line and JSON member are described in `docs/user-guide/commands/baseline.md`, and that reference is a Governed Path outside this Spec's grant

## Decisions

- 2026-12-11: Is the rule about who writes a Spec's authoring files only written in the skills, or enforced? — "Spec nova que impõe" (DECISÃO DE MARCIO, ai-memory message `01a264d7`, relayed by the Praetor). The option chosen, as the brief of the supervising session states it: the session never writes `_idea.md`, `_prd.md`, `_techspec.md`, `_tasks.md` or `task_*.md` of a Spec except through the phase's Author Subagent; it is an enforcement and not only a written rule; the authoring models and today's fallbacks do not change; adopters receive it through the Baseline and reinstall their skills; the QA proves the flow in a session on Sonnet.
- 2026-12-11: When does the release that changes the Baseline ship? — Once, after Spec 0448 and the two new Specs are merged (DECISÃO DE MARCIO, ai-memory message `01a264e2`, relayed by the Praetor).
- 2026-12-12: When do the live Claude Code tests run? — “vamos skipar os testes do claude code e deixar para fazer na segunda em diante e se precisar de fix, fazemos outra spec depois” (Marcio, relayed by the Praetor in ai-memory message `01a26d01-cb0b-7743-bb61-2bbea7570c42`, received at 22:25 BRT). Only tests that actually start Claude Code move to the Supervisor after the server transition, from 14 December 2026 BRT onward. Any fixes they uncover belong in a separate Spec.
- 2026-12-12: Must live Claude Code tests wait for the server migration? — No. Marcio’s decision 104 at 22:42 BRT (ai-memory message `01a26d11-1ecf-7172-bcc3-f64dfbfa8f41`) supersedes only the server transition prerequisite in decision 101 at 22:25 BRT. From 14 December 2026 BRT onward, the Supervisor runs the deferred tests in the available environment without disrupting ongoing Runs. `dev-runs-test` remains available through 15 December 2026 BRT.
- 2026-12-13: What did decision 125 authorize for F3? — At 08:06 BRT Marcio approved the plan only (ai-memory `01a26f15-116f-7b82-a52d-b48a569e77d7`).
- 2026-12-13: May Roundfix implement and deliver that exact plan? — Decision 129, Marcio at 08:17 BRT, relayed by the Praetor in ai-memory `01a26f1f-9ffb-7c43-b101-b374e6b35c09` answering `01a26f1b-ecec-7182-889a-46c39952d60a` — “Autorizar a implementação e a entrega com emenda à ADR-0493, regra local e todos os testes. Preservar as configurações do Claude. Sem ativação, prova real antes de 14/12 BRT ou publicação por esta decisão. (Recomendada)”. The approval covers `implement`, `commit`, `push`, `pull_request` and `merge` through the official workflow with all gates, limited to `plano-f3.md` (SHA-256 `1ec4a33ff18fe8b8ec32360b28fc65c1f09352680518939de9dd89f07ad15f03`). The scope measurement in `governed-paths.txt` against Delivery Base `56cc33c4` found only the two Governed Paths for F3 identified in Project Constraints.
- delegated: 2026-12-11, prd
  - question: What happens to the record of a Task that a session executes itself, outside a Run?
  - options: (a) no exception, the write is refused and the session hands the record to an Author Subagent or sends the Task to a Run; (b) the guard lets a session change only the execution record of an existing Task file; (c) a Roundfix command writes the record
  - adopted: (a) no exception — it keeps one rule, adds no reading of file contents to the guard and matches the decision of 2026-12-11, which names `task_*.md` with no exception; it costs one subagent start for each Task a session executes itself
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-11, prd
  - question: When the Authoring Write Guard cannot run or cannot decide, does the call go on or stop?
  - options: (a) the call goes on; (b) the call stops
  - adopted: (a) the call goes on — a machine without a current Roundfix keeps working and the Doctor Command shows the gap, where stopping would halt every file write of a session on a machine that lacks the command
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-11, techspec
  - question: What is the name of the command the Authoring Write Guard's entry runs?
  - options: (a) roundfix hook authoring-write, under a new hook group; (b) roundfix phase guard, under the existing phase group; (c) roundfix guard authoring-write
  - adopted: (a) roundfix hook authoring-write — the hook group says that a harness runs the command, and the phase group holds commands a session runs
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-11, techspec
  - question: Does the Claude Code settings file join the Adopter Maintenance Paths of ADR-0447?
  - options: (a) no, and ADR-0447 stays as it is; (b) yes, by amending ADR-0447 in this Spec
  - adopted: (a) no — membership is by path, so the whole file, a person's permission rules included, would count as maintenance, and the amendment would put a change of the Release Plan into a Spec kept to the enforcement
  - under: Project Config
  - answer: none yet

Autonomous route: no person present; decisions taken from the brief of the supervising session of 2026-12-11, the Praetor's closing in ai-memory message `01a2656d` of 2026-12-11, the waiting Backlog Entry this Spec adopts and the research of the prd phase.

Closed by the Praetor in `01a2656d`, without a new question to the maintainer. These three are the Praetor's closings and not the maintainer's words:

- ADR-0444 changes, as `## Rule challenges` records. ADR-0493 was written with this PRD and ADR-0444 carries its notices. A settings file the adopter already has is merged without losing its entries, and the Doctor Command points out the missing entry (Core Features 16 and 20).
- The Spec is split. This Spec keeps the enforcement. Spec 0451 takes the list of required skills, the release asset and the removal of the twenty-two skills. The adopted Backlog Entry describes all three; its second and third parts now belong to Spec 0451, which links the entry here and adopts nothing.
- Any Author Subagent may write all five kinds (Core Feature 4).

Settled from the sources:

- The rule has no exception for a fix, a refactor, a typed skill, a small record or a correction of the plan. The decision of 2026-12-11 has none, and the waiting Backlog Entry named each case so that the maintainer could object; the Praetor's closing objected to none. The changes of ADR-0401 and ADR-0408 follow from that decision, so no Rule Challenge was put, and ADR-0494 records them.
- The guard covers the tool calls that create or edit a file by its path, and a write through a shell command is a stated limit (the brief, finding B). The Claude Code documentation read on 2026-12-11 names `Write` and `Edit` as those tools for a Markdown file.
- "Adopters receive it through the Baseline" is read with the least change (the brief, finding F): the root block states the rule and the reinstall step, and the recommendation of the Authoring Model Declaration reaches adopters as it does today. ADR-0465 does not change, so no Rule Challenge was put on it. The enforcement exists only where the adopter declares `skills.authoring.claude`, as the Praetor's closing says.
- A session a person starts as an Author Subagent counts as the Author Subagent: it runs the author's definition on the declared model, which is what the decision asks for.
- Outside deferral, a settings file that cannot be parsed is an error and is left alone, as installation already refuses a handwritten file at a generated subagent's name.
- The Delivery Type is `feat` and the surfaces are `cli` and `docs`. The request sets no date, so no deadline is proposed.
- ADR-0493 and ADR-0494 were written in the PRD phase, with the notices in the three amended ADRs, because the Praetor's closing asks for the amendment in the change that carries the plan. Both carry `knowledge: true` and a line in the export list.
- Open sources that share the context were inspected. The Backlog Entry of 2026-11-16 about the context a session and an Authoring Phase start with stays apart: it measures what an author reads, and this Spec is about who writes. The two entries of 2026-11-24, about an update of the skills that drops the model and effort headers and about an agent that updates the Baseline, stay apart: each changes another component. The entry about a rule or an ADR that must not block the project stays apart: it changes how every phase treats a rule. The advisory judge of 2026-12-11 suggested three pairs, each below an even chance: the entries of 2026-11-16 and about the blocking rule, answered above, and the entry of 2026-11-24 about the cancel command refusing a Spec that has only an Idea, which stays apart because it changes the cancel command and not who writes.

Sources consulted, as `docs/agents/secondbrain.md` requires:

- Secondbrain: `wiki/index.md` could not be read first, because this machine holds no checkout of the Secondbrain. The Indexus search `pesquisar_acervos` answered on 2026-12-11 with `wiki` results, and one page was read: `concepts/claude-code-hooks-e-automacao.md`. It supports the direction the maintainer chose: a rule in prose lowers the chance of a deviation, and a hook before the tool call removes it. It holds nothing about a hook that tells the calling subagent apart. Two pages the search listed were not opened and inform nothing here.
- Exa: not consulted. This session exposes no Exa tool, and the Research Subagent's sweep used web search and page fetch on primary documentation, which does not satisfy that requirement.
- Claude Code documentation read on 2026-12-11: <https://code.claude.com/docs/en/hooks>, <https://code.claude.com/docs/en/hooks-guide>, <https://code.claude.com/docs/en/sub-agents>, <https://code.claude.com/docs/en/settings>, <https://code.claude.com/docs/en/permissions>, <https://code.claude.com/docs/en/tools-reference>, <https://code.claude.com/docs/en/headless> and <https://code.claude.com/docs/en/agent-sdk/claude-code-features>. It informed Core Features 9 to 14: a project's hooks fire for calls made inside a subagent and receive the subagent's name; a hook process inherits the environment of the process that started Claude Code, which is how the Run Marker can reach the guard; a denial holds in every permission mode, which removed one doubt the Backlog Entry listed; a hook that fails lets the call through unless it is configured otherwise, which is why Open Question 2 exists; a headless session runs a project's hooks, which is how the QA can prove Success Metric 1; and a project's hooks load only from the folder the session starts in.
- Prior art, three installers that add a hook to the same settings file: <https://github.com/kendrick/working-memory-kit/pull/53>, <https://github.com/davenicoll/claude-heads/pull/12> and <https://pkg.go.dev/github.com/agent-jit/agentjit/internal/hooks>. Each merges its entry, leaves other entries alone and removes only its own; two refuse or skip a file that is not valid. Core Features 16 to 18 ask the same.
- For the 2026-12-13 amendment, the isolated checkout supplied no Secondbrain index. Indexus, Exa and ai-memory MCP tools were unavailable. The amendment relies on the supplied decisions, verified plan and scope measurement, with no new external validation.

### Verification and activation under the 2026-12-12 decision

- Task 04's installer stays in scope. Exercise it only in disposable fixtures. Task 12 runs every local QA row and test, including all four Surface Transcripts against the built product and Success Metric 2. Confine all settings writes to the fixtures and compare this repository's `.claude/settings.json` byte for byte with the Delivery Base.
- Task 06 keeps the opt-in Run Exemption Proof. Verify that the live test exists and skips without opt-in, run the hermetic checks and verify the report's provenance. Record `verdict: deferred`. This leaves Run safety unproven.
- Task 11's original repository activation does not run in 0450. Track it separately as pending until the Supervisor obtains a genuine safe Run Exemption Proof under the existing conditions in Open Question 4. Even a successful proof leaves the setting in place. Activation requires separate authorization both to lift the hold and to write the guard entry. Merging the installer implies neither release nor adopter rollout.
- Task 12 records the headless write matrix as `blocked (declared: Success Metric 1)` and retains `blocked (declared: Success Metric 3)` with its existing owner. Neither row passes on local evidence. Delivery follows the normal qualifying declared `partial` policy and all existing review and merge conditions, without a QA Archive Override.

### Verification of F3 under decision 129

- In separate disposable checkouts, exercise both project paths with deferral on, with and without a declaration. Cover absent settings, personal entries, an installed guard and invalid JSON. Compare existence, SHA-256 and mode before and after each run. Verify normal skill and author installation and repeat each flow to confirm stable generated files, lock entries and Project Config.
- For adopters with the setting absent or `false`, verify creation, addition, replacement, repeat installation and removal on withdrawal of the declaration. Check that personal hooks and permissions survive. Test invalid project values, User Config isolation, non-project targets and `--no-skills`.
- Run the named configuration, CLI and installer tests and normal Spec Verification. Task 12 repeats both paths with the audited binary, records stdout, stderr and exit status, checks text and Baseline JSON actions and compares settings and the actual changed paths against the grant. F3 from the review of `f75cf91b` stays open until the implementation commit, QA evidence and official review disposition under the existing two-round ceiling and Correction Review conditions.
- The Supervisor owns the real Run Exemption Proof from 14 December 2026 BRT onward, independent of migration and without disrupting ongoing Runs. Use the recorded Run runner and pinned Claude ACP adapter. Require live Run Events linking a native Write or Edit to its successful completion by tool call ID on the exact prompted file, verify its bytes and then apply Open Question 4. Neither fixtures nor a merge establish that proof.

## Open Questions

1. Open Authoring Question, not reserved: what happens to the record of a Task that a session executes itself, outside a Run? Found: the implement-task skill makes such a session set the Task's status, check its boxes and write its `## Result` with its own edit tools, and the decision of 2026-12-11 names `task_*.md` with no exception. Options: (a) no exception, recommended: the write is refused like any other, and the session hands the record to an Author Subagent or sends the Task to a Run, which keeps one rule and adds no reading of file contents; it costs one subagent start for each Task a session executes itself. (b) The guard lets a session change only the execution record of an existing Task file: standalone execution works as today, the guard has to read the file and the edit, and it narrows the maintainer's words. (c) A Roundfix command writes the record: no subagent start, one more command to build. Default until answered: (a), stated as Core Feature 6. Adopted on 2026-12-11 as a Delegated Decision of the supervising session, recorded under `## Decisions`; the maintainer's later answer wins.
2. Open Authoring Question, not reserved: when the guard cannot run or cannot decide, does the call go on or stop? Found: Claude Code lets a call through when a hook fails, unless the entry is configured to block on failure, which recent versions accept. Options: (a) the call goes on, recommended: a machine without a current Roundfix keeps working and the Doctor Command shows the gap; a failure is silent for the session. (b) The call stops: no write slips through a broken guard, and every file write of a session stops on a machine where the command is missing. Default until answered: (a), stated as Core Feature 12. Adopted on 2026-12-11 as a Delegated Decision of the supervising session, recorded under `## Decisions`; the maintainer's later answer wins.
3. Resolved on 2026-12-11. The 2026-12-12 decision leaves the settings grant unused in 0450. Decision 129 adds only the Project Config path specified in Project Constraints.
4. Before repository activation, the Supervisor must run the same opt-in test through the pinned adapter with real Claude Code. A safe verdict requires a successful run that writes the prompted file and records either `marker-seen` or `hooks-not-loaded` with the live evidence. Otherwise activation stays pending so that a Run cannot be refused its own Task record.
5. For the TechSpec: the oldest Claude Code that names the calling subagent to a hook. On an older one the guard could not tell an Author Subagent from the session and would refuse both. Default: the user guide and the Doctor Command's line name the oldest supported version. The TechSpec names it: Claude Code 2.1.69.
6. Resolved by Marcio on 2026-12-12. The Supervisor owns the live headless Sonnet matrix under Unreachable Acceptance, regardless of whether the Run host can start Claude Code.
