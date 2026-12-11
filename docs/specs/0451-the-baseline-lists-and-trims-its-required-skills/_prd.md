---
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: active
created: 2026-12-11
surfaces: [cli, infra, docs]
type: feat
---

# The Context-Driven Baseline lists and trims its required skills

The upstream catalog keeps the setups that the Setup Snapshots mirror, but it can learn which skills the modules of the Context-Driven Baseline require only by reading Roundfix's source. The modules also require twenty-two skills that the maintainer found unused across the adopters, and every adopter restores, checks and dispatches them all the same. This Spec gives the Baseline one public list of the skills each module requires, printed by a command and published with each release, and removes the twenty-two skills from that list without deleting anything an adopter holds.

## Project Constraints

- Identifier strategy: applicable — the Spec mints one identifier, the schema identifier `roundfix/baseline-required-skills/v1`, in the `roundfix/<name>/v<N>` form that the other machine-readable outputs of Roundfix carry. A module is named by the name it already has and a skill by its name in the upstream catalog; neither is renamed. Source: `docs/agents/domain.md`, `docs/agents/cli.md`.
- Authentication and HTTP: not applicable — the new command reads only what the binary embeds and makes no network call, and the release job uploads one more file with the credential it already uses for the binaries. No endpoint and no credential is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — the Spec changes two accepted decisions, by the maintainer's decision of 2026-12-11 recorded under `## Decisions`, and stays inside six. It changes ADR-0380, which rejected a partial set of the Inngest skills: "Requiring only some of the seven: rejected, because the catalog's setup". It changes ADR-0322: "The module requires the nine Python skills of". Both change through the lifecycle of `docs/agents/docs-layout.md`, in the Task that trims the modules, as Core Feature 9 says. It follows ADR-0495: "Each release publishes the same bytes as the asset". It keeps ADR-0350: "Nothing outside the Retired Skills set is ever deleted." It keeps ADR-0191: "Roundfix never deletes an installed skill tree." It keeps ADR-0448, because none of the twenty-two skills is in the bundle of a Skill Activation: "For every Skill Activation, each skill of its bundle is in the". It follows ADR-0250 for the seven modules it edits: "A Baseline module's version names one content, and the record step". It keeps ADR-0031: "The same workflow uploads the binaries as GitHub Release assets, keeping the Upgrade Command's existing channel fed." Five more records cite ADR-0191 or ADR-0350 and are listed only to record that they do not apply, each for the reason its line under the TechSpec's `## ADR Alternatives` gives. ADR-0204: "A later composition is one snapshot declaration and one profile." ADR-0206: "A skill removed without a named replacement is still dropped and never followed by a similar name or purpose". ADR-0360: "The Catalog Skill Bump is the only writer." ADR-0364: "A required external skill is checked only for presence." ADR-0393: "accept the numbers 1 and 2". Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: applicable — the Spec proposes protected tooling mutation and holds no grant yet. Its record is `proposed`, carries no grant date and grants nothing, so no Governed Path changes and no delivery operation runs until the maintainer answers, as the first entry of `## Open Questions` says. The proposal covers the release workflow, which gains the step that publishes the list; the seven Baseline modules that lose required skills, with the two embedded files derived from them; the Roundfix skill, which is a plugin declaration and must name the new command; and the two files this repository receives from its own Baseline. The proposal also covers the coverage record, which the TechSpec added because two tests are renamed. The TechSpec classified the list below by reading every rule of `internal/speccheck/governed.go`; the overlay probe that `docs/agents/specific-repository.md` requires runs tests, was not run, and is owed before the grant is asked, as the record says. The record also proposes the regeneration commands under its `## Sanctioned regeneration`. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`; Spec-contained proposed authorization record: `docs/specs/0451-the-baseline-lists-and-trims-its-required-skills/_authorization.md`; bounded proposed files: `.github/workflows/release.yml`, `internal/baseline/assets/modules/backend.json`, `internal/baseline/assets/modules/frontend.json`, `internal/baseline/assets/modules/go.json`, `internal/baseline/assets/modules/python.json`, `internal/baseline/assets/modules/rust.json`, `internal/baseline/assets/modules/tui-surface.json`, `internal/baseline/assets/modules/typescript.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/skill-dispatch.md`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/baseline.md`, `docs/agents/skill-dispatch.md`, `docs/agents/setup-context.json`, `docs/references/coverage-record.json`.

