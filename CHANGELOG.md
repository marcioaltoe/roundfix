# Changelog

All notable changes to Roundfix are documented in this file.

## [0.159.5] - 2026-12-21

### Fixes

- Codex pre-PR reviews verify the assigned session, model, and reasoning effort even when the ACPX record contains a long message history.

## [0.159.4] - 2026-12-17

### Guidance

- Daemon-assigned Agents defer affected full-unit test commands that the Daemon owns and record the reason and any focused evidence at handback.
- Supervisors start another Delivery Queue wait after handling a returned event while the queue is still live.

## [0.159.3] - 2026-12-15

### Guidance

- Supervisors follow Runs and Delivery Queues in the background on clients that can notify the session on completion, with one blocking command as the fallback.
- Daemon-assigned Agents record the message ID, sender, and exact inbox reply owed in the Task Result or QA Report for the Supervisor to send after the Run.

## [0.159.2] - 2026-12-15

### Fixes

- Codex selection verification accepts subsequent prompts on a live ACPX session when the session identity and assigned model and reasoning effort are proven.

## [0.159.1] - 2026-12-15

### Fixes

- Codex prompt verification distinguishes permission replies from the final prompt response when they reuse the same JSON-RPC ID.

## [0.159.0] - 2026-12-14

### Baseline and authoring

- `roundfix baseline skills list --format json` prints the skills each Baseline module requires. The release includes the same list as `baseline-required-skills.json`.
- The Baseline removes 22 unused skill requirements across the backend, frontend, Go, Python, Rust, TUI and TypeScript modules.
- Repositories that declare Author Subagents route Spec authoring writes through them. Claude Code can enforce this with the Authoring Write Guard, and projects can defer its installation with `skills.defer_claude_authoring_guard`.

### Fixes

- Codex preserves the selected reasoning effort when Roundfix replaces a session after a failed resume.

## [0.158.0] - 2026-12-12

### Delivery and token usage

- `roundfix deliver wait` waits silently until an item parks or merges, a decision needs attention, or the queue stops. Use `--json` for scripts.
- A Delivery Retry can verify retained work without another Agent turn when the previous Verification failed solely for a documented environment cause. If the evidence is insufficient, the ordinary retry applies.
- Run and delivery reports break token usage down by stage and show pre-PR review consumption separately.

### Fixes

- Pre-PR review can classify a Codex answer that follows CLI warnings.

### Known issue

- When Codex replaces a session after a failed resume, the new session can use its default reasoning effort instead of the selected profile's effort. The Run can report the requested effort even when the prompted session used a different value.

## [0.157.0] - 2026-12-10

### The recommended models leave Luna, and the Doctor Command checks the model declaration

- **A new Recommended Profile snapshot (2026-12-09).** No category outside `review` is recommended on a Luna model, and `review` runs on `codex` / `gpt-6.2-sol` / `low`, with `codex` / `gpt-6.1-sol` / `high` as its fallback. Every other category keeps its selection.
- **`roundfix doctor` warns about a drifted model declaration.** It points out, as warnings, an Authoring Model Declaration that differs from the Recommended Authoring Declaration and a Claude auto-compact window that is missing or above the Recommended Auto-Compact Window.

### Fixes

- **An Archive Record keeps its outcome when its pull request is recorded.** The archive no longer shortens a Spec's outcome to the bytes left by a front matter that grew with a QA Archive Override's approval and reason, so the pre-PR review no longer parks the item on a cut outcome.
- **The repository Verification at settlement runs after a declared Verification failure.** When a Task's declared Verification fails, the Daemon still runs the repository Verification at settlement, so a break it alone catches is reported in the same attempt.
- **A stray `.git` directory above the temporary root breaks no test.** Checks that read reports outside Git accept an empty `.git` directory above the temporary directory, and still refuse broken linked worktrees and corrupt `HEAD` metadata.

## [0.156.0] - 2026-12-09

### A machine restricts the runtimes its Runs select

- **`runs.allowed_runtimes` in User Config.** A list of runtime names that Runs on this machine may select. Profile resolution drops every preferred or fallback selection whose runtime the list does not name, and the first allowed fallback becomes the preferred; preflight, `roundfix profiles validate` and every Run see the restricted profile. A category left with no allowed selection fails with `profile <category> has no selection whose runtime runs.allowed_runtimes allows (<list>)`, so `roundfix deliver start` and `roundfix implement` refuse before a Run exists. An unknown runtime name fails validation, and a Project Config value is ignored with a warning. Absent or empty, every runtime stays allowed.

### An Author Subagent delegates its sweeps to the Research Subagent

- **Delegation by default.** The generated Author Subagents and the four authoring skills send codebase, knowledge-base and web sweeps to the Research Subagent and write from what it returns, within an Author Reading Budget of 20 own reading calls per authoring. A session continues the same Author Subagent at most once; after that it starts a fresh one with the brief, the answers and the phase's files.
- **The Reader Subagent.** The Authoring Model Declaration accepts `skills.authoring.claude.reader`, a model and an effort, and installation generates a subagent that reads the files its caller names, such as a log, command output or a diff, and returns a summary with the lines that support it. **Repositories that already declare the key need this version: earlier versions refuse it while parsing `.roundfixrc.yml`.**
- **The Recommended Authoring Declaration for Claude Code** names models without a version: Idea, PRD and TechSpec on `fable` `high` with the fallback `opus` `high`; Tasks on `opus` `high`; research on `sonnet` `medium`; the reader on `haiku` `low`. ADR-0460.

### Fixes

- **A Task Agent is bounded only by Governed Paths and hands back after whole test units.** The `implement-task` and `write-tasks` skills read a Task's tooling authorization as the list of Governed Paths it may touch, not as the whole set of files the Task may change: ordinary paths a Task needs are recorded, not refused. Before handing back, the Agent reruns each whole test unit it touched, after the repair's last edit, rather than a name-filtered subset. Adopters receive the skills at their next `roundfix baseline update`. ADR-0470.
- **The HTTP route candidate collection skips test files and names what exceeds its bound.** The collection reads no file under a `tests`, `test`, `__tests__` or `e2e` directory and no `*.test.*` or `*.spec.*` file. When route sources still exceed 256 files or 2,097,152 bytes, the refusal names the bound, the measured files and bytes and the five largest files, and `roundfix baseline update`, `roundfix baseline plan` and `roundfix release plan` show its Next action. ADR-0466.

### Performance

- **The Baseline asset sync starts far fewer Git processes**, and the repository's own verification spends less time and runs on Linux. No flag, output or exit code changes.

## [0.155.3] - 2026-12-06

### Fixes

- **`spec check` refuses a migration whose list tests are named nowhere.** `SC-MIGRATION-CONSUMERS-UNNAMED`, an error, names each tracked test file that cites a Migration Directory (a directory named `migrations`, `migration` or `migrate`) or two or more of its file names, when a pending Task creates a file there and names that test neither under `## Context` or `## Consumers` nor through its Integration Checkpoint. The check reads tracked files only, and `deliver start` refuses the Spec before a Run. The write-tasks skill now names the consumers of a migration, of a command's exact output and of an exact contract, and how to find them. ADR-0459.
- **The roundfix skill's deliver reference names the Decision Needed Line** that `roundfix deliver status` prints since 0.155.2.

## [0.155.2] - 2026-12-06

### Fixes

- **A Run Agent never sends a cross-project message.** Every prompt the Daemon gives an Agent (Task, QA, batch and review) says that inside a Run it sends no decision request, finding or Spec event through ai-memory or any other channel, and records a decision it needs on a `Decision needed: <question>` line of the Task's `## Result`, or in the QA report. At settlement the Daemon journals those questions in the Task's settlement event and progress, and `roundfix deliver status` prints `Decision needed: <slug> <task>: <question>` for each one of a running or parked item; the Task settles as before. The `implement-task` and `qa-gate` skills carry the same rule, and the Baseline's message clause exempts a Daemon-assigned turn, reaching adopters at their next `roundfix baseline update`. ADR-0458.

## [0.155.1] - 2026-12-03

### Fixes

- **`spec check` reads Verification operands and expectations as written.** A Verification word longer than a file name can be is no longer stat'ed as a path, so `spec check` reports its findings instead of aborting with `file name too long`. Only a first-column bullet of `## Verification` carries a command: a code span in an indented expectation sub-bullet is no longer run as a command by `spec check`, the pre-work probe or settlement.
- **A QA report is written and seeded once.** The QA report reader refuses a front matter that repeats a key or a body that holds a second front-matter block, naming the key or the line, and the shape check reports a repeated `## ` section. The next Run no longer imports a previous QA report that the item branch removed (found by ancestry, never by commit date) or one the shape check refuses. ADR-0457 amends ADR-0194.
- **An Agent session starts in the physical worktree path and carries the Run Marker.** Every acpx session Roundfix starts receives the physical path of its working directory, with symlinks resolved; worktrees, their location and recorded paths do not change. Every such session carries `ROUNDFIX_RUN_ID`, the Run's ID or else its session name, the pre-PR review and sealed prompts included, so hooks that skip Run sessions skip them too. An acpx session opened before the update under the symlinked spelling is not found by name once; the caller opens a new one.

## [0.155.0] - 2026-12-01

### `spec check` refuses Task authoring defects before the queue

- **`roundfix deliver start` refuses a Spec the strict check refuses.** Before it creates the Delivery Queue, `deliver start` runs the strict `spec check` that `deliver plan` already runs, on each named Spec that requires no other Spec of the same command. When a Spec has a finding, the command exits `2`, names each refusing Spec with its finding codes, and creates no queue, Run or branch. A Spec that requires an earlier Spec of the same command keeps the Delivery Revalidation against its own starting main. ADR-0455 records the decision. **After updating, a Spec whose Verification runs `go test -run` or a `cargo test` filter without proving that a selected test ran is refused at `deliver start` until its command also greps the runner's pass line (`--- PASS` for Go, `... ok` for Cargo).**
- **`SC-VERIFY-SELECTOR-UNPROVEN`** (gap; `--strict` refuses it) reports a test selector whose command does not prove a match: `go test -run X` exits zero when no test matches, so a Task whose package an earlier Task created passed before any work.
- **`SC-VERIFY-VACUOUS-COMMAND`** also reports a command made only of `test -z "$(gofmt -l …)"` and `go vet`, which passes on an unchanged tree.
- **`SC-REQUIREMENT-PATHS-EXCLUSIVE`** (error) reports a Requirement that limits a Task to a closed list of paths while the same Task cites a new file outside it. Write the limit as "among the files that already exist, change …".
- **`SC-MEASUREMENT-BUILD-UNNAMED`** (gap) reports a memory or time ceiling that does not name the build it measures, such as the product binary or a test binary under the race detector.
- The `write-tasks` skill states how to write each of these, the glossary defines **Measured Build**, and ADR-0456 records the three authoring rules.

### Fixes

- The Task settlement window of the gate time targets counts the Delivery Queue's Runs of this repository.

## [0.154.0] - 2026-11-27

### The Baseline carries the language rule for code, data and products

- **Code and infrastructure names are written in English.** Every built-in profile's agent-instructions guide gains a rule: variables, functions, classes, files and folders, code comments, database tables, columns and indexes, buckets, prefixes, environment variables, queues, API routes and technical logs are named in English. A business term with no faithful English translation, such as a Brazilian fiscal or legal term, keeps its form inside an English name: an official acronym as it is, any other term without accents. A new name follows the rule; an existing name changes only when its code is touched, and nothing is renamed in bulk.
- **Each repository declares its Reader Language.** The new required decision `language.reader` names the language of what a person reads in the product: screens, messages, e-mails, PDFs and its user documentation. `roundfix baseline update` stops until it is answered (`--decision language.reader=<language>`); the suggested value is `English`. Specs, ADRs, agent guides, commits and pull requests keep the language each repository already uses.
- **The glossary records the Name in Code.** The domain guide's canonical-terms clause now says a code name uses the term's Name in Code, the line `_In code_:` of its Glossary Definition when the term was translated or kept without accents.
- **A codebase that keeps its language declares a Code Language Exception.** The optional decision `language.code_exception` records the kept language and the source of the owner's decision; without a source it is refused, and it covers the existing code only.
- **Review and QA report what breaks the rule.** The pre-PR review reports a name the candidate adds outside the rule, and the QA gate reports user-facing text in a language other than the Reader Language. ADR-0454 records the decision.

## [0.153.4] - 2026-11-26

### The test suite meets a measured time target at every gate

