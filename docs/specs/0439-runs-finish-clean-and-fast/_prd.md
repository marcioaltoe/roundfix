---
spec: 0439-runs-finish-clean-and-fast
status: active
created: 2026-12-09
surfaces: [cli, data, docs]
type: feat
---

# A Run records where its time goes, and one report shows it per repository and per machine

Roundfix cannot say where a Run's time goes. No record holds a duration, and no record names the machine a Run ran on. On 2026-12-09 the split of Run time between Agent work, Verification, the QA gate and waits was derived by hand from database rows on two machines. The Clean rate and the number of Runs each Spec needed were counted the same way. The maintainer decided that day that Roundfix focuses on performance. This Spec is the first of the three Specs of its Idea. It makes every Implement Run record its time by kind of work, with its machine and its repository, and it adds one read-only report over those records. It changes nothing a Run does. The Specs that stop loops and cut time come after it and are measured with it.

## Project Constraints

- Identifier strategy: applicable — no identifier scheme is minted. A ledger record names its repository by the existing Repository Identity (ADR-0421: "it is the same in every full clone") and its machine by the Machine Label, a name and never a key. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work writes and reads the local Run Database and User Config; no endpoint, credential or network call is added, and the Machine Label is not a credential. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0475 is this Spec's decision. The ledger follows the retention rules: it outlives Journal Retention and leaves with its Run (ADR-0255: "Run Retention is the outer window that removes the Run"), and the Machine Label is a User Config key (ADR-0255: "The Run Database is machine-wide, so the key is User Config only"). The report does not join the Read-Only Run Commands, whose list stays as it is (ADR-0357: "The commands that only read the Run Database run from any directory."). `roundfix runs causes` keeps its output, its schema and its classes (ADR-0214: "which is counted and reported, never folded into a class"). Readers of Run Events keep their tolerance (ADR-0008: "replay renderers must treat unknown kinds and unknown payload fields as skippable, never as errors"). No Verification is added, skipped or moved (ADR-0342: "The repository Verification at settlement applies to every Task Graph."). A ledger record names its repository as ADR-0421 decided. A Delivery Retry that fails its owner proof still parks its item as it was, and the record the retry leaves on the item for the ledger is restored with it (ADR-0450: "it restores stage, blocker, retry count and candidate commits"). ADR-0038, ADR-0098, ADR-0136, ADR-0298, ADR-0335, ADR-0398 and ADR-0452 are listed only to record that this Spec measures what they decided and changes none of it. ADR-0127 and ADR-0266, which the Idea cites for the Agent Sessions of its second Spec, are listed only to record that they do not apply here. ADR-0030, ADR-0033, ADR-0182, ADR-0225, ADR-0279, ADR-0290, ADR-0296, ADR-0301, ADR-0361, ADR-0362, ADR-0363, ADR-0395, ADR-0420 and ADR-0426 cite a listed ADR, or are cited by the TechSpec for a fact of delivery, and are listed only to record that they do not apply to the design; the TechSpec says why under `## ADR Alternatives`. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: the Roundfix skill, which is a plugin declaration, gains the text that describes the new report and the ledger. express maintainer authorization: recorded — the Praetor's grant of 2026-12-09, ai-memory message 01a25bdf-926d, within the maintainer's decision 01a25bbc-3498, approved in the operative record with the Governed Paths the TechSpec measured. No Makefile, CI workflow, `go.mod`, lint configuration or Project Config change is proposed. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`; Spec-contained authorization record: `docs/specs/0439-runs-finish-clean-and-fast/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/runs.md`, `.agents/skills/roundfix/references/storage.md`.

## Goals

- Every Implement Run started after this Spec ships leaves a record of where its time went: by kind of work, by Task and attempt, on a named machine, in a named repository.
- One command answers, for one repository or for every repository of a machine over a date window, how many Runs ended Clean, how many Runs and Delivery Retries a Spec needed, where the time went and which failures repeated. Nobody counts database rows by hand.
- The same Spec run on two machines can be compared by reading the two machines' reports side by side.
- The numbers that the later Specs of this Idea must move exist, per machine, before those Specs change anything.
- No Run behaves differently because it is measured.

