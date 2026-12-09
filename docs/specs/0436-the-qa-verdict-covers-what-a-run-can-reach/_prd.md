---
spec: 0436-the-qa-verdict-covers-what-a-run-can-reach
status: active
created: 2026-12-09
surfaces: [cli, docs]
type: feat
---

# The QA verdict covers what a Run can reach

A person who reads a QA verdict learns almost nothing from it today. The QA gate runs inside the Run, before the Pull Request, the release and production exist, and every row that can only be proven later counts against the verdict. In the 30 days to 2026-12-09, 382 of the 434 Specs that 12 repositories archived closed `partial`, 2 closed `pass`, and 37 needed the QA Archive Override. This Spec makes the verdict of a Run cover what that Run can reach. A criterion proven only later becomes a **Post-Merge Check** with an owner and a deadline, the Daemon writes the machine facts it already holds into the report, a repository declares what its QA gate needs and the Daemon checks it before the QA Agent Session, and no row is skipped.

The maintainer decided the four rules on 2026-12-08 (decision 01a258bb, under `## Decisions`). What exists and what is new:

| Rule | Today | This Spec |
| --- | --- | --- |
| R1. Rows proven after the Run | Each of the 388 reports read carries a Pull Request row that no Run can observe, and a declared criterion stays a blocked row. They are 834 of the 909 rows that did not pass. The **Archive Record** keeps what waits as free text, with no owner, no date and no command that lists it | Those rows leave the matrix. The verdict is `pass` when every row the Run can reach passed, and each declared criterion is a Post-Merge Check that a command lists until someone closes it |
| R2. Machine facts | The Daemon holds each Task's runtime and model and audits the Governed Paths, and the QA Agent is still asked for both. In Specs 0429, 0430 and 0431 those rows ended blocked, unread or skipped | The Daemon writes both as rows before the Agent Session opens, and the Agent keeps them |
| R3. What the gate needs | 62 rows in 26 Specs were blocked by a missing service, store, host or toolchain, found only while the Agent ran a row | A repository declares those needs, and the Daemon checks them before the Agent Session and stops with the name of what is missing |
| R4. Skipped rows | A row may be `skipped` for a risk-based cut, and no code refuses a `pass` that holds one | The status is gone. A row is run, or blocked with a proved cause |

The count is `references/qa-verdict-census.md`, and `references/sources.md` holds the decision in full, what the product does today and the consultations.

**Four vortex Specs.** The maintainer asked why vortex Specs 0212, 0228, 0230 and 0231 needed the override while their reports show only the Pull Request row, and whether an old version or the status format explains it. Neither explains the four. In 0228, 0230 and 0231 the Run sandbox held no API and no workbench, so the Run's QA could not run. The Supervisor repeated the QA on its own machine and committed that report, which the Run cannot accept (ADR-0376: "A QA Report relies only on evidence its own Run produced, at its audited head, with executables inside its own Run Worktree."), so the archive needed the override. Their Pull Request row also names its source in Portuguese and not as the fixed text the exemption reads, so it would not have been exempt either. In 0212 the override answers the Run's own failed QA, and the report shown is a repetition outside the Run. R3 answers the first cause, and R1 removes the row whose exemption depended on that fixed text.

**Sources.** This Spec adopts the open Backlog Entry "The QA gate cannot read the model of a carried-forward Task" of 2026-12-08: R2 is its expected behavior. Two open entries stay apart. "A Run QA session starts the adopter backend with the main checkout's environment" of 2026-11-30 asks that the session's services start with the Run Worktree's environment or that Roundfix export a writable directory for them. That is how the session's environment is assembled, a different mechanism from the verdict. R3 makes its case stop before the Agent Session when the repository declares the storage, and leaves its cause open. "A Run Agent turn has no idle timeout, and QA report decision lines are not read" of 2026-12-08 concerns the Agent turn's budget and a line of the delivery status. Neither changes what a verdict means. The advisory judge also paired the adopted entry with three open entries: the reviewer session that resumes on the runtime's default model, the Delivery Retry that cannot leave out a stopped Run's Tasks, and a delivery-status test that ties on the Run start time. Each names a Run or a model and none concerns the QA Report, so the three stay apart.

**Order.** The Spec enters the queue after Spec 0434 and before the Spec on the test suite's performance. Specs 0432, 0433 and 0434 are not delivered when this plan is written. Spec 0434 changes the write-tasks skill and the record of owned skill versions, which this Spec also changes, so the Task Graph's `requires` names Spec 0434, whose own `requires` names the two before it.

## Project Constraints

