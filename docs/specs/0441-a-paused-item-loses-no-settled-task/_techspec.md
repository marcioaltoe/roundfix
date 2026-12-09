---
spec: 0441-a-paused-item-loses-no-settled-task
prd: _prd.md
created: 2026-12-09
---

# A stopped or held Delivery Queue item loses no settled Task — Technical Spec

## Executive Summary

One act does the keeping: the queue's Task Carry-Forward, `ItemRecovery.CarryForward`, which a Delivery Retry already calls. It learns to reclaim an Active Run of the item whose owner process is proven gone and to accept the resulting Interrupted Run, and it gains three callers: `roundfix deliver stop`, the Queue Owner when it parks an item `held`, and the Queue Owner before it starts a Run. All four callers share one carry rule, so each carries the Return Commit of Spec 0440 B (ADR-0483) and hands a returned Task on as work to attempt. The owner also reads a Run's terminal state, so a Stopped Run parks its item `held` instead of reaching the review. A Hold Request is one column on the queue item that `roundfix deliver park` writes with a Stop Request while the owner runs; the owner alone writes the park. The main trade-off: for a Run whose end nobody observed, the queue trusts the proof of each Task over the outcome of the Run, and the owner carries without a Delivery Retry. In exchange a stop, a kill or a restart costs only the Tasks in flight. The second trade-off is time against work: the stop is immediate and redoes the Task in flight, and the hold loses nothing and waits for that Task.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; a Hold Request is keyed by its queue item, and the blockers are fixed strings. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work reads and writes the local Run Database and local Git worktrees; no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0476 and ADR-0477 are this Spec's decisions; ADR-0476 amends ADR-0472, which the Spec this one requires decided, and ADR-0477 amends ADR-0450. The design keeps ADR-0373 for an owner whose identity cannot be read. ADR-0373: "A proven owner identity mismatch means the owner is gone for every liveness reader". It keeps the proofs and the whole-set refusal of ADR-0170 and ADR-0284, and ADR-0384 for a Task that waits for a Verification Capacity when a Stop Request arrives. ADR-0384: "leaves the Task resumable, as a wait for the Run's own capacity does". It keeps ADR-0022 for the Stop Request, and ADR-0395, ADR-0398 and the rest of ADR-0450 for the owner's record, the way back of a parked item and the live owner a Delivery Retry ends with. ADR-0450: "A Delivery Retry ends with a live Queue Owner". It keeps ADR-0483, the decision on the Return Commit that a Spec this one requires took: every carry of this Spec carries a Return Commit by that ADR's rule and writes no Task status. ADR-0056, ADR-0279, ADR-0346, ADR-0385, ADR-0406, ADR-0452 and ADR-0482 are listed only to record why they do not apply. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation authorized: the Roundfix skill's `deliver` reference and its `SKILL.md` pair, which are plugin declarations. The Spec-contained record is `approved`, granted on 2026-12-09 by the Praetor's `01a25bec-6fed` within the maintainer's decisions of that day, as the PRD's Decisions records it. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0441-a-paused-item-loses-no-settled-task/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/deliver.md`. Measured on 2026-12-09 with `speccheck.GovernedPath` in a `go test -overlay` probe over every path the Build Order names: these three are Governed Paths, and the mirror `skills/roundfix/references/deliver.md`, `skills/testdata/owned-skill-versions.json`, `docs/references/behavior-surfaces.json`, `docs/references/skill-coverage.json`, `docs/user-guide/commands/deliver.md`, `CONTEXT.md`, the three ADRs and every Go source and test are not.

## System Architecture

No package, layer or command is added. Paths marked 0438 exist once Spec 0438 is merged.