## Goals

- The upstream catalog reads the skills each Baseline module requires from one command and from each release, without reading Roundfix's source.
- The list a release publishes is, byte for byte, the list its binary prints.
- No Baseline module requires or dispatches any of the twenty-two skills, and every other required skill and dispatch entry stays as it is.
- An adopter's update deletes no installed skill because of the cut, and the adopter can read how to remove the copies it no longer wants.

## User Stories

1. As the maintainer of the upstream catalog, I want to read the skills each Baseline module requires from a command and from a release, so that the catalog's setups follow what the Baseline requires without my reading Roundfix's source.
2. As the maintainer who cuts a release, I want the release to publish the list its own binary prints, so that the catalog and the adopters read the same list.
3. As the maintainer of an adopter, I want the Baseline to stop requiring skills that nobody uses, so that an update restores, checks and dispatches only skills that are used.
4. As the maintainer of an adopter, I want my installed copies left where they are and a written way to remove them, so that an update deletes nothing I did not choose to delete.
5. As an Agent working in an adopter, I want the skill dispatch guide to name only skills the Baseline requires, so that I am never told to load a skill the repository may not hold.

## Core Features

1. `roundfix baseline skills list` prints the **Required Skills List**: for each module the binary embeds, the module's name and the skills that module requires. The command reads only the embedded modules. It runs in any directory, needs no adopted repository and no network, and writes nothing.
2. With `--format json` the command prints one JSON document of the shape `{"schema":"roundfix/baseline-required-skills/v1","modules":[{"module":"<name>","skills":["<skill>"]}]}`. The key is `schema`. There is one entry per module, and a module that requires no skill appears with an empty list. Modules are sorted by name and each module's skills alphabetically. A skill that two modules require appears under each. Two runs of the same binary print the same bytes. The document goes to stdout and the command exits 0.
3. `--format` accepts `text` and `json`, with `text` as the default, as the other commands of `roundfix baseline skills` do. The text form shows the same modules and skills in the same order for a person to read, and says so when a module requires none. An unknown format is refused as a usage error with exit 2 and writes nothing to stdout. The usage error of `roundfix baseline skills` without a command names `list` with the commands it already names, and the help of the group and of the command describes `list`.
4. Each release publishes the asset `baseline-required-skills.json`. Its bytes are exactly what that release's binary prints for `--format json`, produced in the release job by a binary built for that release. When the list cannot be produced, the release job fails before it publishes anything. The Upgrade Command never selects the asset as a binary.
5. These twenty-two skills leave the required skills of their modules, and the dispatch entry of each leaves the same module:
   - `backend`: `inngest-middleware`, `inngest-setup`, `vertical-slice-architecture`;
   - `frontend`: `core-web-vitals`, `fixing-motion-performance`, `frontend-docs`, `motion`, `react-hook-form-zod`, `tanstack-table`, `wcag-audit-patterns`, `web-design-guidelines`;
   - `go`: `golang-lint`;
   - `python`: `fastapi`, `developing-with-streamlit`;
   - `rust`: `clap-rust`, `cut-release`, `rust-cli`;
   - `tui-surface`: `bubbletea`;
   - `typescript`: `architectural-analysis`, `business-storyteller`, `git-rebase`, `typescript-advanced`.

   Afterwards no module requires or dispatches any of them, the Required Skills List names none of them, and every other required skill and dispatch entry is unchanged. The `rust` module keeps `rust-expert` and the `tui-surface` module keeps `tui-design`; no module and no Baseline Profile is removed.
