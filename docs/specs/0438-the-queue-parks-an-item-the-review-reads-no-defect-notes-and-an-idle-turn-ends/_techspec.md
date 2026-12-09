---
spec: 0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends
prd: _prd.md
created: 2026-12-09
---

# The queue parks an item by hand, the review reads no-defect notes, and an idle turn ends — Technical Spec

## Executive Summary

Three small corrections, each inside an existing seam. The review classifier in `internal/cli/review.go` learns the Review Note and keeps the hidden-finding guard of ADR-0174. The Delivery Queue gains `roundfix deliver park`, a store write that parks one item as `held: <text>` only while no Queue Owner runs, a `held` Park Class whose retry is not counted, and a stop that names what it interrupted. The Agent runner gains an idle timer in `RunPrompt`, the single prompt path of every ACP Runtime, and the Daemon recovers an Idle Turn through the same fallback path as a Provider System Error; the QA settlement journals the QA Report's decision lines. The main trade-off is safety against convenience in two places: a note after a leading `No findings` passes only when it names no source location, so some honest notes still block, and `deliver park` refuses while the owner runs, so holding an item costs a stop.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; the new Park Class and blocker are fixed strings. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work reads Agent output, the local queue store and local Run events; no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0471, ADR-0472 and ADR-0473 are this Spec's decisions; ADR-0471 amends ADR-0174, whose guard stays for content before the verdict and located lines after it; ADR-0473 amends ADR-0458 and follows ADR-0245, ADR-0274 and ADR-0335 for runtime infrastructure; ADR-0279, ADR-0365, ADR-0395 and ADR-0450 keep the Queue Owner's record and status rules. The design keeps ADR-0196: "A pre-PR review finding parks only after validation". It keeps ADR-0373: "A proven owner identity mismatch means the owner is gone for every liveness reader". ADR-0272, ADR-0276, ADR-0286, ADR-0317, ADR-0384 and ADR-0451 are listed only to record why they do not apply. ADR-0450: "A Delivery Retry ends with a live Queue Owner". Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: the Roundfix skill's `review` and `deliver` references and its `SKILL.md` pair, which are plugin declarations. express maintainer authorization: granted 2026-12-09 in the maintainer's decision 01a25b18, quoted in the operative record. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0438-the-queue-parks-an-item-the-review-reads-no-defect-notes-and-an-idle-turn-ends/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/review.md`, `.agents/skills/roundfix/references/deliver.md`. The list bounds Governed Paths only; the ordinary paths each Task declares change as its requirements say, and the Daemon records an undeclared one under `## Recorded paths`.

## System Architecture

No package or layer is added.

| Component | Where | Change |
| --- | --- | --- |
| Review classifier | `classifyReviewCommandResult`, `splitReviewFindings`, `reviewRecord` in `internal/cli/review.go` | Review Notes (API Contracts 1 and 2), the `notes` field |
| Review reference and guide | `.agents/skills/roundfix/references/review.md`, mirror, `docs/user-guide/commands/review.md` | The verdict paragraph (API Contract 3) |
| Queue store | `internal/store/delivery.go` | `HoldDeliveryQueueItem`; `held` joins the uncounted retry prefixes |
| Delivery Engine | `internal/delivery/engine.go`, `park_class.go` | `BlockerHeld`, `ParkClassHeld`, uncounted retry |
| Deliver command | `internal/cli/deliver.go`, `internal/cli/cli.go` | `deliver park`, the stop lines, the usage (API Contracts 4 to 6) |
| Deliver reference and guide | `.agents/skills/roundfix/references/deliver.md`, mirror, `docs/user-guide/commands/deliver.md`, `docs/references/skill-coverage.json` | `park`, stop, the idle park reason, QA decision lines |
| Agent runner | `RunPrompt` in `internal/agent/acpx_runner.go`, new `internal/agent/idle_turn.go` | The idle timer and `IdleTurnError` (API Contract 7) |
| Agent Session owner | `internal/daemon/agent_session_owner.go` | Idle limit on task and qa turns; recovery like a Provider System Error (API Contract 8) |
| QA settlement | `settleTask` in `internal/daemon/task_engine.go`, `internal/spec/decisions_needed.go` | QA Report decision lines (API Contract 9) |
| Delivery workflow and status | `internal/cli/deliver_workflow.go`, `internal/cli/deliver_decision_lines.go` | `idle_turn` exhausted → runtime infrastructure; decision lines of every item between Run and merge |

