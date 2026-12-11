---
type: feat
status: open
created: 2026-12-11
spec: null
reason: null
---

# The Supervisor validates the Delivery Queue with the Jev when the repository turns it on

## Opportunity

The maintainer decided on 2026-12-11 08:59 BRT (DECISÃO DE MARCIO, ai-memory message `01a264f9`, relayed by the Praetor), literally: "validar a fila com JEV deveria ser regra do baseline quando o JEV está ativado no roundfix."

The scope the decision states: when the Jev is active in the repository's Roundfix configuration, the Baseline requires the Supervisor session to validate the order of the Delivery Queue with the Jev before `deliver start` of a new Spec and when the queue changes (an item parked, a new Spec, a dependency between Specs), and to record the model, the questions and the result. Without the Jev active nothing changes. The plan goes to the Praetor before the queue.

It serves the Supervisor of an adopter that uses the Jev, and the person who decides the order of that adopter's queue.

The next step is the PRD of Spec 0453, in the release after the one that carries Spec 0452. No PRD exists yet.

## Value

The hypothesis is the one of the reference rubric: a Spec of one project can depend on another, and the delay of one stops the flow of the others. A judgment before the start shows which item a dated goal needs, which one is ready without the maintainer or a client, and which one blocks another Spec, before that item waits behind the rest. The order stays a human decision: the Jev only gives the inputs.

## Shape

Everything here is non-binding except the two recorded answers, which the PRD of Spec 0453 takes as given or takes back to the maintainer.

### Recorded answers

The Praetor answered in ai-memory message `01a26587-75c9-73d1-a823-7ba32ef00a4a` (2026-12-11 11:35 BRT). It closed both points without a new question to the maintainer, as technical details inside his decisions. They are the Praetor's answers, not the maintainer's own words.

1. The check is its own Spec, 0453, in the next release. It was planned inside Spec 0452 with the Coordination Protocol and was split off: Spec 0452 keeps only the protocol.
2. "Jev activated" means a Baseline decision of the repository, off by default, and on in the maintainer's own adopters. The PRD of Spec 0453 must say that when the decision is on and the environment holds no `TYPESAFE_API_KEY`, the Supervisor says that the Jev did not run and goes on without blocking the queue.

The authoring of Spec 0452 had recommended the other reading, a judge key set in the session with no new decision, and recorded it as a Delegated Decision. The supervising session read the question as a Reserved Question, and the answer above replaces that entry. A Reserved Question waits for the user, so the PRD of Spec 0453 confirms whether answer 2 stands as the Praetor gave it.

### The reference rubric

Read on 2026-12-11 in the Praetor's repository, `docs/jev/fila-de-entrega.md`. Per item of the queue:

| Question | Type | Asks |
| --- | --- | --- |
| goal | probability, one per dated goal | Without this item by the goal's date, does the goal stall or give a wrong result? |
| risk | score 0 to 2 | What happens if the item waits a week? 0 nothing; 1 a known gap; 2 wrong data to a client or a missed goal. |
| ready | probability | Does the item move now without the maintainer and without a client? |
| blocks | probability | If the item slips a day, does another Spec stop, in this queue or in another project? The known dependencies are listed. |

How the reference reads the answers:

- A probability above 0.7 is yes and below 0.3 is no. Between the two the evidence is not enough: check by hand.
- Needed by a goal and ready: the item stays in the queue with no question.
- Blocks above 0.7: the item goes ahead of the ones that block nothing and, when it stops, is chased at once. When the blocked Spec is in another project, both sessions are told.
- Needed and not ready: it becomes a chase to the session or a question to the maintainer.
- Goal below 0.3 and risk below 0.5: the item can wait a week.
- The Jev knows only what the state says. An item the maintainer already postponed stays postponed: his rule wins over the score, and the result says so.

The reference writes each item as one line in English with no client name, tax identifier, amount or credential, and types the dated goals by hand.

### What the authoring of Spec 0452 found

Read on 2026-12-11 by its Research Subagent. Check each point again when Spec 0453 is written.

