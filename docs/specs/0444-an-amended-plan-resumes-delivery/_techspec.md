---
spec: 0444-an-amended-plan-resumes-delivery
prd: _prd.md
created: 2026-12-09
---

# A Delivery Retry resumes delivery after the plan was amended — Technical Spec

## Executive Summary

The work stays inside the Delivery Retry's Implement path, `(*Engine).Retry` in `internal/delivery/engine.go`, and the workflow it calls in `internal/cli`. That path gains four ordered steps before the Run: a Plan Sync, a read of the plan change, a Delivery Revalidation when the plan changed, and a carry that keeps each Run's settled prefix. The retry count decision moves in front of the limit check, and `roundfix deliver limits` writes one column of the queue row. Two small records are added to the Run Database: the Runs an item's carry leaves out, and the instant from which an item's progress is read. The primary trade-off is that a retry now moves the Item Branch before it can still be refused, so a retry that made a Plan Sync and is then refused restores the head the branch had, with one `git reset --hard` on a worktree it proved clean. That keeps the refusal's statement that nothing changed true, at the cost of repeating in the next retry a carry this one had already applied. The second trade-off is that the left-out Runs are also skipped by the Implement Command's Preflight, because the Run a Fresh Retry starts would otherwise be refused there. Two rules keep the carry coherent with Specs 0440 and 0441, which merge first: a Return Commit goes with the settled prefix (invariant 12), and a Fresh Retry leaves out every Run of the Spec, after it reclaims the ones whose owner is gone (API Contract 2).

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; the two new records are keyed by the queue item and by the Run ids and commits the Run Database and Git already hold. Source: `docs/agents/domain.md`, `docs/agents/spec-routing.md`.
- Authentication and HTTP: not applicable — the work reads and writes the local Run Database and local Git worktrees, and the Plan Sync fetches the default branch with the remote and the Git access the queue's merge of the default branch already uses; no endpoint, credential or policy is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0485, ADR-0486 and ADR-0487 are this Spec's decisions; ADR-0170, ADR-0284 and ADR-0367 are amended in part and gain their header and notice; ADR-0477 and ADR-0483, decisions of the two Specs that merge first, bound the carry: the queue's carries at a stop, at a hold and before a Run keep the whole-set refusal and skip a left-out Run, and a Return Commit goes with the settled prefix; ADR-0192, ADR-0435, ADR-0422 and ADR-0417 bound the Plan Sync and the naming of a Plan Amendment; ADR-0245, ADR-0370, ADR-0237 and ADR-0472 keep their uncounted retries; ADR-0199 keeps the deadline and the Queue Token Ceiling fixed; ADR-0398 and ADR-0450 keep the way back of a parked item and the live Queue Owner a retry ends with; ADR-0139 allows one Active Run for a Spec, so a Fresh Retry is refused while a Run of the Spec is Active with a live owner; ADR-0423 and ADR-0424 stand unchanged beside ADR-0417; ADR-0233, ADR-0250, ADR-0256, ADR-0274, ADR-0279, ADR-0327, ADR-0334, ADR-0335, ADR-0345, ADR-0346, ADR-0365, ADR-0394, ADR-0395, ADR-0420, ADR-0426 and ADR-0452 are listed only because each cites one of these or the Idea cites it, and do not apply. ADR-0199: "The token ceiling is a Delivery Queue Limit with the deadline's boundary:". ADR-0450: "A Delivery Retry ends with a live Queue Owner". ADR-0139: "the Run Database rejects a second Active Run for the same work target". Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation authorized: the Roundfix skill's `deliver` reference and its `SKILL.md` pair, the two Baseline-owned guides with the Setup Manifest, and the Baseline module sources, profile and golden guides they are generated from. The Spec-contained record is `approved`, granted 2026-12-09 by the Praetor's message `01a25bf8-806f-76a2-ab7d-0a3d55ee0bf3` within the maintainer's decision `01a25bd9-fda4`, as the PRD's `## Decisions` records, with the six sanctioned regenerations of the record in their order. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0444-an-amended-plan-resumes-delivery/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/deliver.md`, `docs/agents/spec-routing.md`, `docs/agents/autonomous-work.md`, `docs/agents/setup-context.json`, `internal/baseline/assets/modules/spec-workflow.json`, `internal/baseline/assets/modules/autonomous-work.json`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`. The list bounds Governed Paths only, as `speccheck.GovernedPath` measured them on 2026-12-09 over every file the Build Order names; the ordinary paths each Task declares change as its requirements say.

## System Architecture

No package, layer or directory is new. Every component extends a file that already owns its concern.

| Component | Where | Change |
| --- | --- | --- |
| Retry path | `internal/delivery/engine.go`, `(*Engine).Retry` | new order of the Implement path, the count decision before the limit check, the restore on refusal, new fields of `RetryResult` |
| Prefix carry | `internal/cli/deliver_workflow.go`, `(*commandDeliveryWorkflow).CarryForward` | cuts each Run's ordered candidates at the first refused one instead of refusing the Run, and carries a Return Commit with the prefix |
| Left-out Run record | `internal/store/delivery.go`, table `delivery_queue_left_out_runs` | written by an accepted retry, read by `deliveryCarryForwardRuns` and by `inspectSpecCarryForwards` |
| Fresh Retry's Runs | `internal/cli/deliver_workflow.go`, beside `deliveryCarryForwardRuns` | refuses while a Run of the Spec is Active with an owner that is not proven gone; otherwise reclaims the item's Active Runs whose owner is gone, then lists every Implement Run of the Spec |
| Plan Sync | `internal/cli/deliver_workflow.go`, beside `ResolveConflict` | gates on the Spec folder, then makes the merge `ResolveConflict` makes |
| Plan change read | `internal/cli/deliver_workflow.go` | lists the commits that changed the Spec folder since the last Run started, and names the Plan Amendment commits with their Correction |
| Retry count decision | `internal/delivery/engine.go`, `internal/store/delivery.go` | progress read from the Run journals; column `progress_since_unix` |
| Limits command | `internal/cli/deliver.go`, `runDeliverLimits`; `internal/store/delivery.go` | one `UPDATE` of `delivery_queues.max_retries` |
| Retry printers | `internal/cli/deliver.go` | result lines and a `Next:` section of the refusal |
| Status plan line | `internal/cli/deliver.go`, `runDeliverStatus` | one line per parked item whose Item Branch lacks the default branch's commits to its Spec folder |
| Baseline rule | `internal/baseline/assets/modules/spec-workflow.json`, `autonomous-work.json` | a rule of its own in the routing guide, one reworded sentence in the autonomous-work guide |

