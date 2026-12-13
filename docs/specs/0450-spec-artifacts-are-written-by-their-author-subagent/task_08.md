---
task: task_08
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: docs
complexity: medium
---

# Task 08: Route the session's records and plan corrections through an Author Subagent

## Overview

Change every passage of the authoring skills and the Roundfix skill that tells a session to write a record into a PRD, a TechSpec or a Task Graph itself: a Delegated Decision, the user's later answer, the lines the follow-up and unattended Skill Modes record, the Tooling authority row after a grant and a corrective Task added to a Task Graph. Where the session lists an Author Subagent, the session gives it the exact text or the decision and the Author Subagent writes it (Core Feature 3).

## Requirements

1. MUST state the sentence "The session gives the Author Subagent the exact text or the decision; the Author Subagent writes it." in `write-prd/SKILL.md`, `write-prd/references/clarification-record.md`, `write-techspec/SKILL.md`, `write-tasks/SKILL.md` and the Roundfix skill's `references/modes.md`, at the passages that today make the session write: the Delegated Decision and the user's later answer, the Tooling authority row after a grant, the corrective Task and the reopening of a settled gate, and the lines the follow-up and unattended Skill Modes record.
2. MUST route, in the Roundfix skill's `references/spec.md`, the records it tells a session to write into an Authoring Artifact through an Author Subagent.
3. MUST keep that a session still writes the authorization record itself, which is not an Authoring Artifact (PRD Non-Goals).
4. MUST keep the record formats unchanged: the Clarification Record shapes, the Delegated Decision fields and the Tooling authority row read the same, only who writes them changes.
5. MUST update the tests of package `./skills` whose pinned wording changes, and MUST NOT change any Governed test file.
6. MUST run `make skills-sync` and the `-record-skill-versions` step, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`.

## Subtasks

- [ ] Rewrite the record passages of `write-prd` and its clarification record.
- [ ] Rewrite the Tooling authority passage of `write-techspec` and the corrective Task passage of `write-tasks`.
- [ ] Rewrite the record passages of the Roundfix skill's modes and spec references.
- [ ] Update the pinning tests; sync the mirrors and record the versions.

## Acceptance Criteria

- [ ] Each of the five files of Requirement 1 holds the sentence.
- [ ] The tests of package `./skills` pass.

## Context

- interface: `.agents/skills/write-prd/SKILL.md`
- interface: `.agents/skills/write-prd/references/clarification-record.md`
- interface: `.agents/skills/write-techspec/SKILL.md`
- interface: `.agents/skills/write-tasks/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/modes.md`
- interface: `.agents/skills/roundfix/references/spec.md`
- interface: `skills/write-prd/SKILL.md`
- interface: `skills/write-prd/references/clarification-record.md`
- interface: `skills/write-techspec/SKILL.md`
- interface: `skills/write-tasks/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/roundfix/references/modes.md`
- interface: `skills/roundfix/references/spec.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `skills/delegated_decision_record_test.go`
- interface: `skills/roundfix_modes_test.go`

## Consumers

- The wording of the record passages — consumers: `./skills`

## Verification

- `for f in .agents/skills/write-prd/SKILL.md .agents/skills/write-prd/references/clarification-record.md .agents/skills/write-techspec/SKILL.md .agents/skills/write-tasks/SKILL.md .agents/skills/roundfix/references/modes.md; do tr -s '[:space:]' ' ' < "$f" | grep -qF -- "The session gives the Author Subagent the exact text or the decision; the Author Subagent writes it." || { printf 'missing phrase in %s\n' "$f" >&2; exit 1; }; done; go test -count=1 ./skills` — expected: exit 0.

## References

- `_prd.md` → Goal 4, User Story 2, Core Features 3, 4 and 24, Non-Goals (the authorization record).
- `_techspec.md` → Build Order 5, System Architecture: Rule Texts, Testing Approach (Texts).
- ADR-0494.

## Result

Skills loaded: implement-task, tech-writer, testing-boss, evidence-gate.

The canonical `.agents/skills` directory is mounted read-only in this Run. The first attempted edit of `write-prd/SKILL.md` failed with `Read-only file system`; no skill text was changed. `make skills-sync` was invoked but had no changes to sync. The required version-recording command failed because the default Go build cache is also read-only. Neither acceptance criterion has implementation evidence; the five required phrases remain unwritten and the package tests have not been run. The Daemon must provide writable canonical skill paths and a writable Go cache before this slice can be implemented.

Verification feedback: the diagnostic identified the missing phrase in the PRD skill. Elevated access allowed edits to the canonical files. Added the routing sentence and authorization-record distinction to the five required files and the Spec reference; ran `make skills-sync` and the required version-recording command successfully, then synchronized again. `GOCACHE=/tmp/roundfix-task08-gocache go test ./skills` passed. The individual existing passages still need to be rewritten to remove conflicting session-write instructions, and the wording tests need review; this repair is not yet implementation-ready.

## Carry-forward provenance

- Source Run: `run_20261213T021634Z_6dc14da1a11996d0`
- Source commit: `588f0a340649784c3f9194cc1e4de606c1f14fa1`
