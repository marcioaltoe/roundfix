---
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
prd: _prd.md
created: 2026-12-10
---

# Supervising sessions and Runs spend fewer tokens — Technical Spec

## Executive Summary

The Spec adds one command, `roundfix deliver wait`, changes what a Delivery Retry does with a Task that only the machine failed, shows the Turn Usage per stage, and writes guidance for supervising sessions into the Roundfix skill and the Baseline's autonomous-work guide. Nothing changes the schema of the Run Database: an older binary refuses a newer schema, and the repositories of one machine share the database. The primary trade-off follows from that. The Queue Wait compares the queue's current state with a state file it keeps per repository, instead of reading a journal of queue events, so a change that was undone between two waits is not reported. The Verification Rerun reads its cause at the retry from the diagnostics the Run kept, so a Run whose diagnostics are gone keeps its Agent turn. The Recommended Auto-Compact Window does not change.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. The Queue Wait keys its state file by the repository's root, as the artifact directories do, and a Verification Rerun is known by its Task and attempt. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work changes local commands, what the queue's owner runs on local Git worktrees and what guidance says. No endpoint, credential or network call is added, and Roundfix writes no Claude setting. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — the design changes one accepted decision and stays inside ten. It changes the scope of ADR-0198: "Tokens spent outside a Run, such as the pre-PR review, are not counted." It follows ADR-0491: "The Run Database gains no table and no column". It follows ADR-0492: "Any other failure takes the retry that existed before this decision, with its Agent turn." It keeps ADR-0462: "That window is 300,000 tokens for every Claude model". It keeps ADR-0414: "No phase of a Spec ends the Supervisor session". It keeps ADR-0460: "Callers pass neither model nor effort to either reading subagent." It keeps ADR-0384: "Waiting is visible and costs no budget." It keeps ADR-0056 inside a Run: "A repeated temporary failure is terminal for the" Task. It keeps ADR-0490: "the repair stays one (ADR-0038)". It keeps ADR-0214: "never by a model judgment". It keeps ADR-0199: "Tokens outside Runs, such as the pre-PR review, do not count." ADR-0159, ADR-0182, ADR-0237, ADR-0361, ADR-0365, ADR-0385, ADR-0395, ADR-0401, ADR-0402, ADR-0406, ADR-0407, ADR-0415, ADR-0418, ADR-0429, ADR-0430, ADR-0452, ADR-0465, ADR-0480, ADR-0481 and ADR-0482 are listed only to record why they do not apply: each cites a listed ADR for a matter this Spec leaves as it is, as the TechSpec's `## ADR Alternatives` records for each. Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: applicable — protected tooling mutation authorized: the maintainer granted it on 2026-12-10 (DECISÃO DE MARCIO, ai-memory `01a261e1-a4d2-7f20-86c5-861b15d8ce6b`, answering request `01a261dc`), and the sixth regeneration command, the Managed Refresh, by `01a26444-0cc6-7403-9c8c-e8081c71a840`. The record is `approved` with grant date 2026-12-10 and covers the operations, the fourteen bounded files below and the six commands under its `## Sanctioned regeneration`, and nothing else. The list was measured on 2026-12-10 with `speccheck.GovernedPath` in a `go test -overlay` probe that wrote nothing to the repository, over every file the Build Order names and every file the sanctioned regeneration commands and the Managed Refresh rewrote on a scratch copy. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`; Spec-contained authorization record: `docs/specs/0448-supervising-sessions-and-runs-spend-fewer-tokens/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/references/events.md`, `.agents/skills/roundfix/references/runs.md`, `.agents/skills/roundfix/references/review.md`, `.agents/skills/roundfix/references/spec-delivery.md`, `.agents/skills/roundfix/references/modes.md`, `.agents/skills/roundfix/references/implement.md`, `internal/baseline/assets/modules/autonomous-work.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `docs/agents/autonomous-work.md`, `docs/agents/setup-context.json`.

## System Architecture

Four parts, each an addition to a module that exists.

