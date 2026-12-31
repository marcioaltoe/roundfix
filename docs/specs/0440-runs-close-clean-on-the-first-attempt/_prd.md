---
spec: 0440-runs-close-clean-on-the-first-attempt
status: active
created: 2026-12-09
surfaces: [cli, docs]
type: feat
---

# A Task turn runs the Hand-Back Check, a Result Gap does not settle completed, and a failing integrated tree returns to a Task

From 02/12 to 09/12/2026, 71 of 193 Implement Runs reached Clean. Three of the measured causes are born in the Agent's turn and are found too late. The repository Verification failed at settlement in 34 Runs (18.4 hours), and in a sample of 36 of those logs 11 were lint, format, dead-export or architecture rules that the Agent was told not to check. Of the 10 QA Reports that could still be read for the Runs that failed the QA verdict, 3 found a gap that a Task's own `## Result` had already written, and 2 found the repository Verification failing before the gate built its matrix. This Spec is the second Spec of Idea 0440 and the first to be delivered. It lets the Agent run a short declared check before it hands back, stops a Task whose Result admits an unmet criterion at that Task, and returns a failing integrated tree to a Task and never to the QA gate.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. A Result Gap is known by its Task and its own text, and the Hand-Back Check is one declared command of a repository. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work changes what an Agent runs in its worktree, what the Daemon reads and runs on local Git worktrees, and what local commands print. No endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0480, ADR-0481 and ADR-0482 are this Spec's decisions. ADR-0480 amends ADR-0257 by the maintainer's change answer to the Rule Challenge recorded below, and keeps the rest of it: the Agent still runs neither selected command. ADR-0257: "the Agent runs focused tests of the packages it changed and neither selected". The Hand-Back Check comes after the whole test units of ADR-0470 and replaces none of them. ADR-0470: "name filter may speed the loop and never closes it". ADR-0481 adds a Settlement Check and keeps the one repair. ADR-0038: "allows one repair, and settles the Work Item from the second verdict". It follows ADR-0182 and ADR-0361, by which a failed Settlement Check returns in that repair. ADR-0182: "A failed Settlement Check is a Verification failure. Its diagnostics return to". It keeps ADR-0458 for a Decision Needed Line that stands alone. ADR-0458: "line neither fails the Task nor parks the Run." It keeps ADR-0317, by which a Result Status Note contradicts nothing, and ADR-0057, by which the Daemon alone writes a Task's status. ADR-0482 amends ADR-0342 and ADR-0096 for a Task Graph with a QA gate, because the approved Idea of this folder and the Supervisor's brief ask that the integrated tree be checked before QA and that a failure return to a Task; a graph without a QA gate stays as ADR-0342 decided. ADR-0342: "Settlement Checks see one Task's tree, so two Tasks of one Wave can each pass". ADR-0096: "withholds the Agent Session when a blocking fact is present". An Unobserved Verification of the integrated tree stays unknown. ADR-0111: "Roundfix therefore separates a command's verdict from the runner's ability to". The line the Agent writes about the Hand-Back Check is its own claim and no gate, as ADR-0346 treats the Loaded Skill List. ADR-0346: "Making the Loaded Skill List a Verification gate would refuse". Readers of Run Events keep their tolerance for the fields a settlement event gains. ADR-0008: "replay renderers must treat unknown kinds and unknown payload fields as skippable, never as errors". The Cause Classes and their signatures do not change. ADR-0214: "which is counted and reported, never folded into a class". The Roundfix Skill describes every changed surface in the same Spec, as ADR-0256 requires. ADR-0136, ADR-0148 and ADR-0406 are listed only because the Idea cites them for its other two Specs: this Spec changes neither the Repeated Failure signature nor the Verification prober. ADR-0030, ADR-0033, ADR-0056, ADR-0098, ADR-0117, ADR-0135, ADR-0159, ADR-0160, ADR-0166, ADR-0258, ADR-0284, ADR-0292, ADR-0349, ADR-0399, ADR-0453, ADR-0455, ADR-0468 and ADR-0469 are listed only to record why they do not apply: each cites a listed ADR for a matter this Spec leaves as it is, namely the Run logs and the Run Event Journal, the Verification capacities and the order of declared commands, the red repository a frozen authorization opens, the undeclared paths of a Task, the planning text a carried Task binds, the secret scan, the stage that checks a defect, the QA rerun classes, the Release Ceiling, the nested carriers the Baseline inventories, what a Task settlement runs in this repository, the strict check before a delivery starts, and the Machine Fact Rows and the QA Environment Profile, which the QA gate still writes and checks after the Integrated Repository Verification has passed. ADR-0483 is the fourth decision of this Spec, taken by the TechSpec: the returned Task is recorded by a Return Commit that Task Carry-Forward carries after the Task's settlement commit, which keeps the case ADR-0170 decided for a Task already completed on its target. The new Baseline decision is reported as missing through the route of ADR-0372. Source: `docs/agents/domain.md`. ADR-0473 does not apply: it decides the Idle Turn and the reading of the QA report's decision lines, which this Spec does not change; it is listed only because it cites ADR-0458.
- Tooling authority: applicable — protected tooling mutation authorized: the `implement-task` skill pair and the Roundfix skill's `SKILL.md` pair and three references, which are plugin declarations; the Baseline catalog sources of the decision, which are the decision list, two modules, the five built-in profiles and the guide template with its token index; the two formatter goldens the digest command rewrites; the three files of this repository the Baseline writes from them; the contract test that pins the `implement-task` text; and the four Baseline test files whose fixtures answer every required decision. The maintainer granted it on 2026-12-09 (ai-memory message 01a25bff-0baa-72c1-876e-6e03c3dad135), and the Spec-contained record is `approved` with that date, as `## Decisions` records. No Makefile, CI workflow, `go.mod`, lint configuration or Project Config change is proposed. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`; Spec-contained authorization record: `docs/specs/0440-runs-close-clean-on-the-first-attempt/_authorization.md`; bounded files: `.agents/skills/implement-task/SKILL.md`, `skills/implement-task/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/implement.md`, `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/references/baseline.md`, `internal/baseline/assets/decisions.json`, `internal/baseline/assets/modules/core.json`, `internal/baseline/assets/modules/spec-workflow.json`, `internal/baseline/assets/profiles/go-cli-tui.json`, `internal/baseline/assets/profiles/go-cli-typescript-monorepo.json`, `internal/baseline/assets/profiles/python.json`, `internal/baseline/assets/profiles/rust-cli.json`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `internal/baseline/assets/templates/index.json`, `internal/baseline/assets/templates/guides/agent-instructions.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/agent-instructions.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`, `docs/agents/agent-instructions.md`, `docs/agents/spec-routing.md`, `docs/agents/setup-context.json`, `skills/baseline_skill_contract_test.go`, `internal/baseline/plan_test.go`, `internal/cli/baseline_plan_test.go`, `internal/cli/baseline_human_test.go`, `internal/cli/baseline_release_gate_test.go`. The list bounds Governed Paths only, and the TechSpec measured it.

