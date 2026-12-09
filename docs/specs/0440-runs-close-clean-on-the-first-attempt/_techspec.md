---
spec: 0440-runs-close-clean-on-the-first-attempt
prd: _prd.md
created: 2026-12-09
---

# A Task turn runs the Hand-Back Check, a Result Gap does not settle completed, and a failing integrated tree returns to a Task — Technical Spec

## Executive Summary

The Spec adds one Baseline decision, two readers of a Task's `## Result`, one Settlement Check and one new outcome of the repository Verification that the QA gate already runs. Nothing new is scheduled: the Hand-Back Check runs in the Agent's turn, the Result Gap check is a string scan at settlement, and the Integrated Repository Verification of a gated graph is the command the gate runs today, in the place it runs today. The primary trade-off is that the Hand-Back Check spends Agent seconds in every turn to save a repair and a Run in some turns. It pays only when the declared command is short, so the Daemon records the outcome and the seconds of every check, and the bound and each declaration are corrected from measured Runs. The second trade-off is that a failing integrated tree returns to the last integrated Task, which is not always the Task that broke it, because finding the true one costs one repository Verification for each integration.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. The Baseline decision takes the id `handback.check` in the catalog's existing id scheme, and a Return Commit is known by its commit and its trailers. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work changes local commands, the Daemon's settlement on local Git worktrees and the text an Agent reads. No endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0480, ADR-0481, ADR-0482 and ADR-0483 are this Spec's decisions, and `## ADR Alternatives` relates the design to each ADR listed here. The design keeps the one repair of ADR-0038, the Daemon's ownership of Task status of ADR-0057, the Settlement Check route of ADR-0182 and ADR-0361, the Decision Needed Line of ADR-0458, the Result Status Note of ADR-0317, the Loaded Skill List of ADR-0346, the Unobserved Verification of ADR-0111, the frozen authorization of ADR-0160, the payload tolerance of ADR-0008, the Cause Classes of ADR-0214, the skill coverage of ADR-0256 and the carry rule of ADR-0170, beside which ADR-0483 sets the repeat of a carry over a returned Task. It amends ADR-0257 through ADR-0480, and ADR-0342 and ADR-0096 through ADR-0482, comes after the whole test units of ADR-0470, and follows the missing-decision route of ADR-0372. ADR-0284, ADR-0292, ADR-0453, ADR-0136, ADR-0148, ADR-0406, ADR-0030, ADR-0033, ADR-0056, ADR-0098, ADR-0117, ADR-0135, ADR-0159, ADR-0166, ADR-0258, ADR-0349, ADR-0399, ADR-0455, ADR-0468 and ADR-0469 are listed only to record why they do not apply. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation authorized. The maintainer granted the list below on 2026-12-09 (ai-memory message 01a25bff-0baa-72c1-876e-6e03c3dad135), with the five regenerations of the record and no release, and the Spec-contained record is `approved` with that date, as the PRD's `## Decisions` records. The list below is measured with `speccheck.GovernedPath` over every file the Build Order names and over the files the two record commands, `make baseline-digests` and the Managed Refresh rewrote on a scratch copy. No Makefile, CI workflow, `go.mod`, lint configuration or Project Config change is proposed. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`; Spec-contained authorization record: `docs/specs/0440-runs-close-clean-on-the-first-attempt/_authorization.md`; bounded files: `.agents/skills/implement-task/SKILL.md`, `skills/implement-task/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/implement.md`, `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/references/baseline.md`, `internal/baseline/assets/decisions.json`, `internal/baseline/assets/modules/core.json`, `internal/baseline/assets/modules/spec-workflow.json`, `internal/baseline/assets/profiles/go-cli-tui.json`, `internal/baseline/assets/profiles/go-cli-typescript-monorepo.json`, `internal/baseline/assets/profiles/python.json`, `internal/baseline/assets/profiles/rust-cli.json`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `internal/baseline/assets/templates/index.json`, `internal/baseline/assets/templates/guides/agent-instructions.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/agent-instructions.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`, `docs/agents/agent-instructions.md`, `docs/agents/spec-routing.md`, `docs/agents/setup-context.json`, `skills/baseline_skill_contract_test.go`, `internal/baseline/plan_test.go`, `internal/cli/baseline_plan_test.go`, `internal/cli/baseline_human_test.go`, `internal/cli/baseline_release_gate_test.go`.

## System Architecture

Four existing modules change and no package is added.