6. None of the twenty-two becomes a **Retired Skill**. An approved `roundfix baseline update` deletes no copy and no lock entry of them and lists none of them as retired. Its preview offers none of them as a Missing Required Skill. The Doctor Command reports the Repository Skill Set ready whether the copies are installed or not. ADR-0350 already gives that behavior to a skill outside the set: "and Doctor ignores unrequired installed skills."
7. After an adopter's update, its skill dispatch guide holds no entry for any of the twenty-two skills, and every other entry is unchanged.
8. Each of the seven edited modules ships under its next version, so an adopter's Baseline plan shows the modules as changed.
9. The Spec records the cut as a decision and amends ADR-0380 and ADR-0322 in the same Task that trims the modules. After the amendment the `backend` module requires five of the seven Inngest skills and the `python` module seven of the nine Python skills, and the records say that a skill may leave the required skills without becoming a Retired Skill. ADR-0380 is the rule the cut changes for Inngest: "Requiring only some of the seven: rejected, because the catalog's setup".
10. The glossary defines the Required Skills List. Its definition of Retired Skill says that a skill is retired only when Roundfix names it in the Retired Skills, that a skill which only leaves a module's required skills is not one, and that the `backend` module no longer requires all seven Inngest skills.
11. The user guide of the Baseline Command describes `list`: its two formats, the shape and the schema identifier, the ordering, and the release asset with the statement that it holds the bytes the command prints. The Roundfix skill names the command, as `docs/agents/cli.md` requires of a command change.
12. The user guide gains a passage for adopters about the cut. It names the twenty-two skills by module. It names the commands an adopter runs to take the release: the Upgrade Command, then `roundfix baseline update` with its preview and approval. It names the check that validates the result: the Doctor Command reports the Repository Skill Set ready, and a second update preview plans no change. It tells how to remove the copies by hand, the way the guide already tells for a kept copy of a Retired Skill: the skill's folder, the harness's entry for it and its lock entry. It says that removal is the adopter's choice and that no Roundfix command performs it. The notes of the release take their text from this passage.
13. This repository takes its own changed Baseline. Its skill dispatch guide loses the entries of `bubbletea` and `golang-lint`, the record of its Baseline follows, and the check that this repository's Baseline is current passes. Its installed copies of those two skills and their lock entries stay.

## User Experience

A person or a script runs `roundfix baseline skills list` anywhere, with or without a repository.

- Without `--format`, or with `--format text`, the command prints each module with the skills it requires, in the order of the JSON form. A module that requires none says so.
- With `--format json` it prints one JSON document and nothing else on stdout.
- With another value it prints the usage error on stderr, exits 2 and prints nothing on stdout.
- `roundfix baseline skills` without a command names `restore`, `reconcile` and `list` in its usage error.

The maintainer of the catalog downloads `baseline-required-skills.json` from a release and reads the same document the released binary prints.

An adopter that updates sees the seven modules as changed in the plan, sees no skill deleted and none of the twenty-two offered for restore, and finds the dispatch entries gone from its skill dispatch guide. The copies stay installed until the adopter follows the guide's passage and removes them.

## Non-Goals / Out of Scope

- Retiring the twenty-two skills, or deleting an installed copy or a lock entry of them, in an adopter or in this repository.
- A Roundfix command that removes an installed skill.
- Writing a Setup Snapshot, a Vendored Skill or an entry of the skills lock. Only the Catalog Skill Bump writes them. The snapshots keep listing the twenty-two skills until that bump pins them to the commit the catalog returns, and `roundfix baseline skills restore` keeps restoring whatever the snapshot of a built-in profile lists.
- The pin itself. It is a prerequisite of the release and not a Task of this Spec: after this Spec's commit with the trimmed modules is merged, the supervising session sends its revision to the catalog's repository, that repository merges its pending change and returns a commit, and a Catalog Skill Bump pins the Setup Snapshots to that commit before the release. The supervising session that prepares the release owns the evidence: the catalog's message with the commit, and a bump at that commit whose second Baseline update changes nothing.
- Cutting the release, and writing its changelog, version files, tag or notes. The release ships once, after Spec 0448, Spec 0450 and this Spec are merged.
- The catalog's side: its setups, its check against the list and its pull request.
- The text of other upstream skills that points to a skill that left, such as the Go skills that name `golang-lint`. They are upstream-managed.
- A list by Baseline Profile, by Skill Activation or by Repository Capability, and dispatch triggers or conditions inside the list.
- Renaming the `schemaVersion` key of the other outputs of `roundfix baseline`.
- Removing the `rust` module, its Baseline Profile or its setup.
- What `roundfix skills list` recommends. It mirrors this repository's lock entries, which this Spec does not write, so it keeps naming `bubbletea` and `golang-lint`.
- Bringing a skill back, or adding one. A skill that proves needed returns alone, in a later change.
- The Author Subagent enforcement, which Spec 0450 owns.