The Implement path of an accepted retry runs in this order. Steps 2 to 5 are new or changed.

```mermaid
flowchart TD
  A[parked item, Implement path] --> B[count decision, then limit check]
  B --> L{--fresh?}
  L -- no --> C[Plan Sync: fetch, merge when the Spec folder moved]
  L -- yes --> I[refuse while a Run of the Spec has a live owner, reclaim the Runs whose owner is gone, list every Run]
  I --> C
  C --> D[plan change read: commits since the last Run started]
  D --> E{no Run yet, synced, or plan changed?}
  E -- yes --> F[Delivery Revalidation]
  E -- no --> G
  F --> G{--fresh?}
  G -- no --> H[carry each Run's settled prefix]
  G -- yes --> J[store write: stage, count, left-out Runs, progress instant]
  H --> J
  J --> K[live Queue Owner proven, result printed]
```

A refusal at C, F or H after the Plan Sync merged restores the head of step A. A Fresh Retry refused at I has merged nothing and has nothing to restore. A failure to prove a live Queue Owner reverts the store write of J as today, with the two new records.

## Implementation Design

### Interfaces

```go
// internal/delivery
type RetryOptions struct{ Fresh bool }

func (engine *Engine) Retry(ctx context.Context, gitRoot, specSlug string, options RetryOptions) (RetryResult, error)

type CarriedRun struct {
	RunID     string
	Carried   []string
	Returned  []string     // carried with a Return Commit: failed on the Item Branch
	Refused   *RefusedTask // the first Task a proof refused, nil when none
	RunsAgain []string     // the returned Tasks, the refused Task and the Tasks settled after it
}
type RefusedTask struct {
	TaskID, Reason string
	AmendedBy      []string
}
type PlanSync struct {
	Merged                 bool
	DefaultBranch, Commit  string
	ConflictPaths          []string
}
type PlanChange struct {
	Changed    bool
	Amendments []PlanAmendment // SHA, Subject, Correction id or ""
}
type RetryCount struct {
	Counted      bool
	Reason       string // park class, merge outside the queue, or progress
	Run          string
	NewTasks     int
	Count, Limit int
}
```

`ItemRecovery` gains `PlanSync`, `PlanChange`, `Progress`, `RunsToLeaveOut` and `RestoreItemBranch`, and its `CarryForward` returns the extended `CarriedRun`. `RunsToLeaveOut` is the read of a Fresh Retry that API Contract 2 states: it refuses while a Run is live, then reclaims, then lists. A refusal the retry prints with a next action implements the `NextAction() string` method the Preflight printer already reads.

```go
// internal/store
type RetryRecord struct {
	ProgressUncounted bool
	LeftOut           []LeftOutRun // RunID, Reason: "fresh" or "prefix"
	At                time.Time
}

func (store *Store) RetryDeliveryQueueItem(ctx context.Context, gitRoot string, item DeliveryQueueItem, parkedBlocker string, record RetryRecord) (DeliveryQueueItem, error)
func (store *Store) DeliveryLeftOutRuns(ctx context.Context, gitRoot, specSlug string) ([]LeftOutRun, error)
func (store *Store) SetDeliveryQueueMaxRetries(ctx context.Context, gitRoot string, maxRetries int) (previous int, err error)
```

`RevertDeliveryQueueItemRetry` gains the same `RetryRecord`, removes the left-out Runs it names and restores `before.ProgressSince`.

Invariants:

```text
1. On a Delivery Retry, a Run's candidates are read in the order inspectCarryForwardsForRun returns them. The Tasks marked ready before the first candidate with a refusal reason are carried; that Task and every later candidate that is not completed on the Item Branch run again.
2. A Run from which a retry cut a prefix, and every Implement Run of the Spec a Fresh Retry found after the refusal of invariant 13 and the reclaim of API Contract 2, is a left-out Run of the item. No Run is recorded left out while it is Active and its owner is not proven gone. deliveryCarryForwardRuns and inspectSpecCarryForwards skip a left-out Run, so the queue's carries at a stop, at a hold and before a Run skip it too. The Reconcile Command reads no left-out record.
3. The Reconcile Command, the Implement Command's Preflight and the queue's carries at a stop, at a hold and before a Run, which enter through KeepSettledTasks, keep carryForwardRefusalReason and its whole-set text.
4. A refusal that names no Task (a Run Worktree that is gone, a Spec Root outside the item worktree, a Run without a starting commit, a checkout that is not clean or moved) refuses the retry. So does a malformed Return Commit that names no Task the prefix can be cut at (invariant 12).
5. The Plan Sync runs only when rev-list <item head>..<fetched default head> -- <Spec folder> is not empty, on a clean item worktree, and its commit carries the Roundfix-Delivery: derived-merge trailer.
6. A retry that made a Plan Sync and is refused leaves the Item Branch at the head it read before the Plan Sync, with no merge in progress.
7. Delivery Revalidation runs on the Implement path when the item has no Run, when the Plan Sync merged, or when a commit without a Roundfix-Task trailer changed the Spec folder since the starting commit of the item's last Run. An unreadable last Run counts as changed.
8. A Plan Amendment commit is a non-merge commit of that range that is not reachable from the default branch, carries no Roundfix-Task trailer and changes _prd.md, _techspec.md, _tasks.md or a task file of the Spec folder.
9. A retry is uncounted for progress when a Run of the item completed after progress_since_unix and settled a Task that no Run of the item created before it had settled. Every accepted retry that reaches the store write sets progress_since_unix to its own instant.
10. The engine and the store apply one count decision: the limit refuses only a retry that would be counted.
11. deliver limits writes delivery_queues.max_retries and nothing else.
12. On a Delivery Retry the set of ADR-0483's rule is the carried prefix. A Return Commit of the Run is cherry-picked, in the order the Run Branch holds it, when its Task's settlement commit is in the carried prefix or its Task is completed on the Item Branch; the Item Branch then records that Task failed and the next Run attempts it. A Return Commit whose Task is the first refused Task or a later one, and is not completed on the Item Branch, is not carried, as that Task's settlement commit is not. A malformed Return Commit (it changes another path, or its task file blob is not failed) refuses the Task it names: when that Task's settlement commit is a candidate of the Run, the prefix is cut there unless an earlier candidate was refused first; otherwise the retry is refused under invariant 4. After an accepted retry, no Task that a Return Commit of a Run it carried from names is completed on the Item Branch without that Return Commit.
13. A Fresh Retry is refused while an Implement Run of the Spec in the repository is Active and store.OwnerGone does not prove its owner gone. RunsToLeaveOut makes that read first and returns the refusal before it reclaims or lists anything, and the engine calls it after the limit check and before the Plan Sync, so the refused retry reclaimed no Run, merged nothing, restored nothing and wrote no record. The stage check stays first, as at the Delivery Base: the retry of an item that is not parked is refused for its stage with the flag as without it, before any Run is read.
```