The Queue Owner already skips a parked item and exits when every item is parked, so a held item needs no owner change. `RunPrompt` is the one prompt path for Codex, Claude and OpenCode through acpx, so the idle timer needs no per-runtime plumbing.

## Implementation Design

### Interfaces

```go
// internal/agent
type IdleTurnError struct {
	Runtime string
	Limit   time.Duration
	LogPath string
}
func (err *IdleTurnError) Error() string // "Agent turn was idle for <limit> with no event from the ACP Runtime"
func DescribeIdleTurn(err error) (IdleTurn, bool) // false for a stop or a cancelled context
// ExecuteRequest gains IdleLimit time.Duration; zero disables the timer.

// internal/store
// Refuses when the stored owner PID is not expectedOwnerPID, the owner the caller proved not running.
func (store *Store) HoldDeliveryQueueItem(ctx context.Context, gitRoot, specSlug, reason string, expectedOwnerPID int) (DeliveryQueueItem, error)

// internal/spec
func QAReportDecisionsNeeded(content string) []string
```

### Data Models

- Pre-PR Review Record: `notes`, a list of strings in answer order, omitted when empty. `findings` and `findingItems` hold only the entries that are not notes.
- Delivery Queue item: no schema change; a held item is `stage: parked`, `blocker: held: <reason>`, with its retry count, branch, worktree and Run unchanged.
- Daemon event: phase `idle_turn` with `scope_kind`, `scope_id`, `selection`, `limit` and `recovery` (`fallback` or `exhausted`), `retry_spent: false`, as `provider_system_error` has.

### API Contracts

1. API Contract: Review Notes under a findings verdict. Each entry `splitReviewFindings` yields is a Review Note when its text, with Markdown emphasis and backticks removed and case folded, begins with one of `no defect`, `not a defect`, `no issue`, `no finding`, `no problem`, `no change needed`, `no action needed`, at its start or right after a leading location token (one token without spaces) and its separator `: `, ` — `, ` – ` or ` - `. Notes leave `findingItems`; the remaining entries are numbered `F1`... in order. With no entry left, the outcome is `reviewed` and exit `0`; otherwise `findings` and exit `1` as today.
2. API Contract: Review Notes after a no-findings verdict. When the final message's first content line is the only verdict and is a no-findings verdict (`No findings` normalized, or `Findings:` with `none`, `n/a` or `no findings` after the colon), every later content line is a Review Note and the outcome is `reviewed`, unless a later line names a source location — a path with an extension followed by `:<line>`, `:<line>-<line>` or `#L<line>` — and does not begin with a no-defect phrase of API Contract 1; then the review blocks with `unclassifiable agent output: no-findings verdict does not account for other content`. Content before the verdict and a second verdict block as today.
3. API Contract: the verdict paragraph of the `review` reference and of the user guide's `review` page replaces "A pass must be the whole answer" with the rules of API Contracts 1 and 2 and names the `notes` field.
4. API Contract: `roundfix deliver park <slug> --reason <text>`. Exactly one slug; `--reason` is required, non-blank and one line. It refuses, with exit `2` and no change: a missing queue, an item the queue does not hold, an item already `parked` (naming its blocker) or `merged`, a queue whose recorded Queue Owner is proven running, naming its PID and `roundfix deliver stop`, and a queue whose recorded Queue Owner is alive but whose identity is unreadable, which ADR-0373 counts as present: that refusal prints the diagnostic and exit code Delivery Retry gives the same owner (ADR-0450). Otherwise it writes `stage: parked`, `blocker: held: <text>` in one transaction that re-reads the item and the owner, and prints Surface Transcript 1.
5. API Contract: the `held` Park Class. `ClassifyPark` returns class `held` and next action `run roundfix deliver retry <slug> to return it to the queue`; `roundfix deliver status` prints `Park: <slug> held: run roundfix deliver retry <slug> to return it to the queue`. `roundfix deliver retry <slug>` on a held item takes the path any other park takes from the item's state and leaves its retry count unchanged.
6. API Contract: `roundfix deliver stop`, after `Stopped Delivery Queue owner PID <pid>.`, prints for each item whose stage is neither `queued`, `parked` nor `merged`, in queue order, `Interrupted <slug> at <stage>; the next owner start resumes it unless you run roundfix deliver park <slug> --reason REASON.` The usage gains `  roundfix deliver park <slug> --reason <text>` after the `retry` line and `  park    Hold one item until a retry; refused while the owner runs` after the `retry` command line; the top-level usage line reads `roundfix deliver <plan|start|status|resume|retry|park|stop> [<slug> ...]`.
7. API Contract: Idle Turn. With `IdleLimit` above zero, `RunPrompt` restarts a timer from the runner's cancellation clock at the prompt's start and on every line read from acpx standard output. When it fires before the prompt ends, `RunPrompt` cancels the prompt as a cancelled context does, keeps the output read so far, publishes status `idle`, and returns `*IdleTurnError`. A cancelled context still returns a `StopError`.
8. API Contract: Idle Turn recovery. The Agent Session owner sets `IdleLimit` to thirty minutes on task and qa turns, the Verification Feedback turn included, and to zero on every other scope. On an Idle Turn it closes the session and records the failed attempt; for a task or qa scope with a next Fallback Selection it publishes `idle_turn` with `recovery: fallback`, resets an unfinished QA verdict and appends `- idle_turn: <selection>: idle for 30m0s` to the QA Report's `## Agent runtime fallback` section as a Provider System Error does, and continues; otherwise it publishes `recovery: exhausted` and fails the Task with `runtime infrastructure: <scope> was idle for 30m0s`. The delivery workflow reads an exhausted `idle_turn` as `RuntimeInfrastructure = "<scope> was idle for 30m0s"`, so the item parks `runtime-infrastructure: <scope> was idle for 30m0s`.
9. API Contract: QA decision lines. `QAReportDecisionsNeeded` returns, in order, the non-empty questions of the lines `Decision needed: <question>`, optionally behind a list marker, outside the leading frontmatter and outside fenced blocks. When the QA Task settles, the Daemon appends them, after the Task file's own, to the `decisions_needed` of the settlement event and the progress lines. `deliveryDecisionLines` reads the items whose stage is neither `queued` nor `merged`.

