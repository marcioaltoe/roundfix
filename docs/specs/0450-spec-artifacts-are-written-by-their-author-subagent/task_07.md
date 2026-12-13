---
task: task_07
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: docs
complexity: high
---

# Task 07: Route every authoring phase through its Author Subagent in the skills

## Overview

Change the `Declared model`, `Phase boundary` and `Open authoring questions` sections of the four authoring skills, and the Roundfix skill's modes and phase references, so that a session that lists an Author Subagent hands every Authoring Phase to it: no exception for a fix or a refactor, for a skill a person typed, or for the user's word when no Author Subagent can start (Core Features 2, 4 and 5). The tests that pin the old wording change with it.

## Requirements

1. MUST state in `write-idea`, `write-prd`, `write-techspec` and `write-tasks` the sentence "A session that lists an Author Subagent writes no Authoring Artifact." and route the phase to the Author Subagent whether the agent activated the skill or a person typed it (ADR-0494 amending ADR-0401).
2. MUST remove the fix and refactor exception (ADR-0494 amending ADR-0408) from the four skills and from the Roundfix skill's `references/modes.md`, including the sentence "A fix or a refactor is authored in the session".
3. MUST replace "author here only if the user says so" with Core Feature 5: when neither the declared model nor its fallback can start, the phase waits and the session reports the error; the models, efforts, fallbacks and the commands that print them stay as they are.
4. MUST keep the `Open authoring questions` core section identical across the PRD, TechSpec and Tasks skills, and drop the case of "A session that authors the phase itself makes both reads." where a session lists Author Subagents.
5. MUST state that any of the four Author Subagents may write any of the five kinds, while the skills keep saying which phase writes what (Core Feature 4), and that a repository or session with no Author Subagents keeps today's behavior (Core Feature 7).
6. MUST update `references/phase.md` where it describes who runs a phase, and the tests that pin the changed wording: `skills/authoring_delegation_test.go`, `skills/authoring_fallback_paragraph_test.go`, `skills/open_authoring_question_test.go`, `skills/phase_boundary_test.go`, `skills/phase_model_paragraph_test.go` and `skills/phase_reference_test.go`.
7. MUST NOT change `skills/baseline_skill_contract_test.go`, any other Governed test file, `.agents/skills/roundfix/references/baseline.md`, or any declared model, effort or fallback.
8. MUST run `make skills-sync` and the `-record-skill-versions` step, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`.

The default Codex ACP sandbox refused writes to canonical `.agents/skills`
files. Task 05 settled in Run `run_20261213T001117Z_a717e1a91dcfc238` after
using the runtime's existing per-command approval tool with `require_escalated`
for its named authorized writes and version regeneration.

If the sandbox refuses direct writes, request the runtime's normal per-command
approval with `require_escalated` only for the exact allowed paths named by
this Task and `_authorization.md`, and for the two sanctioned regeneration
commands in Requirement 8 where needed. Keep every required check. If the tool
refuses approval, stop and report the failure as `Decision needed`. Global
full access, `chmod`, sandbox-policy edits and workarounds are prohibited.

## Subtasks

- [ ] Rewrite the `Declared model` sections of the four authoring skills.
- [ ] Rewrite the fix and refactor route and the typed-skill route.
- [ ] Align the `Open authoring questions` core section and `references/modes.md` and `references/phase.md`.
- [ ] Update the pinning tests; sync the mirrors and record the versions.

## Acceptance Criteria

- [ ] Each of the four authoring skills holds the sentence of Requirement 1 and none holds "author here only if the user says so".
- [ ] `references/modes.md` no longer holds "A fix or a refactor is authored in the session".
- [ ] The tests of package `./skills` pass with the new wording.

## Context

- interface: `.agents/skills/write-idea/SKILL.md`
- interface: `.agents/skills/write-prd/SKILL.md`
- interface: `.agents/skills/write-techspec/SKILL.md`
- interface: `.agents/skills/write-tasks/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/modes.md`
- interface: `.agents/skills/roundfix/references/phase.md`
- interface: `skills/write-idea/SKILL.md`
- interface: `skills/write-prd/SKILL.md`
- interface: `skills/write-techspec/SKILL.md`
- interface: `skills/write-tasks/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/roundfix/references/modes.md`
- interface: `skills/roundfix/references/phase.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `skills/authoring_delegation_test.go`
- interface: `skills/authoring_fallback_paragraph_test.go`
- interface: `skills/open_authoring_question_test.go`
- interface: `skills/phase_boundary_test.go`
- interface: `skills/phase_model_paragraph_test.go`
- interface: `skills/phase_reference_test.go`

## Consumers

- The wording of the authoring skills and of the modes and phase references — consumers: `./skills`

## Verification

- `for f in .agents/skills/write-idea/SKILL.md .agents/skills/write-prd/SKILL.md .agents/skills/write-techspec/SKILL.md .agents/skills/write-tasks/SKILL.md; do tr -s '[:space:]' ' ' < "$f" | grep -qF -- "A session that lists an Author Subagent writes no Authoring Artifact." || { printf 'missing phrase in %s\n' "$f" >&2; exit 1; }; ! tr -s '[:space:]' ' ' < "$f" | grep -qF -- "author here only if the user says so" || { printf 'old phrase in %s\n' "$f" >&2; exit 1; }; done; ! tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/modes.md | grep -qF -- "A fix or a refactor is authored in the session" || exit 1; go test -count=1 ./skills` — expected: exit 0.

## References

- `_prd.md` → Goal 4, User Story 1, Core Features 2, 4, 5, 7 and 24.
- `_techspec.md` → Build Order 5, System Architecture: Rule Texts, Testing Approach (Texts), ADR Alternatives (ADR-0401, ADR-0408).
- ADR-0494, ADR-0401, ADR-0408.

## Result

Skills loaded: implement-task, tech-writer, golang-testing, testing-boss, evidence-gate

- The four authoring skills state the required delegation rule, retain the no-subagent route, and make an unavailable fallback wait; the shared questions text is aligned. The pinned delegation and fallback tests cover this wording.
- The Roundfix modes and phase reference now route fixes and refactors and typed skills through the same author delegation. The boundary tests cover the removed exception.
- `make skills-sync` and the required owned-skill version record command succeeded; `make baseline-digests` succeeded with no derived changes. `go test ./skills` passed after the last test edit. An initial direct rerun encountered a read-only Go cache; the successful rerun used the approved existing cache. The Daemon owns declared Verification.

## Carry-forward provenance

- Source Run: `run_20261213T021634Z_6dc14da1a11996d0`
- Source commit: `09cb8f4c2ef75b0ed279a33b2e788603d2b6fb36`