- **No switch exists today.** The only Jev key of the configuration is the monthly ceiling, which is read from User Config and ignored in Project Config. The judge answers when one of three variables is set, read in this order: `ROUNDFIX_OPENROUTER_JUDGE_API_KEY`, `ROUNDFIX_OPENROUTER_API_KEY`, `ROUNDFIX_TYPESAFE_API_KEY` (ADR-0239). It also needs the session to be outside a Run (ADR-0283) and the ceiling not to be reached. The answer above names `TYPESAFE_API_KEY`; the PRD states the condition in the product's own variables.
- **A Baseline decision that defaults to off has a precedent**, `triage.external`. The catalog turns its optional parts on by decisions, and ADR-0118 rejected rendering from a repository file the catalog reads.
- **The judge has no score answer.** Its questions today are a probability of yes and a choice. The 0 to 2 risk score needs a new answer type in the judge's code.
- **The thresholds are not measured.** The reference says it was calibrated on `jev-1.14.0` with older questions, and that the per-goal questions and the blocks question were not calibrated yet. The product pins `jev-1.13`. The first results need a check by hand against the order the maintainer kept.
- **No command asks a queue question today.** The nearest precedent is the follow-up order, which code computes over four yes or no answers of the Jev (ADR-0319). The Delivery Queue's commands are `plan`, `start`, `status`, `resume`, `retry` and `stop`; `park` and `wait` are planned in Specs 0438 and 0448.
- **Where the rubric lives is open.** Options: in the product, with the judge's other questions and thresholds, and documented in the user guide; in a document the Baseline renders into each adopter; in the Praetor's repository, run by a script. The authoring of Spec 0452 recommended the first: every other Advisory Judgment lives there under the pinned model, an adopter's file could drift from the code that reads the answers, and ADR-0186 lets a Baseline clause state only what the product ships.
- **The judge never gates** (ADR-0200). A required step of the Supervisor fits that only while no command refuses for it or reads its result, and a judgment that did not run holds nothing. Each judgment added after the first two had its own decision record.
- **What leaves the machine widens.** ADR-0201 bounds the judge to the Spec's own PRD and TechSpec and this repository's ADRs. A queue judgment reads at least each item's prerequisites and state, and the dated goals someone types, so it needs its own record, as ADR-0209 was for the Task files.
- **The Baseline's guide for autonomous work is the place of the clause**, and Spec 0448 changes the same module.
- **A Run cannot ask the judge**, so its QA cannot see a live answer. The PRD declares that as an Unreachable Acceptance.
- **The Idea stage.** The joint request was judged undecided (`typesafe/jev-1.13-20260917`: shape open unsure 0.37, unverified assumption no 0.24, market question no 0.07), and the Praetor dismissed the stage in message `01a26573`. Spec 0453 records its own judgment.
- **ADR number 0498** was given to the authoring of Spec 0452 for this judgment and was not used.

### A first cut of the requirements

Drafted in the authoring of Spec 0452 before the split, and now adjusted to answer 2:

- One command of the public CLI asks the four kinds of question for each item of the Delivery Queue and for the Specs about to enter it. The Supervisor gives the dated goals; with none, no goal question is asked.
- It prints the model that answered, each question, each answer and one reading per item, and the Judge Log records the same. A judgment that did not run prints and records its reason.
- It never gates: it exits with success whenever it ran, reorders and writes no queue, and `deliver start` neither requires nor reads it.
- With the repository's decision on, the Baseline's guide for autonomous work tells the Supervisor to ask it before `deliver start` of a Spec the queue has not held and when the queue changes, and to read by hand each item in the middle band. With the decision off, the guide says nothing.
- The Supervisor keeps the order it was given and reports what the judgment raised. A change of order is the user's.

### Sources read

- Secondbrain, through the Indexus search: `concepts/decisao-estruturada-em-modelos-system-one.md` records that the Jev fits advisory checks of written artifacts and not route decisions, and that a probability near one half means the state does not separate the two cases. The search also pointed to `projects/fiscus/mirror/docs/design/2026-10-01-priorizacao-pelo-jev/README.md`, an earlier prioritization by the Jev, which was not opened.
- Web, by the built-in search and not by Exa, which was not available: https://hrdag.org/tech-notes/CLEAN-spend-attention-wisely-20260825.html spends human attention on the middle band of a classifier. No published source was found for a model that scores queue items while a person keeps the order, and none gives a standard cut-off for the middle band.