## User Stories

1. As the maintainer, I want to see how much of a repository's Run time went to Agent work, to each Verification, to the QA gate, to probes and to waits, on each machine, so that I decide where the performance work goes from records and not from a hand derivation.
2. As a Supervisor, I want the Clean rate, the first-Run Clean rate and the Runs and Delivery Retries each Spec needed from one command, so that I stop counting Runs from the Run Database.
3. As a Supervisor who runs the same Spec on the Mac mini and on the droplet, I want each machine's report to name its machine and to use the same layout and the same repository identity, so that I can put the two time splits side by side.
4. As a Supervisor, I want the failure signatures that repeat across Runs ranked, with their command, Spec and Task, so that I know which loops waste Runs before a later Spec stops them.
5. As the maintainer of an adopter repository, I want the seconds my repository's Verification takes per Run, counted by where it ran, so that I know whether my own verification command is the cost.
6. As an Agent that reads the report, I want every figure in a versioned machine-readable form, so that I compare two reports without parsing text.

## Core Features

The ledger:

1. Every Implement Run keeps a **Run Time Ledger**: the record of where the Run's time went. It is a set of entries, and each entry is a **Run Time Span**: one interval the Run spent on one kind of work, with its start and its end. A span names its Run and its Spec, and the Task, the Batch and the attempt it served when it served one.
2. The kind of a span comes from a closed list of eight:
   1. Run Slot Wait: the wait of a Delivery Queue item for a slot among the active Implement Runs.
   2. Profile proof: each proof, made for a Run before it starts, that a configured Agent runtime answers.
   3. Pre-work probe: each probe of a Task's declared Verification commands before its Agent works.
   4. Agent work: an Agent Session working a prompt of a Task that is not the QA gate. The first work of the Task and each Verification Feedback turn are separate spans, told apart by their attempt.
   5. Capacity wait: the time a Verification waited for its Run's Verification Capacity or for the Machine Verification Capacity. The span says which.
   6. Declared Verification: the Daemon running the Verification commands a Task declares.
   7. Repository Verification: the Daemon running the repository's own Verification command. The span says where it ran: before the Agent's work on a Task, at a Task's settlement, in the QA gate or on the integrated tree of the Run.
   8. QA gate: the Agent Session of the QA gate and the Daemon's checks of its QA Report. The repository Verification that the QA gate runs is a span of kind 7.
3. A span of kind 3, 6 or 7 records its result, passed or failed. A failed one records the command that failed and its diagnostic signature, and, when the Daemon marked it a Repeated Failure, the earlier Run and attempt it matched. The report then reads repeated failures from the ledger alone.
4. Spans of one Task never overlap. Spans of different Tasks may overlap when the Run works Tasks at once. Elapsed time of the Run that no span covers is unattributed time. The ledger and the report never spread it over the kinds.
5. Time spent for a Run before the Run exists, which is kinds 1 and 2, is recorded for its Spec and repository. When the Run starts, those spans belong to it. When no Run starts, as when a Run Slot Wait expires, they stay recorded for the Spec with how the wait or the proof ended.
6. Every Implement Run records how it was started: by a person or a session directly, by a Delivery Queue starting or resuming its item, or by a Delivery Retry, with the number of Delivery Retries the item had by then. A Run is started by a Delivery Retry when it is the first Implement Run of the Spec since a Delivery Retry of the item. That retry and that number count whether or not the retry counted against the queue's retry limit: the record comes from the retry itself and never from the count the limit reads. This record lives with the Run, so it stays readable after the queue that started it is replaced.
7. Every span, and every Run, records the **Machine Label** of the machine that made it. The Machine Label is the machine's host name unless User Config names another label. Project Config never sets it: a value there is ignored with the warning every User-Config-only key prints. Changing the label rewrites no existing record.
8. Every span records the Repository Identity of its repository and the directory of the checkout the Run was started for.
9. The ledger is not part of the Run Event Journal. It stays readable after Journal Retention prunes a terminal Run's events. It leaves with its Run when **Run Retention** removes the Run whole. Spans that belong to no Run leave when they are older than the same window.
10. Recording never changes what a Run does. No Verification, probe, wait or Agent turn is added, skipped, reordered or made to wait for a ledger write. A span that cannot be written is lost: the Run neither fails nor stops for it, and the missing time shows as unattributed time. The Run Budget counts time exactly as before.
11. A Run started by a version of Roundfix without the ledger has no ledger. It stays readable by every existing command, and nothing is backfilled.

