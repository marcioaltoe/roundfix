---
status: accepted
knowledge: true
created_at: 2026-12-10T21:45:00Z
updated_at: 2026-12-10T21:45:00Z
deprecated_at: null
superseded_by: null
---

# A retry proves handed-back work again without an Agent turn when only the environment failed its Verification

A Task whose Verification fails settles `failed` without a commit, and its
work stays uncommitted in the Run Worktree. A Delivery Retry carries forward
only Tasks with a settlement commit, so the failed Task gets a new Agent turn
in a new Run even when the work was complete and the machine failed the
Verification.

A Delivery Retry runs a Verification Rerun instead of that Agent turn when
all of the following hold for the item's last Run:

1. The Task's settlement records that the Agent handed back its work and that
   the only failure was the Verification.
2. Every failed command of the Task's last attempt has an environment cause
   that Roundfix can show: the Temporary Verification Failure of ADR-0056, or
   the `environment` class that the failure signatures of ADR-0214 give the
   diagnostics the Run kept.
3. The Run Worktree that holds the work still exists.

The queue's owner runs the Task's declared Verification and the repository
Verification again in that Run Worktree, under the Machine Verification
Capacity, with no Agent turn. A pass settles the Task with its commit, and the
retry carries it forward as it carries any completed Task. A failure that is
again an environment cause parks the item under the `environment` Park Class
and spends no Agent turn. Any other failure takes the retry that existed
before this decision, with its Agent turn. The QA gate follows the same rule
when its Agent turn handed back its report.

The cause is read at the retry from the Run's own record. A Run that recorded
no such settlement, or whose diagnostics are gone, is not eligible and takes
the retry that existed before. The number of repair turns inside a Run does
not change.

## Alternatives rejected

- A second repair turn or a Verification retry inside the Run for every
  environment cause. It changes the bounded repair of ADR-0038 and the
  terminal rule of ADR-0056.
- Letting a model read the log and decide that the machine caused the
  failure. ADR-0214 classifies by signatures and never by a model judgment.
- Running the Verification Rerun inside `roundfix deliver retry`. The command
  would block for the length of a Verification and of the wait for the
  Machine Verification Capacity.
- Moving the uncommitted work into the new Run and verifying it there. It
  adds a transfer of uncommitted work that carry-forward does not have.

## Consequences

- A Verification Rerun writes to a Run that already ended: its Verification
  events, the Task's settlement and the settlement commit.
- A Verification Rerun reaches only failures that carry an environment
  signature or the Temporary Verification Failure signal. A failure without a
  signature keeps its Agent turn until a signature names it.