## Success Metrics

1. Success Metric: at the first release that carries this Spec, the published asset `baseline-required-skills.json` equals, byte for byte, what that release's binary prints for `--format json`, and names none of the twenty-two skills.
2. Success Metric: the commit the catalog returns for the pin was checked by its maintainer against the Required Skills List printed at this Spec's merged commit, as the catalog's message states.
3. Success Metric: in every adopter updated to that release during its first 14 days, the update's preview offers none of the twenty-two as a Missing Required Skill, the update deletes no copy of them, and the Doctor Command reports the Repository Skill Set ready.
4. Success Metric: the number of the twenty-two skills that return to a module's required skills in the 30 days after the release is recorded, with the work that missed each one. The expected number is zero, and a return is the maintainer's decision, one skill at a time.

## Unreachable Acceptance

- criterion: Success Metric 1
  criterion: Success Metric 2
  criterion: Success Metric 3
  criterion: Success Metric 4
  reason: each needs the published release, the catalog's repository or an adopter's repository, which exist only after this Spec is merged and the release is cut, and which a Run cannot reach
  satisfied-by: the supervising session that prepares the release compares the published asset with the released binary's output and keeps the catalog's message with the pinned commit; the adopters' update reports and any return of a skill are recorded as a Backlog Entry within 30 days of the release

## Idea-stage judgment

- item: the request of 2026-12-11 that the Backlog Entry adopted by Spec 0450 records, judged whole before it was split
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: no (0.24)
- unverified_assumption: no (0.23)
- market_question: no (0.07)
- verdict: not indicated
- stage: not run
- shape: not applicable

## Rule challenges

None.

## Glossary

- adds: **Required Skills List**
- changes: **Retired Skill**

## Decisions