The report:

12. One new read-only subcommand of `roundfix runs` prints the **Delivery Report**: how the Implement Runs of this machine ended and where their time went, over a date window. The TechSpec names the subcommand. It reads only the Run Database of the machine it runs on. It writes nothing and migrates nothing.
13. The window is bounded by a start date and an end date in UTC, as `roundfix runs causes` bounds its own: the start is inclusive, the end is exclusive, and both bound the time a Run started. Without dates the window is the last 14 days.
14. Inside a Git repository the report covers that repository. With `--all` it covers every repository in the machine's Run Database, one section per repository. It can be narrowed to one Spec. Outside a Git repository it behaves as `roundfix runs causes` does there.
15. A repository section is keyed by the Repository Identity, so two checkouts of one repository on the machine report as one repository, and the same repository carries the same identity in another machine's report. The section shows the checkout directories it read.
16. Every section names the Machine Label of its records. Records that carry different Machine Labels are never summed together: each label gets its own figures.
17. Outcomes. For each repository the report gives the number of Implement Runs of the window by Run outcome (Clean, Unresolved, Failed, Stopped, Budget Exceeded), the number still running, and the Clean rate, which is Clean Runs over terminal Runs.
18. Runs until a Spec closes. For the report a Spec closes at its first Clean Implement Run. For each Spec with a Run in the window the report gives the Runs up to and including that Run, the Delivery Retries that started a Run, and whether the first Run was Clean. For the repository it gives the Specs closed, the first-Run Clean rate, the median and the 90th percentile of Runs until close, the number of Specs that needed three Runs or more, and the Specs still open with their Run count.
19. Time. For each repository the report gives the median and the 90th percentile of Run duration by outcome; the seconds and the share of each of the eight kinds; the unattributed seconds and share; the seconds of spans that belong to no Run; and the number of Runs of the window that have a ledger and the number that have none.
20. Verification and probes. For each repository the report gives the repository Verification runs per Run and their seconds by where they ran; the seconds of declared Verification; the pre-work probes per Batch, as a median and a maximum, and their seconds; the profile proofs per Run and their seconds; and the capacity wait seconds by capacity.
21. Repeated failures. For each repository the report gives the number of Runs with at least one Repeated Failure, how many of them ended Unresolved, and the ten diagnostic signatures that failed in the most Runs, each with its command, its Spec and Task, the number of Runs and the number of failures.
22. The report says what it could not see. When the window starts before the oldest Run the machine still keeps, it states the date from which records exist. Runs without a ledger count in features 17, 18 and 21 only where their records allow, and the report says how many they are.
23. The report has a text form for people and a JSON form under its own versioned schema. The JSON form holds every figure of the text form, the window, the scope, the Machine Labels and the Roundfix version that printed it. The same records give the same output. Output goes to stdout and diagnostics to stderr.
24. The report gives the same figures for the same records on macOS and on Linux.

What stays and what is documented:

25. `roundfix runs list`, `roundfix runs show`, `roundfix runs causes` and `roundfix events` keep their output, their flags and their schemas. A reader of Run Events sees no kind it must understand.
26. The user guide and the Roundfix skill describe, in the same pull request as the behavior: the eight kinds, what unattributed time is, the Machine Label and its User Config key, the report with its flags and its JSON schema, how to compare two machines, and what the report cannot see.
27. The project glossary defines the terms this Spec adds and revises Run Retention to say that the ledger leaves with the Run.

## User Experience