## Goals

- A failure of a repository's convention checks reaches the Agent while its turn is open, and no longer spends the Task's one repair at settlement.
- A Task whose own Result says an acceptance criterion is unmet, deferred or blocked does not settle completed. It stops at that Task, with the question shown to the person who can answer it.
- A QA gate never starts on an integrated tree that fails the repository Verification, and a Delivery Retry after such a failure works on a Task and does not repeat a QA refusal.
- The cost is small and can be read: at most 120 seconds per turn for the check, no repository Verification added to a Run, and the outcome and seconds of every check recorded with the Run.

## User Stories

1. As the maintainer of an adopter repository, I want to declare the convention checks my repository Verification enforces as one short command, so that an Agent finds a lint, format, dead-export or architecture failure before it hands back.
2. As an Agent in a Daemon-assigned Task turn, I want the skill and the prompt to name the one check I run before handing back and its bound, so that I neither skip it nor run the repository Verification in its place.
3. As a Supervisor, I want a Task whose Result admits an unmet criterion to return to its Agent once and then stop with a decision line in the queue's status, so that I answer the question before a QA gate is spent on it.
4. As a Supervisor, I want a failing integrated tree to return to a Task, so that the next Run changes the code and no QA Report records a failure QA did not cause.
5. As the maintainer, I want to read for each Run whether the check ran, what it cost and how it ended, so that I can shorten a slow declaration and judge whether the check pays.

## Core Features

