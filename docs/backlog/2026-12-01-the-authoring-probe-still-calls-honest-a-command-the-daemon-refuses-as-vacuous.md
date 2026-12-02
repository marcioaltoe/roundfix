---
type: fix
status: open
created: 2026-12-01
spec: null
reason: null
---

# The authoring probe still calls honest a command the Daemon refuses as vacuous

## Symptom

On 2026-12-01, `roundfix spec check 0422-spec-check-refuses-task-authoring-defects-before-the-queue --strict --run-verification` reported the third Verification command of `task_01` as `honest (exited non-zero before work)`. Twenty minutes later, the Daemon refused the same command at the same commit as `Pre-work Verification vacuous`. The command joined its checks to `go test -count=1 -timeout 20m ./skills && go test -count=1 -timeout 20m -tags docscontract ./internal/docscontract` with a `;`, so only those two suites set its exit code. They pass on the unchanged tree in the Run Worktree, so the command was vacuous there. In the probe's disposable checkout, one of them failed. The Supervisor fixed the command (Correction C1, class `plan`).

This is the divergence of the 2026-11-20 entry, which Spec 0422 adopted and closed by a static rule for its command class. The probe and the Daemon still disagree on a test suite's exit code at the same commit.

## Expected

For the same command at the same commit, the probe reports what the Daemon will decide, or it names why it cannot run the command. A test suite that passes in a Run Worktree also passes in the probe's checkout. A first step is to record the failing output of each `honest` verdict.

## Source

Observed by the Supervisor of Spec 0422 on 2026-12-01, with the delivery park reason, Run `run_20261201T233130Z_0e94fe7fe764f18d`. Nature: measured.