A Supervisor runs the report from a repository's checkout and reads one section. With `--all` the same command prints one section per repository of the machine, which is how the time per repository on the Mac mini is read. To compare two machines, the Supervisor runs the same command, with the same window and the same Spec, on each machine, and reads the two outputs: the sections have the same order, and each names its Machine Label and its Repository Identity.

A section reads top to bottom as the questions are asked: who ran it and over which window, how the Runs ended, how many Runs each Spec needed, where the time went, what Verification and probes cost, and which failures repeated.

States the reader meets:

- No Implement Run in the window: the report says so, names the window and the scope, and exits with success.
- Runs in the window and no ledger yet, as on the day of the update: the outcome and Spec figures are printed, and the time section says that no Run of the window has a ledger.
- A window that starts before the oldest kept Run: the figures cover what exists, and the header states the date from which records exist.
- An invalid date or an end before the start: a usage error on stderr that names the flag, and no report.
- A Run Database written by another schema version: the existing refusal of read commands, unchanged.
- A machine whose label changed inside the window: two groups of figures, one per label.

## Non-Goals / Out of Scope

- Stopping a repeated failure early, the stage times of Delivery Queue items, ownerless or stuck queues, and Agent Sessions that outlive their Run. They are features F3, F4 and F5 of the Idea and belong to its second Spec.
- Reusing a profile proof, skipping a repository Verification on a tree that already passed, and the refactor of the Run loop. They are features F6 and F7 of the Idea and belong to its third Spec.
- A command that replays a Spec at a commit to compare machines. The comparison is a measurement run by the people who coordinate the machines.
- Gathering, copying or merging records between machines, and any report that reads another machine's Run Database.
- Telling an adopter repository that its own verification command is slow, and a `roundfix doctor` warning about a serial test suite. Roundfix reports the seconds per repository and nothing more; relaying a finding to another project is the Praetor's.
- Changing any adopter repository. The ledger starts on a machine when the Roundfix installed there carries it.
- Changing the shape, the order or the number of Verifications, the Gate Time Rule, the single Verification repair, the Machine Verification Capacity or the Run Slot Wait. This Spec measures them.
- The classes of `roundfix runs causes` and the share of its items left `unclassified`.
- Review Runs, the pre-PR review, the Pull Request checks and the merge. The report covers Implement Runs and the Delivery Retries that started one.
- History older than Run Retention keeps, aggregates that outlive their Runs, and a backfill of Runs recorded before the ledger.
- Running the report outside a Git repository as a Read-Only Run Command.
- The Run Browser, `roundfix runs list` columns, the Live Run View and `roundfix deliver status`.
- The Codex weekly usage that an open Backlog Entry asks `roundfix runs` to show. It is another datum with another source and stays a Backlog Entry.
- A prediction of a Run's outcome before it starts.

## Success Metrics

1. Success Metric: within 14 days after both machines run the release that carries this Spec, the report run with `--all` on the Mac mini and on the droplet shows a time split by kind for every repository that had an Implement Run on that machine in the window.
2. Success Metric: over the same 14 days, on each machine, the median Implement Run with a ledger has at least 90% of its elapsed time covered by spans. The hand derivation of 2026-12-09 attributed 91% on the droplet and 97% on the Mac mini.
3. Success Metric: questions 1, 2, 3, 4, 5 and 8 of the Idea each have a figure in the report: the Clean rate and the Runs until close; the Runs that repeat a failure signature; the time by kind and repository; the repository Verification runs per Run and their seconds; the pre-work probes per Batch; and the Machine Label on every figure.
4. Success Metric: after the same 14 days the report yields, for each machine, the four baselines the later Specs of the Idea are measured against: the Clean rate of Implement Runs, the median Runs until a Spec closes, the share of time in Verification (kinds 3, 6 and 7 together), and the share of time in Run Slot Wait.
5. Success Metric: a Run that cannot write its ledger ends with the same outcome, the same Task results and the same Verification verdicts as a Run that can.

## Unreachable Acceptance