1. **Queue Wait** — `internal/delivery` gains a pure comparison of a Delivery Queue with the last reported state; `internal/cli` gains the `wait` subcommand of `deliver`, beside `runDeliverStatus`. It reads the queue with the store methods `deliver status` uses, the Decision Needed Lines with `deliveryDecisionLines`, the Park Class with `delivery.ClassifyPark`, the Pending Question with `delivery.PendingQuestionFor` and the owner with the check behind `deliveryOwnerLine`. It polls like `roundfix events --follow`: it checks the store's data version, then sleeps through the `attachSleep` dependency, every 2 seconds. Its state file is `<home>/.roundfix/queue-wait/<repository key>.json` with a `.lock` sibling, the pattern of `update-check.json`.
2. **Verification Rerun** — the Daemon's Task settlement (`settleTask`) records why a Task failed. The queue's owner, before it starts the Run of a retried item (`runCandidate` in `internal/delivery/engine.go`), asks the recovery workflow for a rerun candidate in the item's last Run. For a candidate, a new Daemon entry runs the Task's Verification in the kept Run Worktree through the path `verifyTaskWithRepository` uses, which already waits for the Machine Verification Capacity, and settles on a pass. The owner then carries the Task forward with the functions `CarryForward` uses and inspects the item again to choose its stage.
3. **Turn Usage per stage** — `recordPromptUsage` names the stage of each prompt in the `daemon.token_usage` event. `roundfix review` writes the usage its runner already returns into its review record, and the queue's owner journals it on the item's Run as an event that no token total reads. The renderers in `internal/cli/token_usage_render.go` print one line per stage.
4. **Guidance** — a new section of the Roundfix skill's `SKILL.md`, the references that describe monitoring, and the Supervisor clause of the Baseline's autonomous-work module, from which `make baseline-digests` and the Managed Refresh write the golden and this repository's guide.

## Implementation Design

### Interfaces

```go
// internal/delivery/wait.go
type WaitEventKind string // "parked", "merged", "decision-needed", "question"

type WaitEvent struct {
	Item      string
	Kind      WaitEventKind
	ParkClass ParkClass // parked only
	Detail    string    // blocker, merge commit, "<task>: <question>", or question
	Next      string    // next command, or "none"
}

type WaitMark struct {
	Stage          store.DeliveryStage
	Blocker        string
	RetryCount     int
	RunID          string
	DecisionCursor int64 // last reported daemon.task event of RunID
}

type DecisionLine struct {
	Item     string // Spec slug of the queue item
	RunID    string // the item's Run that journaled the Decision Needed Line
	Cursor   int64  // the daemon.task event that carries it
	TaskID   string
	Question string
}

type WaitSnapshot struct {
	Items    map[string]WaitMark
	Question string // item and text of the last reported Pending Question
}

func DiffQueueWait(prev WaitSnapshot, queue store.DeliveryQueue, decisions []DecisionLine) ([]WaitEvent, WaitSnapshot)
```

```go
// internal/daemon: one entry, no Agent Session
type VerificationRerunResult struct {
	Verdict     string // "passed", "failed"
	Environment bool   // every failed command has an environment cause
	Commit      string // settlement commit on a pass
}

func (e *Engine) RerunTaskVerification(ctx context.Context, runID, taskID string) (VerificationRerunResult, error)
```

Invariants:

1. A Queue Wait blocks only while the queue has a live owner and the comparison yields no event.
2. The comparison, the output and the write of the state file happen under one lock, and the file is written only after the output was written.
3. A Task is a rerun candidate only when its settled-failed record carries `failure_kind: "verification"` and every failed command of its last attempt is `classification: "temporary"` or classifies `environment` through `runcause.Table.Classify` on the diagnostics the verdict names.
4. `RerunTaskVerification` never calls `runTaskAgent` or `repairTaskVerification`.
5. No row is written to `run_token_usage` for the pre-PR review.

### Data Models

No table and no column changes; `schemaVersion` stays. The changes are additive fields and one file:

- Queue Wait state file: the `WaitSnapshot` as JSON, replaced atomically.
- `daemon.task` settled payload: `failure_kind`, `"verification"` when the Agent turn handed back its work and the last Verification verdict failed; absent otherwise and in older Runs.
- `daemon.verification` payload: `rerun: true` on the events of a Verification Rerun, whose attempt is the next number.
- `daemon.token_usage` payload: `stage`, one of `task`, `repair`, `review`, `qa`. An event without it is read by its scope kind.
- Review record of `roundfix review`: `usage` with the basis, the counts, the prompts and the reported prompts.
- Run event kind `delivery.review_usage` on the item's implement Run: the round and the usage of one pre-PR review.
- Blocker `verification-rerun-environment: <task>`, which `ClassifyPark` classes `environment`. While a rerun runs, the item carries the blocker text `verification-rerun: <task>`, as a Run slot wait carries `run-slot-wait:`.

