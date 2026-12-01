---
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
status: active
created: 2026-12-01
surfaces: [backend, cli, docs]
type: fix
---

# `spec check` refuses Task authoring defects before the queue

Reported by legatus on 2026-12-01: the Delivery Queue of its Spec 0001 stopped four times in one day on defects in the task files, none of them in code. `roundfix spec check` passed all four before the queue, and `roundfix deliver start` runs no `spec check` at all. The four defects were:

1. a QA Task that did not name a Surface Transcript the TechSpec declared, which parked the item at settlement with `SC-TRANSCRIPT-UNGATED`, with `SC-COVERAGE-UNTASKED` waiting behind it;
2. a `go test -run` Verification on a package an earlier Task creates, which exits zero when no test matches and so was refused as vacuous by the Daemon's pre-work probe, while the authoring probe, on a tree without the package, called it honest;
3. a Requirement that allowed changing "only" two named files, while the same Task's Context and Requirements asked it to create others, so the Agent stopped in its preflight without writing code;
4. a memory ceiling proved by `go test` in one Task and broken by `make verify` in the next, because one measured the test binary with the race detector and the other did not, and the Task never said which build it measured.

After this Spec, `deliver start` refuses a Spec that the strict check refuses, and the check reports the other three classes before the queue.

## Sources

The sources are copied in [`references/sources.md`](references/sources.md) and cited below as "reported by legatus":

- section 1, the maintainer's decision of 2026-12-01, which opens this Spec and names its sources;
- section 2, the Legatus repository's own account of the four stops and its fix PRs, the outside evidence;
- section 3, the Praetor's report of the retry, whose pre-queue request this Spec adopts.

The Spec adopts two Backlog Entries: [the empty Verification and contradictory requirements spec check passed](references/2026-12-01-spec-check-passed-a-task-graph-with-an-empty-verification-and-contradictory-requirements.md) and [the vacuous Verification spec check called honest](references/2026-11-20-spec-check-called-honest-a-verification-the-daemon-refused-as-vacuous.md). It adopts the pre-queue half of the open entry about `deliver retry` after a Spec-consistency park; that entry keeps its retry half and now names this Spec as the owner of the other half. The other open Backlog Entries change other components and stay apart.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. The Spec adds finding codes in the existing `SC-` family and takes ADR numbers 0455 and 0456. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call is added; the checks read the Spec's files and the repository tree. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0093 (consistency is checked by citation, never by inference), ADR-0148 (one Verification prober), ADR-0182 (a Task settles on the facts its gate checks), ADR-0265 (every active Spec is held to what it claims), ADR-0315 (a test selector is refused at authoring), ADR-0280 (a guide Task records its own surface fingerprint), ADR-0442 (an open authoring question follows the author when the project says so) and ADR-0342 (every Task settles on the repository Verification) bind the design. This Spec writes ADR-0455 and ADR-0456. ADR-0200, ADR-0406, ADR-0156, ADR-0168, ADR-0176, ADR-0183, ADR-0276, ADR-0377 and ADR-0453 are listed only to record that they do not apply. `_techspec.md` → ADR Alternatives relates each. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — the work changes nine Governed Paths, the checker's stage table, the corpus golden and its pinned copy, express maintainer authorization: the maintainer's decision of 2026-12-01, "Sim, com os 3 caminhos (Recomendado)" (ai-memory message `01a233a9-af48-7ea2-93df-f6bf76111c40`), quoted in the Spec-contained authorization record `docs/specs/0422-spec-check-refuses-task-authoring-defects-before-the-queue/_authorization.md`, which grants `implement`, `commit`, `push`, `pull_request` and `merge` and no release; bounded files: `internal/speccheck/coherence.go`, `internal/docscontract/testdata/corpus-golden.json`, `internal/spec/archive_layout_characterization_test.go`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/references/spec.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`; the six skill paths by the maintainer's decision of 2026-12-01, "Sim, os 6 arquivos (Recomendado)" (ai-memory message `01a233b7-d309-77d1-8951-9c1bdc5ae88d`). Source: `docs/agents/agent-instructions.md`, `docs/agents/spec-routing.md`.

## Goals

