---
type: feat
status: promoted
created: 2026-12-10
spec: 0447-the-repository-verification-runs-after-a-declared-verification-failure
reason: null
---

# A Task repair turn does not run the repository Verification before handback

## Symptom

On 2026-12-10 the Delivery Queue parked Spec 0438 twice on task_02 in one
night. In Run `run_20261210T031946Z_c7f02db2ddd692c7` on the droplet:

- attempt 1 failed the Task's declared Verification (`missing pass:
  TestACPXPromptEndsAnIdleTurn`); the Verification Feedback turn repaired it;
- attempt 2 passed the declared Verification and failed `make verify-changed`
  on two defects of form:
  - `CONTEXT.md:1921: Idle Turn: want exactly one final _Avoid_: plain list`
    (`TestGlossaryAvoidLinesArePlainLists`);
  - four new tests without a first-statement `t.Parallel()`
    (`TestEveryTestInAParallelTestPackageRunsInParallel`).

The attempt ceiling was spent, so the Task failed and the item parked as
`run-unresolved`. The retry discards the whole task_02 turn and starts it again
in a new Run, although both defects are a few lines that the Agent could fix
in one more turn.

The Agent's Result states why it handed back with them: "Declared Verification
commands and repository Verification were not run; the Daemon owns them."

Relayed by the Praetor (cross-session message, 2026-12-10 ~01:00 BRT): add it
to the backlog, open no Spec now.

## Wanted

- Before handback, a Task turn and a Verification Feedback turn run the
  repository Verification scoped to the Task's changed paths (the
  `make verify-changed` the Daemon runs at settlement, or its fast contract
  part), fix what it reports and run it again after the last edit.
- Or the Daemon gives one more Verification Feedback turn when the declared
  Verification passed and only the repository Verification failed, so a
  failure of form does not cost a new Run.
- The choice keeps the attempt ceiling meaningful: a repository Verification
  repair does not reopen the declared Verification loop.

## What exists today

- The Daemon runs the declared Verification, then the repository Verification
  at settlement, and feeds the failure back as a Verification Feedback turn
  until the attempt ceiling (two attempts in this Run).
- The `implement-task` skill tells the Agent to rerun the whole test unit after
  its last edit (Spec 0437), not the repository Verification.
- `make verify-changed` holds contract tests (glossary format, the Sequential
  Test ceiling, Parallel declarations) that a package-level `go test` of the
  Task's packages does not run.

## Addendum 2026-12-10: a plan amendment must not ask the Agent to run a Verification command

The 0438 workaround, which put the form rules in task_02 and the contract
tests in its declared Verification, reached a sixth park (Run
`run_20261210T060121Z_cae2113f5e509a48`, 03:11 BRT). The amendment (#1052)
also told the Agent in Requirement 10 to run `make verify-changed-contracts`
before handback, while the implement-task skill forbids running a command from
`## Verification`. The Agent stopped on the contradiction without implementing:
"Should the child Agent run `make verify-changed-contracts` as an exception to
the prohibition on running declared Verification commands, or leave that check
to the Daemon?"

Until this entry ships, the Supervisor checks every requirement of a plan
amendment against the implement-task rules, besides running each new
Verification line on both sides of the work: a form rule belongs in a
requirement, and the command that checks it only in `## Verification`. The
Spec that answers this entry decides who runs the repository Verification, so
the two places cannot contradict each other.