- Identifier strategy: not applicable — nothing mints an identifier: a Post-Merge Check is addressed by its Spec and its place in the Archive Record, and a **Machine Fact Row** by a fixed label. Source: `docs/agents/domain.md`.
- Authentication and HTTP: applicable — Roundfix adds no endpoint and no authentication. The check of a **QA Environment Profile** may open a connection to a host the repository declared, only to learn whether it answers: it sends no credential and no repository content, and it reads whether a declared variable is set and never its value. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — this Spec adds ADR-0467, ADR-0468 and ADR-0469, which amend ADR-0088, ADR-0167, ADR-0240, ADR-0247 and ADR-0096; the Core Features quote them. The gate stays a Task of the graph that runs before the Pull Request (ADR-0088: "The Daemon's existing withholding — no gate begins while any Task is unsettled — is unchanged and remains correct"). A machine fact that fails still stops the gate before the Agent (ADR-0096: "withholds the Agent Session when a blocking fact is present"). An environment-blocked row keeps its rule (ADR-0080: "a row blocked only by the gate's environment does not cap the verdict when the report records equivalent observed or supervised evidence for it"), and so do the two network rows (ADR-0240: "An outside-evidence row that is blocked only because the sandbox denied network access is treated like the Pull Request row"). The QA Archive Override keeps its meaning (ADR-0154: "It is not a successful Run or an authorization to publish, merge, release or skip required checks."). An archived record keeps its bytes (ADR-0261: "Nothing pushes a new ref, and records already archived stay byte-identical."). A QA Report relies only on evidence its own Run produced (ADR-0376: "A QA Report relies only on evidence its own Run produced, at its audited head, with executables inside its own Run Worktree."). A declared-blocked row of a report already written is still matched to its declaration (ADR-0343: "A declared row matches the criterion it names."). ADR-0194 and ADR-0195 apply: a Machine Fact Row is written on every pass and is never a Carried Row. ADR-0256 applies: the skills that describe a changed command, key or report change with it. ADR-0467 also amends ADR-0104 on one point: a criterion declared with an owner and a deadline is recorded as a Post-Merge Check and not as a blocked row. The design also stays inside ADR-0093, ADR-0097, ADR-0117, ADR-0229, ADR-0249, ADR-0260, ADR-0262, ADR-0276, ADR-0278, ADR-0308, ADR-0345, ADR-0348, ADR-0355, ADR-0381, ADR-0457, ADR-0168, ADR-0183, ADR-0184, ADR-0265, ADR-0280, ADR-0295, ADR-0455 and ADR-0258. ADR-0091, ADR-0182, ADR-0210, ADR-0248, ADR-0251, ADR-0269, ADR-0272, ADR-0277, ADR-0335, ADR-0349, ADR-0156, ADR-0176, ADR-0377, ADR-0456, ADR-0237, ADR-0312, ADR-0299, ADR-0282, ADR-0459, ADR-0092, ADR-0120, ADR-0254, ADR-0440, ADR-0442 and ADR-0452 do not apply. The TechSpec's `## ADR Alternatives` relates each. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: owned skills, which are plugin declarations, two Baseline modules with the two agent guides they generate, and files that an earlier authorization bounded. express maintainer authorization: granted in the maintainer's decisions 01a258bb of 2026-12-08 and 01a258d5 of 2026-12-09, both quoted in the operative record, which the Supervisor writes. The first grants the qa-gate and write-tasks skills ("a mudança nos caminhos protegidos skills/qa-gate e skills/write-tasks"). The second grants these families, each skill with its copy under `.agents/skills/`: the PRD template and the write-prd skill; the archive-spec skill; the Roundfix skill and its references; the passages of the write-techspec and implement-task skills that describe the changed rows; the code and the tests of the Archive Record and of the mechanical stage; the checker's corpus and the coverage record; and the two Baseline clauses of Core Feature 16, with their modules, their guides and the files derived from them. The TechSpec measured the exact list below, which stays inside these families and goes with the plan's Pull Request; of the granted families it leaves the write-techspec and implement-task skills, the checker's corpus and the coverage record unchanged. The Makefile, the CI workflows, `go.mod` and this repository's Project Config stay untouched, and the Spec asks for no release and no tag ("Nada de Makefile, CI, go.mod, .roundfixrc.yml, release nem tag."). Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`; Spec-contained authorization record: `docs/specs/0436-the-qa-verdict-covers-what-a-run-can-reach/_authorization.md`; bounded files: `.agents/skills/qa-gate/SKILL.md`, `skills/qa-gate/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`, `.agents/skills/write-prd/SKILL.md`, `skills/write-prd/SKILL.md`, `.agents/skills/write-prd/references/prd-template.md`, `skills/write-prd/references/prd-template.md`, `.agents/skills/write-prd/references/unreachable-acceptance.md`, `.agents/skills/archive-spec/SKILL.md`, `skills/archive-spec/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/spec.md`, `.agents/skills/roundfix/references/settle.md`, `.agents/skills/roundfix/references/archive.md`, `.agents/skills/roundfix/references/implement.md`, `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/references/follow-up.md`, `.agents/skills/roundfix/references/modes.md`, `.agents/skills/roundfix/references/spec-delivery.md`, `internal/spec/archive.go`, `internal/speccheck/mechanical_test.go`, `internal/baseline/assets/modules/autonomous-work.json`, `internal/baseline/assets/modules/spec-workflow.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `docs/agents/autonomous-work.md`, `docs/agents/spec-routing.md`, `docs/agents/setup-context.json`.