- A Spec that the strict check refuses never enters the Delivery Queue.
- A Verification that can pass without the Task's work, because its test selector may match nothing or because it only checks formatting, is reported before the queue.
- A Task that limits the files it may change while asking for new files is reported before the queue.
- A Task that sets a resource ceiling without naming the build it measures is reported before the queue.
- The `write-tasks` skill tells the author how to write each of these so the check stays silent.

## Core Features

1. `roundfix deliver start` runs, for each Spec it would queue that requires no other Spec of the same command, the same strict check `deliver plan` already runs, and refuses the whole command, naming each Spec and its finding codes, before it creates the queue. A Spec that requires an earlier Spec of the same command keeps today's revalidation.
2. `spec check` reports a Verification command that selects tests by name with `go test -run` or a `cargo test` filter and does not prove that a selected test ran.
3. `spec check` reports as vacuous a Verification command made only of a formatter listing tested for empty output and `go vet`, the class of the 2026-11-20 entry.
4. `spec check` reports a Requirement that limits the Task to a closed list of paths while the same Task cites a path that does not exist in the tree and lies outside that list.
5. `spec check` reports a Requirement that states a memory or time ceiling without naming the build it measures.
6. The `write-tasks` skill, the glossary and the decision records state the rules.

## Non-Goals / Out of Scope

- `deliver retry` bringing in a Spec fix that is already on main, which stays in its open Backlog Entry.
- Any judgment by Jev or another model: every new check reads text and the tree (ADR-0093, ADR-0200).
- Contradictions across Tasks, or between the PRD and a Task, beyond the closed path list of one Task.
- Changing how the Daemon's pre-work probe or the authoring probe prepares its checkout, or running the probe at every point of the Task Graph.
- Changing the finding a Task with no Verification command gets: it already refuses at load (`_techspec.md` → Coverage Map, deviation 1).
- A release: it needs its own decision.

## Success Metrics

1. Success Metric: over a temporary repository whose Spec has an ungated Surface Transcript, `roundfix deliver start <slug>` exits `2` with the refusal Surface Transcript 1 of `_techspec.md` shows, and creates no queue; on the unchanged tree it creates the queue.
2. Success Metric: `spec check --strict` reports `SC-VERIFY-SELECTOR-UNPROVEN` for `go test ./internal/x -run '^TestY$'` and stays silent for the same command piped into `grep` for `--- PASS: TestY`; the same holds for a `cargo test` filter and its `test <name> ... ok` line.
3. Success Metric: `spec check` reports `SC-VERIFY-VACUOUS-COMMAND` for the 2026-11-20 command, quoted in the adopted entry.
4. Success Metric: `spec check` reports `SC-REQUIREMENT-PATHS-EXCLUSIVE` for the Requirement 13 of legatus `task_03.md` before PR #14 and stays silent for the text after it.
5. Success Metric: `spec check --strict` reports `SC-MEASUREMENT-BUILD-UNNAMED` for a Requirement with a ceiling in MB and no build named, and stays silent when the Requirement names `-race` or the product binary.
6. Success Metric: every active Spec of this repository stays free of errors, the corpus golden lists the new codes at 0, and the `write-tasks` skill, the glossary and ADRs 0455 and 0456 state the rules.
7. Success Metric, outside evidence: each of the four stops reported by legatus, quoted in `references/sources.md` section 2, reproduces as a fixture whose defective text is copied from the Legatus account and its fix PRs, and the check that this Spec adds refuses it before the queue.

## Acceptance evidence

The outside-evidence row of Success Metric 7 rests on a repository this Spec did not build and on stops it did not design: the Legatus Backlog Entry and the before-and-after text of its fix PRs, committed in `references/sources.md` section 2 by the planning change, so the QA gate reads it without the network or another repository.

## Unreachable Acceptance

None. Every criterion is proved with temporary repositories and the committed reference.

## Decisions