**Baseline catalog (`internal/baseline`).** The Hand-Back Check is a new required decision, `handback.check`, beside `verification.gate` and `verification.incremental`. The id keeps the word Verification out of its name, because the check is never one. `decisions.json` defines it, `modules/core.json` lists it in `requiredDecisions`, the five built-in profiles list it, and the agent-instructions template renders it on the line after the two tiers. Two code paths change. `ResolveManifestInput` in `update.go` today fails with exit 2 on a required decision that carries no suggestion; it learns to report one as a new decision with no suggested value. The profile alignment in `profile_alignment.go` gains one blocking divergence when the value equals a selected tier.

**Agent texts.** The rule of ADR-0480 and the Result Gap rule of ADR-0481 are stated in five places that change together: section 7 of the `implement-task` skill, `taskExecutionInvariants` in `internal/agent/spec_prompt.go`, the Task branch of `BuildVerificationRepairPrompt` in `internal/agent/agent.go`, and the clauses `clause.core.verification-two-tiers` and `clause.spec.verification-two-tiers`, which keep their ids. The prompt names the check and the guide that declares it, `docs/agents/agent-instructions.md`. The Daemon reads no Baseline decision and runs no check.

**Settlement (`internal/spec`, `internal/daemon`).** `internal/spec/result_lines.go` holds the walk of `## Result` that `DecisionsNeeded` has today, and two new readers that share it. The Result Gap check is one more `verificationCheck`, appended in `verifyTask` after the secret scan for every non-QA Task, in a graph with or without a QA gate and also when the declared-deletion check replaces the other checks. It reaches the repair turn by the route every failed Settlement Check takes. `settleTask`, which already reads the task file, adds the hand-back outcome to the settlement event and the remaining Result Gaps to `decisions_needed`, which `roundfix deliver status` already prints.

**Integrated Repository Verification (`internal/daemon`, `internal/cli`).** `runQAGate` keeps its order: the hermetic mechanical stage, then the repository Verification, then the QA Report, then the Agent. Only the effect of a failing command changes. `runQARepositoryVerification` returns the Task named by `lastIntegratedTask` and writes a Return Commit (ADR-0483), and the gate writes no report and starts no session. Task Carry-Forward in `internal/cli/carryforward.go` learns to carry a Return Commit and to repeat over a returned Task: one the checkout already holds is nothing to carry, in the shared inspection and in the queue's skip of a Run in `internal/cli/deliver_workflow.go`, and `spec.RecordCarryForward` replaces the provenance of an earlier settlement. The queue's selection of Runs in the same file stops passing over a Run that settled no Task completed when its Run Branch holds a Return Commit. `runTaskAgent` adds a return notice to the first turn of a returned Task.

The Run Time Ledger of Spec `0439-runs-finish-clean-and-fast` keeps recording this command where it records it before this Spec: one `repository_verification` span at the place `qa_gate` for each run of the command, whatever its outcome. The new step name does not move it to `integrated`, because that Spec sets the place in a field of `verificationAttemptRequest` at each call site and no longer reads `Step`. The place `integrated` stays the check of a graph without a QA gate, so the Delivery Report keeps the two graphs apart and its `qa_gate` figure compares across this delivery. This Spec adds no kind, no place and no span: the history walk and the Return Commit of a failure are not recorded on their own, and the Hand-Back Check runs inside the Agent's turn, whose span is `agent_work`.

```mermaid
flowchart LR
  A[last implementation Task integrated] --> B{hermetic facts}
  B -- blocking --> R[QA Report refusal, as today]
  B -- pass --> C{repository Verification}
  C -- pass --> Q[QA Report and QA Agent Session]
  C -- unobserved, red on entry, or no Task found --> R
  C -- failed --> T[settle last integrated Task failed + Return Commit]
  T --> U[Run ends Unresolved]
  U --> N[next Run: carry, attempt that Task with the return notice]
```

### Time added and saved

The delays report of 02/12 to 09/12/2026 gives the basis. On the mini, 164 Runs held 340 Task attempts and 156 repair turns, so a Run runs the Hand-Back Check about 3 times.