1. A repository declares its **Hand-Back Check**: one command that runs its convention checks, such as lint, format, dead exports and architecture rules, and runs no test suite, or the statement that it has none. It is a Baseline decision beside the repository Verification and the Incremental Verification. The Baseline Command asks for it at adoption and at update, shows a missing decision in its preview, and never treats omission as an answer. The guide that names the two Verification tiers names the declared command, or says that none is declared.
2. The Baseline Command refuses a Hand-Back Check equal to the repository Verification or the Incremental Verification the same repository selected, and names the tier it equals.
3. Before an Agent hands a Daemon-assigned Task back, it runs the declared Hand-Back Check once its work and its whole test units are done. It repairs what its own change broke and runs the check again. A repository that declares none adds nothing to the turn.
4. The Hand-Back Check is bounded to 120 seconds for each time it runs. The Agent stops a check that passes the bound, does not start it again in that turn, and hands back.
5. A failure the Agent's change did not cause, or one it cannot repair inside the Task's slice, does not stop the turn. The Agent records it and hands back, and the Daemon's Verification decides the Task.
6. In the Verification Feedback repair turn, the Agent runs the Hand-Back Check again before handing back, under the same bound.
7. The Agent records the check in one line of `## Result` that begins `Hand-back check:` and states the outcome, one of `passed`, `failed`, `overran` or `not declared`, and the seconds it took. The Daemon carries the outcome and the seconds in the Task's settlement event. The line is the Agent's own claim: a missing line, or any outcome, neither fails nor delays a settlement.
8. In a Daemon-assigned turn the Agent still runs neither the Task's declared Verification, the repository Verification, the Incremental Verification nor the full suite. The Hand-Back Check is never called a Verification in any text.
9. The rule of ADR-0257 changes as the maintainer's answer of 2026-12-09 decided and ADR-0480 records. One Task changes every text that carries the rule together with the behaviour: the `implement-task` skill, the Task prompt, the repair prompt and the Baseline's clauses in the core and Spec workflow guides. After it, each of those texts says the same thing about the Hand-Back Check.
10. This repository declares its own Hand-Back Check from commands it already has, and the declared command ends inside the bound on its tree.
11. A **Result Gap** is a line of a Task's `## Result` that begins, after an optional list marker, with `Criterion unmet:`, `Criterion deferred:` or `Criterion blocked:`, followed by the acceptance criterion and the reason.
12. The `implement-task` skill and the Task prompt require the Agent to write one Result Gap for each acceptance criterion its evidence does not support, and never to tick that criterion or describe the gap only in prose.
13. Reading the Result for Result Gaps is a Settlement Check of every attempt of every Task that is not the QA Task, in a Task Graph with or without a QA gate. The check reads only that form inside `## Result`. A Result Status Note, a Decision Needed Line, the Loaded Skill List, a checkbox and any other wording are not Result Gaps.
14. A Result Gap in the first verdict of an attempt returns to the same Agent Session as Verification Feedback, in the one repair turn, together with every other failure of that verdict. The feedback quotes each Result Gap and tells the Agent to meet the criterion and remove the line, or to keep the line and state the question in a Decision Needed Line.
15. A Result Gap in the verdict that settles the attempt settles the Task `failed`, with a reason that names each remaining Result Gap, and nothing of the attempt is committed. The Daemon journals one decision for each remaining Result Gap, and `roundfix deliver status` prints it as a `Decision needed:` line for the item, where it prints the Decision Needed Lines.
16. A Decision Needed Line with no Result Gap behaves as before: it is journalled and printed, and it neither fails the Task nor parks the Run.
17. In a Task Graph with a QA gate, the repository Verification of the integrated tree is the Run's **Integrated Repository Verification**. The Daemon runs it once in the Run Worktree, when every implementation Task is completed and integrated and before the QA gate starts, whenever a repository Verification is configured. It also runs in a Run that attempts only the QA gate.
18. A passing Integrated Repository Verification is the QA gate's repository Verification fact for that Run, and the gate does not run the command again. A Run of a gated graph runs the repository Verification on its integrated tree as many times as before this Spec.
19. A failing Integrated Repository Verification never reaches the QA gate: no QA Report is written and no QA Agent Session starts. The Daemon records the last implementation Task integrated into the Run Branch as `failed`, with a reason that names the integrated tree, the command and its diagnostics file, and the Run ends Unresolved with that Task's failure, never with a QA verdict.
20. The next Run of the Spec attempts that Task again before any QA gate, and the Task's first turn names the failed command and the diagnostics.
21. Three cases keep what they do today. A tree that the Run already recorded as failing the repository Verification before its first Task's work is not attributed to a Task. An Unobserved Verification of the integrated tree stays unknown. A Task Graph without a QA gate keeps its Integrated Repository Verification unchanged.
22. The user guide and the Roundfix Skill describe the Hand-Back Check and its declaration, the Result Gap and its decision line, and the Integrated Repository Verification before the QA gate. No Behavior Surface is excused.
23. A repository that has not updated its Baseline has no Hand-Back Check decision. Its Agents record `not declared` and its Runs otherwise behave as this Spec defines.

