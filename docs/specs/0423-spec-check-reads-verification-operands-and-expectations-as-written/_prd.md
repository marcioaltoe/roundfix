---
spec: 0423-spec-check-reads-verification-operands-and-expectations-as-written
status: active
created: 2026-12-01
surfaces: [backend, cli]
type: fix
---

# `spec check` reads Verification operands and expectations as written

Two defects in how Roundfix reads a Task's `## Verification` stop work that is written correctly. First, `roundfix spec check` aborts with exit `2` instead of reporting findings when a Verification command holds one shell word longer than 255 bytes, because it tries to stat the word as a path and the file system refuses the name. Second, the Verification extractor takes the first code span of every bullet line, an indented expectation sub-bullet included, so a name written between backticks in an expectation becomes a command. The Quaestor measured it: the probe ran `chave` as a command and the Task failed. After this Spec, an operand too long to name a file is not a path, and only a first-level bullet of the section carries a command.

## Sources

The Spec adopts two Backlog Entries: [the operand longer than 255 bytes](references/2026-11-19-spec-check-aborts-on-a-verification-operand-longer-than-255-bytes.md) and [the code span in an expectation sub-bullet](references/2026-11-24-the-verification-extractor-reads-code-spans-in-an-expected-sub-bullet-as-a-command.md). Both change how a Task's Verification is read in `internal/spec`. `references/sources.md` holds the maintainer's decision (section 1) and the Quaestor's measurement (section 2), cited below as "reported by quaestor". The other open Backlog Entries change other components.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0148 (one Verification prober) and ADR-0226 (a command the shell cannot parse is never honest) bind the design; ADR-0315 and ADR-0406 are listed only to record that they do not apply, as `_techspec.md` → ADR Alternatives relates. No ADR is written: the maintainer's decision keeps ADRs behind a decision request, and neither fix changes a recorded decision. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Spec-contained authorization record: `docs/specs/0423-spec-check-reads-verification-operands-and-expectations-as-written/_authorization.md`, which grants `implement`, `commit`, `push`, `pull_request` and `merge`; bounded files: none. Source: `docs/agents/agent-instructions.md`.

## Goals

- `spec check` reports findings for a Task whose Verification holds a word longer than any file name, instead of aborting.
- An expectation sub-bullet under a Verification command never becomes a command, in `spec check`, the pre-work probe and settlement alike.

## Core Features

1. A Verification operand whose path component is longer than the file system allows is treated as not a path, like a missing one, wherever Roundfix inspects Verification operands.
2. The Verification extractor reads a command only from a bullet that starts at the first column of the `## Verification` section; an indented bullet is an expectation and carries no command.

## Non-Goals / Out of Scope

- A new finding for an expectation sub-bullet: once it carries no command, nothing needs reporting.
- Any change to the guides, the skills, the glossary or an ADR.
- The probe and Daemon divergence of the open 2026-12-01 entry.
- A release.

## Success Metrics

1. Success Metric: over a temporary Spec whose Task's Verification holds a 256-byte `grep` phrase, `spec check --stage tasks` exits as it would with a 255-byte phrase and reports its findings; on the unchanged tree it aborts with `file name too long`.
2. Success Metric: a Task whose command bullet has an indented expectation sub-bullet holding a code span yields exactly one Verification command; on the unchanged tree it yields two.
3. Success Metric: every active Spec and every existing test that parses Verification keeps its result.
4. Success Metric, outside evidence: the expectation shape reported by quaestor, quoted in `references/sources.md` section 2, yields only its command bullet's command, so the probe never runs `chave`.

## Acceptance evidence

The outside-evidence row of Success Metric 4 rests on the Quaestor's measurement in a repository Roundfix did not build, committed in `references/sources.md` section 2 by the planning change, so the QA gate reads it offline.

## Unreachable Acceptance

None.

## Decisions

- 2026-12-01: Continuous work up to the merge for items that do not interfere with the roadmap — "Até o merge (Recomendado)" (the maintainer, in the Praetor's session, 21:56 BRT; applied to this Spec by ai-memory message `01a23494-62bd-7341-aaf6-1db9acb53397`, verbatim in `references/sources.md` section 1).

Autonomous route: no person present; decisions taken from the maintainer's decision above, the two adopted entries and the code of `internal/spec` on `b8f6e3c6`.

- delegated: 2026-12-01, techspec
  - question: How is an expectation sub-bullet kept from becoming a command?
  - options: the extractor reads only first-column bullets; spec check flags a sub-bullet holding a code span and the extractor is unchanged
  - adopted: the extractor reads only first-column bullets — the Daemon, the probe and spec check share the extractor, so one change fixes all three, and an expectation needs no finding once it carries no command
  - under: Project Config
  - answer: none yet

- delegated: 2026-12-01, techspec
  - question: Where is an operand too long to be a file name treated as not a path?
  - options: in the shared path reader, beside the missing-file case; only in the Verification operand reader
  - adopted: in the shared path reader, beside the missing-file case — a Context path or a Git path that long is not a file either, and one rule keeps every reader consistent
  - under: Project Config
  - answer: none yet

## Open Questions

None.