- Hand-Back Check, added: about 3 executions per Run. This repository's command, `make fmt-check vet`, took 6 s and then 1 s on a scratch copy, so about 20 s per Run at most. No adopter's convention check was timed. At 30 s the check adds 1.5 minutes per Run, at 60 s 3 minutes, and at the bound of 120 s 6 minutes.
- Hand-Back Check, saved: 34 of 193 Runs failed the repository Verification at settlement and cost 18.4 hours, 32 minutes each, and 11 of 36 sampled logs were convention failures. That is about 10 Runs and 5.6 hours a week, or 1.7 minutes for each of the 193 Runs. A convention failure that the repair would have rescued also saves one repair turn and one repository Verification, 186 to 908 seconds at the adopters' medians.
- Reading: the check pays clearly under 30 seconds, roughly breaks even at 60 seconds and costs more than the measured saving at the bound. The guide text therefore tells a maintainer to declare a command of seconds, and Success Metric 3 reads the recorded seconds.
- Result Gap: adds one scan of the task file for each verdict. Of 10 readable QA Reports, 3 found a gap a Result had written; over the 21 Runs that failed the QA verdict (17.2 hours) that is about 6 Runs and 5 hours a week that now stop at the Task.
- Integrated Repository Verification: adds no repository Verification to any Run. A failure adds one history walk and one commit. Of the same 10 reports, 2 were this refusal, about 4 Runs and 3.4 hours a week, and their Delivery Retries now work on a Task. The Run that finds the failure still ends Unresolved.

## Implementation Design

### Interfaces

```go
// internal/spec/result_lines.go
type HandBack struct {
	Outcome string // passed, failed, overran, not declared
	Seconds int    // 0 for not declared
}

func HandBackCheck(content string) (HandBack, bool) // last well-formed line in ## Result
func ResultGaps(content string) []string            // each Result Gap line, marker removed, in order
```

```go
// internal/daemon/settlement_result_gap.go
const resultGapSettlementLabel = "settlement check: result gap"

func (engine *Engine) resultGapSettlementCheck(taskPath string) verificationCheck
```

```go
// internal/agent
type VerificationFailureFeedback struct {
	Command, DiagnosticPath, Failure string
	Detail string // short text shown in the repair prompt; the Result Gap check fills it
}

type TaskReturn struct{ Command, DiagnosticPath string } // nil when the Task was not returned
```

```go
// internal/daemon/task_return.go
func lastIntegratedTask(ctx context.Context, worktree, slug string, implementation []spec.Task) (taskID, commit string, found bool, err error)
func (engine *Engine) returnTask(ctx context.Context, plan TaskPlan, task spec.Task, command, diagnosticPath string) error
func pendingTaskReturn(ctx context.Context, worktree, slug, taskID string) (*agent.TaskReturn, error)
```

### Data Models

- `decisions.json` gains `handback.check`: `type` string, no `default`, no `suggestion`, one `renderBindings` entry for `guide.agent-instructions` with the token `handback.check`. The value is a command or the literal `none`. `docs/agents/setup-context.json` records it under the same key and adds no entry to its `verification` array.
- The `daemon.task` event with phase `settled` gains two optional payload fields, `handback_check` and `handback_seconds`. An absent or malformed line adds neither, so the payload of a Task without the line keeps its bytes.
- A Return Commit changes one path, the returned Task's file, and its message is:

```text
chore: return <task id> to its agent

Roundfix-Spec: <slug>
Roundfix-Returned-Task: <task id>
Roundfix-Returned-Command: <command>
Roundfix-Returned-Diagnostics: <path>
```

- `## Carry-forward provenance` keeps its heading and its two lines, `Source Run` and `Source commit`, and holds one settlement: a carry of a later settlement of the same Task replaces the two values.

### API Contracts