## Goals

- A `pass` means that every row the Run could reach passed, so a `partial` or a `fail` again singles out a Spec that needs a person.
- Every criterion left for after the merge has an owner and a due date, and one command shows the open ones to whoever coordinates the repositories.
- The QA Agent is never asked for a fact the Daemon already holds, and a report never lacks the Task models or the governed-path audit.
- A QA gate that lacks a declared need stops before its Agent Session with the name of what is missing.
- Every planned row is run or blocked with a cause that a reader can check.

## User Stories

1. As a maintainer reading a QA verdict, I want `pass` to mean that everything the Run could reach passed, so that the verdict tells a Spec that needs attention from one that does not.
2. As the session that coordinates the repositories, I want each criterion left for after the merge listed with its owner and its due date, so that none is forgotten as the production rows of two indexus Specs were.
3. As a Supervisor, I want the QA Report to carry the Task models and the governed-path audit as the Daemon proved them, so that I never supply them from the Run store and archive with an override.
4. As an operator of a repository whose QA needs a service, a variable, storage or a host, I want the Run to stop before the QA Agent Session and name what is missing, so that no Agent turn is spent on a `partial` that I then repeat by hand.
5. As a Spec author, I want the Spec Consistency Check to report a declaration that lacks its owner or its deadline, so that where each criterion is proven is decided at authoring and not found by the gate.
6. As a reader of a QA Report, I want no row marked `skipped`, so that every planned row was run or is blocked for a cause I can read.

## Core Features