### API Contracts

1. API Contract: `roundfix deliver wait [--json]`. It takes no argument. Text output, on standard output, in this order: one `Event:` line per event, one `Queue:` line, one `Item:` line per item not merged.

   ```text
   Event: <slug> parked <park-class>: <blocker>; next: <command>
   Event: <slug> merged <merge-commit>; next: none
   Event: <slug> decision-needed <task>: <question>; next: roundfix deliver status
   Event: <slug> question: <question>; next: <answer command>
   Queue: <live|ended|owner-gone|none>[; next: <command>]
   Item: <slug> <stage>[ <blocker>]
   ```

   `--json` prints one object with schema `roundfix-deliver-wait/v1` and the fields `queue`, `events` (`item`, `kind`, `park_class`, `detail`, `next`) and `items` (`item`, `stage`, `blocker`). Exit codes: 0 returned with an event or with a queue state of `ended`, `owner-gone` or `none`; 1 the Run Database or the state file cannot be read or written; 2 usage error; 130 interruption, after which nothing was recorded as reported.
2. API Contract: `roundfix deliver retry <slug>` keeps its input and output. The owner it leaves running performs the Verification Rerun; `roundfix deliver status` shows the item `running` with `verification-rerun: <task>` and the Machine Verification Capacity lines name the rerun as holder or waiter.
3. API Contract: usage lines. `roundfix runs show`, the Implement summary and `roundfix deliver status` print, per Run or per item, one line per stage in the form the totals use today, then the existing total. A Verification Rerun prints `Verification Rerun <task>: no Agent turn`. The pre-PR review prints on its own line after the total, labeled `Pre-PR review`, with reported and unreported prompts apart.

### Surface Transcripts

1. Surface Transcript: a Queue Wait in a repository without a Delivery Queue returns at once.

   ```transcript
   $ sh -c 'd=$(mktemp -d) && git -C "$d" init -q && cd "$d" && roundfix deliver wait'
   stdout:
   Queue: none
   stderr:
   exit: 0
   ```

2. Surface Transcript: a usage error of the Queue Wait, in the form `roundfix deliver status --bogus` prints today.

   ```transcript
   $ roundfix deliver wait --bogus
   stdout:
   stderr:
   Preflight failed

   Reason:
     flag provided but not defined: -bogus

   No side effects:
     Roundfix did not create a Run, fetch Review Source issues, start an Agent, commit, or push.

   Usage:
     Run 'roundfix deliver wait --help' for usage.
   exit: 2
   ```

## Coverage Map

- Goal 1, Stories 1–2, Core Features 1–4, Success Metric 1 → `DiffQueueWait`, the `deliver wait` subcommand, the Queue Wait state file (ADR-0491).
- Goal 2, Story 3, Core Feature 7, Success Metric 2 → the `Supervising sessions` section of the Roundfix skill and the extended Supervisor clause.
- Goal 3, Story 4, Core Feature 8, Success Metric 3 → the same section and clause.
- Core Feature 5, Story 7 → the same section, the monitoring references, the autonomous-work module, its derived files and `docs/agents/autonomous-work.md`.
- Core Feature 6 → no component changes; `internal/cli/claude_auto_compact_test.go` and `internal/cli/doctor_transcript_test.go` pin the value, and the QA gate reads the Doctor line.
- Goal 4, Story 5, Core Features 9–10, Success Metrics 4–5 → `failure_kind`, the rerun candidate of the recovery workflow, `RerunTaskVerification`, the `verification-rerun-environment` blocker (ADR-0492).
- Core Feature 11 → a characterization. No retry path starts an Agent turn or a Verification and then fails or parks because the Machine Verification Capacity was held: `store.AcquireMachineVerification` waits in ticket order with no timeout at every call site, and a Delivery Retry holds no capacity. The Verification Rerun acquires through the same call, and tests hold that behavior.
- Goal 5, Story 6, Core Features 12–13, Success Metric 6 → the `stage` field, the review record's `usage`, the `delivery.review_usage` event, the stage lines of the renderers.
- Core Feature 14 → the ADR that amends ADR-0198 and the three `CONTEXT.md` entries.

