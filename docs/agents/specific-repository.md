# Agent instructions

This repository is Roundfix: a local-first Go CLI and daemon that picks up work
items — PR review issues and Spec Task Graphs — resolves them through the user's
selected ACP runtime, and pushes only when nothing unresolved remains. Stdlib
`flag` dispatch and a Bubble Tea v2 TUI.

Project map: `cmd/roundfix/` is the thin CLI entry point; behavior lives in
`internal/...` — `internal/cli/` owns parsing, output, and exit behavior;
`internal/app/` holds app metadata.

## Repository rules

- A code test starts neither `go test` nor `go vet`; the Nested Go Tool rule in `internal/testfixture` enforces it.

- A test builds a binary only through `testfixture.ProductBinary` or `testfixture.FixtureBinary`, once for its test binary; the One Build rule in `internal/testfixture` enforces it.

- A test that rewrites a derived record under its record flag calls `suiteguard.DeclareSanctionedRegeneration` with the exact command that runs it, only while that flag is set and before it writes. The suite guard then exempts only the outputs that an authorization record or an Archive Record in the tree lists for that command ([ADR-0345](../adr/0345-a-derived-record-writer-names-its-command-to-the-suite-guard.md)).

- A test that runs an External Test Tool, a tool outside the Base Test Tools, resolves it with `testfixture.RequireTool`, which skips naming the tool when it is absent; the External Test Tool rule in `internal/testfixture` enforces it.

- `make` uses the Go build cache set with `go env -w GOCACHE` when it is an existing writable directory and never creates it; when that cache is set but unusable, `make` warns once and uses the shared cache below with a 2048 MiB default bound. Otherwise `make` shares `roundfix-go-build-<uid>` under `$TMPDIR` (or `/tmp`), falls back to `$(CURDIR)/.gocache` when it cannot create and write the shared cache, and exports an explicit `GOCACHE` unchanged; a sandboxed Agent sets nothing; before it builds or tests, the top-level `make` holds the cache it chose to the Build Cache Bound with `cmd/gocache-bound` and never clears it (ADR-0370, ADR-0394).

- A test signals a process only through the `*os.Process` of an unreaped child it started or a Proven Signal, and a helper that waits has a Helper Lifeline; the Signal rule and the suite guard enforce both.

- A test never creates a hard link: a test that needs an executable at another path copies it or links it symbolically, so every executable a test may start stays a **Single-Name Test Binary**; the Hard Link rule in `internal/testfixture` enforces it.

- A top-level test in a Parallel Test Package calls `t.Parallel()` as its first statement or carries a `// Sequential: <reason>` comment naming the process-wide state it changes; the Parallel Test Package rule in `internal/testfixture` enforces it.
- Keep the project KISS: prefer the smallest behavior that satisfies the
  documented product contract.
- A test bounds by real time only the budget it asserts; every other wait ends
  on the event its assertion reads or the test deadline. The Real-Time Budget rule
  in `internal/testfixture` holds each test file to a ceiling that only falls.
- **NEVER** copy names, branding, package names, comments, examples, or
  generated artifacts from reference projects into this repository.
- **HARD RULE — repository contracts validate at the pull request boundary**:
  `make verify` excludes the checks whose inputs are the repository itself —
  markdown contracts and the derived-artifact regeneration gates — so an
  ordinary commit does not re-run them. `make verify-changed`, the Verification
  of Runs and of the QA gate, runs format, vet, build, the Repository Contract
  Tests that their Contract Relevance selects, and the coverage record comparison
  at a Task settlement, with no package tests (ADR-0252). `make verify-docs` runs the
  `internal/docscontract` tests, the contracts `repo-test` lists and `roundfix spec
  check`, and it **MUST** pass before any pull request opens. The Full Contract Run,
  `make verify-contracts`, runs every Repository Contract Test whatever its Contract
  Relevance, and CI runs it once in the two contract parts of every pull request ([ADR-0453](../adr/0453-two-time-rules-are-retired-until-the-gate-time-rule-is-written.md)).
  The selective gate and CI run on macOS; failures only Linux or Windows
  produces are a known limit because those platforms are only compiled (ADR-0252). Nothing under `docs/history/` is ever validated as live work.