1. What a Spec declares. **Unreachable Acceptance** covers a criterion whose evidence needs a release, a deploy or a measurement in production, besides the network and a credential the repository cannot hold. Each declaration names, with its criterion, its reason and what satisfies it, an owner and a deadline. The owner is who proves the criterion: a role, a session or a project, never a person's contact detail. The deadline is a whole number of days counted from the merge. A PRD always carries the section: it holds the declarations or states that there is none. ADR-0467: "A criterion whose evidence exists only after the Run is declared under Unreachable Acceptance with an owner and a deadline, is never a row of the Run's matrix, and becomes a Post-Merge Check when the Spec is archived."
2. Where a Success Metric is proven. Every numbered Success Metric is either named by a declaration, and is then a Post-Merge Check, or verified in the Run as a row that no QA Task can waive. No metric is left without one of the two.
3. The Spec Consistency Check. It reports a PRD without the section, a declaration without an owner or a deadline, and a deadline that is not a whole number of days. The strict check that a Run starts with refuses such a Spec. The rule holds for a PRD committed from the change that delivers it; an older PRD is not reported.
4. The matrix of a Run. It holds no row for a declared criterion. A declaration is still a claim that the gate reads: a declared criterion that the Run can reach is a wrongly declared row and fails the gate, as today. With no open Pull Request the matrix holds no Pull Request row. ADR-0467: "With no open Pull Request the gate writes no Pull Request row: the delivery proves the Pull Request's controls, and the merge closes it." When a Pull Request is open, the gate observes it read-only, as today. The qa-gate skill and the QA prompt say so, and the write-tasks skill tells the author that a QA Task asks for neither kind of row.
5. The verdict. ADR-0467: "The verdict is `pass` when every row of the matrix passed." An environment-blocked row with equivalent evidence, a row blocked by a finding, the two network rows and a QA Task that limits its own scope keep the rules they have. A declared criterion makes no `partial`.
6. No skipped row. A planned row ends as `pass`, `fail` or blocked with its typed cause. The risk-based cut leaves the qa-gate skill. ADR-0467: "No row is `skipped`: a row the gate did not run is blocked with its proved cause, and a report that holds a `skipped` row settles nothing, whatever its verdict." Daemon settlement, `roundfix settle`, `roundfix qa-report accept` and `roundfix archive` refuse such a report and name each skipped row. In a Run the Daemon returns the QA turn once so that the Agent gives the row a status, as it does today for a row written outside the Results table, and the QA Task fails when the row is still skipped.
7. Machine Fact Rows. ADR-0468: "Before the QA Agent Session opens, the Daemon writes into the seeded QA Report one Machine Fact Row for each machine fact it proved." Two facts are rows. The governed-path audit covers every Task commit of the Spec, those of earlier Runs included, and passes when each changes a Governed Path only inside the Spec's authorization. An authorization that bounds no path is audited too: the row then passes when no Task commit changes a Governed Path. The Agent Selections row names, for each Task, the Run that completed it and the runtime, the model and the reasoning effort that Run recorded. ADR-0468: "A Task carried forward from an earlier Run is read from the Run that completed it." A Task settled outside a Run is named as such. A fact the Daemon cannot establish is a row blocked with its cause.
8. The Agent keeps them. ADR-0468: "The Agent keeps a Machine Fact Row as written and never repeats its check; a report whose Machine Fact Row was changed or removed settles nothing." A QA Requirement about the runtime or the model of a Task is answered from the row, in the Run. The qa-gate skill no longer asks the Agent to audit a Task commit by command. A fact that fails stops the gate before the Agent, as today.
9. The QA Environment Profile. ADR-0469: "Project Config may hold a QA Environment Profile: the services, the environment variable names, the storage and the hosts that the repository's QA gate needs." A variable passes when it is set in the environment the QA Agent Session receives. ADR-0469: "The check reads whether a variable is set and never its value." A storage entry is a directory, given as a path or as the name of a variable that holds it, and passes when the QA Agent Session can write to it. A host passes when it accepts a connection that the session is allowed to open. A service passes when the readiness command the repository declared for it exits zero within its time limit. A malformed profile is refused by name when Project Config is read. ADR-0469: "A repository that declares no profile is checked for nothing."
10. The stop. ADR-0469: "The Daemon checks every entry after the mechanical stage and before the QA Agent Session, and when one is missing it opens no Agent Session and writes no `partial`." A Delivery Queue item parks in the environment Park Class with a reason that names each missing entry by its kind and its name. Its next action says to provide them and run the Delivery Retry, and does not offer the QA Archive Override. A Run outside the queue ends unresolved with the same reason. The retry keeps the completed Tasks and repeats the check. An environment-blocked row that the profile did not foresee still parks the item as today, and that park's next action also names the profile.
11. What the archive records. The Archive Record of a Spec lists its Post-Merge Checks, each with its criterion, its owner, its deadline and what satisfies it, whatever the QA verdict and also under a QA Archive Override or a Declared QA Decline. A cancelled Spec records none.
12. The list. One read-only command lists the open Post-Merge Checks of a repository: the Spec, the criterion, the owner, the due date, whether it is overdue and what satisfies it, in text and in JSON. The due date is the day of the merge plus the deadline. The status view of the **Follow-up Command** shows how many checks are open and each overdue one. ADR-0467: "A Post-Merge Check stays open until someone closes it with evidence, and an open one is listed with its owner and its due date." An overdue check blocks no Run, no delivery and no release.
13. Closing a check. One command closes a check of a Spec as met, with its evidence, or as not met, naming the Finding or the Backlog Entry that records what was found. It records the day and who closed it. ADR-0467: "Closing a check never rewrites an Archive Record." The closure is a tracked file that the person or the session commits; the command commits nothing. A closed check leaves the list, and closing one twice is refused.
14. What was written before. ADR-0467: "A report written before this decision reads as before: its pre-PR Pull Request row and its declared-blocked rows keep the rules of ADR-0167, ADR-0240 and ADR-0343." A declaration without an owner and a deadline, which only an older PRD may hold, is archived as an `unproven` entry as today and is not listed. No Archive Record already written changes.
15. The skills, the guides and the glossary. The qa-gate and write-tasks skills state the rules above. The PRD template, the archive-spec skill, the references of the Roundfix skill that describe the archive, the settlement, the QA Report, the status view, Project Config and the two new commands, and the passages of the write-techspec and implement-task skills that describe the changed rows change with them. The user guide describes the profile, the two commands, the new section of the status view and the rules for the rows of a QA Report. The glossary gains the three new terms and the revised definitions of the four it changes. The settlement table that three skills share keeps its bytes unless all three change alike.
16. The two Baseline clauses. This repository owns the Baseline, and two of its clauses describe the rows this Spec changes. The clause on the order of a delivery, in the autonomous-work guide, says that the row blocked only because no Pull Request is open never decides a qualifying `partial`. The clause on outside evidence, in the Spec routing guide, says to declare a criterion that needs the network or an open Pull Request. Both are reworded: the first says that the gate writes no Pull Request row when none is open and that the older rule holds for a report already written, and the second says what a declaration covers and that it names an owner and a deadline. Each clause keeps its identity, so a repository receives the new wording at its next Baseline update as a change of the clause it already holds, never as a removal and an addition. No other clause changes. This is the fifth implementation Task of the Spec.