| Component | Where | Change |
| --- | --- | --- |
| Queue carry | `CarryForward` and `deliveryCarryForwardRuns` in `internal/cli/deliver_workflow.go` | Reclaims an Active Run of the item whose owner is proven gone, accepts an Interrupted Run, and repeats over a returned Task the Item Branch already holds (API Contract 1) |
| Run result | `deliveryRunResult` in `internal/cli/deliver_workflow.go` | Reads the state of the Run the call created (API Contract 2) |
| Delivery Engine | `runCandidate` in `internal/delivery/engine.go` | `RunOutcomeStopped`, the hold, the carry before a Run, `KeepSettledTasks` (API Contracts 3, 4 and 8) |
| Run store | `internal/store/store.go` | `RunInterrupted`; `CreateRun` starts a Run stopped under a pending Hold Request (API Contract 6) |
| Queue store | `internal/store/delivery.go` | `hold_reason`, `RequestDeliveryQueueHold`, the hold rule of `UpdateDeliveryQueueItem` (API Contract 6) |
| Deliver command | `internal/cli/deliver.go` | The stop carries and names the resume Task; the park of a running item; the `Hold:` and `Resume:` status lines (API Contracts 5, 7, 9 and 10) |
| Deliver reference and guide | `.agents/skills/roundfix/references/deliver.md`, its mirror, `docs/user-guide/commands/deliver.md` | Stop, resume, park, hold, the Interrupted Run |
| Glossary and records | `CONTEXT.md`, the 0438 file of ADR-0472 under `docs/adr/` | Four terms; the amendment notice of ADR-0472 |

What Spec 0438 delivers and this design builds on: `HoldDeliveryQueueItem` in `internal/store/delivery.go`, with `held` among the uncounted retry prefixes; `BlockerHeld` in `internal/delivery/engine.go`; `ParkClassHeld` and its next action in `internal/delivery/park_class.go`; `deliver park`, the `Interrupted` stop lines and the usage in `internal/cli/deliver.go` and `internal/cli/cli.go`; the tests in `internal/cli/deliver_park_test.go`, `internal/delivery/held_park_test.go` and `internal/store/delivery_hold_test.go`.

What Spec 0439 A delivers and this design builds on: `CandidateRunner.RunSpec(ctx, gitRoot, specSlug, origin RunOrigin)` with its production runner in `internal/cli/deliver_workflow.go`, which the engine's fakes follow, and the timed wait of `waitRunSlot` in `internal/delivery/engine.go`. What Spec 0440 B delivers: the Return Commit that `returnTask` writes on the Run Branch, and the rule by which `carryForwardTaskCommits` in `internal/cli/carryforward.go` carries it (ADR-0483).

```mermaid
flowchart LR
  park[deliver park] -->|Hold Request + Stop Request| db[(Run Database)]
  stop[deliver stop] -->|ends owner tree| carry
  owner[Queue Owner] -->|before a Run, at a hold| carry[Queue carry]
  retry[Delivery Retry] --> carry
  carry -->|reclaim, prove, cherry-pick| branch[Item Branch]
  owner -->|reads request and Run state| db
```

## Implementation Design

### Interfaces

```go
// internal/delivery
const RunOutcomeStopped RunOutcome = "stopped"

// KeepSettledTasks performs the queue's Task Carry-Forward for one item through
// ItemRecovery.CarryForward. refusal is the reason of a refused set; err is any other failure.
func (engine *Engine) KeepSettledTasks(ctx context.Context, item store.DeliveryQueueItem) (carried CarryForwardResult, refusal string, err error)

// A refused set is read with errors.As through this interface; the CLI's
// deliveryCarryForwardRefusal implements it.
type CarryForwardRefusal interface {
	error
	Refusal() string // one line
}
```

```go
// internal/store
// DeliveryQueueItem gains HoldReason, the pending Hold Request; empty when none.

// RequestDeliveryQueueHold records, in one transaction, the Hold Request of an item at
// running and the Stop Request of every Active Implement Run of its Spec on its Item Branch.
func (store *Store) RequestDeliveryQueueHold(ctx context.Context, gitRoot, specSlug, reason string, ownerPID int) (DeliveryQueueItem, error)

type DeliveryHoldPendingError struct{ SpecSlug, Reason string }

// RunInterrupted reports a Failed Run whose outcome event is the reclamation
// ReclaimOrphanedRun writes for an owner process proven gone.
func (store *Store) RunInterrupted(ctx context.Context, runID string) (bool, error)
```

### Data Models

- Queue item: `delivery_queue_items.hold_reason TEXT NOT NULL DEFAULT ''`, added by a migration; the schema version rises by one from the version on the Delivery Base. No other column changes.
- Blockers, all in the `held` Park Class of Spec 0438: `held: <text>`, `held: stopped by a Stop Request`, either of them followed by `; carry-forward refused: <reason>`, and `held: carry-forward refused: <reason>`. `<reason>` is one line.
- Run: no schema change. An Interrupted Run is recognised by its state `failed` and the `owner_pid` field of the outcome event `ReclaimOrphanedRun` already appends.

### API Contracts