## User Experience

Declaring the check. A maintainer runs the Baseline Command at adoption or at the update stop. Its preview names the Hand-Back Check as a decision to take beside the two Verification tiers. The maintainer gives one command, or says the repository has none. A command equal to one of the tiers is refused with the tier's name. From then on the repository's guide shows the declared command where it shows the tiers.

A Task turn. The Agent finishes its work, runs each touched test unit whole, then runs the Hand-Back Check. On a failure its change caused, it repairs and runs the check again. It writes one line such as `Hand-back check: passed in 41s` in `## Result` and hands back. A check that reaches 120 seconds is stopped and recorded as `overran`. A repository with no declaration gives `not declared`. The Daemon then verifies the Task as it does today.

A Task with a gap. The Agent writes, for example, `Criterion blocked: the import rejects a file with no header — the fixture service is not reachable from this worktree`. At settlement the Daemon finds the line and returns it in the repair turn with any failed command. If the Agent meets the criterion and removes the line, the Task settles on its Verification. If the line remains, the Task settles failed, the Run ends Unresolved, and `roundfix deliver status` shows `Decision needed:` with the Spec, the Task and the remaining gap. The person answers in the plan, by changing the criterion or declaring it as Unreachable Acceptance, and a Delivery Retry attempts the Task again. A person may also settle the Task by hand with the Settle Command, which this Spec does not change.

A failing integrated tree. When the last implementation Task has integrated, the Daemon's progress shows the Integrated Repository Verification. On a pass the QA gate starts and does not run the command again. On a failure the progress names the Task the failure returns to, the command and the diagnostics file. The Run ends Unresolved, no QA Report exists for it, and the next Run starts at that Task.

## Non-Goals / Out of Scope

- The other two Specs of Idea 0440. Naming the owner of every failure and changing what a repeated repair does belong to the first Spec of the Idea, which is delivered later. The plan checks of `roundfix spec check` and the authoring requirements for what QA checks belong to its third Spec.
- What the Specs of Idea 0439 own: the Run Time Ledger and the Delivery Report, the stop at a second identical failure, and the reuse of a repository Verification already proven on an identical tree. This Spec skips no Verification on the strength of an earlier Run.
- What Specs 0436, 0437 and 0438 own: the QA verdict and its environment rows, the whole test units of a Task turn, and the Review Notes. The Idle Turn and the decision lines of the QA Report stay out of scope too: the maintainer's decision 160 of 2026-12-13 (ai-memory 01a2704b-20f9) deferred both from Spec 0438.
- A repair turn for a failing Integrated Repository Verification inside the same Run. ADR-0038 gives a Task one repair in the Agent Session that did the work. See Open Question 2.
- More than one repair turn for a Task, and any change to what the repair turn of a failed command receives.
- Reading the prose of a Result, a checkbox, or any text outside `## Result` for gaps, and any model that judges a Result.
- Changing the Settle Command, which a person runs after reading the Task.
- A Project Config key for the Hand-Back Check, a Daemon that runs the check or enforces its bound, and any check of what the declared command contains beyond the two refusals.
- Changing the Integrated Repository Verification of a Task Graph without a QA gate.
- The Cause Classes and the output of `roundfix runs causes`.
- The gates of the adopter repositories: their unstable tests, the tests that know a migration list and the time of their suites.
- Updating any adopter repository, and a release with this Spec. Both happen once, after the Specs the maintainer ordered, as the Decisions record.

## Success Metrics

1. Success Metric: in the 14 days after the adopter repositories update, among at least 30 sampled Task attempts that failed the repository Verification at settlement in repositories that declare a Hand-Back Check, at most 3 fail on a check their Hand-Back Check runs. The baseline is 11 of 36 sampled logs from 02/12 to 09/12/2026.
2. Success Metric: in the same 14 days, no QA Report of a Run that failed the QA verdict records a gap that a Task's Result of that Run already stated, or a repository Verification that failed before the gate's matrix. The baseline is 5 of the 10 QA Reports that could be read.
3. Success Metric: in the same 14 days, the settlement events of each repository that declares a Hand-Back Check show a median under 60 seconds for the check, and `overran` in at most 1 of 20 recorded outcomes.
4. Success Metric: the Run Clean rate over all Implement Runs of both machines is reported for the same 14 days beside its baseline of 37%, with the first-Run Clean rate of each Spec (50% on the mini) and the share of Task attempts that pass with no Verification Feedback (54% on the mini). The Idea's target of more than 70% belongs to its three Specs together and is not this Spec's acceptance.