- A test in a code package that reads this repository's `docs/history`, `docs/adr`, `docs/specs`, `docs/user-guide` or `.agents/skills` lives in a `docscontract` file declared `//verify:always`, so a documentation edit never invalidates the package's cached test result (ADR-0326).
- **HARD RULE — skill ownership**: repo-owned authorial workflow skills may be
  adapted locally; every other skill is upstream-managed and **MUST NOT** be
  modified here.
- **HARD RULE — Catalog Skill Bump ownership**: the Catalog Skill Bump is the
  only writer of the Vendored Skills under `.agents/skills`, their
  `skills-lock.json` entries and every upstream Setup Snapshot; they change
  only through `make skills-third-party-bump`, which pins them to one Catalog
  Revision. A correction to a Vendored Skill goes to `marcioaltoe/skills` and
  arrives with the next bump (ADR-0360).
- An owned skill's content changes only together with its version. Run
  `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`;
  the record command raises both version fields one patch above the highest
  recorded version when needed, records the result, and requires
  `skills/testdata/owned-skill-versions.json` to be declared in the Task.
- A Baseline module's content changes only together with its version.
  After editing a module under `internal/baseline/assets/modules/`, run
  `go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1`
  before `make baseline-digests`; the record command keeps a version above
  every recorded one or writes the next free version into the module's own
  version line, records it in `internal/baseline/module-versions.json`, and
  requires that record to be declared in the Task. A Spec names the next
  version, never a number. `docs/references/coverage-record.json` is
  re-recorded only with
  `go test ./internal/spec -run '^TestCoverageEquivalence$' -update-coverage-record -count=1`,
  which writes the same bytes on any host.
- **HARD RULE — sanctioned digest regeneration**: after an expressly authorized
  Roundfix-owned Skill or Baseline module edit, run `make baseline-digests`.
  Every derived pin rewritten by that command is deterministic fallout of the
  authorized source edit and needs no separate express authorization. A
  hand-edited pin value remains an unauthorized mutation.
- **HARD RULE — spawning test packages install the suite guard**: a Go test package whose tests start a process installs `suiteguard.Main` in its `TestMain`, carries `TestEverySpawningPackageInstallsTheSuiteGuard` in a `suiteguard_repocontract_test.go`, and is listed in `guardedSpawningPackages` in `internal/suiteguardcontract/contract.go`. A Task that adds such a package or its first spawning test declares all three files.
- Never add or change text inside the `### QA settlement` section of a skill: `TestSettlementGuidanceIsOneTable` requires it byte-identical in `qa-gate`, `archive-spec` and `roundfix`. New skill text goes under its own heading.
- A reworded Baseline clause keeps its identity. A removed clause is named in the `replaces` list of the clause that absorbs it, with the same enforcement, so the Source Baseline transition (`classifySourceClauseTransition` in `internal/baseline/plan.go`) records it `replaced`. A new clause in a rule the Standard TypeScript profile requires needs a Source Baseline row, so prefer extending an existing clause. A Task that removes a clause declares `internal/cli/baseline_update_test.go` and `internal/baseline/plan_test.go` when their fleet fixtures pin it.
- The canonical copy of an owned skill is `.agents/skills/<name>/`, and `make skills-sync` copies it to `skills/<name>/`. A Task that changes an owned skill declares the canonical file, its mirror, the `SKILL.md` pair whose version fields rise, and `skills/testdata/owned-skill-versions.json`.
- Derived Baseline files (the profile digest pin, the catalog snapshots and plan goldens under `internal/baseline/testdata/`, the formatter goldens and `docs/agents/setup-context.json`) change only through `make baseline-digests` and the Managed Refresh. A Task that edits module, template or profile source declares every derived file those commands rewrite, measured on a scratch copy.
- A Spec that edits a Baseline module declares two commands in the Sanctioned regeneration section of its `_authorization.md`: `make baseline-digests`, and the module record command with an explicit `outputs:` list holding `internal/baseline/module-versions.json` and each changed `internal/baseline/assets/modules/<name>.json`, without globs. Suiteguard refuses the module and record writes of an undeclared command.
- Measure the `paths:` of `_authorization.md`, never guess them: run `speccheck.GovernedPath` over every file the Tasks declare in a `go test -overlay` probe that writes nothing to the repository, and record `paths: []` when none is governed.
- The release plan the baseline requires is `roundfix release plan`, and the
  maintainer decisions it defers to live in `docs/user-guide/release-runbook.md`.