1. API Contract: the queue carry accepts an Interrupted Run. Before it selects Runs, `CarryForward` reclaims each Active Implement Run of the Spec whose `LocalBranch` is the Item Branch and whose owner process `store.OwnerGone` proves gone, as `reclaimOrphanedActiveRun` does. A Run whose owner is alive, or alive with an unreadable identity, stays Active and is not carried from. The loop then accepts a Failed Run when `RunInterrupted` is true, beside the QA-Only Failed Run, and removes none of its Task evidence. The proofs, the whole-set refusal, the skip of a Run whose settled Tasks are all completed on the item and the provenance are unchanged. `runworktree.CarryForwardAcceptedOutcomes`, the Reconcile Command and the Implement Command's Preflight are unchanged. Every queue carry, at a Delivery Retry, at a stop, at a hold and before a Run, goes through `inspectCarryForwards` and so through the Return Commit rule of ADR-0483: a Return Commit is carried in branch order after its Task's settlement commit, the returned Task reaches the Item Branch recorded `failed`, the carry writes no status, and a malformed Return Commit refuses the whole set, which each caller reports as it reports any refusal. The queue carry also repeats over a returned Task. A Task whose file on the Item Branch records `failed` and whose `## Carry-forward provenance` names the Run and the settlement commit under inspection is already held: nothing is staged, proved or carried for it, and the skip of a Run counts it with the Tasks completed on the item. This Spec gives that rule to the queue carry only and leaves the carry of the Reconcile Command as Spec 0440 B delivers it.
2. API Contract: a Stopped Run. `deliveryRunResult` returns `RunOutcomeStopped`, with the Run's id and no candidate, when the child exits `0` and the Run that call created has the state `stopped`. An exit `0` with no new Run, or a new Run in another state, is Clean as today.
3. API Contract: the hold. To hold an item the engine calls `KeepSettledTasks`, reads the item's Hold Request again, and parks the item with the blocker `held: <text>`, where `<text>` is the request's reason or, without one, `stopped by a Stop Request`; a refused carry appends `; carry-forward refused: <reason>`. No candidate is recorded. `runCandidate` holds on `RunOutcomeStopped`, and on a Clean Run whose Hold Request is pending.
4. API Contract: before a Run. At the head of `runCandidate`, before `RunSpec`: with a Hold Request pending the engine holds the item and starts no Run; otherwise it calls `KeepSettledTasks`, and a refused set parks the item as `held: carry-forward refused: <reason>` and starts no Run. Any other error returns as a step error does today.
5. API Contract: `roundfix deliver stop`. After the owner's process tree has ended and its record is released, and also after `Delivery Queue owner is not running.`, the command calls `KeepSettledTasks` for each item at `running`, in queue order, and writes no stage. It then prints one line for the item: Surface Transcript 4; with no Task left, the same line with `takes it to the pre-PR review` in place of `resumes it at <task>`; with a Hold Request pending, Surface Transcript 5; and on a refusal or an error `Interrupted <slug> at running; its settled Tasks were not carried: <reason>. The next owner start tries again and parks the item if the carry is refused.` An item at another stage keeps the line of Spec 0438. The exit code is `0` whenever the stop itself succeeded.
6. API Contract: the Hold Request in the store. `RequestDeliveryQueueHold` refuses when the stored owner PID is not `ownerPID`, when the stage is not `running`, and with `*DeliveryHoldPendingError` when a request is pending; otherwise it writes `hold_reason` and the `stop_requested_at` that `RequestStop` writes. `UpdateDeliveryQueueItem` never writes `hold_reason` from the item it is given: a write to `parked` clears it, a write that keeps `running` leaves it, and a write to any other stage while a request is pending writes nothing and returns `*DeliveryHoldPendingError`. `CreateRun` sets `stop_requested_at` on a new Implement Run whose Spec and `LocalBranch` match an item at `running` with a pending request.
7. API Contract: `roundfix deliver park <slug> --reason <text>` changes API Contract 4 of Spec 0438 in one place: the refusal for a recorded owner proven running. The refusals for a missing queue, an unknown item, an item already `parked` or `merged`, a missing reason and an owner alive with an unreadable identity keep their text and order. Then an item whose Hold Request is pending refuses with Surface Transcript 3, whatever the owner's state. With the owner proven running, an item at `running` gets `RequestDeliveryQueueHold` and Surface Transcript 1, and an item at any other stage refuses with Surface Transcript 2. With no owner running the park of Spec 0438 is unchanged.
8. API Contract: the owner honours. A Run that ends Unresolved, Budget Exceeded or with a step error parks under its own blocker, and that park ends the request. When `setStage` to `reviewing` returns `*DeliveryHoldPendingError`, the engine holds the item with the error's reason. An owner that ends without a write leaves the request for the next owner, which holds the item under API Contract 4.
9. API Contract: `roundfix deliver status`. Before the `Park:` lines it prints, for each pending request, the `Hold:` line of Surface Transcript 6, or `Hold: <slug> pending: <text>; the next owner start holds the item` when no owner is proven running. After the `Park:` lines it prints a `Resume:` line for each item parked in the `held` class and for each item at `running` when no owner is proven running: `Resume: <slug> at <task>`, `Resume: <slug> no Task remains`, or `Resume: <slug> unknown: <reason>`. `<task>` is the first Task, in Task Graph order, that is not completed in the graph committed on the Item Branch, read as `defaultLoadCommittedSpecGraph` reads a revision. A returned Task, recorded `failed` by its carried Return Commit, is such a Task, so the `Resume:` line and the stop line of API Contract 5 name it.
10. API Contract: the usage line of `park` reads `  park    Hold one item until a retry; a running item is held when its Tasks in flight settle`. The deliver reference and the guide state API Contracts 3 to 9 in prose, the blockers of Data Models, that a Task waiting for a Verification Capacity when a Stop Request arrives runs again, and that a returned Task is kept as work to attempt and named as the Task its item resumes at.