## Unreachable Acceptance

- criterion: Success Metric 1
  criterion: Success Metric 2
  criterion: Success Metric 3
  criterion: Success Metric 4
  reason: each needs 14 days of real Implement Runs in the adopter repositories after they update Roundfix and their Baseline and declare a Hand-Back Check, which no Run of this Spec and no QA gate can produce.
  satisfied-by: after the update stop the maintainer ordered, the Supervisor reads the settlement events, the QA Reports and the Delivery Report of the 14 days that follow, samples the failed settlement logs as the baseline was sampled, and records the four numbers in a Finding of this repository.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: unsure (0.69)
- unverified_assumption: no (0.19)
- market_question: no (0.08)
- verdict: undecided
- stage: ran
- shape: changed — waiting for the Praetor's close. The Idea proposes turning "plan, turn and QA quality plus classification and Repeated Failure" into three ordered Specs: owner classification with the repeat repair, the turn that hands back green, and the provable plan. Adopter gate defects are routed to their own repositories.

## Rule challenges

- rule: ADR-0257, `docs/adr/0257-inside-a-run-the-daemon-is-the-only-full-gate-and-the-baseline-states-each-rule-once.md`, and step 3 of the Daemon-assigned handoff in `.claude/skills/implement-task/SKILL.md` (a Baseline-owned skill)
- imposes: inside a Run, the Task Agent runs only focused checks on the packages it touches, and never the repository's selected Verification, its incremental Verification or the full suite. The Daemon is the only full gate.
- prevents:
  - an Agent that runs the repository's lint, format, dead-export and architecture checks before handing back (11 of 36 sampled settlement failures);
  - catching a regression in another file before the one repair is spent;
  - the maintainer's "cumprir o make verify do repo antes de fechar".
- reading: the rule exists because in October the Go repository's agents ran the full suite 74 times and caught almost nothing the Daemon's gate missed. The fact it did not have: the adopters' gate now fails in 34 of 193 Runs (18.4 h), mostly on conventions and other-file regressions. The rule looks right about the full suite and out of date about cheap convention checks.
- options:
  - change (Recommended): the Agent runs a repository-declared pre-handback check (convention checks plus touched units, never the full suite) before handing back. Consequence: some Agent minutes per Task; ADR-0257 is amended; the Baseline skill changes through its owner.
  - keep: F2 is dropped. The Daemon instead runs the convention subset mid-turn as Verification Feedback, which needs an ADR-0038 reading.
  - retire: the Agent runs the full repository Verification before handing back. Consequence: ADR-0257's measured cost returns.
- asked: 2026-12-09, idea
- answer: change, 2026-12-09 ~14:25 BRT (DECISÃO DE MARCIO, ai-memory `01a25bc1-a418`, answering `01a25bbd-0f85`): "Gostei da opção de checagem curta antes, se for possível, e focar primeiro na performance do Roundfix".
- effect: F2 is a requirement of Spec B. Spec B amends ADR-0257 and the `implement-task` skill: before handing back, the Agent runs a repository-declared short check (convention checks plus the touched test units, never the full suite).

## Glossary

- adds: **Hand-Back Check**
- adds: **Result Gap**
- changes: **Integrated Repository Verification**

## Decisions