Deviations from the PRD:

- Core Feature 14 — each glossary term is written by the Build Order step that delivers its behavior (Build Order 1, 2 and 3; within step 1, part 1c writes the **Queue Wait** entry after 1a and 1b built it) and the amendment of ADR-0198 by Build Order 3, so no Task ships a term without its behavior.
- Core Feature 5 and Core Feature 8 — the Baseline text extends the existing clause `clause.autonomous.delegate-through-roundfix` instead of adding clauses, because `docs/agents/specific-repository.md` asks a new clause of a required rule for a Source Baseline row. The prohibitions are written there as what the Supervisor does.

## Absence Evidence

1. `roundfix deliver wait` — command: `roundfix deliver wait`; result: `roundfix: unknown deliver command "wait"`, exit 2, from the binary built from `main` on 2026-12-10.
2. A per-repository record of what a consumer of the queue already saw — command: `grep -rn "queue-wait\|WaitSnapshot" internal/`; result: no match; the sweep of `internal/store` found the per-Run cursor of `run_events` and no per-repository cursor or acknowledgement.
3. A Verification run on kept work without an Agent turn at a retry — command: `grep -rn "RerunTaskVerification\|failure_kind" internal/`; result: no match; `executeTask` calls the Agent before every Task Verification, and `delivery.Engine.Retry` runs no Verification.
4. The stage of a prompt and the usage of the pre-PR review — command: `grep -n "Usage" internal/cli/review*.go`; result: no read of `ExecuteResult.Usage`; `run_token_usage.scope_kind` holds `task`, `qa`, `review` and `session`, and a repair turn is recorded under `task`.
5. The environment cause in the Run's record — command: `roundfix runs causes --since 2026-12-07 --until 2026-12-11 --format json`; result: run in each repository with Runs on the mini, it computes the class when the report runs, and no event carries it; 160 failed items, none `environment`.

## ADR Alternatives

- ADR-0198: the design takes what it excluded for the pre-PR review, by the maintainer's decision of 2026-12-10 in the PRD's `## Decisions`; Build Order 3 writes the amending ADR and the `Amended by` notice. The usage is recorded outside `run_token_usage`, so the Run's total keeps the rules of the ADR.
- ADR-0199: kept; the pre-PR review usage is in no table the ceiling reads, so no alternative it rejected is taken.
- ADR-0491: this design is its decision; the journal table it rejected is not built.
- ADR-0492: this design is its decision; the rerun runs in the owner, not in `deliver retry`, and no work is moved between Runs.
- ADR-0462: kept unchanged; the lower window was considered and the maintainer kept 300,000.
- ADR-0414: kept; the Queue Wait ends and restarts no session.
- ADR-0460: kept; the guidance tells sessions to pass neither model nor effort to the Reader Subagent.
- ADR-0384: kept; the Verification Rerun waits through the same acquisition, so its wait is visible and costs no budget.
- ADR-0056: kept inside a Run; the rerun is a step of the Delivery Retry, not a third attempt of the Run.
- ADR-0490: kept; no repair turn is added.
- ADR-0038: kept; the one repair of a Task is not changed, and the alternative of a second repair turn is the one ADR-0492 rejects.
- ADR-0214: kept; the rerun classifies with the same signatures, and the report stays read-only.
- ADR-0159: not applicable — the Spec changes no rule of which Verification commands run past a failure; a Verification Rerun runs the Task's declared Verification as it is declared.
- ADR-0182: not applicable — the facts a Task settles on do not change; a Verification Rerun settles on the same Verification verdict through the path every Verification takes.
- ADR-0237: not applicable — the Spec changes nothing in how a Delivery Retry records a merge made outside the queue.
- ADR-0361: not applicable — the Secret Match and its feedback do not change, and a Verification Rerun adds no Agent turn to return feedback to.
- ADR-0365: not applicable — the pre-PR review keeps its own capacity and its turn line in the queue's status; the Spec only records the usage it reports.
- ADR-0385: not applicable — the Verification Core Budget a Verification receives does not change; a Verification Rerun runs through the same path.
- ADR-0395: not applicable — what stops a queue item does not change; the new blocker parks an item for its own Task, as every park does.
- ADR-0401: not applicable — the models the Authoring Phases run on do not change.
- ADR-0402: not applicable — the Research Subagent's reach does not change.
- ADR-0406: not applicable — the authoring Verification probe does not change.
- ADR-0407: not applicable — Phase Records do not change, and no phase boundary ends a session (ADR-0414).
- ADR-0415: not applicable — the Doctor Command's and the Update Check's recommendation of an Authoring Model Declaration does not change.
- ADR-0418: not applicable — phase entries do not change.
- ADR-0429: not applicable — the phase fallback does not change.
- ADR-0430: not applicable — the Recommended Authoring Declaration and its fallbacks do not change.
- ADR-0452: not applicable — the Spec adds no verification lane or platform.
- ADR-0465: not applicable — the Baseline update's report of declared models does not change.
- ADR-0480: not applicable — the Hand-Back Check runs in an Agent turn, and a Verification Rerun has none; the Daemon stays the only full gate.
- ADR-0481: not applicable — the Result Gap check reads the Result of an Agent turn; a Verification Rerun writes no Result.
- ADR-0482: not applicable — the return of a failing Integrated Repository Verification does not change; a Verification Rerun proves one Task's declared Verification.