Invariants:

```text
1. A Task is carried only with a settled-completed event, a passing Verification verdict, exactly one settlement commit and unmoved declared inputs; the Task in flight never is. At every moment the queue carries, a Return Commit goes with its Task's settlement commit or after it, and no carry leaves completed on the Item Branch a Task that the Run it carries from returned.
2. A Failed Run without the reclamation event is refused exactly as on the Delivery Base, and so is every Failed Run in the Reconcile Command and the Implement Preflight.
3. No Run starts for an item while an earlier Run of the item holds a settled Task that is neither completed on the Item Branch, nor held there as returned, nor refused.
4. hold_reason is not empty only while the item's stored stage is running.
5. While a Hold Request is pending, every Run of the item has a Stop Request, and no write moves the item to a stage other than parked.
6. deliver park and deliver stop write no item stage while a Queue Owner is proven running or alive with an unreadable identity.
7. deliver stop parks nothing, and a refused carry leaves the Item Branch and the Run Worktree as they were.
8. A held item's retry count, branch and worktree are those it had before the hold.
```

### Surface Transcripts

1. Surface Transcript: a hold requested for a running item while the owner runs.

   ```transcript
   $ roundfix deliver park <slug> --reason <text>
   stdout:
   Hold requested for <slug> at running: <text>
   The hold takes effect when the Tasks in flight settle; Delivery Queue owner PID <pid> keeps running.
   Next: run roundfix deliver status to see the pending hold.
   stderr:
   exit: 0
   ```

2. Surface Transcript: a park refused for an item that is not running while the owner runs. It restates Surface Transcript 2 of Spec 0438.

   ```transcript
   $ roundfix deliver park <slug> --reason <text>
   stdout:
   stderr:
   Preflight failed

   Reason:
     Delivery Queue owner PID <pid> is running and <slug> is at <stage>; a running owner holds only an item at running; run roundfix deliver stop before parking <slug>

   No side effects:
     Roundfix did not create a Run, fetch Review Source issues, start an Agent, commit, or push.

   Usage:
     Run 'roundfix deliver park --help' for usage.
   exit: 2
   ```

3. Surface Transcript: a second park while a Hold Request is pending.

   ```transcript
   $ roundfix deliver park <slug> --reason <text>
   stdout:
   stderr:
   Preflight failed

   Reason:
     Delivery Queue item <slug> already has a Hold Request pending: <reason>

   No side effects:
     Roundfix did not create a Run, fetch Review Source issues, start an Agent, commit, or push.

   Usage:
     Run 'roundfix deliver park --help' for usage.
   exit: 2
   ```

4. Surface Transcript: a stop that interrupted one running item. It restates Surface Transcript 5 of Spec 0438.

   ```transcript
   $ roundfix deliver stop
   stdout:
   Stopped Delivery Queue owner PID <pid>.
   Interrupted <slug> at running; its settled Tasks are kept and the next owner start resumes it at <task> unless you run roundfix deliver park <slug> --reason REASON.
   stderr:
   exit: 0
   ```

