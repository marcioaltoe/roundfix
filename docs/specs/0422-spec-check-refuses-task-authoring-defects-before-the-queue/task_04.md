---
task: task_04
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
status: completed
type: docs
complexity: medium
---

# Task 04: The `write-tasks` skill states how to write each rule

## Overview

This Task delivers `_techspec.md` → Build Order 4. The Legatus account of 2026-12-01, `references/sources.md` section 2, asks for the authoring advice that would have prevented its four stops. After this Task, the `write-tasks` skill tells the author how to write a Verification, a Requirement and a resource ceiling that the checks of task_02 and task_03 accept, so the author writes them right the first time.

## Requirements

1. MUST add to `.agents/skills/write-tasks/SKILL.md` a section titled `## Selectors, path lists and measured builds`, placed after `## Test selectors and their containing path`, that states:
   - a Verification that selects tests by name with `go test -run` or a `cargo test` filter also greps the runner's pass line of each selected test, with the form the Legatus applied in PR #13 as its example, and that `SC-VERIFY-SELECTOR-UNPROVEN` reports one that does not;
   - a Requirement that limits the files a Task changes names the files that already exist, in the form "among the files that already exist, change …", and leaves the Task's new files to its Context, and that `SC-REQUIREMENT-PATHS-EXCLUSIVE` reports a closed list beside a new file;
   - a Requirement that sets a memory or time ceiling names the build it measures, the product binary or a test binary under the race detector, and the Task's Verification measures that same build, and that `SC-MEASUREMENT-BUILD-UNNAMED` reports a ceiling with no build named;
   - that `roundfix deliver start` refuses a Spec the strict check refuses, so these findings stop the Spec before the queue.
   The section cites ADR-0455 and ADR-0456 by number and holds no other rule.
2. MUST run `make skills-sync`, which copies the skill to `skills/write-tasks/SKILL.md`, then the `-record-skill-versions` step, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, which raises the `write-tasks` skill's version fields in both copies and records it in `skills/testdata/owned-skill-versions.json`. Hand-edit none of their outputs.
3. MUST NOT change any other section of the skill, any other skill, or any Go source.

## Subtasks

- [ ] Write the new section of the `write-tasks` skill.
- [ ] Sync the mirror and record the skill version.

## Acceptance Criteria

- [ ] Both copies of the `write-tasks` skill hold the new section with the three codes, the Legatus proof form and the two ADRs, and are byte-identical.
- [ ] The skill carries the next recorded version, and the skill contracts pass.

## Context

- interface: `.agents/skills/write-tasks/SKILL.md`
- interface: `skills/write-tasks/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`

## Consumers

- the owned `write-tasks` skill, its mirror and the owned-skill version record — consumers: `./skills`

## Verification

- `grep -qF -- SC-VERIFY-SELECTOR-UNPROVEN .agents/skills/write-tasks/SKILL.md && grep -qF -- SC-REQUIREMENT-PATHS-EXCLUSIVE .agents/skills/write-tasks/SKILL.md && grep -qF -- SC-MEASUREMENT-BUILD-UNNAMED .agents/skills/write-tasks/SKILL.md && grep -qF -- ADR-0455 .agents/skills/write-tasks/SKILL.md && grep -qF -- ADR-0456 .agents/skills/write-tasks/SKILL.md && cmp -s .agents/skills/write-tasks/SKILL.md skills/write-tasks/SKILL.md && grep -qx '## Selectors, path lists and measured builds' skills/write-tasks/SKILL.md && go test -count=1 -timeout 20m ./skills` — expected: exit 0, both copies hold the section with the three codes and the two ADRs, and the skill contracts pass.

## References

- `_prd.md` → Goals; Core Feature 6; Success Metric 6; Decisions
- `_techspec.md` → Coverage Map; Build Order 4; Risks & Considerations
- [`references/sources.md`](references/sources.md), section 2 (reported by legatus, 2026-12-01)
- ADR-0455, ADR-0456

## Result

Skills loaded: implement-task, tech-writer, evidence-gate.

- Added the selector proof example, existing-path wording, named-build measurement guidance, three finding codes, queue refusal and ADR citations. A focused Python inspection confirmed the section and that both skill copies are byte-identical.
- `make skills-sync` and `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` exited 0; both version fields now read `0.0.42` and the recorder updated the version record. `make baseline-digests` exited 0 and regenerated the two baseline catalog records required by repository rules.
- The full skill contracts are left to the Daemon's declared Verification.
