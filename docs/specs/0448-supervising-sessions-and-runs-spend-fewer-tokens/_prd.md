---
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: active
created: 2026-12-10
surfaces: [cli, docs]
type: feat
---

# Supervising sessions and Runs spend fewer tokens

The maintainer spent 100% of one Claude account's tokens and 80% of a second one within days. The measurement of 2026-12-07 to 2026-12-10 on the mini ([token diagnosis](references/token-diagnosis-2026-12-10.md), [ad hoc subagents](references/ad-hoc-subagents-2026-12-10.txt)) shows where they went. Of 741M weighted Claude tokens, about 59% went to supervising main sessions that re-read 210,000 to 270,000 tokens of context on every call and that background watchers woke 165 to 411 times each. Subagents took 38%: a third of that was ad hoc general-purpose subagents and forks, much of it Spec authoring done outside the Author Subagents, and a fork started at about 298,000 inherited tokens against 59,000 for a subagent that gets a brief. Runs spent no Claude tokens, but 60% of the Run tokens on the mini and 95% on the droplet went to Runs that ended in an Unresolved Outcome, and nobody can see what each stage of a Run spent. This Spec lets a Supervisor wait on a Delivery Queue without waking the model, tells sessions how to keep their context small and how to delegate cheaply, stops a retry from paying an Agent turn for a failure the machine caused, and shows where the tokens of a delivery went.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. A Queue Wait event is known by its Delivery Queue item and its kind, and a Verification Rerun by its Task and attempt, which exist today. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work changes what local commands print and wait for, what the Daemon runs on local Git worktrees and what guidance says. No endpoint, credential or network call is added, and Roundfix writes no Claude setting. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — the Spec changes one accepted decision, by the maintainer's decision of 2026-12-10 recorded under `## Decisions`, and stays inside ten. It changes the scope of ADR-0198: "Tokens spent outside a Run, such as the pre-PR review, are not counted." That decision changes through the lifecycle of `docs/agents/docs-layout.md`, in a Task of this Spec. It follows ADR-0491: "The Run Database gains no table and no column". It follows ADR-0492: "Any other failure takes the retry that existed before this decision, with its Agent turn." It keeps ADR-0462: "That window is 300,000 tokens for every Claude model". It keeps ADR-0414: "No phase of a Spec ends the Supervisor session"; no session is ended or restarted. It keeps ADR-0460: "Callers pass neither model nor effort to either reading subagent." It keeps ADR-0384: "Waiting is visible and costs no budget." It keeps ADR-0056 inside a Run: "A repeated temporary failure is terminal for the" Task. It keeps ADR-0490: "the repair stays one (ADR-0038)". It keeps ADR-0214, whose classes are given by signatures and "never by a model judgment". It keeps ADR-0199: "Tokens outside Runs, such as the pre-PR review, do not count." ADR-0159, ADR-0182, ADR-0237, ADR-0361, ADR-0365, ADR-0385, ADR-0395, ADR-0401, ADR-0402, ADR-0406, ADR-0407, ADR-0415, ADR-0418, ADR-0429, ADR-0430, ADR-0452, ADR-0465, ADR-0480, ADR-0481 and ADR-0482 are listed only to record why they do not apply: each cites a listed ADR for a matter this Spec leaves as it is, as the TechSpec's `## ADR Alternatives` records for each. Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: applicable — protected tooling mutation authorized: the maintainer granted it on 2026-12-10 (DECISÃO DE MARCIO, ai-memory `01a261e1-a4d2-7f20-86c5-861b15d8ce6b`, answering request `01a261dc`), and the sixth regeneration command, the Managed Refresh, by `01a26444-0cc6-7403-9c8c-e8081c71a840`. The record is `approved` with grant date 2026-12-10 and covers the operations, the fourteen bounded files below and the six commands under its `## Sanctioned regeneration`, and nothing else. The guidance of Core Features 5, 7 and 8 and the texts that state the commands live in the Roundfix skill, which is a plugin declaration, and in the Baseline's autonomous-work module, the files derived from it and the guide this repository receives from it. The TechSpec measured the list on 2026-12-10 with `speccheck.GovernedPath`, as `docs/agents/specific-repository.md` requires, over every file its Build Order names and every file the sanctioned regeneration commands rewrote on a scratch copy. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`; Spec-contained authorization record: `docs/specs/0448-supervising-sessions-and-runs-spend-fewer-tokens/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/references/events.md`, `.agents/skills/roundfix/references/runs.md`, `.agents/skills/roundfix/references/review.md`, `.agents/skills/roundfix/references/spec-delivery.md`, `.agents/skills/roundfix/references/modes.md`, `.agents/skills/roundfix/references/implement.md`, `internal/baseline/assets/modules/autonomous-work.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `docs/agents/autonomous-work.md`, `docs/agents/setup-context.json`.