5. Surface Transcript: a stop while a Hold Request is pending.

   ```transcript
   $ roundfix deliver stop
   stdout:
   Stopped Delivery Queue owner PID <pid>.
   Interrupted <slug> at running; its settled Tasks are kept and the next owner start holds it as held: <text>.
   stderr:
   exit: 0
   ```

6. Surface Transcript: the status of a pending hold.

   ```transcript
   $ roundfix deliver status
   stdout:
   ...
   Hold: <slug> pending: <text>; takes effect when the Tasks in flight settle
   ...
   stderr:
   ...
   exit: 0
   ```

7. Surface Transcript: the status of a held item.

   ```transcript
   $ roundfix deliver status
   stdout:
   ...
   Park: <slug> held: run roundfix deliver retry <slug> to return it to the queue
   ...
   Resume: <slug> at <task>
   ...
   stderr:
   ...
   exit: 0
   ```

## Coverage Map

- Goal 1 → API Contracts 1, 4 and 5. Goal 2 → API Contracts 6 to 8. Goal 3 → API Contracts 2 and 3. Goal 4 → API Contracts 3 and 5, invariant 7. Goal 5 → API Contracts 4 and 9.
- Story 1 → API Contracts 6 to 8. Story 2 → API Contract 3. Story 3 → API Contracts 2 and 3. Story 4 → API Contract 9. Story 5 → API Contracts 3 and 5. Story 6 → API Contract 5. Story 7 → API Contracts 1 and 4.
- Core Feature 1 → API Contracts 2 and 3. Core Feature 2 → API Contracts 6 and 7, Surface Transcript 1. Core Feature 3 → API Contracts 3 and 8. Core Feature 4 → API Contracts 4 and 8. Core Feature 5 → API Contract 9, Surface Transcript 6. Core Feature 6 → API Contract 7, Surface Transcripts 2 and 3. Core Feature 7 → API Contract 3. Core Feature 8 → API Contract 3, Data Models, invariant 7. Core Feature 9 → API Contract 9, Surface Transcript 7, invariant 8.
- Core Feature 10 → API Contract 5, Surface Transcripts 4 and 5. Core Feature 11 → API Contract 1, invariants 1 to 3. Core Feature 12 → API Contract 4, invariant 3. Core Feature 13 → Glossary and records, Surface Transcripts 2 and 4, Testing Approach. Core Feature 14 → API Contract 10, Deliver reference and guide, Glossary and records.
- Success Metric 1 → API Contracts 2 and 3. Success Metric 2 → API Contracts 6 to 9. Success Metric 3 → API Contract 3, invariant 1. Success Metric 4 → API Contract 9, invariant 8. Success Metric 5 → API Contracts 3, 4 and 8. Success Metric 6 → API Contract 7. Success Metric 7 → API Contract 3, invariant 7.
- Success Metric 8 → API Contracts 1 and 5. Success Metric 9 → API Contracts 4 and 9. Success Metric 10 → API Contracts 1 and 4. Success Metric 11 → API Contract 4, invariant 2. Success Metric 12 → API Contracts 4 and 5, Surface Transcript 5. Success Metric 13 → API Contracts 1, 5 and 9, invariants 1 and 3.

Deviations from the PRD: None.

## Absence Evidence