- **A Task settles on the light checks.** In this repository, a Run's Task settlement runs format, vet, build, the contracts and the record and golden tests; the package tests run once per Spec, as the Complete Suite Run at the Delivery Queue's repository gate, and a pull request runs the changed packages and their importers. No configuration key or product behavior changed: `make verify-changed` tells the gates apart.
- **Continuous integration runs only for a pull request, in parallel jobs.** The `Verification gate` check keeps its name and gathers five parallel parts on the standard macOS runner; nothing runs after a merge to main. The release no longer runs tests: it proves the Release Provenance of the release commit (the squash merge of a pull request into main whose branch held main's tip, with the same tree, and whose `Verification gate` passed) before building or publishing. The Linux override of 2026-11-25 is gone.
- **Each gate reports its time.** Every gate prints a Gate Time Report line against its target, and `make gate-times` reads the windows that the final Gate Time Rule will be written from. ADR-0453 retires the single suite-time budget (ADR-0387) and the one-job and runner sentences of ADR-0452.
- **Faster tests.** Code tests no longer run the Go tool over other packages or build a binary per test, tests share what they only read, and four tests that waited on wall-clock time now wait on their event.

## [0.153.3] - 2026-11-25

### Roundfix stops verifying on Linux

- **The Linux Lane is gone.** The Delivery Queue's repository gate no longer runs the changed Go packages in a Linux container before the pull request, `roundfix deliver lane` is no longer a command, and `roundfix doctor` no longer checks the lane image. The keys `delivery.linux_lane` and `delivery.linux_lane_image` still load, each with one warning, and are ignored. A status line or Park Class of an item the lane parked before this release still reads, with `roundfix deliver retry` as its next step. ADR-0452 records the decision and supersedes the lane's records.
- **Pull requests and pushes to main verify on macOS.** The `Verification gate` job keeps its name and steps on the standard macOS runner. Linux and Windows are compiled, not tested: one contract compiles every test for both. Until the test-suite performance work of Spec 0421 lands, the release workflow's verify job runs on Linux by the maintainer's override of 2026-11-25, because the full suite exceeds go test's 10-minute default on the standard macOS runner.

## [0.153.2] - 2026-11-24

### Round 2 of a pre-PR review opens a new reviewer session when the configured model changed

- **A model change no longer blocks a clean review.** Each review round now records the model of its reviewer session in the review lineage (`lineage.model`). Round 2 continues the round-1 session only when that recorded model equals the model its Agent Selection resolves to now, compared after trimming both. Otherwise it ends the old session and opens a new one with the round-2 delta prompt, so the reviewer's answer no longer carries the Codex notice about resuming a session recorded with another model, which made a "No findings." verdict unclassifiable. A record written before this release holds no model and opens a new session. No output line, flag, exit code or config key changes. ADR-0451 records the decision and amends ADR-0197.

## [0.153.1] - 2026-11-24

### A parked Delivery Queue item recovers with a live owner and keeps its completed Tasks

- **A retry ends with a live Queue Owner or fails.** `roundfix deliver retry` now exits `0` only when it hands the item to a Queue Owner it proves alive, or starts one. When it cannot, it exits `2` with a `Retry failed` report, parks the item again with its earlier blocker and retry count, and names the Tasks it carried. A retry no longer leaves an item at `running` with no owner. ADR-0450 records the decision and amends ADR-0279 and ADR-0395.
- **A Run that failed only in its QA gate keeps its completed Tasks.** The item records every Run it ran, a Failed one included, and a Delivery Retry carries forward the completed Tasks of a QA-Only Failed Run, as it already did for an Unresolved Run. `roundfix reconcile --carry-forward` and the Implement Preflight keep their accepted outcomes.
- **Status shows a queue nobody advances and what each running item is doing.** `roundfix deliver status` prints an `Owner:` line naming `roundfix deliver resume` when items can still advance and no owner is recorded, and one `Run:` line per item at `running` with its Active Run and the Tasks in progress. The item row keeps its four tab-separated fields.

## [0.153.0] - 2026-11-21

### The Secondbrain search needs the Indexus MCP server in the session, and a skill the dispatch names is now required

- **The Secondbrain guide and `write-idea` search through the Indexus.** The Baseline's Secondbrain guide (`docs/agents/secondbrain.md`) and the owned skill `write-idea` now name the Indexus MCP tool `pesquisar_acervos` for the knowledge search and for the advisory duplicate check, and name no other search tool. An Agent session needs the `indexus` MCP server to consult the Secondbrain; without it, the Agent records that limitation and continues, and substitutes nothing. `roundfix baseline update` previews two files, the guide and the Setup Manifest, and applies them on confirmation; a repository whose Baseline has the Secondbrain turned off receives no guide text. ADR-0449 records the decision and amends ADR-0330.
- **A skill an activation names is a required skill.** The `typescript` Baseline module now requires `solid`, which the production-code activation already named, so a repository profile without the `frontend` module reports the missing skill and accepts it for restore. Catalog validation refuses a Skill Activation whose bundle names a skill that its owner module, or a module it depends on, does not require, and one function reads the required skills for the restore, the update and Doctor. The five built-in profiles keep the same required skills. ADR-0448.

## [0.152.0] - 2026-11-20

### A session runs the flow's own commands without a permission prompt

- **`roundfix permissions`.** It shows the closed list of commands the Roundfix flow runs: the `roundfix` subcommands the owned skills name (minus the ones a skill asks about first, and the command that writes the list), and the `git` and `gh` reads they name. Only after a visible confirmation, and only with the preview's digest, it writes them as allow entries in `.claude/settings.json` (keeping every other byte) and in the Codex rules file, with Guard Entries that keep asking for `gh api` write options and Git forms that can write or run code. For OpenCode it only reports, because OpenCode already allows the shell. It never adds a shell wildcard or an interpreter. Push and merge stay behind the Spec's `_authorization.md`. ADR-0444 to ADR-0446.
- **Harness Permission Files are Governed Paths,** so a Spec changes them only with a named authorization. `roundfix doctor` and `roundfix update check` report whether the project's permission files hold the current list.
- **This repository declares `authoring.open_questions: follow`** (Spec 0412), as the maintainer decided on 2026-11-19.

## [0.151.0] - 2026-11-20

### A project declares whether an open authoring question waits or follows the author

- **`authoring.open_questions: wait | follow` in Project Config.** When a PRD, TechSpec or Tasks phase ends with an **Open Authoring Question** and nobody is present, `wait` (the default) stops that Spec, while `follow` lets the session adopt the author's recommended option and record it as a **Delegated Decision** in the PRD (question, options, the adopted option, date). The Idea stage stays the user's. A **Reserved Question** (data sent out, new scope, spend, an authorization, a Rule Challenge, or an option that contradicts a recorded answer) always waits. Without the key, the session asks once before the flow, and with no answer the Spec waits. The key is read at the default branch head. ADR-0442.
- **`roundfix follow-up --status` shows the preference and the Delegated Decisions of active Specs,** each with the user's later answer beside it, and prints repository text as one terminal-safe line. `roundfix spec check` reports an unrecorded delegated decision.

## [0.150.0] - 2026-11-20

### The Baseline owns the documentation rules and the Secondbrain export

- **Standard Export List.** `roundfix baseline update` writes and keeps a Baseline-owned block in `.secondbrain-export` between two marker lines: `README.md`, every `CONTEXT.md`, `docs/user-guide/`, `docs/references/`, `docs/design/`, `docs/lessons/` and the ADRs marked as knowledge. Process folders (`AGENTS.md`, `CLAUDE.md`, `docs/agents|history|backlog|specs|findings|handoffs/`) stay out. A repository may remove or add lines in a block of its own, each with a one-line reason (**Export Variation**). ADR-0438.
- **Knowledge Mark and Amendment List.** Each ADR carries `knowledge: true|false`, and only marked-true ADRs are exported. An ADR amended in part lists the ADRs that amend it in `amended_by:` at the top, written by the update as the union of what the header holds and the notices name (never the ADR itself; an identifier a person wrote is never removed). A superseded ADR is still deleted. ADR-0439.
- **Lesson Learned.** `docs/lessons/YYYY-MM-DD-<slug>.md` records a lesson only when it passes the Baseline test (attempt, problem, proven cause, solution, not yet said by an ADR, reference or glossary). It is asked when a Finding closes and when a Spec is archived after a correction, a failed QA gate or a retry, and deleted once an ADR or rule states it. ADR-0440.
- **Each docs folder has one job, and Doctor checks it.** The docs-layout guide states each folder's job; `roundfix doctor` gains `baseline-export` and `baseline-docs` lines that warn without failing. Nothing is renamed or moved. `roundfix release plan` counts `.secondbrain-export` and `docs/lessons/` as maintenance.
- **Adopters:** a mirror shrinks at the first push after `roundfix baseline update`, because the Secondbrain sync replaces it. Requested by the Indexus (messages 01a1eec1, 01a1eeca).

## [0.149.1] - 2026-11-19

### The status counts a delivering Spec's Tasks, and a Roundfix update needs no release

- **`roundfix follow-up --status` reads a queued item's Tasks on its Item Branch.** A Spec being delivered no longer shows `0/N Tasks` because its progress lives on the item branch; an archived item counts at the `source_revision` of its Archive Record, and with no readable branch the count falls back to the Spec Root as before. The status view still reads no file of another checkout.
- **In an adopter, `roundfix release plan` treats Roundfix's own files as maintenance.** A commit that only changes what the Baseline and `skills install` manage (per the Setup Manifest and `skills-lock.json`), the generated `.claude/agents/roundfix-*.md`, `.roundfixrc.yml`, `CLAUDE.md`, `docs/agents/specific-repository.md` or any `CONTEXT.md` (an **Adopter Maintenance Path**) no longer asks for a manual release classification. A repository is an adopter when its `skills-lock.json` records the `roundfix` skill, so Roundfix's own classification is unchanged. ADR-0447. Reported from the Fiscus status.

## [0.149.0] - 2026-11-19

### The Idea and the PRD question the rules that block the goal

- **Rule Challenge.** In brainstorming, the Idea and the PRD, an accepted ADR, a Normative Clause, a glossary definition or a binding reference that blocks the goal is put to the user with three answers: keep, change or retire. The rule binds until the user answers; a recommendation, silence, a dismissal or a timeout is never an answer. At most three Rule Challenges per Authoring Phase; the TechSpec asks one before a design takes what an accepted ADR rejected. The Idea and the PRD record each under `## Rule challenges`. A new Baseline rule carries the clauses to every adopter at its next `roundfix baseline update`. ADR-0436.
- **Kept Line.** A kept rule gains `Kept (YYYY-MM-DD): <what was asked>; <why it stays>.` after its text and is asked about again only with a new fact; a change or retirement is a requirement of the same Spec. With nobody present, only that Spec waits as a Backlog Entry with a Waiting Declaration. A rule inside a Managed Region changes only in the Baseline: the decision goes to the Baseline's owner as one ai-memory message. ADR-0437.

## [0.148.2] - 2026-11-19

### Adopting the recommendations works under load and gives the researcher the web

- **A profile write proves under the configured setup deadline.** `roundfix profiles configure` and `roundfix profiles check --apply` now prove the new profile under `defaults.profile_proof_setup_timeout`, as `profiles validate`, Doctor and the preflight already did, instead of a fixed 30 s; a busy machine no longer forces editing `.roundfixrc.yml` by hand. When the other scope's config file does not parse, `configure` refuses and names the file and the YAML line. Reported by the Fiscus and Fluxus sessions.
- **The Recommended Authoring Declaration gives the Research Subagent `WebSearch` and `WebFetch`.** The generated `roundfix-researcher` can now read the web it is asked to read. When `skills.authoring.claude.research` is declared without a `tools` key, `roundfix doctor` (`authoring-models: warn`) and `roundfix update check` (`authoringModels.recommendedResearchTools`) name the tools to add; `tools: []` keeps the subagent off the network on purpose. Nothing is written and no exit code changes. ADR-0441. Reported by conexus.

## [0.148.1] - 2026-11-19

### The Delivery Queue brings a behind pull request up to date

- **A base branch that requires up-to-date branches no longer parks the item.** When GitHub reports the merge state `BEHIND`, the Queue Owner makes a Base Update: it merges the refreshed default branch into the item branch (a `Roundfix-Delivery: derived-merge` commit) and returns the item to `gating`, so the repository gate, push and current-head checks run again while the pre-PR review, the QA gate and the Run do not. One owner makes at most three Base Updates per item; behind a fourth time the item parks `pull-request-behind`, whose next action is `roundfix deliver retry <slug>` once the base stops moving. A conflicted merge parks as before. Reported by quaestor.

### A fresh home keeps the host toolchains, and a renamed Spec shows once

- **The QA gate passes the installed toolchains into a fresh `HOME`.** The `qa-gate` and `write-tasks` skills say that a command run under a fresh `HOME` receives the toolchain and cache locations of the repository's stacks unchanged (Go `GOMODCACHE`/`GOCACHE`, Rust `RUSTUP_HOME`/`CARGO_HOME`, or the equivalent of another stack), and that a failure caused only by a hidden toolchain is a gate error to rerun, never an environment block. Test suites and the repository Verification keep the session's own home.
- **`roundfix follow-up --status` shows a renamed Spec in one row.** The Spec queue identifies a Spec by its Spec Number, so a phase recorded under an earlier slug no longer leaves a second row. ADR-0434 amends ADR-0410.

## [0.148.0] - 2026-11-18

### Release planning needs no manual classification for planning references or a release-preparation commit

- **`roundfix release plan` counts `docs/references/` as planning evidence.** A planning change that commits a reference no longer forces a manual classification, so a Spec's Release Ceiling can answer the plan. A commit whose every changed file is in the `release_paths` of a delivered Spec with a ceiling is a **Release-Preparation Commit** and needs no release itself; the JSON marks it `releasePreparation: true`. The release guide keeps each repository's own publication trigger (a pushed tag or the merge of the version change). ADR-0412.

### A Supervisor session ends only when the maintainer asks

- **No phase of a Spec ends the session.** The authoring skills, the `--follow-up` and `--unattended` Skill Modes and the `autonomous-work` Baseline clause no longer tell a Supervisor to hand off and stop after an Authoring Phase or after a Spec's delivery and release; the session writes the Session Handoff and ends only when the user asks, nothing remains, or what remains waits on the user. `roundfix phase start` prints no Boundary Notice; the Phase Record keeps recording phases. ADR-0414.

### Doctor and the Update Check recommend an Authoring Model Declaration

- **An adopter whose authoring skills run without a declared model is told so.** When the authoring skills are installed and `.roundfixrc.yml` declares no `skills.authoring.claude`, `roundfix doctor` (`authoring-models: warn`) and `roundfix update check` (`authoringModels.state: undeclared`, with `installed` and `recommendation`) print the **Recommended Authoring Declaration** to paste: Idea Fable xhigh, PRD and TechSpec Fable high, Tasks Opus high, research Sonnet medium, each with a fallback. Nothing is written and no exit code changes. ADR-0415, ADR-0430.

### The Update Check names each profile that differs from a refreshed recommendation

- **The Recommended Profile is the 2026-11-17 snapshot.** `review` and `chore` move to `codex / gpt-6-luna / max`, `docs` to `codex / gpt-6.1-terra / high`; the other categories are unchanged. The Model Catalog follows the installed adapters (`gpt-6.1-terra`, the `fable` alias, Haiku 5.5).
- **`roundfix update check` and the `--update` Skill Mode name each configured category that differs**, with `roundfix profiles check --apply --scope <user|project>`, and a pin to an older snapshot is reported with its date and the key to re-pin. JSON gains `recommendations`. ADR-0416.

### A correction records its defect class, and a phase its authoring model

- **`roundfix corrections declare` and `roundfix corrections report`.** Each Correction of a delivery (a fixed review finding, a repaired QA finding, a hand-made commit on the Item Branch) carries a declared Defect Class — `plan` (naming PRD, TechSpec or Tasks), `implementation`, `environment`, `operator` or `unclear` — or `not-a-correction`, with a reason; `roundfix review dispose` can declare it. With `delivery.require_defect_class: true` the Delivery Queue parks an undeclared Correction before its merge (`defect-class-undeclared`); the key is off by default. Each Authoring Phase entry of the Phase Record stores the model and effort that ran it (`roundfix phase start --model --effort --author-subagent`). The report counts Corrections per Spec and plan defects per authoring model beside the sample, and compares models only above 20 Specs each. ADR-0417 to ADR-0426.

### An Authoring Phase falls back to another model when its quota runs out

- **`skills.authoring.claude.<phase>.fallback`.** When an Author Subagent ends on its own model family's usage limit, `roundfix phase fallback` records it and prints the model and effort to restart on; the authoring skills restart the phase there and tell the user. Later phases declared on the exhausted model stay on the fallback for the rest of the Spec. `roundfix phase model` prints the model a phase starts on. A session or weekly limit still stops and reports. ADR-0427 to ADR-0429.
- **The Baseline states how a phase keeps its model.** The root block of `AGENTS.md` (and `CLAUDE.md`, its link) now says, for Claude Code only, that a skill's `model`/`effort` header applies only when a person types `/skill`, so a phase goes to its Author Subagent. ADR-0431.

### CLAUDE.md is always a link to AGENTS.md

- **One root instruction file in every adopter.** Adoption writes `CLAUDE.md` as a link to `AGENTS.md`; `roundfix baseline update` converts a regular `CLAUDE.md` only when it holds nothing of its own, and otherwise names each passage to move to `docs/agents/specific-repository.md`; `roundfix doctor` gains a `baseline-claude-link` line that warns and never fails. A link's permission bits no longer enter a Baseline plan, so the Plan Digest is the same on Linux and macOS. ADR-0432, ADR-0433.

## [0.147.1] - 2026-11-17

### A repository's own rules go to the specific-repository guide, and Roundfix names the ones that do not

- **The Baseline says where a repository rule belongs.** The adopted guides (`agent-instructions.md`, `skill-dispatch.md`), the root instruction pointer and the starter of `docs/agents/specific-repository.md` now state, with an example, that every rule or variation of a repository goes only in `docs/agents/specific-repository.md`, never in a Baseline-owned file or in the root `AGENTS.md`/`CLAUDE.md`.
- **`roundfix baseline update` and `roundfix doctor` name each Misplaced Repository Rule.** A passage outside the Baseline markers in a file the Setup Manifest lists, a hand edit inside a marked region, or a regular root `CLAUDE.md` with its own rules is reported with its path, line range, first line and the destination `docs/agents/specific-repository.md`. `baseline update` adds `misplacedRepositoryRules` to its JSON and a `Misplaced repository rules` section to its text, outside the plan document, so the Plan Digest and exit codes do not change; `doctor` adds a `baseline-rules` line that warns with `DR-BASELINE-RULE-MISPLACED` and never fails. Nothing is moved automatically: the `setup-context-driven` skill reports the passages and moves them only with the person's approval. Blocks other tools write between their own `BEGIN:`/`END:` comments and symbolic-link `CLAUDE.md` files are skipped. ADR-0411.

## [0.147.0] - 2026-11-16

### The status view shows the Spec queue with a forecast start and end

- **`roundfix follow-up --status` prints the Spec queue.** After the pending Specs, a table lists the repository's Specs and Backlog Entries in the order they will be worked: Delivery Queue items by position, then planned Specs not yet queued, then Specs being authored (read from the Phase Record, this checkout's and those of other checkouts of the same `origin`), then open Backlog Entries. Each row shows its status, a one-line note of what Roundfix already records (a park and the command that answers it, a blocker, the authoring phase, a Backlog Entry's title and its Waiting Declaration) and, for a Spec that has not finished, a start and an end. `--format json` carries the same rows under `queue` and the basis under `forecast_basis`. The Roundfix skill's `--status` mode relays the table.
- **A forecast is a range read from the repository's own deliveries.** The likely time is the median and the limit the 85th percentile of this machine's delivery history (the start of each Spec's first Implement Run to the commit that archived it on the default branch, and the gap from one start to the next), shown for the Spec in progress and for up to three planned Specs behind it. A wait Roundfix cannot date shows as a named condition, such as `after prerequisite 0397 is merged` or `after its park is answered`; fewer than 11 delivered Specs reads `not enough history`. The forecasts are computed again on each call and stored nowhere. A source that cannot be read is reported as `unavailable`, its times are not shown and the exit code stays `0`. Archive records are read from Git at the default-branch head with a fixed number of Git processes, and repository text in the table has its control characters replaced. ADR-0409 and ADR-0410.

## [0.146.0] - 2026-11-16

### Each phase of a Spec is recorded and starts in a fresh session

- **New `roundfix phase start <phase> [--spec <slug>]` and the Phase Record.** A Supervisor session records the phase it starts (`follow-up`, `idea`, `prd`, `techspec`, `tasks`, `delivery`, `release`) with its harness session and Spec. The Phase Record holds these entries as day files of JSON lines (`roundfix/phase-record/v1`) in a fixed place under the Roundfix home that no repository configuration moves, and the user guide documents it so a usage script can attribute consumption per Spec and phase. Each prompt of a Run and of a pre-PR review leaves one prompt entry naming the Run, the Task, QA gate or review in progress, and when it began and ended. Roundfix reads no harness transcript and computes no price. When one session records a second phase, the command prints a Boundary Notice on standard error and changes no exit code. The Run Retention Sweep and `roundfix gc` remove old day files. A Phase Record failure never keeps an eligible Run, and a corrupted oversized line is skipped without being read whole.
- **The Phase Boundary.** The authoring skills, the Roundfix skill's modes and the Baseline's autonomous-work clause tell the Supervisor to write the Session Handoff at each phase boundary, say what stays armed, and end the session. The next session starts with `/roundfix follow-up`. A scheduled wake-up returns to the same session with its whole context, so the clause no longer offers one as the way to continue. Adopters receive the clause at their next `roundfix baseline update`.
- **A fix or a refactor is authored in the session.** On the fix or refactor route, an authoring skill writes in the session and hands its phase to the Author Subagent only when the request asks for it. A feature's phases are always handed over.
- **A repository that publishes an authoring skill receives no Declared Skill Header for it.** When `skills/<name>/SKILL.md` exists in the tree, installation writes the generated subagents but leaves that skill without a header, and `doctor`, `baseline update` and the update check count it as applied. This repository now declares its authoring models: Fable for the Idea, PRD, TechSpec and Tasks phases, and a Sonnet Research Subagent. ADR-0407, and ADR-0408, which amends ADR-0401.

## [0.145.1] - 2026-11-15

### The Verification probe prepares its tree as the Daemon does

- **`roundfix spec check --run-verification` prepares its disposable checkout as the Daemon prepares a Task Worktree.** Before the first command it probes, the check copies the files `worktree.copy` configures and runs the Worktree Bootstrap once, so a Verification command that needs installed dependencies gets the verdict the Daemon would give it, instead of `honest` at authoring and vacuous at delivery. A failing bootstrap stops the check and names it in text and JSON. A repository without `worktree.copy` or a Worktree Bootstrap prints exactly what it printed before. ADR-0406 amends ADR-0148 and extends ADR-0034.

## [0.145.0] - 2026-11-14

### A feature is judged for the Idea stage before its PRD

- **New `roundfix spec judge --stage idea (--item <reference> [--messages <path>] | --request <path>) [--format <text|json>]`.** Before the PRD of a feature is written, the Advisory Judge answers three criteria for one item that is not yet a Spec: the right shape of the solution is still open (`shape_open`), the request rests on an assumption about its users, the business or the market that it gives no evidence for (`unverified_assumption`), and deciding to build it depends on a market or competitive question (`market_question`). An answer is yes at 0.70 or more, no at 0.30 or less and unsure between; the verdict is `indicated` when any criterion is yes, `not indicated` when every one is no and `undecided` otherwise. `--item` takes a reference `roundfix follow-up` lists (an open Backlog Entry, a `docs/_inbox/` note or a message entry of the same `--messages` file) and nothing outside that inventory; `--request` takes a file holding a request typed in the session, of which only the first line and the first 4,000 characters reach the judge, after the secret scan, with the project's name. The output shows every answer with its probability and ends with a `Record:` block for the `## Idea-stage judgment` section; `--format json` prints `roundfix/idea-stage-judgment/v1`. When the judge does not answer, the command says why and lists the criteria for the agent to answer, marked as its own. A fix, a refactor, a Finding and a Waiting Item are not judged; the judgment never gates.
- **The Spec routing and the authoring skills judge a feature for the Idea stage.** The Baseline's spec routing clause, `brainstorming`, `write-idea`, `write-prd` and the Roundfix skill's `--follow-up` mode run the judgment before a feature's PRD: indicated starts `write-idea` (the user may dismiss it at its first question), undecided asks the user, not indicated goes to `write-prd`. Every feature Idea and PRD now carries a fielded `## Idea-stage judgment` section with the item, who judged, each answer, the verdict, whether the stage ran and what it did to the request's shape. Adopters receive the new clause and skills at their next `roundfix baseline update`. ADR-0403 and ADR-0404, which amends ADR-0201.

## [0.144.0] - 2026-11-14

### Each authoring phase runs on the model the repository declares

- **A repository can declare the model and reasoning effort of each authoring phase for Claude Code.** The new Project Config node `skills.authoring.claude` takes `idea`, `prd`, `techspec`, `tasks` and `research`, each with `model` and `reasoning_effort` (`research` also takes `tools`). `roundfix skills install --target project` writes the declared header into the `write-idea`, `write-prd`, `write-techspec` and `write-tasks` skills and generates the matching subagents under `.claude/agents/`, and the authoring skills delegate their phase to that subagent, so the declared model applies even when an Agent invokes the skill (Claude Code ignores a skill header's model on an Agent invocation). Without a declaration, installation writes the shipped bundle unchanged. Roundfix ships no model name and checks none against a list. An older binary refuses a Project Config that has `skills:` with exit `2`.
- **`roundfix doctor`, `roundfix baseline update` and the update check report an unapplied declaration**: a skill header that is not the declared one, a missing or edited generated subagent, a `.claude/skills/<name>` that does not lead to `.agents/skills/<name>`, and a handwritten file in a generated subagent's place, each with the command that fixes it. Installation reads, writes and removes generated subagents only inside the repository: a symbolic link at `.claude/agents` is refused, and a read failure is reported as itself.
- **New `roundfix skills remove --target claude|codex|opencode|all [--dir <path>] [--apply]`.** It lists the user-level copies of the Roundfix-owned skills that are older than the binary or hide the declared header; `--apply` removes folders and unlinks symbolic links without touching their targets. Every reported user-level copy now carries the exact command that removes it. ADR-0401, ADR-0402 and ADR-0405.

## [0.143.4] - 2026-11-14

### A Spec is sized by one context and by Tasks that earn their verification cycle

- **The grouping rule no longer caps a Spec at four implementation Tasks.** The Baseline's spec routing clause, the `write-idea`, `write-prd`, `write-techspec` and `write-tasks` skills and the Roundfix skill's `spec` reference now size a Spec by two criteria: one context (the sources and the work change the same component or contract, share a root cause, or complete one another), and Tasks that each earn their verification cycle, so a change too small to justify an Agent turn and its Verification joins a neighbouring Task of the same context, and a small source of the same context joins a Spec that is open or being planned instead of becoming a one-Task Spec. Four implementation Tasks plus the QA gate is a reference, not a cap: a Spec that needs more is a signal to check whether it holds more than one context. Every guarantee of the old clause is kept, and the rule now states its reasons. Adopters receive the new clause at their next `roundfix baseline update`. ADR-0400 amends ADR-0208.

## [0.143.3] - 2026-11-14

### A nested carrier Git does not list raises no conflict

- **`roundfix baseline update` no longer warns about a nested `AGENTS.md` or `CLAUDE.md` that is not a file of the repository.** Before, the Baseline inventory walked the working tree and warned `baseline.inventory.nested-carrier-conflict` for a copy in a path Git ignores, such as a linked worktree a local script keeps under an ignored directory; the copy also entered the Plan Digest, so adding or removing that worktree changed the digest of an unchanged plan. A nested carrier now enters the inventory only when `git ls-files --cached --others --exclude-standard` lists it: a tracked one, or an untracked one Git does not ignore. A carrier inside a linked worktree, a nested repository or a submodule stays out. Root carriers and guides under `docs/agents/` keep their behavior. ADR-0399 amends ADR-0070.

## [0.143.2] - 2026-11-13

### A parked item always has a way back through a delivery retry

- **`roundfix deliver retry` requeues an item that parked before it had an item branch.** Before, an item parked by a failure such as a network timeout while refreshing its prerequisites was refused with `use item branch: branch is required` and could only leave through a new queue. The retry now returns it to `queued` and counts the retry, and the owner creates the branch as on a first start; an item whose worktree creation failed and left a worktree without a branch is cleared the same way.
- The delivery authorization of an already archived Spec is read even when the Specs Root directory no longer exists, as after a pull-request conflict resolution that removes the last file under `docs/specs/`.
- An item whose pull request still holds an earlier candidate of the same item returns to the gate and is pushed through publication instead of parking as `review-stale`; any other head still parks `review-stale`, which now has its own next action in `deliver status`. ADR-0398.

## [0.143.1] - 2026-11-13

### A completion notice skips a record the merge adopted

- **The Roundfix skill's completion-notice rule no longer reads an adopted Backlog Entry or Finding as closed.** In v0.143.0 the rule for a record closed without a Spec sent a notice for every Backlog Entry or Finding a merge deleted, and the adoption contract moves an adopted record into a Spec's `references/` folder, which that listing always reports as a deletion. The rule now finds the adopted copy by its file name among the files the merge adds and reads its frontmatter, or a PRD the merge adds or changes that names the record in its `## Sources`; an unclear case sends nothing and asks the user. It also restores two guarantees the 0386 review rounds had dropped: the PRD `## Sources` route and the `memory_message_send` channel. Every guarantee of the section is now pinned by a contract test, and an executable check runs the section's own Git commands on a temporary repository. Adopters receive the corrected skill (0.1.231) through `roundfix baseline update`.

## [0.143.0] - 2026-11-13

### A message that asks for a completion notice receives one

- **A Cross-project Message that asks to be told when its work is done (a Notice Request) now receives one completion notice.** Every other message that declares no blocked work still receives no acknowledgment, adoption notice or completion notice. The Baseline's cross-project continuity rule says so in its sender and receiving clauses, which adopters receive at their next `roundfix baseline update`. The Roundfix skill's follow-up mode keeps the request in the record of the message, and its release reference says when the notice falls due (the release that carries the work, or the merge when it releases nothing, or the change that closes the record without delivering it), how a session finds each request with Git, and how it sends one notice per request, never from a Daemon-assigned Run. ADR-0396 amends ADR-0390, ADR-0383 and ADR-0330.

### The TechSpec template states the ADR Alternatives instruction once

- The `write-techspec` template's `## ADR Alternatives` comment no longer repeats "Begin the relation with" across two lines. Adopters receive the correction with the skill's new version at their next `roundfix baseline update`, and a contract test now fails when a line of any Roundfix-owned skill ends with a phrase of two or more words that the next line begins with.

## [0.142.2] - 2026-11-13

### A queue item stops only for its own work

- **The Queue Owner no longer dies while its gate waits for the Machine Verification Capacity.** Before, the wait line was written to a nil writer and the detached owner panicked whenever another repository held the capacity, leaving the item at `gating` with no owner. The owner now logs the wait and continues. An owner that stops while an item can still advance keeps its record, so `deliver status` names it and says to run `roundfix deliver resume`.
- A review finding anchored as `path:line` may end its sentence with a period; it no longer blocks the item as naming no file and line.
- The review validator's sealed session holds a copy of the reviewed repository's `.ai-memory.toml` (a regular file of at most 64 KiB, read through the handle it inspected), so its runs are recorded under that repository instead of becoming a new ai-memory project each time. ADR-0395.

### The Makefile follows the Go build cache set with go env

- **`make` uses the Go build cache set with `go env -w GOCACHE` when it is an existing writable directory**, under the same 10240 MiB bound. `make` never creates it: when the disk that holds it is not mounted, it warns once and falls back to the shared temporary cache under a 2048 MiB bound. With nothing set, `make` chooses as before (ADR-0370). ADR-0394.

## [0.142.1] - 2026-11-12

### Roundfix reads a version 2 skills lock and keeps its version

- **`skills-lock.json` version 2, which the skills CLI 1.8 writes, is accepted.** Doctor, `baseline update`, the release plan's skills check and `skills install --target project` read versions 1 and 2. Every `computedHash` Roundfix writes or compares follows the hash algorithm of the version the file declares, and Roundfix never changes that version. Any other version is refused by name. For a refused version, Doctor's only next action is `roundfix upgrade` and `baseline update` says to run it and rerun the update, instead of naming the skills command that writes that version again. ADR-0393.

## [0.142.0] - 2026-11-12

### An older Roundfix refuses a repository a newer Roundfix wrote

- **A binary older than the release that last changed a repository's Baseline now refuses early and says how to recover.** The Setup Manifest records the Recorded Roundfix Version (`roundfixVersion`) whenever a Baseline plan changes a file, and a configuration-loading command run by an older binary stops before any side effect, naming both versions and `roundfix upgrade`. `roundfix doctor` opens with a `baseline-version:` line. The commands needed to recover (`upgrade`, `doctor`, `update check`, `--version`, `stop`, run readers) keep working, and a development or pre-release build never records a version and is never refused. ADR-0392.

## [0.141.1] - 2026-11-12

### A conflicting merge of the default branch is a review delta

- **Merging the default branch with a conflict no longer restarts the pre-PR review from round 1.** Before, a conflicting merge opened a new Reviewer Lineage and the candidate was reviewed in full again. Now the round-2 or Correction Review delta starts from the reviewed head carried onto the new merge base with Git's conflict markers (the Conflicted Carry), so the diff shows how the candidate resolved each conflict and nothing from the default branch. The prompt names the conflicted paths; a path with a control character or invalid UTF-8 is quoted. Review segments measured across a conflicting merge leave out the default branch's own work the same way.
- The reviewer is also told to look for a file, ADR or other record the change names before reporting it missing, since the repository holds files the diff leaves out. `deliver status` no longer lists a conflicting merge among the reasons a lineage restarts. ADR-0391 amends ADR-0366 and ADR-0197.

## [0.141.0] - 2026-11-12

### One blocking message per sender goes first, and every direct question is answered

- **`roundfix follow-up` gives the declared precedence to one message per sender.** When several messages from the same project declare `blocked_work`, only the oldest one (then the lowest reference) ranks first as `declared`. The sender's other declared messages are ordered by the judge or their type, keep `blocked_work`, and carry a new `precedence_held_by` field naming the message that holds the precedence; their text line says so. Nothing is kept between runs, so once the holding message is consumed the sender's next declared message takes its place. A file without `blocked_work` gives the same report as before.
- The Baseline's message-reading clause and the `--follow-up` Skill Mode now say the same thing: the precedence orders triage but never replaces the maintainer's judgment. A direct question in a message is answered as soon as the answer exists, whether or not the message declared blocked work, and no acknowledgment or completion notice goes to a message that declared none.
- A capacity test that waited for an exact count of Verification start events no longer times out on a slow Linux machine.

## [0.140.0] - 2026-11-11

### An ADR marked as not applying in Portuguese draws in no citing ADR

- **`roundfix spec check` now reads the Portuguese "does not apply" marker.** A TechSpec line whose relation to a listed ADR begins with `não se aplica` (matched without regard to case, with or without the accent) keeps the ADR listed, as `not applicable` already did, and `SC-ADR-RELATED` no longer reports ADRs that cite only ADRs marked that way. Before, a Portuguese Spec had to list every citing ADR or reword the line in English.
- Any other wording keeps the existing closure, and the fix message names both forms. The write-techspec and write-tasks skills and the TechSpec template describe the marker. ADR-0389 amends ADR-0377.

## [0.139.3] - 2026-11-11

### The Catalog Skill Bump refreshes with a binary built after the digests

- **A skill version bump in the Roundfix repository now leaves a current Setup Manifest.** The Catalog Skill Bump rebuilt its refresh binary before the skill digests were regenerated, so the refresh recorded the old digests and the next check reported the Baseline as stale. The binary is now built after the digests. This affects only contributors who bump a Roundfix-owned skill; adopters see no change.

## [0.139.2] - 2026-11-11

### A stale user-level skill copy is reported with its refresh command

- **Roundfix now names a user-level copy of its own skills that is older than the installed binary.** An Agent harness can load such a copy in place of the project's, so it follows outdated instructions without warning. `roundfix skills check` warns on stderr, `roundfix doctor` adds a `user-skills: warn` line, and the Update Check adds `User skills:` (JSON `userSkills`). Each copy is listed with its version, path and the exact `roundfix skills install` command that refreshes it. The directories read are `$CLAUDE_HOME/skills` or `~/.claude/skills`, `$CODEX_HOME/skills` or `~/.codex/skills`, `$OPENCODE_HOME/skills` or `~/.opencode/skills`, `~/.agents/skills` and `~/.config/opencode/skills`, following symbolic links.
- Nothing is written and no exit code changes; a refresh runs only when the user asks, because it writes outside the repository. The `--update` Skill Mode shows each copy and asks once. ADR-0386.

## [0.139.1] - 2026-11-11

### A push whose tests pass runs every contract under a measured budget

- **The `CI | Verify` push gate no longer stops before the contract suites when the unit suite runs past its time budget.** The suite-time verdict is recorded first and judged only after every contract has run, so a slow runner still reports each contract's result. The measured 420 s budget stays the default; an overrun, a missing verdict or an unreadable verdict still fails the gate. ADR-0387 amends ADR-0259.

## [0.139.0] - 2026-11-11

### A machine Verification Capacity bounds verifications across repositories

- **Verifications of different repositories on one machine now take turns, and this changes every adopter's behavior after the update.** The new User Config key `runs.max_verifying` (default `1`; `0` turns it off; Project Config is ignored with a warning) bounds how many Verifications run at once across every repository. It covers every Verification the Daemon starts and the Delivery Queue's repository gate; Agents keep working in parallel, and only the Verification step waits. Requested by the maintainer through Vortex: two projects' time-sensitive test suites running together failed each other's tests.
- **Waiting is visible.** `roundfix runs list`, `roundfix deliver status` and `roundfix doctor` (`verification-capacity:`) name the Run waiting for the machine capacity and the Run holding it. The Run Budget pauses while a Run waits. A holder that dies is released only when its owner is proven gone, never by age. `roundfix setup` and `init --scope user` write `max_verifying: 1`. ADR-0384 amends ADR-0056.
- Suites the QA Agent runs inside its own session are not gated.

### A Verification Core Budget keeps concurrent verifications light

- **Every Verification receives a core budget.** Each Daemon Verification, each Agent Session of an Implement Run, the Delivery Queue's repository gate and the Linux Lane receive `GOMAXPROCS` and `ROUNDFIX_VERIFICATION_CORES` set to half of the logical CPUs divided by `runs.max_verifying` (at least 1). A positive `GOMAXPROCS` in Roundfix's own environment wins. Go honors it on its own; another test runner can read `ROUNDFIX_VERIFICATION_CORES` (the configuration guide shows a Vitest example). The Baseline is unchanged.
- **`roundfix doctor` reports the budget** on a `verification-cores:` line and warns when the Verifications allowed at once could take more cores than the machine has. ADR-0385.

## [0.138.0] - 2026-11-10

### A message expects a reply only when it declares the work it blocks

- **The Baseline's cross-project message rules change, and every adopter receives them through `roundfix baseline update`.** A message to another project expects no reply unless the sending project's own work depends on the answer. After sending one that expects none, the sender does not wait, check whether the other project acted, send it again or record a `waiting_on` wait for it. When the sender's work cannot start or continue without the answer, the message says so in its subject and first lines: what is asked and which implementation, Spec or other work is blocked. The receiving project triages such a message first, handles it as its next item without interrupting work already running, answers as soon as the answer exists, and sends no acknowledgment, adoption notice or completion notice to a message that declared no blocked work (requested by the maintainer). The three clauses keep their ids.
- **`roundfix follow-up` ranks a message that declares blocked work first, without the judge.** A `roundfix/follow-up-messages/v1` entry may carry `blocked_work`, one line in the sender's own words. Such an entry ranks first in `unblocking` with basis `declared`, names the blocked project and its `blocked_work` in text and JSON, and is never sent to the judge. A value with a line break, or one on an entry without `from`, is refused. An older binary ignores the field.
- **The `--follow-up` Skill Mode fills `blocked_work`, replies only to declared blocked work and never watches a message it sent.** The glossary adds **Blocking Request** and changes **Cross-project Message** and **Follow-up Priority**. ADR-0383 amends ADR-0319 and ADR-0330.

## [0.137.9] - 2026-11-10

### A Results row after a blank line is refused, naming the line

- **A QA Report row that a blank line separates from the `## Results` table is refused, never ignored.** Markdown ends a table at the first empty line, so the rows after it were read by no reader, and eligibility failed naming the wrong cause, such as `rows_blocked_environment is 1; expected 0` (reported by Pantheon). Every reader now shares one Results reader. `roundfix qa-report accept`, settlement and archive refuse with `Results row at line <n> is outside the Results table that starts at line <m>` and the repair, `remove the blank line at <path>:<line> so the row continues the table`. A row with the wrong number of columns is refused too.
- **The QA gate is told where rows go.** The Daemon's QA prompt and a new `Results rows stay inside the table` section of the `qa-gate` skill say to add each row directly below the seeded table's last row, with no blank line and the same three columns. A report broken this way goes back to the QA turn once for repair.
- **ADR-0381 records the decision.** The glossary's **QA Report** entry, the `qa-report`, `settle` and `implement` guides and the Roundfix skill references describe the refusal. Archived reports are unchanged.

## [0.137.8] - 2026-11-10

### A review whose reviewed head is gone opens a new lineage

- **`roundfix review` opens a new Reviewer Lineage when the commit an earlier review recorded is gone.** After a squash merge the reviewed branch is deleted and Git prunes its commits. The lineage check then stopped every later review of that checkout with `check review lineage ancestry: … Not a valid commit name`, with no supported way out (reported by Conexus). The review now starts again at round 1 and names the reason: `the reviewed head <commit> is no longer in the repository` or `the recorded merge base <commit> is no longer in the repository`.
- **A commit counts as gone only in a complete repository.** The proof is `git cat-file -e` on the full object ID answering exit `1` with no output. A shallow or partial clone still blocks, with `a shallow or partial clone cannot prove that the recorded commit <commit> is gone; fetch the full history and try again`, and every other Git failure blocks as before. A promisor remote counts in every boolean spelling Git accepts, and the partial-clone extension only from the repository's own configuration.
- **`roundfix review dispose` and the Delivery Retry's correction proof name the missing commit.** They refuse with `reviewed head "<commit>" is no longer in the repository; run roundfix review to open a new Reviewer Lineage` and `parked candidate <commit> is no longer in the repository`. The `review` and `deliver` guides and the Roundfix skill references list the new reasons.

## [0.137.7] - 2026-11-10

### The Inngest capability takes the seven official Inngest skills

- **The `backend` Baseline module requires and dispatches the seven official Inngest skills.** The skills catalog replaced `inngest` with `inngest-setup`, `inngest-durable-functions`, `inngest-steps`, `inngest-events`, `inngest-flow-control`, `inngest-cli` and `inngest-middleware`, but the module still required the old skill and the Catalog Skill Bump stopped at the mismatch; a TypeScript adopter kept a skill whose catalog path no longer exists and never received its replacements (reported by the skills catalog operator).
- **`inngest` becomes a Retired Skill.** An approved `roundfix baseline update` installs the seven, deletes an adopter's `inngest` copy the lock proves unedited and keeps an edited one. ADR-0380 amends ADR-0206: a skill the catalog replaces is followed to its replacements.
- **Every upstream Setup Snapshot and the vendored catalog skills follow catalog commit `e45466d2`.** The glossary's Retired Skill entry and the `baseline` guide of the Roundfix skill describe the replacement.

## [0.137.6] - 2026-11-09

### Reconcile discards confirmed dirty leftovers and releases ignored-only worktrees

- **`roundfix reconcile --discard-dirty <digest>` discards an ended Run's uncommitted leftovers once you confirm them.** It applies only to a terminal Run of an archived Spec: the read-only report shows the dirty paths and their digest, and the discard records a Branch Disposition naming every discarded path before it removes the Run Worktree and Run Branch. A digest that no longer matches the current leftovers changes nothing and keeps the work. Before, such a Run stayed `dirty` forever and could only be cleaned by hand (reported by the fiscus operator).
- **`--apply` releases a recorded Run Worktree that Git no longer registers when it holds only ignored files.** The directory must be named after the Run, its Run Branch absent, with no Git metadata at its top and every file covered by the repository's ignore rules; anything else stays `unknown`. Removal never follows a symbolic link, and the inspection is re-proved before anything is deleted.
- **On a full scan, `--apply` also removes each empty repository directory directly under the Worktree Root**; a scan for one Run ID removes none. ADR-0379 amends ADR-0053, ADR-0289 and ADR-0290, and the glossary, the `reconcile` guide and the Roundfix skill describe the switch and both releases.

## [0.137.5] - 2026-11-09

### The disk-full tests read no real host path

- **The disk-full tests keep their paths inside each test's temporary directory.** They used the literal path `/tmp/x/_pkg_.a`, so a stray file at `/tmp/x` on the host (left there by any other process) made them fail, and the Delivery Queue parked a Spec as disk-full with 0 MiB free while the disk had room.
- **The free-space lookup walks past a file in a path prefix.** When a component of the reported path is a file rather than a directory, the doctor and the disk-full park now measure the nearest existing directory instead of reporting 0 MiB; a permission error is still reported as before (ADR-0370).

## [0.137.4] - 2026-11-09

### The strict check reads Unreachable Acceptance and related ADRs as written

- **`roundfix spec check --strict` names Unreachable Acceptance text the QA gate cannot read.** The new error `SC-UNREACHABLE-UNREAD` reports, at its first line, each run of lines in a PRD's `## Unreachable Acceptance` section that no declaration reads, and each declaration missing its `criterion:`, `reason:` or `satisfied-by:` field, before a Run starts. It uses the same reader as the QA gate and `roundfix archive`, so the check and the gate cannot disagree; a fully read section, an absent or empty section and a `None.` paragraph keep passing. Before, such text was silently ignored and the Spec lost its qualifying partial at the end of the Run (from the backlog).
- **An ADR a Spec marks as not applying no longer draws in the ADRs that cite it.** `SC-ADR-RELATED` now seeds its candidates only with listed ADRs whose TechSpec `## ADR Alternatives` line does not begin with `not applicable`; without a TechSpec every listed ADR still seeds them. Before, a Spec that listed unrelated ADRs inherited a cascade of decisions it never touched (72 ADRs in one fiscus Spec). ADR-0377 amends ADR-0093 and ADR-0168, and the glossary, the `spec` guide and the authoring skills describe the marker.

## [0.137.3] - 2026-11-09

### A QA Report relies only on evidence its own Run produced

- **The QA gate refuses Borrowed Evidence.** `roundfix qa-report accept`, settle and the Daemon's QA commit now refuse a QA Report whose evidence another Run produced: evidence reused or imported from an earlier Run, an executable outside the current Run Worktree, or a path that names another Run Worktree. Before, a later Run of the same Spec could rerun an earlier Run's executable at an older head and fail (or pass) without observing the candidate.
- **The QA prompt names the Run Worktree, the audited head and this pass's evidence directory**, and the Daemon gives the QA one repair turn before refusing. The qa-gate skill writes each pass's evidence in its own directory and lists the executables it ran in `user_flow_executables`. Archived reports are not re-judged (ADR-0376).

## [0.137.2] - 2026-11-09

### The capability proof reads grouped select options

- **Codex profiles pass the preflight again with codex-acp 2.6.0.** That adapter version advertises the `mode` select as ACP option groups (`sandbox-modes`, `permission-profiles`), and Roundfix read only a flat list, so every Codex tuple failed with `capability_evidence_invalid` (`invalid_current_value, invalid_select_option`) and no Run with a Codex profile could start. The capability projection now reads a grouped select as its groups' values in advertised order, with the same bounds as a flat list; a full-access request still selects its mode from those values. A payload outside the protocol's two shapes still fails the whole proof (ADR-0375).

## [0.137.1] - 2026-11-06

### A rerun finishes a partial npm publication

- **A rerun of a release job that stopped after publishing some npm packages now finishes the publication instead of failing on the packages already there.** For each package and version the workflow builds, it compares the published tarball's uncompressed content with its own build: an identical coordinate is skipped, a missing one is published, and different or unreadable content stops the job before anything is published. Before, the Publication Preflight refused any version already on npm, so a job that failed after a transparency-log 409 could only be finished by hand (ADR-0374, amending ADR-0146).
- **The release runbook and the glossary describe the recovery**: rerun the failed job; the run publishes only what is missing.

## [0.137.0] - 2026-11-06

### A session starts with an Update Check, and the update mode applies it

- **`roundfix update check` reports whether a newer Roundfix release exists and what it brings**: the installed version against the latest published release, each newer release's `### ` titles newest first, and this repository's Baseline plan with the installed binary. It is read-only and every report exits `0`; a failed lookup is one line and the session continues. The release listing is read through one GitHub CLI request with a five-second timeout and cached for 24 hours per machine in `~/.roundfix/update-check.json`; `--refresh` reads it now. Sessions that start together take turns: one reads the network and the others report the cache it wrote (requested by the maintainer through jarvis; ADR-0371).
- **The Baseline's core instructions tell each session to run the check once before its first task** and relay its report in a few lines, unless the session already holds it; a Daemon-assigned turn skips it.
- **Project Config gains `update.mode`**: `notify`, the default, reports and applies nothing; `auto` asks the session to apply the update before its first task. Project Config wins over User Config.
- **The Roundfix skill gains the `--update` Skill Mode**, which applies the plan the check showed: it upgrades the binary and runs the repository's Baseline update, asking before a step that deletes files and never applying a Baseline plan over uncommitted changes. The release notes that were sent to each adopting project's ai-memory inbox stop.

## [0.136.4] - 2026-11-06

### The Baseline corrects its archive destination, profile gaps and guide warnings

- **The docs layout guide's archive clause sends knowledge a later reader needs to the project that owns the Secondbrain, by ai-memory message,** instead of the Secondbrain inbox that ADR-0330 retired (reported by onioncry; ADR-0372).
- **A repository Baseline Profile that does not list a decision a template needs is refused with the decision, the line to add and the `--decision` flag.** `baseline plan` and `baseline update` refuse only when the decision has no value from the Setup Manifest, a `--decision` flag or a default; `baseline profile validate` checks the profile alone. Before, `update` failed with an opaque render error while `validate` called the profile valid (reported by sql-library).
- **A guide the repository wrote under `docs/agents/` no longer raises `baseline.inventory.nested-carrier-conflict`** because its prose names the marker. Only a marker line, a comment that starts a line, is evidence a guide is managed; every other nested carrier keeps its warning (reported by sql-library).

## [0.136.3] - 2026-11-06

### A reused owner PID means the owner is gone

- **`roundfix doctor` no longer ends with `residue: partial` when the recorded owner of a terminal Run died and the system gave its PID to another process.** A proven start-identity mismatch now means the owner is gone; `partial` again means only an inspection that could not finish (reported by argus; ADR-0373).
- **The same rule frees what a dead owner held:** the orphan reclaim of an Active Run's lock, the Delivery Queue's Run-slot holders and `roundfix deliver start` treat a proven reused PID as a dead owner. A matching or unprovable identity still keeps the owner present.

## [0.136.2] - 2026-11-06

### The build cache stays within a bound, and a full disk is named

- **`roundfix doctor` and the Delivery Queue warn under a Free-Space Floor of 10,240 MiB.** Doctor's `disk-space:` line also inspects the temporary directory beside the worktree location and each declared Shared Build Cache. Before an item's Implement Run and its repository gate, the queue inspects the same locations and, below the floor, adds a `low-disk` segment to the item's warning and one line to the owner's log; it never fails, parks or delays an item (reported by oraculum and the maintainer; ADR-0370, which amends ADR-0327 and ADR-0334).
- **A full filesystem parks the item as `disk-full: <path>: <N> MiB free`** in the `environment` Park Class, when the item binary build or the repository gate fails with `ENOSPC` or its log says `no space left on device`; the path may hold spaces. Its retry is not counted. Before, the park was a generic `delivery-error`.
- **This repository's Makefile holds its own Go build cache to a Build Cache Bound** (`GOCACHE_BOUND_MB`, default 10,240 MiB): before each target that builds or tests, it removes entries idle for at least two hours (`GOCACHE_BOUND_IDLE`), oldest first, and never clears the cache, because clearing it during a build can fail that build. It applies to Roundfix's own Makefile, not to adopters' build caches; on 2026-11-05 that cache reached 25 GB and filled the Mac mini's system volume twice.

## [0.136.1] - 2026-11-06

### The Delivery Queue waits for every check the head triggered

- **The checking stage waits for the Head Check Set before it merges**: every check run and commit status listed for the head, every workflow run of the head commit (`actions/runs?head_sha=`), and every Expected Workflow, a workflow file at the head whose unfiltered `pull_request`, `pull_request_target` or `push` trigger always runs for a pull request into the base branch. While an Expected Workflow has no run or a check has not completed, the queue waits, within `delivery.check_timeout`. Before, the queue merged on one passing check and a `CLEAN` merge state while the job check runs of other workflows had not appeared yet, so pull requests merged with red or unfinished CI when the ruleset required no checks (reported by fluxus; ADR-0369, which amends ADR-0311 and ADR-0365).
- **Any failing check parks the item, required or not**: `success`, `neutral` and `skipped` pass; `failure`, `timed_out`, `cancelled`, `action_required`, `startup_failure` and `stale` park as `checks-failed: <check> (<conclusion>) <link>`. A timeout adds `; pending: <checks>`. Park names and classes are unchanged.
- **`roundfix deliver status` prints `Turn: <slug> advancing at checking; waiting for <n> check(s): <names>`**, and the console log names the waiting, completed and unreadable checks.

## [0.136.0] - 2026-11-06

### A numbered-file collision between queued Specs parks before the Run

- **Project Config gains `delivery.numbered_files`**, a list of path patterns in the `delivery.derived_paths` path grammar, empty (off) by default: files a repository numbers in sequence, such as `drizzle/*.sql` and `drizzle/meta/*_snapshot.json`. A matching file whose name starts with digits is a Numbered File. The queue reads the list from the fetched default-branch commit, with User Config beneath it.
- **Delivery Revalidation parks an item whose Numbered File collides** before its first Run, and a retry of an item that has not run refuses while it collides: two files in the same directory with the same number, one added by the item (on its branch or declared by a pending Task's `creates:`) and one on the default branch or added by an earlier item still in the queue. The park is `numbered-file-collision`, in the `conflict` Park Class, and names each pair, the other item and the next free number. Before, queued Specs that each generated a migration from the same main collided at merge time and were renumbered by hand (reported by fiscus; ADR-0367). The queue does not renumber.
- **A `watch.push_remote` that starts with `-` is refused at configuration load**, because Roundfix passes it to `git fetch` as a remote; a value such as `--upload-pack=<cmd>` would otherwise be read as a Git option.

## [0.135.0] - 2026-11-06

### A large authored data file is reviewed apart, not omitted

- **Project Config gains `pre_pr_review.data_paths`**, a list of paths, directories ending in `/` and whole-path patterns, validated like `pre_pr_review.omit_paths` and read from the base commit. A changed file it matches leaves the code diff with the reason `data-path` and is reviewed apart instead of omitted. Before, a large authored data file (a ~550 KB catalog of fiscal rules) had to go into `delivery.derived_paths`, and the reviewer never read it (reported by fiscus; ADR-0368, which amends ADR-0282).
- **The data diff goes into up to four Data Review Segments**, sent after the code prompts in the same session in every round. Whole files are packed in path order within the provider's bound; a file that does not fit is cut at its hunks, and a hunk at its lines, each piece keeping its file header and a recomputed hunk header so anchors stay valid. A fifth segment blocks the review with the actionable size refusal.
- **The review record lists `dataSegments`, and a finding from one carries `dataSegment`.** `delivery.derived_paths` and `pre_pr_review.omit_paths` keep their meaning, and a review without the key sends the same bytes as before.

## [0.134.1] - 2026-11-05

### An external skill is checked only for presence

- **`roundfix doctor` and `roundfix baseline update` check a required external skill only for presence**: an entry in `skills-lock.json` and its folder. A copy that differs from the Setup Snapshot raises no warning, `DR-SKILL-DIFFERS-FROM-SNAPSHOT` is gone, and `baseline update` neither lists it nor restores it. A missing required external skill is still reported and restored. Before, a copy installed from the skills catalog that differed from the snapshot was flagged and offered for restore, which would have replaced the catalog copy (reported by fluxus and vortex; ADR-0364, which amends ADR-0221, ADR-0224, ADR-0241 and ADR-0264).
- **The JSON output of `roundfix baseline update` no longer has the `skills.differing` field.** A script that reads it must stop expecting it.
- **The twelve Roundfix-owned skills keep their check**: the installed copy passes when its digest equals the binary's copy or its version is equal or higher, with no network. `roundfix baseline skills restore` still restores an external skill when asked explicitly.
- **A skills lock entry must still be well formed**: every entry is a JSON object or `null`, and a required entry is an object; any other value is refused, naming the entry.

## [0.134.0] - 2026-11-05

### A queue item shows its turn, and the pre-PR review gets its own capacity

- **`roundfix deliver status` prints one `Turn:` line per item that is neither merged nor parked**, from the live owner's Turn Record: `advancing at <stage>`, `reviewing; <held> of <capacity> review slot(s) held`, `waiting for a review slot (<n> of <m> waiting)`, `waiting for prerequisites: <slugs>`, `waiting for the owner's turn (<n> of <m> waiting)` or `waiting for the owner to read it`. A stage keeps its meaning, the next step; the `Turn:` line says whether it runs or waits. Before, an item at `reviewing` looked like a running review while it waited for another item's whole delivery (reported by fiscus; ADR-0365).
- **The pre-PR review runs in review slots beside the owner's item.** Up to `delivery.review_concurrency` reviews (User Config, default `2`, at least `1`; ignored with a warning in Project Config) run in read-only sessions on their own item worktrees, and a poller hands retried items at `reviewing` to the slots every 30 seconds. Order is kept: a queued item starts only when no earlier item is between its Implement Run and its merge; archive, gate, publication, check wait and merge stay one item at a time.
- **The `Limits:` line names the review concurrency**: `concurrency 1, review concurrency <n>`. A script that matches the whole line sees the new field.

## [0.133.1] - 2026-11-05

### A main merge is a review delta, and a segment is measured from its Effective Base

- **A conflict-free merge of the default branch keeps the pre-PR review's Reviewer Lineage.** When the head descends from the reviewed head, the new merge base descends from the recorded one, every merge since brings in only default-branch commits and the reviewed head carries onto the new base without conflict, the next round reads only the item's own delta, starting from that carried tree (`lineage.deltaBase`). Before, merging main into an item before a retry opened round 1 and reviewed everything again, with new findings (reported by fiscus; ADR-0366, which amends ADR-0197, ADR-0282, ADR-0286 and ADR-0352). A rebase or any other move of the merge base still starts round 1.
- **Review Segments are measured from each commit's Effective Base**, its merge base with the current default branch. A commit cut from an old default branch shows only its own change instead of the default branch's work as reverted, so it no longer blocks the review by size; a segment measured elsewhere records `measuredFrom`. A single commit or a fifth segment that still exceeds its bound blocks as before.
- **`roundfix deliver status` and `roundfix deliver retry` print a `Review:` line before a review that will restart at round 1**, naming the head and one of six reasons.

## [0.133.0] - 2026-11-05

### runs list reads as a table, and the Run Browser draws, at a terminal

- **`roundfix runs list` prints a table at an interactive terminal**: a header and aligned columns `RUN` (the eight-digit short id), `REPO` (only when the listing spans repositories), `STATE`, `TARGET`, `AGENT`, `STARTED (<zone>)` in the machine's local time and `DURATION`; only `TARGET` is cut with `…` to fit the width. `--wide` shows the full Run id and adds `KIND`, `BRANCH` and `WORKTREE`. Piped output and `--format plain` keep the stable line byte for byte, so agents and scripts see no change; `--format table` forces the table, and `--wide --format plain` is a usage error (reported by the maintainer; ADR-0363).
- **The Run Browser, the attach cockpit and the owning cockpit receive the terminal itself**, so they draw. Before, bare `roundfix attach` and bare `roundfix runs` handed the terminal program a wrapped writer it could not measure: it drew nothing and ended at once with exit `0`. Any other writer is now refused by type.
- **A Run Browser closed without a selection says so**: `roundfix: Run Browser closed (<key>); no Run selected.` on stderr, exit `0`.
- **`attach` and `runs show` accept the short id** (eight to sixteen hexadecimal digits of the Run id's random suffix) when it names one Run; two or more matches are a usage error listing every full id. Every other command keeps requiring the exact id.

### Republication of 0.132.1

- **0.133.0 also ships the 0.132.1 changes below.** The 0.132.1 npm publication published the five `@roundfix/cli-*` platform packages, then the transparency log answered `409` for the `roundfix` package. npm never received `roundfix` at 0.132.1, and that version has no GitHub Release. Install 0.133.0.

## [0.132.1] - 2026-11-05

### Only a .git entry that Git accepts marks a Git root

- **A `.git` entry marks a Git root only when Git itself would accept it**: a directory whose `HEAD` names a ref or an object and whose common directory holds `objects` and `refs`, or a regular file that starts with `gitdir:`, as a linked worktree or a submodule writes it. Any other `.git` entry is skipped and the walk continues with the parent, as Git does. Before, any file or directory named `.git` stopped the walk, so a plain `~/.git` folder that another tool created (holding only `gk/` and `info/`) made the home directory a Git root: `worktree.location` was refused and `roundfix init --scope project` wrote `.roundfixrc.yml` into the home directory (reported by the maintainer; ADR-0362, which amends ADR-0357).
- **The rule is read from the file system, with no `git` process**, so loading configuration stays fast and needs no `git` binary. Configuration resolution and the project scope of `roundfix skills install` now use this one walk; the separate copy in `skills install` is gone.
- **The Roundfix skill's `runs` and `review-runs` references, the configuration and `runs` guides state the rule.** A real repository, a linked worktree and a nested repository under a stray ancestor `.git` resolve as before.

## [0.132.0] - 2026-11-05

### A secret refusal of a Task commit is repairable and visible

- **The Task commit's Secret Scan runs as `settlement check: secret scan`, the last check of every Verification attempt**, after the Settlement Checks and in every Task Graph. A Secret Match on the first attempt returns as Verification Feedback for the one repair turn, with `Task commit carries a secret: <path>:<line>: <kind>` and a `Fix:` line that names a value no Secret Pattern matches (letters only, or fewer than 20 characters), and the second attempt scans again. Only a match on the final attempt settles the Task `failed`, with the same reason as before and no Task commit. Before, the scan ran after the last attempt, so the Agent never learned of the refusal (reported by fiscus; ADR-0361, which amends ADR-0292).
- **The diagnostic, the prompt, the reason and the `secret_scan` event carry only path, line and kind, never the value**; the event now names its attempt. The scan's matching rules are unchanged: it still reads only the lines the commit adds, and a value that a tracked file already holds is still refused.
- **`roundfix runs causes` lists each secret refusal as an item of kind `secret-scan`**, with its Spec, Task, Run, attempt (`null` for an event an earlier release wrote) and locations; JSON adds `matches` with each path, line and kind, and every other item has `matches: null`. Its class is `repository-convention`, set by its kind, and the attempt's failed scan is not listed again as a `verification` item. Runs from earlier releases are listed too.
- **A `run-unresolved` park names its failed and skipped Tasks**: `run-unresolved: <task> failed: <reason>; skipped: <task>, <task>`, each reason cut to 300 characters, in `deliver status` and the Pending Question. When the failed Task's commit carried a secret, the next action says how to amend the value and retry. A Run with neither keeps the bare `run-unresolved`, and the Park Class stays `finding`.

## [0.131.0] - 2026-11-04

### A retry after a QA precondition refusal runs the whole QA gate

- **A later Run never imports a Precondition Refusal as its previous QA report.** Before a QA pass builds its matrix, the QA Report Import refuses a candidate commit when any QA Report it adds or modifies records `rows_blocked_precondition` above zero. The import event says `refused` with `precondition refusal: <report path>`, nothing is copied into the Run Worktree, and the pass runs the repository Verification precondition and then the Agent session. The refusal does not search an older candidate. Before, a retry re-committed the earlier refusal without an Agent session and refused again at the same precondition (reported by pantheon; ADR-0355).
- **A failed or passing QA pass that built its matrix is still imported byte for byte**, as ADR-0194 requires, and the refusing Run still writes and commits its refusal report.
- **The Precondition Refusal report goes through `verification.format` before its commit**, as every QA Report does, and a failing formatter restores its bytes. This was already the behavior and is now pinned by a test. Without `verification.format` the Daemon commits its reports as written, so a repository whose Verification checks the formatting of `qa/` files configures it.
- **The Roundfix skill's `implement` reference and the configuration guide state what the import brings in, what it never brings in, and how to start a pass with no previous report**: remove the earlier Run's Run Worktree and Run Branch after its Tasks are carried forward, a destructive Git operation that a refusal never needs.

### The Backlog and Findings contracts show the Waiting Declaration

- **The Baseline's copyable Backlog Entry and Finding frontmatter end with `# waiting_on: …` and `# since: YYYY-MM-DD` as commented lines**, and each contract adds one sentence: an `open` Backlog Entry, or a `pending` or `partial` Finding, that waits on someone or something outside the repository may uncomment them. A copy made unchanged declares no wait. Validation stays with `roundfix follow-up` (ADR-0353).
- **`roundfix baseline update` brings the change as a Managed Refresh** of `docs/agents/docs-layout.md` and `docs/agents/setup-context.json`. Both clauses keep their identity and `mandatory` force, and every other Baseline clause keeps its bytes.

### Read-only Run commands work outside a repository

- **`roundfix runs list` outside a Git repository lists every repository**, as `runs list --all` does, with the repository column, and exits `0`. Before, it exited `2` naming `--all`. Inside a repository, a stray one included, the scope is unchanged (reported by the maintainer; ADR-0357).
- **Bare `runs`, `runs list`, `runs show`, `attach` and `events` are Read-Only Run Commands**: they run from any directory and print a `worktree.location` refusal once on stderr as `roundfix: warning: <refusal>; commands that create a Run Worktree refuse it`, then keep their output. Before, a stray `.git` in a parent such as the home directory made each of them exit `2`. Inside a Git repository their output is unchanged.
- **The `worktree.location` refusal names the Git root and the `.git` it found**: `worktree.location must not be inside the repository tree: "<location>" is inside the Git root "<root>" (found "<root>/.git")`. The old text stays as its prefix, and `stop`, `reconcile`, `implement`, `deliver`, `gc` and `doctor` keep refusing.

### A Task Context path the Task deletes is not unresolved

- **An `interface:` or `instruction:` Task Context path missing from the checked tree reports no `SC-REF-UNRESOLVED` when `HEAD` or the Delivery Base tracks it** and the checked root is the top level of its Git work tree. A Task that removes a file its own Context lists now settles, and the QA gate, the Delivery Queue and `roundfix spec check` accept the committed removal. A path no such revision tracks, a mistyped one included, still reports the finding with the same summary (reported by fiscus).
- **That finding's fix no longer says "Create"**: `Remove the Task Context entry for <path> from <task>, or declare it under deletes: when the Task removes it; replace it only with a path the Task itself reads or changes.`
- **`write-tasks` and its Task template list a file the Task removes only under `deletes:`**, never `interface:` and never `instruction:`, and the Roundfix `spec` reference and the spec command guide state the rule.

### The Baseline update leaves owned skill lock entries unpinned

- **`roundfix baseline update` and `roundfix skills install --target project` remove the `ref` of each existing `skills-lock.json` entry naming an installed Roundfix-owned skill**, beside the `computedHash` they already rewrite; every other member, its order and every external entry keep their bytes. An entry without `ref` is the skills CLI's own default-branch form, so `bunx skills update -p` no longer reinstalls the older catalog copy the stale `ref` pointed to. A second run changes nothing (reported by marcioaltoe-skills, seen in quaestor; ADR-0359).
- **Both commands report the removal.** `skills install` prints `Removed skills-lock.json ref: <name>` after the `Updated skills-lock.json computedHash:` lines; `baseline update` prints `- lock ref removed <name>` after the `- lock updated` lines and adds `skills.lockUnpinned` to its JSON.
- **`roundfix doctor` warns on a Stale Owned Lock Entry** with `; DR-SKILL-LOCK-STALE: skills update would replace these Roundfix-owned skills with the copy their skills-lock.json entry pins: <names>` on the `skills:` line, for an installed owned entry with a `ref` or a `computedHash` other than its tree's. An `ok` line becomes `warn` and gains `next: roundfix skills install --target project`; `failed` and `unversioned` keep their status, external entries are never named, and Doctor's exit code does not change. The release plan's `skills` check reads the same line.

### The vendored catalog skills and the Setup Snapshots follow catalog commit `c8b2e85`

- **This repository's maintainers only: `make skills-third-party-bump` pins the 33 vendored catalog skills, their `skills-lock.json` entries and the five upstream Setup Snapshots to one full commit of the catalog's `main`** (or `SKILLS_REF`, from `SKILLS_CATALOG`), through the asset sync, the confirmed `roundfix baseline skills restore`, `make baseline-digests` and the managed refresh. It reads `SKILLS_REF` and `SKILLS_CATALOG` from the environment, so neither becomes shell source, and before any writer runs it refuses a Roundfix-owned skill in the lock, a ref that is not a full 40-character commit, a catalog value starting with `-`, a commit the catalog does not serve, a vendored folder without a lock entry and a lock entry without a single `skills/*/<name>` tree at that commit. It also succeeds when the vendored skills already match the requested commit: the restore preview's no-changes exit `0` is accepted, and any other zero exit is refused. `make skills-update` is retired (ADR-0360).
- **The bump ran at `c8b2e85`.** All 33 catalog entries name that commit, every vendored folder equals the catalog's tree, and `systematic-debugging` lost five obsolete files. A new documentation contract fails on any vendored folder that differs from the tree its Catalog Revision publishes.
- **The Setup Snapshots the Baseline ships follow catalog commit `c8b2e85`.** `systematic-debugging` moved in every profile, `ui-ux-pro-max` in the two TypeScript snapshots and `developing-with-streamlit` in `python`; no skill joined or left a snapshot. An adopter's next `roundfix baseline update` rewrites the Setup Manifest's `catalogDigest` and lists each moved skill it holds under `skills.differing`, and `roundfix doctor` names it with `DR-SKILL-DIFFERS-FROM-SNAPSHOT`; restore it with `roundfix baseline skills restore --profile <id> --skill <name>`.

### Tests

- The Roundfix skill is at version 0.1.183.

## [0.130.1] - 2026-11-03

### Republication of 0.130.0

- **0.130.1 ships the 0.130.0 changes below unchanged.** The 0.130.0 npm publication stopped after `@roundfix/cli-darwin-arm64`, when the transparency log answered `409` for `@roundfix/cli-darwin-x64`. npm never received the `roundfix` package at 0.130.0, and that version has no GitHub Release. Install 0.130.1.

## [0.130.0] - 2026-11-03

### The Claude review segments a large candidate and omits declared paths

- **A Claude round-1 pre-PR review above its prompt budget is reviewed in up to four Review Segments**, as the Codex review already was, with each segment prompt estimated within the budget. Each segment records `estimatedPromptTokens`, and a segmented record sums them. A single commit that does not fit keeps the existing refusal, and a fifth segment refuses with `review prompt too large: … a review allows at most 4`. Round 2 and Correction Review keep their refusals unchanged (reported by vortex).
- **`pre_pr_review.omit_paths` in the Project Config keeps files out of the review** without declaring them as `delivery.derived_paths`. Entries use the `derived_paths` grammar, and a directory entry ending in `/` omits everything beneath it. The key is read from the candidate's base commit only. Omitted files appear in `omittedPaths` with reason `omit-path`, and the summary adds `, <n> of pre_pr_review.omit_paths` when any were omitted. The `roundfix init` templates are unchanged (ADR-0352).
- **Every review size refusal names the three largest files in the diff** with their byte counts and points to `pre_pr_review.omit_paths`.
- **A `review-blocked` park carries the first line of the reason** as `review-blocked: <reason>`, so `roundfix deliver status` says why the review stopped. The Park Class stays `review`.

### The follow-up names what waits on someone else and where each item went

- **An open Backlog Entry or a pending or partial Finding may declare `waiting_on` and `since` (`YYYY-MM-DD`) in its frontmatter.** A valid declaration makes it a Waiting Item in the `waiting` class, outside the four ranked classes. `roundfix follow-up` holds Waiting Items back by default and counts them on the `backlog` and `findings` lines. `--all` lists them after every ranked item, oldest `since` first, with ` — waiting on <who> since <date>`. A Waiting Item is never sent to the judge (reported by fluxus; ADR-0353).
- **A malformed declaration keeps the item in its ordinary class** and reports `waiting_error` in JSON and ` — invalid waiting declaration: <reason>` in text. JSON gains `waiting`, `waiting_on`, `since` and `waiting_error`, omitted when empty. `--all` with `--status` exits 2.
- **The repository inbox skips files and folders whose name starts with a dot**, such as `.gitkeep`.
- **The `--follow-up` Skill Mode takes `all`**, writes a Waiting Declaration when the plan keeps an item waiting, and reports where each consumed message, Finding and Backlog Entry went.

### The Spec skills announce the Spec Events the user defines

- **`write-prd`, `write-techspec`, `write-tasks`, `archive-spec` and the Roundfix `implement` reference gain a Spec Event Announcement step** for `new`, `authorized`, `started`, `deadline proposed`, `blocked`, `completed` and `cancelled`. The step exists only when the user's own instructions define its destination and format; otherwise it is skipped silently. It never waits for a reply or fails the step it follows, and an Agent inside a Daemon-assigned Run never announces. The Supervisor that started the Run or queued the item announces `started`, `blocked` and `completed` (reported by jarvis; ADR-0354).

### Tests

- The Roundfix skill is at version 0.1.179.

## [0.129.1] - 2026-11-02

### A glossary definition written as a list item counts

- **The Spec Consistency Check reads a Glossary Definition written as a line that starts with `**Term**:`, `**Term** —`, `- **Term**:` or `- **Term** —`**, where the list marker may also be `*` or `+`. One reader feeds `SC-GLOSSARY-UNDECLARED`, `SC-GLOSSARY-UNPLANNED` and `SC-GLOSSARY-MISSING`, so a list-style glossary no longer reports a defined term as missing or a covered bold phrase as undeclared. A nested or numbered item, an ASCII `-` or `--`, a heading and bold inside a sentence still do not define a term (reported by pantheon).
- **`SC-GLOSSARY-MISSING` names the accepted forms, and `SC-GLOSSARY-UNPLANNED` prints the line-anchored Verification command** that passes only when the glossary holds such a definition, exact in case.
- **`write-prd`, `write-tasks` and the Roundfix `spec` reference state the same forms and command**, so a Task's glossary Verification and the check agree.

### Tests

- The Roundfix skill is at version 0.1.172.

## [0.129.0] - 2026-11-02

### The release decision travels with the Spec

- **A PRD may declare its Delivery Type** in the frontmatter: `type: feat`, `fix`, `perf` or `refactor`. `roundfix spec check` reports any other value as `SC-PRD-TYPE`. The archive copies the type into the Archive Record, and the Delivery Queue titles the pull request `<type>: deliver …` from it, so a fix Spec ships as a patch. A Spec without a type delivers as `feat: deliver`, as before (reported by argus).
- **An Archive Record refuses a malformed `type`** (empty, null, a list or an unsupported value) instead of falling back to `feat`.
- **An approved authorization record that grants `release` can carry `release_ceiling` (`patch`, `minor` or `major`) and `release_paths`.** `roundfix release plan` takes those records as the answer to `approval_required` while the plan stays within every delivered Spec's ceiling and nothing is breaking or classified by hand. It names the records it read in text and in the new `releaseAuthorization` JSON object. Without a ceiling in the range, the plan asks exactly as before (reported by argus).
- **Backlog Entries are planning evidence** in the release plan, beside `docs/specs/`, `docs/adr/`, `docs/findings/` and `docs/handoffs/`, so a plan commit that files or adopts them no longer needs manual classification.
- **`write-prd`, `write-techspec` and `write-tasks` fill the type and ask the release question at planning time**, and the Baseline's release and authorization clauses name the Release Ceiling (ADR-0349).

### An approved Baseline update deletes the Retired Skills

- **`roundfix baseline update` deletes each Retired Skill whose copies it proves unedited against `skills-lock.json`**: the `.agents/skills/<skill>` folder, the `.claude/skills/<skill>` link or copy, and the lock entry. The preview lists every deletion and the Plan Digest binds them. An edited, unrecorded or unsafe copy is kept and the preview says why. Nothing outside the Retired Skills is ever deleted: `context7-cli`, `exa-web-search` and a repository's own skills stay. ADR-0350 supersedes ADR-0246 (reported by argus).
- **The deletion and the lock write go through a root anchored at the repository**, so neither a symlinked `skills-lock.json` nor a parent swapped for a symlink can redirect them outside it.
- **Correction to 0.127.0:** that release note said `baseline update` removes the Retired Skills from an adopter. Up to 0.128.0 it only listed them under `Skills retired`; deletion starts with this release.

### QA evidence links resolve in the committed tree

- **A QA Report's evidence links must resolve in the committed tree.** Settlement refuses a report that links evidence Git ignores or that is missing, names each link and its state, and gives the QA Agent one repair turn. `spec.RelativeLinks` is the shared reader (ADR-0351) (reported by argus).

### Tests

- The Roundfix skill is at version 0.1.171.

## [0.128.0] - 2026-11-02

### The Spec Check leaves the QA gate unprobed and prints its expected Verification

- **`roundfix spec check --run-verification` never probes the QA gate's derived Verification, whatever the Task's status.** It reports the gate as `not probed` with reason `qa_gate`, and the verdict line counts it as `not probed (QA gate)`. The Daemon and the Spec Check read the same predicate. Before, a QA Report kept from an earlier failed Run made the derived command `vacuous`, and a corrective Task with a repeated QA could not pass the strict check (reported by fluxus).
- **`SC-QA-VERIFICATION-AUTHORED` prints the exact `## Verification` block the QA Task must carry**: after `fix:` in text output and in the finding's new `expected` field in JSON. The `write-tasks` template and skill teach copying it from there (reported by quaestor).

### Tests

- The Roundfix skill is at version 0.1.167.
- The judge ceiling test writes its spend log for the current month; it failed from 2026-11-01.

## [0.127.0] - 2026-10-31

### Runs load the skills the dispatch selects, and the Baseline follows the curated catalog

- **Every Task and QA prompt of a repository with a skill dispatch guide names the guide and tells the Agent to load only the skills that match its work**; `implement-task` and `qa-gate` carry the same rule, the Spec Context Bundle lists the guide, and a change to the guide refuses carry-forward. An implementation Agent names what it loaded on a `Skills loaded:` line in its Result (the Agent's own claim; the Daemon does not check it).
- **The Setup Snapshots follow catalog commit `86df860`.** `design-patterns`, `diagnosing-bugs`, `fixing-metadata`, `game-changing-features`, `refactoring-analysis`, `tdd` and `to-prompt` are Retired Skills: no module, trigger, bundle or snapshot names them, and `baseline update` removes them from an adopter.
- **The dispatch starts person-started skills only when the person asks** (`architectural-analysis`, `grill-with-docs`, `humanizer`, `writing-clearly-and-concisely`, `web-design-guidelines`), keeps `wcag-audit-patterns` for a formal audit, and gives product UI (`interface-design`) and public pages (`frontend-design`) separate bundles.
- **`implement-spec` is retired.** The binary ships twelve owned skills; the Roundfix skill keeps the two delivery rules only `implement-spec` stated.

### The Delivery Queue resolves derived-record conflicts after the archive

- **A Pull Request conflict only in derived records resolves in the queue after the item is archived, the coverage record included.** The sanction is the delivered item's own Archive Record; without it the write is still refused and the item is left unchanged.

### The template's tooling row passes, and a Wave collision is refused before the Run

- **The templates' no-mutation Tooling authority row passes `roundfix spec check --strict`** when it cites a record whose `paths` is `[]` and ends with `bounded files: none`; a row citing a grant with Governed Paths, or declaring a mutation, without bounded files is still refused with `SC-TOOLING-UNBOUNDED` (reported by quaestor).
- **A completed Task never forms a Wave collision** in the Spec Check, the QA gate's precondition, the settlement checks or the Daemon's pre-dispatch refusal; a Task reopened to `pending` counts again (reported by quaestor).
- **`roundfix implement` refuses a Wave collision before it records a Run** when the Task Capacity is above 1, exiting `2` with each pair, its shared files and the `needs` edge that orders it.

### Follow-up takes every documented message type, and an archived-out Spec Root is healthy

- **`roundfix follow-up --messages` accepts an empty `type` or one of `feat`, `feature`, `finding`, `fix`, `information`, `other`, `perf` and `refactor`**, and a refused type's error lists them (reported by quaestor).
- **An absent Spec Root inside the repository counts as an empty one** in every command that enumerates Specs: the follow-up `specs` source is `checked` with count `0`, and `spec check`, `deliver plan`, `deliver status`, `stop`, `resume`, `history sanitize` and `baseline update` behave as for an empty root. A named Spec, a broken link or a missing external root is still refused (reported by quaestor).
- **The follow-up guide and the Roundfix skill name the JSON fields** of the list and status reports and the accepted message types, checked against the command by a contract test.

### The untasked-skills check reads the files the fingerprint reads

- **`SC-SKILLS-UNTASKED` no longer asks for a skills Task when a Task changes only a Go test file** under a covered Behavior Surface; the check and the skill coverage fingerprint share one predicate. A source file still triggers it.

### Tests

- The Roundfix skill is at version 0.1.165.

## [0.126.0] - 2026-10-27

### The skills lock describes what is installed

- **`baseline update` and `skills install --target project` rewrite the `computedHash` of each Roundfix-owned skill they install** in an existing `skills-lock.json`, keeping `source`, `ref`, every other field and the key order; no entry or lock is created. The result reports `skills.lockUpdated` and prints `Skills lock updated: <count>` followed by one `- lock updated <name>` line per name (reported by quaestor).

### A Run without a QA gate does not end Clean with the repository red

- **The repository Verification runs at settlement for every Task, with or without a QA gate** (`verification.repository_at_settlement`, on by default; `defaults.verification` is `make verify` unless configured). The Spec Consistency and authorization checks still run only in a graph with a QA gate.
- **A Run without a QA gate checks its integrated tree once before Clean** (Integrated Repository Verification) when Task Capacity is above one and two or more Tasks completed; a failure ends the Run `Unresolved` and names the command and its diagnostics file (reported by quaestor).

### Settle follows the branch's plan and the Task commit's rules

- **`roundfix settle` refuses to run inside a Run or Task Worktree** and names the checkout recorded for the Run.
- **Settle reads the current plan:** a kept Run Worktree the branch is ahead of is fast-forwarded and reloaded (`Run Worktree advanced: …`); a diverged branch or an overlapping change is refused with the files named (reported by quaestor).
- **Settle applies the Task commit's executable rule:** an untracked executable is committed only when the Spec's authorization lists it under `executables`; a tracked file whose mode changes is committed by both.

### A declared QA row matches the criterion it names

- **One `## Unreachable Acceptance` declaration may name several criteria**, and `roundfix qa-report accept`, settlement and archive match each declared-blocked row to a criterion a declaration names. Every report accepted before is still accepted; a refusal names each unmatched row. `write-prd` and `qa-gate` say each criterion becomes its own QA row (reported by quaestor).

### A profile proof under load does not park the work

- **A profile proof whose disposable session answered passes when only its close fails**, with one warning. The unclosed session is recorded under `~/.roundfix/unclosed-proof-sessions/` (no environment values) and the next proof of that runner closes recorded sessions first. A session that never answered still fails.
- The close shares the attempt's Proof Setup Deadline instead of a fixed five seconds, a timed-out step is named as `profile proof step "<step>"`, and only a setup deadline counts as a proof timeout (reported by vortex).

### Tests

- The Roundfix skill is at version 0.1.158.

## [0.125.0] - 2026-10-27

### Runs keep the disk from filling

- **Implement Runs and the Delivery Queue's repository gate trim every declared Shared Build Cache by themselves.** Each Run start and each gate apply the GC Command's rules under a thirty-second budget and record a `shared_cache_trim` Run Event; a trim never changes a Run's or the gate's result. `roundfix gc` still trims on demand.
- **`roundfix doctor` warns on low disk.** A `disk-space:` line reports `DR-DISK-LOW` when less than 10,240 MiB is free where worktrees or a Shared Build Cache live, with `next: roundfix gc`, and `DR-DISK-UNREAD` when free space cannot be read. Both are warnings and never change the exit code.

### Runs are not lost to an authorization row or a provider at capacity

- **A qualifying QA partial accepts an outside-evidence row the Spec's own authorization keeps offline**, recorded as `blocked (environment: <subject> prohibited by Spec authorization)`, in settlement, `roundfix qa-report accept`, `roundfix archive` and the Delivery Queue alike. Nothing else about a qualifying partial loosens.
- **A Provider System Error moves the work to the next Fallback Selection** in a Task's first turn, in its repair turn and anywhere in a QA turn; only an exhausted chain parks `runtime-infrastructure`. A QA fallback session never inherits a verdict the failed turn wrote.

### The status and the guides say what to do next

- `roundfix follow-up --status` prints no blank field when the release needs a manual classification: `Next release` says no version is proposed and how many commits need classifying, and `Waiting on the maintainer` names the `roundfix release plan` command.
- The Park Class table maps each class to its own blockers, and the `secret-found` next action is stated as the queue prints it.
- `write-tasks` tells authors to declare a shared test helper, fake, fixture or golden in every Task that changes it.

### The follow-up mode consumes what it reads

- **The `--follow-up` Skill Mode accepts the pending handoff and pops every ai-memory message** once its content is recorded, instead of only listing them; `--status` stays read-only and accepts no handoff.

### A Spec delivers the executables it names and archives a declined QA gate

- **A Task commit keeps an untracked executable file only when its exact path is listed under `executables` in the Spec's authorization record**; every other executable is refused, also inside new directories, and the refusal and `write-tasks` cite the rule.
- **A Spec whose Task Graph declares `qa: declined` with a `qa_reason` archives once every Task is completed**, without a QA Report and without an override; its Archive Record has the disposition `no-qa`.
- `roundfix settle` reports only the Run Worktrees it actually removed (reported by quaestor).

### A profile change keeps the recorded decisions

- **`baseline plan --profile <id>` carries every Setup Manifest decision the new profile still selects** and asks for every missing answer in one refusal. `baseline update --decision profile=…` refuses and names the plan command without writing.
- An apply names each Root Backup it writes; a no-change `baseline skills reconcile` names the Setup Snapshot revision the binary carries; `baseline skills restore` writes Claude Skill Links where the repository keeps `.claude/skills` links (reported by quaestor).

### The Baseline setups stop sending agents to the Secondbrain inbox

- **Every upstream setup now carries `knowledge-workspace` 0.6.2 from marcioaltoe/skills `b56fc5ff`**, which sends cross-project exchanges through ai-memory messages instead of the retired Secondbrain inbox. After `roundfix baseline update`, adopters run `roundfix baseline skills restore --profile <id> --skill knowledge-workspace` (preview, then `--confirm-plan`) to install it.

### Tests

- The unreaped-group test waits for its member to be a zombie, and the Hard Link rule reports named, aliased and dot-imported hard links in every module test file.
- The Roundfix skill is at version 0.1.151.

## [0.124.0] - 2026-10-26

### The Spec Check probe leaves completed Tasks alone

- **`roundfix spec check --run-verification` no longer re-runs a completed Task's Verification.** The probe selects Tasks with the same rule the Daemon schedules by: every status except `completed`, so a pending, in-progress or failed Task and a reopened QA gate are still probed. Resuming a Spec whose first Task is done no longer reports a red `unknown` or `vacuous` for delivered work (reported by vortex on Spec 0162).
- Each completed Task's command is named as not probed, with reason `completed`, in a text line and in a new optional `verification.notProbed` JSON list, and counted on the verdict line; it never changes the exit code. The schema stays `roundfix-speccheck/v1`, and output for a Spec with no completed Task is unchanged.
- The `spec` guide, the Roundfix skill reference (skill version 0.1.142), the `qa-gate` skill and ADR-0148 describe it.

### The Baseline setups follow the consolidated skills catalog

- **Every upstream setup now follows marcioaltoe/skills `8d71fade`.** The five bundled setup snapshots move from `65d5f36` with the same skills in the same order. The only content change is `onioncry` (its `metadata.source` now names marcioaltoe/onioncry), in the `standard-typescript-monorepo` and `go-cli-typescript-monorepo` setups. `skill-architect` and `writing-for-agents`, removed upstream, were in no preset.
- An adopter's next `baseline update` records the new catalog digest. Adopters of the two TypeScript setups see `onioncry` reported as differing from the snapshot until they run `roundfix baseline skills restore --profile <id> --skill onioncry`.

## [0.123.0] - 2026-10-26

### A Python Baseline Profile

- **New built-in `python` profile** for Python projects run with uv, ruff, ty and pytest, whether a command-line tool, a backend service or a worker. It fixes no application surface: surface rules belong in the repository's own `docs/agents/specific-repository.md`. A new `python` module renders `docs/agents/python.md`, whose gate checks the lockfile offline (`uv lock --check --offline`), formats and lints with ruff, type-checks with `uv run ty check --error-on-warning` and tests with pytest, selecting a new test by its node id alone.
- **The `python` setup is the upstream preset.** The asset sync imports `setups/python.txt` from marcioaltoe/skills `65d5f36` (52 skills, including the six `ai-memory-*`). The module dispatches the uv, ruff, ty, pytest and python-services skills whenever their work arises, and Typer, FastAPI, python-file-pipelines and Streamlit only when the repository has chosen that tool.

### `roundfix baseline starters` writes a profile's Starter Files

- **New `roundfix baseline starters --profile <id> [--confirm-plan <digest>]`.** A Baseline module may offer Starter Files: repository tooling files the Baseline never manages afterwards. The `python` profile offers a `Makefile` (`verify: lock-check fmt-check lint typecheck test`), a `.roundfixrc.yml` (Project Config with `make verify`, `uv sync --group dev --frozen` bootstrap and caches) and `.github/workflows/verify.yml` (CI running `uv sync --locked` and `make verify`).
- The preview marks each path `create` when absent or `keep` when anything exists, prints a Plan Digest and exits 3; confirming that exact digest creates only the absent files, never overwrites or compares an existing one, and removes what it created if a write fails. Confirming is the maintainer's express authorization for exactly those paths. Once written, each file belongs to the repository and stays outside the Change Plan and Setup Manifest. JSON output uses `roundfix/baseline-starters/v1`.
- The `baseline` and context-driven guides, the Roundfix skill reference (skill version 0.1.141) and the glossary (**Starter File**) describe it.

**Adopters with a Python repository:** run `roundfix upgrade`, `roundfix baseline update` choosing the `python` profile, review and apply the plan, then `roundfix baseline starters --profile python` to preview the Starter Files and confirm only those you want. Repositories with their own tooling keep it: an existing file is never touched.

## [0.122.0] - 2026-10-26

### Skill Modes for follow-up, status and unattended work

- **The Roundfix skill reads a Skill Mode from the request.** The first word after the skill's name selects `follow-up`, `status` or `unattended`, with or without a leading `--`, in Claude Code (`/roundfix follow-up`), Codex (`$roundfix status`) and OpenCode (`@roundfix --unattended`). Any other first word keeps today's behavior. A new `modes` reference describes each mode: `status` reports read-only; `follow-up` runs the inventory through `roundfix follow-up`, plans, gathers every decision, triages ai-memory messages (consumed only after their content is recorded), authors and checks Specs, queues them and arms the continuation; `unattended` gathers information, decisions and authorizations before work continues and records each answer in the consuming Spec's `_authorization.md`, or in a Backlog Entry or Finding without authorizations. Roundfix skill version 0.1.140.
- **Up to three questions per call.** The Baseline's stop-and-ask clause now allows at most three independent questions per structured call, never more than the tool accepts; dependent questions still wait. Adopters' refresh records the clause as retained.

### An Agent may start the setup skill

- `setup-context-driven` no longer sets `disable-model-invocation`, so an agent can run the Baseline update when the user asks, without a second manual invocation. Its new "Who starts this skill" section keeps the confirmation with the person: the agent never passes `--confirm-plan` or `--yes` before the user approves the Plan Digest.

### A Task that deletes a tracked file settles

- The citation readers behind the Spec Consistency Check, `roundfix cancel` and `baseline update` (`CitationSources`, `HistoryCitations`, `StaleHistoryCitations`) skip a tracked path that is missing from the working tree, so a Task with `deletes:` settles without staging the deletion with `git rm`. Every other error, such as a tracked path behind a file, still fails.

### `roundfix gc` trims a declared Shared Build Cache

- New `worktree.shared_caches` (User or Project Config, default `[]`): each entry declares a Go build cache `path` (with `{tmpdir}`, `{home}`, `{uid}`), `kind: go-build`, `max_size_mb` and `idle` (at least `2h`). Above the limit, `roundfix gc` removes idle entries oldest first until the cache is within the limit; `--dry-run` reports the plan. It refuses a symlinked directory or one without the go cache README and removes only cache entry files. This repository declares its shared cache at 20 GiB / 4h; the first real run reclaimed 27 GB.

### The internal/cli tests stop reading the live documentation

- Repository test suite only: thirteen `internal/cli` tests that read the live guides and skills moved behind the `docscontract` tag, the upgrade characterization test runs in a fixture workspace, and the suite leak guard fingerprints the repository through Git (plus a mode pass), so a guide or skill edit leaves `internal/cli` cached. No product behavior changes.

**Adopters:** run `roundfix upgrade`, then `roundfix baseline update` and apply the plan (the stop-and-ask clause and the setup skill change), and `roundfix skills install` or `roundfix baseline skills restore` as the update reports. Remove any `git rm` workaround in Tasks with `deletes:`.

## [0.121.0] - 2026-10-25

### The Baseline reports a required skill that is not installed

- **`baseline update` no longer answers `current` with a required skill missing.** When a skill the rendered dispatch or a module requires is not installed (its directory or lock entry is gone, for example after a skills tool removed a skill the catalog retired), the preview now lists it under `skills.missing` with the restore command and reports `plan_ready` (exit 3), the same way it already reports an owned skill older than the binary's. Before, the preview compared the installed skills only with the Setup Snapshot and fell through to `current`, while `--yes` would have restored exactly those skills.
- **`roundfix skills check`** run inside an adopted repository adds one diagnostic per missing required skill to its failure list and exits 1; elsewhere its output is unchanged. `roundfix doctor` already failed on this case and keeps doing so.
- The `baseline` guide, the Roundfix skill reference and the glossary (**Missing Required Skill**) describe it.

## [0.120.0] - 2026-10-25

### The Baseline sends handoffs and messages through ai-memory; the Secondbrain inbox is retired

- **Setups follow marcioaltoe/skills `65d5f36`.** Every upstream setup (go, rust, typescript and the composed go-cli-typescript-bun) is synced to that commit: the retired `handoff` skill is replaced by the six `ai-memory-*` skills (`ai-memory-handoff`, `ai-memory-messaging`, `ai-memory-retrieval`, `ai-memory-durable-pages`, `ai-memory-learning-maintenance`, `ai-memory-routing-install`). The core module dispatches `ai-memory-handoff` and `ai-memory-messaging` instead of `handoff`, so a refreshed Baseline no longer requires a skill the catalog removed.
- **Cross-project continuity through ai-memory.** A new core rule (`rule.core.cross-project-continuity`) replaces the eight Secondbrain inbox clauses: requests and findings for another project go by `memory_message_send` to that project, a received message is consumed only after its content is recorded, and when ai-memory or the receiving project is missing the agent tells the user and keeps the text in its response. The Secondbrain stays the read-only knowledge base. An adopter's refresh records each retired inbox clause as `replaced`.
- **`roundfix follow-up` reads no Secondbrain inbox.** The `secondbrain-inbox` source is gone. `secondbrain.root` and `secondbrain.inbox_namespace` are deprecated: a config that still holds them loads, with one warning per key.
- The `write-idea`, `write-prd` and `write-techspec` skills read ai-memory messages instead of the inbox. The glossary drops Inbox Entry and adds **Cross-project Message**; ADR-0330 supersedes ADR-0095, which is removed. Roundfix skill version 0.1.136.

**Adopters:** after upgrading run `roundfix baseline update` (review and apply the plan), then `roundfix baseline skills restore` for the skills it reports, and remove the `handoff` skill directory and lock entry if your skills tool kept them.

## [0.119.0] - 2026-10-25

### The CI job runs the documentation contracts once

- **This repository's CI only.** A pull request's `make verify-changed` already runs every `internal/docscontract` test, so the "Verify docs" step now skips its second run of that package (`VERIFY_DOCS_TEST=docs-test-skipped` on pull requests; push and release builds still run it). On the first pull request after the change the step went from 173 s to 112 s. A new `internal/verifyselect` test guards the Makefile target, the workflow selection and the `//verify:always` marking of every documentation contract file.
- No product behavior changes.

## [0.118.0] - 2026-10-24

### The test-suite audit, and no test hard-links its binary

- **Root cause of the intermittent `internal/agent` test failures.** On macOS, `syspolicyd` killed a re-executed fake adapter child when the test binary had been hard-linked to extra names that a parallel test was deleting; the child never ran, so its `args.json` was missing. The agent package adapters are now copies of the test binary, a fixture child creates none, and a missing `args.json` now reports the `RunPrompt` error beside the path. Under a load harness of 96 runs, every run passed.
- **A repository rule refuses a hard link in any test.** `TestNoTestCreatesAHardLink` parses every `_test.go` under `internal/` and reports each call of `os.Link`, `syscall.Link`, `unix.Link` or `Linkat`.
- **The test-suite audit** (`docs/references/2026-10-24-test-suite-audit.md`) records the measured wall time, test counts, git spawns, cache behavior and hidden inputs per package, and orders the follow-up Specs 0312–0314.
- No product behavior changes.

## [0.117.0] - 2026-10-24

### `roundfix follow-up` lists pending work in priority order

- **New read-only command `roundfix follow-up [--status] [--messages <path>] [--format <text|json>]`.** It gathers this repository's pending work into one list: pending Secondbrain Inbox Entries of the project's namespace (oldest first), messages the caller hands in as a file, open Backlog Entries and Findings, pending Specs, and the work in progress (active Runs, Delivery Queue items and parks, open Pull Requests through `gh` when available, and git state). Each item names its origin, reference, type, date and what it blocks. With nothing pending and nothing in progress it says so and lists what it checked (JSON `state: nothing_to_do`).
- **Follow-up Priority.** When a judge key is set, the judge answers four yes/no questions per item (a fix? blocks another project? small? affects production?) after a secret scan, the versioned model id goes to the Judge Log, and code orders the items: unblocking fixes and small items first, then system health, then features, then the rest. Without a key, inside a Run or at the monthly ceiling, nothing is sent and the declared type orders the items; the report says why.
- **`--status`** shows work in progress, pending Specs in delivery order, the next release from the Release Plan (or "no unreleased changes"), blockers and what waits on the maintainer. It never calls the judge.
- New User Config keys `secondbrain.root` (User Config only) and `secondbrain.inbox_namespace`. Without them the Secondbrain source is reported missing; the command never fetches, writes or reaches ai-memory.
- A new `follow-up` command guide, the configuration guide, the glossary and the Roundfix skill reference (skill version 0.1.135) describe it.

## [0.116.0] - 2026-10-23

### The documentation contracts cost seconds per active Spec

- **The removed-history citation pass looks each token up in a set.** It compared every cited token against every removed-history path, so each active Spec added about a minute to the documentation contract suite. The lookup is now a set membership test, and the corpus tests share one Spec Consistency Check per active Spec per test process instead of re-running it in every test. Every contract keeps its assertions. On this repository's CI, with two to three active Specs, the "Verify changed" step went from 14m39s to 4m31s and "Verify docs" from 12m38s to 2m53s.

## [0.115.0] - 2026-10-23

### The pre-PR review drops a Result Status Note, and a stale fingerprint names its command

- **Result Status Note.** The Agent writes a non-QA Task's `## Result` while the Daemon holds the Task `in_progress`, so a Result line that says `in_progress` or `Daemon-owned` and a later `status: completed` do not contradict each other (convention C2). The pre-PR reviewer kept reporting that pair as a failure and the validator kept it standing. Before the validator is asked, Roundfix now dismisses such a finding with rule `convention:C2` when its whole anchor lies in a completed non-QA Task's C2 region, the Result holds the note, and the finding's text names `completed` and the in-progress status. A review whose findings are all dismissed this way reads `findings-dismissed` and its `validator` stays `not-needed`. Real contradictions still go to the validator. The delivery conventions move to `roundfix/delivery-conventions/v4`.
- **A stale Behavior Surface fingerprint names the re-record command.** `TestTheSkillCoverageMapIsCurrent` reported only `<id>: stale fingerprint`; the problem now names the command that re-records it. Its other problems keep their bytes.
- The `review` guide and the Roundfix skill reference (skill version 0.1.134) describe the changes.

## [0.114.0] - 2026-10-23

### The Linux Lane names the step that failed

- **A failed `go list` is named.** The Linux Lane selects packages with `go list` before it runs `go test`. A `go list` failure (for example a broken `go.mod` in the candidate) never reached `go test`, yet the lane reported it as `go test exited <n>`. The lane script now prints `roundfix-linux-lane: go list: exited <n>` and exits `4`, and the gate reason, the parked blocker, the lane log and `roundfix deliver lane` say `go list exited <n>`. An exit code below 128 is a change failure (Park Class `finding`); 128 or more means the process ended by a signal and parks as a container failure (Park Class `environment`), with the signal named. `go test` failures keep their bytes.
- The `deliver` guide and the Roundfix skill reference (skill version 0.1.133) describe the causes.

## [0.113.0] - 2026-10-23

### A test selector beside its own containing path is refused at authoring, and a QA refusal names its commit

- **`SC-VERIFY-SUBSUMED-SELECTOR`.** pytest 9 and later collapse collection arguments that overlap: when one invocation passes a node id such as `tests/test_a.py::test_new` and also its file, a directory above it or `.`, pytest runs the containing path whole and drops the node id without an error. Before the test exists such a Verification command passed on the tests the file already held, and `spec check --run-verification` refused it as vacuous without naming why. The Spec Consistency Check now reports an error for a pending non-QA Task at the Tasks stage when a pytest invocation (`pytest`, `py.test` or `python -m pytest`, behind `uv run`, `poetry run`, `pdm run`, `pipenv run` or `hatch run`, and inside `$(...)`) names a node id that another collection argument of the same invocation contains. It reads only the written command and runs nothing. The `write-tasks` skill (0.0.19) states the rule: a Verification command runs a new test by its selector alone, and the containing path in a separate command.
- **A QA precondition refusal records `build`.** The report the QA gate writes when its precondition refuses, and the blocking mechanical report, now record `build: "<audited-commit>"` like a full report, so a reader can tell the current refusal from one an earlier Run left on the branch. Reports already written keep their bytes. The `qa-gate` skill (0.0.19) shows the field in its refusal template.
- The `spec` guide, the Roundfix skill reference (skill version 0.1.132) and the glossary (**Subsumed Test Selector**, **Precondition Refusal**, **QA Report**) describe the changes.

## [0.112.0] - 2026-10-23

### The Light Tier yields to the category profile when it cannot serve the requested access

- **Full access skips the Light Tier.** When `defaults.agent_full_access` or `--agent-full-access` requests full access and no light runtime offers a full-access mode (OpenCode offers none), the light tier is skipped before any other check with the new reason code `access_mode_unavailable`, and the Task runs on its category profile with the same access request. Before this release every light-eligible Task (complexity low, not QA, no Governed Path) failed in about 15 seconds with `requested access policy "full-access" failed predicate "runtime_has_access_mode" for runtime "opencode"`, its dependents were skipped and the Run ended Unresolved. The other skip reasons (`key_missing`, `spend_unreadable`, `ceiling_reached`) keep their bytes.
- **A light session refused before Agent work yields.** Any other refusal of a light session before Agent work, such as a failed setup or a prompt that fails before any Agent output, no longer fails the Task: Roundfix prints `roundfix: warning: light tier yielded for Task <id> before Agent work: <cause>; it runs on its <category> profile`, publishes the Task event phase `light_tier_yielded`, and opens the category's Preferred Selection without trying the remaining light models.
- **`roundfix doctor` warns about the combination.** A new `light-tier:` line, printed after `recommendations:` only when `openrouter.light_models` is not empty and `defaults.agent_full_access` is `true`, reports `DR-LIGHT-ACCESS-MODE` (`warn`) when no light runtime offers a full-access mode. It opens no Agent Session, reads no key and never changes the exit code.
- The configuration and doctor guides, the Roundfix skill references (skill version 0.1.131) and the glossary (**Light Tier**) describe the change.

## [0.111.0] - 2026-10-23

### Reconcile releases a stale Run owner record without a signal

- **A proven identity mismatch frees the record.** `roundfix reconcile` now proves the recorded owner of each terminal Run. When the live process at the owner PID presents a start identity that differs from the one the Run recorded, the operating system gave that PID to another process and the recorded owner has ended: the Run's owner PID and identity are a Stale Run Owner Record. Before this release such Runs stayed in `preserved` forever with `owner process identity cannot be proven`.
- **Report and apply.** The report lists the record once in `processCandidates` with `kind` `runOwnerRecord`, the owner PID, an empty `processIds` list and the proof; the text report prints `Run owner record candidate: Run <run-id> owner PID <pid>`. `--apply` clears the Run's recorded owner PID and identity, journals what it cleared, and sends no signal; it never inspects the processes of the PID's new holder. `debrisSummary.runOwnerRecordsReleased` (`run-owner-records-released` in the text summary) counts the releases.
- **Unproven stays preserved.** An owner identity that cannot be read or compared, and a Run recorded without one, stay in `preservedCandidates` with the refusal reason, and the Stop Command still never signals such a PID.
- The `reconcile` guide, the Roundfix skill reference (skill version 0.1.130) and the glossary (**Stale Run Owner Record**) describe the release.

## [0.110.0] - 2026-10-22

### A new Delivery Queue resumes an item whose Spec is already archived on its branch

- **Archived Item Resume.** When `roundfix deliver start` continues an item branch whose head already archives the Spec, the owner resumes the item at review instead of revalidating a Spec folder that no longer exists. The head must hold the Spec's Archive Record (or a legacy archive folder) and not the Spec folder, and the commit that removed the Spec's `_prd.md` must be an exact archive of the Spec, proven as the queue proves its own archive commit. The owner records that head as the candidate and moves to `reviewing`: no Delivery Revalidation, no Implement Run, no new archive commit. The pre-PR review runs per policy, and an open Pull Request of the item branch is found rather than opened again. Before this release such an item parked `delivery-error` at revalidation.
- **An unproven archive parks with its cause.** When the head lacks the Spec folder and no exact archive is proven, the item parks as `archived-item-unproven: <cause>` before any Run. The cause names the head that holds neither the folder nor an archive, the missing removing commit, or the inexact archive commit. The Park Class is `finding`, and the next action is to make the item branch hold the Spec folder or one exact archive commit, then run `roundfix deliver retry <slug>`; the retry returns the item to `queued` and counts a retry.

### Recorded paths are read before carry-forward provenance

- **A carried Task keeps its Recorded paths.** The reader of a Task file's Daemon-owned `## Recorded paths` section accepted it only as the file's last level-2 section, but carry-forward appends `## Carry-forward provenance` after it, so every carried Task lost its recorded paths. The reader now accepts the section when only Daemon-written settlement sections (`## Result`, `## Carry-forward provenance`, another recorded section) follow it, never after an authored section or inside a fence.
- **Effects.** A `corrective-spec-required` retry now accepts a changed path listed in a carried Task's Recorded paths at the recorded revision, as the `deliver` guide states; a path in no Task is still refused with the same text. `roundfix reconcile` classifies such a Run Worktree `superseded` instead of `dirty`. Settlement rewrites the recorded section in place, keeping the provenance bytes, instead of appending a second one.
- The `deliver` guide, the Roundfix skill reference (skill version 0.1.129) and the glossary (**Archived Item Resume**) describe the resume.

## [0.109.0] - 2026-10-22

### The Delivery Queue's check wait is a User Config duration, 60 minutes by default

- **`delivery.check_timeout` sets the Check Wait.** Each Check Wait of the Delivery Queue (an item in `checking` waiting for its current-head checks and a mergeable state, and publication waiting for an existing Pull Request to report the candidate head) lasts User Config `delivery.check_timeout`, a Go duration. It starts its own deadline and restarts once when the queue re-runs a failed check. A Queue Owner or `roundfix deliver retry` reads it when it starts.
- **The default rises from 30 to 60 minutes.** This is a declared behavior change for every repository that sets nothing; 60 minutes is the job timeout of Roundfix's own CI Verification gate.
- **Bounded and User Config only.** A value of `0`, a negative value or one above `24h` fails configuration validation with `delivery.check_timeout must be greater than 0 and at most 24h`. A value in Project Config, in the checkout or on the fetched default branch, is ignored with the warning `config: delivery.check_timeout in Project Config is ignored; set delivery.check_timeout in User Config`.
- **The park names what it waited.** At the deadline of the `checking` wait the item parks as `checks-timeout: current-head checks not settled within delivery.check_timeout <duration>`, the duration in Go's form such as `1h0m0s`. To give a slow CI more time, raise the value in User Config and run `roundfix deliver retry <slug>`.
- The configuration guide, the `deliver` guide, the Roundfix skill reference (skill version 0.1.127) and the glossary (**Check Wait**) describe the key.

## [0.108.0] - 2026-10-22

### The Wave collision finding names the edge that resolves it

- **`SC-WAVE-COLLISION` says which `needs` edge to add.** The Spec Consistency finding for two Tasks the Task Graph lets run in one Wave while they touch a common repository file now ends its summary with ``add a `needs` edge from Task <later> to Task <earlier>``, and its fix line names the same two Tasks. The Daemon's pre-dispatch refusal already named the edge; both messages are now built from the same collision data, and the Daemon's text keeps its bytes.
- **The rule is unchanged.** Which pairs collide does not change. The QA gate's precondition, the settlement checks, the pre-dispatch refusal and `roundfix spec check --strict` read the same working-tree Task Graph and settlement history, so a corrective Task given the named edge passes all of them. The `spec` guide and the Roundfix skill reference describe the finding and its sources (Verification operand, declared path, prior Run settlement commit).

## [0.107.0] - 2026-10-22

### The queue's archive subject and pull request title fit 100 characters

- **The archive commit subject keeps the slug while it fits.** The Delivery Queue's archive commit was always `docs: archive <slug>`, so a slug longer than 86 characters passed 100 characters and a commitlint `commit-msg` hook refused it. The subject is now `docs: archive <slug>` while that is at most 100 characters, and otherwise `docs: archive the <spec number> Spec`, or `docs: archive the Spec` for a slug without a Spec Number (ADR-0309).
- **The pull request title keeps the slug while it fits with the squash suffix.** The title is `feat: deliver <slug>` while that is at most 91 characters, leaving room for the ` (#<number>)` a squash merge appends for any pull request number below 100000. Otherwise it is `feat: deliver <spec number>: <Spec title>` (or `feat: deliver <Spec title>` without a Spec Number), where the Spec title comes from the Archive Record and is cut at a word, with trailing punctuation removed, to fit. The squash subject on the default branch therefore stays within 100 characters.
- **Lengths count UTF-16 code units, as commitlint does.** A non-ASCII slug that fits in units keeps the slug form.
- **Unchanged.** Short slugs keep both messages byte for byte. The pull request body still names the full slug, the pull request record subject is unchanged, the queue still adopts an existing archive commit by its change whatever its subject, and every reader of squash subjects (Spec Number, `feat` type, release planning) keeps working.
- **Glossary.** **Spec Number** names the archive subject and the title among its uses.

## [0.106.0] - 2026-10-21

### The archive rewrites the satisfied-by links it records as unproven

- **`unproven` entries get the same link rebase as the outcome.** `roundfix archive` copies each unproven acceptance criterion (a `satisfied-by` declaration) into the Archive Record's `unproven` list, but it rebased only the outcome's relative links, so an entry that linked a file inside the removed Spec folder kept a link that pointed nowhere. Each entry is now read as text of the Spec's `_prd.md`: its relative destinations inside the removed folder name their promoted copy or become a Git Locator (`` `<path>@<commit>` ``), exactly like the outcome's. An entry without a link keeps its bytes (ADR-0308).
- **The Record Link Repair points a promoted target at its copy.** `roundfix history sanitize` and `roundfix baseline update` repair the links of existing Archive Records. A link to a file that the record lists under `promoted` and whose `docs/references/<file>` copy the tree holds is now rewritten to a relative link to that copy, and the plan names the copy as its rewrite; every other link into the removed folder still becomes a Git Locator. The strict history check names the same copy.
- **Unchanged.** Records with no such links keep their bytes, and the history-full tag requirement for Git Locators stays.
- **Glossary.** **Legacy Link Rebase** and **Record Link Repair** describe the `unproven` entries and the promoted copy.

## [0.105.0] - 2026-10-21

### The Roundfix skill references agree with the CLI

- **The review reference describes today's archive conventions.** `references/review.md` still described conventions C3 and C5 as moving the Spec folder and stamping override fields in the archived `_prd.md`, so a valid archive could draw a false review finding. C3 and C5 now carry the reviewer prompt's text verbatim: the archive commit adds an Archive Record and removes the Spec folder (legacy archives still move it), and the QA Archive Override fields live in the record. C3 and C5 apply only under the archive root, and C5 applies to an Archive Record only when its disposition is `qa-override` with a complete approval and reason. `docs/user-guide/commands/review.md` says the same.
- **The events reference lists the `usage` category.** `references/events.md` listed five allowed `--filter` categories while telling Supervisors to use `--filter usage`. It now lists all six (`task-status`, `batch`, `verification`, `outcome`, `agent-selection`, `usage`) with the fields of `agent-selection` and `usage` records, and says replay includes every category by default.
- **The deliver reference reads the Archive Record.** `references/deliver.md` and the deliver guide now say a dependency's archive is proved through its Archive Record, or a legacy archive's `_prd.md`.
- **Drift guards.** New documentation contract tests derive the convention text, the event categories and the archive evidence from the CLI source and fail when a reference or guide disagrees.
- **Glossary.** **Run Event Stream** names its six stable categories and the default replay.

## [0.104.0] - 2026-10-21

### Archive and cancel refuse a link that leaves the repository

- **A path is inside the repository only when its resolved target is.** `roundfix archive` and `roundfix cancel` compared paths lexically before resolving them, so a symbolic link inside the repository whose target lay outside was accepted: a committed `docs/history` link to another directory made both commands write the Archive Record outside the repository and exit 0 while the Spec folder was removed, a `docs/references` link took the archive's promoted copy outside, and a `docs/backlog` link took the cancel's returned Backlog Entry outside. Both commands now resolve each path and each destination before writing anything, and accept it only when its resolved target lies inside the repository root resolved the same way (ADR-0306).
- **Kept working.** A symbolic link whose target stays inside the repository, a checkout reached through a symbolic link (such as macOS `/var` for `/private/var` or a linked `worktree.location`) and an external Spec Root keep working, and an accepted path keeps the bytes of every record, relink and message.

### Breaking

- **`roundfix archive` and `roundfix cancel` refuse a path whose resolved target leaves the repository.** The refusal exits `2`, writes nothing and names the path with the text each step already printed for a path outside the repository (`path "<path>" is outside the repository "<root>"`, or `cancellation path "<path>" is outside the repository`). Move the link's target inside the repository or remove the link, then retry.

## [0.103.0] - 2026-10-21

### Runs causes reads the diagnostic where the Run wrote it

- **Diagnostics of Runs that recorded no Artifact Root are read again.** `roundfix runs causes` read a failed attempt's diagnostic under the recorded Artifact Directory literally, so a Run that recorded none (every Implement Run whose configuration leaves `defaults.artifact_dir` empty) produced no evidence and an empty tail. It now reads under the Artifact Root the Run wrote to, through the same resolver as `roundfix storage report`, `roundfix gc sanitize` and Run Retention: a blank value uses the repository's default root (or, for older Runs, the checkout's default root when that one holds the Run's directory), a relative value resolves under the Run's Git root, an absolute value is used as recorded (ADR-0301).
- **The guards are unchanged.** A diagnostic outside the Run's own `runs/<run-id>` directory, reached through a symbolic link, or not a regular file still gives the attempt no evidence. The embedded signature table and the five classes are unchanged.
- **Glossary.** **Artifact Root** now lists the run cause report among its readers.

## [0.102.0] - 2026-10-21

### The queue shows a skipped Linux Lane and waits for a Run slot

- **A skipped Linux Lane is visible.** When `delivery.linux_lane` is on and the queue gate skips the lane for an environment reason (Docker unreachable, the lane image missing, an unreadable fetched configuration), the skip still passes the gate but becomes a Lane Environment Skip: the item records `linux-lane-skipped: <reason>`, `roundfix deliver status` prints it on the item's `Warning:` line, and the Pull Request body says `Linux Lane: not run.` with the reason. Expected skips (`no go.mod at the repository root`, `no changed Go package`) keep only the notice (ADR-0303).
- **`roundfix doctor` checks the lane.** With `delivery.linux_lane: true`, a new `linux-lane:` line checks `docker info` and `docker image inspect <image>` (each bounded at ten seconds) and reports the image or daemon that is missing.
- **The queue waits for a Run slot.** When an item's `roundfix implement` is refused only because Active Implement Runs hold every `runs.max_active` slot, the item waits in stage `running` instead of parking. `roundfix deliver status` shows `run-slot-wait: until <deadline>; <n> Run(s) hold <max> slot(s): …` with each holder, and the Queue Owner polls the Run Database every 30 seconds without starting, reclaiming or signalling anything. The store's admission check still decides who gets the slot (ADR-0304).
- **New User Config `runs.slot_wait`.** Bounds the wait from the first refusal; default `2h`, `0` parks immediately as before. Project Config cannot set it. The queue deadline still wins when earlier; at the wait's own deadline the item parks `delivery-error` with the reason it would have reported without waiting.
- **Glossary.** Adds **Lane Environment Skip** and **Run Slot Wait**.

## [0.101.0] - 2026-10-20

### The Pull Request Record Commit fits commitlint

- **The record subject names the Spec by number.** The Delivery Queue's Pull Request Record Commit is now `docs: record pull request #<number> in the <spec number> Archive Record`, where the Spec number is the run of digits that starts the slug (such as `0088`); a slug without a leading number gives `docs: record pull request #<number> in the Archive Record`. The subject stays within 100 characters for every slug, so a long slug no longer trips a commitlint `header-max-length` hook (ADR-0302).
- **Existing record commits still count.** The queue accepts a record commit already on the item branch by its change, whatever its subject, so items recorded under the old slug subject or committed by hand are not recorded twice.
- **A refused queue commit names its hook.** When a commit hook refuses the archive commit, the Pull Request Record Commit or the derived merge commit, the item parks `delivery-error` with a reason that names the hook, the refused subject, the hook's exit status and output, and the recovery: commit the staged change in the item worktree with a subject the hook accepts, then `roundfix deliver retry <slug>`. A refused derived merge is aborted and recovered by hand like a conflict park. The queue never bypasses the hook; a hook that does not name itself is named from the installed `pre-commit` and `commit-msg` hooks.
- **Glossary.** **Hook Refusal** now covers the queue's own commits as well as Task commits.

## [0.100.0] - 2026-10-20

### GC sanitize reaches the default Artifact Roots

- **Sanitation classifies the root each Run wrote to.** `roundfix gc sanitize` no longer lists one empty Artifact Root classified `unsafe` when Implement Runs recorded no Artifact Directory. Each Run's recorded value resolves to the root it wrote to: a blank value to the repository key's default root `~/.roundfix/artifacts/<repository id>` (or the recorded checkout's default when only that one holds the Run), a relative value under the Run's Git root, an absolute value as recorded. The existing proofs then run on the resolved root, in the same order, and only `runs/<run-id>` directories of `active` or `orphaned` roots are candidates (ADR-0301).
- **One resolver for three commands.** `roundfix storage report`, `roundfix gc sanitize` and Run Retention in `roundfix gc` call the same resolver in the Run Database package, so they agree on where a Run's artifacts live. The resolver reads only; it never creates, writes or removes anything.
- **The dry run says where each root came from.** Each resolved root lists the distinct recorded values that resolved to it with their Run counts, its classification and evidence, and its own reclaimable directory and byte counts. With `--apply` the labels become `Directories removed here` and `Artifact bytes reclaimed here`.
- **Absence is proven again before removal.** A directory reclaimable only because its Run is absent from the Run Database is checked again immediately before `--apply` removes it; a Run that appeared meanwhile keeps its directory and the report names it. A read error stops the command before that removal.

## [0.99.0] - 2026-10-20

### The archive rewrites relative citations from any worktree

- **One root spelling.** `roundfix archive` and `roundfix cancel` read every path relative to the checkout they run in, so they write the same record and relink the same files from the main checkout, a linked worktree such as a Delivery Queue item worktree, a subdirectory of either, or a path that crosses a symbolic link. `archive --qa-override` from an item worktree no longer fails with `rebase citation …: Rel: can't make … relative to …` when the PRD links outside its folder.
- **Relinks that no longer go missing.** An archive run through a symbolic-link spelling now relinks the Live Documents that cite the Spec instead of finishing with exit `0` and leaving them broken; `cancel` through such a spelling no longer fails to list its citation targets.
- **Refusal names the path.** A path that still lies outside the repository after both spellings are compared is refused with the path named, where it used to be rewritten as `../…` or passed on as an absolute path. A path lexically inside the repository keeps the bytes it has today (ADR-0268, ADR-0272).

## [0.98.0] - 2026-10-20

### Reports that count what they say

- **The Linux Lane counts packages, not patterns.** The lane script reports `roundfix-linux-lane: packages: <n>` with the number of packages `go list` selected in the container, and the pass line uses it: `Linux Lane passed <n> package(s) on <image>`. `roundfix deliver lane --all` no longer prints `1 package(s)` for `./...`. Without a count line, exit `0` stays a pass and says `the lane script reported no package count`. The queue gate and `roundfix deliver lane` share the same line.
- **The storage report measures each Run where it wrote.** `roundfix storage report` measures a Run that recorded no Artifact Root under its repository's default root, `~/.roundfix/artifacts/<repository id>`, a relative root under the Run's Git root, and an absolute root as recorded. Older Runs use the checkout's default root when it holds the Run's directory. The report stays read-only and creates no directory; a missing root is still listed as `missing`.
- **An Archive Record summary carries what its colon introduces.** A summary paragraph that ends with a colon carries the list or paragraph that follows it, on the same line. Existing records are unchanged.

## [0.97.0] - 2026-10-20

### The history conversion rewrites every live citation

- **Every listed citation, in every Citation Source.** After removals, `roundfix history sanitize` and `roundfix baseline update` rewrite every History Citation they list, in each tracked text file outside the skill trees and testdata directories. A Markdown link becomes its label followed by a Git Locator; a prose or backtick path becomes the locator; outside Markdown the locator is written without backticks. A prose path starting with `./` or `../` is resolved against the citing file. The plan lists each one as `cites <path>:<line> names <target>; rewrites to <replacement>`, and a second plan is empty (ADR-0299).
- **Removed links and pending targets.** A broken link is resolved by its file name when exactly one removed history file has that name. A link to a file that a pending Task of an active Spec declares in `creates:` is left alone.
- **Date-named ADRs.** A retired ADR whose file name is not a number followed by a slug is named by its file name, and the supersession line carries the day it was superseded: `Supersedes ADR-<number> (<date>); Git keeps its text at <locator>.`
- **The check reports what the conversion missed.** `SC-HISTORY-RETAINED` also reports a citation outside `docs/history` that names a removed history file without a Git Locator, with file, line and replacement locator. It reads only local files and Git.

### Changed

- The guides document that `baseline update --no-history` still writes the retirement rule while Pending History remains, so `SC-HISTORY-RETAINED` reports retained history on each active Spec until the conversion runs.

## [0.96.0] - 2026-10-20

### A transient profile-proof timeout does not park the Delivery Queue

- **Third attempt with backoff.** When the disposable Agent Session setup of a profile proof times out, the proof is retried after 5 seconds and again after 10 seconds. Only a third timeout is classified `temporary`, so one slow session no longer parks a Delivery Queue item. Every configured tuple, preferred and fallback, is still proven (ADR-0298).
- **Configurable Proof Setup Deadline.** `defaults.profile_proof_setup_timeout` bounds each attempt's setup. It defaults to `30s` and accepts a Go duration greater than zero and at most 10m in User Config or Project Config, with Project Config winning. `profiles validate`, operational Preflight, pre-PR review, Doctor, Setup and `profiles configure` all pass it. The cleanup deadline, the Fallback Chain probe after Run creation and Run sessions keep their existing deadlines.
- **Silent cleanup of a Session that never opened.** When a timed-out setup leaves no named Session, the disposable Session cleanup no longer logs a misleading warning.

## [0.95.0] - 2026-10-20

### The Linux Lane reads the repository history

- **History read-only in the container.** The Linux Lane mounts the repository's object store read-only at `/repo-objects` and registers it as an alternate in the container repository, so a test that reads a historical commit behaves as in a CI checkout with full history. The candidate is still recorded as one fresh commit; the working tree and refs are never mounted (ADR-0297, amending ADR-0288 and ADR-0294).
- **Container failure when the history is unreadable.** If `/repo-objects` cannot be read inside the container, the lane ends as a Lane Container Failure: `cannot read the repository history at /repo-objects`.
- **Skip with a reason when the store cannot be mounted.** An object store that borrows objects from another repository (`objects/info/alternates`), or a path that cannot be written in a Docker volume, skips the lane with the reason named; `git repack -a` and removing `objects/info/alternates` makes such a store self-contained.
- **Both entry points.** The queue gate and `roundfix deliver lane`, in changed-package and `--all` modes, share the same mount.

### Changed

- This repository runs the Linux Lane again (`delivery.linux_lane: true`) after `roundfix deliver lane --all` passed on main.

## [0.94.0] - 2026-10-19

### A Git Locator is reachable in CI, and the storage report counts every page

- **Default Branch Head.** Reachability reads the fetched `origin/<default>` commit, and the local default branch only when no remote-tracking branch exists. When `origin/HEAD` is unset (a GitHub Actions checkout) and the current branch does not name the default, exactly one of `origin/main` and `origin/master` names it. A freshly archived record's Git Locator no longer fails `SC-HISTORY-RETAINED` in CI until the next tag, and a stale local `main` no longer makes a valid locator invalid (ADR-0295).
- **Same head everywhere.** The Delivery Base, the archive warning, the archive locator and the pre-PR review base (`roundfix review` without `--base`) use the Default Branch Head.
- **Storage Snapshot.** `roundfix storage report` measures one consistent snapshot of the Run Database, reading committed write-ahead log frames, and groups every page: table, free, pointer-map and lock-byte pages. Grouped bytes equal snapshot bytes exactly (tolerance 0). The report no longer fails while the WAL is live; `File bytes`, `WAL bytes` and `Shared-memory bytes` are reported separately, and nothing is written (ADR-0296).
- **Compaction preview under a live writer.** When a live writer advances the database during `gc compact`'s preview, the preview falls back to the Storage Snapshot; `gc compact --apply` keeps its guarded behavior.

## [0.93.0] - 2026-10-19

### The Linux Lane runs like CI

- **Runs under an init.** The Linux Lane container starts with `--init`, so a test that waits on a reaped child no longer times out in the container (ADR-0294, amending ADR-0288).
- **Configurable image.** `delivery.linux_lane_image` names the container image; empty keeps `golang:<go.mod go version>`. The queue reads it from the fetched default branch together with `delivery.linux_lane`, so an item branch cannot choose its image. An invalid reference is refused when the configuration loads.
- **Tests skip naming the missing tool.** A test that needs an External Test Tool (for example `rustfmt`, `cargo`, `node` or `docker`) skips naming it when the tool is absent from PATH; the Base Test Tools are listed in the glossary.
- **Container failure told apart from change failure.** A Lane Container Failure (setup, invocation, signal or the 20-minute cap) parks the item `linux-lane-container` in the `environment` Park Class with the cause in the blocker. A Lane Change Failure (the candidate's `go test` failed) parks `gate-failed` in the `finding` Park Class. The lane log ends with exactly one outcome line.
- **`roundfix deliver lane [--all] [<revision>]`.** Runs the Linux Lane on demand, outside the Delivery Queue and regardless of `delivery.linux_lane`, against a commit's changed Go packages or every package with `--all`. Exits `0` on a pass, `1` on a Lane Change Failure and `3` on a skip or Lane Container Failure. Run it with `--all` and get a pass before turning the lane on.

### Fixed

- A process-control test no longer races a 100 ms stop window against its grace period on a loaded runner.

## [0.92.0] - 2026-10-19

### The Codex full-access mode is the one the adapter offers

- **Full-Access Mode from the session.** A full-access request now selects the mode the Agent Session advertises in its `mode` config option, taking the runtime's first advertised candidate: Codex tries `agent-full-access`, then `full-access`; Claude uses `bypassPermissions`. codex-acp 2.x refused the fixed `full-access` name, so `agent_full_access: true` never reached the agent-browser inside the sandbox (ADR-0293, amending ADR-0011).
- **Sandbox preset only when advertised.** The `sandbox_mode` preset `danger-full-access` is sent only when the session advertises that option; codex-acp 2.x's `agent-full-access` already carries it.
- **Degraded, never silent.** When no advertised mode grants full access, no `set-mode` is sent, the policy reads `full-access (degraded: no advertised mode grants full access; advertised modes: …)`, a `full_access_mode_not_advertised` status and a warning are published, and the Run continues.
- **Browser driver inside a sandbox.** The `qa-gate` skill drives the browser through the chrome-devtools MCP server when a daemon-backed browser tool cannot start inside the Run sandbox, and records which driver ran each row.

## [0.91.0] - 2026-10-18

### QA evidence keeps its images, and a secret is refused where it is born

- **Readable QA evidence.** Text, PNG and JPEG under a Spec's `qa/evidence/` are readable evidence; SVG counts as text. The mechanical audit no longer refuses the screenshots the `qa-gate` skill asks for. The QA Report commit refuses any other binary where it is written (`QA evidence carries a non-image binary: <path>`), instead of a later gate refusing it (ADR-0291).
- **Secret Scan at every Task.** Each Task's settlement commit is scanned for the lines it adds, so a secret-shaped fixture is refused with `Task commit carries a secret: …` when it is written, not at the final push. The `implement` guide, the Roundfix reference and the `implement-task` skill document fixture values that do not match the rule (ADR-0292).
- **Secret Rewrite.** A `secret-found` retry of an archived item accepts a rewritten head that changes only the reported lines, in place. The `secret-found` next action names that path.
- **Linux Lane off here.** This repository turned the Linux Lane off until its container carries the CI tools and an init. The fix is recorded in the backlog.

## [0.90.0] - 2026-10-18

### Linux tests run before publication, and delivered work gives back its storage

- **Linux Lane.** With `delivery.linux_lane: true` in the Project Config, the Delivery Queue gate runs `go test` for the changed Go packages in a `golang:<go.mod version>` container after the repository Verification passes and before the push. The container runs with:
  - `--pull never`, `--network none` and user 65534;
  - a read-only module cache;
  - the tree streamed in with `git archive`.

  It skips with a named notice, written to the console and to `linux-lane.log`, when there is no Docker, no image or no changed package. It also skips when the fetched default branch cannot be read. A cancelled gate or an unreadable Project Config is an error. This repository opts in (ADR-0288).
- **Dirty Runs of a delivered Spec.** In `roundfix reconcile`, a dirty path at or beneath a declared or recorded directory of the archived Spec is now in scope, so the Run is released as `superseded`. A Run kept `dirty` names the commit-proof reason or the path outside the Spec's paths (ADR-0289).
- **Item Binary retention.** A merged item gives back its item-binary copies. The GC reclaims the copies of items that are merged or gone from the queue, and `--dry-run` lists them. `gc.md` gains a Retention policy, and Run Worktrees still leave only by proof (ADR-0290).
- **Correction Review in use.** This delivery was the first to pass through the Correction Review of v0.89.0.

## [0.89.0] - 2026-10-18

### A fixed round-2 finding gets one Correction Review

- **Correction Review.** When the pre-PR review's round 2 parks with findings and every one of them is disposed with `--fixed-by`, `roundfix deliver retry` reviews only the delta from the reviewed head to the fix, once. If the delta is clean, the item proceeds as after a clean round 2; if not, today's ceiling applies, with no further Correction Review. The retry of such a park also accepts fix commits outside the Tasks' declared paths, because the Correction Review sees them (ADR-0286, amending ADR-0197).
- **Verification paths.** `roundfix spec check` reports `SC-VERIFY-PATH-UNDECLARED` for a pending Task whose Verification names a repository path that:
  - the Task does not declare;
  - no Task it depends on creates;
  - the checked tree does not hold.

  Grep patterns, printed text, negated existence tests and Spec Root paths are not read as paths. The `write-tasks` skill gains a "Verification paths" rule (ADR-0287).
- **Setup Manifest.** A repository contract, `TestTheSetupManifestIsCurrent`, reports a stale `docs/agents/setup-context.json` at the Task that changes the Makefile, instead of at the next release.
- **Measured and not adopted.** An advisory Jev question asking whether some implementation Task delivers each QA requirement missed both real cases and flagged 14 of 72 gate-only requirements in a 74-call validation on `typesafe/jev-1.13-20260917`, so it was not shipped.

## [0.88.0] - 2026-10-18

### A Run never reaches the judge, and an amended plan keeps its settled Tasks

- **Run Marker.** Every Agent session and Verification command of a Run receives `ROUNDFIX_RUN_ID`. While it is set, the judge loads no key, writes no Judge Log and sends nothing, and reports the skip as `inside Run <run-id>`. This holds even when an Agent runtime re-reads the user's shell profile: Codex's shell snapshot re-exported the judge key into the QA gates of Specs 0273 and 0275. `TYPESAFE_API_KEY` joins the variables withheld from Runs (ADR-0283, amending ADR-0273).
- **Binding Text.** Carry-forward keeps a settled Task when a plan amendment leaves its Binding Text unchanged: its `_tasks.md` node and table row, and the PRD and TechSpec sections its References name. A Task whose referenced section changed is still refused, and `roundfix reconcile` reports the amended inputs (ADR-0284).
- **ADR reference forms.** The history cleanup resolves `superseded_by` written as `ADR-NNNN`, `NNNN`, `NNNN-slug`, `NNNN-slug.md` or a path. A successor whose `supersedes` front matter names the retired ADR already names it.
- **Tests compile for Windows.** Unix-only tests moved into `unix`-tagged files, and a repository contract runs `GOOS=windows go vet` over every test (ADR-0285).
- **Bootstrap test.** `TestBootstrapSerializesAcrossSiblings` gives each sibling its own release FIFO and no longer races on a shared one.

## [0.87.0] - 2026-10-17

### The history cleanup reaches every adopter, and the review sees a large Spec

- **Superseded ADRs.** A superseded ADR whose accepted successor does not name it no longer refuses the whole `adr` unit. The plan removes it and appends a dated lineage line to the successor: `Supersedes ADR-<n> (<date>); Git keeps its text at <Git Locator>.` Only an ADR with no accepted successor is refused, by its own path, with the fix to make (ADR-0282).
- **Live links.** A new `live-links` unit in `roundfix history sanitize` and `roundfix baseline update` gives a Git Locator to every Live Document or user guide link to a missing file. These are the same links `SC-HISTORY-RETAINED` reports.
- **Review of a large Spec.** The pre-PR review diff omits deletions of retired history (`retired-history`) and the files a declared regeneration writes (`generated`), as listed in the base commit's Project Config. A candidate still above the bound is reviewed in up to four Review Segments of consecutive commits in one round, and their findings are merged into one record. Convention C2 asks for settlement sections only where the Daemon writes them (conventions v3).
- **Owned skill versions.** `roundfix spec check` reports `SC-SKILL-VERSION-UNTASKED` for a pending Task that edits an owned skill without declaring its mirror, both `SKILL.md` files, the version record and the `-record-skill-versions` step.
- **Offline archive plan.** `roundfix archive <slug> --plan --offline` skips the archive-value judge, and the `qa-gate` skill uses it, so an offline QA gate never contacts a provider.
- **Item binary copy.** The Delivery Queue copies each built item binary to a fresh file under the item's artifact directory and runs that copy. A `delivery.item_binary` build that writes in place therefore never rewrites a running binary. The copy is written under the fork lock, so its first start cannot fail with `text file busy`.
- **Adopters.** vortex, fluxus and oraculum can now apply `roundfix baseline update` with a green check.

## [0.86.0] - 2026-10-17

### The F6 sender is named, and a rebuilt item binary is replaced

- **F6 diagnosed.** The `SIGKILL (9)` that killed item binary probes in the test suite comes from macOS's code-signing check. The kill happens when a signed executable is rewritten in place while a copy of it still runs. The diagnosis is recorded with its `CODESIGNING` crash report, and a sabotage that holds the old binary reproduces the kill on demand.
- **Tests replace what they rebuild.** The Delivery Queue item binary fixtures write each rebuild to a sibling file and rename it over the old one, never `cp` onto a running binary (ADR-0281). The item binary tests report how a probe ended: its exit code, or the signal that killed it. Ten consecutive full suites passed with no Signal Exit.
- **Production builds** that write the item binary in place are covered by the next release.

## [0.85.0] - 2026-10-17

### Authoring guards hold the plan, the glossary and the PRD to their rules

- **Guide Task without its record.** `roundfix spec check` reports `SC-SURFACE-RECORD-UNTASKED` in two cases. The first is a pending non-QA Task that changes a page under `docs/user-guide/` without declaring `docs/references/behavior-surfaces.json` and naming its `-record-skill-coverage` step. The second is a Spec whose authorization Limits name that record. Another Task cannot cover the guide Task, because it settles first (ADR-0280).
- **Clarification Record.** A PRD's `## Decisions` section says who settled its questions: one dated line per answer a person gave, or the autonomous-route line naming the source of the decisions. `SC-DECISIONS-UNRECORDED` reports a PRD without it. PRDs committed before the `write-prd` skill's new clarification-record reference are skipped. The `write-prd` and `write-techspec` skills describe the record.
- **QA secret refusal.** The `roundfix` skill and the `implement` guide state the refusal exactly as the Daemon prints it. A contract test derives the text from the Daemon and the secret scanner, so the two cannot drift again.
- **Glossary contract.** A Repository Contract Test holds `CONTEXT.md` to the rules it applies to Specs:
  - every bold phrase is a defined term;
  - every link names an accepted ADR;
  - closed lists equal their constants;
  - `_Avoid_` lines are plain lists;
  - each rule is stated once.

  The glossary gaps it found are fixed.
- **Skills, guides and glossary.** Updated the `roundfix`, `write-tasks`, `write-prd` and `write-techspec` skills and the `spec` and `implement` guides. The glossary adds Clarification Record.

## [0.84.0] - 2026-10-17

### The history holds only Archive Records

- **A retirement deletes.** A Finding, Rollup or Backlog Entry with a terminal status, a finished handoff or Review Artifact, and a rejected, deprecated or superseded ADR leave the tree in the change that records the status. No Reduced History Entry is written, and Git keeps every text (ADR-0278).
- **Git Locator.** A citation of a deleted file becomes `` `<path>@<commit>` ``, naming a commit the default branch or a tag reaches. When no reachable commit holds the file, it names the path with the record's pull request. This applies to the Archive Command's outcome, its promoted copies, the Legacy Link Rebase, `roundfix history sanitize` and the history section of `roundfix baseline update`. An Archive Record no longer links to itself.
- **History cleanup.** `history sanitize` and `baseline update` remove the retired families, the legacy `_archived/` trees and the `superseded` Archive Records that nothing cites and that hold no regeneration grant. They rewrite every citation the removal breaks and give each broken Archive Record link a Git Locator in a new `record-links` unit. The plan names every file it will remove: a `paths` list in JSON, and one `  - <path>` line per file in text. A removed path must be held by `history-full` or by a commit the default branch reaches. A tracked symbolic link such as `CLAUDE.md -> AGENTS.md` is skipped, and its target is rewritten under its own path.
- **Spec Consistency Check.** `SC-HISTORY-RETAINED` reports any of the following, each with the Git Locator or deletion to make:
  - a file in a retired history family;
  - a terminal Finding in `docs/findings/`;
  - a relative link from an Archive Record, a Live Document or a user guide page to a missing file.

  It applies once the repository's Baseline carries the new retirement clause. Claim Receipts and Rollup members fall back to Git for a removed ADR or Finding.
- **Baseline.** `context-workflow` states the retirement rule once, absorbing two clauses. `secondbrain` captures a Finding's lesson in the Inbox only when no ADR, record or reference already states it. The rendered docs-layout region is at most 11,000 bytes.
- **This repository.** 139 retired history files and the ten superseded records 0120 to 0129 left `docs/history`, and their 46 citations now carry Git Locators.
- **Adopters.** Run `roundfix baseline update` after the `history-full` tag is on the remote. Review the listed removals, then apply with `--yes`.
- **Skills, guides and glossary.** Updated the `roundfix` and `archive-spec` skills, the `history`, `baseline`, `archive`, `spec` and `upgrade` guides, and the glossary, which adds Git Locator.

## [0.83.0] - 2026-10-16

### The queue reports a gone owner, and a dismissal survives a fix

- **Gone Queue Owner.** When an item can still advance, `roundfix deliver status` proves the recorded Queue Owner the way `deliver resume` and `deliver retry` do: an absent PID, or a live PID whose start-time identity differs from the recorded one, adds one `Owner:` line naming the PID, the state and `roundfix deliver resume`. Status stays read-only; an unreadable identity writes a diagnostic to stderr and adds no line (ADR-0279).
- **Owning checkout.** `deliver status`, `resume`, `retry` and `stop` run inside an item worktree that has no Delivery Queue of its own name the item and the checkout whose queue holds it, and say to run the command there, instead of only saying that no queue exists.
- **Dismissal after a fix.** `roundfix review dispose <id> --dismiss` also accepts a dismissal when HEAD descends from the reviewed head and the finding's anchored lines are byte-identical at both commits, so one finding can be fixed and another dismissed without resetting the branch. The disposition stays tied to the reviewed head and records the proving HEAD in a new optional `currentHead` field; a missing, changed, moved or deleted anchor, or a head that does not descend, is refused with its reason.
- **Skills and guides.** The `deliver` and `review` command guides and the `roundfix` skill's `deliver` and `review` references describe the owner line, the refusal and the dismissal.
- **Glossary.** Revises Queue Owner and the pre-PR review verdict reuse.

## [0.82.0] - 2026-10-14

### History sanitize records keep their summary, links and dates

- **Summary.** `roundfix history sanitize` and the history section of `roundfix baseline update` remove block quote markers from each line before joining a Legacy Archive Folder's summary paragraph, and a PRD whose title is followed directly by a section yields the first paragraph after its first second-level heading. Before, a quoted summary was joined with `>` mid-text and such a PRD gave no summary.
- **Fields.** A legacy override without approval or reason records `legacy: not recorded` there; `sources` falls back to the adopted source files under `references/` when the index lists none; `created` falls back to the TechSpec date and then to the oldest commit that added the PRD.
- **Legacy Link Rebase.** The relative destinations in the record's outcome and in each promoted copy, and the folder path text in them, are rewritten so that no link the generator writes points at the removed folder.
- **Unchanged records.** Archive Records already written stay byte-identical; only generation from Legacy Archive Folders changes.
- **Skills and guides.** The `history` guide and the `roundfix` skill's `archive` and `baseline` references describe the new readings.
- **Glossary.** Adds Legacy Link Rebase and revises Lenient Legacy Reading.

## [0.81.0] - 2026-10-14

### Acceptance rules that match the authorization and the queue

- **Network-Prohibited Row.** The shared QA policy treats a Results row whose status is exactly `blocked (environment: network prohibited by Spec authorization)` and whose provenance names the outside-evidence row like a Network-Denied Row: it never decides a qualifying partial and needs neither an Unreachable Acceptance declaration nor the QA Archive Override. Settlement, `roundfix archive` and `roundfix qa-report accept` share the rule, so the Delivery Queue no longer parks a partial whose only unmet outside-evidence rows were kept offline by the Spec's own authorization. Any other status or provenance still refuses (ADR-0276).
- **One wording in the QA skill.** `qa-gate` writes that status only when the Spec's own `_authorization.md` forbids network access, names the authorization text in the report, and still checks offline any source it can. `qa-gate`, `archive-spec` and `roundfix` list the new row in the QA settlement table, and the `roundfix` `archive` and `settle` references describe the shared policy.
- **Pinned Byte Invariant.** `roundfix spec check` reports `SC-QA-BYTES-PINNED`, a gap, for each requirement of a pending QA Task that asks for byte identity against a commit-shaped hexadecimal token. Such a requirement compares with the Delivery Base instead, so a Spec that waits in the queue while other Specs change the file no longer fails its QA; `write-tasks` says so (ADR-0276).
- **Guides and Baseline.** The two Baseline clauses and the user guide pages that list the exempt outside-evidence row gain the new row, and the spec check code list gains `SC-QA-BYTES-PINNED`.
- **Glossary.** Adds Network-Prohibited Row and Pinned Byte Invariant and revises Delivery Base (ADR-0276).

## [0.80.0] - 2026-10-14

### A killed child names its signal and a cancelled Run starts nothing

- **Signal Exit.** One shared description of a child process's end: `exited <n>` as before, or `was killed by signal <NAME> (<number>), core dumped` / `no core dump` when a signal ended it. Before, a killed child was reported as exit code `-1`, which hid which signal ended it.
- **Delivery Queue.** The item-binary fallback notice and the step failure name a Signal Exit; their exited forms keep their bytes.
- **Test helpers.** Every helper that runs a child Roundfix binary reports a Signal Exit on the last line of the standard error it returns, so the next intermittent `-1` names its signal.
- **Cancellation.** Verification Capacity reads cancellation after every grant, the immediate one included, so a cancelled Implement Run starts no Verification command and no pre-work probe.
- **Skills and guides.** The `roundfix` skill and the `deliver` guide describe a Signal Exit.
- **Backlog.** A new open Backlog Entry carries the trace of the unknown sender of the signal that killed an item binary in a recent delivery.
- **Glossary.** Adds Signal Exit.

## [0.79.0] - 2026-10-14

### A turn that did not finish is not accepted

- **Provider System Error.** The ACPX Runner reads each turn's `threadStatus`. A turn whose last status before its `session/prompt` result is `systemError` fails with the bounded text the provider streamed after it, whatever the stop reason; a later `active` or `idle` status clears it. Before, a reply such as "Selected model is at capacity" ending `end_turn` was accepted as a finished turn, and a QA gate ended Unresolved with its report still `pending` (ADR-0274).
- **Recovery through the Fallback Chain.** Before the Task's First Handoff, or in a QA Task while its report is pending, the next Fallback Selection takes a Provider System Error under the rule that already governs a Lost Rollout. The Run records a `provider_system_error` Run Event and the QA report's `## Agent runtime fallback` lines. A Provider System Error no fallback may take settles the Task `failed` as runtime infrastructure, and the Delivery Queue parks it `runtime-infrastructure` without counting a retry.
- **No background tasks in Run sessions.** Every acpx command for the `claude` runtime carries `CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1`, and the QA prompt requires every command to run in the foreground. The runner records each Agent Background Task a turn starts; a QA turn that ends with its report pending after starting one settles the QA Task `failed` as an Unfinished Turn that names each task.
- **Skills and guides.** The glossary, the configuration, usage and `deliver` guides, and the `roundfix` skill's `profiles` and `deliver` references describe the recovery, the refusal and the park.
- **Glossary.** Adds Provider System Error, Agent Background Task and Unfinished Turn (ADR-0274).

## [0.78.0] - 2026-10-14

### No secret and no Spec content leaves the machine

- **Secret Scan.** One reviewed table of Secret Patterns, each with a kind: private key blocks, GitHub, OpenRouter, Anthropic, OpenAI, AWS, Slack, Google and Stripe keys, and credential assignments such as `API_KEY=...`. A Secret Match reports the path, the line, the kind and, from history, the commit. It never carries the value or any part of it.
- **QA Report commit.** Before the QA Task settles, the Daemon scans exactly the files the QA Report commit would stage, after the QA formatter runs. A Secret Match settles the QA Task `failed` with `QA evidence carries a secret: <path>:<line>: <kind>` and creates no commit; the report and its evidence stay uncommitted in the Run Worktree. Before, `make -p` output with an inherited API key could be committed as evidence and then refused by GitHub push protection (ADR-0273, refining ADR-0015).
- **Every push.** The Delivery Queue's push and the Daemon's Final Push scan the lines each unpushed commit adds and refuse before `git push` runs. A failed history read also refuses, and its diagnostic never carries the read's output. The Delivery Queue parks the item as `secret-found`: remove the secret from every commit the blocker names, then run `roundfix deliver retry <slug>`.
- **Judge keys stay outside Runs.** No Agent Session and no Verification command receives the Judge Key Variables, so a QA command such as `roundfix archive --plan` inside a Run no longer sends the Spec's files to the judge provider. A Light Tier session receives its OpenRouter key under `ROUNDFIX_OPENROUTER_IMPLEMENT_API_KEY`, still falling back to the shared `ROUNDFIX_OPENROUTER_API_KEY` value. Run the judge outside Runs; it is advisory and fails open.
- **Skills.** The `qa-gate` skill tells the QA Agent never to persist environment dumps; the `roundfix` skill's `deliver`, `implement` and `runtime` references describe the scan, the `secret-found` park and the withheld keys.
- **Glossary.** Adds Secret Pattern, Secret Match, Secret Scan and Judge Key Variables (ADR-0273).

## [0.77.0] - 2026-10-14

### The review record survives a fix

- **Resolved checkout key.** The Pre-PR Review Record is now kept under the checkout's resolved path, and every comparison of review checkouts resolves symbolic links first. Before, a Run Worktree under a symbolic-linked `worktree.location` wrote its record under one name and `roundfix deliver retry` looked for it under another, so a fixed review was refused as unproven. A checkout without symbolic links keeps its record directory, and no record field changes.
- **Reviewed Head Record.** Every `reviewed`, `findings`, `findings-dismissed` or `ceiling-closed` verdict that is not a reuse also writes a copy at `heads/<head commit>.json`. A later round at another head never replaces it, so review round 2 no longer overwrites the findings the item parked on. A reused, blocked or omitted record writes none.
- **Correction proof for `corrective-spec-required`.** `roundfix deliver retry` now reads the parked candidate's Reviewed Head Record. Besides paths under the archived Spec the blocker names, the correction may change the paths the Spec's Tasks declared (`creates:`, `interface:` and recorded paths, read at the recorded revision). Review round 2 and the repository checks still follow. Any other path still requires a corrective Spec, and the refusal now names that path (ADR-0272, refining ADR-0233).
- **Skill.** The `roundfix` skill's `deliver` and `review` references describe the Reviewed Head Record and the wider correction proof.
- **Glossary.** Adds Reviewed Head Record and revises Pre-PR Review Record and the Delivery Retry rule (ADR-0272).

## [0.76.0] - 2026-10-13

### Baseline group usage errors name their own help

- **`baseline capabilities`, `baseline skills` and `baseline assets`.** Run bare or with a command they do not have, they still exit `2`, but the usage error names the group once and points at the group's own help, which lists its commands: `roundfix: baseline skills requires the restore or reconcile command` followed by `Run 'roundfix baseline skills --help' for usage.` Before, the message read `baseline baseline <group> failed: ...` and pointed at `roundfix baseline profile --help`, which does not list the group's commands.
- **Unknown `baseline` command.** `roundfix baseline nope` now prints `roundfix: unknown baseline command "nope"` and points at `roundfix baseline --help`.
- **Unchanged.** `baseline profile` errors, every help text and the Behavior Surface Record keep their bytes. A repository test asserts that every group usage error names its group once and points at a help that exits `0` and lists the group's commands.
- **Skill.** The `roundfix` skill describes the bare-group usage error.

## [0.75.0] - 2026-10-13

### Archive and cancel keep what Git ignores

- **Ignored Spec Files are refused.** `roundfix archive` and `roundfix cancel` now refuse with exit `2`, writing nothing, while Git ignores a file under the Spec folder. Before, both removed such files and counted them as kept in Git, though no commit held them. The refusal lists every ignored file by its sorted, repository-relative path, including files inside ignored directories. Remove each file or commit it with `git add -f`, then retry. Uncommitted changes keep their existing refusal and are reported first. With an external Spec Root, the command reads that root's repository and its ignore rules.
- **Folder Removal Recovery.** When the final removal of the Spec folder fails, the command keeps the Archive Record and every other write, prints nothing on standard output and exits `1`. Before, archive reported "No side effects" with exit `2`. Standard error names the record, the remaining folder and the cause, then prints the command that finishes the removal: `chmod -R u+w '<folder>' && rm -rf '<folder>'`, quoted for a POSIX shell. `--pull-request` is still recorded. Retrying the command refuses because the record already exists.
- **Glossary.** Adds Ignored Spec File and Folder Removal Recovery, and revises Cancel Command (ADR-0269).

## [0.74.0] - 2026-10-13

### A Run Worktree under a symlinked root is cleaned

- **Symbolic-linked `worktree.location`.** When the worktree location is a symbolic link, for example to another volume, a recorded Run Worktree is now resolved within its Worktree Root. The cleanup after a Delivery Queue merge and `roundfix reconcile` release and prune it as they would under a real directory, instead of keeping it with `recorded Run Worktree path is unsafe`.
- **Still refused.** A recorded path whose repository or worktree directory is itself a symbolic link stays `unknown` and is preserved, so cleanup never follows a link out of the worktree location.
- **Gone directories.** A recorded worktree and its Git registration are compared after resolving symbolic links, also when the directory no longer exists, so a retried item or Task Worktree under a symbolic-linked root is pruned or recreated instead of failing on a stale registration.
- **Upgrade step.** Run `roundfix reconcile` to inspect the Runs an earlier version kept as unsafe, then `roundfix reconcile --apply` to release the eligible ones and reclaim their space.
- **Glossary.** Adds Worktree Root (ADR-0268).

## [0.73.0] - 2026-10-13

### Authoring that proves what it claims

- **Four new `spec check` gaps.** Every active Spec, whatever its age, is now held to four proofs, and `--strict` turns each gap into an error:
  - `SC-ABSENCE-UNPROVEN`: the TechSpec has no `## Absence Evidence`, or an item lacks the search command or its result. Write `None.` with a reason when no component is new.
  - `SC-ADR-ALTERNATIVES-UNRELATED`: an ADR listed under Active ADR obligations has no `- ADR-NNNN: <relation>` line under `## ADR Alternatives`.
  - `SC-COVERAGE-UNREAD`: the Coverage Map has no `Deviations from the PRD:` line, or a deviation bullet names no User Story, Core Feature or Success Metric. A bullet after `None.` is checked too.
  - `SC-CONSUMERS-UNPROVEN`: a pending non-QA Task has no `## Consumers` section, or names a consuming suite that neither its Verification nor a valid `checkpoint: task_NN` runs.
- **Upgrade step.** Before an active Spec's next Run, add the sections and lines each finding names. Each finding's fix names the section and the skill rule that requires it.
- **Skills.** `write-techspec` and `write-tasks` state the four rules and their templates carry the new sections; the `roundfix` skill and the `spec` command reference list the codes.
- **Glossary.** Adds Absence Evidence, ADR Alternatives, Coverage Cross-Read, Consumer Declaration, Shared Contract and Integration Checkpoint (ADR-0265).
- This release ships with a QA override: the QA found no defect, but could not read four outside publications that the Spec's authorization kept offline.

## [0.72.0] - 2026-10-13

### Proven signals and a shared build cache

- **`worktree.caches`.** A new User Config and Project Config key lists repository-relative directories of rebuildable build output, such as `.gocache`. It defaults to `[]`. Absolute paths, empty paths, `.` or `..` segments and paths under `.git` are refused with a configuration error. A binary older than 0.72.0 refuses the key, so add it only after upgrading.
- **Doctor and GC report and reclaim them.** In ended worktrees, meaning terminal Runs, their retained Task Worktrees and merged Delivery Queue items, the Doctor `storage` line adds `Worktree Build Caches reclaimable: <n> (<bytes> bytes)` within a two-second bound. `roundfix gc --dry-run` lists the declared entries, counts, bytes and paths. `roundfix gc` removes only those directories and keeps the worktree's source. Active Runs and items in any other stage keep their caches. A path outside `worktree.location`, a symlinked entry, a resolved escape and Git metadata are never removed, including through a linked `.git`. The cache in your own checkout and the shared Go build cache are outside this reclamation.
- **Proven Signal.** Every signal Roundfix sends, other than the zero probe, goes either to a child it started and has not reaped, or to a process whose start identity matches the one recorded with its PID. Force Stop proves the owner again before it escalates to a forced kill. The detach and QA-format process-group kills use the same proof. A repository rule fails on any other kill.
- **Test helpers.** No test helper outlives its test binary, and the suite guard fails a package that leaves a marked helper running. Without `GOCACHE` set, `make` shares one build cache under the temporary directory instead of one per worktree.
- **Known issue.** F6, a test child killed by a signal from an unknown sender, recurred once in ten full suites, so it stays open. This release ships with a QA override the maintainer approved.
- **Glossary.** Adds Proven Signal, Helper Lifeline, Helper Residue and Worktree Build Cache, and revises GC Command (ADR-0266).

## [0.71.0] - 2026-10-13

### Tests that wait on a child no longer race the machine

- **No behavior change for users.** Every command, flag, output and exit code is unchanged. This release makes Roundfix's own test suite pass on a loaded machine, so a Delivery Queue Run no longer fails its Verification or QA on a timing race unrelated to the work it delivers.
- **26 tests fixed.** Agent, Daemon, worktree, store, Spec and CLI tests (including the `--detach` tests) now bound by real time only the budget they assert. Every other wait ends on the event the assertion reads or on the test deadline.
- **Real-Time Budget rule.** A repository test in `internal/testfixture` counts each test file's wall-clock allowances below ten seconds and holds the file to a ceiling that can only fall, so a new race fails `make test`.
- **Real ACPX round trip.** The opt-in `ROUNDFIX_REAL_ACPX=1` integration test selects a model its local fixture accepts, so it runs instead of being refused.
- **Glossary.** Adds Real-Time Budget (ADR-0271).

## [0.70.0] - 2026-10-13

### Help on every command path exits zero

- **`qa-report accept --help` and `-h`.** They print the `qa-report` usage and exit `0`. Before, the flag was read as a report path and refused with exit `1`. A report path, no path, two paths or a blank path keep their behavior.
- **`baseline capabilities`, `baseline skills` and `baseline assets` with `--help`, `-h` or `help`.** They print the `baseline` usage, which lists their commands, and exit `0` instead of the usage error with exit `2`. `baseline capabilities check`, `baseline skills restore`, `baseline skills reconcile` and `baseline assets sync` keep their own help. A bare group still exits `2` with today's usage error.
- **Every command path is tested.** A repository test asks `--help` and `-h` of every command path and group prefix named by the root usage, and requires the usage on standard output, nothing on standard error and exit `0`. A new command that forgets its help fails `make test`.
- **Behavior Surface Record.** Each command path is fingerprinted from its own help. The fallback to the nearest ancestor whose help succeeds is removed, so the contract fails when a command's help does not exit `0`. The record's bytes do not change.
- **Skill.** The `roundfix` skill no longer says `accept` has no `--help`.

## [0.69.0] - 2026-10-12

### The Baseline respects the repository's own choices

- **Better Auth base path.** The new optional `auth.base_path` decision records where a repository mounts Better Auth's routes. When it is recorded, the provider's route exception and the matching HTTP contract exception both cover that path followed by `/*`, and the backend guide names it. When it is absent, the recorded exception stands, and every adopter that records nothing gets byte-identical guides. The interactive setup asks for it only when it is already recorded.
- **`baseline update --decision <id=value>`.** Records or changes a decision that the repository's profile selects, before the plan is built; repeat the flag for several decisions. The plan and its digest cover the changed Setup Manifest, and the result lists each decision under `declaredDecisions` with its previous value. A decision the profile does not select, or one the profile fixes, `preservation.mode` and a malformed pair exit `2` and write nothing. For example: `roundfix baseline update --decision auth.base_path=/auth`.
- **Setup Snapshot Difference.** A required external skill that matches its lock but differs from its Setup Snapshot is no longer called trailing, and is no longer restored. Doctor appends `DR-SKILL-DIFFERS-FROM-SNAPSHOT` to the `skills` line without a warning or a next action. The managed refresh lists such a skill under `skills.differing` and keeps it. To restore one, use `roundfix baseline skills restore --profile <id> --skill <name>`. A missing skill, or one that no longer matches its lock, is still restored under `skills.drifted`.
- **Vendored skills.** The guides now state what to do when a vendored skill diverges from what the repository needs. In order: add a rule that governs over the skill's default; then a repository-authored skill that supplies only what is missing; then a replacement, only when the vendored skill is useless or almost useless. An objective defect goes upstream as a pull request.
- **Glossary.** Adds Better Auth Base Path, Vendored Skill and Setup Snapshot Difference (ADR-0263, ADR-0264).

## [0.68.0] - 2026-10-12

### A cancelled Spec leaves a record

- **Cancel Command.** `roundfix cancel <slug> --reason <text>` retires an active Spec that will not be delivered. It writes one Archive Record with the disposition `cancelled`, the reason, the date and the Tasks completed and pending, then removes the committed Spec folder, which stays in Git at the record's `source_revision`. Any citation of the Spec's files from a Live Document is relinked as `roundfix archive` does. The command creates no Run, never changes a Task status, and never commits or pushes.
- **Source Return.** Each adopted Backlog Entry goes back to `docs/backlog/` with `status: open`, and each adopted Finding goes back to `docs/findings/` with `status: pending` and a dated addendum. Every other byte is kept.
- **Refusals.** Cancel refuses while an Active Run or an unfinished Delivery Queue item holds the Spec, while an active Spec requires it, when the Spec carries a supersession, and when the Spec folder has uncommitted changes.
- **A cancelled record never counts as delivery.** It meets no Delivery Queue prerequisite, supersedes nothing, and `roundfix deliver retry` refuses it. Only the Tasks it lists as completed count as completed.
- **Glossary.** Adds Cancel Command and Source Return. Revises Archive Record, Supersession, Prerequisite Spec and Delivery Retry (ADR-0262).

## [0.67.0] - 2026-10-12

### An Archive Record that survives a squash merge

- **The record names its pull request.** After the Delivery Queue opens the pull request, it adds a Pull Request Record Commit that sets only `pull_request` in the Archive Record. The queue accepts that commit by proving nothing else changed. To do the same by hand, run `roundfix archive <slug> --pull-request <n>`; the same number again changes nothing, and a different one is refused.
- **Source Revision Recovery.** With a squash merge, the record's `source_revision` often exists only in the pull request's head. When that commit is missing locally, readers (`review`, `runs causes`, `spec check`, and the Run worktree readers) fetch `refs/pull/<N>/head` from the configured remote. The fetch never prompts, gives up after 60 s and writes no ref. A record without the field takes its number from the `(#N)` subject of the commit that added it. No existing record is rewritten.
- **Archive warning.** `roundfix archive` warns on stderr when `source_revision` is not an ancestor of the default branch.
- **Only real records are read.** In the archive root, only a file named `NNNN-<slug>.md` that declares the Archive Record schema counts as a record. A README there no longer blocks `roundfix review`.
- **Hardening.** `--pull-request` refuses to write through a symbolic link.
- **Glossary.** Adds Source Revision Recovery and Pull Request Record Commit. Revises Archive Record and Archive Command.

## [0.66.0] - 2026-10-12

### An archive that relinks and an update that lists citations

- **Archive Relink.** When `roundfix archive` retires a Spec, it checks each file in that Spec's folder that a Live Document still cites. A Live Document is an active Spec, an open Backlog Entry or Finding, or a file under `docs/references/`. Each such file is copied unchanged to `docs/references/`, and the citing links and path mentions are rewritten to the new location. Links to the folder itself or to its core artifacts now point at the Archive Record. The record lists the files it rewrote under `relinked:`.
  - Citations from other places, such as handoffs, are printed as warnings.
  - The archive refuses, and writes nothing, when a promotion target already exists, two promotions share a name, or a citing file has uncommitted changes.
- **Delivery Queue.** The queue accepts a relinked file only when recomputing the rewrite from the parent commit reproduces the same bytes.
- **History Citations in `baseline update`.** The plan now lists, in text and JSON, every citation that the Pending History sanitization would break, and the Plan Digest covers them. `--promote <path>` copies a cited file to `docs/references/`; nothing is copied without it.
- **Stale History Citations.** When the `history-full` tag exists, the update also lists links that an earlier update already broke, with the `git show history-full:<path>` command that restores each target.
- **Glossary.** Adds Live Document, Archive Relink, History Citation and Stale History Citation. Revises Archive Record, Archive Command and Managed Refresh.

## [0.65.0] - 2026-10-09

### A faster make test

- **Parallel by default.** In seven packages, every top-level test calls `t.Parallel()` first or carries a `// Sequential:` reason. A repository test enforces this with a cap for each package, and a cap can only fall. In `internal/cli`, 1,409 tests had 592 that never called `t.Parallel()`; 11 sequential tests remain.
- **No shared process state.** `internal/cli` reads environment variables and the build commit through `commandDependencies`. Tests now inject their values instead of changing the process, so they can run in parallel. Production behavior is unchanged.
- **Measured.** A full `go test -count=1 ./...` runs in about 62–69 % of the earlier wall time (roughly 300 s to 200 s on a 10-core Mac under load). The `internal/cli` sequential phase fell from about 250 s to under 1 s. Both repository contract tags run in one `go test`, and `make verify-contracts` takes about 70 % of its earlier time.
- **Test fixes found on the way.** A store reader test now joins its writer goroutine before the store closes, which removes a data race. The forge-probe test checks its 250 ms bound and the cancellation of the child it started as two separate steps.
- **Known issue.** In the full suite, the child process of one `internal/cli` delivery test is sometimes killed by an external signal (exit -1). The sender is not identified yet, and a follow-up tracks it.
- **Glossary.** Adds Parallel Test Package and Sequential Test.

## [0.64.0] - 2026-10-08

### Authoring rules that stop QA reruns

These are the second set of fixes from the Baseline audit.

- **Reachable outside evidence.** A Spec must name outside evidence that the QA gate can check without network access before the Run starts. Evidence that exists only on the operator's machine cannot be cited. Four of the 11 Specs since ADR-0240 needed a QA override because their evidence could not be reached.
- **Asserted transcripts.** One named test asserts each Surface Transcript in full, including the lines a reader might skip. Five QA failures came from transcript lines that no test asserted.
- **Loop rules.** A corrective Task joins the QA Task's `needs`. A Spec authored alongside another is rechecked before it enters a Run or the Delivery Queue.
- **Hermetic Go tests.** A new clause, `go`, says tests must not read the host's keys or depend on long socket paths.
- **History written in reduced form.** A retired Finding or Backlog Entry keeps only its front matter, title, first paragraph and the commit that holds the full text. A finished review and a confirmed handoff are deleted and never enter `docs/history`.
- **Modules.** spec-workflow, autonomous-work, go and context-workflow move to new versions. Run `roundfix baseline update` to receive them.

## [0.63.0] - 2026-10-08

### One gate per Run and a smaller Baseline

- **One gate per Run.** The Baseline no longer tells a Task agent to run the full repository suite inside a Run. Agents run focused tests, and the Daemon owns Verification, as the `implement-task` skill already said. In Specs 0225–0248 agents ran the full suite 74 times, about 231 s each, while the Daemon also verified every Task.
- **Recorded verification values.** The Baseline no longer suggests `rtk`-prefixed commands. This repository records `make verify` and `make verify-changed`, the commands its CI runs.
- **Current runtime defaults.** The `runtime.backend` and `runtime.design` decisions remain. Their defaults now follow the Project Config tuples, and the guides say that Agent Selection Profiles, including the Light Tier, choose the model.
- **Smaller guides.** Rules that were stated in two to four places now live in one. A session that touches no docs reads about 45 KB of guides instead of 69 KB.
- **Modules.** core, spec-workflow, autonomous-work, secondbrain and context-workflow move to new versions. A reworded clause keeps its ID (ADR-0257). Run `roundfix baseline update` to receive the changes.

## [0.62.0] - 2026-10-08

### Skills that keep up with the behavior they describe

- **Behavior Surfaces and the Skill Coverage Map.** Each command's help, configuration key, exit code and user guide is a Behavior Surface. `docs/references/skill-coverage.json` maps each surface to the owned skill files that describe it, or says why none does. A generated Behavior Surface Record holds a fingerprint of every surface.
- **A release waits for its skills.** `roundfix release plan` has a new `skill-coverage` check. It blocks with exit 3 when a surface changed since the previous release and neither a covering skill nor the surface's Coverage Review changed. A Coverage Review reads `YYYY-MM-DD — <reason>`. The first release after this one compares against a tag that has no map, so this one reports `introduced`.
- **Specs plan their skills.** `roundfix spec check` reports `SC-SKILLS-UNTASKED` when a Spec changes a covered surface without a skills Task. A PRD can declare that a surface is unchanged under `## Skills`.
- **Glossary.** Adds Behavior Surface, Skill Coverage Map, Behavior Surface Record, Coverage Review, Lagging Surface and Skills Declaration. Changes Release Plan.

## [0.61.0] - 2026-10-08

### A Run Database that keeps only recent Runs

- **Run Retention.** The new User Config key `store.run_retention_days` accepts 7, 15 or 30 and defaults to 30. A terminal Run older than the window is removed whole: its Run row, events, agent selections, token usage, locks and safe artifact folder. Running Runs, Runs a Delivery Queue names, and Runs whose worktree still exists are kept. `store.journal_retention` stays the shorter window for journal rows.
- **Automatic, once a day.** `implement`, `resolve`, `watch` and `deliver start` run the sweep at most once a day, within 2 seconds, and the next start resumes it. `roundfix gc` runs it in full, and `gc --dry-run` reports the Runs, rows and bytes it would remove.
- **Safe removal.** The artifact folder is removed inside the transaction that rechecks the Run, before the row is deleted. A Run that changed meanwhile keeps both, and a failed removal rolls back.
- **Compaction.** New databases use incremental vacuum and shrink as the sweep frees pages. An existing database converts on an explicit `roundfix gc compact --apply`.
- **Pruned Runs.** `runs show` and `events` explain when an unknown, old Run ID was removed by retention.
- **Schema v23.** Older binaries refuse a database this version has opened. Upgrade every machine that shares the Roundfix Home.
- **Glossary.** Adds Run Retention and Run Retention Sweep, and changes GC Command and Journal Retention.

## [0.60.0] - 2026-10-08

### A baseline update that sanitizes pending history

- **Pending History in the Baseline update.** After `roundfix upgrade`, run `roundfix baseline update` in a repository. When the repository has legacy history, the update plans the conversion together with the Baseline changes under one Plan Digest. On apply it converts every unit it can, in the same change the operator reviews. With nothing pending, the digest is unchanged.
- **History Full Tag.** When the annotated `history-full` tag is absent, the update creates it at `HEAD` and never moves it. The plan tells you to run `git push origin history-full`.
- **Refused Units.** Each one is listed on one line and never blocks the Baseline apply. `--no-history` skips the history step. For batches, `roundfix history sanitize --apply --batch <n>` still works.
- **Upgrade notice.** `roundfix upgrade` names the Pending History when it runs inside a repository.
- **Legacy `unproven` maps.** An archived PRD whose `unproven` field is a list of maps now converts each map to one line, `row N: claim (key: value; …)`. A map with a duplicate key is refused instead of keeping the last value.
- **Glossary.** Adds Pending History. Revises Managed Refresh, History Sanitize Command, Refused Unit, Lenient Legacy Reading, Sanitize Batch and History Full Tag.

## [0.59.0] - 2026-10-07

### The regeneration contract runs when its inputs change

- **A contract that never ran now runs.** `TestRegenerationIsDeclared`, added by 0.56.0 to check that every file a Baseline module edit regenerates is declared, was not run by any target or workflow. It is now `relevant` to `.roundfixrc.yml` and to every path its regeneration reads or writes, so `make verify-changed` runs it when one of those changes. A new test fails when a derived declaration names paths outside that set.
- **Full Contract Run.** `verify-select -contracts -all` and the new `make verify-contracts` run every repository contract. The list comes from test discovery, not from a hand-kept list. CI runs it on every push to `main`, and the release workflow runs it before publishing.
- **Visible exclusions.** The selector's summary line names each `relevant` contract it skipped and each `boundary` contract.
- **Glossary.** Adds Full Contract Run, and revises Repository Contract Test and Contract Relevance.

## [0.58.0] - 2026-10-07

### A Run gate that runs the repository contracts

- **Contract Relevance.** Each repository contract test (build tag `docscontract`) declares when `make verify-changed` runs it, with a `//verify:` directive. There are four cases:
  - `always`: for example the suite guard installation audit and the governed-set checks.
  - No directive: the test runs when its own package changes.
  - `relevant <paths>`: the test runs when one of the listed paths changes.
  - `boundary`: the test never runs in the gate.
- **The gate catches what only CI caught.** A Run's Verification and QA gate now run the contracts relevant to the change, so a missing suite guard installation fails in the Run instead of in Pull Request CI. A change to `go.mod`, `go.sum` or `Makefile`, or a change list Git cannot produce, selects every non-boundary contract. A malformed directive fails the gate.
- **Unchanged.** CI, `make verify-docs` and `repo-test` keep running every contract. Failures that only happen on Linux remain CI's to catch.
- **Glossary.** Adds Repository Contract Test and Contract Relevance.

## [0.57.0] - 2026-10-07

### A sanitize that reads older folders and names its refusals

- **Lenient Legacy Reading.** `roundfix history sanitize` converts Legacy Archive Folders written under older Task Graph rules. A projection-table row that names a Task outside the graph, or a Task type that is no longer allowed, is tolerated and named in the plan. Malformed and duplicate rows still refuse. Active Specs and `roundfix archive` keep today's checks.
- **`failed-qa` disposition.** A Spec archived with a failing QA and no override becomes an Archive Record with disposition `failed-qa`. The record keeps `qa_verdict: fail` and the report name, never carries `qa_override`, and its QA Task never counts as completed.
- **Refused Units.** The plan lists every unit the sanitize refuses, with its reason, and still plans the others. `--apply --batch <n>` leaves refused units untouched and does not count them toward n. When every examined unit is refused, it writes nothing and exits 2.
- **Glossary.** Adds Refused Unit and Lenient Legacy Reading, and revises Archive Record and Sanitize Batch.

## [0.56.0] - 2026-10-07

### Generated records that hold across Specs and platforms

- **Module Version Record.** `internal/baseline/module-versions.json` records a content digest for each Baseline module version. `TestEveryBaselineModuleVersionIsRecorded` fails when a module's content changes under a version that is already recorded. Its `-record-module-versions` flag writes the next free number, so a Spec says "the next version" instead of a number. Two Specs that change the same module now regenerate to consecutive versions at merge instead of colliding.
- **Derived declarations cover a module edit.** The Delivery Queue's derived paths now include the record step and every file a module edit regenerates: the profile's formatter `goldenDigest` line, the formatter golden fixture, and the managed `docs/agents` guides. `TestRegenerationIsDeclared` fails when a regenerated path has no declaration.
- **Coverage Record across platforms.** `docs/references/coverage-record.json` lists the tests of every release platform. It is built with `go list` once per platform, so recording it on macOS no longer breaks Linux CI. Tests built only on some platforms carry their platforms.
- **Glossary.** Adds Module Version Record and Coverage Record.

## [0.55.0] - 2026-10-07

### A formatted QA report and a reopen for late dependencies

- **Format Command.** A new optional Project Config key, `verification.format`, names the repository's formatter, for example `bun x oxfmt@latest` or `gofmt -w`. The Daemon runs it outside the Agent sandbox, from the Run Worktree root, on the regular files under the Spec's `qa/` directory. It runs at two points: on a QA Report carried over from a previous pass, before the QA precondition; and before the QA Report is committed. A QA Report written by one Run no longer fails the next Run's formatter check. If the formatter fails, times out or would change the verdict, the original bytes are kept, and a `daemon.qa` event with phase `format` records it. An empty key changes nothing.
- **Late Dependency.** `roundfix reopen --spec <slug>` returns a completed QA gate to `pending` when the Task Graph has gained a dependency of it since the newest QA Report. The prior closure is read from the commit that added that report, and the invalidation record says `Dependencies added after the QA Report`. Without that commit, reopen refuses as before.
- **Glossary.** Adds Format Command and Late Dependency.

## [0.54.0] - 2026-10-07

### A history that holds only records

- **`roundfix history sanitize`.** Without flags it only reports: each pending unit, the files and bytes that leave `docs/history`, the Archive Record each Legacy Archive Folder would become, promotion candidates and CHANGELOG lines that cite a history path. Nothing is written.
- **`--apply --batch <n>`.** Converts the next n units:
  - Spec folders become Archive Records, with `source_revision` held by Git.
  - Retired Findings and Backlog Entries keep their front matter, title and first paragraph, plus the commit that holds the full text.
  - Retired reviews and handoffs are removed.
  - ADRs stay whole.
  - `--promote <path>` copies a file to `docs/references/` before its folder leaves.
- **Safety.** `--apply` refuses a dirty working tree. It also refuses unless an annotated `history-full` tag is an ancestor of HEAD and holds every path the batch removes, so the full history stays one `git checkout history-full` away.
- **`no-qa` disposition.** An Archive Record can say a folder never had a QA result, instead of inventing a pass.
- **Secondbrain export.** The export keeps its history exclusions while any Legacy Archive Folder remains, and drops them after the last one goes.
- **Glossary.** Adds History Sanitize Command, Legacy Archive Folder, Sanitize Batch, Reduced History Entry and History Full Tag. Revises Archive Record and History Root.

## [0.53.0] - 2026-10-07

### An archive that leaves an Archive Record

- **Archive Record.** `roundfix archive` writes `docs/history/specs/<slug>.md`, a compact record of about 2 KB, and removes the Spec folder in the same change. The record holds the slug, title, dates, disposition, `source_revision`, QA verdict and report, ADRs, adopted sources, regenerations, promoted files and a one-paragraph outcome. The full Spec bytes stay recoverable from Git at `source_revision`. An override archive keeps its approval and reason in the record.
- **Readers.** The Delivery Queue, reconcile, the pre-PR review, the Spec Consistency Check, the audit and the suite guard read an archived Spec from its record or from a legacy folder (`ReadArchivedSpec`). `SC-ARCHIVE-LICENSE` resolves `absorbed_by` through a record or Git. Both documentation and repository gates pass with no archived Spec folders.
- **Archive Advice and promotion.** `roundfix archive <slug> --plan` lists what the cut removes, with optional Jev advice per file through the judge key. The advice never blocks. `--promote <path>` copies a file to `docs/references/`, and the confirmation names the promoted files.
- **Guidance.** The skills' QA settlement tables, the archive-spec skill and the archive guides describe the Archive Record.
- **Glossary.** Adds Archive Record and Archive Advice, and changes Archive Command.
- **Existing history.** Folders archived earlier stay as they are until a separate migration.

## [0.52.0] - 2026-10-06

### Retired skills

- **Retired.** `the-fool`, `autoresearch` and `council` leave the Roundfix skill set and the Baseline, by the maintainer's decision. `council` is no longer an owned skill shipped in the binary. `the-fool` and `autoresearch` leave the lock, the Setup Snapshots and the `context-workflow` module, which moves to version 23. `grilling`, `grill-with-docs`, `write-idea`, `business-analyst` and `handoff` stay.
- **Retired Skill.** A Retired Skill set keeps them out of the asset sync even while upstream still lists them.
- **Adopters keep their copies.** `baseline update` never deletes an adopter's copy. It lists the retired copies the repository still holds under `Skills retired`, with the paths to delete, without changing its state or exit code.

## [0.51.0] - 2026-10-06

### A lost rollout is infrastructure

- **Lost Rollout.** When codex-acp reports `-32603` or `-32600` with "no rollout found for thread id" (in the message or in `data.details`), Roundfix treats it as a runtime infrastructure failure, not a Task failure. No other `-32603` changes meaning. The Task gets no repair and continues in a fresh Agent Session (`-rollout-NN`), and the lost session is never resumed.
- **Fallback.** Before the First Handoff, or in a QA Task while its report is still pending, the recovery uses the next Fallback Selection (for example `claude` through the subscription). Otherwise the same selection runs again. Each Agent Session owner gets at most two recoveries; a third settles the Task as runtime infrastructure.
- **Queue and records.** A `rollout_lost` Run Event records each loss, and a QA fallback adds a section to the QA report. An unrecovered loss parks the item as `runtime-infrastructure`, and its retry does not count against the retry limit.
- **Glossary.** Adds Lost Rollout and First Handoff.

## [0.50.0] - 2026-10-06

### A glossary every Spec keeps current

- **Glossary Declaration.** Every PRD and TechSpec carries a `## Glossary` section listing the terms the Spec `adds:` or `changes:` in `CONTEXT.md`, and phrases that are `not a term:` with a reason (or `None.` alone). A declared term must be written into `CONTEXT.md` by a non-QA Task whose Verification names it.
- **Glossary gate.** `roundfix spec check` reports `SC-GLOSSARY-UNDECLARED` (missing declaration, or a bold 2–5-word capitalized phrase left undeclared), `SC-GLOSSARY-UNPLANNED` (no Task writes the term) and `SC-GLOSSARY-MISSING` (the term is not in the glossary). The QA precondition and `roundfix archive` refuse on any of them, even under `--qa-override`. Specs authored before this release are exempt unless they carry the section. The check reads `CONTEXT.md` and `GLOSSARY.md`.
- **Skills and Baseline.** `write-prd`, `write-techspec`, `write-tasks`, `qa-gate` and the Roundfix Skill route new vocabulary through `domain-modeling`. The two Baseline domain clauses state that the glossary and the ADRs are the base of the CONTEXT-driven process, and that a Spec updates the glossary for the terms it introduces.
- **Catch-up.** Twelve terms dropped since 2026-10-02 enter `CONTEXT.md`, among them Light Tier, Stage Key, Tested Base and Merge Evidence.

## [0.49.0] - 2026-10-06

### Review selection failures that say why

- **The failing step and the adapter's message.** When a pre-PR review blocks because the agent session failed, the reason and the review record name the protocol step that failed (initialize, session load or new, set model, prompt) in `failedStep`, and the adapter's own message in `adapterMessage` (one line, at most 512 bytes). Before, every such failure read only `Agent Selection failed … agent/protocol error`.
- **One retry before the prompt.** A failure before `session/prompt` is retried once on the same selection, and `selectionRetries` records the retry. A configured fallback runs only after that retry also fails. A failure after the prompt is never retried, so a review never runs twice, and the review never falls back to `none`.

## [0.48.0] - 2026-10-06

### Baseline update with a repository profile

- **Repository profiles work again.** `roundfix baseline update`, `roundfix doctor`, `roundfix baseline skills restore` and lock reconciliation resolve a repository Baseline Profile (`.roundfix/baseline/profiles/<id>.json`) the same way `baseline update` and `baseline profile validate` already did. Before, the skill snapshot comparison accepted only built-in profiles. `update` then exited 1 with `Unknown built-in Baseline Profile`, and a repository-profile adopter never reached `state: current` or received owned-skill updates.
- **Pinned contracts.** A repository profile's upstream skills take their pinned contract from the embedded snapshots, and a disagreement between snapshots is refused by name. A profile that cannot be resolved is refused as `restore.profile-unresolved`, naming its path.

## [0.47.0] - 2026-10-06

### One QA partial policy

- **One rule everywhere.** Daemon settlement, `roundfix settle`, `roundfix archive`, `roundfix qa-report accept` and the Delivery Queue now apply the same eligibility to a QA `partial`, so they no longer disagree.
- **What qualifies.** A `partial` qualifies when its only unmet rows are Pull Request rows (with or without a note after the provenance), declared Unreachable Acceptance rows the Spec covers, and outside-evidence rows a Run sandbox could not reach, written `blocked (environment: network denied: <host>)`. A finding row, a skipped row or any other environment row still needs a fix, a declaration or the QA Archive Override.
- **Queue.** An item parks `qa-environment-partial` only when a row actually needs the override; a qualifying partial proceeds.
- **Settle names its report.** A `settle` refusal ends with `(report <path>)`, naming the report it judged.

## [0.46.0] - 2026-10-06

### An OpenRouter key per stage

- **Stage keys.** The Jev judge reads `ROUNDFIX_OPENROUTER_JUDGE_API_KEY`, then the shared `ROUNDFIX_OPENROUTER_API_KEY`, then `ROUNDFIX_TYPESAFE_API_KEY`. Light-tier implementation reads `ROUNDFIX_OPENROUTER_IMPLEMENT_API_KEY`, then the shared key. With one OpenRouter key per stage, the activity export shows each stage's cost. The generic `OPENROUTER_API_KEY` is never read.
- **Which key was used.** Every Judge Log line and every light spend record gains `key_variable`: the variable's name, never its value. The `spec judge` summary ends with `via <transport> on <variable>`.
- **Doctor.** The `environment:` line lists each stage key as set or not set.
- **Ceilings unchanged.** `jev.monthly_ceiling_usd` still caps the judge, and `openrouter.implement_monthly_ceiling_usd` still caps the light tier.

## [0.45.0] - 2026-10-06

### A light tier on open models

- **Light Tasks.** A Task with `complexity: low` that is not a QA Task and declares no Governed Path runs first on `opencode` with an open model through OpenRouter, with no reasoning effort. The models come from the User Config key `openrouter.light_models`, which defaults to `deepseek/deepseek-v4.1-flash`; an empty list turns the tier off. Every id must pass the subscription rule. The tier is on by default for every project.
- **Escalation.** If a light Task fails its first Verification, the repair runs on the category's normal profile in a new session, keeping the light attempt's changes.
- **Spend ceiling.** `openrouter.implement_monthly_ceiling_usd` in User Config, US$10 by default, caps light spend summed across repositories. Each light Task's cost, as OpenCode reports it, is recorded in `~/.roundfix/openrouter/implement/<YYYY-MM>.jsonl`.
- **Fallbacks.** With no OpenRouter key, a reached ceiling or an unreadable spend log, the Task runs on its normal profile with a warning. A one-Run `--agent` override turns the tier off.
- **Judge.** `roundfix spec judge --stage tasks` suggests a tier for each Task. The suggestion is advisory, and dispatch never reads it.

## [0.44.0] - 2026-10-05

### A queue that sees a Pull Request merged by hand

- **Merged by hand.** `roundfix deliver retry` first checks whether a parked item's work is already merged. It looks at the item's recorded Pull Request, merged from the item branch, or at Spec 0227's merge evidence on the default branch. If the work is merged, the item is recorded `merged` without counting a retry, and the normal post-merge cleanup runs. Before, an item whose Pull Request the operator merged after a manual fix stayed parked, and a retry was refused.
- **Closed, not merged.** A Pull Request closed without merging, with no merge evidence, keeps the item parked and the retry is refused. If the recorded Pull Request cannot be read, the retry is refused as well.

## [0.43.0] - 2026-10-05

### Checks that hold in delivery

- **Exiting fixture members.** On macOS a process that is exiting still appears in the process table but refuses `kill` with `EPERM`. The detach tests now count such a member (`P_WEXIT`) as ended, so `TestRunImplementDetachSurvivesCallerProcessGroupKill` and its neighbours hold in every environment without a skip.
- **CI tests the current base.** The pull request job checks out the Pull Request head, merges the default-branch tip it fetches when the job starts, verifies against that tip and records it as a `tested-base` annotation. A re-run of an old job therefore no longer tests an outdated merge.
- **Stale failures are re-run, not parked.** Before classifying a failed Pull Request check, the Delivery Queue compares its `tested-base` annotation with the current default branch. A failure that tested an older base is re-run once per base tip instead of parking as `flaky-check` or `checks-failed`.
- **Suite guard.** The `internal/delivery` tests install the repository suite guard.

## [0.42.0] - 2026-10-05

### The Jev Router is retired

- **Subscription rule.** OpenAI and Anthropic models run only through the Codex and Claude subscriptions. Configuration validation and `roundfix profiles configure` refuse the `roundfix-openrouter/typesafe/jev-router` selection and any `opencode` model under OpenCode's `openrouter` provider whose author is `openai`, `anthropic`, `openrouter` or `typesafe`, or that names an `@` preset. The runner checks the same rule again before any session, with reason `subscription_only`. Other OpenRouter vendors stay selectable.
- **Removed.** The Jev Router selection and gate, the loopback relay and the router's `router-prompt` Judge Log lines are gone. `jev.router_min_credit_usd` is deprecated: it still loads, with one warning, and has no effect.
- **Unchanged.** The direct Jev judge (`roundfix spec judge`), its `jev.monthly_ceiling_usd` and its Judge Log lines work as before.

## [0.41.0] - 2026-10-05

### A Jev Router that checks credit and names its model

- **Credit floor.** Before each routed prompt, the Jev Router gate reads the OpenRouter account balance (`/api/v1/credits`) and the key's `limit_remaining`, and refuses with `openrouter_credit_low` when the lower of the two is below `jev.router_min_credit_usd`. The floor is set in User Config, and is US$15 when unset; a Project Config value is ignored with a warning. If the balance cannot be read, the prompt is refused as `jev_spend_unreadable`.
- **Named credit refusal.** An HTTP 402 from OpenRouter during a routed Task is reported as `openrouter_credit_refused` instead of `agent/protocol error`. The fallback still takes the Task only when no Agent work has begun.
- **Routed model on the Judge Log.** Each routed session reaches OpenRouter through a loopback relay that forwards requests unchanged and records the models, providers and last response id on the prompt's Judge Log line. The key stays in Roundfix's memory and is never written to arguments, files or logs. The relay bounds each streamed line as well as each body.

## [0.40.0] - 2026-10-05

### Reconcile releases the Runs of merged Specs

- **Merge evidence.** When the content proof fails, `roundfix reconcile` now releases a terminal Run if its Spec is archived on the default branch through a commit that is not in the Run's branch. Before, a later edit to a shared file kept such a Run as `unintegrated` forever. Task commits still need their Task completed, and the dirty-worktree scope rule is unchanged.
- **Item branches.** `reconcile` inspects `roundfix/deliver-*` branches and releases those of merged Specs that no live Delivery Queue item owns. A dirty item worktree keeps its branch.
- **Post-merge cleanup.** The queue's cleanup accepts a squash merge onto a default branch that moved during the item, by comparing the merge commit with `git merge-tree --write-tree` of its parent and the candidate. The warning `candidate head … is not represented by merge commit …` no longer appears in that case. The check fails closed on Git older than 2.38.

## [0.39.0] - 2026-10-05

### Queue items that stay current with main

- **The record command picks the version.** When an owned skill's content is not recorded under a free version, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` writes the next patch above the highest recorded version into both front-matter fields and the mirror, then records it. It still never replaces a recorded digest.
- **Line-scoped derived merge.** A `delivery.derived_paths` declaration can name `lines`: paths plus a pattern. A Pull Request conflict whose hunks differ only on matching lines takes the default branch's side and is regenerated; identical lines between them are kept. Any other difference still parks `pull-request-conflict`. This repository declares the version fields of every `SKILL.md`, so two queued Specs that raise the same skill no longer conflict.
- **Review-only correction after archive.** A correction that descends from the parked candidate, disposes every review finding and changes only the archived Spec's own records returns the item to review round 2 instead of `corrective-spec-required`.
- **Implement Task skill.** A command a requirement names is part of the Task's work, even when the Verification runs the same test.

## [0.38.0] - 2026-10-04

### An archived retry that needs no recorded candidate

- **Archived retry from any park.** When the operator archives a parked item with the QA Archive Override and no candidate head was recorded, `roundfix deliver retry` resumes it at review from the Implement start head of its Run, whatever the park. Before, only `qa-environment-partial` could do this, so a `run-unresolved` item failed with `candidate head is missing` and needed a hand-opened Pull Request. The retry records that head as the candidate.
- **Missing History.** An override archive with no candidate and no Run History refuses with the archived-head message naming both heads, and never admits the archive silently.
- **Environment-only partials.** A QA partial with no finding rows and at least one environment-blocked row now parks as `qa-environment-partial`, even when its only blocked rows are the Pull Request row and its equivalents.

## [0.37.0] - 2026-10-04

### A Jev ceiling the maintainer sets

- **Configured ceiling.** The shared Jev monthly ceiling is read from `jev.monthly_ceiling_usd` in User Config (`~/.roundfix/config.yml`). When the key is unset the ceiling stays US$5, so existing installations see no change. A value in Project Config is ignored with a warning, so a cloned repository cannot raise the spend. A value that is not a finite number greater than 0 is refused.
- **One ceiling for every consumer.** `roundfix spec judge`, the Jev Router gate and the key-limit check all read the configured value. The router still requires the OpenRouter key's monthly limit to be at or below the ceiling.
- **Upgrade first.** Earlier binaries refuse a User Config that contains the new key, so set it only after every Roundfix binary on the machine is 0.37.0 or later.

## [0.36.0] - 2026-10-04

### An archived Spec keeps its links

- **Rewritten links.** `roundfix archive` rewrites each relative Markdown link that leaves the moved Spec directory so it still reaches its target from `docs/history/specs/`. A link whose target already resolves from the archived location keeps its bytes, and so does a link inside the Spec. Fragments, queries and percent-encoding are kept. Fenced code blocks and code spans are not touched.
- **Refused archive.** If a link would reach nothing from either location, the archive refuses with exit code 2 and names each broken link with its file and line before writing any file.
- **Resumed archive.** A resumed delivery accepts an archive commit whose only difference from the moved Spec is these link rewrites. `ArchiveResult` reports the number of rewritten links.

## [0.35.0] - 2026-10-04

### Adjustments the adopters asked for

- **Optional branch prefix.** `branch.prefix` is now an optional Baseline decision. When no prefix is recorded, the agent-instructions guide states the Conventional Commit type rule (`<type>/<description>`); a recorded prefix renders the same sentence as before. An adopter's next `baseline update` asks nothing new, and no clause is removed or renamed.
- **QA gate.** A row from a QA report written without declared inputs is never carried forward. It is re-executed, and the new pass declares its inputs.
- **Release plan checks.** `roundfix release plan` prints a `skills:` line (the Doctor's skill comparison) and a `baseline:` line (what `baseline update --no-skills` would report) after `Next action:`, and the JSON output gains a `checks` object. Both are read-only and never change the decision, version or exit code.

## [0.34.0] - 2026-10-04

### A review through Claude that keeps its verdict

- **Refused permissions.** A read-only review turn that ends `end_turn` after the Claude session refused a permission is classified by its verdict instead of as a transport anomaly. Its findings get ids that `review dispose` accepts, and the review record gains `permissionRefused`. Any other nonzero acpx exit still blocks.
- **Prompt too long.** An answer that starts `Prompt is too long` blocks with the reason `review prompt too long: <line>` instead of a protocol error.
- **Token bound.** A Claude review estimates its whole prompt at two bytes per token and refuses, before any provider call, a prompt above 500,000 tokens (half of a 1,000,000-token context window). The record reports `estimatedPromptTokens`. Codex keeps its 917,504-byte diff bound.

## [0.33.0] - 2026-10-04

### Tests and pins that hold in every environment

- **Process-group fixtures.** The detached-child tests decide that a fixture's process group ended by reading the group's live members from the process table, with a start-time check against a reused PID. They no longer probe the group with a signal: macOS answers that probe with EPERM when every member has exited but has not yet been reaped. The stopgap that skipped the test on EPERM is removed.
- **Skill checks.** This repository's upstream-managed skills are checked skill by skill against `skills-lock.json` and against the embedded Setup Snapshot, replacing a hand-pinned digest of the whole tree. The 11 skills that trailed the snapshot are restored, and `roundfix doctor` reports `skills: ok`.

## [0.32.0] - 2026-10-04

### A delivery that survives archive, requeue and review

- **Active-path pins.** The new `SC-SPEC-PATH-PINNED` error flags a test or file outside Markdown that names a Spec's active directory, which archiving would break. Settlement and archive refuse it. Another Spec's Task Context resolves a reference to an archived Spec through the archive root.
- **Retries and requeues.** A retry after a post-archive correction that descends from the reviewed candidate resumes at review. `deliver start` for a slug that already has an item branch with work continues that branch. When several such branches exist, it refuses and names each one, instead of recreating the item from the default branch.
- **Review.** Review convention C5 treats an archive that records an authorized `qa_override`, with its approval and reason, as authorized.
- **Verification.** Every Verification command is parsed with `sh -n` before it runs, and a command the shell cannot parse gets the `malformed` verdict. `SC-VERIFY-TRUNCATED` reports a command cut at an escaped backtick, and `spec check --run-verification` names commands whose source is uncommitted.

### A delivery queue that runs the binary its item builds

A repository can declare in Project Config how its own Roundfix binary is built: `delivery.item_binary` with `build` and `path`. Before the implement, archive and review steps of an item, the queue owner builds that binary in the item worktree and checks it with the new read-only `roundfix migrate --check`. When it is compatible, the step runs with it, so an item that adds a Project Config key can be delivered. Otherwise the step runs with the owner's binary and logs why. Adopters that install from npm declare nothing and see no change.

## [0.31.0] - 2026-10-03

### A Cursor runtime to measure Grok on

`cursor` is an ACP Runtime: acpx starts `cursor-agent acp`. A Cursor selection names the exact model value Cursor advertises, such as `grok-4.7[context=256k,reasoning_effort=high,fast=true]`, with an empty reasoning effort, because Cursor states effort, context and speed inside the value. Roundfix never logs in. Without the maintainer's own `cursor-agent` login, a Cursor selection is refused with `cursor_login_required`. The Roundfix Skill and the configuration guide describe the runtime.

The measurement, `docs/references/grok-through-cursor-measurement.md`, replayed two Tasks. Grok 4.7 settled both with no person needed and no Verification repair, at about 1.5 times the default's wall time, and Cursor reported no token counts. A non-binding Backlog Entry proposes Grok as a fallback for `docs` and `chore`.

## [0.30.0] - 2026-10-02

### The Jev Router on docs and chore Tasks, opt-in and bounded

A repository can name `typesafe/jev-router` through OpenRouter as the selection for `docs` or `chore` Tasks. Only its Project Config can do this, and the key is passed by placeholder from `ROUNDFIX_OPENROUTER_API_KEY`. The month's Jev spend adds the judge's and the router's Judge Log lines to the key's own `usage_monthly`, under the shared US$5 monthly ceiling.

A routed prompt starts only when the gate allows it. The month's spend must be below the ceiling. The OpenRouter key must also carry a monthly credit limit (`limit_reset: monthly`) no larger than the ceiling, because only OpenRouter can stop a prompt that is already running. Otherwise the Task falls back to its default before work, or fails once work has begun. Every routed prompt leaves a Judge Log line.

The measurement, `docs/references/jev-router-measurement-2026-10-02.md`, found that tool calls work through the router. The router settled one of two docs Tasks at US$0.37, and one prompt cost US$6.81 in flight. The router is therefore not proposed as a default.

## [0.29.0] - 2026-10-02

### Measure before changing

`roundfix runs causes` reports, read-only, why Verification attempts failed and why corrective Tasks were added. Each item gets one Cause Class from a closed list, assigned by the first matching Classification Signature in an embedded table and never by a model. Three measurements are recorded under `docs/references/`:

- **Corrective causes:** inconclusive. 132 items, of which 76% match no signature, so the table needs more signatures before it can guide a decision.
- **Task acceptance judgment:** re-measured through the advisory judge. AUROC 0.47 is below a random baseline (0.54) and below acceptance-criteria length alone (0.64), so it is not adopted.
- **Archived evidence:** nothing to remove. QA evidence has readers, and removing it fails both `make verify` and `make verify-docs`. Any later removal waits for the maintainer's approval.

### Fixed

- `runs causes` reads a Task's title and Overview only from a plain file in its Spec directory, and reads at most 64 KiB of it.

## [0.28.0] - 2026-10-02

### A setup and doctor that recognize what the machine and the repository need

`roundfix doctor` and `roundfix setup` report coded readiness lines for:

- `gh`: installed, authenticated and allowed on the repository;
- Git;
- the repository remote: present and reachable;
- the Verification toolchain: the tools named by the new `verification.tools` key;
- the environment: a `NODE_OPTIONS` preload whose file is missing, and the presence of the `ROUNDFIX_*` keys, never their values.

Forge reads are bounded and degrade to a warning when offline. An upstream skill that matches its lock but trails the Setup Snapshot is reported as `DR-SKILL-TRAILS-SNAPSHOT`, and the managed refresh restores it. `roundfix deliver start` refuses when `gh` or the remote check fails.

### Baseline wording left after the stack wave

The backend guide's generic-layers clause is replaced by one that prohibits generic buckets. A profile's workspace binds to its guide through a `workspace.location` token, so the guide names `packages/backend` and `packages/frontend`. A core clause tells the agent to ask the person to run a skill that only the person can start.

### Fixed

- The detached-child teardown test skips, naming the denial, where the environment denies its process-group signal; the Linux CI gate still runs it.

## [0.27.0] - 2026-10-02

### A test suite that does not flake

The tests that failed intermittently now wait on events instead of elapsed time: the store linger, the Run Budget reason and the cancellation. Script fixtures are the compiled test binary, which avoids `ETXTBSY` on Linux, and a guard refuses any new test that writes an executable. A fixture process ends with the test binary that started it. The Assets Sync template is held in memory.

### A delivery queue that finishes without intervention

An archived Delivery Retry finds the start head of the Run the queue recorded. The queue merges only when GitHub reports the pull request mergeable. A merge that branch policy refuses returns to checking once per head, and a retry of a `delivery-error` park resumes at checking. A refused retry prints `Retry refused` with its reason. The agent environment and the Doctor's `acpx` and `node` probes leave out a `NODE_OPTIONS` preload whose file is missing, and print one notice.

### Gates and Run storage that let a correct delivery finish

The pre-PR review leaves QA evidence and upstream-managed skills out of the diff it sends. It records what it left out, blocks above a measured diff bound and records the runtime's stderr tail on failure. The failed-pass QA import leaves compiled source evidence behind. A Task can declare `- deletes: <path>`, and the Daemon checks it at settlement. `roundfix reconcile` releases the Runs of a squash-merged Spec, including Spec-directory work and declared leftovers, even when the target branch is gone. In this repository it released 45 Runs and 26 GB.

## [0.26.0] - 2026-10-02

### A Go CLI and a TypeScript monorepo in one Baseline

The built-in `go-cli-typescript-monorepo` profile is for a repository that holds a Go command-line tool next to a Bun workspace with a Hono backend and a React frontend. Its setup, `go-cli-typescript-bun`, is composed from the upstream `go` and `typescript` setups by name. Its guides repeat no clause, and its root gate runs both the Go and the Bun Verification. Profile alignment reports a root Make gate that does not reach one of them. A repository can record its frontend layout. While none is recorded, the systems layout is stated as the suggestion, and a recorded layout is never overwritten. A custom profile draft binds to the closest built-in profile it adapts, and a tie is still refused.

### Stack rules with force and the rules adopters repeat

Every rule of the Go, Rust, CLI and TUI modules reaches an adopter as a clause with its force stated, one obligation per clause. A Go adopter may add a third-party module when it records why. A Rust adopter reads a typed-error policy: typed errors in library and domain code, a type-erased error only at a binary's entry point, and no panic on a path a user can reach. Hand-written rules repeated across adopter repositories now ship as clauses with force. An adopter whose Source Baseline carries the retired Bun warning rule takes its next update without an unaccounted clause.

### Fixed

- `roundfix spec judge` no longer sends a question without criteria as `"criteria": null`. OpenRouter refused it with HTTP 400, so every source-grouping suggestion in 0.25.0 was skipped.

## [0.25.0] - 2026-10-02

### An advisory judge for Spec authoring

`roundfix spec judge <slug>` asks TypeSafe's Jev typed questions about a Spec's PRD and TechSpec. For example, it asks whether a cited ADR supports the claim attributed to it, and whether a goal has a mechanism in the TechSpec. It prints each raised judgment as an `advisory` line, and the `write-prd` and `write-techspec` skills answer each one. The judge never gates and never changes another command's exit code. It reads its key only from `ROUNDFIX_OPENROUTER_API_KEY`, through OpenRouter, or from `ROUNDFIX_TYPESAFE_API_KEY`, through TypeSafe directly. It records every call in a monthly Judge Log and stops at a US$5 monthly ceiling. Only English Spec artifacts and accepted ADRs are sent.

### Sources that share a context share a Spec

The Baseline states that one Spec may adopt several Inbox Entries, Backlog Entries and Findings whose context is similar or complementary, within four implementation Tasks plus the QA gate. It also states that an open Backlog Entry is revised, or an unresolved Finding extended with a dated addendum, before a new one is minted. `roundfix spec judge` suggests which open sources share an adopted source's Spec. The authoring skills teach the rule.

## [0.24.0] - 2026-10-01

### A queue that classifies its parks and recovers on its own

`roundfix deliver status` names a Park Class for each parked item: dependency, conflict, environment, flaky check, finding, budget, review, authorization or unclassified. The queue reruns a failed check once, waits for an unmerged prerequisite named by the Task Graph's `requires`, and resolves merge conflicts limited to the paths declared in `delivery.derived_paths`. A QA partial blocked only by its environment parks as `qa-environment-partial`, separate from real failures.

### A QA gate that reruns only stale rows

The QA gate records an evidence snapshot of each passing row's declared inputs. A later pass carries a row forward when its inputs have not moved since the head that established it, and reruns only the rows whose inputs changed. A failed pass hands its report to the next one. Rows that read the repository Verification, the Pull Request or the Task commits are observed on every pass.

### Evidence snapshots that stay small

An evidence snapshot records one digest and file count per declared input, not one entry per matched file, so a QA report stays bounded by rows times inputs. A row whose input moved is reported as `input moved: <ref>`. Reports written in the earlier per-file form are still read.

### A reviewer that validates its findings and remembers its rounds

The pre-PR review checks each finding against the candidate diff and the Delivery Conventions before parking on it, and drops findings the diff does not support. A Reviewer Lineage keeps the review to two rounds per candidate and records what each round saw.

### A Run that reports the tokens and spend it used

Each Run records the tokens its prompts used, and the spend when the runtime reports it. `roundfix runs`, `roundfix deliver status` and the Run Event Stream show the totals. `roundfix deliver start --max-tokens` stops the queue at a token ceiling.

### A Baseline that follows the reshaped skills catalog

The Baseline setups take their upstream names: `go`, `rust` and `typescript`. `go-cli` is retired and folded into `go`. The removed `review` and `triage` skills leave the setups and modules. The external-triage guide now states the rules the triage skill carried, as clauses with force. The `core` module requires `typesafe-ai` and `crafting-effective-readmes`. Adopters keep any skill tree they already installed until they remove it.

## [0.23.0] - 2026-10-01

### Profiles that follow the current models

The Model Catalog, the picker's reasoning efforts and the adapter readiness floors follow today's adapters. Roundfix ships one dated Recommended Profile, and the built-in Agent Selection Profiles are that profile, fallbacks included. The Baseline semantic analysis uses the current models. When a complete invocation override equals one of the configured fallbacks, that fallback's position takes the configured Preferred Selection, so the chain never holds the same selection twice.

### A notice when profiles fall behind

A configured profile can carry a Profile Deviation with its reason. `roundfix profiles check` compares the configuration with the Recommended Profile, and `--apply` adopts the recommendation through the same proof, preview and confirmation as `profiles configure`. `roundfix profiles show` states each category's status. Doctor adds a `recommendations:` line that never changes its exit code. `roundfix upgrade` ends with the notice on standard error.

### A Task settles on the facts its gate will check

Every non-QA Task in a Task Graph with an authored QA gate runs Settlement Checks when it settles. The repository Verification runs as the attempt's last command. Then two in-process checks run: one for Spec Consistency findings the Task introduced, and one for the prospective Task commit against the frozen authorization record. A failed check returns as Verification Feedback for the one repair turn. The public event stream names the two checks and still omits repository commands.

### Claims with receipts and contracts as they ship

An attribution to a decision record can carry a Claim Receipt, a verbatim quote that `roundfix spec check` proves against its source. In a Spec committed with or after the concrete-contract guide, an attribution without a receipt is a gap. A receipt never follows a symbolic link. A TechSpec declares its command surfaces as Surface Transcripts. The checker validates their shape and traces each one to an implementing Task and to the QA gate, which reproduces it.

### A skill and a command guide read one command at a time

The Roundfix skill is now an entry file plus one reference per command family, and each command has exactly one reference. The command reference in the user guide is an index plus one file per command. Documentation contracts read an entry file with its companion files, and a Task declares the one command file it changes.

### A skill snapshot that matches its upstream

The Baseline setup snapshots follow the upstream skills commit by name, including the `context7-cli`, `app-renderer-systems` and `rust-expert` renames and a `go-tui` setup for the Go CLI and TUI profile. The asset sync validates the catalog it produces. A profile's guides name only skills its setup lists. The Context7 capability accepts `context7-cli` or an installed `context7`.

## [0.22.0] - 2026-10-01

### Owned skills that describe the product as it is

The Roundfix skill names every command the CLI lists, and a repository test
fails when a command is missing from it. The user guide and the README name
only what ships, and their links resolve. The authoring skills teach a Spec
the Delivery Queue accepts: an operations-only grant, Success Metrics and API
Contracts as coverage units, and the Daemon as the only writer of a Task's
status. The QA gate, archive and discovery skills agree with the commands, and
each skill asks one structured question at a time. Every changed owned skill
declares a higher version.

### Baseline guides that describe the product as it is

No Baseline clause is rendered twice. The duplicated backend boundary entry is
removed, and an adopter upgrading from the Standard TypeScript Source Baseline
sees it recorded as `replaced` by its successor instead of blocking the
update. A new `replaces` field on a clause declares that successor, and the
catalog refuses a malformed or ambiguous declaration. The loop clause follows
the Delivery Queue, with review before archive, `roundfix deliver`,
`roundfix reopen --spec` and Task Carry-Forward. The authorization and evidence
clauses state today's refusals. The lifecycle wording scopes "only `accepted`
is active" to ADRs with lifecycle frontmatter, accepts `deferred` as a terminal
Backlog status, and shipped guidance cites no Spec or ADR number.

### Stack rules that say what they mean

The Bun and TypeScript rules describe what the profile runs. The core rules
hold in a repository with several languages. The backend and frontend guides
name the workspace they govern, and a stack rule governs over a dispatched
skill's default. The suggested HTTP mode is REST wherever the Baseline states
one; a repository's recorded HTTP Contract Decision is never changed.

### Owned skills and a release step that follow the bundle

The minimum version of an owned skill is now the version bundled in the
binary, and `roundfix doctor` reports an installed owned skill older than it.
A repository test refuses an owned skill whose content changed under the same
version, against a recorded list of versions and digests. The Roundfix skill
is at `0.0.4`. The Roundfix
skill is part of every setup and has a dispatch trigger. The release runbook
and the release clause add a skills-and-guides check before each release.

### Citation scans that read only what they mean to

The Spec citation check skips Agent- and Daemon-owned sections only in the
Spec's own top-level Task files. Every file under `references/` is read in
full. The Relocation Citation scan of a Baseline plan opens each tracked file
through a handle held on the repository root, with no-follow at every path
component. A directory swapped for a symbolic link while the scan runs can no
longer redirect a read outside the repository.

### A queue that recovers without a Supervisor

Post-merge cleanup fetches the default branch before it releases a merged
Spec's Runs, so the merge commit resolves and no manual `reconcile` is left
behind. When `deliver retry` refuses because a later commit on the item branch
amended the Spec, the refusal names those commits and prints the recovery
commands in order, quoted for the shell. `deliver status` warns once when the
queue owner's binary is older than Roundfix source on the item's starting
main. A Task commit is authorized by the grant it ran under: a grant widened
during delivery covers it when the default branch holds the identical record,
whether the item merged or rebased main.

### A grant that authorizes delivery without governed paths

An approved Spec `_authorization.md` with an explicit `paths: []` now grants
its delivery operations and bounds no Governed Path, so a Spec that changes
only ordinary files can run through `roundfix deliver`. An absent `paths`, a
listed path that is not governed, and a governed change outside the list are
still refused.

## [0.21.0] - 2026-09-30

### Gates that refuse only what someone can act on

When a Task commit changes a path its Task did not declare, the Daemon records
it in a Daemon-owned `## Recorded paths` section of the Task file and in the
`daemon.commit` event. The QA scope audit then discloses the path instead of
refusing it. A Governed Path is never recorded. A Task commit stages exactly
the files it records, so an ignored file inside a new directory is never
force-added. The pre-PR Pull Request row, recorded as
`blocked (environment: no open Pull Request)`, no longer decides whether a
`partial` qualifies. `SC-ADR-RELATED` opens a gap only for ADRs that predate
the Spec's PRD, and falls back to the full check when history cannot prove
it. Citation checks read only what a Spec's authors wrote: an Agent's
`## Result`, Daemon-owned sections and QA reports no longer create ADR
obligations.

### Delivery that reviews and retries from where the item stands

The pre-PR review diffs the candidate from its merge base with the selected
base branch. Commits that reached main after the branch was cut no longer read
as reverted, and the requested tip is kept as `baseTipCommit`. Task
Carry-Forward treats a Task already completed on its target as nothing to
carry, in `reconcile --carry-forward`, the implement preflight and delivery
retry alike. `deliver retry` carries forward from every Run of its item,
newest first, and names each Run it carried from.

### Run storage that says what it holds

`gc` and `gc --dry-run` count only Runs that still hold journal rows or
artifacts, so a second `gc` reports nothing left to reclaim. `roundfix doctor`
adds a `storage` check that reports reclaimable Runs and free Run Database
pages from cheap reads, never fails and never writes. `gc sanitize` recognizes
the pre-key default Artifact Root of a bare-repository layout. `runs list` no
longer warns about Runs whose checkout was deleted, while a Git failure is
still reported.

### A pre-PR review that keeps its verdict and its own record

Agent messages keep their boundaries, and the pre-PR review classifies the
final message, so a verdict that follows the Agent's progress text is no
longer reported as unclassifiable. Sealed prompts return their final message.
Each checkout keeps its own review record under
`pre-pr-review/<checkout digest>/` in the Artifact Directory, so a review run
from another checkout no longer overwrites it.

### Baseline plans that show what a history move breaks

When `baseline update` or `baseline apply` plans History Relocations, the plan
now reports the citations each relocation would break: repository paths and
Markdown links in tracked files that resolve today and would not resolve after
the plan. Each citing file becomes a `baseline.history.citation` warning
covered by the Plan Digest. A move whose destination is already occupied, and
that apply would refuse, is left out. The scan reads only tracked files and
never follows symbolic links, reparse points or FIFOs. Approval, the plan
schema and what apply mutates are unchanged.

## [0.20.0] - 2026-09-29

### Runs that fit their budget and park honestly

The Implement Run budget renews at each Task settlement, including the QA
settlement before its report commit, so a serial Task Graph is no longer
stopped with only its tail left while a stall at the first Task stays bounded.
A Run that ends `BudgetExceeded` parks its delivery item as
`run-budget-exceeded` with the Run's ID instead of a delivery error. The shared
`instruction:` file no longer counts as a wave collision, so independent Tasks
run in parallel again. `SC-VERIFY-WRAP-FRAGILE` flags a single-line phrase
check against Markdown and prints a shell-safe wrap-tolerant remediation, and
carry-forward stages its commits without running repository hooks.

### A prepared queue that revalidates before each Spec

`roundfix deliver plan` shows, without writing anything, which Specs are
approved to run and what blocks the rest; `deliver start` refuses a Spec whose
authorization lacks a delivery operation. Each queued Spec is re-checked with
the strict `spec check` on the main it actually starts from, and a production
file changed by an earlier item's merge is recorded as a `premise-changed`
warning. `deliver start --max-duration` and `--max-retries` record explicit
queue limits, and `deliver status` prints the limits, the warnings and exactly
one Pending Question with the action that answers it. The `implement-spec`
skill prepares the queue and hands implementation to Roundfix.

### Review findings with evidence

`roundfix review` no longer asks a provider the repository did not select.
Findings are numbered, and `roundfix review dispose <id> --dismiss --evidence
<text>` or `--fixed-by <commit>` records one evidence-backed disposition per
finding, reserved atomically. A findings verdict stands for its head: an
unchanged head reuses it without a new reviewer call and reports
`findings-dismissed` once every finding is dismissed; a new commit, base or
provider asks again. A blocking review after archive parks publication as
`corrective-spec-required`, and the correction becomes a new Spec.

## [0.19.0] - 2026-09-28

### A QA audit across every Run of a Spec

The terminal QA gate audits every Task commit that changes a governed path
since the Spec's Delivery Base — the merge base with the default branch — not
only the current Run's, and reads each grant at that base. The authorization
audit table names each commit. A stale Auditing Binary is measured against the
Delivery Base and published as a warning instead of blocking a delivery queue,
and the report records `user_flow_binary`, the binary the QA Agent's public
rows actually ran.

## [0.18.0] - 2026-09-28

### Authoring that fails before dispatch

`spec check` now refuses the authoring mistakes that used to cost a whole Run.
`SC-TOOLING-UNDECLARED` reports a governed path a pending Task declares, or a
Tooling row bounds, that the authorization record or a `bounded files:` row
omits. `SC-CLI-UNDOCUMENTED` flags a Task that changes a CLI surface without
naming its guide. A Verification that pipes a tool into `grep` and hides its
status, a wrapped `None.` declaration and an adopted Finding or Backlog Entry
left behind are caught too, and the templates say `bounded files:`.

### A suite that stays deterministic under load

Tests wait on the work they watch, bounded by the test deadline, instead of
fixed wall-clock timeouts, and never reach the network for the release check.
Git worktree administration (`add`, `remove`, `prune`, `move`) is serialized per
repository, in process and across processes, which removes a real race in
parallel Task worktree creation (`failed to read .git/worktrees/<task>/commondir`).

### A QA gate that tells the truth

The seeded QA Report starts `pending`, and a report whose Results record no row
never passes. Settlement reads the report exactly as the derived QA
Verification does, so an empty or duplicated front matter is refused as
unreadable. The newest report is always the one read, a temporary retry keeps
the deterministic failure it replaced, an unobserved Verification is published
as unobserved, and `roundfix events` skips a record it cannot project instead of
aborting.

### A delivery queue that recovers

`roundfix deliver retry <slug>` returns a parked item to the stage it parked at:
it carries the item's settled Tasks onto the item branch, re-runs only
unfinished Tasks, and hands the item to a live owner or starts one.
Carry-forward proves Tasks in the order the Run integrated them. Project Config
is committed when the authorization names it and otherwise fails the Task
aloud, and a timed-out profile proof is retried once and called temporary.

### Cleanup after a squash merge

After a Spec's pull request is squash-merged, its Runs are proven against the
merged head and released: the delivery owner does it right after the merge, and
`reconcile --apply` covers merges made outside the queue by reading the queue's
merge record. Legacy Runs are keyed from their Run Worktree, carry-forward
staging worktrees are owned and swept, and nested worktrees are protected.

### Operator surfaces that say what is true

Read-only commands refuse a Run Database of another schema with the exact
remedy, and `roundfix migrate` performs the upgrade serially. A help token
means help only where it is an argument. `GovernedPath` covers
`skills/_ownership.yml`, and the repository gate runs the `repocontract`
contract tests.

### Baseline follow-ups

The incremental verification tier is a published Baseline decision, so adopter
Specs stop hand-writing a waiver. The generated docs-layout rule names
`roundfix archive --qa-override`, the skills lock is read after the fetch, and a
blocked reconcile honours the JSON and exit-code contract.

### Repository

The project Run budget is four hours. The last portfolio Specs were retired and
their remaining features carried to the backlog.

## [0.17.0] - 2026-09-25

### A delivery loop that outlives the session

`roundfix deliver start|status|resume|stop` advances a durable queue of Specs
from Run to squash merge — Run, pre-PR review bound to the head, archive on the
branch, repository gate, push, pull request, checks, merge — without a chat
session driving it. The queue lives in the Run Database, so a lost terminal or a
reboot costs nothing: `resume` reconciles every recorded push, pull request and
merge against what GitHub and Git actually show before retrying, so a lost
acknowledgement never opens a second pull request or merges twice.

Each item runs in its own linked worktree created from the refreshed default
branch. Every per-item action happens there, so your checkout is never switched,
reset, cleaned or required to be clean. A blocked item parks with its reason and
the queue continues; checks that have not reported yet are awaited; only the
reviewed head is pushed, from the item's own untracked branch, and publication
requires `push`, `pull_request` and `merge` in the Spec's authorization.

### A verify that runs what changed

`make verify-changed` runs format, vet and build over the whole tree and only
the test sets a change can affect — the core set, the Baseline set, or both —
failing safe to both on any doubt. Pull request CI and the Daemon's repository
gate use it; pushes to `main` keep the complete `make verify`. Documentation and
root Markdown changes run both sets, because tests read them.

### A review that reaches a verdict

`roundfix review` classifies the reviewer's answer by substance: a pass requires
the whole answer to be the no-findings verdict, tolerant of case, punctuation and
emphasis, and anything beside it blocks. The raw answer is kept at `answerPath`.
The `claude` provider now runs, and a review of a Spec's delivery carries that
Spec's decisions and TechSpec so the reviewer can judge the implementation
against them.

### Verification that names every failure

A Task may declare `verification: independent` to run every Verification command
past a failure and hand each one to its single repair turn. A Task named in the
Spec's frozen authorization (`precondition_repairs`) may enter while the
repository gate is red, and settles only when that gate passes again. Requested
full access is proven during profile readiness and refused before a Run when the
runtime cannot honour it; a degraded policy is printed.

### One repository, one identity

A repository keeps one identity across all its worktrees, recorded on every Run,
so Runs started from linked worktrees are listed, reconciled and settled from
the main checkout even after the worktree is removed. `reconcile --apply` refuses
a cleanup candidate it cannot prove instead of crashing.

### A measured Run ceiling

`runs.max_active` in User Config (default 3) bounds Active Implement Runs across
every repository on the machine; `implement` refuses at the ceiling, naming the
Runs that hold it. Project Config cannot raise it.

### Archive override, claimed ordinals and one settlement table

`roundfix archive <slug> --qa-override --approval <source> --reason <text>`
archives a Spec whose QA failed or never ran on maintainer authority, stamping
exactly what was waived. Spec check refuses an ADR number claimed twice
(`SC-ORDINAL-CLAIMED`). The QA gate, archive and Roundfix skills share one
settlement table, and the task-writing skill documents every Task declaration.

### Knowledge that closes cleanly

Review artifacts retire on recorded evidence (`outcome.md`) instead of local Git
ancestry (ADR-0163 supersedes ADR-0123), archived Findings may close with a
reason and evidence, terminal Backlog entries retire, and Secondbrain capture
names who publishes an entry.

### Baseline decisions and skill regeneration

Changing the HTTP mode keeps the rest of the decision; Greenfield refuses early
when managed source needs Preservation; skill regeneration declares its outputs;
and `roundfix baseline skills reconcile` removes obsolete `skills-lock.json`
entries only on proven absence at a pinned revision.

### Fixes

- Reconciliation reads evidence when a squash-merged target branch is gone.
- A QA Report and its archived copy are recognised as the same report only when
  their content is identical.
- `roundfix init` and `roundfix setup` write a Project Config template without
  User-only keys.
- Known limits carried to follow-up work are recorded in each archived PRD.

## [0.16.0] - 2026-09-23

### The workflow runs its own pre-PR review

Roundfix could say which reviewer a repository wanted and could not ask one
anything: the resolved policy was read by `doctor` and by nothing else. The
review that guards a candidate was performed by whoever happened to be driving,
recorded nowhere the workflow could read, and bound to no particular commit.

`roundfix review [--base <ref>]` computes the candidate diff, hands it to a
read-only reviewer session, and records the outcome against the exact base and
head it examined. It exits 0 on an explicit clean answer, 1 on findings, and 2
when the selected mode is blocked.

What blocks is the substance. A runtime failure, a timeout, a transport
anomaly, empty output, output it cannot classify, and a provider this release
does not execute each block with the reason named. None of them falls back to
another provider, and none becomes a configured omission. A fallback activates
only for a selection that failed to start before the prompt was sent, because a
failure after the prompt is a failure of the review and the next selection
cannot answer for it.

Explicit `none` performs no reviewer call and no readiness probe. It records a
configured omission and exits zero — a decision, not a failure. `claude` and
`coderabbit` remain valid policy values that this release refuses to execute,
by name, rather than reviewing nothing in silence.

### A supersession the archive can see

A Spec whose content another Spec delivered had no way to leave the active
queue. Archive proves a Spec finished by reading completed Tasks and a passing
gate, and a Spec that was never decomposed can have neither.

`roundfix supersede --spec <slug> --by <slug> --reason <text>` records that as
an amendment with its own frontmatter, leaving the superseded Spec's own
documents untouched so intent and outcome can both be read. Archive accepts
that record in place of the evidence such a Spec cannot produce, and keeps every
other precondition. An unknown superseding Spec, a self-supersession and a
second supersession are refused.

### One declared-acceptance policy

Whether the newest QA Report let a Spec proceed was decided in three places that
disagreed, and the strictest copy ran first: a Spec whose QA legitimately ended
`partial` could not settle its gate, so it never reached the archive that would
have accepted it.

One exported decision now states the rule, and every path that acts on it
reaches the same decision — archive, the Daemon's gate settlement, and `settle`.
A `partial` whose blocked rows are declared unreachable settles the terminal
`qa` Task instead of failing it. A `pass` carrying an environment-blocked row
stays accepted, as it always was.

The rendered QA Verification command deliberately stops deciding. It proves a
newest report exists and its verdict is readable, because reaching the decision
from a rendered command would require whichever binary happened to be installed.

## [0.15.0] - 2026-09-19

### A Profile can declare both verification tiers

A Profile could name only one verification command, yet two shipped clauses ask
an Agent to run a fast, incremental check after its own slice and leave the
complete gate to CI. The value those clauses named did not exist.

`standard-typescript-monorepo` now declares `verification.incremental` alongside
`verification.gate`, and the reader exposes both independently, each with its own
source. Neither is derived from the other: changing one leaves the other exactly
as it was, and a repository's explicit choice stays distinguishable from a
catalog default. A Profile that declares no incremental tier reports it missing,
never as an empty string and never as the gate's value.

Publishing the decision into the generated guides is not part of this release;
an Agent still reads only the complete gate there.

### A settled QA gate can be reopened

A terminal QA Task that settles `completed` records a verdict about the Task
Graph as it stood. When a Task below it stopped being completed, the loader
correctly reported the verdict invalidated — and nothing resolved it. Every
command that loads the graph refused, and the only escape was to edit the QA
Task's status by hand, which left no record that a verdict had been invalidated.

`roundfix reopen --spec <slug>` is that missing operation. It proves staleness
through the loader's own predicate rather than re-deriving it, so it can only
undo a state the tooling itself calls invalid. It refuses a gate that is not
settled, refuses a gate that is not stale, refuses a Spec value that is not a
single directory name, and refuses while a Run is active through a read-only
check of the Run Database.

What it preserves matters as much as what it changes. The QA Report is never
opened for writing, the QA Task keeps its prior Result, and the invalidation is
recorded beside it with the date, the report path and the dependency ids that
made the verdict stale.

### A gate that runs the analyzer

`go vet` joined the Verification composition, with a negative control that
demonstrates the gate can refuse a diagnostic regression rather than merely
asserting that it runs.

### A planner that reads both tag spellings

The Release Plan Command accepts a stable tag written with or without the `v`
prefix and selects the highest reachable version across both. When that version
exists under both spellings it refuses in preflight and names the selector that
resolves it, rather than letting ref creation order decide. A proposal keeps the
spelling of the tag it was selected from.

## [0.14.1] - 2026-09-18

The 0.14.0 tag was created but never published: its release run stopped at the
verification gate, before the Publication Preflight, so no npm package and no
GitHub Release exist for that version. This release carries the same content
with two tests repaired; install 0.14.1 wherever 0.14.0 is named.

### Fixed

- **Run Budget tests that do not race the machine they run on.** Both cases
  shipped with the budget-bounded Run gave the Run a budget of a few hundred
  milliseconds and expected work to have started before it expired. Worktree
  setup does real Git work first, and the budget now bounds that setup too, so a
  loaded machine spent the whole budget before any Task or integration began.
  The daemon case now proves an already-spent budget at the first checkpoint and
  keeps a generous margin for the running-Task case; the command case captures
  the deadline integration receives instead of waiting for it to arrive. No
  product behavior changed.

## [0.14.0] - 2026-09-18

Five slices carved out of the authoring queue's portfolio Specs, each one a rule
the repository already believed and nothing enforced.

### Added

- **A Spec traces the promises it makes.** Success Metrics and API Contracts are
  declared as numbered items, or as an explicit `None.` with the reason none
  applies, and each declared unit reaches a consuming Task the way user stories
  already did. Two coined diagnostics report an undeclared section — `gap`,
  because the check locates an absence it cannot settle — while a declared
  promise nobody names stays an `error`, because both sides are located.
  ADR-0156.
- **A repository says who reviews before the Pull Request.**
  `pre_pr_review.provider` accepts `codex`, `claude`, `coderabbit` or `none`,
  resolved Project Config over User Config over the built-in `codex`. An absent
  section inherits; it never means `none`. An unsupported value, or one written
  empty, fails the load naming the supported set. `roundfix doctor` reports the
  resolved provider and the layer that supplied it, and invokes nothing.
- **A Run stops when its budget is spent.** With the budget enabled, an Implement
  Run is bounded by `budget.max_run_duration`, which until now only the Round
  watch loop enforced. The bounded Run ends through the cancellation the Stop
  Command already proves, settles `BudgetExceeded` with a reason naming the
  maximum and the elapsed time, and keeps its Worktree and Branch. Task
  Carry-Forward accepts that outcome beside `Stopped` and `Unresolved`, under
  the proof requirements it already applied. ADR-0158.

### Fixed

- **A commit that carries the work and nothing else.** The stageable filter
  refused every executable regular file, so a Task that edited a tracked Git hook
  lost the change at the commit boundary; a path Git tracks is now work output
  whatever its mode, and an untracked executable stays refused. A refusal gained
  two classes: a path that is absent or lives outside the repository is refused
  by design and stays advisory, while a path that exists and was not staged is a
  lost output, and the Task no longer settles completed on it. The QA Report
  commit now measures the repository Verification's own window and excludes what
  the verifier wrote. ADR-0157.
- **An absent ref is named absent.** Reconciliation counted candidate refs and
  refused when the count was not one, so a branch that no longer exists was
  reported as an ambiguous short ref — and one absent target branch refused every
  candidate in its set. Absence and ambiguity are now different answers, and a
  set whose target branch is gone preserves each candidate with a reason naming
  it. On the machine that produced the observation, reconciliation went from
  classifying nothing to classifying every candidate.

## [0.13.1] - 2026-09-17

The 0.13.0 tag was created but never published. Its release run stopped at the
verification gate, before the Publication Preflight, so no npm package and no
GitHub Release exist for that version. This release carries the same content
with the gate repaired; install 0.13.1 wherever 0.13.0 is named.

### Fixed

- **The release gate reads the history its tests need.** The release job checked
  out shallowly and ran the same suite as CI, where two contracts resolve
  retained `main` ancestors by SHA. Neither object exists in a shallow clone, so
  the gate failed with `fatal: not a tree object` at a tree whose suite is
  green. The release checkout now fetches complete history, as `ci-verify`
  already did for the same reason.

## [0.13.0] - 2026-09-16

A Spec now carries the authority it was granted, and its QA gate covers exactly
what the Spec declared. Both were prose before: the grant lived wherever the
author put it, and the gate audited whatever it could imagine from the PRD.

### Added

- **A Spec carries its authority.** `_authorization.md` lives inside the Spec
  directory and states, per path, what is approved and what is only proposed.
  The reader resolves it from the configured Spec Root instead of assembling a
  constant path, so a Spec Root outside the code repository is readable, and a
  malformed frontmatter delimiter no longer yields a grant where it should
  refuse. Executing authored Verification now has a stated source-trust
  boundary.
- **The QA gate covers what the Spec declares.** Each numbered `qa` Task
  Requirement that begins with `MUST verify` or `MUST run` is a coverage source.
  Every matrix row names in its provenance which source it covers, every source
  appears in some row, and no row covers anything else. Five sources no
  declaration can waive: outside evidence, the Pull Request, the repository
  Verification, unreachable Acceptance, and the frontend sweep. A finding blocks
  only the rows that depend on it. ADR-0155 records the decision.
- **The Daemon runs the repository Verification.** It runs in the QA gate step,
  before the Agent turn and outside the Agent's sandbox, where process-table
  reads and network access are denied. A pass is stated as fact in the gate
  prompt. A failure, or an outcome that could not be observed, becomes a
  Precondition Refusal that withholds the Agent with verdict `fail` and names
  the command, its exit status or cause, and its diagnostics path.
- **A researched decision, or a recorded limitation.** The distributed baseline
  requires consulting the local Secondbrain *and* external sources before a
  product, design or architecture decision and before authoring an Idea, PRD or
  TechSpec. An unavailable source must be recorded as an attempted consultation
  with its limitation rather than silently omitted, and an external research
  tool may not be used to discover local repository behavior.

### Changed

- **Work branches express purpose.** The branch prefix pattern uses `<type>/`
  replaced by the work's purpose, never the literal token, and a legacy personal
  prefix is revised through Baseline instead of overriding the rule. Run and
  Task branches keep their separate Roundfix-owned namespace.
- **A question asked through the tool the session actually has.** Structured
  user interaction names the tool exposed and permitted in the current runtime
  instead of assuming one exists.

### Fixed

- **A failed gate accepts its repair.** Authoring a corrective Task under a QA
  gate that had already settled made the Task Graph refuse to load, so the
  Supervisor could neither check the Spec nor dispatch the repair. The gate that
  found the defect was the reason the defect could not be fixed.
- **A governed deletion the gate can see.** Governed-mutation classification
  compared only paths that appeared after the Agent turn, so removing a Governed
  Path was invisible and a rename read as a deletion plus an unrelated addition.
  Classification now compares both directions, the changed-path reader carries a
  rename's source path, and the commit stage no longer fails with `pathspec did
  not match any files` when staging a `git mv`.
- **A suite that passes where it runs.** The repository Verification passed in
  CI and failed on a maintainer's macOS machine at the same tree, which blocked
  every Spec's QA gate there. The ACPX fixtures link the test binary with
  symlinks instead of churning hard links, the Task-cycle waits follow the
  test's own deadline instead of a fixed two seconds, the historical audit
  subtest uses a controlled fixture and skips unless unreachable objects
  survive, and the Daemon fixture carries the committer identity its seed copy
  no longer inherited.
- **Verification survives the documentation cleanup.** Fixtures and the
  regeneration reader still consumed workflow document paths that the cleanup
  removed.

## [0.12.0] - 2026-09-02

Raising Task Worktree concurrency made three latent failures visible at once, and
all three cost whole Runs of finished Agent work. Concurrency was configured as a
number and verified as nothing; the safety is now a property the graph proves
before it dispatches.

### Added

- **Wave collision detection.** Before a Wave dispatches, `implement` reports
  when two Tasks in it are known to touch the same file, naming both Tasks, the
  paths, and where each touch was learned. Tasks the graph declared independent
  edited the same file and died at integration, which never appeared while Tasks
  ran one at a time — every Agent Session in the Wave paid for it. Evidence comes
  from three sources: paths named in a Task's Verification commands, paths in its
  declared Context, and the paths its newest prior-Run settlement commit changed.
  The rule refuses rather than serializing, and only where a Wave can form: a Run
  at Task Capacity 1 starts each Task from the previous one's integrated result,
  so the stale base this catches cannot occur.
- **A bootstrap failure that does not lie.** A bootstrap that fails after
  completing its work now reports that state distinctly from one that failed
  before starting, so a maintainer is not told nothing happened when everything
  did.

### Changed

- **Serialized worktree bootstrap.** Bootstrap is serialized across sibling Task
  Worktrees even when the Tasks themselves run in parallel. Siblings bootstrapped
  against one shared Git directory and collided on its lock, reporting failure
  after having done every byte of the work.
- **A worktree error in Roundfix's own words.** A Task Worktree that cannot be
  created names the Run, the Task, and the concurrency level, and carries the
  underlying filesystem error as evidence rather than as the message.

## [0.11.0] - 2026-09-01

The QA gate stops charging for its own shape. Of 201 failed Tasks measured
across five repositories, 123 were the gate returning a verdict rather than code
breaking.

### Added

- **Roundfix owns the QA Task's Verification.** It was hand-authored over a
  verdict the Daemon already derived, and in one measured case that produced a
  gate which passed itself having failed. The derived command resolves the
  newest report by parsed date and sequence rather than by lexicographic sort,
  is rendered into the Task file so a reader still sees what runs, and an
  authored one is refused by name rather than silently replaced.

- **A finding blocks the rows it names**, not the whole matrix. One governance
  finding blocked fifteen of nineteen rows in the measured round, so a full
  Agent Session reported signal about governance and nothing about function. A
  finding that names every row still blocks every row; what goes away is the
  implicit cascade. Withholding is untouched: a blocking machine fact before a
  matrix exists still withholds the Agent Session.

- **The citation parser reads the forms Specs are written in** — a conjunction
  as a list separator in either repository language, and a decision number
  without its `ADR-` prefix on an obligations line — and names the recognised
  form when a citation still fails.

- **Characterization meets the real boundary during authoring.** A Spec crossing
  an adapter, contract, or database authors a Task that records what the real
  thing does, listed in the dependent Task's `needs` so execution waves respect
  it. The Task names its target, reads rather than writes or uses an isolated
  instance it creates and removes, scopes its credentials, honours cancellation,
  and authorizes any write specifically. Its Verification asserts the record,
  never the boundary: the Daemon runs declared Verification commands verbatim,
  twice, including before any work exists.

- **The Pull Request row carries the equivalent-evidence path by default.** The
  row is unreachable by construction, and one Spec paid six of its eight gate
  executions for it alone. The gate now enumerates the controls it must find
  equivalent evidence for — approval, checks and status, unresolved review
  threads, Merge-Ready acceptance, and review-artifact ancestry — and a control
  left unanswered keeps the row blocked.

### Fixed

- **The Spec path in the derived command is a single shell word.** It reached
  that command from a directory name rather than a validated identifier, and ran
  under `sh -c`, so a slug carrying a separator, a quote, or a substitution
  would have changed which command runs.

- **A malformed report is not a candidate.** The derived command sorted a report
  whose name does not parse last rather than excluding it, which held only while
  a well-formed report existed beside it; alone, the malformed one was selected
  and its verdict read.

- **A four-digit year is no longer read as a decision number.** The obligations
  row accepted every four-digit token, so prose such as `granted 2026` cited
  ADR-2026 and suppressed `SC-ADR-UNLISTED` — the checker reporting more
  coverage than it performed. Decision numbers are zero-padded; years are not.

## [0.10.0] - 2026-08-31

A clean check no longer reports more coverage than it performed, and a QA
Report names the Roundfix that produced it.

### Added

- **The authoring skills reach the Verification prober.** `--run-verification`
  appeared zero times across every shipped skill, so an author following the
  guidance ran the form of the Spec Consistency Check that never executes the
  authored Verification commands, and a command that cannot fail survived to a
  Run. The three skills that run before the work — `write-prd`,
  `write-techspec`, `write-tasks` — now name the probing form.

  The terminal QA gate deliberately does not. The probe asks whether a command
  already passes before its work exists, and the gate runs after every Task is
  complete, where that question has no true answer and every completed command
  reports vacuous. Measured while delivering this change: applied uniformly, it
  refused the gate with five of six Tasks reported vacuous, and would have
  refused every finished graph in the repository.

- **A clean verdict states its own coverage.** `No findings.` now carries
  whether the authored Verification commands ran, on the verdict line rather
  than in a trailing note printed after the skipped-detector list — past where a
  reader stops. Commands the probe could not execute are counted and named
  separately from those it ran.

- **A QA Report records its Auditing Binary.** The report carries the version
  and build identity of the Roundfix that produced the verdict, distinct from
  the commit of the tree it audited, so a finding can be attributed to a named
  auditor. Staleness is reported beside it as `current`, `stale`, or `unknown`,
  with the reason that answered.

  Age is resolved from commit ancestry for a stamped build and from the tree's
  declared version otherwise, and only when the audited tree is the repository
  the binary was built from. Auditing an adopting repository answers `unknown`
  by design: a Roundfix build commit is not an object in that tree, and
  comparing it against history it never belonged to would be worse than saying
  nothing. Nothing branches on staleness — the condition is recorded, never
  enforced.

### Fixed

- **Every QA Report producer records the auditor**, not only the
  precondition-refusal writer. The Daemon's report materialization and the
  gate's own template both carry the keys, so the ordinary report a maintainer
  reads names its auditor instead of leaving the gate to fill it by hand.

- **The staleness field has one shape.** Some reasons prefixed their own state
  and some did not, and both writers discarded the state, so the same condition
  was recorded as `stale: commit ancestry: ...` in one report and
  `commit ancestry: ...` in another. One composition now owns the field.

- **A version is read only from a manifest that identifies itself.** The tree
  version was resolved by file path alone, so any repository carrying a file at
  that path would have had its version compared against the running binary,
  reporting an age about an unrelated package.

## [0.9.0] - 2026-08-30

Work a Run already proved is no longer executed a second time to reach the same
result.

### Added

- **Task Carry-Forward reaches an Unresolved Run.**
  `roundfix reconcile <run-id> --carry-forward` accepts a Run whose outcome is
  `Unresolved`, not only `Stopped`. Every proof is unchanged: a passing
  Verification verdict, exactly one settlement commit, declared inputs unmoved,
  a clean checkout, and a repository-local Specs Root. A Run with any other
  terminal outcome is refused by a message naming the outcome it has and the
  outcomes the act accepts. Measured origin: three Runs of one Spec in this
  repository settled seven Tasks that an earlier Run had already completed and
  verified.

- **`implement` refuses to re-execute proved work.** Before creating a Run, the
  Preflight inspects the Spec's prior terminal Runs. When one of them would
  carry its complete set forward, the command refuses with no Run, no Agent
  Session, and no Git or Run Database state, naming the Run, the Tasks it would
  recover, and the exact recovery command. When stranded work exists but cannot
  be carried, it reports that and proceeds; the check saves Agent turns and
  never becomes a new way for the loop to stop.

- **The glossary carries Task Carry-Forward**, a term the product had performed
  since 0.4.0 without naming, and the Reconcile Command entry now describes all
  three of its mutation switches instead of claiming `--apply` is the only one.

### Fixed

- **Declared inputs are proved against the staged carries, not the raw
  checkout.** In any serial graph where one Task edits a shared declared input —
  a glossary, a TechSpec — every later Task reported that input as moved and the
  whole set refused, because the checkout had not received the earlier Tasks
  yet. Candidates are now compared against the accumulating staged state, which
  is what each Task was validated against. This strengthens the proof: an input
  that moved for any other reason still refuses. Without it, carry-forward could
  not serve the Specs most likely to need it.

- **A vanished PID no longer fails process enumeration on Linux.** The scan
  skipped a process that exited mid-scan only on `ENOENT`, while procfs also
  answers `ESRCH` while a task is being reaped, so an ordinary exit could fail
  the whole enumeration — the path Force Stop and the readiness diagnostic both
  use. The macOS implementation already treated `ESRCH` that way, so the two
  platforms disagreed about what a vanished PID is.

- **Only a proven cherry-pick conflict refuses a carried Task.** A bad object, a
  broken index, or a cancelled context also make `git cherry-pick` exit
  non-zero, and none of them is the Task's work refusing. Unmerged paths now
  decide, and the refusal names them.

## [0.8.0] - 2026-08-27

An Implement Run can now be bounded by when it may start, so an autonomous
session left running overnight stops opening new work at an hour you choose.

### Added

- **A Run Window the Preflight owns.** `roundfix window <set|show|clear>`
  stores a repository-scoped cutoff in the Run Database. An `HH:MM` argument
  resolves to the next occurrence of that time, so `07:00` asked at `23:00`
  means tomorrow morning rather than a cutoff sixteen hours in the past.
  Re-setting an existing window without `--force` never moves a standing
  cutoff, so a second invocation cannot silently extend the night.

- **A passed cutoff refuses `implement` from the Preflight.** The refusal
  happens before any Run exists: no Run row, no Run Worktree, no Agent Session,
  no Git mutation. It names both instants literally — the cutoff and the
  current time — and its next action names the force-set and clear commands.
  The window governs when a Run may start and never when one must finish: a Run
  created before the cutoff continues to its own terminal outcome.

- **A Run that may cross the window says so.** When `budget.max_run_duration`
  reaches past the cutoff, the Preflight reports that the Run may run past it
  and creates the Run anyway. The two time bounds now explain each other where
  each is configured.

### Changed

- **The Run Database is at schema 13.** The migration runs on the first
  operational command (`resolve`, `watch`, or `implement`) and adds the Run
  Window's storage. The database is machine-wide, so a binary older than this
  release will refuse to open a database this one has migrated, with a
  deterministic diagnostic naming both schema versions. Upgrade every
  installation on a machine together.

## [0.7.0] - 2026-08-26

A Run whose verified work meets a refusing commit hook no longer dies losing
it, and a gate that refuses at its own precondition no longer poisons every
later run of the same Spec.

### Added

- **A hook refusal is a classified, recoverable state.** When the repository's
  commit hook refuses after the authoritative Verification passed, the Daemon
  classifies it `hook_refused` — by the hook's own output when it names itself,
  and by a structural signal from the resolved hooks directory when it prints
  only its finding, which is the husky/lint-staged shape that used to die as a
  bare git error. The Task stays `completed`, the work stays staged, and the
  Run names the recovery command. The invariant that a commit hook must never
  be stricter than the authoritative Verification ships in the Baseline and
  renders into every adopting repository. Measured origin: three Runs of one
  Spec died this way in a fleet repository, each with correct, verified work
  recovered by hand.

- **Settle recovers completed-but-uncommitted work.** `settle` accepts a Task
  that is `completed` while a surface still holds its work uncommitted — the
  exact state a hook refusal leaves. It resolves the surface in priority order,
  re-runs the Task's Verification verbatim in place with no Agent turn, stages
  the whole surface including deletions and renames, commits with the standard
  Task message, and integrates. A failing re-run stops with the surface
  untouched.

- **A refused gate writes its refusal once.** A QA gate stopped at a
  precondition writes a report its own contract accepts: one terminal
  `blocked | precondition` row carrying the refusing check and its reason,
  instead of an empty Results table that blocked every later run until someone
  deleted evidence. Wired end to end — the Daemon's mechanical stage and the
  qa-gate skill — and proven by running the stage over the refusal writer's own
  bytes. Measured origin: two Specs deadlocked this way on 2026-08-12/14, and a
  third reproduced it live during this release's own QA.

- **The mechanical stage reads the newest report only, and only its Results
  table.** A superseded refusal cannot block the run that supersedes it, and a
  comparison table a gate writes in its prose as evidence is no longer parsed
  as result rows — three prose cells each became a separate blocker in the
  measured case.

- **Archival lifecycles are Baseline rules.** The active documentation
  directories hold live work only: findings that are done or deferred archive
  to `docs/history/findings/` through Rollup absorption with an `absorbed_by`
  license; backlog entries in any status other than `open` or `promoted`
  archive with no license; handoffs archive only on the user's explicit
  confirmation, and all together. A Rollup that licenses archived members must
  itself stay active — moving one unresolved 261 licenses in the measured
  sweep.

### Changed

- **The ADR set is consolidated.** Twelve new records (ADR-0138 through
  ADR-0149) each absorb two or three same-subject decisions; the 25 superseded
  members carry `superseded_by` and live under `docs/history/adr/`, and every
  external citation follows its consolidation. 133 active records became 120.

- **One gap-promotion rule.** The Spec Consistency Check's gap promotion is
  exported and shared, so the Daemon's gate precondition and
  `roundfix spec check --strict` cannot drift apart — the refusal names that
  command, so they must agree.

## [0.6.0] - 2026-08-14

Retired documentation gets one home, and a repository still on the old layout
reaches the new one by running Roundfix rather than by moving files by hand.

### Added

- **One history root.** `docs/history/` holds every retired family — specs,
  findings, decision records, declined intent, and Review Artifacts. Before
  this, retired material sat inside the active directories it was retired from,
  one archive folder per tree, so history and live work shared a parent and
  excluding history meant knowing each tree separately. The resolver stays the
  single place that knows where a family lives, so no consumer carries a path of
  its own. See ADR-0120.

- **The Baseline migrates a repository it finds on an older layout.** Running it
  detects retired material wherever a previous layout put it and moves it into
  the new root. Relocations enter the Plan as an ordered ledger of source,
  destination, and content identity, carrying no bytes — a plan's size tracks
  the change it makes rather than the history it moves. They apply inside the
  existing transaction, verify each destination against its recorded identity,
  and roll back completely. See ADR-0121.

  Proven against a repository this work did not build: a disposable clone of an
  adopted repository with 413 archived files and 12.4 MiB migrated with its
  bytes intact and its second run reporting nothing left to do.

- **Review Artifacts become a retired family.** A review whose Spec is known
  already travelled with that Spec; the orphan case — a pull request with no
  owning Spec — now has a terminal home. Which orphan is finished is decided by
  local Git reachability, never by the hosting provider, because the migration
  must run offline. A head the repository cannot decide stays live: keeping a
  finished artifact costs a directory, while retiring a live one breaks the
  Round still running. See ADR-0123.

### Fixed

- **A collision no longer passes silently.** A relocation whose destination is
  occupied is refused by name, its siblings still move, the run does not report
  success, and the next run stops calling a repository with a pending migration
  current.

- **A retired decision is not a pending one.** The layout guide treats
  `proposed`, `rejected`, `deprecated` and `superseded` alike as inactive, which
  is right for whether a decision is in force and wrong as a retirement rule.
  Only the last three retire a record; a proposal stays where an author can find
  it. See ADR-0122.

- **Review never reads history.** The exclusion is path-anchored, which also
  closes a hole the previous prefix match never covered: a review directory
  inside an active Spec was not excluded at all.

## [0.4.0] - 2026-08-06

This release closes a gate that failed open, and then makes the loop that
depends on it able to run unattended.

### Fixed

- **A green check is no longer read as a review.** When CodeRabbit declines to
  review — a rate limit, a path-filter skip — it publishes a check whose
  conclusion is **success**, deliberately, so the block does not prevent a
  merge. Roundfix read that check, fell through to the settled path, and
  recorded the head as `verified`. Pull Request #107 merged 125 files and
  +5,621 lines with no review at all because of it.

  `verified` now requires positive evidence that a review ran. A refusal
  resolves `skipped` with the source's own reason, read from the authoritative
  comment rather than the conclusion, and recognised by class so a shape nobody
  has seen yet cannot approve a merge. Anything unrecognised resolves
  `pending`. The default is inverted rather than the refusal list extended: a
  list fixes today's shape and leaves tomorrow's open.

- **The Run Database waits 30s for a held lock**, up from 5s. The database is
  machine-wide, so concurrent Runs, a following event stream, and a `runs list`
  all contend on it. At 5s an Agent Batch died twice writing its completion
  event — an infrastructure failure with no work defect that failed the Task
  and cost a recovery Run each time.

- **A Review Run validates its target before acting.** `watch --pr N` named the
  Pull Request and resolved the branch from the checkout, and nothing checked
  that the two agreed. Preflight now compares them and refuses with both
  branches and both revisions named, creating no Run. A checkout that moves
  mid-Run reaches a terminal interruption distinct from `Failed`, with its
  Review Issues left unsettled — because a re-run is right for an environmental
  stop and wrong for a genuine failure.

### Added

- **Roundfix asks for the review.** With automatic review disabled, nothing
  started one and `watch --until-clean` waited for evidence nobody requested.
  After a Round's Final Push, `watch` and `resolve` now publish one review
  request for the pushed head, idempotent per head SHA through a marker in the
  comment body. `fetch` publishes none. Preflight refuses a configuration pair
  that would strand a Run or buy two reviews per Round.

- **`roundfix gc compact`** previews bytes before, reclaimable, and projected
  after, then compacts behind three guards: an Active Run, another writer, and
  insufficient temporary capacity each refuse by name. Compaction is explicit
  and never a side effect of a retention sweep. Retention deleted rows and
  nothing returned the pages; the database had reached 1.4 GB with its journal
  already pruned.

- **`roundfix gc sanitize`** discovers every Artifact Root from durable Run
  metadata rather than the current repository alone, classifies each one, and
  removes only directories proven eligible or absent. Review Artifacts and
  every ambiguous path are preserved with the reason.

- **`roundfix storage report`** is read-only, takes no flags, and groups
  measured bytes and row counts by repository, state, table, and Artifact Root.

- **Four Spec Consistency Check rules** refuse at authoring time what used to
  be advice: a Verification that cannot fail when no work was done, mutually
  unsatisfiable requirements, a rehearsal Task that declares no cases, and a
  loop order that diverges between the places stating it.

- **`docs/backlog/`** gives typed intent a home — work that is not yet a Spec
  and not a dated finding, with a frontmatter contract and a stated boundary
  against findings.

### Changed

- **Skill compatibility is a declared minimum, not a content digest.** Editing
  an owned skill no longer changes what the binary claims about it, and no
  regeneration step follows. A version at or above the minimum satisfies; below
  blocks naming the skill, the minimum, the version found, and the upgrade
  path; unversioned or unresolvable stays its own state and an unreachable
  source is never reported as a missing skill. Third-party skills are never
  held to a version Roundfix invented for them. This resolves the known issue
  recorded in 0.3.1.

- **The loop states one order, once.** Implement the graph including its
  authored gate, archive, open the Pull Request, watch until Clean, merge. The
  case that motivated reordering — a Spec whose acceptance observes its own
  Pull Request — is absorbed by environment-blocked rows carrying equivalent
  evidence.

## [0.3.1] - 2026-08-03

Version 0.3.1 supersedes the 0.0.3 tag, which never published: its release
failed on the npm dist-tag and no coordinate reached the registry. The
platform packages already carried 0.3.0 from an earlier versioning era, so
0.3.1 is the first version above every published coordinate and the first
consistent release across the launcher and all five platform packages.
Everything the unpublished 0.0.3 section described ships here for the first
time, together with the work that followed it.

### Known issues

- Skill content is pinned by digest into the binary, so editing a shipped
  skill changes what Roundfix claims about itself. Compatibility becomes a
  per-skill declared minimum version in a later release; until then, keep
  skill edits and binary releases together.

### Breaking

- **Removed the `--qa` parameter from the Implement Command.** The QA gate is
  now authored into a Spec's Task Graph as a terminal `qa` Task, declared at
  decomposition with `qa: task_NN` in the manifest — or declined once with
  `qa: declined` and a reason. What runs is what the graph says. Passing
  `--qa` is an unknown-flag error whose message names the contract. Task
  Graphs authored before this contract keep working unchanged, and appending
  work after a gate has reported now invalidates that result at the next
  load, naming the inserted Tasks instead of quietly starting a second cycle.
  Interactive Input no longer asks about QA.

### Performance

- Cut the implementation loop's verification cost by 97%: an unchanged tree
  now completes the local gate in about 5 seconds against 142. The change was
  structural — code under test takes its environment and working directory as
  arguments instead of mutating the process, which both unblocked parallel
  execution (1 → 479 declarations in the CLI package) and made Go's test
  result cache trustworthy.
- Cut the full fresh suite by roughly a third, and removed work rather than
  coverage: the CLI package compiled the whole project seven times per run
  from empty caches, the coverage harness invoked the toolchain once per
  package instead of once, and eleven packages declared no parallelism at
  all. No test was deleted, skipped, or weakened.
- Reduced git subprocesses in production paths by roughly 13%: object reads
  that spawned one process per file now stream through a single batch
  process, and repository resolution asks its several questions in one
  invocation. Every Run pays these against the user's own repository.

### Added

- Added a Pull Request verification workflow. Until now no workflow ran the
  test suite before a merge — only the release workflow, on a tag push. CI
  forces a fresh run so its verdict never rests on a cache entry from another
  commit, while the local gate lets the cache decide what to re-run.
- Added npm Trusted Publishing: the release workflow authenticates publication
  through GitHub Actions OIDC instead of a long-lived repository token, on a
  Node 24 runtime with an asserted npm floor. A bounded per-coordinate token
  fallback keeps the release set whole while trusted-publisher configuration is
  still unproven, records every coordinate that needed it, and closes when one
  release publishes all six packages without it.
- Added a publication preflight that evaluates the launcher and every platform
  package as one release set after Verification and before cross-compilation.
  It refuses an already-used version, detects a post-unpublish cooldown, names
  the exact blocked coordinate, and reports a registry it could not read as
  undetermined rather than as ineligible — so no package publishes unless every
  coordinate is eligible.
- Added a publish-free rehearsal of that preflight, so the release set can be
  checked against the live registry without cutting a tag.
- Added a read-only capability re-check that resolves no decisions and writes
  nothing, so remediating a blocking Baseline divergence and re-checking is a
  loop rather than a full re-plan.
- Added a fourth outcome to the Baseline divergence prompt — exit without
  writing, print per-divergence remediation, name the re-check command —
  journaled distinctly from a decline, so pausing for repository work is no
  longer recorded as refusing the Baseline.
- Added a five-axis result matrix to Baseline runs: approved postimages,
  semantic retention, profile alignment, repository Verification, and
  idempotence, each reported as verified or not run. Completion language now
  requires verified retention and a passing idempotence check.
- Added an explicit removal declaration to `profiles configure`, so deleting a
  configured category is always intentional.
- Added the autonomous-loop discipline to the Context-Driven Baseline, so an
  adopting repository receives it from `roundfix baseline` rather than from a
  hand-copied block.

### Changed

- `profiles configure` now merges by Agent Work Category instead of replacing
  the whole `profiles` map. Configuring one category leaves every other
  configured category byte-identical, including its Fallback Chain, comments,
  key order, and indentation. A per-category summary — added, replaced,
  removed — renders before any write, so a removal can no longer hide inside
  reformatting churn.
- Executable capability discovery now resolves a bounded symlink chain and
  judges the target without ever executing it. Tools installed through Homebrew
  or Docker Desktop stopped reporting as missing, and a cycle, a broken link,
  and a non-executable target each produce their own diagnostic instead of a
  bare absence.
- Every unsatisfied Baseline divergence now renders the probe it evaluated —
  inspected paths with their states, or the inspected PATH candidate — in text
  as well as machine output, so remediation no longer requires reading catalog
  assets or source. Divergences group by requirement strength, and every
  advisory states that it does not block readiness or apply.
- A Profile or catalog digest change under an unchanged Baseline identifier is
  now an upgrade rather than a refresh: every previous managed Normative Clause
  receives an explicit disposition, or planning exits action-required. A ready
  update plan can no longer carry an empty retention ledger.
- Baseline carrier classification stops warning about the managed artifacts an
  apply just wrote. Only unmanaged nested carriers warn, and a carrier that
  cannot be classified keeps its warning.
- The QA gate is now reachable for a Spec whose acceptance observes its own
  Pull Request, and its verdict semantics distinguish rows blocked by
  environment from rows blocked by a finding.
- A Spec now owns the sources it adopts: `write-prd` moves adopted inbox notes
  and findings into the Spec's own `references/`, and archiving verifies the
  Spec is self-contained.
- Force Stop reads owner identity from the kernel instead of forking `ps`, so
  it survives a host that cannot fork, and an unreadable identity is reported
  distinctly from a proven mismatch.
- The release workflow's GitHub Actions are pinned to the current majors, which
  run on the Node 24 runtime GitHub now requires.

### Fixed

- Fixed `make baseline-digests` refusing the very edit it exists to regenerate.
  A module edit changed a generated guide, which invalidated the derived pin,
  which refused the catalog load, which prevented the refresh — so the
  command's own remediation was the command itself. Regeneration now defers the
  pins it rewrites and re-validates strictly afterwards; every other load stays
  strict.
- Fixed a declined `profiles configure` in a non-interactive context exiting
  zero, so automation can no longer read a refusal as a successful write.
- Fixed a fragment deleting configured profiles by omission. Removal is now a
  declared operation and can never be a side effect of an incomplete file.
- Fixed removal of a profile category disturbing unrelated blank lines and
  comments around its neighbours.
- Fixed the required Repository Skill Set being a fixed list, so a repository
  is no longer asked for skills its stack has no reason to hold.
- Fixed the autonomous loop requesting the QA gate before the surfaces its
  acceptance observes exist.
- Fixed the npm dist-tag being applied implicitly, which failed publication
  when a platform package already carried a higher version than the one being
  released.
- Fixed a Verification command starting after its Run's context was cancelled:
  capacity could be granted in the same instant the cancellation landed, so a
  Run that was tearing down could still spawn one more child process.
- Fixed the detached-child code path mutating process-global state while its
  test ran in parallel.

## [0.0.2] - 2026-07-29

### Added

- Added Adapter Readiness for the Claude ACP Runtime: official
  `@agentclientprotocol/claude-agent-acp` at the pinned minimum, recognized
  legacy lineages that fail with the official install action, and lineage
  proof that never accepts a matching executable name. The Doctor Command
  reports adapter evidence for every runtime the required profiles reference,
  and the Setup Command migrates a stale Claude override the way it already
  migrated Codex.
- Added `make baseline-digests`, one sanctioned command that regenerates every
  derived Baseline digest from its canonical source across both chains — the
  Skill-digest snapshots and the module chain covering the Source Baseline
  manifest, formatter goldens, and catalog fixtures. It names each regenerated
  artifact, reports an explicit no-change result, and describes failures with a
  stable error code, the failing stage, retryability, and a next step.
- Added a repository-green precondition: a Task whose Verification is the
  repository-wide gate now proves the repository is green before any Agent
  Session is created, and settles with a reason distinct from a post-Agent
  Verification failure.
- Added typed Review Source Evidence, the Review Skipped outcome, bounded
  transient retry, unknown Review Issue counts, current-head approval
  evidence, artifact-only evidence inheritance, notification receipts, and the
  Supervisor monitor command in the Detached startup report.
- Added the Reconcile Command for terminal Run Worktrees and Run Branches,
  with proof-based classification and `--apply` as its only mutation switch.
- Added compare-and-set terminal completion, owner-identity proof for Force
  Stop, and registered Agent Session cleanup.
- Added Repository Skill Set readiness to the Doctor Command as a blocking
  check with per-ownership remediation.
- Added the autonomous Spec delivery contract to the Roundfix Skill: the loop
  from branch to merged Pull Request, the rule that QA is requested once when
  the Task Graph closes, and the conditions that stop the loop.

### Changed

- Advertised Agent Model identifiers are opaque when the adapter advertises an
  independent reasoning control, so a bracketed identifier is selectable as
  printed and a context-window annotation is never accepted as a reasoning
  effort. The built-in `frontend` profile moves to the proven
  `claude / opus / xhigh`, and the pinned minimum Codex adapter version rises.
- Task decomposition is decided autonomously from a PRD and TechSpec that
  passed their own gates, escalating only when authority, architecture, or
  blast radius is at stake.
- The repository gate behaves identically inside and outside a sandbox: the Go
  build cache defaults to a repository-local ignored path when unset, and an
  exported value still wins.
- Preflight refusals name the fallback boundary, so an operator learns that
  Fallback Chains activate only after Run creation instead of guessing why a
  configured fallback did not apply.
- Refreshed the upstream-managed skill set.

### Fixed

- Fixed the Daemon staging path so an executable file can no longer reach a
  Task commit, and stopped a bare `go build` from leaving an untracked binary.
- Fixed same-day QA report selection, which ordered names as raw strings and
  therefore returned the day's first report instead of its newest, so a Spec
  that passed on a rerun kept reporting the earlier failure.
- Fixed Settle so it never rewrites a terminal outcome.

## [0.0.1] - 2026-07-25

### Added

- Added the public Context-Driven Baseline workflow for greenfield setup,
  adoption, updates, and Readoption. Humans use one confirmation-gated
  `roundfix baseline` flow; automations use portable `baseline plan` and
  `baseline apply` documents bound to repository preimages and a Plan Digest.
- Added built-in and repository-owned Baseline Profiles, Profile drafts,
  guided Profile adaptation, Repository Capability alignment, and
  `--profile-file` support.
- Added byte-exhaustive instruction segmentation and supervised semantic
  classification so preserved rules can move to their owning agent guides
  without losing source accounting.
- Added generated Instruction Hierarchy, ADR lifecycle, Findings format,
  repository-extension, domain-language, autonomous-work, Secondbrain, and
  local Spec workflow guidance.
- Added typed Project Decisions and Project Constraints for UUID v7
  identifiers, repository-owned HTTP contracts, Better Auth route exceptions,
  and explicit authorization before changing lint, formatting, test-runner, or
  verification configuration.
- Added Agent Selection Profiles with Preferred Selections, ordered Fallback
  Chains, exact ACP capability proof, and the `profiles show`,
  `profiles configure`, and `profiles validate` commands.
- Added read-only Release Plan output for normal semantic-version planning and
  the confirmation-gated `release plan --reset-to v0.0.1` inventory.

### Changed

- Restarted the Roundfix-owned CLI, npm packages, setup generation, Release
  Plan schema, changelog, and distributed skills at version `0.0.1`.
- Kept Build Commit and Build Time as the source-state identity for local
  binaries without changing their semantic version.
- Made the Go CLI the authority for Context-Driven Baseline planning,
  application, recovery, Profile management, skill restoration, and canonical
  asset synchronization; `setup-context-driven` now provides recipes over that
  public API.
- Routed Task, QA, and review work through owned Agent Sessions selected by
  category profiles, with selection attempts and fallback events visible in
  persisted Runs, text output, Attach, and the Live Run View.
- Preferred Claude Opus 5 with `xhigh` reasoning for design, UI, UX, TUI, and
  frontend work, with Codex as the configured fallback.
- Accepted `acpx` `0.12.0` and newer compatible versions without downgrading a
  newer installation.
- Suppressed byte-identical repeated tool summaries in non-interactive console
  output while preserving every Run Event.
- Allowed repository-owned HTTP Contract exceptions to use every standard HTTP
  method instead of restricting all exceptions to `GET` and `POST`.

### Fixed

- Made cooperative Agent Session cancellation and forced-close ordering
  deterministic without changing production grace periods.
- Rejected partial Agent Selection overrides and failed closed when an exact
  runtime, model, and reasoning tuple cannot be proven before Run creation.
- Connected semantic classification to the public interactive Baseline flow,
  including repository-document, repository-rules, managed-entry, and rejected
  dispositions.
- Preserved cumulative Profile removals across adaptation retries and rejected
  drafts that retain Project Decisions after removing their render modules.
- Reused complete persisted Better Auth exceptions, including customized
  scopes and method sets, during Baseline upgrades.
- Detected machine-specific absolute paths in Markdown links and `file://`
  references during source-corpus validation.
- Removed the fixed 256-source ceiling from HTTP route discovery while keeping
  bounded candidate output.
- Kept confirmed Project Decisions and repository rules visible through
  generated guidance, rollback, stale-plan refusal, and Profile changes.

Earlier release sections are intentionally omitted from the restarted
changelog. Git history remains the source for prior implementation history.

[0.11.0]: https://github.com/marcioaltoe/roundfix/releases/tag/v0.11.0
[0.10.0]: https://github.com/marcioaltoe/roundfix/releases/tag/v0.10.0
[0.9.0]: https://github.com/marcioaltoe/roundfix/releases/tag/v0.9.0
[0.8.0]: https://github.com/marcioaltoe/roundfix/releases/tag/v0.8.0
[0.7.0]: https://github.com/marcioaltoe/roundfix/releases/tag/v0.7.0
[0.6.0]: https://github.com/marcioaltoe/roundfix/releases/tag/v0.6.0
[0.4.0]: https://github.com/marcioaltoe/roundfix/releases/tag/v0.4.0
[0.3.1]: https://github.com/marcioaltoe/roundfix/releases/tag/v0.3.1
[0.0.3]: https://github.com/marcioaltoe/roundfix/releases/tag/v0.0.3
[0.0.2]: https://github.com/marcioaltoe/roundfix/releases/tag/v0.0.2
[0.0.1]: https://github.com/marcioaltoe/roundfix/releases/tag/v0.0.1