## Goals

- A Supervisor that waits on a Delivery Queue is woken only by an event that needs a decision.
- A supervising session carries a smaller context on every call.
- Work delegated outside authoring starts from a short brief, never from the whole conversation, and Spec authoring runs only in the Author Subagents.
- A retry spends no Agent turn on a failure the machine caused.
- The tokens of a delivery are visible per stage, the pre-PR review included.

## User Stories

1. As the maintainer, I want a supervising session to wake only when a decision is needed, so that a queue that runs for hours costs no Claude tokens while nothing needs me.
2. As a Supervisor, I want one command that blocks until the Delivery Queue needs a decision, so that I arm no watcher that wakes me on a timer.
3. As the maintainer, I want a supervising session to keep long output out of its context, so that every call re-reads less.
4. As a Supervisor, I want guidance that says what to delegate, to which subagent and with what brief, so that a delegation never starts from my whole conversation.
5. As the maintainer, I want a Task whose work is done to be proven again without a new Agent turn when the machine failed its Verification, so that the Codex quota is not spent twice on the same work.
6. As the maintainer, I want to read what each stage of a delivery spent, so that the next saving is chosen from a measurement.
7. As the maintainer of a repository that adopts the Baseline, I want the same guidance in my repository's guides, so that my supervising sessions save the same tokens.

## Core Features

1. The **Queue Wait** is one command that blocks on the repository's Delivery Queue and returns only on an event that needs a decision: an item was parked, a Decision Needed Line was journaled for an item, the queue holds a Pending Question, an item was merged, the queue ended, or the queue's owner is no longer running. Task progress, a stage change and a wait for capacity never end it.
2. No event is lost and none is repeated. A Queue Wait returns at once when an event happened after the last one a Queue Wait reported, and an event reported once is not reported again. With no Delivery Queue, it returns at once and says so.
3. A Queue Wait prints nothing while it waits. When it returns, it prints one line per event, naming the item, the kind of event, the Park Class or the question, and the next command, then one line per item still in the queue. A machine-readable form carries the same content. Its exit codes tell a returned event from a usage error and from an interruption, as `docs/agents/cli.md` requires of a public command.
4. A Queue Wait that the harness ends early loses nothing: the next one reports every event since the last one reported.
5. The Roundfix skill and the Baseline's autonomous-work guide tell a supervising session how to wait: on a Delivery Queue with the Queue Wait, on a single Run by following the Run Event Stream to its outcome, each as one blocking command; it arms no watcher that wakes the model on a timer, and a watcher wakes a session only for an event that needs a decision. The guidance ends and restarts no session. ADR-0414: "No phase of a Spec ends the Supervisor session".
6. The **Recommended Auto-Compact Window** stays at 300,000 tokens. The Doctor Command's check, its warning and its next action do not change, and Roundfix reads the user's Claude settings as today and writes none. ADR-0462: "That window is 300,000 tokens for every Claude model".
7. The same guidance keeps a supervising session's context small: a long log, command output or diff is saved to a file and summarized by the Reader Subagent when the session lists it, and is never read into the session.
8. The same guidance bounds delegation outside authoring: a session never starts a subagent that inherits its whole conversation; an Authoring Phase of a Spec runs only in its declared Author Subagent, never in an ad hoc subagent; a repair or review subagent receives a short brief that names its files and a small scope. The Author Subagents keep their declared models. ADR-0460: "Callers pass neither model nor effort to either reading subagent."
9. A **Verification Rerun** replaces the Agent turn when a retry reaches a Task, or the QA gate, whose Agent turn handed back its work and whose recorded failure is only a Verification that failed for an environment cause. Roundfix runs that Verification again on the kept work, with no Agent turn. A pass settles the Task as any Verification pass does. A second failure for an environment cause parks the item under the environment Park Class and spends no Agent turn. A failure caused by the work takes the retry that exists today, with its Agent turn.
10. The environment cause is the one the Run recorded from evidence Roundfix can show, a Temporary Verification Failure or the `environment` class of the failure signatures, and never a model's reading of a log. ADR-0214: "never by a model judgment". The number of repair turns does not change. ADR-0490: "the repair stays one (ADR-0038)".
11. A retry starts no Agent turn and no Verification while the Machine Verification Capacity it needs is held. It waits in arrival order, the wait is visible in the queue's status, and it never ends as failed or parked because the capacity was held. ADR-0384: "Waiting is visible and costs no budget."
12. The report of a Run and the status of a Delivery Queue show the **Turn Usage** per stage: the Task turns, the repair turns, the review, the QA gate and the pre-PR review. A Verification Rerun appears as a stage that spent no tokens. A prompt without a report stays unreported and is never shown as zero.
13. The pre-PR review records the usage its provider reports, as a stage of the delivery, shown apart from the Run's total. This changes ADR-0198: "Tokens spent outside a Run, such as the pre-PR review, are not counted." The queue's token ceiling does not change. ADR-0199: "Tokens outside Runs, such as the pre-PR review, do not count."
14. A Task of this Spec amends ADR-0198 for Core Feature 13, and writes the glossary terms this PRD declares.

