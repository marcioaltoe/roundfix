---
type: fix
status: promoted
created: 2026-11-20
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
reason: null
---

# `roundfix spec check --run-verification` called honest a Verification command the Daemon then refused as vacuous

## Symptom

On 2026-11-19, the operator's agent added corrective `task_04` to Spec 0414 on its Item Branch (commit `a05ceae9`). Its `## Verification` held two commands; the second was:

```text
test -z "$(gofmt -l internal/cli/follow_up_queue_test.go)" && go vet ./internal/cli
```

That command exits 0 on the unchanged tree. `bin/roundfix spec check 0414-the-status-counts-a-delivering-specs-tasks-and-a-roundfix-update-needs-no-release --strict --run-verification`, built at the Item Branch head, reported `No findings. Authored Verification commands executed: 2`. The Delivery Queue then settled `task_04` failed with:

```text
Pre-work Verification vacuous: commands "test -z \"$(gofmt -l internal/cli/follow_up_queue_test.go)\" && go vet ./internal/cli" exited zero against the unchanged tree
```

and parked the item `run-unresolved`. Dropping the command (commit `54e8302d`, operator Correction C3) let the delivery finish (PR #930).

## Where

Both sides judge each command separately: the probe in `internal/cli/spec_check.go` (`specCheckVerificationVerdictVacuous`, about line 140) and the Daemon in `internal/daemon/task_engine.go:1704`. So the verdict differs by environment, not by rule. This is the class Spec 0396 addressed (the probe prepares its disposable checkout as the Daemon prepares a Task Worktree). Not measured: why `go vet ./internal/cli` or the `gofmt` subshell failed in the probe's checkout and passed in the Run Worktree. Candidates are the Go build cache or module cache seen by the probe, or the host's `core.fsmonitor=true` interacting with the disposable worktree.

## Expected

A command that exits zero against the unchanged tree in the Daemon's pre-work Verification is reported `vacuous` by `spec check --run-verification` in the same repository at the same head, or the probe names why it could not run the command (never `honest`).

## Source

Recorded by the operator, Cycle BG, from the 0414 delivery log and the probe output, on 2026-11-20.

## Addendum, 2026-11-24

The Quaestor project (message `01a1fa32-305f-7be2-9c17-bc200f117002`, 2026-11-20, inferred) also suggests that `spec check` report "Pre-work Verification vacuous" when it already runs with `--run-verification`, the same gap seen from a second repository. Its main finding, a code span in an expectation sub-bullet read as a command, is its own Backlog Entry of 2026-11-24, on the verification extractor that reads code spans in an expected sub-bullet as a command.

## Addendum, 2026-12-01

Legatus Spec 0001 shows the same gap from a third repository: a vacuous pre-work Verification passed `spec check`, as recorded with two other authoring defects in its own entry (`docs/specs/0422-spec-check-refuses-task-authoring-defects-before-the-queue/references/2026-12-01-spec-check-passed-a-task-graph-with-an-empty-verification-and-contradictory-requirements.md@749e2b390ae01b1ee7a198e26d4674bd98c5e9f2`) (Praetor, message `01a2329e-a586`, 2026-12-01).