The Baseline text of Build Order step 4, as the two guides render it:

```text
spec-routing, rule.spec.plan-amendment, mandatory:
A Plan Amendment is a change of the PRD, the TechSpec, the Task Graph or a Task file of a Spec whose delivery has started. Commit it on the Item Branch, in the item's worktree, declare it as a Correction of Defect Class `plan` with `roundfix corrections declare`, and return the item with `roundfix deliver retry <slug>`, which checks the amended plan before the Run. Leave the Spec's plan on the default branch as it is until the delivery pull request merges; that pull request carries the amendment.

autonomous-work, clause.autonomous.loop-01-qa-once, the sentence on carrying before amending:
When a Run ends with Tasks already settled, hand them back with Task Carry-Forward before amending the Spec, so proved work is not run again: use `roundfix reconcile <run-id> --carry-forward`. For a parked Delivery Queue item, amend as the Plan Amendment rule of `docs/agents/spec-routing.md` says and run `roundfix deliver retry <slug>`, which carries the Tasks settled before the first one the amendment refuses and runs the rest again.
```

### Data Models

- `delivery_queue_left_out_runs(git_root TEXT NOT NULL, spec_slug TEXT NOT NULL, run_id TEXT NOT NULL, reason TEXT NOT NULL, PRIMARY KEY (git_root, run_id))`. Rows are written in the transaction of `RetryDeliveryQueueItem` and deleted with the queue item they belong to, so a new queue starts without them.
- `delivery_queue_items.progress_since_unix INTEGER NOT NULL DEFAULT 0`, scanned into `DeliveryQueueItem.ProgressSince`. It is set when the queue is created and at every accepted retry. A row from before the migration reads `0`, so its first retry may read an older Run as progress once.
- Both are added by the idempotent migration pattern `internal/store/store.go` already uses for the limit columns. No other schema changes; `max_retries` keeps `0` as no limit, which `deliver limits` can replace and never write.

### API Contracts

1. API Contract: `roundfix deliver retry <slug>`, prefix carry. For each Run it carries from, stdout holds `Carried forward from Run <id>: <tasks>` when it carried, then `Not carried from Run <id>: <reason>` when a proof refused a Task, and `Runs again from Run <id>: <tasks>` when a Task of the Run runs again. `<reason>` is the reason a refusal gives today without the whole-set prefix, with `; amended by <commits>` under the rule `carryForwardAmendments` already applies; for a malformed Return Commit it is the reason the carry of Spec 0440 gives, which names the commit. A Task carried with its Return Commit (invariant 12) is listed in `Carried forward` and again, as `<task> (returned)`, before the refused Task in `Runs again`, which is printed for it also when no proof refused a Task. The refusal's five-step recovery text is removed with the refusal it answered.
2. API Contract: `roundfix deliver retry <slug> --fresh`. It performs no Task Carry-Forward. The stage check comes first, as at the Delivery Base: an item that is not parked, which is the stage of an item whose Run the Queue Owner is running, is refused with `item has stage "<stage>" and blocker "<blocker>"; want stage "parked"`, with the flag as without it. After the limit check and before the Plan Sync, a Fresh Retry reads the Active Implement Runs of the Spec in the repository. When `store.OwnerGone` does not prove the owner of one gone, because the process is alive or cannot be checked, the retry is refused with the reason `retry Delivery Queue item "<slug>": Run <run> is still Active and its owner is not proven gone; a Fresh Retry leaves out no Run that may still be running` and the next action `stop the Run with roundfix stop <run>, or with roundfix deliver stop when the Queue Owner is running it, then run roundfix deliver retry <slug> --fresh`, where `<run>` is the earliest created of those Runs; Surface Transcript 9 shows it. That refusal reclaims no Run, merges nothing and records nothing. Otherwise the Fresh Retry reclaims each Active Implement Run of the Spec whose `LocalBranch` is the Item Branch and whose owner process `store.OwnerGone` proves gone, with the reclaim the queue's carry makes since Spec 0441, so that Run is terminal and reads as interrupted. It then prints `Fresh Retry: left out Run <id>` for each Implement Run of the Spec in the repository, or `Fresh Retry: no Run of <slug> to leave out`, and records each as a left-out Run. None of them can still settle a Task, so the carry before a Run of Spec 0441 finds no Run of the item from before the Fresh Retry to carry from. A later refusal or revert of the retry does not undo the reclaim, which records that a process is gone, as the reclaim of a plain retry's carry does. The flag is accepted on every path of the retry. A refusal of invariant 4 gains the next action `run roundfix deliver retry <slug> --fresh; the Tasks settled only in the Runs it leaves out run again`.
3. API Contract: Plan Sync. An accepted retry that merged prints `Plan Sync: merged <default branch> at <commit> into <item branch>`. A conflict outside the declared derived paths refuses with the reason `Plan Sync conflict: <paths>` and the next action a `pull-request-conflict` park gives today. An item worktree that is not clean refuses before the merge.
4. API Contract: Plan Amendment and Delivery Revalidation. An accepted retry prints one `Plan Amendment:` line per commit of invariant 8, covered or not, and `Revalidated the plan of <slug> before the Run.` when invariant 7 ran it. Findings refuse with the reason `revalidation failed: <codes>` that the retry of an item without a Run gives today. The next action is `amend the plan on the Item Branch in <worktree>, commit, then run roundfix deliver retry <slug>`; when the Plan Sync brought the failing plan it is `merge <default branch> into the Item Branch in <worktree>, amend the plan there, commit, then run roundfix deliver retry <slug>`.
5. API Contract: the count line. Every accepted retry ends its own lines with `Retries of <slug>: <count> of <limit>; this retry was counted` or `…; this retry was not counted: <reason>`, with `<count> with no limit` when the queue has none. The reasons are `the item was parked <class>`, `the merge was made outside the queue`, and `Run <id> settled <n> Task(s) for the first time`. A park class wins over progress.
6. API Contract: the refusal form. `Retry refused` keeps its `Reason:`, `Item:` and `No side effects:` sections byte for byte and gains a last section `Next:` when the refusal carries a next action. The refusal at the retry limit carries `raise the limit with roundfix deliver limits --max-retries <n>, then run roundfix deliver retry <slug>`.
7. API Contract: `roundfix deliver limits --max-retries <n>`. With `n` at least `1` and a Delivery Queue, it prints `Retries per item: <previous|none> -> <n>` and exits `0`, with or without a Queue Owner. A missing flag (`max-retries is required`), a value below `1` (`max-retries must be at least 1`), a positional argument and a repository without a Delivery Queue refuse in the Preflight form with exit `2` and write nothing. `deliverUsage` and the top-level synopsis gain the command and `--fresh`.
8. API Contract: `roundfix deliver status`. For each parked item with an Item Branch and an active Spec folder, when `rev-list refs/heads/<item branch>..<default head> -- <Spec folder>` is not empty, it prints the plan line of Surface Transcript 8 before the item's `Park:` line. It reads the default branch through `correctionDefaultHead`, as the `Corrections:` line does, and fetches nothing.