1. API Contract: the `handback.check` decision. It is answered with `--decision handback.check=<command>` or `--decision handback.check=none`, a decision file, or the prompt of `roundfix baseline`. A manifest without it makes `roundfix baseline plan` and `roundfix baseline update` end with exit 3, state `action_required`, category `decision`, and write nothing; the update prints `New decision: handback.check (<summary>)` with no suggested value. `--adopt-suggested` does not answer it. A value equal to the selected `verification.gate` or `verification.incremental`, compared after trimming and collapsing whitespace, is the blocking divergence `handback.check.equals-tier`, whose next action names the tier as `selected repository Verification` or `selected incremental Verification`. No other check reads the command. A Custom Baseline Profile that does not list the decision gets the existing profile decision gap.
2. API Contract: the hand-back line. Inside `## Result`, after an optional list marker, a line is `Hand-back check: passed in <N>s`, `Hand-back check: failed in <N>s`, `Hand-back check: overran in <N>s` or `Hand-back check: not declared`, matched case-sensitively with `<N>` a whole number. The last well-formed line wins. The line gates nothing.
3. API Contract: the Result Gap. Inside `## Result`, after an optional list marker, a line that begins `Criterion unmet:`, `Criterion deferred:` or `Criterion blocked:` followed by text is a Result Gap. The check fails a verdict that holds one, with the label `settlement check: result gap`, and its diagnostics file lists each gap. In the repair turn the feedback's `Detail` quotes each gap, cut to 300 runes, and says: meet the criterion and remove the line, or keep the line and state the question in a Decision Needed Line. When the second verdict still holds one, the Task settles `failed` with the reason `settlement check: result gap: <gap>; <gap>`, nothing is committed, and each remaining gap is appended to `decisions_needed` of the settlement event.
4. API Contract: the Integrated Repository Verification of a gated graph. It runs where the gate runs the repository Verification today, with the step name `Integrated Repository Verification`. A pass hands the gate its prompt fact as today. A failing command in a Run that did not enter on a red repository, with a last integrated Task found, settles that Task `failed` with the reason `Integrated Repository Verification failed on the integrated tree: <command>; diagnostics: <path>`, writes the Return Commit, prints the Task, the command and the diagnostics path in the progress, and ends the Task cycle with that Task failed and the QA Task untouched. A failing command in a Run that entered on a red repository or with no last integrated Task, and an Unobserved Verification, refuse the gate as today. In every one of these outcomes the Run Time Ledger records the run of the command as a `repository_verification` span at the place `qa_gate`, as before this Spec, and never at `integrated`.
5. API Contract: the carry of a Return Commit, and its repeat. `carryForwardTaskCommits` also collects commits whose `Roundfix-Spec` is the Spec and whose `Roundfix-Returned-Task` is set. The settlement a Task file holds is the `Source Run` and `Source commit` of its `## Carry-forward provenance`. The rule is in the inspection that the Reconcile Command, the Implement Command's Preflight and the queue carry share.
   - A Return Commit returns one settlement: the Run's own settlement commit of its Task or, when the Run has none, the `Source commit` the Task file records at the Return Commit's parent. It is cherry-picked in branch order when that settlement commit is in the set, or when the Task is `completed` on the checkout and its file there records that commit as `Source commit`, or records no provenance where the parent records none. Any other Return Commit is skipped and refuses nothing.
   - A Return Commit to cherry-pick that changes another path, or whose task file blob is not `failed`, refuses the set and names the commit.
   - A held returned Task is a Task the Run settled completed whose file on the checkout records `failed` and whose provenance names the Run and the Task's settlement commit under inspection. It is not staged, proved or refused, and its candidate carries the action `returned and already held; nothing to carry`. A second carry from the same Run therefore changes nothing and refuses nothing. The queue's skip of a Run, which runs before the Run Worktree is read, counts as completed a Task that is `failed` on the item with provenance that names the Run.
   - `spec.RecordCarryForward` replaces a provenance section that names another `Source commit` with the Run and the commit it is given, and still refuses a section that names the same commit. A returned Task that a later Run settled again is so staged, proved and carried as any settled Task, and its file holds one section.
   - The queue carry and a Run that settled no Task completed. `commandDeliveryWorkflow.CarryForward` passes over such a Run today before it reads a commit. While the Run Worktree is present, it now lists the Run's commits, and a Run whose branch holds a Return Commit goes through the shared inspection, which cherry-picks or skips that commit by the first rule above. A Run with no Return Commit, and a Run whose Run Worktree is gone, are passed over as today and refuse nothing. `delivery.CarryForwardResult` is unchanged: a Return Commit carries no Task, so such a Run adds no `CarriedRun`.
6. API Contract: the return notice. When the newest commit reachable from the worktree's head that names the Task, by `Roundfix-Task` or `Roundfix-Returned-Task`, is a Return Commit, the Task's first-turn prompt adds a block that names the command and the diagnostics path, says the Task's earlier work is in the tree, and tells the Agent to repair the integrated tree inside the Task's bounds.

Invariants every Agent text states, in the same words:

```text
1. After the whole test units, run the Hand-Back Check the guide declares; with none declared, or no such line, run nothing and record `not declared`.
2. One execution is bounded to 120 seconds: stop it at the bound, record `overran`, and do not start it again in this turn.
3. Repair a failure your change caused and run the check again; record any other failure as `failed` and hand back.
4. The repair turn runs the check again under the same bound.
5. Never run the declared Verification, the repository Verification, the incremental Verification or the full suite, and never call the Hand-Back Check a Verification.
6. Write one Result Gap for each acceptance criterion the evidence does not support; never tick that criterion or describe the gap only in prose.
```

### Surface Transcripts

1. Surface Transcript: this repository refuses a Hand-Back Check equal to its repository Verification. The command only plans, so it changes no file.

   ```transcript
   $ roundfix baseline update --decision handback.check='make verify'
   stdout:
   Baseline update: action required
   Category: decision
   ...
   Next action: <before>selected repository Verification<after>
   ...
   stderr:
   exit: 3
   ```

The missing-decision output and the `Decision needed:` line of `roundfix deliver status` need a repository with an older manifest and a Run store with a failed Task, which a transcript cannot set up. The tests of Build Order steps 1 and 3 assert their lines.