- 2026-12-11: Does the Baseline publish the skills it requires, and in what form? — Yes: the command `roundfix baseline skills list --format json`, the schema `roundfix/baseline-required-skills/v1`, the same bytes published as the release asset `baseline-required-skills.json`, read from the required skills of the Baseline modules (DECISÃO DE MARCIO, ai-memory message 01a264e2, 08:34 BRT; the contract relayed by the Praetor in 01a264e5, 08:37 BRT; the format agreed with the catalog's repository in messages 01a26529 and 01a2652e). See ADR-0495: "The command reads no repository and writes nothing."
- 2026-12-11: When does the changed Baseline ship? — Once, in the next release that changes the Baseline, after Spec 0448 and the two new Specs are merged; its notes say what each project runs to update and how it validates (same message 01a264e2).
- 2026-12-11: Which skills does the Baseline stop requiring? — The twenty-two that Core Feature 5 lists, from every module's required skills and the matching dispatch entries. Every skill that is used stays, also one with one to three loads, and `grill-with-docs` stays because `write-idea` invokes it. The `rust` module keeps no required skill or leaves the catalog, whichever is simpler, since no repository adopts it. If quality drops, a skill comes back one at a time (DECISÃO DE MARCIO, ai-memory message 01a264f0, 08:49 BRT; the final list by the Praetor in 01a264f6).

- delegated: 2026-12-11, prd
  - question: Do the installed copies of the twenty-two skills leave the adopters with the update, as the copies of a Retired Skill do?
  - options: the copies stay and the release's notes say how to remove them; the twenty-two join the Retired Skills and an approved update deletes each copy it proves unedited
  - adopted: the copies stay and the release's notes say how to remove them — a Retired Skill is refused in every module, bundle and Setup Snapshot, and the maintainer wants any of the twenty-two able to return alone
  - under: Project Config
  - answer: none yet

Autonomous route: no person present; decisions taken from the briefs of the supervising session of 2026-12-11, the maintainer's decisions in ai-memory messages 01a264e2 and 01a264f0, and the Praetor's split in ai-memory message 01a2656d.

- The Praetor split the first plan of the single release on 2026-12-11 (ai-memory message 01a2656d-38ae-7eb3-a9b1-544e03c84b6a, 11:06 BRT). This Spec takes the list command, the release asset and the cut, and starts now; the catalog's pull request 191 waits for its commit. Spec 0450 takes the Author Subagent enforcement and adopts the Backlog Entry of the whole request, so this Spec adopts no source.
- The Delegated Decision above is the point the split agreed (same message). The supervising session adopted it; this authoring records it.
- The Delivery Type is `feat` and the surfaces are `cli`, `infra` and `docs`: the Spec adds a command, a step of the release job and guide text.
- `--format` takes `text` as the default and `json`, as the other commands of `roundfix baseline skills` do (the session's brief).
- A module that requires no skill appears with an empty list, because the agreed format holds one entry per module (messages 01a26529 and 01a2652e).
- The `rust` module stays and keeps `rust-expert`, which is not among the twenty-two; that is the simpler of the two outcomes the maintainer allowed.
- The changes of ADR-0380 and ADR-0322 follow from the maintainer's list in message 01a264f0, which names `inngest-middleware`, `inngest-setup`, `fastapi` and `developing-with-streamlit`, so no Rule Challenge was put. The record of the cut and the two amendments belong to the Task that trims the modules; the number 0496 is reserved for that record.
- The decisions set an order of delivery and no date. No deadline is proposed.
- The maintainer asked for no release with this Spec, so the proposed record names no `release` operation.
- The notes of the release are written with the release, which this Spec does not cut; the Spec delivers their text as the guide's passage of Core Feature 12.
- This project's ai-memory inbox was empty when the PRD was written.
- Secondbrain: the Indexus search `pesquisar_acervos` answered on 2026-12-11, and its excerpts were read; `wiki/index.md` and the pages themselves were not opened, which is a limitation. `raw/files/capturas-legadas/secondbrain/_triaged/2026-10-15-sete-licoes-do-history-do-roundfix.md` records that a required skill set once failed the Doctor Command in three of four consuming repositories after a release; it is why Core Feature 6 and Success Metric 3 hold the cut to the Doctor Command and the update preview. `raw/files/capturas-legadas/secondbrain/_triaged/2026-10-16-validacao-externa-do-history-so-com-archive-records.md` records the maintainer's wish for a lean Baseline, which agrees with the cut. `projects/fluxus/mirror/docs/references/2026-10-20-autorizacao-de-tooling-para-a-baseline-do-roundfix-0.100.md` records the adopters' rule to update existing skills and ask before adding one; it covers no removal, which agrees with leaving the copies to each adopter. No result named any of the twenty-two skills.
- Web: the Research Subagent searched and read the web on 2026-12-11; this authoring cannot confirm that the search ran through Exa MCP, which is a limitation. https://developer.hashicorp.com/terraform/registry/providers/publishing and https://axodotdev.github.io/cargo-dist/book/reference/schema.html show tools that publish a JSON manifest with a versioned shape as a release asset, the second one the same document its command prints; they support the asset and the versioned identifier and changed nothing. https://github.com/microsoft/vscode-discussions/discussions/1 and https://docs.brew.sh/Manpage show tools that leave installed items in place when a recommended set shrinks and make removal a separate, explicit act; they support the Delegated Decision.

## Open Questions

1. Does the maintainer grant the operations and the Governed Paths this Spec needs? This is a Reserved Question, so it waits for the maintainer and no option is adopted. The options are: grant the operations `implement`, `commit`, `push`, `pull_request` and `merge`, the bounded proposed files of the Tooling authority row and the commands under the record's `## Sanctioned regeneration`, after the TechSpec measured them (recommended); grant only part, and the Spec drops or defers what is left out; or refuse, and the Spec does not go to delivery. Until the answer the record stays `proposed`, no Governed Path changes and the Spec is not decomposed.
2. Does the commit the catalog returns for the pin keep the trees of `bubbletea` and `golang-lint`? This repository's lock records both, and the Catalog Skill Bump refuses a locked skill the catalog no longer publishes. The default is that the catalog trims its setups and keeps the trees, so the bump runs with both copies installed. If the catalog removes the trees, removing this repository's two copies becomes a step of the pin that the maintainer authorizes, outside this Spec. The supervising session confirms which with the catalog's repository before the pin.