### Surface Transcripts

The lines of transcripts 1 to 6, 8 and 9 are designed here and do not exist at the Delivery Base; the Preflight form of transcript 7 and the sections of `Retry refused` were copied from the product at the plan branch's head.

1. Surface Transcript: a retry after the second Task's plan was amended on the Item Branch.

   ```transcript
   $ roundfix deliver retry <slug>
   stdout:
   Plan Amendment: <commit> "<subject>" has no Correction; declare with roundfix corrections declare --spec <slug> --class plan --artifact <prd|techspec|tasks> --reason <text> --commit <commit>
   Revalidated the plan of <slug> before the Run.
   Carried forward from Run <run>: task_01
   Not carried from Run <run>: Task task_02 declared input(s) moved: <paths>; amended by <commit>
   Runs again from Run <run>: task_02, task_03
   Retried <slug>: <blocker> -> running
   Retries of <slug>: <count and verdict>
   ...
   stderr:
   exit: 0
   ```

2. Surface Transcript: a Fresh Retry of an item with one ended Run.

   ```transcript
   $ roundfix deliver retry <slug> --fresh
   stdout:
   Fresh Retry: left out Run <run>
   Retried <slug>: <blocker> -> running
   Retries of <slug>: <count and verdict>
   ...
   stderr:
   exit: 0
   ```

3. Surface Transcript: a retry that brings a plan fix from the default branch.

   ```transcript
   $ roundfix deliver retry <slug>
   stdout:
   Plan Sync: merged <default branch> at <commit> into <item branch>
   Revalidated the plan of <slug> before the Run.
   ...
   Retried <slug>: <blocker> -> running
   Retries of <slug>: <count and verdict>
   ...
   stderr:
   exit: 0
   ```

4. Surface Transcript: a retry refused because the plan a Plan Sync brought fails the strict Spec Consistency Check.

   ```transcript
   $ roundfix deliver retry <slug>
   stdout:
   stderr:
   Retry refused

   Reason:
     retry Delivery Queue item "<slug>": revalidation failed: <codes>

   Item:
     stage: parked; blocker: <blocker>

   No side effects:
     Roundfix did not change the Delivery Queue item, start a queue owner, commit, or push.

   Next:
     merge <default branch> into the Item Branch in <worktree>, amend the plan there, commit, then run roundfix deliver retry <slug>
   exit: 2
   ```

5. Surface Transcript: a counted retry refused at a limit of one.

   ```transcript
   $ roundfix deliver retry <slug>
   stdout:
   stderr:
   Retry refused

   Reason:
     retry Delivery Queue item "<slug>": retry count 1 reached queue limit 1: Delivery Queue item retry limit reached

   Item:
     stage: parked; blocker: <blocker>

   No side effects:
     Roundfix did not change the Delivery Queue item, start a queue owner, commit, or push.

   Next:
     raise the limit with roundfix deliver limits --max-retries <n>, then run roundfix deliver retry <slug>
   exit: 2
   ```

6. Surface Transcript: the limit of a queue in delivery raised from one to three.

   ```transcript
   $ roundfix deliver limits --max-retries 3
   stdout:
   Retries per item: 1 -> 3
   stderr:
   exit: 0
   ```

7. Surface Transcript: `deliver limits` without its flag.

   ```transcript
   $ roundfix deliver limits
   stdout:
   stderr:
   Preflight failed

   Reason:
     max-retries is required

   No side effects:
     Roundfix did not create a Run, fetch Review Source issues, start an Agent, commit, or push.

   Usage:
     Run 'roundfix deliver limits --help' for usage.
   exit: 2
   ```

8. Surface Transcript: the status view of a parked item whose Item Branch is behind the Spec's plan.

   ```transcript
   $ roundfix deliver status
   stdout:
   ...
   Plan: <slug> Item Branch is behind the Spec's plan on <default branch>; roundfix deliver retry <slug> brings it
   ...
   stderr:
   exit: 0
   ```

9. Surface Transcript: a Fresh Retry refused while a Run of the Spec is Active with a live owner.

   ```transcript
   $ roundfix deliver retry <slug> --fresh
   stdout:
   stderr:
   Retry refused

   Reason:
     retry Delivery Queue item "<slug>": Run <run> is still Active and its owner is not proven gone; a Fresh Retry leaves out no Run that may still be running

   Item:
     stage: parked; blocker: <blocker>

   No side effects:
     Roundfix did not change the Delivery Queue item, start a queue owner, commit, or push.

   Next:
     stop the Run with roundfix stop <run>, or with roundfix deliver stop when the Queue Owner is running it, then run roundfix deliver retry <slug> --fresh
   exit: 2
   ```