## Coverage Map

- Goal 1, Stories 1 and 2 → the `handback.check` decision, the Agent texts.
- Goal 2, Story 3 → `spec.ResultGaps`, `resultGapSettlementCheck`, `settleTask`.
- Goal 3, Story 4 → `runQARepositoryVerification`, `returnTask`, the carry of a Return Commit, the return notice.
- Goal 4, Story 5 → `spec.HandBackCheck`, the settlement event fields, `### Time added and saved`.
- Core Feature 1 → `decisions.json`, `core.json`, the profiles, the template, `ResolveManifestInput`.
- Core Feature 2 → the `handback.check.equals-tier` divergence.
- Core Features 3, 4, 5, 6, 8 and 9 → the five Agent texts and their six invariants.
- Core Feature 7 → API Contract 2, `settleTask`.
- Core Feature 10 → this repository's decision, `make fmt-check vet`, in `docs/agents/setup-context.json`.
- Core Features 11 and 12 → API Contract 3, invariant 6.
- Core Features 13, 14, 15 and 16 → `resultGapSettlementCheck`, the `Detail` of the feedback, `settleTask`, `deliveryDecisionLines` unchanged.
- Core Features 17, 18, 19 and 21 → API Contract 4.
- Core Feature 20 → API Contracts 5 and 6, ADR-0483. The repeat of API Contract 5 keeps it true at a second Delivery Retry and after a later Run settles the Task again, and its queue selection keeps it true for a Run that attempted only the QA gate.
- Core Feature 22 → `docs/user-guide/context-driven-development.md`, `docs/user-guide/commands/implement.md`, `docs/user-guide/commands/deliver.md`, the three Roundfix skill references, `docs/references/behavior-surfaces.json`.
- Core Feature 23 → invariant 1 and API Contract 2: no guide line gives `not declared`.
- Success Metric 1 → the Agent texts and the `handback.check` decision; read from the failed settlement logs.
- Success Metric 2 → `resultGapSettlementCheck` and API Contract 4; read from the QA Reports.
- Success Metric 3 → `spec.HandBackCheck` and the settlement event fields.
- Success Metric 4 → the three behaviours together; read from the existing Delivery Report. The PRD declares all four Success Metrics as Unreachable Acceptance.

Deviations from the PRD:

- Core Feature 17: the Integrated Repository Verification runs after the hermetic facts of the gate's mechanical stage and not before them, and does not run when one of them refuses the gate. This is the order the code has today, and it is the only order that adds no repository Verification to a Run, which Core Feature 18 and Goal 4 require. ADR-0482 states it.
- Core Feature 19: when no settlement commit of the Spec is reachable from the Run Branch, no Task is returned and the gate refuses as today, because there is no Task to name.

## Absence Evidence

1. The Hand-Back Check decision and its texts — command: `grep -rniE 'hand-?back check|handback' internal skills .agents docs/agents docs/user-guide CONTEXT.md cmd`; result: no match.
2. The Result Gap reader and check — command: `grep -rnE 'Criterion (unmet|deferred|blocked)' internal skills .agents docs/agents docs/user-guide CONTEXT.md cmd`; result: no match. The only reader of `## Result` is `DecisionsNeeded` in `internal/spec/decisions_needed.go`.
3. The Return Commit — command: `grep -rn 'Roundfix-Return' internal skills .agents docs/agents docs/user-guide CONTEXT.md cmd`; result: no match. `internal/cli/carryforward.go` reads only `Roundfix-Spec` and `Roundfix-Task`.
4. The tier-equality divergence — command: `grep -rn 'equals-tier' internal`; result: no match. The loop at `internal/baseline/profile_alignment.go` checks only that a tier's command is declared locally.
5. A new decision with no suggested value — command: `grep -rn 'has no suggested value' internal`; result: one match, `internal/baseline/update.go:296`, which is the failure. A scratch copy with the decision added ended `roundfix baseline update` with exit 2 and that message, with and without `--decision`.
6. `lastIntegratedTask`, `returnTask` and `pendingTaskReturn` — command: `grep -rnE 'lastIntegratedTask|pendingTaskReturn|func \(engine \*Engine\) returnTask' internal cmd`; result: no match.
7. The repeat of a carry over a returned Task — command: `grep -rn 'returned and already' internal cmd`; result: no match. `inspectCarryForwardsForRun` in `internal/cli/carryforward.go` sets aside only a Task that is `completed` on the checkout, the queue's skip in `internal/cli/deliver_workflow.go` counts only `spec.StatusCompleted`, and `spec.RecordCarryForward` in `internal/spec/spec.go` refuses every file that holds the heading `## Carry-forward provenance`.
8. The queue carry of a Run that settled no Task completed — command: `grep -n 'len(settledCompleted) == 0' internal/cli/deliver_workflow.go`; result: one match, line 364, in `commandDeliveryWorkflow.CarryForward`, which passes over the Run there, before the Run Worktree or any commit is read.

