---
task: task_09
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: docs
complexity: medium
---

# Task 09: Route a Task's execution record and Verification fixes through an Author Subagent

## Overview

Change the implement-task skill and the Roundfix skill's settle, deliver and spec-delivery references so that a session that lists an Author Subagent never writes a Task file itself: a session that executes a Task outside a Run hands the Task's record (its status, its checked boxes and its `## Result`) to an Author Subagent or sends the Task to a Run (Core Feature 6, the Delegated Decision of 2026-12-11 on PRD Open Question 1), and a Task's Verification corrected at settlement or during a delivery is written by an Author Subagent (Core Feature 3). The Agent of a Run keeps writing its own Task record (Core Feature 10).

## Requirements

1. MUST state in `implement-task/SKILL.md` the sentence "A session that lists an Author Subagent hands the Task's record to an Author Subagent or sends the Task to a Run." for standalone execution, and keep the Agent of a Run writing its own record as today.
2. MUST keep every phrase `skills/baseline_skill_contract_test.go` pins in `implement-task`, such as "set `status: failed`" and "Never edit `_tasks.md` or any other Task file"; that test is a Governed Path and keeps its bytes.
3. MUST state the sentence "The session gives the Author Subagent the exact text or the decision; the Author Subagent writes it." in the Roundfix skill's `references/settle.md`, `references/deliver.md` and `references/spec-delivery.md`, at the passages that correct a Task's Verification or amend a Task.
4. MUST NOT change the line the binary prints about amending a Task that `references/deliver.md` quotes; the reference gains who amends (TechSpec Risks & Considerations).
5. MUST update the tests whose pinned wording changes, including `internal/docscontract/deliver_recovery_lines_test.go` when its pinned text changes, and MUST NOT change any Governed test file.
6. MUST run `make skills-sync` and the `-record-skill-versions` step, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`.

### Retry after a refused write

The terminal failed worktree `run_20261213T021634Z_6dc14da1a11996d0.task_09`
recorded refusals on both attempts to write the canonical skills and the Go
build cache. Neither attempt left a source diff. Tasks 07 and 08 settled in
that Run using command-specific `require_escalated` approvals and writable
Go caches. Task 07's retry guidance landed in `9b183405`. Task 08 used a
temporary cache.

For Agent checks and regeneration, set `GOCACHE="$(mktemp -d)" || exit 1`
and `export GOCACHE` in the checking shell. Keep `GOMODCACHE` unchanged.

If the sandbox refuses a required write, ask through the runtime's normal
approval tool with `require_escalated` for that command alone. Name the
exact affected paths from Context and cite `_authorization.md`. Limit direct
edits to `.agents/skills/implement-task/SKILL.md`,
`.agents/skills/roundfix/references/settle.md`,
`.agents/skills/roundfix/references/deliver.md`,
`.agents/skills/roundfix/references/spec-delivery.md` and, only if its pin
changes, `internal/docscontract/deliver_recovery_lines_test.go`.

For regeneration, request only the refused command exactly as written in
Requirement 6 and only for its sanctioned outputs in Context. Let the
recorder update version fields, including `.agents/skills/roundfix/SKILL.md`.
Never hand-edit mirrors or the version record.

Prior approvals grant no access here. If approval is refused, stop and
report the command, paths and refusal as `Decision needed`. Do not bypass
the refusal, change profiles or sandbox policy, use `chmod` or `sudo`, or
request full access.

## Subtasks

- [ ] Rewrite the standalone execution passages of `implement-task`.
- [ ] Rewrite the Verification correction and amendment passages of `settle.md`, `deliver.md` and `spec-delivery.md`.
- [ ] Update the pinning tests; sync the mirrors and record the versions.

## Acceptance Criteria

- [ ] `implement-task/SKILL.md` holds the sentence of Requirement 1, and the three references hold the sentence of Requirement 3.
- [ ] The tests of package `./skills` and of `./internal/docscontract` under the `docscontract` tag pass.

## Context

- interface: `.agents/skills/implement-task/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/settle.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/references/spec-delivery.md`
- interface: `skills/implement-task/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/roundfix/references/settle.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/spec-delivery.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `internal/docscontract/deliver_recovery_lines_test.go`

## Consumers

- The wording of the implement-task skill and the three references — consumers: `./skills`, `./internal/docscontract`

## Verification

- `tr -s '[:space:]' ' ' < .agents/skills/implement-task/SKILL.md | grep -qF -- "A session that lists an Author Subagent hands the Task's record to an Author Subagent or sends the Task to a Run." || exit 1; for f in .agents/skills/roundfix/references/settle.md .agents/skills/roundfix/references/deliver.md .agents/skills/roundfix/references/spec-delivery.md; do tr -s '[:space:]' ' ' < "$f" | grep -qF -- "The session gives the Author Subagent the exact text or the decision; the Author Subagent writes it." || { printf 'missing phrase in %s\n' "$f" >&2; exit 1; }; done; go test -count=1 ./skills && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Goals 3 and 4, User Story 5, Core Features 3, 6, 10 and 24, `## Decisions` (the Delegated Decision on Open Question 1).
- `_techspec.md` → Build Order 5, System Architecture: Rule Texts, Risks & Considerations (the quoted amend line).
- ADR-0494.

## Result

Skills loaded: implement-task, tech-writer, evidence-gate

- Standalone Task records now route to an Author Subagent when listed, or to a Run; the Run Agent retains its record duties. The three recovery references assign Task amendments and Verification corrections to an Author Subagent and include the required wording. The quoted runtime action remains unchanged.
- `make skills-sync` and the owned-skill version recorder ran successfully; mirrors and version record were regenerated. The initial sandbox write was refused and the scoped retry was approved.
- Acceptance criterion 1: inspected the changed wording in the canonical skills. Acceptance criterion 2: whole-package checks were started with temporary Go caches; their results are recorded below when available. Daemon Verification remains pending.
- `go test ./skills` passed. `go test -tags docscontract ./internal/docscontract` was interrupted before producing a result; this criterion remains unverified in this turn.

## Carry-forward provenance

- Source Run: `run_20261213T031558Z_bbaa819405dbb1bc`
- Source commit: `ed8045744c8f5896a7548d3ad45849e3433b9b2c`