## Coverage Map

- Goal 1 → Retry path, Plan change read, Baseline rule
- Goal 2 → Prefix carry, Left-out Run record
- Goal 3 → Plan Sync, Plan change read, Delivery Revalidation in the Retry path
- Goal 4 → Retry count decision
- Goal 5 → Limits command
- Story 1 → Plan change read, Retry path
- Story 2 → Prefix carry
- Story 3 → Retry path, Retry printers
- Story 4 → Retry path (`--fresh`), Left-out Run record
- Story 5 → Plan Sync, Status plan line
- Story 6 → Plan change read, Retry printers
- Story 7 → Retry count decision, Limits command
- Story 8 → Retry count decision
- Core Feature 1 → Prefix carry (invariants 1 and 12)
- Core Feature 2 → Retry printers (API Contract 1)
- Core Feature 3 → Retry path (invariant 4), Retry printers (API Contracts 2 and 6)
- Core Feature 4 → Retry path (`--fresh`), Left-out Run record (API Contract 2)
- Core Feature 5 → Fresh Retry's Runs (API Contract 2, invariant 13, Surface Transcript 9), Left-out Run record (invariant 2)
- Core Feature 6 → Plan change read (invariant 8)
- Core Feature 7 → Retry path (invariant 7, API Contract 4)
- Core Feature 8 → Plan change read, Retry printers (API Contract 4)
- Core Feature 9 → Plan Sync (invariant 5)
- Core Feature 10 → Plan Sync (API Contract 3)
- Core Feature 11 → Retry path (invariant 6), Retry printers (API Contract 3)
- Core Feature 12 → Status plan line (API Contract 8)
- Core Feature 13 → Retry count decision (invariants 9 and 10)
- Core Feature 14 → Retry printers (API Contract 5)
- Core Feature 15 → Limits command (API Contract 7, invariant 11)
- Core Feature 16 → Limits command (API Contract 7), Retry printers (API Contract 6)
- Core Feature 17 → Build Order steps 1 and 2: the headers and notices of ADR-0170, ADR-0284 and ADR-0367
- Core Feature 18 → Baseline rule
- Core Feature 19 → the skill reference, the user guide, the Skill Coverage Map, the Behavior Surface record and `CONTEXT.md`, written by the step that delivers each part
- Success Metric 1 → Prefix carry, Retry printers, Surface Transcript 1
- Success Metric 2 → Plan change read, Retry path, Surface Transcript 1
- Success Metric 3 → Retry path (`--fresh`), Left-out Run record, Surface Transcript 2
- Success Metric 4 → Plan Sync, Status plan line, Surface Transcripts 3 and 8
- Success Metric 5 → Plan Sync, Retry path (invariant 6), Surface Transcript 4
- Success Metric 6 → Retry count decision, Surface Transcript 5
- Success Metric 7 → Limits command, Surface Transcripts 6 and 7
- Success Metric 8 → Retry count decision, invariants 3 and 10, and the characterization tests kept from the Delivery Base
- Success Metric 9 → Baseline rule

Deviations from the PRD:

- Core Feature 5 names the Delivery Retry as what leaves a Run out. The design keeps a left-out Run also out of the Implement Command's Preflight and out of every carry the queue makes for the item, because the Run a Fresh Retry starts would otherwise be refused by that Preflight as a carry that is available. The whole-set rule of the Preflight is unchanged.
- Core Feature 1 states the prefix for one retry. The design makes the Run it was cut from a left-out Run, because a later retry would otherwise carry a Task settled after the refused one as soon as the refused Task is completed again.
- Core Feature 11 states that a refused retry keeps no Plan Sync. The design restores the head the Item Branch had before the retry, so a carry the same retry applied on top of the Plan Sync is undone with it and repeated by the next retry.

## Absence Evidence

1. `deliver limits` and its store write — command: `grep -rn -e '"limits"' -e 'SetDeliveryQueueMaxRetries' internal/cli internal/store internal/delivery --include='*.go'`; result: no match; `runDeliverCommand` knows `plan`, `start`, `status`, `resume`, `retry` and `stop`, and `roundfix deliver limits --max-retries 3` answers `unknown deliver command "limits"`.
2. The Fresh Retry flag — command: `grep -rn -e '"fresh"' -e 'FreshRetry' -e 'Fresh Retry' internal --include='*.go'`; result: no match; `roundfix deliver retry --fresh <slug>` answers `flag provided but not defined: -fresh`.
3. The left-out Run record — command: `grep -rn -e 'left_out' -e 'LeftOut' -e 'carry_exclusion' internal --include='*.go'`; result: matches only in test case names of `update_check_test.go`, `corrections_report_test.go`, `follow_up_history_test.go`, `phaserecord/read_test.go` and `queueforecast/forecast_test.go`; no table, type or query, and `deliveryCarryForwardRuns` selects by Spec, branch and state alone.
4. The Plan Sync and the plan change read — command: `grep -rn -e 'PlanSync' -e 'Plan Sync' -e 'PlanAmendment' -e 'Plan Amendment' internal --include='*.go'`; result: no match; `(*Engine).Retry` fetches nothing and calls `Revalidate` only when `item.RunID` is empty.
5. The progress instant — command: `grep -rn -e 'progress_since' -e 'ProgressSince' internal --include='*.go'`; result: no match; `DeliveryQueueItem` and `delivery_queues` hold no time, and `RetryDeliveryQueueItem` decides the increment from the stored blocker alone.
6. The status plan line — command: `grep -rn -e 'behind the Spec' internal/cli --include='*.go'`; result: two matches in `permissions.go` and its test about a delivery's push and merge; none in the status view.
7. The Baseline rule — command: `grep -rn -e 'rule.spec.plan-amendment' -e 'Plan Amendment' internal/baseline docs/agents`; result: no match; the routing guide's only sentence on a plan change during delivery is in `clause.spec.open-authoring-question-02-record`.
8. The `Next:` section of `Retry refused` — command: `sed -n 361,374p internal/cli/deliver.go`; result: `printDeliverRetryRefusal` prints `Reason:`, `Item:` and `No side effects:` and never reads `NextAction()`.
9. The reclaim a Fresh Retry makes — command: `grep -n -e 'reclaimOrphanedActiveRun' -e 'OwnerGone' internal/cli/deliver_workflow.go internal/delivery/engine.go`; result: one match, `store.OwnerGone` in `RunSlots`, whose comment says it never reclaims a Run; the retry path reclaims nothing at this plan's head, and Spec 0441 adds the reclaim to `CarryForward`, which a Fresh Retry does not call.
10. The Return Commit in the prefix — command: `grep -rn -e 'Roundfix-Returned-Task' -e 'ReturnCommit' -e 'Return Commit' internal --include='*.go'`; result: no match at this plan's head; Spec 0440 adds the commit and its read in `carryForwardTaskCommits` for a set carried whole, and no plan states the rule for a prefix.
11. The refusal of a Fresh Retry while a Run is live — command: `grep -n -e 'OwnerGone' -e 'ProcessAlive' internal/delivery/engine.go internal/cli/deliver_workflow.go`; result: one match, the `store.OwnerGone` of `RunSlots` that item 9 names; `(*Engine).Retry` reads no Run's owner, and its only refusal that meets a Run still running is the stage check, `retry Delivery Queue item %q: item has stage %q and blocker %q; want stage %q`, which refuses every item that is not parked.

