---
task: task_01
spec: 0427-the-roundfix-skill-deliver-reference-names-the-decision-needed-line
status: completed
type: docs
complexity: low
---

# Task 01: The deliver reference names the Decision Needed Line

## Overview

This Task delivers `_techspec.md` → Build Order 1. It answers [the roundfix skill's deliver reference that does not name the Decision Needed Line](references/2026-12-05-the-roundfix-skill-deliver-reference-does-not-name-the-decision-needed-line.md).

## Requirements

1. MUST add to `skills/roundfix/references/deliver.md`, right after the fenced block of `Run:` lines, the paragraph that `references/sources.md` section 2 quotes from the deliver guide, with the status line `Decision needed: <slug> <task>: <question>` in a code span, and copy the file byte for byte to `.agents/skills/roundfix/references/deliver.md`.
2. MUST then run `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` and `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, never editing their records by hand; the `version:` lines of `skills/roundfix/SKILL.md` and `.agents/skills/roundfix/SKILL.md` change only through the first command.
3. Among the Governed Paths, MUST change only `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md`.

## Subtasks

- [ ] Add the paragraph and mirror it.
- [ ] Record the skill version and coverage.

## Acceptance Criteria

- [ ] Both copies of the deliver reference name the Decision Needed Line once and match byte for byte.
- [ ] The skill version record and the coverage map are current.

## Context

- instruction: `docs/user-guide/commands/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/skill-coverage.json`

## Consumers

None. The Task changes skill text and its records, which no code consumes.

## Verification

- `tr -s '[:space:]' ' ' < skills/roundfix/references/deliver.md | grep -qF 'Decision needed: <slug> <task>: <question>' && cmp -s skills/roundfix/references/deliver.md .agents/skills/roundfix/references/deliver.md && go test -count=1 -timeout 20m ./skills && go test -count=1 -timeout 20m -tags docscontract ./internal/docscontract` — expected: exit 0; both copies name the line, they match, and the skill version and documentation contracts pass.

## References

- `_prd.md` → Goals; Core Feature 1; Core Feature 2; Success Metric 1; Success Metric 2; Success Metric 3; Acceptance evidence; Decisions
- `_techspec.md` → System Architecture; Coverage Map; Build Order 1
- ADR-0458

## Result

Skills loaded: implement-task, tech-writer, evidence-gate

- Added the guide paragraph after the Run lines in both references. A byte comparison confirmed they match and the status line occurs once.
- The required owned-skill version recorder passed (1 test), updating both skill versions and the version record. The required skill coverage recorder passed (1 test); its record needed no change.
- The Daemon owns the declared Verification and Task status.
