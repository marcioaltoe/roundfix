---
spec: 0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded
status: active
created: 2026-12-10
surfaces: [cli, docs]
type: fix
---

# An Archive Record keeps its outcome when its pull request is recorded

An Archive Record shortens its outcome to the bytes its front matter leaves under the 2048-byte target. A QA Archive Override adds an approval and a reason to the front matter, so on 2026-12-10 the archive of Spec 0433 wrote the outcome "The Recommended Profile of 2026-12-08 keeps …", and the pre-PR review parked the item on it. Then the Delivery Queue recorded the item's pull request: `roundfix archive --pull-request` rendered the whole record again, the longer front matter left no room for the outcome or for the supplied QA evidence the Supervisor had added below it, the change was not the exact record change the queue proves, and the item parked `review-stale` on every Delivery Retry. After this Spec the outcome keeps at least 512 bytes, and recording the pull request changes only the front matter.

## Sources

The Spec adopts one open Backlog Entry, `references/2026-12-10-the-archive-record-outcome-is-cut-to-an-ellipsis-when-the-frontmatter-is-long.md`, with its addendum of the same day on the `review-stale` park; both were written by the Supervisor from the droplet's queue of 2026-12-10. The other open entries stay apart: none changes the Archive Record's rendering.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; the change is to how existing record text is shortened and written. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work reads and writes local files only; no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0488 is this Spec's decision and amends ADR-0247, which keeps the record about 2 KB: ADR-0247: "Only the outcome paragraph is shortened to keep the record near 2 KB." ADR-0278 keeps the Legacy Link Rebase of the outcome, and ADR-0398 keeps the `review-stale` park and its next action unchanged. ADR-0398: "A head the item never had still parks `review-stale`". ADR-0261 keeps the Pull Request Record Commit, whose proof already accepts an unchanged outcome: ADR-0261: "The Delivery Queue proves the commit changes nothing but the record's". ADR-0277 keeps the summary a Legacy Archive Folder conversion writes, which the floor now also protects: ADR-0277: "A Legacy Archive Folder conversion keeps the summary, links and dates its folder held". ADR-0467 adds Post-Merge Checks to the record's front matter, which makes it longer. Listed only to record why they do not apply, for the reason the TechSpec's ADR Alternatives gives: ADR-0248, ADR-0260, ADR-0262, ADR-0269, ADR-0308, ADR-0345, ADR-0348, ADR-0272. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded/_authorization.md`; bounded files: none.

## Goals

- An archive whose front matter is long still keeps the first sentences of what the Spec delivered.
- Recording the delivery pull request in an Archive Record never changes the record's body, so the Delivery Queue's proof accepts it.

## Core Features

1. The outcome is shortened to fit the larger of the bytes the front matter and title leave under 2048 and 512 bytes, with the current rules inside that budget: the last sentence end outside a code span, a Git Locator never cut, and an ellipsis only when no sentence ends inside the budget.
2. `roundfix archive <slug> --pull-request <n>` adds `pull_request` to the front matter and keeps every byte after it unchanged, the outcome and any text below it included.
3. ADR-0247 gains the header and the notice of its amendment by ADR-0488, and the user guide's `archive` page says how the outcome is shortened and that recording the pull request keeps the body.

## Non-Goals / Out of Scope

- A Park of its own, or a new next action, for an inexact pull request record: once the write keeps the body the queue's own write is exact, and that text lives in the Roundfix skill's `deliver` reference, a Governed Path.
- Changing records already written, the Delivery Queue's exact-record proof, the QA Archive Override fields or the History Sanitize Command.
- Recovering the parked item of Spec 0433, whose branch and worktree this Spec does not touch; that decision is the maintainer's.
- A release.

## Success Metrics

1. Success Metric: a record whose front matter leaves fewer than 50 bytes under the target, with an outcome of three sentences of about 120 bytes each, keeps its first three sentences whole and exceeds 2048 bytes by less than 512.
2. Success Metric: a record whose front matter leaves room keeps the bytes it renders today, the ellipsis fallback included, so the existing shortening tests pass unchanged.
3. Success Metric: `roundfix archive <slug> --pull-request 7` on a record whose body holds a cut outcome and a hand-added section changes only the front matter, adding `pull_request: "7"`, and the Delivery Queue's exact-record proof accepts the change.
4. Success Metric, outside evidence: the Archive Record of Spec 0433 at commit `522b0c43`, whose pull request write on the droplet on 2026-12-10 dropped its outcome and section, gains only `pull_request` when recorded with the delivered command.

## Acceptance evidence

Success Metric 4 rests on the Archive Record the Supervisor wrote for Spec 0433, at commit `522b0c43` of its item branch, which this Spec did not author; the QA gate reads it with `git show` and records it in a scratch repository.

## Skills

- unchanged: command archive — the Roundfix skill's `archive` reference says what the summary is and that `--pull-request` stores the number; how the summary is shortened and that the body is kept are rendering details the user guide states, and no flag, output line or exit code changes
- unchanged: guide docs/user-guide/commands/archive.md — the same reason: the guide gains two sentences on the shortening floor and the kept body, which the skill reference never described

## Glossary

- not a term: **outcome floor** — the 512-byte budget is a rendering constant that ADR-0488 names; no reader needs a term for it.

## Decisions

Autonomous route: no person present; decisions taken from the Praetor's brief of 2026-12-10 04:46 BRT (ai-memory `01a25ee4`), which releases the planning of this fix under the maintainer's continuous-work decision of 2026-12-01 21:56 BRT, the adopted Backlog Entry, and the code read at `e499d740`.

1. The outcome keeps a 512-byte floor instead of leaving the byte budget: the shortening rules and every existing record stay as they are, and a long front matter costs at most 512 bytes over the target. See ADR-0488.
2. The pull request write keeps the body byte for byte instead of rendering the record again. See ADR-0488.
3. The inexact pull request record keeps the `review-stale` park of ADR-0398; its own Park would change a Governed Path that Spec 0438 also changes.
4. One implementation Task and the QA gate: both changes live in the same two functions and their tests, and the guide and ADR notice are a few lines; `requires` is empty and no release.

## Open Questions

None.
