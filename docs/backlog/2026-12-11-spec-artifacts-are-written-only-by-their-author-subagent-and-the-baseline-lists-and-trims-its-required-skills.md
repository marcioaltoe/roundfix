---
type: feat
status: open
created: 2026-12-11
spec: null
reason: null
waiting_on: the maintainer's answer to the Rule Challenge on ADR-0444 asked in the prd Authoring Phase of Spec 0450
since: 2026-12-11
---

# Spec artifacts are written only by their Author Subagent, and the Baseline lists and trims its required skills

This entry holds Spec 0450 while its PRD waits. The Spec folder `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/` does not exist yet: the prd Authoring Phase started on 2026-12-11 with no person present, found that a rule blocks the goal, and wrote no PRD. The Phase Record holds the start of the phase.

## Opportunity

Three changes ship in one release, by the maintainer's decisions of 2026-12-11.

1. In Claude Code, a session never writes a Spec's `_idea.md`, `_prd.md`, `_techspec.md`, `_tasks.md` or `task_*.md` except through the phase's Author Subagent. It is an enforcement and not only a rule a skill states. The authoring models and their fallbacks do not change. Adopters receive the Authoring Model Declaration guidance through the Baseline and reinstall their skills. The QA proves the flow in a session on Sonnet.
2. A command, `roundfix baseline skills list --format json`, prints the required skills of every Baseline module under the schema `roundfix/baseline-required-skills/v1`: `{"schema":"roundfix/baseline-required-skills/v1","modules":[{"module":"core","skills":["..."]}]}`, one entry per module, modules sorted by name, skills sorted alphabetically, the module name being the module file's basename. The release publishes the same bytes as the asset `baseline-required-skills.json`. The skills repository checks its setups against it.
3. Twenty-two skills leave every module's `requiredSkills` and the matching `skillDispatch` entries: architectural-analysis, vertical-slice-architecture, core-web-vitals, fixing-motion-performance, frontend-docs, motion, react-hook-form-zod, tanstack-table, wcag-audit-patterns, web-design-guidelines, typescript-advanced, inngest-middleware, inngest-setup, golang-lint, bubbletea, fastapi, developing-with-streamlit, clap-rust, rust-cli, business-storyteller, cut-release and git-rebase. Every skill that is used stays. A skill returns one at a time if quality drops.

After the commit that trims the modules exists, the supervising session sends its hash to the skills repository, which merges its own change and returns a commit. The Catalog Revision is pinned to that commit before the release. The returned commit is an external event: the pin is a prerequisite of the release with the supervising session as its evidence owner, never a Task that invents the commit.

## Value

Authoring and re-authoring Specs is the largest token cost of a supervising session. In one adopter, over seven days, the PRD skill used 170M tokens, the TechSpec skill 89M, the Tasks skill 76M and the Roundfix skill 43M, because a skill an Agent activates runs on the session's model and in the session's context. With the enforcement, project sessions open on Sonnet and the declared authoring model is spent only inside an Author Subagent. The twenty-two skills were loaded by no session in the measured period, and each release with a new Baseline makes every adopter update its Baseline and skills, so the three changes ship once.

## Shape

Non-binding, from the research of the prd phase.

- The enforcement is a harness hook that runs before a file-writing tool call and denies a write to one of the five artifact kinds under the Spec Root unless an Author Subagent makes it. Claude Code gives such a hook the name of the subagent that made the call, and a project's hooks also fire for calls made inside subagents. The refusal tells the session to hand the phase to its Author Subagent and not to write the file by another route.
- The hook exists only for a repository that declares `skills.authoring.claude`, and installation removes it when the declaration leaves.
- An Agent of a Run writes the `## Result` of its own Task file with its edit tools, so a Run session is never denied; the Run Marker tells it apart.
- A write through a shell command is not parsed. That limit is stated, and the guidance covers it.
- Codex gives its pre-tool hook no identity of the calling agent, so Codex and OpenCode keep the written rule only.

## Rule challenges

- rule: ADR-0444, `docs/adr/0444-roundfix-writes-a-harness-permission-file-only-as-a-list-the-user-saw-and-confirmed.md`
- imposes: Roundfix writes a project's Harness Permission File in one case only, the Flow Command List a person saw and confirmed with `roundfix permissions`; "Nothing else in Roundfix writes such a file", and `roundfix baseline update` and `roundfix skills install` never apply it. Its options refuse a write "at installation or at a Baseline update" and refer the subject of hooks to ADR-0371, which refused a hook merged into `.claude/settings.json` as the Baseline's own mechanism.
- prevents: installation writing the hook that enforces the rule into `.claude/settings.json`, the only project file where Claude Code reads a hook that governs the main session; adopters receiving the enforcement by reinstalling their skills, as the decision of 2026-12-11 says; installation removing the hook when a repository stops declaring Author Subagents
- asked: 2026-12-11, prd
- answer: waiting
- effect: none until the maintainer answers; the rule binds and no PRD is written

The question, whole: the maintainer decided on 2026-12-11 that the rule about who writes Spec artifacts is enforced and that adopters receive it by reinstalling their skills. In Claude Code an enforcement is a hook, and a hook that binds the session lives in the project's settings file, which ADR-0444 lets Roundfix write only as a confirmed permission list. Reading of the rule: it exists so that no command is granted to a session without a person's yes, and so that a Baseline update never writes tooling configuration nobody asked for. It does not look out of date. It was written for entries that allow, and it did not consider an entry that only denies, in a repository that asked for Author Subagents by declaring them in Project Config.