## User Experience

- Waiting on a queue: the Supervisor starts the Delivery Queue, starts a Queue Wait in the background and ends its turn. Nothing reaches the session until an event. On an event the session reads a few lines, decides, and starts the next Queue Wait. When the queue has ended or its owner is gone, the output says which, so that silence is never read as progress.
- Retry: the queue's status names a Verification Rerun of a Task as such, and a retry that waits for the Machine Verification Capacity shows the wait and its holders.
- Reports: the Run's report and the queue's status list one usage line per stage, with reported and unreported prompts apart, and the pre-PR review on its own line outside the Run's total.

## Non-Goals / Out of Scope

- No session is ended, restarted or handed off automatically, by context size or by any other measure. The rule of 2026-11-17 stays.
- The Recommended Auto-Compact Window does not change, and Roundfix does not write, repair or propose a diff for the user's Claude settings. The maintainer's settings stay his.
- The models and efforts of the Author Subagents, the Research Subagent and the Reader Subagent do not change. The cost of research sweeps, 25% of the subagent tokens, is not addressed here.
- The size of a session's first call stays with its open Backlog Entry of 2026-11-16, which concerns what a session loads at start, not how it grows or how often it wakes.
- The other causes of an Unresolved Outcome stay with their owners: Specs 0438, 0439 and 0440, and the open Backlog Entry about a provider usage limit that fails a Task.
- No repair turn is added, and no failure is classified by a model.
- The queue's token ceiling and the Limits keep counting what they count today.
- No cost in currency is estimated, and the Codex weekly usage stays with its open Backlog Entry.
- Watcher scripts that live outside Roundfix, such as a machine's inbox watcher, are not changed.
- The TUI does not change.

## Success Metrics

Each metric is measured with the scripts of the diagnosis, over 72 hours of supervised work after delivery, against the baseline of 2026-12-07 to 2026-12-10.