- 2026-12-09: What does Roundfix work on now? — "Enquanto isso, roundfix foca em performance. E os projetos vão precisar melhorar suite de testes para não termos absurdos." (the maintainer's decision, ai-memory message 01a25bb4, about 13:30 BRT).
- 2026-12-09: In which order do the plans and the deliveries go? — 0437 and 0432 continue, then 0438, 0439 A, 0440 B, 0441, 0444, 0439 B, the rest of 0440, 0436, 0442 and 0443, 0433, 0434. "Escreva os planos da 0439 A, 0440 B, 0441 e 0444 enquanto a 0438 roda, sem parar a fila." (the maintainer's decision, ai-memory message 01a25bbc-3498, about 14:02 BRT). The decision names this Spec as the second Spec of Idea 0440 and places it before the first.
- 2026-12-09: Does the rule of ADR-0257 stay for the Agent's turn? — Change. "Gostei da opção de checagem curta antes, se for possível, e focar primeiro na performance do Roundfix" (the maintainer's decision, ai-memory message 01a25bc1-a418, about 14:25 BRT, answering the Rule Challenge recorded above). Its scope, as relayed in the Supervisor's brief: before handing back, the Agent runs a repository-declared short check of convention checks plus the touched test units, never the full suite, and ADR-0257 and the `implement-task` skill are amended.
- 2026-12-09: What happens to a Result that admits a gap? — It returns to the Agent as Verification Feedback through the existing single repair. If the gap persists, the Task settles failed with `Decision needed`. The Daemon reads the Result at settlement with a detection rule this PRD defines, and ADR-0038 is read without amendment (the maintainer's decision, ai-memory message 01a25bce-0f80, about 14:40 BRT, as relayed in the Supervisor's brief).
- 2026-12-09: Does the maintainer grant the Governed Paths this Spec changes? — Granted: "Autorizar tudo (Recomendado)", with the scope "exatamente o alcance do pedido 01a25bfa-77a5: os 27 caminhos listados nele; as regenerações make skills-sync, -record-skill-versions, go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1, make baseline-digests e -record-skill-coverage; operações implement, commit, push, pull_request e merge da Spec 0440-runs-close-clean-on-the-first-attempt, sem release. Nada em Makefile, CI, go.mod ou lint. Outro teste ou guia que fixe o texto (ex.: internal/cli/baseline_documentation_contract_test.go, skill setup-context-driven) volta como pedido próprio." (the maintainer's decision, relayed by the Praetor in ai-memory message 01a25bff-0baa-72c1-876e-6e03c3dad135, 15:09 BRT, answering the request 01a25bfa-77a5-7d60-af58-e44924efa2df). It grants the 27 Governed Paths and the five regenerations of `_authorization.md`, approved with that date, and the operations implement, commit, push, pull_request and merge, with no release. Another test or guide that pins the changed text is not granted: it comes back as its own request, so a Task that finds one stops with a Decision Needed Line instead of editing it. This closes Open Question 1.
- 2026-12-09: When do the adopter repositories receive the change? — At one update stop after 0438, 0439 A, 0440 B, 0441 and 0444, with release v0.157.0 and a target of about 12 to 13/12 (the maintainer's decision, ai-memory message 01a25bcf-22bf, about 14:43 BRT, as relayed in the Supervisor's brief). It replaces the freeze of 12:51 BRT (ai-memory message 01a25b80). This Spec carries no release and no deadline of its own.
- 2026-12-09: Where does the Run Time Ledger record the Integrated Repository Verification of a Task Graph with a QA gate? — As a `repository_verification` span at the place `qa_gate`, where the ledger of `0439-runs-finish-clean-and-fast` records that command before this Spec. The place `integrated` stays the check of a graph without a QA gate, and this Spec changes no kind, place or figure of the ledger or of the Delivery Report (plan review by the Praetor, ai-memory 01a25c45-ba19, 16:28 BRT; settled from the kind table of that Spec's TechSpec and from the Non-Goals above, which leave the ledger and the report to Idea 0439).
- 2026-12-09: What does a carry do when it meets a returned Task a second time? — A returned Task the Item Branch already holds from the same Run is nothing to carry, and a returned Task that a later Run settled again carries again without refusal. The rule belongs to the shared carry rule of ADR-0483, so the Reconcile Command, the Implement Command's Preflight and the queue carry repeat alike, and Spec 0441 keeps only its tests of the repeat (plan review by the Praetor, ai-memory 01a25c45-ba19, from the 0441 amendment). Both refusals were confirmed in the code on 2026-12-09: a second carry inspects the returned Task again, because it is not completed on the Item Branch, and refuses the whole set on the Task's own moved file; and `spec.RecordCarryForward` refuses a Task file that already records provenance, which the file of a Task settled again still does.

Autonomous route: no person present; decisions taken from the Supervisor's brief of 2026-12-09 for the second Spec of Idea 0440, the Idea in this folder, the decisions quoted above, the Praetor's closure of the Idea, and the glossary, the accepted ADRs and the code read at `471c82ac`.

The Praetor's closure, ai-memory message 01a25bbe-0c88 of 2026-12-09 about 14:20 BRT, inside the maintainer's decision 01a25bbc-3498: "Ideias FECHADAS na direção recomendada … as perguntas não reservadas seguem a opção recomendada de cada Ideia." It closes Open Question 1 of the Idea in its recommended shape of three Specs, and the maintainer's order above sets which is delivered first.

The decisions those sources settle:

1. This Spec holds the Idea's features F2, F3 and F6 and keeps this folder. The Idea's F1 and F4, and its F5 and F7, are later Specs.
2. The Idea's Open Questions 2 and 4 are answered by the maintainer's decisions above. Its Open Questions 5, 6 and 8 belong to the other two Specs. Its Open Question 7 is reserved and stays with the Praetor; this Spec does not need it.
3. Checking the integrated tree before QA and returning a failure to a Task is F6 of the approved Idea and is asked by the brief. ADR-0482 therefore amends ADR-0342 and ADR-0096 with no new Rule Challenge.
4. The touched test units of a turn are the rule of Spec 0437. This Spec adds only the declared command, and lands after 0437 in the same section of the `implement-task` skill.
5. The decision line of a Result Gap is printed where Spec 0426 already prints the Decision Needed Lines. The Decision Needed Lines of Tasks already print there. The QA Report's lines do not: the maintainer's decision 160 of 2026-12-13 (ai-memory 01a2704b-20f9) deferred them from Spec 0438, and this Spec does not need them.
6. No open Backlog Entry and no unresolved Finding shares this context. The two Backlog Entries the Idea names concern the plan checks and stay for the Idea's third Spec.
7. This project's ai-memory inbox held no pending message when the phase began.
8. See ADR-0480, ADR-0481, ADR-0482 and ADR-0483.

- delegated: 2026-12-09, prd
  - question: Which number says that Runs close Clean on the first attempt, for the Idea and for this Spec's report?
  - options: the Run Clean rate over all Implement Runs of both machines, with the first-Run Clean rate per Spec and the Task attempts with no Verification Feedback reported beside it; the first-Run Clean rate per Spec alone; the Run Clean rate without the Runs stopped by hand and the owner deaths
  - adopted: the Run Clean rate over all Implement Runs of both machines, with the other two reported beside it — it is the number the maintainer set at 37%, it is the first KPI of Idea 0439, and every failed Delivery Retry counts against it; it is the option the Idea recommends
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: Where does a repository declare its Hand-Back Check?
  - options: as a Baseline decision beside the two Verification tiers, declared or declared absent; as a Project Config key the Daemon reads and puts in the Task prompt; in both places
  - adopted: as a Baseline decision beside the two Verification tiers — the Agent, who runs the check, already reads the tiers from the Baseline's guide, an older binary refuses a Project Config with a key it does not know, and every adopter runs the Baseline update at the one update stop
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: What is the time bound of the Hand-Back Check?
  - options: 120 seconds for each time it runs; 60 seconds; 300 seconds
  - adopted: 120 seconds for each time it runs — no convention check was timed, so the bound is set under the measured repository Verification medians of 186 to 908 seconds and at this repository's median target for a whole Task settlement; Success Metric 3 measures it
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: What does the Agent do when the Hand-Back Check fails for a cause outside its change or its slice, or passes the bound?
  - options: it records the outcome and hands back, and the Daemon's Verification decides; it stops the turn with a Decision Needed Line; it repairs whatever the check names, in any path
  - adopted: it records the outcome and hands back — the check is the Agent's own and gates nothing, a stop for every failure that was already in the tree would end more Runs than the check saves, and a repair outside the slice breaks the Task's bounds
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: By which rule does the Daemon detect that a Result admits a gap?
  - options: a fixed line form in the Result that the skill and the prompt require, one line for each unmet, deferred or blocked criterion; a word list over the prose of the Result; the fixed form plus every acceptance checkbox left unticked
  - adopted: a fixed line form in the Result — it is deterministic and reads only what the Result itself marks, as the Decision Needed Line does; a word list fails a Task on a sentence such as "no criterion is unmet", and the maintainer's decision names the Result and not the checkboxes
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: What does a failing integrated tree before the QA gate do, and which Task does it return to?
  - options: the check that the QA gate runs today moves ahead of the gate, a failure marks the last integrated implementation Task failed, the Run ends Unresolved and the next Run attempts that Task; the same, with one repair turn in the same Run in a new Agent Session; the QA refusal stays and only names its cause; the Daemon verifies each integration to find the Task that broke the tree
  - adopted: the check moves ahead of the gate, a failure marks the last integrated implementation Task failed and the next Run attempts it — it adds no repository Verification to a Run, keeps ADR-0038 as it is and ends the repeated QA refusal; a repair in a new Agent Session needs a Rule Challenge, and verifying each integration costs 186 to 908 seconds a step
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: How is the returned Task recorded so that Task Carry-Forward attempts it again?
  - options: a Return Commit on the Run Branch that only sets the task file to failed, which the carry transports after the Task's settlement commit; the carry reads the later settled failed event and drops the Task with every Task after it; the status is rewritten only in the Run Worktree
  - adopted: a Return Commit that the carry transports — the carry proves a Task from its committed blob and would hand a Task rewritten only in the worktree on as completed, dropping Tasks makes the Agent redo integrated work, and the Daemon stays the only writer of Task status (ADR-0483)
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: Where does the Integrated Repository Verification of a gated graph run relative to the hermetic facts of the mechanical stage?
  - options: after the hermetic facts pass, where the gate runs the command today, and not at all when one of them refuses the gate; before the mechanical stage in every Run
  - adopted: after the hermetic facts pass — it is the only order that adds no repository Verification to a Run, which Core Feature 18 and Goal 4 require, and running it first would add 186 to 908 seconds to every Run a hermetic fact refuses; ADR-0482 was aligned with it
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: What shape does the Hand-Back Check decision take in the Baseline catalog?
  - options: a required decision `handback.check` with no default and no suggestion, answered with a command or the literal `none`; the same with the suggestion `none`, which `--adopt-suggested` adopts; an optional decision with the default `none`
  - adopted: a required decision with no default and no suggestion — a suggestion or a default lets a routine update record `none` without anyone deciding, which Core Feature 1 forbids, and the id keeps the word Verification out of a check that is never one
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: Which command does this repository declare as its Hand-Back Check?
  - options: `make fmt-check vet`; `make fmt-check vet build skills-sync-check skills-check`; `make fmt-check`
  - adopted: `make fmt-check vet` — it took 6 seconds and then 1 second on a scratch copy, it is the convention part of what a Task settlement runs here, and the longer option runs the skills test package, which a Hand-Back Check may not
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: Which settlement does a Return Commit apply to when a carry repeats?
  - options: only the settlement it returned, known by the Run's own settlement commit or by the provenance the Task file records, so that any other Return Commit is nothing to carry; any Task completed on the checkout, as the plan first stated; only together with its settlement commit in the same set, never alone
  - adopted: only the settlement it returned — a Return Commit carried onto any completed Task would return again, at the next carry over the earlier Run, the Task a later Run settled, which undoes the carry the decision of 2026-12-09 asks for, and never carrying one alone drops the return of a Run that settled no Task of its own
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: Does the queue carry reach the Return Commit of a Run that settled no Task completed?
  - options: the queue carry reads the Return Commits of such a Run while its Run Worktree is present, and Task 04 adds that one selection rule and one test; a Run that attempts only the QA gate returns no Task and refuses the gate as today, which narrows Core Features 17 and 19; nothing changes and Success Metric 2 measures the case
  - adopted: the queue carry reads the Return Commits of such a Run while its Run Worktree is present — the queue passes over a Run that settled no Task completed before it reads a commit, so the return of a Run that attempted only the QA gate would never reach the Item Branch and the next Run would attempt the QA gate on the same failing tree; this option keeps Core Features 17, 19 and 20 as written
  - under: Project Config
  - answer: none yet

## Open Questions

1. Answered on 2026-12-09: the maintainer granted the Governed Paths of the record as the TechSpec measured them, as `## Decisions` records. The record `_authorization.md` is approved with that date.
2. Reserved (it needs a Rule Challenge on ADR-0038): should a failing Integrated Repository Verification before the QA gate be repaired once in the same Run, in a new Agent Session of the Task it returns to? Options: keep ADR-0038 and end the Run Unresolved, as this PRD requires (recommended for this delivery, because it needs no rule change and Success Metric 2 will show how often the case occurs); change ADR-0038 so that an integrated-tree failure gets one repair in a new Agent Session, which lets the same Run still end Clean. The default that applies until answered is the first, and the second stays outside this delivery.
3. Settled by the TechSpec: recording as `failed` a Task that settled completed and is integrated did not agree with the proofs of Task Carry-Forward, which would hand the Task on as completed. ADR-0483 records the return in a Return Commit that the carry transports, and the Daemon stays the only writer of Task status.
4. Settled by the TechSpec: the text of the `qa-gate` skill does not change, and its pair does not join the authorization record.
5. A gap the Agent writes only as prose is not read. The default is to measure it with Success Metric 2. If such gaps still reach QA after the 14 days, a Backlog Entry proposes the next rule.
6. Settled on 2026-12-09 by the Delegated Decision above: the queue carry passed over a Run that settled no Task completed before it read a commit, so the Return Commit of a Run that attempted only the QA gate did not reach the Item Branch through the queue. Task 04 makes the queue carry read the Return Commits of such a Run while its Run Worktree is present, and Core Features 17, 19 and 20 stay as written.
