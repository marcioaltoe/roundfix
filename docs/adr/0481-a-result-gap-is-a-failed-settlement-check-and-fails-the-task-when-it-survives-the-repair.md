---
status: accepted
knowledge: true
created_at: 2026-12-09T18:30:00Z
updated_at: 2026-12-09T18:30:00Z
deprecated_at: null
superseded_by: null
---

# A Result Gap is a failed Settlement Check, and it fails the Task when it survives the repair

A Task settles `completed` when its Verification passes, whatever its
`## Result` says. Of the 10 QA Reports that could still be read for the Runs
that failed the QA verdict from 02/12 to 09/12/2026, 3 found a gap that a Task's
own Result had already written, in a Task that had settled completed. The gap
then cost a whole QA gate and a Delivery Retry. On 2026-12-09 the maintainer
decided what such a Result does (ai-memory `01a25bce-0f80`): it returns to the
Agent as Verification Feedback through the existing single repair, and if the
gap persists the Task settles failed with `Decision needed`.

## Decision

A Result Gap is a line of a Task's `## Result` that begins, after an optional
list marker, with `Criterion unmet:`, `Criterion deferred:` or
`Criterion blocked:`, followed by the acceptance criterion and the reason. The
`implement-task` skill and the Task prompt require the Agent to write one for
each acceptance criterion its evidence does not support.

Reading the Result for Result Gaps is a Settlement Check of every attempt of
every non-QA Task, in a Task Graph with or without a QA gate. The check reads
that form only: no other wording of the Result, no checkbox and no Result
Status Note is a Result Gap. A Result Gap in the first verdict returns as
Verification Feedback in the one repair turn of ADR-0038, together with every
other failure of that verdict. A Result Gap in the second verdict settles the
Task `failed`, and the Daemon journals one decision for each remaining Result
Gap, which `roundfix deliver status` prints with the Decision Needed Lines.

ADR-0038 and ADR-0458 stay as they are: there is one repair, and a Decision
Needed Line alone neither fails a Task nor parks a Run.

## Consequences

A gap the Agent admits stops at the Task that has it, with the question in
front of the person who can answer it, and no longer reaches the QA gate as a
completed Task. A Task whose Verification passes can now fail, and an honest
caveat can cost the repair turn. A gap the Agent writes only as prose is not
read: the check is deterministic and trusts the form, as the Decision Needed
Line does.

## Alternatives

- A word list over the prose of the Result: rejected, because a sentence such
  as "no criterion is unmet" would fail a Task, and a check that guesses is
  accepted on text.
- Reading an unticked acceptance checkbox as a gap: rejected, because the
  maintainer's decision names the Result, and an Agent that forgets to tick
  would spend its repair.
- Stop with `Decision needed` at once, with no repair: rejected by the
  maintainer's answer.
- Only warn in `roundfix deliver status`: rejected, because the Task would
  still settle completed and QA would still find the gap first.
