---
type: fix
status: open
created: 2026-12-07
spec: null
reason: null
---

# spec check refuses an interface path an ancestor Task creates

## Symptom

With Roundfix 0.155.3, `roundfix spec check --strict` reports `SC-REF-UNRESOLVED` when a Task declares `- interface: <path>` for a file that exists neither in the tree nor at `HEAD`, even when a Task the first one needs, directly or through the `needs` closure, declares that path under `- creates:`.

In the Fiscus Spec 0116 (PR #514, `7bc9d4fa`), task_02 creates `answer-card-publication-entrypoint.ts`, `publish-repository-answer-cards.use-case.ts` and the tests of both; task_11 needs task_02 and changes those four files. Declaring them as `interface:` in task_11 gave four `SC-REF-UNRESOLVED` findings; the plan passed only after task_11 repeated `creates:` for files it does not create, which misleads the reader and the scope audits.

## Expected

An `interface:` path resolves when a Task in the declaring Task's `needs` closure declares it under `creates:`. `SC-REF-UNRESOLVED` stays for a path no ancestor creates, and for a path only a Task outside that closure creates, since that Task may run after the one that changes the file.

## Source

The Fiscus's request of 2026-12-07, with the Praetor's agreement (ai-memory `01a25182-8cf2-70d3-a9f0-24ea694eed9a`). Nothing is pending in the Fiscus: its Spec 0116 keeps `creates:` with a note in task_11's requirement 4. Nature: measured.