1. Hold Request — command: `grep -rn -i -e 'hold_reason' -e 'HoldReason' -e 'RequestDeliveryQueueHold' -e 'DeliveryHoldPendingError' internal --include='*.go'`; result: no match; `UpdateDeliveryQueueItem` sets eight columns and reads no request, and the only record a command leaves for a running owner is the retry's compare-and-set on a parked item.
2. `RunOutcomeStopped` — command: `grep -rn -e 'RunOutcomeStopped' -e 'StateStopped' internal/delivery internal/cli/deliver_workflow.go`; result: no match; `deliveryRunResult` returns `RunOutcomeClean` for every exit `0` and reads the Run's state only after `exitRunFailed`.
3. Interrupted Run and `RunInterrupted` — command: `grep -rn -e 'RunInterrupted' -e 'Interrupted Run' internal CONTEXT.md`; result: no match; `ReclaimOrphanedRun` writes the event, and nothing reads it back.
4. `KeepSettledTasks` and the hold — command: `grep -rn -e 'KeepSettledTasks' -e 'holdItem' internal --include='*.go'`; result: no match; `ItemRecovery.CarryForward` has one caller, `Engine.Retry`.
5. The carry in `deliver stop` and the `Hold:` and `Resume:` lines — command: `grep -n -e '"Hold: ' -e '"Resume: ' -e 'CarryForward' internal/cli/deliver.go`; result: no match; `runDeliverStop` proves, terminates and releases the owner and prints one line.
6. Reclaiming in the queue carry — command: `grep -n -e 'OwnerGone' -e 'ReclaimOrphanedRun' -e 'reclaimOrphanedActiveRun' -e 'StateFailed' internal/cli/deliver_workflow.go`; result: `CarryForward`, lines 298 to 447, reads `StateFailed` only to try `qaOnlyFailedRun` and reclaims nothing; the one `OwnerGone` call, at line 1046, is outside it; `deliveryCarryForwardRuns` lists terminal Runs only.
7. The repeat of the queue carry over a returned Task — command: `grep -rn -e 'Roundfix-Returned-Task' -e 'Source Run' -e 'Carry-forward provenance' internal --include='*.go' | grep -v _test.go`; result: seven lines and no reader. `RecordCarryForward` in `internal/spec/spec.go` writes the section and its `Source Run` line; `internal/speccheck/citations.go`, `internal/spec/recorded_paths.go`, `internal/cli/review_conventions.go` and `internal/judge/pairs.go` only name the heading. Nothing reads the provenance to decide a carry, and no code names the `Roundfix-Returned-Task` trailer, which arrives with Spec 0440 B.

## ADR Alternatives

- ADR-0476: the design takes its decision and none of the rejected alternatives: the owner polls nothing before a stage write, because the store refuses the one write that would leave `running` past a request; the park writes no stage; the carry is not left to the Delivery Retry; no Task is interrupted by a hold.
- ADR-0477: the design takes its decision and none of the rejected alternatives: the stop does not wait and parks nothing, the carry is not left to the Delivery Retry, no item is parked before a Run only to be retried, and the Reconcile Command and the Implement Preflight keep their outcomes.
- ADR-0472: the design amends it through ADR-0476 and takes, in another form, the alternative it rejected for now, a park while the owner runs: the owner re-reads nothing before its stage writes. Its other rejected alternative, a stop that parks every interrupted item, stays rejected. The Praetor's architecture review of Spec 0438 asked for the amendment, and the PRD records it in Decisions, item 3.
- ADR-0450: the design amends it through ADR-0477 and keeps its rejected alternatives rejected: the Run is still recorded after it ends, and no owner restarts by itself. Rule Challenge of 2026-12-09: change.
- ADR-0373: the design keeps its decision and does not take the rejected alternative of reading an unreadable identity as gone: the park refuses such an owner, and the carry reclaims no Run whose owner identity is unreadable.
- ADR-0170: the design keeps its decision: a Task completed on the Item Branch is nothing to carry, which makes the four carries repeatable, and no part of a refused set is carried. The queue carry gives the same standing to a returned Task the Item Branch already holds from the same Run, for the reason that ADR gives: the Daemon wrote the status, and a carry brought it.
- ADR-0284: the design keeps its decision and none of the rejected options: a Task stays bound to its Binding Text, planning files are not ignored, and the unaffected part of a refused set is not carried.
- ADR-0384: the design keeps its decision and none of the rejected alternatives: the Machine Verification Capacity is unchanged, and a Task that waits for it when the Stop Request arrives is left unsettled and runs again.
- ADR-0022: the design keeps its decision, which lists no alternative: the Stop Request of a Hold Request is the `stop_requested_at` of the Run Database, honoured at the Run's next settlement boundary.
- ADR-0395: the design keeps its decision and none of the rejected alternatives: the stop releases the owner's record as today, and the carry of a stop writes no owner record.
- ADR-0398: the design keeps its decision and none of the rejected alternatives: every `held` park returns through a Delivery Retry, which pushes nothing.
- ADR-0483: the design keeps its decision and none of the rejected alternatives: the carries write no Task status, read no `settled failed` event to drop a Task, and give no commit the `Roundfix-Task` trailer. Each carries the Return Commit through the one carry rule, and the queue carry adds only that a returned Task the Item Branch already holds from the same Run is nothing to carry.
- ADR-0056: not applicable — the Run's own Verification Capacity is unchanged.
- ADR-0279: not applicable — the status report of an owner proven gone is unchanged; the new lines read the same owner proof.
- ADR-0346: not applicable — the skills a Run Agent loads are unchanged.
- ADR-0385: not applicable — the Verification Core Budget is unchanged.
- ADR-0406: not applicable — the authoring Verification probe is unchanged.
- ADR-0452: not applicable — where Verifications run and the absence of a Linux Lane are unchanged.
- ADR-0482: not applicable — which Task a failing Integrated Repository Verification returns, and the Unresolved end of that Run, are unchanged.