## ADR Alternatives

- ADR-0480: the design takes its decision. It rejected a Project Config key, a Daemon that runs the convention checks, the repository Verification in the turn and a check with no bound, and the design uses none of them.
- ADR-0481: the design takes its decision. It rejected a word list, the unticked checkbox, a stop with no repair and a warning only, and the reader matches the fixed form alone.
- ADR-0482: the design takes its decision, with the order of its Decision section. It rejected a repair in a new Agent Session, a Verification for each integration and a QA refusal that only names its cause; none is built.
- ADR-0483: the design takes its decision, with the repeat rule. It rejected a status rewritten only in the Run Worktree, a carry that drops the Task, the `Roundfix-Task` trailer on the Return Commit, a carry that writes status, a return that removes the provenance and a Return Commit carried onto any completed Task; none is built.
- ADR-0257: amended by ADR-0480 on the maintainer's answer of 2026-12-09 that the PRD records. Its rejected alternative of changing only the `implement-task` skill stays rejected: the prompts and both clauses change in the same step, and the clauses keep their ids.
- ADR-0470: kept. The Hand-Back Check comes after the whole test units and replaces none; the rejected alternative of the Agent running the declared Verification stays rejected.
- ADR-0038: kept. It rejected repeating until success and a configurable count; the Result Gap uses the one repair, and a returned Task gets no repair in the Run that returns it.
- ADR-0182: kept. The Result Gap is one more Settlement Check on the route it defines.
- ADR-0361: kept. It rejected a second repair turn for one check; the Result Gap returns in the same single repair, and the secret scan stays a check of every attempt.
- ADR-0473: not applicable — it decides the Idle Turn and the reading of the QA report's decision lines, which this design does not change; it is accounted for only because it cites ADR-0458.
- ADR-0458: kept. It rejected failing the Task or parking the Run on a Decision Needed Line; a line with no Result Gap still does neither.
- ADR-0317: kept. A Result Status Note is not a Result Gap, and its dismissal rule does not change.
- ADR-0057: kept. The Daemon writes the returned Task's status and commits it; the carry writes none.
- ADR-0342: amended by ADR-0482 for a gated graph. Its rejected alternative of telling the Agent to run the repository Verification stays rejected, and the check of a graph without a QA gate is unchanged.
- ADR-0096: amended by ADR-0482. The mechanical stage stays inside the `qa` Task and hermetic, and a blocking hermetic fact still withholds the Agent.
- ADR-0111: kept. It rejected folding unknown into failure; an Unobserved Verification of the integrated tree returns no Task.
- ADR-0346: kept. It rejected making the Loaded Skill List a gate; the hand-back line is likewise the Agent's claim and gates nothing.
- ADR-0008: kept. The two payload fields are optional and readers skip them.
- ADR-0214: kept. The Cause Classes and their signatures do not change; it rejected a model judgement, and no model reads a Result.
- ADR-0256: kept. Each step updates the skill reference of the surface it changes and re-records the Behavior Surface Record.
- ADR-0170: kept. A Task completed on the checkout is still not staged or proved; only the Return Commit of the settlement it holds is carried for it. A held returned Task is a second case of nothing to carry, which ADR-0483 decides by the same reasoning and outside the set. Carrying part of a refused set stays rejected.
- ADR-0160: kept. Only the frozen authorization opens a red repository, and a Run that entered on one returns no Task.
- ADR-0372: kept. The missing decision of a profile and of a manifest is reported through the route it defines.
- ADR-0284: not applicable — the Binding Text proof of a settlement commit is unchanged, and a Return Commit binds no planning text.
- ADR-0292: not applicable — the secret scan is unchanged; a Task that fails on a Result Gap creates no Task commit, as every failed Task, and a Return Commit holds one status line and no work.
- ADR-0453: not applicable — what a Task settlement runs in this repository is unchanged; its format and vet steps are the two this repository's Hand-Back Check runs.
- ADR-0136: not applicable — the Repeated Failure signature is unchanged.
- ADR-0148: not applicable — the Verification prober is unchanged.
- ADR-0406: not applicable — the authoring probe is unchanged.
- ADR-0030: not applicable — Agent run logs are unchanged.
- ADR-0033: not applicable — journal retention is unchanged; a diagnostics path lasts as long as its Run's artifacts.
- ADR-0056: not applicable — the Verification capacities are unchanged, and the gated check keeps today's treatment of exit code 75.
- ADR-0098: not applicable — event batching is unchanged.
- ADR-0117: not applicable — no check moves between stages of authoring.
- ADR-0135: not applicable — the absent-diagnostic state is unchanged.
- ADR-0159: not applicable — the order of declared commands is unchanged.
- ADR-0166: not applicable — Recorded paths are unchanged, and a Return Commit records none.
- ADR-0258: not applicable — the QA rerun classes are unchanged.
- ADR-0349: not applicable — no release is planned with this Spec.
- ADR-0399: not applicable — the inventory of nested carriers is unchanged.
- ADR-0455: not applicable — the strict check before a delivery is unchanged.
- ADR-0468: not applicable — the Machine Fact Rows are written by the hermetic stage, which keeps its place.
- ADR-0469: not applicable — the QA Environment Profile check stays after the mechanical stage and before the QA Agent Session.