- criterion: Success Metric 1
  criterion: Success Metric 2
  criterion: Success Metric 4
  reason: each needs 14 days of real Implement Runs on two machines after a release, which no Run of this Spec and no QA gate can produce.
  satisfied-by: the Supervisor runs the report with `--all` on the Mac mini and on the droplet 14 days after both run the release and records the figures in the PRD of the Idea's second Spec, or in a Backlog Entry when that PRD does not exist yet.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: yes (0.94)
- unverified_assumption: no (0.14)
- market_question: no (0.08)
- verdict: indicated
- stage: ran
- shape: changed — waiting for the Praetor's close; proposed as changing "improve performance, possibly a full refactor" into three ordered Specs (ledger and report, loop stop and ownership, aimed cut) with the full rewrite kept as dissent

## Rule challenges

None.

## Glossary

- adds: **Run Time Ledger**
- adds: **Run Time Span**
- adds: **Machine Label**
- adds: **Delivery Report**
- changes: **Run Retention**

## Skills

- unchanged: command deliver plan — the queue owner only times its Run Slot Wait and passes the start information to its child in the environment; no flag, output, state or behavior the `deliver` reference describes changes, and the ledger is described in the `runs` and `storage` references
- unchanged: command deliver resume — the queue owner only times its Run Slot Wait and passes the start information to its child in the environment; no flag, output, state or behavior the `deliver` reference describes changes, and the ledger is described in the `runs` and `storage` references
- unchanged: command deliver retry — a Delivery Retry also records on its item when it happened and one more retry, which no command prints, and the queue owner only times its Run Slot Wait and passes the start information to its child in the environment; no flag, output, state or behavior the `deliver` reference describes changes, and the ledger is described in the `runs` and `storage` references
- unchanged: command deliver start — the queue owner only times its Run Slot Wait and passes the start information to its child in the environment; no flag, output, state or behavior the `deliver` reference describes changes, and the ledger is described in the `runs` and `storage` references
- unchanged: command deliver status — the queue owner only times its Run Slot Wait and passes the start information to its child in the environment; no flag, output, state or behavior the `deliver` reference describes changes, and the ledger is described in the `runs` and `storage` references
- unchanged: command deliver stop — the queue owner only times its Run Slot Wait and passes the start information to its child in the environment; no flag, output, state or behavior the `deliver` reference describes changes, and the ledger is described in the `runs` and `storage` references
- unchanged: command implement — `roundfix implement` only times its profile proofs and writes the ledger beside its Run; no flag, output, state or behavior the `implement` reference describes changes, and the ledger is described in the `runs` and `storage` references
- unchanged: command profiles check — the profile proof is only timed, with its attempts, backoff and result unchanged; no flag, output or behavior the `profiles` reference describes changes
- unchanged: command profiles configure — the profile proof is only timed, with its attempts, backoff and result unchanged; no flag, output or behavior the `profiles` reference describes changes
- unchanged: command profiles show — the profile proof is only timed, with its attempts, backoff and result unchanged; no flag, output or behavior the `profiles` reference describes changes
- unchanged: command profiles validate — the profile proof is only timed, with its attempts, backoff and result unchanged; no flag, output or behavior the `profiles` reference describes changes

## Decisions