## ADR Alternatives

- ADR-0485: the design takes its decision and none of its rejected alternatives: the prefix follows settlement order and not the Task Graph's edges, the Reconcile Command, the Preflight and the queue's three carries keep the whole-set refusal, and a Fresh Retry leaves out every Run of the Spec and not one named Run, and is refused while one of them is Active with a live owner instead of leaving it out.
- ADR-0477: the design changes none of the carries that decision adds at a stop, at a hold and before a Run: they keep the whole-set refusal and their accepted outcomes. They read `deliveryCarryForwardRuns`, so they skip a left-out Run, and a Fresh Retry makes that decision's reclaim itself before it records what it leaves out. No rejected alternative is taken.
- ADR-0483: the design takes its carry rule with the carried prefix as the set: a Return Commit goes with its Task's settlement commit, and the returned Task is work to attempt. A malformed Return Commit still refuses; on the Delivery Retry the refusal cuts the prefix at the Task it names, as ADR-0485 decides for every refusal that names a Task. The carry writes no status, which that decision rejected.
- ADR-0486: the design takes its decision and none of its rejected alternatives: no pull request on the default branch first, no explicit sync flag, no merge at every retry, and no refusal for an amendment without a Correction.
- ADR-0487: the design takes its decision: a change of the plan or of the Item Branch is not progress, no new queue is needed to change the limit, and the deadline and the token ceiling are not settable.
- ADR-0170: amended in part by ADR-0485 for the Delivery Retry; its rule that a Task completed on the target is nothing to carry is kept, and the whole-set refusal is kept for every other caller. The maintainer decided the change in the Rule Challenge the PRD records under `## Rule challenges`, answered 2026-12-09.
- ADR-0284: amended in part by ADR-0485; the design takes its rejected "carrying part of a refused set" for the Delivery Retry only, by the same answer of 2026-12-09 in the PRD's `## Rule challenges`. Item-level binding and ignoring planning files stay rejected, and the Binding Text proof is unchanged.
- ADR-0367: amended in part by ADR-0486, by the maintainer's answer `01a25bd9-fda4` the PRD's `## Decisions` quotes: Delivery Revalidation also runs on the retry of an item that has run when its plan changed. Its rejected alternatives about the Numbered File Collision are untouched.
- ADR-0192: the Plan Sync merges and regenerates the declared derived paths through the resolver that decision introduced; a rebase stays rejected.
- ADR-0435: the Plan Sync is no Base Update: the retry makes it, not the Queue Owner, for a parked item, and it does not count in the three a Queue Owner makes per item. None of its rejected alternatives is taken.
- ADR-0422: the Plan Sync commit carries the queue's mark and is no Correction Sign; a Plan Amendment commit is an unmarked commit on the first-parent line and is one. No trailer is required of the Supervisor, which that decision rejected.
- ADR-0417: the retry declares nothing and refuses nothing for a missing Correction; the requirement stays with each repository's setting, and refusal at the fix stays rejected.
- ADR-0245: its uncounted retry from a `runtime-infrastructure` park is kept and wins over the progress reason.
- ADR-0370: its uncounted retry from a `disk-full` park is kept the same way.
- ADR-0237: a merge made outside the queue is still recorded before any count, and its retry now says that it was not counted.
- ADR-0472: its uncounted retry from the `held` Park Class is kept; the store and the engine apply it before the progress decision.
- ADR-0199: the deadline and the Queue Token Ceiling stay fixed at the start of the queue; only the retry limit is written by `deliver limits`.
- ADR-0398: every parked item keeps its way back; the Plan Sync and the Fresh Retry add no park and no stage.
- ADR-0450: a retry still ends with a proven live Queue Owner or parks the item as it was; the revert also removes the left-out Runs and restores the progress instant. Neither rejected alternative is taken. That decision states the owner a retry ends with and no refusal for a Run still running; the stage check that refuses an item that is not parked is older and unchanged.
- ADR-0139: the design adds no second Active Run for a Spec and changes neither the lock nor its key: a Fresh Retry is refused while a Run of the Spec is Active with a live owner, where leaving that Run out would send the Queue Owner to the lock with the Run's later work already set aside.
- ADR-0423: an undeclared Plan Amendment commit still parks the item at its merge in a repository that requires a Defect Class; the retry only names it earlier, and no rejected alternative is taken.
- ADR-0424: the retry names the `roundfix corrections declare` command and the `C<n>` name of the Correction that covers a commit; it adds no command to that group.
- ADR-0233: not applicable — the design changes nothing about how a skill version raise is regenerated at the merge; each step raises the version with the record command as it stands.
- ADR-0250: not applicable — step 4 records the module versions with the command that decision describes and changes no part of it.
- ADR-0256: not applicable — this Spec's delivery makes no release.
- ADR-0274: not applicable — no Agent turn or its acceptance changes.
- ADR-0279: not applicable — the owner lines of the status view are untouched; the plan line is a line of the item.
- ADR-0327: not applicable — no build cache is read or trimmed.
- ADR-0334: not applicable — no build cache is read or trimmed.
- ADR-0335: not applicable — it decides what a stop costs a Run; what a retry costs a queue item is ADR-0487's, and the Idea cites it only as the precedent.
- ADR-0345: not applicable — the derived-record writers are run as they are and none is added.
- ADR-0346: not applicable — the skills a Run Agent loads do not change.
- ADR-0365: not applicable — the review capacity and the turn lines of the status view are untouched.
- ADR-0394: not applicable — no build cache setting changes.
- ADR-0395: not applicable — no reason for which an item stops is added or removed.
- ADR-0420: not applicable — the Correction Record keeps its file and form; the retry reads it through the existing readers and writes nothing.
- ADR-0426: not applicable — the Corrections Report is unchanged; after the delivery pull request merges, the default branch holds the amended plan it reads.
- ADR-0452: not applicable — no platform or lane of the Delivery Queue changes.