## User Experience

The wording below shows the content. The TechSpec fixes the exact text and the command names.

A declaration in a PRD:

```markdown
- criterion: Success Metric 4
  reason: the count needs 30 days of archives after the release reaches the adopters
  satisfied-by: the census repeated over those 30 days
  owner: the Supervisor of this repository
  due: 45
```

The rows the Daemon writes before the QA Agent Session:

```text
| # | Status | Provenance |
| M1 | pass | Machine Fact Row: governed-path audit; 4 Task commits, 2 Governed Paths, all inside the authorization |
| M2 | pass | Machine Fact Row: Agent Selections; task_01 run_A codex / gpt-6.1-sol / high; task_02 run_B codex / gpt-6.1-sol / high |
```

The park when the profile is not met:

```text
Park: 0500 environment: QA Environment Profile not met: variable PAYMENTS_API_URL is not set; service backend did not answer in 30s
  next: provide them, then run roundfix deliver retry 0500
```

The list:

```text
Post-merge checks: 3 open, 1 overdue
  0498  Success Metric 4          owner: the Supervisor of this repository  due 2027-01-22
  0471  the release reaches npm   owner: the Supervisor of this repository  due 2026-12-01  overdue
```

- A repository with no open check sees one line that says so.
- A check of a Spec that is not merged shows no due date, only that it waits for the merge.
- A report with a skipped row is refused with the number of each such row and the sentence that a row is run or blocked with its cause.

## Non-Goals / Out of Scope

- Proving a Post-Merge Check by machine: Roundfix reads no release, no deploy and no production.
- Sending a message or a notification about a check. Whoever coordinates the repositories reads the list.
- Holding a Run, a delivery or a release for an overdue check.
- Listing or rewriting the `unproven` entries of Archive Records already written.
- A check that a person closes for the Pull Request of every Spec.
- Accepting a QA Report produced outside the Run, and any change to the QA Archive Override.
- Starting a service, creating a store or exporting a directory for the QA session, and how the session's environment is assembled.
- Checking the profile when the Run starts or before each Task, and a profile of one Spec.
- The Network-Denied Row, the Network-Prohibited Row and the equivalent-evidence rule of an environment-blocked row.
- A profile in this repository's own Project Config.
- Every Baseline clause other than the two of Core Feature 16, and the Makefile, the CI workflows and `go.mod`.
- The idle time of an Agent turn and the decision lines of a QA Report.
- The order of the delivery: the review, the repository gate, the required checks and the merge.
- A release with this Spec. None was asked, and the release follows the usual rules.

## Success Metrics

1. Success Metric: in a scratch Spec whose PRD declares one criterion with an owner and a deadline and whose reachable rows all pass, the Run's QA Report closes `pass` with no Pull Request row and no declared-blocked row, the QA Task settles `completed` without an override, and the Archive Record lists the Post-Merge Check. The list shows it open with its owner; after it is closed as met, the list no longer shows it and the Archive Record has the same bytes.
2. Success Metric: a QA Report that holds a `skipped` row is refused by `roundfix qa-report accept`, `roundfix settle` and `roundfix archive`, with a `pass` verdict and with a `partial` one, and each refusal names the row.
3. Success Metric: in a Run whose first two Tasks were completed by an earlier Run and carried forward, the seeded QA Report holds, before the Agent Session opens, the governed-path audit and the runtime, the model and the effort of every Task with the Run that completed it; a report in which one of those rows was changed is refused.
4. Success Metric: in a scratch repository whose profile declares one variable, one storage directory, one host and one service, with the variable unset, the QA Agent Session does not open, no QA Report with a `partial` verdict is written, and the item parks in the environment Park Class naming the variable and not its value. After the variable is set, the Delivery Retry runs the gate.
5. Success Metric: the Spec Consistency Check reports a PRD whose declaration lacks its owner, a PRD without the section and a deadline that is not a number of days, each by name; the strict check refuses the three; a PRD committed before the rule is not reported.
6. Success Metric, outside evidence: the QA Report of Spec 0430 of this repository, read from Git at the revision its Archive Record names, holds two skipped rows under a `partial` verdict, as `references/qa-verdict-census.md` counts. `roundfix qa-report accept` refuses it for those rows and names both.
7. Success Metric, outside evidence: the census of `references/qa-verdict-census.md`, repeated over the 30 days after the release that carries this Spec reaches the 12 repositories, counts fewer than 10 QA Archive Overrides, against 37, and reports the share of `pass` verdicts beside the 2 of 434 of the first count.