- 2026-12-09: What does Roundfix work on now? — "Enquanto isso, roundfix foca em performance. E os projetos vão precisar melhorar suite de testes para não termos absurdos." (the maintainer's decision, ai-memory message 01a25bb4, about 13:30 BRT). The goal of this Spec is performance: the report makes the time per kind of work and per repository visible on both machines.
- 2026-12-09: In which order do the plans and the deliveries go? — 0437 and 0432 continue, then 0438, 0439 A, 0440 B, 0441, 0444, 0439 B, the rest of 0440, 0436, 0442 and 0443, 0433, 0434. "Escreva os planos da 0439 A, 0440 B, 0441 e 0444 enquanto a 0438 roda, sem parar a fila." (the maintainer's decision, ai-memory message 01a25bbc-3498, about 14:02 BRT).
- 2026-12-09: Are the adopter projects updated with a new Roundfix or Baseline now? — No. A plan may change Roundfix and the skills its Baseline owns, and the adopters receive it later (the maintainer's decision, ai-memory message 01a25b80, 12:51 BRT, as relayed in the Supervisor's brief).
- 2026-12-09: Which direction does the Idea take, and what follows for its open questions? — "Ideias FECHADAS na direção recomendada … 0439 em três Specs começando pelo registro; 0441 completa; 0444 numa só Spec; as perguntas não reservadas seguem a opção recomendada de cada Ideia. Comece hoje pelos planos da 0439 A e da 0441, com as reservadas como requisito condicional ou fora da primeira entrega." (the Praetor's closure inside the decision above, ai-memory message 01a25bbe-0c88, about 14:20 BRT). The closure, not the author, settled these questions of the Idea: question 1 takes option (a), the hybrid in three Specs with the ledger first; question 5 takes option (a), this Spec ships the Machine Label and the spans and no replay command; question 7 takes option (a) for the second and third Specs, and this Spec adopts a Backlog Entry only when one fits its two features; under question 6 Roundfix only reports the Verification seconds per repository, and relaying a finding to an adopter stays reserved to the Praetor and out of scope.
- 2026-12-09: How does a Run know that a Delivery Retry started it? — By a record the Delivery Retry itself leaves on its item, never by the item's retry count. A Delivery Retry may go uncounted, as the retry of a `held` item of Spec 0438 does and as the retry after progress that Spec 0444 plans would, and the report would then mark its Run as started by the queue and count fewer Delivery Retries (plan review by the Praetor, ai-memory 01a25c45-ba19, 16:28 BRT). Core Feature 6 and the TechSpec's invariants 12 to 14 carry it: every Delivery Retry records its instant and adds one to a total on its item, counted against the limit or not; a Run is started by a Delivery Retry when it is the first Implement Run of the Spec since that instant; and the Delivery Retries the report gives for a Spec are its Runs that a retry started. Clarification of 2026-12-31: the maintainer's decision 160 of 2026-12-13 (ai-memory 01a2704b-20f9) narrowed Spec 0438 to Review Notes and deferred its `held` park, so no Delivery Retry starts from a `held` item today; the rule above does not change.

Autonomous route: no person present; decisions taken from the Supervisor's brief of 2026-12-09 for the first Spec of Idea 0439, the Idea in this folder, the decisions quoted above, and the glossary, the accepted ADRs and the code read at `55025ae0`.

The decisions those sources settle:

1. This Spec keeps the folder and the slug of the Idea and covers its features F1 and F2 only. F3, F4 and F5 are the second Spec and F6 and F7 the third; they are Non-Goals here.
2. The report covers Implement Runs only, because the Idea's measures and its Clean rate are of Implement Runs.
3. The unit of the ledger is called a Run Time Span and its classification a kind. The Idea's word "phase" is not used, because the glossary already gives it to the Authoring Phase and the Phase Record.
4. A repository is named by its Repository Identity, the identity the glossary and ADR-0421 already give a record that must outlive its checkout.
5. No open Backlog Entry or Finding is adopted. The only open entry about `roundfix runs` asks for the Codex weekly usage, which is neither time by kind nor an outcome figure.
6. The Delivery Type is `feat`: the Spec adds records and a report and changes the speed of nothing. No release is asked for with it.
7. See ADR-0475.

- delegated: 2026-12-09, prd
  - question: What becomes of a Run Slot Wait or a profile proof that ends with no Run?
  - options: it stays recorded for its Spec and the report shows it as time with no Run; it is dropped, and only time that reached a Run is recorded
  - adopted: it stays recorded for its Spec and the report shows it as time with no Run — the Run Slot Wait share is one of the Idea's measures, and a wait that expires is the costliest one to leave out
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: How is a machine named in the ledger?
  - options: by its host name unless User Config names a label; by its host name only; by a label the operator must configure, with no ledger until then
  - adopted: by its host name unless User Config names a label — a host name needs no setup, so the ledger starts on the day of the update, and a label lets the people who compare machines use the names they already say
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: How does the report group Runs into repositories?
  - options: by Repository Identity, listing the checkout directories; by checkout directory, as `roundfix runs list` does; by remote address
  - adopted: by Repository Identity, listing the checkout directories — a path differs on every machine and the identity is the same in every clone, so the two machines' sections can be matched
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: How long is a Run's ledger kept?
  - options: as long as the Run's record, past Journal Retention, until Run Retention removes the Run; as long as the Run's events, until Journal Retention; without limit, as aggregates that outlive the Run
  - adopted: as long as the Run's record, past Journal Retention, until Run Retention removes the Run — events are pruned after 14 days by default and after 7 in this repository, which would empty the oldest days of a 14-day report, and a store that outlives its Runs is a new retention rule nobody asked for
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: When has a Spec closed, for the count of Runs until close?
  - options: at its first Clean Implement Run; at the merge of its Delivery Queue item
  - adopted: at its first Clean Implement Run — the Run Database holds no merge time, a queue's records go when the queue is replaced, and a Spec run without a queue has no item
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: From where does the report run?
  - options: inside a Git repository, covering it, with `--all` for every repository of the machine; from any directory, as a Read-Only Run Command
  - adopted: inside a Git repository, covering it, with `--all` for every repository of the machine — the sessions that read it work from a checkout, and the other option changes the closed list of ADR-0357, which is a Rule Challenge only the maintainer answers
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: What is the report's subcommand and which flags does it take?
  - options: `roundfix runs report` with `--all`, `--spec`, `--since`, `--until` and `--format`; `roundfix runs time` with the same flags; a flag of `roundfix runs causes` that adds the report to its output
  - adopted: `roundfix runs report` with `--all`, `--spec`, `--since`, `--until` and `--format` — the report holds outcomes and Spec counts as well as time, its flags are the ones `runs list`, `runs causes` and `corrections report` already use, and a flag of `runs causes` would change a command this PRD keeps as it is
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: Which User Config key names the Machine Label?
  - options: `runs.machine_label`; `store.machine_label`; a new section with `machine.label`
  - adopted: `runs.machine_label` — the `runs` section already holds the machine-wide keys of Runs that only User Config sets, and a new section adds a decoder for one key
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: What does a share of time divide by when Tasks ran at once?
  - options: the sum of the seconds of all kinds plus the unattributed seconds; the elapsed time of the Runs
  - adopted: the sum of the seconds of all kinds plus the unattributed seconds — spans of Tasks that ran at once overlap, so shares of elapsed time would pass 100%, and over this sum the shares add to 100%
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: Under which Machine Label does a Run without a ledger count?
  - options: the label the reporting machine resolves now, with the number of such Runs stated; a group of its own with no label; left out of every figure
  - adopted: the label the reporting machine resolves now, with the number of such Runs stated — a Run Database never leaves its machine, the outcome and Spec figures of the first weeks need those Runs, and one group keeps the Runs of a Spec together
  - under: Project Config
  - answer: none yet

## Open Questions

1. The authorization record. Reserved: an authorization. The Supervisor writes `_authorization.md` with the operations `implement`, `commit`, `push`, `pull_request` and `merge` and the Governed Paths the TechSpec measures, quoting the maintainer's decision. Until it is approved, the default is that no tooling Task is decomposed and no delivery starts.
2. The release and the machines. Reserved: a release and an installation. Success Metrics 1, 2 and 4 start counting when the Roundfix installed on the Mac mini and on the droplet carries this Spec. The default is that no release is asked for here and the Supervisor chooses the release point; whether the Mac mini's installed Roundfix is updated while the adopter projects stay without updates is the maintainer's, through the Praetor.
3. The report outside a Git repository. The default is the delegated decision above: it does not join the Read-Only Run Commands. Making it one changes ADR-0357 and is a Rule Challenge for a later Spec.
4. The 90% of Success Metric 2. It comes from the hand derivation of 2026-12-09 and is the default until the first 14 days of ledger data say what the unattributed share really is.
5. The names of the subcommand, of its flags and of the User Config key of the Machine Label are settled by the Delegated Decisions of the TechSpec phase above. The JSON schema is `roundfix/delivery-report/v1`, after the form `roundfix runs causes` uses.