## Integration Points

- Git, through `preflight.GitRunner`: the fetch of the default branch with the remote `ResolveConflict` uses, `rev-list` and `log` over the Spec folder, the merge, and `reset --hard` to a head the retry read itself.
- The Correction Record under Roundfix Home, read through `correction.Standing` and `correction.Undeclared` to say whether a Plan Amendment commit is covered. Nothing writes it.
- The Run Database: the two records above and the Run journals `loadReconcileTaskCoverage` already replays.
- The Baseline: the module sources and the three repository-owned commands of the authorization record that regenerate its derived files, the golden guides and this repository's guides. No external service is touched.

## Testing Approach

No new seam. Each part attaches where its neighbour is tested today.

- Engine, with fakes and a real store (`internal/delivery`): `fakeItemRecovery` and `seedParkedRetryItem` gain the new methods and fields. Tests cover the order of the Implement path, the stage check before a Fresh Retry reads any Run, the read of `RunsToLeaveOut` before the Plan Sync and its refusal with nothing written, the restore after each refusal, the count decision with each uncounted class, the limit check against a counted and an uncounted retry, and the revert.
- Store (`internal/store`): the migration from the previous schema, the left-out Runs and the progress instant in one transaction, the revert, and `SetDeliveryQueueMaxRetries` with and without a queue and with a recorded owner.
- Workflow, with real Git and a real Run Database (`internal/cli`): `createDeliveryRetryRun` builds an ended Run with settled Tasks in order; `newConflictFixture` builds the default branch, the Item Branch and the declared derived paths. Tests cover the prefix with each kind of refused proof, a Return Commit written on the fixture's Run Branch in the form Spec 0440 gives it (carried with a Task of the prefix, left behind with a refused Task, malformed with and without a Task to cut at), a Fresh Retry over an Active Run whose owner is gone, followed by `KeepSettledTasks`, which must carry nothing from it, a Fresh Retry over an Active Run whose owner is the test process, which must be refused with the Run still Active, nothing reclaimed and nothing recorded, and accepted once that owner is gone, a left-out Run in the next retry and in `inspectSpecCarryForwards`, the Plan Sync gate, its conflict and its restore, the Plan Amendment set of invariant 8, and `reconcile --carry-forward` on a Run with one refused Task, which must refuse the whole set as before. `TestRetriedItemRunsWithItsCompletedTasksCarried` is the model for the Tasks the new Run executes.
- Command (`runCLI`): every line of the nine Surface Transcripts, the unchanged bytes of a refusal without a next action, the help text and the status line.
- `deliver_retry_amendment_test.go` and `TestItemRecoveryRefusalNamesTheRunsAlreadyCarried` pin the behavior this Spec changes; the step that changes it rewrites them, and the QA gate records the whole-set refusal at the Delivery Base as the characterization of Success Metric 1.
- Baseline (`internal/baseline`): a test of the new rule's place and force beside `open_authoring_question_clauses_test.go`, and the new clause's force in `clause_characterization_test.go`.
- The QA gate proves the Success Metrics through the built binary. A test builds a binary only through `testfixture.ProductBinary`.

## Build Order

The Spec requires Spec `0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends` and Spec `0441-a-paused-item-loses-no-settled-task`: `_tasks.md` names both under `requires`. Spec 0438 adds the `held` Park Class at the two count sites step 3 changes, and Spec 0441 adds the queue's carries at a stop, at a hold and before a Run, which read `deliveryCarryForwardRuns` and so obey invariant 2 without a change of their own. Spec 0441 in turn requires Spec `0439-runs-finish-clean-and-fast` and Spec `0440-runs-close-clean-on-the-first-attempt`, so the Return Commit of ADR-0483 and its read in `carryForwardTaskCommits` are on the Delivery Base without a `requires` entry of this Spec.

1. The prefix carry and the Fresh Retry: invariants 1 to 4, 12 and 13, the left-out Run record with its migration, `RetryOptions`, API Contracts 1, 2 and the `Next:` section of 6, Surface Transcripts 2 and 9, the headers and notices of ADR-0170 and ADR-0284, and the `deliver` reference, user guide and glossary entries of **Fresh Retry**, **Task Carry-Forward** and **Delivery Retry**.
2. The Plan Sync, the Plan Amendment and the revalidation before the Run: invariants 5 to 8, API Contracts 3, 4 and 8, Surface Transcripts 1, 3, 4 and 8, the header and notice of ADR-0367, and the entries of **Plan Sync**, **Plan Amendment** and **Delivery Revalidation** (depends on: 1, which changes the same path of `(*Engine).Retry`, `RetryResult`, the printers and the same documents).
3. The retry count and `deliver limits`: invariants 9 to 11, the progress instant with its migration, API Contracts 5, 6 for the limit and 7, Surface Transcripts 5 to 7, the Skill Coverage Map entry of `command deliver limits`, and the entries of **Delivery Queue Limit** and **Delivery Queue** (depends on: 1, 2, which change `engine.go`, `internal/store/delivery.go`, `deliver.go` and the same documents).
4. The Baseline rule: `rule.spec.plan-amendment` with one mandatory clause, listed last in `guide.spec-routing`, and the reworded sentence of `clause.autonomous.loop-01-qa-once`, followed by the three Baseline regenerations of the authorization record in their order (depends on: 2, which delivers the route the rule states).
5. The QA gate (depends on: 3, 4).