## Integration Points

None outside the repository. Inside it, the Queue Wait reads the Run Database through the store and writes one file under the Roundfix home; the Verification Rerun runs Git and the Verification commands in a Run Worktree through the Daemon; the pre-PR review usage crosses the existing subprocess boundary of `roundfix review` in its review record.

## Testing Approach

All seams exist.

- Queue Wait: table tests of `DiffQueueWait` in `internal/delivery`. Command tests on the seam of `internal/cli/deliver_owner_status_test.go`: a store in a temporary home, `updateCommandDependenciesForTest` with the fake owner processes and `attachSleep`. They cover each event kind, no event on Task progress, a stage change and a capacity wait, no repeat on a second wait, a wait ended before the output records nothing, two concurrent waits, the three queue states, the JSON form and the exit codes.
- Verification Rerun: Daemon tests beside `internal/daemon/decisions_needed_test.go` with the fake Agent and verifier, asserting zero Agent prompts; engine tests with a fake recovery workflow for the four outcomes (pass, environment again, work failure, not eligible); a test that holds the Machine Verification Capacity in a temporary home and asserts the rerun waits, is listed as waiting and neither fails nor parks.
- Turn Usage: renderer tests for the stage lines and the unreported form; a test that `DeliveryQueueTokenUsage` returns the same total before and after a pre-PR review usage is journaled.
- Guidance: a contract test in `internal/docscontract` that the skill section and the Baseline clause carry the three rules; the Baseline tests that `make baseline-digests` runs.
- No existing test is renamed or removed, so `docs/references/coverage-record.json` is not rewritten.

## Build Order

1. Queue Wait, in three parts that run in series, one Task each:
   - 1a. Comparison: `DiffQueueWait` with its types and `DecisionLine`, and its table tests.
   - 1b. Command (depends on: 1a): the decision reader of `deliver status` returning `DecisionLine`, the `deliver wait` subcommand with its state file and lock, the usage text, the transcript and command tests, `docs/user-guide/commands/deliver.md` and `docs/user-guide/commands.md`, and the behavior-surface and skill-coverage records of the new command.
   - 1c. Skill text (depends on: 1b): the `deliver.md` reference of the Roundfix skill with its mirror and version record, the behavior-surface record, and the **Queue Wait** entry of `CONTEXT.md`.