## Integration Points

- Git: the Return Commit and the history walk use the `git` calls the Daemon and the carry already make; trailers are read by `gitTrailerValue`, and no trailer name is a prefix of another.
- The Baseline Command: the Managed Refresh writes this repository's three files under `docs/agents/`.
- No external system is touched.

## Testing Approach

All seams exist.

- Baseline: `internal/baseline/incremental_verification_test.go` and `internal/cli/baseline_incremental_verification_test.go` are the pattern for a decision added later; new tests cover exit 3 with no suggestion, `--adopt-suggested` leaving it unanswered, the two equality refusals, `none`, and the rendered line. `internal/baseline/verification_tier_clauses_test.go` holds the clause literals, and `profile_decision_gap_test.go` the gap of a Custom Baseline Profile.
- Readers: table tests beside `internal/spec/decisions_needed_test.go`, including a gap outside `## Result`, a sentence such as "no criterion is unmet", two hand-back lines and a malformed one.
- Settlement: `internal/daemon/settlement_checks_test.go` has the two shapes needed, a failed check that the repair settles and one that survives the second verdict. `internal/daemon/decisions_needed_test.go` pins the payload bytes.
- Prompts: `internal/agent/spec_prompt_test.go` and `internal/agent/agent_test.go` pin the bullets verbatim.
- Return: `internal/daemon/task_engine_test.go` with a real Git repository for the gate's outcomes; `internal/cli` carry tests for a Return Commit after its settlement commit, alone on a completed Task, and malformed; a two-Run test proves the returned Task is attempted with the notice before any QA step. The repeat has four tests on the `carryForwardFixture` and its real Git repository, and each fails on the code before the work: a second carry from the same Run, which today refuses the set with `declared input(s) moved`; a returned Task that a later Run settled again, which today stops on `already records provenance`; the earlier Run's Return Commit met after that carry, which leaves the Task completed; and the queue carry called twice, the second time with the Run Worktree removed. `internal/spec/spec_test.go` covers the provenance that is replaced and the same commit refused twice. One more queue test carries the Return Commit of a Run that settled no Task completed; before the work the queue passes over that Run and the Task stays `completed` on the item. One test gives the Task cycle a recording `Dependencies.TimeLedger` and asserts that the gated command, passing and failing, leaves one `repository_verification` span at `qa_gate` and none at `integrated`.
- Status line: `internal/cli/deliver_decision_lines_test.go`.

## Build Order

1. The `handback.check` decision: catalog, profiles, template, `ResolveManifestInput`, the equality divergence, fixtures, the module record command and `make baseline-digests`, this repository's declaration by the Managed Refresh, `docs/user-guide/context-driven-development.md`, the `baseline.md` reference of the Roundfix skill, the `CONTEXT.md` entry for Hand-Back Check.
2. The Hand-Back Check in the turn (depends on: 1): both clauses reworded with the record command, the digests and the Managed Refresh run again; section 7 of `implement-task`; the Task prompt and the repair prompt; `spec.HandBackCheck` and the settlement event fields; `docs/user-guide/commands/implement.md` and the `implement.md` reference.
3. The Result Gap (depends on: 2): `spec.ResultGaps`, the Settlement Check, the feedback `Detail`, the failed reason and `decisions_needed`; invariant 6 in `implement-task` and both prompts; `docs/user-guide/commands/deliver.md` and the `deliver.md` reference; the `CONTEXT.md` entry for Result Gap.
4. The return of a failing integrated tree (depends on: 3): the outcome of `runQARepositoryVerification`, with the ledger place of the gated command kept at `qa_gate`, `lastIntegratedTask`, `returnTask`, the carry of a Return Commit and its repeat over a returned Task, the queue's selection of a Run that settled no Task completed, the return notice; the implement guide and reference; the `CONTEXT.md` entries for Integrated Repository Verification, Return Commit and Task Carry-Forward.
5. The QA gate (depends on: 1, 2, 3, 4).