Steps 1 to 3 each end with `make skills-sync`, the skill version record and the Behavior Surface record, because each changes the `deliver` reference and a fingerprint of that record.

## Risks & Considerations

- The reset of invariant 6 is the only destructive Git operation the Spec adds. It runs only after the retry proved the worktree clean, only to the head the same retry read, and only when that retry made the merge. A test proves each of the three conditions by removing it.
- A retry that made a Plan Sync, carried a newer Run and was then refused for an older Run under invariant 4 loses that carry. The next plain retry repeats it; a Fresh Retry after it runs those Tasks again, which its next action says.
- A new mandatory clause in a rule the profile lists under `requiredRules` needs a Source Baseline row. A trial on a copy of this branch showed `catalog.sourceBaseline.required-clause.missing` for a clause added to `rule.spec.artifacts`, and a clean regeneration for a rule of its own listed in the guide. The Task must not move the clause into a required rule.
- The module `version` lines are written by the record command; the Task names the next version and never a number.
- `baseline update` also writes `.secondbrain-export`, which is no Governed Path, when ADRs were added since it last ran; the record lists it as an output.
- The status line reads `origin/<default>` and the Plan Sync fetches the configured push remote. In a repository whose push remote is not `origin` the line can lag the retry; the retry is what decides.
- A retry that races `deliver limits` can be refused by the engine's check on the limit it read first; the store transaction reads the limit again and decides the write.
- `deliverUsage` is one string behind every `command deliver` fingerprint, so steps 1 and 3 re-record all of them, and step 2 re-records the user guide's.
- Spec 0441 changes the definition of **Task Carry-Forward**, the `deliver` reference and the `SKILL.md` pair too. This Spec is delivered after it and writes on its text.
- Spec 0441's invariant 3 lets no Run start while an earlier Run of the item holds a settled Task that is neither completed on the Item Branch nor refused. A left-out Run is the one exception this Spec adds, on purpose: the Supervisor set that work aside with a Fresh Retry, or a retry cut it. A test of Spec 0441 that pins the invariant over every Run is narrowed to the Runs that are not left out by the step that adds the record.
- The Return Commit is read through the code Spec 0440 delivers. The fixtures of step 1 write one by hand with that Spec's message form and trailers; if Spec 0440 lands another form, the step follows the form on the Delivery Base and keeps invariant 12.
- The refusal of invariant 13 reads `store.OwnerGone`, which does not answer gone for an owner it cannot check: a process identity it cannot read or compare, or a Run without a recorded owner. Such a Run refuses every Fresh Retry until `roundfix stop <run>` ends it. That is the safe side, and the refusal names the Run.
- `roundfix deliver stop` ends only the Queue Owner's process tree, and the Queue Owner parks an item only after the `roundfix implement` process of its Run returned. On a parked item the Run that meets the refusal is therefore one the Queue Owner is not running, started by hand or left by an owner that died, and `roundfix stop <run>` ends it; the next action names it first and keeps `roundfix deliver stop` for a Run the Queue Owner is running.
- A plain retry reads no Run's owner, as at the Delivery Base, and this Spec does not change that: it carries nothing from a Run that is still Active, and the lock of ADR-0139 is what the next Run meets.

## Glossary

- not a term: **left-out Run** — the name of a store record; the glossary states the behavior under **Fresh Retry** and **Task Carry-Forward**, which the PRD declares.
- not a term: **progress instant** — the column `progress_since_unix`; the glossary states the counting rule under **Delivery Queue Limit**.

## Decisions

- The prefix is cut in the delivery caller, on the ordered candidates `inspectCarryForwardsForRun` already returns, so the Reconcile Command and the Preflight share the proof code and keep their rule. See ADR-0485.
- A Run that lost its suffix and every Run a Fresh Retry found are kept in one record, and the selector of the queue's carry and the Preflight's inspection both read it. A watermark by time was rejected, because the Fresh Retry must name each Run.
- A Fresh Retry is refused while an Implement Run of the Spec is Active and its owner is not proven gone; otherwise it reclaims the item's Active Runs whose owner is gone and then leaves out every Implement Run of the Spec. Listing terminal Runs only was rejected in the Praetor's plan review of 2026-12-09: the carry before a Run of Spec 0441 would reclaim a dead owner's Run afterwards and carry its Tasks. Leaving out a Run whose owner is alive was rejected by the Praetor's closure `01a25c67-3061` of the same day: that Run would keep running beside the Run the retry returns the item for, and what it settled later would be lost without a notice. The read comes before the Plan Sync, so a refused Fresh Retry never merges into or resets the Item Branch while a Run may be writing. The stage check already refuses the retry of an item whose Run the Queue Owner is running; it is kept, with a test, and gains no next action.
- A Return Commit goes with the prefix, with the carried prefix as the set of ADR-0483's rule, and a malformed one is a refusal of the Task it names: it cuts the prefix there, and refuses the retry only when the Run holds no settlement commit of that Task to cut at. Refusing the retry for every malformed Return Commit was rejected, because the Tasks settled before the returned one do not depend on it, which is the reason ADR-0485 gives for the prefix.
- The Plan Sync reuses the merge `ResolveConflict` makes, with its derived-path regeneration, its abort and its delivery trailer, behind a gate on the Spec folder. See ADR-0486.
- A refused retry restores the Item Branch only when it made a Plan Sync. Without one a refusal leaves what it leaves today, so the carry of an earlier Run that a later refusal follows is kept as the PRD's Core Feature 3 asks.
- The plan change is read from Git, from the starting commit of the item's last Run, and not from a stored digest of the plan.
- Progress is read from the Run journals against an instant stored on the item, set at the start of the queue and at every accepted retry. See ADR-0487.
- The engine computes the count decision once and passes it to the store, which keeps its own limit check on the same decision.
- The amendment route is one Baseline rule of its own in the routing guide, and the autonomous-work guide's sentence names the command and points at it, so the route is stated once.
- The Governed Paths were measured with `speccheck.GovernedPath`; the proposed authorization record and the Tooling authority rows of the PRD and of this document hold the same eleven paths.