- 2026-12-01: Open a Spec for `spec check` to refuse the Task authoring defects that stopped Legatus Spec 0001? — "Roundfix: checagem pega erro de redação" (ai-memory message `01a2338e-397d-7a82-ab04-2f7683f7d969`, from the Praetor, 18:41 BRT; verbatim in `references/sources.md` section 1).
- 2026-12-01: May the Spec be delivered by the Delivery Queue, changing the three Governed Paths of the checker? — "Sim, com os 3 caminhos (Recomendado)" (ai-memory message `01a233a9-af48-7ea2-93df-f6bf76111c40`, from the Praetor, 19:11 BRT; verbatim in `_authorization.md`).
- 2026-12-01: May the Spec also change the six files of the roundfix and write-tasks skills, with their regeneration? — "Sim, os 6 arquivos (Recomendado)" (ai-memory message `01a233b7-d309-77d1-8951-9c1bdc5ae88d`, from the Praetor, 19:26 BRT; verbatim in `_authorization.md`).

Autonomous route: no person present; decisions taken from the maintainer's decision of 2026-12-01, the Legatus account, the Praetor's retry report and the code of `spec check` and `deliver start` on `24d2e7ae`.

Settled by a source, with no question left:

- The route: a bug fix of the checker and of the queue's entry, so `write-techspec` and `write-tasks` with this minimal PRD; a fix is never judged for the Idea stage. Source: the Spec routing guide.
- The sources and the scope, including the measured build. Source: the maintainer's decision.
- No Run before Legatus Spec 0001 merges, and no release. Source: the maintainer's decision.
- No Rule Challenge: every check reads text and the tree, inside ADR-0093 and ADR-0200.

The Delegated Decisions below are the questions no source settles. None adds a goal or a surface beyond the decision, needs a paid service or sends content elsewhere; the session adopted the recommended option under the project's Authoring Question Preference.

- delegated: 2026-12-01, techspec
  - question: Where does the queue refuse a Spec the strict check refuses?
  - options: in `deliver start`, before the queue is created; only at the first revalidation, as today; in both
  - adopted: in `deliver start`, before the queue is created — the revalidation already parks such an item, so the refusal moves earlier without a new rule, and the operator sees it while still at the command
  - under: Project Config
  - answer: none yet

- delegated: 2026-12-01, techspec
  - question: Does `deliver start` refuse a Spec that requires an earlier Spec of the same queue?
  - options: no, such a Spec keeps the revalidation against its own starting main; yes, every named Spec
  - adopted: no, such a Spec keeps the revalidation against its own starting main — its findings can depend on files the earlier Spec adds, which is why the command guide sends strict findings to the revalidation today, and the Legatus stops were all on a Spec that required nothing
  - under: Project Config
  - answer: none yet

- delegated: 2026-12-01, techspec
  - question: What severity does a test selector without a match proof carry?
  - options: gap, which `--strict` and the queue promote to error; error
  - adopted: gap — whether the command passes without the work depends on the tree it runs on, which the checker cannot settle, and the strict path that guards the queue refuses it anyway
  - under: Project Config
  - answer: none yet

- delegated: 2026-12-01, techspec
  - question: What proves that a selected test ran?
  - options: a pipe into `grep` for the runner's pass line of each named test; the `-v` flag alone; a JSON report
  - adopted: a pipe into `grep` for the runner's pass line of each named test — it fails when the test is absent and when it fails, and is the fix the Legatus applied in PR #13
  - under: Project Config
  - answer: none yet

- delegated: 2026-12-01, techspec
  - question: How does the check tell a closed path list from a Task's new files?
  - options: a cited path that does not exist in the tree and lies outside the list; a path cited after a creation verb; both
  - adopted: a cited path that does not exist in the tree and lies outside the list — it reads the tree, not the language of the Task, so it works in English and Portuguese alike
  - under: Project Config
  - answer: none yet

- delegated: 2026-12-01, techspec
  - question: What does the measured-build check demand?
  - options: a Requirement with a memory or time ceiling names the build, a race-detector flag or the product binary; it also compares the Task's Verification with the repository Verification
  - adopted: a Requirement with a memory or time ceiling names the build — comparing the two Verifications needs to read the repository's build scripts, which the checker does not parse
  - under: Project Config
  - answer: none yet

- delegated: 2026-12-01, techspec
  - question: Does a Task with no Verification command become a finding?
  - options: no, it keeps refusing at load with the Task named; yes, a new finding code
  - adopted: no, it keeps refusing at load with the Task named — the check and `deliver start` already refuse it, and the Legatus stop that the decision calls an empty Verification was the selector that matched nothing, which Core Feature 2 covers
  - under: Project Config
  - answer: none yet

## Open Questions

None.