2. Verification Rerun (depends on: 1): `failure_kind` at settlement, the rerun candidate, `RerunTaskVerification`, the single-Task carry-forward and stage choice in the owner, the blocker and its Park Class, the Core Feature 11 characterization, the user guide, the `deliver.md` and `events.md` references with mirrors and version record, and the **Verification Rerun** entry of `CONTEXT.md`.
3. Turn Usage per stage (depends on: 2): the `stage` field, the review record's `usage`, the `delivery.review_usage` event, the stage lines in the Run report and the queue status with the Verification Rerun line, the ADR that amends ADR-0198 with the notice in ADR-0198 and its line in `.secondbrain-export`, the changed **Turn Usage** entry of `CONTEXT.md`, the user guide, and the `runs.md`, `events.md`, `review.md` and `deliver.md` references with mirrors and version record.
4. Guidance (depends on: 1, 3): the `Supervising sessions` section of `SKILL.md`, the monitoring text of `spec-delivery.md`, `modes.md` and `implement.md` where it tells a session to poll, the extended clause of `autonomous-work.json` with the module record, `make baseline-digests` and the Managed Refresh, and the contract test.
5. QA gate (depends on: 1, 2, 3, 4).

The order is a chain because 1b reads the types of 1a, 1c describes the command of 1b, every step from 1b on changes the behavior-surface record, and every step from 1c on changes the Roundfix skill's version record and the same reference files.

## Risks & Considerations

- **Baseline of Success Metric 5.** Run Database of the mini, Runs created from 2026-12-07 21:00 UTC to 2026-12-10 21:15 UTC, all repositories: 97 Runs and 709.5M tokens; 46 ended Unresolved with 427.7M tokens, 60.3%. In those 46, 53 Tasks settled failed: 26 on the repository Verification, 20 on a declared Verification, 5 on a QA verdict and 2 on a vacuous pre-work Verification. The failure signatures class none of the 160 failed items of the period as `environment` (116 unclassified, 30 repository-convention, 13 shared-section-contract, 1 secret scan), no event carries the Temporary Verification Failure, and a search of the 107 diagnostics of the Unresolved Runs for disk, memory, kill, timeout, network and lock messages matched none. By class, 23 Unresolved Runs with 210.7M tokens had only unclassified failures. On this baseline the Verification Rerun would have run for no Task on the mini, so Success Metric 5 is not expected to move there by this Spec; the droplet was not measured. The session received this as an Open Authoring Question.
- **Run slot wait.** The one retry path that parks because a capacity was held is the wait for a Run slot: after `runs.slot_wait`, 2 hours by default, the item parks as `delivery-error`, class `environment`, before any Agent turn. It is another capacity under other decisions and stays as it is.
- **Undone changes.** The Queue Wait does not report a park that was retried before the next wait, and a retry that adds nothing to the retry count and parks again with the same blocker before a Run starts is shown in the `Item:` lines, not as a new event. Invariant 1 keeps that case from waiting in silence.
- **A Run that ended gains events and a commit.** The Task of Build Order 2 confirms that carry-forward accepts a settlement commit made after the Run's outcome and that Journal Retention keeps the Run while its item is queued.
- **Stage lines need events.** When Journal Retention removed the `daemon.token_usage` events of a Run, the report prints the totals by scope kind as today.
- **Pinned clause text.** `internal/baseline/catalog_test.go` pins the text of `clause.autonomous.supervisor-prohibition`; that clause stays byte-identical.
- **Derived files.** They were measured with an approximate edit; each Task measures them again on a scratch copy, and a path that measure adds joins the record before the grant or widens it.

## Glossary

None.

## Decisions

- The Queue Wait is `roundfix deliver wait`, compares state and keeps a state file; no schema change. See ADR-0491.
- A repository without a Delivery Queue is a reported state with exit code 0; the exit codes are the existing 0, 1, 2 and 130. See ADR-0491.
- The Verification Rerun runs in the queue's owner on the kept Run Worktree and reads its cause at the retry. See ADR-0492.
- Core Feature 11 is a characterization: no retry path fails or parks for a held Machine Verification Capacity.
- The stage of a prompt is a field of the `daemon.token_usage` event, and the pre-PR review usage is a Run event outside `run_token_usage`, so the Run's total and the queue's ceiling read what they read today.
- The amendment of ADR-0198 is written in Build Order 3 with the next free ADR number, by the maintainer's decision of 2026-12-10 (DECISÃO DE MARCIO 01a261cf).
- The Recommended Auto-Compact Window stays at 300,000 (same decision); the `setup.md` reference and ADR-0462 are not touched.
- The Baseline guidance extends `clause.autonomous.delegate-through-roundfix`; a new clause failed `make baseline-digests` on the scratch copy for want of a Source Baseline row.
