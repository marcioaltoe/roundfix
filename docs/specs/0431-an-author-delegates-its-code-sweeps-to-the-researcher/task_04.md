---
task: task_04
spec: 0431-an-author-delegates-its-code-sweeps-to-the-researcher
status: completed
type: docs
complexity: medium
---

# Task 04: The authoring skills delegate by default and continue an author once

## Overview

This Task delivers `_techspec.md` → Build Order 3: the `## Declared model` section of the four authoring skills and the Roundfix skill's setup and Skill Mode references, with their mirrors, their versions and the tests that pin the text. It follows task_02 because the setup reference names the `reader` key that task_02 adds.

## Requirements

1. MUST rewrite, in the canonical copy of each of the four authoring skills, the paragraph that begins `Wherever the phase runs` as `_techspec.md` → Interfaces, Skill text says: the delegation default with the four kinds of sweep, the one-path-or-one-command exception, the self-sweep with its report line and the `roundfix-reader` sentence, keeping the phrases `roundfix-researcher` and `the Research Subagent holds no shell`.
2. MUST give the sentence `When it returns questions, ask the user and continue it with the answers.` the single continuation: the session continues the same Author Subagent at most once, and when more is needed starts a fresh one, as `roundfix phase model` prints, with the brief, the answers and the phase's current files; in `write-idea`, the continuation that writes the approved draft is that one.
3. MUST keep every byte of each skill's fallback paragraph: `TestTheAuthoringSkillsSwitchToTheDeclaredFallback` passes without a change to its test file.
4. MUST state the same limit in the Roundfix skill's `references/modes.md` where it continues an Author Subagent with an answer, and name the `reader` key, the Reader Subagent and its recommended values beside `research` in `references/setup.md`.
5. MUST edit only the canonical `.agents/skills/` copies, run `make skills-sync`, raise the version of each changed owned skill (`write-idea`, `write-prd`, `write-techspec`, `write-tasks`, `roundfix`) and run `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`; then run `make baseline-digests` and stop when it rewrites any file, which is outside the grant.
6. MUST add to `skills/authoring_delegation_test.go`, each calling `t.Parallel()` first, `TestTheAuthoringSkillsSendSweepsToTheResearcherByDefault` (the four skills state the default, the exception and the `roundfix-reader` sentence) and `TestASessionContinuesAnAuthorSubagentAtMostOnce` (the four skills and `references/modes.md` state the limit and the fresh start).

## Subtasks

- [ ] Rewrite the delegation paragraph in the four authoring skills.
- [ ] Add the single continuation to the four skills and the Skill Mode reference.
- [ ] Add the `reader` entry to the setup reference.
- [ ] Sync the mirrors, raise the versions and record them.
- [ ] Add the tests.

## Acceptance Criteria

- [ ] Each authoring skill states the delegation default, the exception, the `roundfix-reader` sentence and the single continuation; its fallback paragraph is unchanged.
- [ ] The Skill Mode reference states the single continuation and the setup reference names the `reader` entry; mirrors and versions are current.

## Context

- interface: `.agents/skills/write-idea/SKILL.md`
- interface: `skills/write-idea/SKILL.md`
- interface: `.agents/skills/write-prd/SKILL.md`
- interface: `skills/write-prd/SKILL.md`
- interface: `.agents/skills/write-techspec/SKILL.md`
- interface: `skills/write-techspec/SKILL.md`
- interface: `.agents/skills/write-tasks/SKILL.md`
- interface: `skills/write-tasks/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/setup.md`
- interface: `skills/roundfix/references/setup.md`
- interface: `.agents/skills/roundfix/references/modes.md`
- interface: `skills/roundfix/references/modes.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `skills/authoring_delegation_test.go`

## Consumers

- the authoring skill text — consumers: `./skills`

## Verification

- `f="$(mktemp)"; for t in TestTheAuthoringSkillsSendSweepsToTheResearcherByDefault TestASessionContinuesAnAuthorSubagentAtMostOnce TestTheAuthoringSkillsDelegateADeclaredPhase TestTheAuthoringSkillsSwitchToTheDeclaredFallback TestEveryOwnedSkillVersionIsRecorded; do go test -count=1 -timeout 20m -v -run "^($t)\$" ./skills > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -q -- "--- PASS: $t " "$f" || { echo "missing test: $t"; exit 1; }; done; make skills-sync-check && go test -count=1 -timeout 20m ./skills` — expected: exit 0; the new tests pass by name, the fallback text and versions hold, the mirrors match and the package passes.

## References

- `_prd.md` → Goals; User Stories 1 and 2; Core Features 1, 3 and 7; Success Metric 2
- `_techspec.md` → Interfaces (Skill text); Testing Approach; Build Order 3
- ADR-0427, ADR-0436

## Result

Skills loaded: implement-task, golang-testing, testing-boss, tech-writer, evidence-gate, systematic-debugging, no-workarounds

- The four authoring skills now describe the sweep delegation, exception, reader and one-continuation rule; the fallback text was left intact. The focused tests `TestTheAuthoringSkillsSendSweepsToTheResearcherByDefault` and `TestASessionContinuesAnAuthorSubagentAtMostOnce` passed.
- The modes reference states the continuation limit beside the answer, and setup names the reader recommendation. `make skills-sync` and the required version-recording command ran; the latter reported `ok roundfix/skills`. The focused Roundfix setup test passed. `make baseline-digests` rewrote `internal/baseline/testdata/catalog.digest` and `internal/baseline/testdata/catalog.normalized.json`, outside the grant; they were left for the Supervisor.
- The daemon's declared Verification was not run.

- Verification feedback identified a duplicate data-handling phrase. The reader instruction now uses distinct wording, and the focused `research_is_data` subtests passed for both copies of all four skills. The mirrors and version record were refreshed.

## Carry-forward provenance

- Source Run: `run_20261209T013524Z_7e47992b7aef021e`
- Source commit: `ba3383a4fda6c963944d1fab63542106f3c87d0b`