Invariants:

```text
1. Every case of TestReviewBlocksEveryPreambleBesideNoFindings and TestReviewBlocksContentBesideANoFindingsVerdict still blocks with its current reason; both functions keep their bytes.
2. A Review Note is never validated, disposed, counted in a round-two lineage or sent to a correction.
3. deliver park writes nothing when it refuses, and never writes while a Queue Owner proven running, or alive with an unreadable identity, is recorded.
4. A held item's retry count, branch, worktree and Run are those it had before the park.
5. A cancelled context ends a prompt as a stop, never as an Idle Turn; an IdleLimit of zero starts no timer.
6. A pre-PR review and a sealed prompt get no idle limit.
7. The decision lines of a Task file's Result keep their order and come first.
```

### Surface Transcripts

1. Surface Transcript: holding an item of a stopped queue.

   ```transcript
   $ roundfix deliver park <slug> --reason <text>
   stdout:
   Held <slug> at <stage>: <text>
   Next: run roundfix deliver retry <slug> to return it to the queue.
   stderr:
   exit: 0
   ```

2. Surface Transcript: a park refused while the owner runs.

   ```transcript
   $ roundfix deliver park <slug> --reason <text>
   stdout:
   stderr:
   Preflight failed

   Reason:
     Delivery Queue owner PID <pid> is running; run roundfix deliver stop before parking <slug>

   No side effects:
     Roundfix did not create a Run, fetch Review Source issues, start an Agent, commit, or push.

   Usage:
     Run 'roundfix deliver park --help' for usage.
   exit: 2
   ```

3. Surface Transcript: a park without a reason.

   ```transcript
   $ roundfix deliver park <slug>
   stdout:
   stderr:
   Preflight failed

   Reason:
     missing required --reason; pass roundfix deliver park <slug> --reason <text>

   No side effects:
     Roundfix did not create a Run, fetch Review Source issues, start an Agent, commit, or push.

   Usage:
     Run 'roundfix deliver park --help' for usage.
   exit: 2
   ```

4. Surface Transcript: a park of an item already parked.

   ```transcript
   $ roundfix deliver park <slug> --reason <text>
   stdout:
   stderr:
   Preflight failed

   Reason:
     Delivery Queue item <slug> is already parked as <blocker>

   No side effects:
     Roundfix did not create a Run, fetch Review Source issues, start an Agent, commit, or push.

   Usage:
     Run 'roundfix deliver park --help' for usage.
   exit: 2
   ```

5. Surface Transcript: a stop that interrupted one running item.

   ```transcript
   $ roundfix deliver stop
   stdout:
   Stopped Delivery Queue owner PID <pid>.
   Interrupted <slug> at running; the next owner start resumes it unless you run roundfix deliver park <slug> --reason REASON.
   stderr:
   exit: 0
   ```

