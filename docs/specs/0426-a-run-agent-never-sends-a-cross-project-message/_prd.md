---
spec: 0426-a-run-agent-never-sends-a-cross-project-message
status: active
created: 2026-12-05
surfaces: [cli, docs]
type: fix
---

# A Run Agent never sends a cross-project message

The Agent of a Run has sent a cross-project message through ai-memory from inside its Task at least five times in ten days. Most of these were decision requests to the coordinating session, from Roundfix, Quaestor and quaestor-legacy Runs, on Claude and on Codex. The answer always reached the Supervisor's inbox and never the Run, which kept going without it. The coordinator relayed it, and the Supervisor reconciled it at a Run boundary. Nothing an Agent of a Run reads forbids the message, and the Baseline's message clause obliges one for every defect the session observes, with no exception for a Daemon-assigned turn.

After this Spec, every prompt the Daemon gives an Agent says that, inside a Run, the Agent sends no cross-project message. A decision the Task needs goes in the Task's `## Result`, on a line `Decision needed: <question>`. At settlement the Daemon reads those lines, journals them, and `roundfix deliver status` prints them, so the Supervisor sees the question without opening the Task file. The `implement-task` and `qa-gate` skills and the Baseline's message clause state the same exception.

## Sources

The Spec adopts [the decision requests a Run Agent sent from inside a Run](references/2026-11-27-a-run-agent-sends-decision-requests-to-the-coordinator-from-inside-a-run.md). `references/sources.md` holds the maintainer's decision (section 1), the observed cases (section 2) and the code read (section 3). No other open Backlog Entry or Finding changes what a Run Agent is told about messages.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0458 (written by this Spec) records the rule; ADR-0396 (one completion notice, never from a Daemon-assigned turn) applies unchanged; ADR-0330, ADR-0383 and ADR-0390 are listed only to record that they do not apply. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected paths authorized by the maintainer's decision of 2026-12-05 and the coordinator's reading of its regenerated files (`references/sources.md` sections 1 and 4). Spec-contained authorization record: `docs/specs/0426-a-run-agent-never-sends-a-cross-project-message/_authorization.md`; bounded files: `.agents/skills/implement-task/SKILL.md`, `.agents/skills/qa-gate/SKILL.md`, `docs/agents/agent-instructions.md`, `docs/agents/setup-context.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/agent-instructions.md`, `internal/baseline/assets/modules/core.json`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `skills/implement-task/SKILL.md`, `skills/qa-gate/SKILL.md`. Source: `docs/agents/agent-instructions.md`.

## Goals

- No prompt the Daemon gives an Agent leaves the Agent free to send a cross-project message.
- A decision a Run's Task needs reaches its Supervisor through `roundfix deliver status`.
- The skills and the Baseline say the same as the prompts, for every harness.

## Core Features

1. The Task prompt, the QA prompt, the batch prompt and the review prompt carry one rule: inside a Run, send no cross-project message, whether a decision request, a finding or a Spec event, and record a decision the Task needs in `## Result` on a line `Decision needed: <question>`; the QA gate records it in its report.
2. At settlement the Daemon reads each `Decision needed:` line of the Task's `## Result`, adds the questions to the settlement event and prints them in its progress.
3. `roundfix deliver status` prints `Decision needed: <slug> <task>: <question>` for each such question journaled by the latest implement Run of a running or parked item.
4. The `implement-task` and `qa-gate` skills carry the rule in their Daemon-assigned instructions.
5. The Baseline's `clause.core.message-the-owning-project` exempts a Daemon-assigned turn: its observation goes in the Task's `## Result`, and the session that follows the Run sends the message.

## Non-Goals / Out of Scope

- Blocking `memory_message_send` mechanically. The ai-memory server and the operator's hooks are outside Roundfix; the Praetor carries that proposal to the Pantheon.
- Editing the user-level `~/.claude/CLAUDE.md`; the Praetor carries that line through its curation.
- Parking a Run or failing a Task because it needs a decision; the Task settles as today.
- A release.

## Skills

- unchanged: command review — the review prompt gains the rule sentence, and the review reference documents the command and its outputs, not the prompt text.
- unchanged: guide docs/user-guide/commands/review.md — the guide gains one sentence about the review prompt, which the review reference does not describe.
- unchanged: command deliver status — the guide `docs/user-guide/commands/deliver.md` documents the new line; the roundfix skill's deliver reference waits for the maintainer's decision on its protected path, recorded in a Backlog Entry.
- unchanged: command deliver plan — no behavior changes; the shared guide gains the status line only.
- unchanged: command deliver start — no behavior changes; the shared guide gains the status line only.
- unchanged: command deliver retry — no behavior changes; the shared guide gains the status line only.
- unchanged: command deliver resume — no behavior changes; the shared guide gains the status line only.
- unchanged: command deliver stop — no behavior changes; the shared guide gains the status line only.
- unchanged: guide docs/user-guide/commands/deliver.md — the guide gains the status line; the roundfix skill's deliver reference waits for the maintainer's decision on its protected path.
- unchanged: command review dispose — it shares the review source file, and no dispose behavior changes.

## Success Metrics

1. Success Metric: the Task, QA, batch and review prompts each contain the rule sentence once; on the unchanged tree none does.
2. Success Metric: a Task whose `## Result` holds two `Decision needed:` lines settles with both questions in its settlement event, and one without them settles with an event byte-identical to today's.
3. Success Metric: `roundfix deliver status` prints one `Decision needed:` line per journaled question of a running or parked item, and nothing new for an item without one.
4. Success Metric: the regenerated `docs/agents/agent-instructions.md` holds the exemption once; the two skills hold the rule once each, and their `.agents/skills` copies match.
5. Success Metric, outside evidence: each case of `references/sources.md` section 2 is a message the new prompt forbids, and the question it carried would have reached `deliver status` as a `Decision needed:` line.

## Acceptance evidence

The outside-evidence row of Success Metric 5 rests on the cases committed in `references/sources.md` section 2 by the planning change, observed by the Supervisors and the Praetor on the operator's machine.

## Unreachable Acceptance

None.

## Decisions

- 2026-12-05: May Spec 0426 change the Daemon prompts, the queue status, the implement-task and qa-gate skills and the Baseline core, and add an ADR, up to the merge and without a release? — "Sim, completa (Recomendado)" (ai-memory message `01a2479c-03b3-70f1-956a-2b67b53eef80`, from the Praetor, 15:57 BRT; verbatim in `references/sources.md` section 1).

Autonomous route: no person present; decisions taken from the maintainer's decision above, the adopted entry and the code read at `5b54b2d8`.

- delegated: 2026-12-05, techspec
  - question: Does a `Decision needed:` line stop the Task or the Run?
  - options: no, the Task settles as today and the question is journaled and shown; the Task settles failed; the Run parks
  - adopted: no, the Task settles as today and the question is journaled and shown — the observed questions were mostly answerable after the fact, the Daemon cannot tell a blocking question from an informative one, and a park would cost a retry for every note
  - under: Project Config
  - answer: none yet

## Open Questions

None.