## Unreachable Acceptance

- criterion: Success Metric 7
  reason: the count needs 30 days of Specs archived after the release that carries this Spec reaches the 12 repositories, which no Run can wait for
  satisfied-by: the Supervisor of this repository repeats the census over those 30 days and records the result under `docs/references/`; owner, the Supervisor of this repository; deadline, 45 days after that release

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: no (0.25)
- unverified_assumption: no (0.10)
- market_question: no (0.06)
- verdict: not indicated
- stage: not run
- shape: not applicable

## Rule challenges

None.

## Glossary

- adds: **Post-Merge Check**
- adds: **Machine Fact Row**
- adds: **QA Environment Profile**
- changes: **Unreachable Acceptance**
- changes: **QA Report**
- changes: **Archive Record**
- changes: **Follow-up Command**

## Decisions

- 2026-12-08: Does Roundfix open a Spec with the four rules for the QA verdict: the row proven only after the merge becomes a check with an owner and a deadline, the gate proves the machine facts itself, a QA environment profile is checked before the Agent is spent, and a skipped row becomes a failure? — "Abrir, logo após a 0434 (Recomendado)" (the maintainer's decision 01a258bb-4e1f-7e13-994d-685133bae1ca, answering the request 01a258b8-0a8a-7640-8c52-74bc75958770). Its scope, verbatim: "o Roundfix escreve o plano (PRD, TechSpec, tasks) da Spec com R1 a R4 do seu esboço, incluindo as ADRs novas que emendam a ADR-0088, a 0167 e a 0240 e a mudança nos caminhos protegidos skills/qa-gate e skills/write-tasks (o _authorization.md lista esses caminhos citando esta decisão). Eu fecho o plano antes da fila. Entra na fila logo depois da 0434 e antes da Spec de desempenho dos testes. A conferência pós-merge (R1) precisa de dono e prazo e de um jeito de aparecer na ronda do Praetor, para não repetir o Indexus 0084. Confira também por que o Vortex 0212, 0228, 0230 e 0231 pediram override só com a linha do PR (versão antiga ou formato do status) e diga no plano. Release e deploy da versão seguem as regras de sempre." The whole message is in `references/sources.md`, section 1, and the second decision follows it there.
- 2026-12-09: Does the maintainer grant the Governed Paths beyond the qa-gate and write-tasks skills: the PRD template and the write-prd skill, the archive-spec skill, the Roundfix skill and its references, passages of the write-techspec and implement-task skills, the code and the tests of the Archive Record and of the mechanical stage, the checker's corpus and the coverage record, with the copies under `.agents/skills/`? — "Todos, lista medida no PR (Recomendado)" (the maintainer's decision 01a258d5-966d-7d72-b30b-a47339fa4e54, answering the request 01a258d0-f53d-7951-8197-c27e4d5a72ff). Its scope, verbatim: "Todos os caminhos listados entram no _authorization.md, citando esta resposta. A lista exata e medida vai com o TechSpec no PR do plano, e o Praetor confere que não passa do que foi listado."
- 2026-12-09: Are the two Baseline clauses, the one on no open Pull Request in `docs/agents/autonomous-work.md` and the one on a criterion that needs the network or an open Pull Request in `docs/agents/spec-routing.md`, reworded in this Spec or in another? — "Reescrever nesta Spec (Recomendado)" (the same decision). Its scope, verbatim: "As duas cláusulas são reescritas nesta Spec, mantendo a identidade, como 5ª Task."
- 2026-12-09: Does the maintainer confirm the reading of R1: the Pull Request row leaves the matrix and the merge closes it, and an owner and a deadline are only for a release, a deploy and a measurement in production? — "Confirmo (Recomendado)" (the same decision). Its scope, verbatim: "A regra da R1 vai no PRD e nas ADRs 0467 a 0469. Nada de Makefile, CI, go.mod, .roundfixrc.yml, release nem tag."
- delegated: 2026-12-09, prd
  - question: What becomes of the Pull Request row, which each of the 388 reports carries?
  - options: with no open Pull Request it leaves the matrix, the delivery proves its controls and the merge closes it; it becomes a Post-Merge Check that a person closes for every Spec; it stays a row and stays exempt
  - adopted: with no open Pull Request it leaves the matrix, the delivery proves its controls and the merge closes it — the Delivery Queue merges only after the review and the required checks, and a check closed by hand for every Spec would be about 430 a month whose answer the merge already gives
  - under: Project Config
  - answer: 2026-12-09, kept — "Confirmo (Recomendado)"