## Coordination between sessions

Marcio's decision of 11/12/2026 (ai-memory messages `01a2648a` and `01a26490`). These rules do not apply to a Run session (`ROUNDFIX_RUN_ID` set), which sends no message.

- Every session of this project runs the inbox watcher `~/.vault/scripts/vigiar-caixa.sh` as a background Bash command, without a model: start it when the session opens, and start it again after each message is handled.
- Protocol, literal: “Um canal só: a caixa do ai-memory, com a vigia ligada. O aviso direto fica só para quem não tem vigia. Não se manda "recebido" nem confirmação de confirmação: responde-se só com resultado, bloqueio ou pergunta, e as mensagens são agrupadas. Run e fila são acompanhados só por script sem modelo, que acorda a sessão apenas em exceção. Revoga a regra de mandar toda decisão pelos dois canais.”
- **mandatory**: Start a message subject with `URGENTE:` only when waiting
  5 minutes or more causes harm: a client service down; a client delivery or
  legal deadline due the same day blocked; data at risk or an exposed
  credential; an expensive Run spending without progress. Everything else
  goes unmarked and grouped: results, blockers with no same-day deadline,
  plans, `PEDIDO DE DECISÃO`. The format blocks (`PEDIDO DE DECISÃO`,
  `SPEC PARA O QUADRO`, `PEDIDO DE ENVIO`) do not change (Marcio's decision
  of 2026-12-11, ai-memory message `01a264d8`).
- Follow a Run or the Delivery Queue only with a script that runs without a model and wakes the session on an exception. Never use Monitor, `/loop`, ScheduleWakeup, CronCreate or repeated model polling for it.
- `.claude/settings.json` sets `CLAUDE_CODE_AUTO_COMPACT_WINDOW` to `300000` and `CLAUDE_CODE_IDLE_COMPACT_MIN_TOKENS` to `100000` for this project.

## Subagent models

Marcio's decision of 11/12/2026 (ai-memory message `01a26496`). Effort stays medium.

- A subagent that only reads, searches or summarizes (a log, a file, research, evidence) runs on Haiku or Sonnet. This covers the agents defined in `.claude/agents/` and every call of the Agent tool.
- Spec authoring (Idea, PRD, TechSpec, Tasks), architecture and plan review keep the model declared today. `.roundfixrc.yml` and the Baseline change only with the Roundfix release that brings the indicated models.
- Fable runs only where a skill declares it or where Marcio decides.

## TypeSafe AI / Jev

Moved from the global user instructions by Marcio's decision of 11/12/2026 (ai-memory message `01a26499`).

- When a task involves programmable semantic judgment—such as routing, ranking, extraction, or verification—or explicitly mentions TypeSafe or Jev, load and follow the `typesafe-ai` skill before planning or changing code.
- Treat the live TypeSafe documentation as the source of truth. Use `jev-latest` unless the user or task pins a model version, and never invent request or response fields.
- Log the versioned `model` ID that each response reports. Once thresholds are tuned against a version, pin that ID instead of the alias, because the alias moves with new releases.
- Keep questions and thresholds in one reviewable location and validate judgments against representative cases. Jev is strongest in English, so validate Portuguese or other non-English content before relying on its confidence.
- Read `TYPESAFE_API_KEY` from the environment only. Never print or commit it, and do not make live API calls unless the task authorizes sending the data and incurring API usage.