## Coverage Map

- Goal 1 → Review classifier, Review reference and guide.
- Goal 2 → Queue store, Delivery Engine, Deliver command, Deliver reference and guide.
- Goal 3 → Agent runner, Agent Session owner, Delivery workflow and status.
- Goal 4 → QA settlement, Delivery workflow and status.
- Core Feature 1 → API Contract 1. Core Feature 2 → API Contract 2. Core Feature 3 → API Contracts 1 and 2, Data Models.
- Core Feature 4 → API Contract 4, Surface Transcripts 1 to 4. Core Feature 5 → API Contract 5. Core Feature 6 → API Contract 6, Surface Transcript 5.
- Core Feature 7 → API Contracts 7 and 8. Core Feature 8 → API Contract 9. Core Feature 9 → API Contract 3, Deliver reference and guide.
- Success Metric 1 → API Contract 1. Success Metric 2 → API Contract 2, invariant 1. Success Metric 3 → API Contracts 4 and 5, invariants 3 and 4. Success Metric 4 → API Contract 6. Success Metric 5 → API Contracts 7 and 8. Success Metric 6 → API Contract 9. Success Metric 7 → invariant 1, which tests this Spec did not write carry.

Deviations from the PRD: None.

## Absence Evidence

1. Review Note — command: `grep -rn -i -e "no defect" -e "notes" internal/cli/review.go`; result: no note concept and no `notes` field; every entry under a findings verdict becomes a finding.
2. `deliver park` and the `held` Park Class — command: `grep -rn -e '"park"' -e 'ParkClassHeld' -e '"held"' internal/cli internal/delivery internal/store --include='*.go'`; result: no match outside tests; `runDeliverCommand` knows `plan`, `start`, `status`, `resume`, `retry` and `stop`.
3. `HoldDeliveryQueueItem` — command: `grep -n "^func (store \*Store) .*Delivery" internal/store/delivery.go`; result: no store write parks an item outside the engine's `park`.
4. Idle Turn — command: `grep -rni "idle" internal/agent internal/daemon --include='*.go'`; result: no match outside tests; `RunPrompt` waits on the prompt or the context only.
5. QA Report decision lines — command: `grep -rn "DecisionsNeeded(" internal --include='*.go'`; result: only `internal/daemon/task_engine.go` calls it, on the Task file, and the reader reads only `## Result`.

## ADR Alternatives

- ADR-0471: the design takes its decision and neither rejected alternative: lines after a leading verdict are not all notes, and no judge decides.
- ADR-0472: the design takes its decision and neither rejected alternative: no park while the owner runs, and a stop parks nothing.
- ADR-0473: the design takes its decision and none of the rejected alternatives: no configuration key, no fifteen-minute limit, and the turn ends, not the Run.
- ADR-0174: the design amends it through ADR-0471, which the maintainer's decision 01a25b18 asks for, and keeps its rejected alternative rejected: the verdict is still read from the final message only.
- ADR-0458: the design amends it through ADR-0473 and keeps its decision that a Run Agent sends no message.
- ADR-0245: the design keeps its decision: an Idle Turn is runtime infrastructure, recovered without a counted retry, as a Lost Rollout is.
- ADR-0274: the design keeps its decision: a turn that did not finish is not accepted, and an unfinished QA verdict is reset before the fallback.
- ADR-0335: the design keeps its decision: a stop that is not the work's fault does not cost the Run's retry.
- ADR-0279: the design keeps its decision: status still reports a recorded owner proven gone, and `deliver park` treats it as not running.
- ADR-0365: the design keeps its decision: Review Capacity and the owner's order are unchanged; a held item leaves its turn.
- ADR-0395: the design keeps its decision: a stopped owner keeps its record rules, and the stop lines change no record.
- ADR-0450: the design keeps its decision: a Delivery Retry of a held item ends with a live Queue Owner as every retry does.
- ADR-0196: the design keeps its decision: a finding still parks only after validation, and a Review Note is not a finding, so it is never validated.
- ADR-0373: the design keeps its decision: `deliver park` reads an owner whose identity does not match as gone, as every liveness reader does.
- ADR-0272: not applicable — a review record's survival across a fix and the correction scope are unchanged; notes add a field only.
- ADR-0276: not applicable — no row is kept offline; the QA byte invariants compare with the Delivery Base as that ADR requires.
- ADR-0384: not applicable — Machine Verification Capacity is unchanged; an Idle Turn ends an Agent turn, never a Verification.
- ADR-0451: not applicable — the round-two session rule is unchanged; Review Notes never enter a round-two lineage.
- ADR-0286: not applicable — the Correction Review of a fixed round-two finding is unchanged; a Review Note is never a finding to fix.
- ADR-0317: not applicable — the Result Status Note rule is unchanged; a Review Note is another thing, read from the reviewer's answer, not from a Task's Result.