- delegated: 2026-12-09, prd
  - question: How does the Spec Consistency Check require the mark of a criterion proven after the Run?
  - options: the Unreachable Acceptance section is mandatory and each declaration names an owner and a deadline, and an undeclared Success Metric is a row of the Run; each Success Metric carries a field of its own that says where it is proven; the check reads only the form of the declarations that exist
  - adopted: the Unreachable Acceptance section is mandatory and each declaration names an owner and a deadline, and an undeclared Success Metric is a row of the Run — code cannot tell that a sentence needs production, so the author states it, and a metric is then never left without a place where it is proven
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: In what form does a declaration state its deadline?
  - options: a whole number of days counted from the merge; a calendar date; either
  - adopted: a whole number of days counted from the merge — a plan may wait for weeks in the queue, and a date written at authoring is then past
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: Where is the closure of a Post-Merge Check recorded?
  - options: in a tracked file of its own, while the Archive Record keeps its bytes; in the Archive Record; in the Run store of the machine that closed it
  - adopted: in a tracked file of its own, while the Archive Record keeps its bytes — an Archive Record already written never changes, and a store on one machine is not seen by the session that coordinates the repositories from another
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: Can a Post-Merge Check close when its criterion was not met?
  - options: yes, as not met, naming the Finding or the Backlog Entry that records what was found; no, a check closes only when it is met
  - adopted: yes, as not met, naming the Finding or the Backlog Entry that records what was found — a criterion that production contradicts would otherwise stay open for ever or be closed as met, and the two indexus Specs show that this happens
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: Are the `unproven` entries of the Archive Records already written listed as checks?
  - options: no, only a declaration with an owner and a deadline is a check; yes, listed without an owner and a date
  - adopted: no, only a declaration with an owner and a deadline is a check — the older entries have neither, a record already written keeps its bytes, and several hundred of them would bury the checks that have both
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: Does an overdue Post-Merge Check hold anything?
  - options: no, it is listed as overdue and blocks nothing; yes, it holds the next release of the repository
  - adopted: no, it is listed as overdue and blocks nothing — the work it would hold is not the work that proves it, and the maintainer asked for a check that appears in the coordinator's round
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: What does a Run do with a QA Report that still holds a skipped row?
  - options: the Daemon returns the QA turn once and the QA Task fails when the row is still skipped; the QA Task fails at once
  - adopted: the Daemon returns the QA turn once and the QA Task fails when the row is still skipped — a slip of form should not cost a whole Run, and the Daemon already does this for a row written outside the Results table
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: Does this repository declare a QA Environment Profile for itself?
  - options: no; yes, with the toolchains its QA uses
  - adopted: no — its Project Config changes only by the maintainer's decision, and its QA needs no service, store or host
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, prd
  - question: Does this Spec adopt the Backlog Entry about the QA session that starts the adopter backend with the main checkout's environment?
  - options: no, it stays open, and R3 only makes its case stop before the Agent Session; yes, and Roundfix exports a writable directory for each declared storage entry
  - adopted: no, it stays open, and R3 only makes its case stop before the Agent Session — the entry asks how the session's environment is assembled, which the four rules do not hold, and providing the storage would add a feature the decision did not ask for
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: Where is the closure of a Post-Merge Check recorded, and how is a check addressed?
  - options: in `docs/references/post-merge-checks/<slug>.md`, one file per Spec, with a check addressed by its Spec and its position in the Archive Record; in a file beside the Archive Record under the History Root; in a new folder under `docs/`
  - adopted: in `docs/references/post-merge-checks/<slug>.md`, one file per Spec, with a check addressed by its Spec and its position in the Archive Record — the History Root holds only Archive Records, and a new folder would be a layout variation that every repository would have to declare
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: Which commands list and close a check, and does a session run them without a permission prompt?
  - options: `roundfix post-merge list` and `roundfix post-merge close`, with `roundfix post-merge` an entry of the Flow Command List; the same commands as a Named Exclusion, which asks first; a flag of `roundfix follow-up` and of `roundfix archive`
  - adopted: `roundfix post-merge list` and `roundfix post-merge close`, with `roundfix post-merge` an entry of the Flow Command List — the session that coordinates the repositories reads the list in its round, and the commands that write a tracked file without committing, such as `roundfix archive` and `roundfix settle`, are entries already
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: How is the day of the merge read?
  - options: as the committer day, in UTC, of the commit that added the Archive Record on the first-parent history of the default branch; as the `archived` date of the record; as a field written into the record after the merge
  - adopted: as the committer day, in UTC, of the commit that added the Archive Record on the first-parent history of the default branch — the record is written before the merge and never rewritten, and the delivery proof already finds that commit
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: From which PRD on does the Spec Consistency Check ask for the section, the owner and the deadline, and under which finding code?
  - options: from the commit that adds a new reference of the write-prd skill, `unreachable-acceptance.md`, under the existing `SC-UNREACHABLE-UNREAD`; from a fixed date compared with the PRD's `created` field; under a new finding code
  - adopted: from the commit that adds a new reference of the write-prd skill, `unreachable-acceptance.md`, under the existing `SC-UNREACHABLE-UNREAD` — the check already dates three rules by the commit of a skill reference, a repository then gets the rule with the skill that explains it, and the existing code already reports a declaration that lacks a field, so no corpus record changes
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: How does a reader detect a Machine Fact Row that was changed or removed?
  - options: the Daemon seals the rows with a digest in the report's front matter, the shared rule checks the seal, and Daemon settlement compares it with what it seeded; only Daemon settlement compares the rows; every reader computes the facts again
  - adopted: the Daemon seals the rows with a digest in the report's front matter, the shared rule checks the seal, and Daemon settlement compares it with what it seeded — `roundfix settle`, `roundfix qa-report accept` and `roundfix archive` cannot read the Run store of another machine, and one rule must serve the four readers
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: Does the qa-gate skill keep the command audit of Task commits anywhere?
  - options: only for a gate whose seeded report holds no governed-path Machine Fact Row, which is a QA Task executed outside a Run; nowhere, which also changes `skills/baseline_skill_contract_test.go`, a Governed Path outside the grant
  - adopted: only for a gate whose seeded report holds no governed-path Machine Fact Row, which is a QA Task executed outside a Run — no Daemon writes the row there, so dropping the audit would leave that gate without one, and the Agent of a Run is never asked for it
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: What does the Daemon leave behind when the QA Environment Profile is not met?
  - options: no QA Report, a QA Task settled as failed with the reason, and a park with its own blocker in the environment Park Class; a QA Report with a `fail` verdict that records a refusal
  - adopted: no QA Report, a QA Task settled as failed with the reason, and a park with its own blocker in the environment Park Class — no requirement was measured, so there is no report to accept, to import in the next Run or to archive
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: Is a declaration without an owner and a deadline still a row of the matrix?
  - options: yes, a row blocked as declared, as today, which only an older PRD holds; no, and the Archive Record lists it as `unproven` under every verdict
  - adopted: yes, a row blocked as declared, as today, which only an older PRD holds — the Archive Record writes `unproven` only under a `partial`, so removing the row would lose the criterion, and an older Spec keeps the reading it was written for
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, techspec
  - question: Does an open or overdue check change the state of the status view?
  - options: no, the view counts the checks and keeps its state; yes, an overdue check makes the state `work_found`
  - adopted: no, the view counts the checks and keeps its state — a check holds no Run, no delivery and no release, and a session that continues unattended must not treat it as work to start
  - under: Project Config
  - answer: none yet