- change (Recommended) — amend ADR-0444 through the ADR lifecycle: besides the confirmed Flow Command List, the skills installation, which the Baseline update also runs, writes and removes one entry of Roundfix's own in the project's Claude settings file, the hook that denies Spec artifact writes, and only in a repository that declares `skills.authoring.claude`. Consequence: every adopter gets the enforcement by reinstalling, as decided; a Baseline update changes a Governed Path of the adopter without a separate yes, on the strength of the declaration; the entry can deny and can never allow.
- change, with a confirmation — amend ADR-0444 to add a second confirmed case: the hook entry is shown and written only with the digest of its preview, as `roundfix permissions` does today, and installation only reports that it is missing. Consequence: nothing is written without a person's yes, and each repository needs that yes once before the enforcement exists.
- keep — Roundfix writes nothing to the file. It ships the command the hook runs and the guide shows the entry; each repository adds it under its own grant, and Doctor reports a repository that declares Author Subagents and lacks it. Consequence: reinstalling does not deliver the enforcement, each adopter needs a grant and an edit, and ADR-0444 gains its Kept Line.
- retire — ADR-0444 leaves and any command may write a Harness Permission File. Consequence: the protection of the permission list goes with it; not recommended.

## Open authoring questions

Each waits with the Rule Challenge, so that one round answers all.

1. Does the Spec keep both contexts, or split in two? Found: the enforcement changes the authoring flow, and the list and the trim change the Baseline's skill catalog; together they need about six implementation Tasks and the QA gate, above the reference of four, and the trim's commit is what the skills repository waits for, while only the enforcement waits on the Rule Challenge.
   - Split (Recommended): Spec 0450 keeps the enforcement and a second Spec takes the list, the release asset and the trim; both merge before the single release. The second Spec can start now.
   - Keep one Spec, as the plan of the first Spec was approved to hold the list contract. The trim then waits with the Rule Challenge.
   - Reserved: yes. The recommended option differs from a recorded answer, the approval that put the list contract in this Spec's plan.
2. Which Author Subagent may write which artifact? Found: the skills make the PRD phase set the status of `_idea.md`, and the TechSpec phase write the minimal `_prd.md` of a fix or a refactor.
   - Any Author Subagent may write any of the five kinds, and the skills keep saying which phase writes what (Recommended): the flows the skills prescribe keep working and the session still writes none.
   - Only the artifact's own phase: the skills change so that the session starts the owning phase's Author Subagent for each of those writes, with more starts and more cost.
   - Reserved: no.
3. What happens to the installed copies of the twenty-two skills in a repository that already has them? Found: a skill that only leaves `requiredSkills` is not a Retired Skill, so an update neither deletes nor reports its copy, and the copy keeps its line in every session's skill list.
   - The copies stay and the release note says how a project removes them (Recommended): it is what the decision says, nothing is deleted by Roundfix, and a skill that returns is required again without a code change to a retired set.
   - The twenty-two join the Retired Skills: an approved update deletes each copy it proves unedited, the asset sync drops them from every Setup Snapshot, and a skill that returns must first leave the retired set.
   - Reserved: no.

## What follows from the decisions

The PRD will state these without a question, because the decision of 2026-12-11 or the list of skills asks for them. Each is named here so that the maintainer can object in the same round.

- "The session never writes" has no exception for a fix or a refactor, a skill a person typed, a small record or a plan correction. The route of a fix or a refactor is handed to the Author Subagents, which changes the second half of ADR-0408. A typed authoring skill hands over too, which narrows a sentence of ADR-0401. The records the session writes into a PRD today (a Delegated Decision, the user's later answer, the lines of the `unattended` Skill Mode, the Tooling authority row after a grant) and the corrections it makes to a Task file go through an Author Subagent. When no Author Subagent can start, the phase waits.
- Removing inngest-middleware and inngest-setup contradicts an option ADR-0380 refused, "Requiring only some of the seven". The list of 2026-12-11 names both, so ADR-0380 is amended.
- Three Go skills that stay required point a reader to golang-lint, in upstream text this repository does not edit. A test and the rust guide keep the dispatch of cut-release today.
- The rust module keeps rust-expert as its only required skill and stays in the catalog.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: no (0.24)
- unverified_assumption: no (0.23)
- market_question: no (0.07)
- verdict: not indicated
- stage: not run
- shape: not applicable

## Not verified

- Whether the Claude runtime of a Run loads a project's hooks, and whether the hook's process sees the Run Marker. If the first is true and the second false, every Run on that runtime would be denied its own `## Result`. A real Run has to prove it.
- Whether a hook's refusal holds in a session that bypasses permission prompts. The documentation says a blocked call "stays blocked, whichever settings file the hook comes from", and says nothing direct about that mode. The QA has to prove it in such a session.
- Whether a hook that a skill's own header declares would be enough. It binds only a session that activated the skill, it leaves a write without the skill unguarded, and a refresh of the skills drops it with the header.

## Source

- The maintainer's decisions of 2026-12-11, relayed by the Praetor in ai-memory: `01a264d7` ("Spec nova que impõe"), `01a264e2` with the Praetor's `01a264e5` (the single release and the list contract), `01a264f0` with the Praetor's list `01a264f6` (the twenty-two skills) and the Praetor's order `01a26523` (the hash, the returned commit and the pin). The format of the list was agreed with the skills repository in `01a26529` and `01a2652e`.
- The open Backlog Entry of 2026-11-16 about the context an Authoring Phase starts with stays apart: it measures what an Author Subagent reads, and this entry is about who writes.
- Claude Code documentation read on 2026-12-11: <https://code.claude.com/docs/en/hooks>, <https://code.claude.com/docs/en/sub-agents>, <https://code.claude.com/docs/en/settings>, <https://code.claude.com/docs/en/permissions>. Codex: <https://learn.chatgpt.com/docs/hooks>.