Steps 2, 3 and 4 follow one another because they change the same files: `implement-task`, `spec_prompt.go`, `task_engine.go` and the Roundfix skill, whose version rises in each.

## Risks & Considerations

- The worktree this plan was written in predates Spec 0437. Its section 7 of `implement-task` lacks the whole test units, so the plan branch is rebased on `main` before the Tasks are written, and step 2 edits the delivered text.
- The derived files were measured on a scratch copy with an approximate edit. The Tasks measure them again, as `docs/agents/specific-repository.md` requires. The Managed Refresh on that copy also listed `.secondbrain-export`, which is pending for the Spec's new ADRs and is not a Governed Path.
- `internal/cli/baseline_documentation_contract_test.go` and the `setup-context-driven` skill are Governed Paths that name the two tier decisions' surroundings and are not bounded, because no measured edit needed them. If a Task finds one pins the changed text, the grant widens before that Task.
- The last integrated Task may not be the one that broke the tree. Its Agent receives the diagnostics and the integrated work, and may not run the repository Verification; when the diagnostics file is gone, it has only the command's name. Success Metric 2 shows how often the case occurs.
- The gated check keeps today's treatment of exit code 75 as a failure, so a Temporary Verification Failure there returns a Task.
- An Agent can avoid the Result Gap check by writing the gap as prose. The PRD accepts this and measures it.
- An adopter with a Custom Baseline Profile must add `handback.check` to its profile before its update; the existing gap message names the repair.
- Spec 0441 is delivered after this one and adds carries at a stop, at a hold and before a Run. They go through the carry rule of ADR-0483, repeat included, so its API Contract 1 and its Decision 15 keep only the tests of the repeat on the queue carry.
- The queue carry lists the commits of every Run that settled no Task completed while its Run Worktree is present, at each carry: one `rev-list` and one `show` for each commit of that Run. When the Run Worktree of such a Run is gone, the queue passes over the Run as before, so a Return Commit it wrote is not carried by the queue and the next Run attempts the QA gate again.

## Glossary

- adds: **Return Commit**
- changes: **Task Carry-Forward**

## Decisions

- The Result Gap check is a `verificationCheck` appended for every non-QA Task, and the remaining gaps travel in `decisions_needed`, so `roundfix deliver status` needs no change. See ADR-0481.
- The prompt names the check and the guide, and the Daemon reads no Baseline decision. See ADR-0480.
- The `qa-gate` skill does not change: the Daemon still gives the gate a passing repository Verification fact, and its standalone text stays true. Its pair does not join the authorization record. This settles the PRD's Open Question 4.
- Marking a completed, integrated Task `failed` does not agree with the proofs of Task Carry-Forward as they are: the carry would hand the Task on as completed. ADR-0483 closes the gap with the Return Commit. This settles the PRD's Open Question 3. See ADR-0483.
- A Run that entered on a red repository is known by a flag the Task cycle sets where it admits a precondition repair, not by reading the journal.
- The Run Time Ledger of Spec 0439 keeps the Integrated Repository Verification of a gated graph at the place `qa_gate`, and `integrated` stays the check of a graph without a QA gate. Moving it to `integrated` was rejected: it would leave `qa_gate` with no writer, merge the two graphs in one figure of the Delivery Report and change a record that Spec 0439 owns. Stated at the plan review by the Praetor of 2026-12-09, which the PRD's `## Decisions` records.
- A carry repeats over a returned Task: one the checkout already holds from the same Run is nothing to carry, and one a later Run settled again carries again with its provenance replaced. Both refusals were read in the code on 2026-12-09, at the plan review by the Praetor that the PRD's `## Decisions` records. See ADR-0483.
- Delegated Decision of 2026-12-09: How is the returned Task recorded so that Task Carry-Forward attempts it again?
- Delegated Decision of 2026-12-09: Which settlement does a Return Commit apply to when a carry repeats?
- Delegated Decision of 2026-12-09: Does the queue carry reach the Return Commit of a Run that settled no Task completed?
- Delegated Decision of 2026-12-09: Where does the Integrated Repository Verification of a gated graph run relative to the hermetic facts of the mechanical stage?
- Delegated Decision of 2026-12-09: What shape does the Hand-Back Check decision take in the Baseline catalog?
- Delegated Decision of 2026-12-09: Which command does this repository declare as its Hand-Back Check?