- delegated: 2026-12-09, tasks
  - question: How does the mechanical stage audit a Spec with no authorization record without changing a Governed Path outside the grant?
  - options: keep the `tooling authorization` skip only when the request holds neither an authorization record nor a Task commit, so `internal/speccheck/constraints_characterization_test.go` keeps its bytes; ask the maintainer to widen the grant to that test file
  - adopted: keep the `tooling authorization` skip only when the request holds neither an authorization record nor a Task commit, so `internal/speccheck/constraints_characterization_test.go` keeps its bytes — that test builds a request with no Task commit, where the audit has nothing to read either way, and the grant stays the list the maintainer's decision 01a258d5 measured
  - under: Project Config
  - answer: none yet

Autonomous route: no person present; decisions taken from the maintainer's decisions 01a258bb of 2026-12-08 and 01a258d5 of 2026-12-09, the outline of four rules the first names and the Supervisor's brief of 2026-12-08, all in `references/sources.md`.

Settled from those sources: the profile is checked before the QA Agent Session and at no other moment, and a missing entry parks the item instead of writing a `partial`, which are the words of R3; the two machine facts of R2 are the Task models and the governed-path audit; a criterion that waits is carried in the Archive Record and listed by a command, as the brief asks, because the session that coordinates the repositories reads Roundfix commands. No deadline from a client, a law or a measurement applies to this Spec.

See ADR-0467, ADR-0468 and ADR-0469. The maintainer's decision asks for these changes, so the amendments of ADR-0088, ADR-0167 and ADR-0240, which it names, were not put as Rule Challenges. Neither were the amendment of ADR-0096, which is rule 2 of the decision, and that of ADR-0247, which follows from the owner and the deadline the decision requires of a check. The risk-based cut of the qa-gate skill leaves by rule 4.

## Open Questions

None. The maintainer answered the two Reserved Questions on 2026-12-09; the answers are the dated lines under `## Decisions`.