## Integration Points

None. Git is reached through the helpers the carry already uses, and process liveness through `store.OwnerGone` and the owner process controller.

Sources consulted for the design. Secondbrain, by a search of the wiki files, since the Research Subagent holds no Indexus tool: `wiki/entities/roundfix-historico.md` and `wiki/sources/project-mirror-deltas-2026-11-16.md`, which show the owner parking items at stage boundaries and a queue stalled on an unresolved Run; nothing there covers a stop or a hold. Web: <https://sidekiq.org/wiki/Signals> and <https://docs.celeryq.dev/en/v5.6.3/userguide/workers.html> for a quiet stop that lets the unit in flight finish; <https://github.com/kubernetes/community/blob/main/contributors/devel/sig-architecture/api-conventions.md> and <https://kubernetes.io/docs/concepts/overview/working-with-objects/finalizers/> for a request a client records and one controller honours, which must survive a restart, be honoured more than once without harm and be cleared when honoured.

## Testing Approach

The existing seams serve; no seam is added.

- Engine: `newTestDeliveryEngine` with `fakeDeliveryWorkflow`, whose `runs[slug]` gives a Stopped result and whose recovery fake gives a carried set or a refusal. Tests cover the hold, the blockers, the carry before a Run, the request honoured before and after a Run, and `*DeliveryHoldPendingError` from `setStage`.
- Store: `openDeliveryEngineStore`-style tests for `RequestDeliveryQueueHold`, the three write rules of `UpdateDeliveryQueueItem`, `CreateRun` under a pending request and `RunInterrupted` after `ReclaimOrphanedRun`.
- Queue carry: the fixtures of `deliver_retry_runs_test.go` (`createDeliveryRetryRun`) seed a Run with settled Tasks; new cases reclaim an Active Run with a dead owner PID and carry from it, refuse a Failed Run with no reclamation event, and leave a Run with a live owner alone. Three more seed a Return Commit, written as ADR-0483 describes it, on the Run Branch: they carry it from an Interrupted Run, carry a second time from the same Run without a change or a refusal, and carry at the hold of a later Stopped Run while the earlier returned Task stays `failed` on the Item Branch.
- Command: `runCLI` with `fakeDeliveryOwnerProcesses`, `openDeliveryQueueForCLI` and `seedDeliveryItemStage` asserts Surface Transcripts 1 to 7 whole, one named test each. One more stops a queue whose Run returned a Task and reads that Task in the stop line and in the `Resume:` line.
- Built binary: `testfixture.ProductBinary` with the fake `acpx` of `implement_test.go` drives Success Metrics 1, 8 and 10 end to end, each first as a characterization of the Delivery Base: a Stopped Run reaching `reviewing`, and a stop that leaves the Item Branch without the settled Task.

Declared breaks, each named by the Task that moves it: `TestDeliverPark0438SurfaceTranscript2` and `TestDeliverStop0438SurfaceTranscript5` of Spec 0438 move to Surface Transcripts 2 and 4; any assertion of `TestDeliverCommandStopsAndResumesPersistedQueue` on the whole output of a stop moves to API Contract 5; the characterization of an exit `0` read as Clean moves to API Contract 2. The Behavior Surface Record is re-recorded by each Task that changes the help of `deliver` or the guide, and the skill version by each Task that changes the reference.

## Build Order

1. The owner keeps what a Run settled: API Contracts 1 to 4, invariants 1 to 3; **Interrupted Run** and **Task Carry-Forward** in `CONTEXT.md`.
2. `roundfix deliver stop` keeps the settled Tasks, and status names the resume Task: API Contract 5, the `Resume:` line of API Contract 9, Surface Transcripts 4 and 7; the deliver reference, its mirror, the guide, the `SKILL.md` pair, the skill version record and the Behavior Surface Record (depends on: 1).
3. The Hold Request in the store and the owner: API Contracts 6 and 8, the pending-request half of API Contracts 3 and 4, invariants 4 and 5 (depends on: 1).
4. The park of a running item and its lines: API Contracts 7 and 10, the `Hold:` line of API Contract 9, Surface Transcripts 1 to 3, 5 and 6; the deliver reference, its mirror, the guide, the `SKILL.md` pair and the records again; **Hold Request** and **Park Class** in `CONTEXT.md`; the `amended_by` header and dated notice of ADR-0472 (depends on: 2, 3).
5. The QA gate (depends on: 4).

