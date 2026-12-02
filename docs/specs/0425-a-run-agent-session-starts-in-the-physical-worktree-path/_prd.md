---
spec: 0425-a-run-agent-session-starts-in-the-physical-worktree-path
status: active
created: 2026-12-02
surfaces: [backend]
type: fix
---

# A Run Agent session starts in the physical worktree path

Every Agent session of a Run receives its working directory with the spelling of the configured Worktree Root. On the operator's machine that root, `~/.roundfix/worktrees`, is a symlink to the external disk. Two failures follow. A Codex session once refused the Run Worktree because its writable root held a symlinked component, and the next session on the same model worked. The ai-memory server, which inspects the working directory of every hook event, logged 1,422 failures in one day from Run Worktrees and restarted 10 times. After this Spec, every Agent session receives the physical path of its working directory, with every symlink resolved, and every Agent session Roundfix starts carries `ROUNDFIX_RUN_ID`, the marker the operator's hooks skip, the pre-PR review, archive and other sessions outside a Run included. The worktrees, the symlink, the configured location and every recorded path stay as they are.

## Sources

The Spec adopts [the intermittent refusal of a symlinked Run Worktree](references/2026-12-01-a-codex-session-intermittently-refuses-a-run-worktree-under-a-symlinked-root.md). `references/sources.md` holds the maintainer's decision (section 1), the ai-memory failures reported by the Praetor (section 2), the code read (section 3) and the second decision, which joins the Run Marker to this Spec (section 4). No other open Backlog Entry changes how an Agent session starts.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0268 (a recorded worktree path is resolved only for comparison) and ADR-0023 (each Run executes in its own worktree) apply unchanged: the recorded path keeps its spelling, and only the string handed to the Agent session is resolved. ADR-0451 (round 2 of a review opens a new session when it cannot continue the old one) applies unchanged. ADR-0197, ADR-0141, ADR-0272, ADR-0279 and ADR-0306 are listed only to record that they do not apply. No ADR is written. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Spec-contained authorization record: `docs/specs/0425-a-run-agent-session-starts-in-the-physical-worktree-path/_authorization.md`, which grants `implement`, `commit`, `push`, `pull_request` and `merge`; bounded files: none. Source: `docs/agents/agent-instructions.md`.

## Goals

- An Agent session never receives a working directory with a symlinked component.
- Every Agent session Roundfix starts carries `ROUNDFIX_RUN_ID`.
- The worktrees, the symlink, the configured location and every path the Run Database records stay unchanged.

## Core Features

1. Every acpx invocation of `internal/agent` passes as `--cwd`, and runs its process in, the physical path of the session's working directory, with every symlink resolved. When the path cannot be resolved, the invocation passes it unchanged, as today.
2. Every invocation of one session uses the same resolved spelling, so session creation, prompts and closing name the same session.
3. Every acpx session Roundfix starts carries `ROUNDFIX_RUN_ID` in its environment: the Run's ID when the request names a Run, as today, and otherwise the acpx session name, so the pre-PR review, the archive and every sealed prompt carry it too.

## Non-Goals / Out of Scope

- Moving any worktree, changing the symlink or the configured `worktree.location`.
- Recording the resolved path in the Run Database or in a Worktree Ref, which ADR-0268 rejected.
- The working directory of Verification commands, the Worktree Bootstrap or Settle commands, which do not start an Agent session.
- The ai-memory hooks themselves, which the operator's own configuration owns, and an interactive Supervisor session, whose environment Roundfix does not start.
- A release.

## Success Metrics

1. Success Metric: with a Worktree Root reached through a symlink, every acpx command line an Agent prompt, session creation, session close and capability probe builds holds `--cwd` with the resolved path, and the prompt process's directory is the resolved path; on the unchanged tree they hold the symlinked spelling.
2. Success Metric: with a Worktree Root without a symlink, every command line is byte-identical to today's.
3. Success Metric: the Run Database records the same `WorkDir` as today, and every existing test of `internal/agent`, `internal/worktree`, `internal/daemon` and `internal/cli` keeps its result.
4. Success Metric: a pre-PR review session and a sealed prompt, which name no Run, carry `ROUNDFIX_RUN_ID` with their session name; a session that names a Run carries the Run's ID; on the unchanged tree the first two carry none.
5. Success Metric, outside evidence: the working directory reported by the ai-memory failures of `references/sources.md` section 2, a path under `~/.roundfix/worktrees`, is the spelling this Spec stops handing to an Agent session.

## Acceptance evidence

The outside-evidence row of Success Metric 5 rests on a measurement this Spec did not design, the ai-memory server's failures on the operator's machine, committed in `references/sources.md` section 2 by the planning change.

## Unreachable Acceptance

None.

## Decisions

- 2026-12-02: Hand the Run Agent the physical path of its worktree, up to the merge? — "Sim, até o merge (Recomendado)" (ai-memory message `01a23750-edbb-76f1-a6e9-1d22a928bd03`, from the Praetor, 12:15 BRT; verbatim in `references/sources.md` section 1).

Autonomous route: no person present; decisions taken from the maintainer's decision above, the adopted entry and the code read at `25868768`.

- delegated: 2026-12-02, techspec
  - question: Where is the path resolved?
  - options: at the acpx boundary of internal/agent, for the string handed to the session; at worktree creation, in the Worktree Ref and the recorded WorkDir
  - adopted: at the acpx boundary of internal/agent, for the string handed to the session — ADR-0268 rejected recording the resolved path at creation, and the boundary covers every Agent session, the QA and review sessions included, with one helper
  - under: Project Config
  - answer: none yet

- 2026-12-02: Join to this Spec that every Agent session Roundfix opens in a worktree carries `ROUNDFIX_RUN_ID`? — "Marcar no Roundfix e ver a permissão (Recomendado)" (ai-memory message `01a23781-4094-7980-a423-ccaf93051148`, 13:05 BRT; verbatim in `references/sources.md` section 4).

- delegated: 2026-12-02, techspec
  - question: Which sessions carry the marker, and with what value?
  - options: every acpx session Roundfix starts, with the Run's ID or else the session name; only sessions whose working directory lies under the Worktree Root
  - adopted: every acpx session Roundfix starts, with the Run's ID or else the session name — internal/agent does not know the Worktree Root, every session it starts is an automated Agent whose capture the operator does not want, and the judge, the marker's other reader, is never asked from those sessions
  - under: Project Config
  - answer: none yet

## Open Questions

None.