## Integration Points

None. The ACP Runtimes are reached through acpx as today; the idle timer reads only acpx standard output.

## Testing Approach

The existing seams serve. `newReviewCommandFixture` with a scripted `reviewCommandRunner` answer covers API Contracts 1 and 2; the two guard tests stay as they are. The `deliver` command tests seed the queue through `store.Store` and an owner controller fake, as `deliver_retry_test.go` does, and assert Surface Transcripts 1 to 5 whole; the engine and store tests of `internal/delivery` and `internal/store` cover the held park, the skip and the uncounted retry. `RunPrompt` tests already drive a fake acpx script and an injected `cancellationClock`; one test fires the idle timer after one line. The Agent Session owner tests for Provider System Error recovery, `provider_system_error_recovery_test.go`, give the shape for Idle Turn fallback and exhaustion, and `decisions_needed_test.go` gives the settlement seam. `deliver_workflow` tests that read `provider_system_error` cover the `idle_turn` mapping, and the `deliver_decision_lines` tests cover a `reviewing` item.

## Build Order

1. Review Notes: API Contracts 1 to 3, the review reference and guide, the `roundfix` skill version and record, the Behavior Surface record, **Review Note** in `CONTEXT.md`.
2. Idle Turn and QA decision lines: API Contracts 7 to 9, **Idle Turn** and **Decision Needed Line** in `CONTEXT.md` (depends on: 1, which also changes `CONTEXT.md`).
3. `deliver park` and the stop lines: API Contracts 4 to 6, the deliver reference and guide, including the idle park reason and the QA decision lines of step 2, the Skill Coverage Map, the `roundfix` skill version and record, the Behavior Surface record, **Park Class** in `CONTEXT.md` (depends on: 1, 2).
4. The QA gate (depends on: 3).

`_tasks.md` names no `requires`. By the maintainer's decision 01a25b18 the Spec is queued after Specs 0437 and 0432 merge and before Spec 0433. Spec 0432 also changes the `roundfix` skill's `SKILL.md` pair, the owned skill version record, `CONTEXT.md`, `docs/references/behavior-surfaces.json` and `docs/references/skill-coverage.json`; Spec 0436 also changes `internal/cli/deliver_workflow.go`, `internal/daemon/task_engine.go`, `internal/delivery/engine.go`, `internal/delivery/park_class.go`, the deliver reference and guide and the same records. Each of those rebases on this Spec, or this Spec on 0432, when it settles.

## Risks & Considerations

- A reviewer that writes a real defect behind a no-defect phrase passes as a note. The record and the answer file keep the text, and the phrase must open the entry.
- A reviewer that writes its explanation before `No findings`, or names a file and line in a note after it, still blocks. That keeps ADR-0174's guard; the prompt already asks for the verdict alone.
- A silent tool call longer than thirty minutes ends the turn. The declared Verification and the repository Verification run outside the turn and are not bounded.
- `deliver park` reads the owner proof once and writes in one transaction; an owner started between the two reads the parked item on its next pass and skips it.
- The `internal/cli` and `internal/daemon` packages are large; each Task's Verification runs them whole, which costs minutes and buys the 0432 lesson.

## Glossary

- adds: **Review Note**
- adds: **Idle Turn**
- changes: **Decision Needed Line**
- changes: **Park Class**

## Decisions

- No-defect entries and notes after a leading verdict are Review Notes; a located line after the verdict still blocks. See ADR-0471.
- `deliver park` parks while no owner runs, with blocker `held: <text>` and an uncounted retry; a stop names what it interrupted. See ADR-0472.
- An Agent turn idle for thirty minutes ends as an Idle Turn, recovered like a Provider System Error; the QA Report's decision lines are journaled and shown for every item between its Run and its merge. See ADR-0473.
- The QA decision lines join the Idle Turn step, which already changes the Daemon and the delivery workflow; the deliver reference and guide change once, in step 3.
- No `requires`; the queue order of decision 01a25b18 places the Spec.