## Verification gates

- **mandatory**: A Task settlement runs format, vet, build, selected Repository Contract Tests and the coverage record comparison. The Complete Suite Run happens at the Delivery Queue repository gate after the archive commit, with every package tested fresh. A Run delivered outside the Delivery Queue gets the Complete Suite Run from `make verify-changed` on the branch after the archive commit.

## Continuous integration and gate time

- **mandatory**: Continuous integration runs only for a pull request into main, with five parallel parts on `macos-26`, or on `ubuntu-latest` while the repository variable `ROUNDFIX_VERIFY_RUNNER` names it because GitHub cannot allocate macOS runners ([ADR-0474](../adr/0474-ci-verifies-on-linux-while-github-cannot-allocate-macos-runners.md)): selected package tests, two CLI shards and the Full Contract Run in two contract parts. Every contract runs once, and the gathering `Verification gate` passes only when every part succeeds. Nothing verifies a push to main after merge. A release runs no test and first proves its Release Provenance ([ADR-0453](../adr/0453-two-time-rules-are-retired-until-the-gate-time-rule-is-written.md)).

- **mandatory**: The Gate Time Rule's numbers live in `docs/references/gate-time-targets.json`. A single run never fails for its time. Before each release read the windows with `make gate-times`; a gate over its number holds the release until its time returns or the maintainer decides on a Measured Dossier.

- **mandatory**: A number rises, or the shape of verification changes, only by the maintainer's decision on a Measured Dossier, requested as a Rule Challenge of the Gate Time Rule only in the Idea or PRD of a large new feature's Spec. A longer timeout or another kind of runner changes the shape. A number may fall on a new measurement without a decision. A change of machine, such as a runner image or mini, measures the same suite again and goes to the maintainer; it is not a relaxation. The dossier names the feature, the gate's time before and after on the named machine, what was already cut, merged or moved to a less frequent gate, and the measured new number. Never request it during a Run, in a corrective Spec or on the day of an overrun; without it the work must fit.

## Anti-patterns (immediate rejection)

1. Introducing Cobra, testify, or any dependency the stdlib covers.

## Session model and Spec authoring

Marcio's decision of 2026-12-11 08:35 BRT (ai-memory message `01a264d4`):
project sessions run on Sonnet (`"model": "sonnet"` in `.claude/settings.json`),
while the Praetor, the Jarvis and the Censor stay on the global model.

- Idea, PRD, TechSpec and Tasks are not written by the Sonnet session: the session asks Marcio the questions and gathers the decisions; writing the files goes to the phase's Author Subagent (`.claude/agents/roundfix-<phase>-author.md`), on the model declared in `skills.authoring`; where the repository does not have it yet, to the Agent tool with model `opus`. The subagent loads the `write-*` skill with the full context.
- Plan review belongs to the Praetor.

- In this repository only an Author Subagent writes an Authoring Artifact; the Authoring Write Guard enforces this rule in Claude Code.

## Authoring Write Guard activation hold

- **mandatory**: Marcio’s decision of 2026-12-12 22:25 BRT keeps activation pending. The Supervisor owns the real successful Run Exemption Proof from 2026-12-14 BRT onward, independent of migration and preserving ongoing Runs. Roundfix itself must wait for that proof and separate authorization before activation, including through the Baseline skills stage. Fixtures confer no activation authority.

- **mandatory**: Marcio’s decision 129 of 2026-12-13 sets `skills.defer_claude_authoring_guard: true` in this repository. Keep that hold through both project skills installation and the Baseline skills stage, even after successful fixture checks. The Supervisor owns the real successful Run Exemption Proof from 2026-12-14 BRT onward, independent of migration and preserving ongoing Runs. Lifting deferral and publishing the entry through either route require that proof and separate express activation authority; this decision authorizes no activation or release. Preserve the existence, bytes and mode of the shared Claude settings and checked-in agents.