1. Success Metric: wakes of the Roundfix supervising session by a background notification fall from 230 in 72 hours to at most 3 per Delivery Queue item that reached merge or park, and none comes from a watcher on a timer.
2. Success Metric: the average context per call of the Roundfix supervising session falls below the measured 256,000 tokens, and the measured figure is reported against that baseline.
3. Success Metric: ad hoc subagents that inherit the whole conversation fall from 15 forks to zero, ad hoc subagents that author a Spec fall from 5 of the 10 costliest to zero, and log or diff reading by ad hoc subagents, 4.1M weighted tokens in the Roundfix session, moves to the Reader Subagent, which was used for none.
4. Success Metric: no Agent turn is spent on a Task whose only recorded failure was a Verification that failed for an environment cause; the per-stage usage of every retried Run shows it.
5. Success Metric: the share of Run tokens spent in Runs that ended in an Unresolved Outcome falls from 60% on the mini and 95% on the droplet to at most 40% on each.
6. Success Metric: every prompt of a delivery, the pre-PR review included, appears in a stage line as reported or unreported, so that the spend per stage is read from the report alone.

## Unreachable Acceptance

- criterion: Success Metric 1
  criterion: Success Metric 2
  criterion: Success Metric 3
  criterion: Success Metric 5
  reason: each needs 72 hours of real supervising sessions and Runs on the maintainer's machines after delivery, and transcripts and settings that a Run cannot reach
  satisfied-by: a measurement with the scripts of the diagnosis over the first 72 hours of supervised work after delivery, recorded as a Backlog Entry that states each figure against its baseline

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: yes (0.81)
- unverified_assumption: no (0.18)
- market_question: no (0.08)
- verdict: indicated
- stage: dismissed — the measured diagnosis is the exploration
- shape: unchanged — the stage was dismissed and the request kept its four parts

## Rule challenges

None.

## Glossary

- adds: **Queue Wait**
- adds: **Verification Rerun**
- changes: **Turn Usage**

## Decisions

- 2026-12-10: Does the Idea stage run, and what does the Spec cover? — The Idea stage is dismissed; the Spec is lean and covers the four parts of the request: waiting on the queue, the context of a supervising session, delegation outside authoring, and Runs (the maintainer, relayed by the Praetor in ai-memory message 01a261c4, answering request 01a261c2).
- 2026-12-10: How far does the part about a session's context go? — Only the Recommended Auto-Compact Window falls and guidance keeps the context small. The rule of 2026-11-17 stays: a session never stops by itself, there is no automatic boundary per phase or Spec, and a handoff is written only when the maintainer asks. The maintainer's own Claude settings stay his (same message).
- 2026-12-10: Do the Author Subagents change model? — No. They keep their models, by the maintainer's rule (same message).
- 2026-12-10: Which value does the Recommended Auto-Compact Window take? — Keep 300,000 (DECISÃO DE MARCIO 01a261cf).
- 2026-12-10: Does the pre-PR review record its token usage, changing ADR-0198? — Yes, record it; it does not count against the queue's token ceiling (DECISÃO DE MARCIO 01a261cf).
- 2026-12-10: Which target does Success Metric 2 take with the window at 300,000, and do Build Order 2 and Success Metric 5 stay? — A fall below the measured 256,000 average; both stay, and the droplet is split by cause after delivery (DECISÃO DE MARCIO 01a261e1).

Autonomous route: no person present; decisions taken from the brief of the supervising session of 2026-12-10, the maintainer's decision in ai-memory message 01a261c4 and the two measurements under `references/`.

- The Delivery Type is `feat` and the surfaces are `cli` and `docs`: the Spec adds a command and changes behavior, so `perf` would be wrong (the brief).
- The request, relayed by the Praetor in ai-memory message 01a261b3 on 2026-12-10, sets no date. No deadline is proposed.
- The change of ADR-0198 follows from the maintainer's decision of 2026-12-10 in message 01a261cf, so no Rule Challenge was put. ADR-0462 does not change.
- No ADR was written in the PRD phase. The amendment of ADR-0198 belongs to a Task, and the TechSpec records the decisions of the Queue Wait and the Verification Rerun as ADR-0491 and ADR-0492.
- The open Backlog Entries of 2026-11-16 (first-call context), 2026-12-06 (Codex weekly usage) and 2026-12-10 (provider usage limit) stay apart: each changes another component, as `## Non-Goals / Out of Scope` says.

## Open Questions

None. The target of Success Metric 2 and the reach of the Verification Rerun and Success Metric 5, which the TechSpec phase returned to the session, were answered on 2026-12-10 (DECISÃO DE MARCIO 01a261e1), as `## Decisions` records.