`_tasks.md` names three Specs in `requires`. `0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends`: steps 1 to 4 use `BlockerHeld`, the `held` Park Class and `deliver park`, which exist only after that Spec merges. `0439-runs-finish-clean-and-fast`: it changes `RunSpec` and its runner in `internal/cli/deliver_workflow.go` and the wait in `internal/delivery/engine.go`, the files steps 1 and 3 change. `0440-runs-close-clean-on-the-first-attempt`: it delivers the Return Commit and its carry rule in `internal/cli/carryforward.go`, which step 1 keeps in every carry and steps 1 and 2 test. The queue order of the maintainer's decision `01a25bbc-3498` places this Spec after 0440 B and before 0444, and the manifest now states it. Spec 0444 also changes the queue carry in `internal/cli/deliver_workflow.go`, and Spec 0436 changes `internal/delivery/engine.go` and the deliver reference and guide; each rebases on this Spec when it settles. A Spec that raises the schema version first moves this Spec's migration to the next version.

## Risks & Considerations

- A kill can land inside a settlement. A Task without its settled-completed event, or with no single settlement commit, fails its proof; the whole set is then refused, and the Tasks run again, as before this Spec.
- A returned Task makes every later carry of its Run a repeat. Without the repeat rule of API Contract 1 the second carry would find the Task's own file moved by the Return Commit and refuse the whole set, and the item would park `held` at every owner start. The plan of Spec 0440 B states its rule for one carry; if that Spec takes the repeat into its shared rule first, step 1 keeps only the tests.
- A refused set keeps refusing until its cause is removed. At a stop the next Run would lose the work, so the owner tries the carry again before the Run and parks the item instead of starting it.
- The owner now carries without a Delivery Retry. Each carry follows the command that stopped, held or started the queue; the glossary entry keeps the words `it is never automatic` and lists the four moments.
- A Supervisor who starts an owner while a stop still carries runs two carries on one item. Each ends in a fast-forward of a staged head or in a refusal; the test of step 2 runs the second carry over the result of the first.
- The hold waits for the Tasks in flight, tens of minutes at worst, and status shows it pending. `roundfix deliver stop` is the way to free the machine at once.
- An owner started from a binary without this Spec reads no Hold Request. The schema version rises, so owners are restarted after the upgrade, as after every schema change.
- The stop takes longer by the time of the carry: one cherry-pick and one amended commit for each settled Task.
- `internal/cli` and `internal/delivery` are large packages; each Task's Verification runs them whole.
- The PRD's Open Questions 4 and 5 were answered no on 2026-12-09, so neither the park of an item at `queued` while the owner runs nor a stop that parks is built.

## Glossary

None.

## Decisions

- A Stopped queue Run parks its item `held`, and a Hold Request holds a running item at its Task boundary. See ADR-0476.
- The Hold Request is one column on the queue item; it stops every Run of the item, and the store refuses to advance the item past it. See ADR-0476.
- Inside a queue, Task Carry-Forward accepts an Interrupted Run and runs at a Delivery Retry, at a stop, at a hold and before a Run; the stop stays immediate and parks nothing. See ADR-0477.
- Every queue carry goes through the Return Commit rule of ADR-0483, and the queue carry skips a returned Task the Item Branch already holds from the same Run, so the four carries repeat. See ADR-0477 and the PRD's Decisions, item 15.
- A refused carry rides the `held` blocker, so the status view needs no new field and the Delivery Retry clears it.
- The Interrupted Run is recognised from the reclamation event the store already writes, so no Run column is added.
- The resume Task is read from the graph committed on the Item Branch, not from the item worktree's files, so the status reader needs no workflow.
- The Build Order puts each command line with the reference and guide that quote it; the skill version rises in steps 2 and 4.
- The PRD's Glossary declares **Hold Request**, **Interrupted Run**, **Task Carry-Forward** and **Park Class**; ADR-0476 and ADR-0477 give the first two their definitions.
