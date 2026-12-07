---
task: task_03
spec: 0431-an-author-delegates-its-code-sweeps-to-the-researcher
status: pending
type: docs
complexity: low
---

# Task 03: The command guides show the Reader Subagent and the author's default

## Overview

This Task delivers the guide pages of `_techspec.md` → Build Order 2 that no contract test holds to the code: the usage page and the `skills`, `doctor` and `update` command pages, as `_prd.md` → Core Feature 7 and the TechSpec's `Deviations from the PRD:` line say.

## Requirements

1. MUST describe in `docs/user-guide/usage.md` the author's default: sweeps go to `roundfix-researcher`, the one-path-or-one-command exception, the Author Reading Budget of 20 as an instruction, the single continuation and the Reader Subagent `roundfix-reader`.
2. MUST describe in `docs/user-guide/commands/skills.md` that installation writes `.claude/agents/roundfix-reader.md` when the `reader` entry is declared, prints its `Generated subagent:` line and removes a left-over generated one.
3. MUST make the recommended block of `docs/user-guide/commands/doctor.md` and `docs/user-guide/commands/update.md` show the values of `_techspec.md` → Data Models with `reader` last, and their list of declared keys name `reader` after `research`.
4. MUST then run `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, never editing `docs/references/behavior-surfaces.json` by hand.

## Subtasks

- [ ] Update the usage page.
- [ ] Update the three command pages.
- [ ] Record the Behavior Surfaces.

## Acceptance Criteria

- [ ] Each of the four pages names the Reader Subagent and the doctor and update pages print the decided values, with the Behavior Surface record current.

## Context

- interface: `docs/user-guide/usage.md`
- interface: `docs/user-guide/commands/skills.md`
- interface: `docs/user-guide/commands/doctor.md`
- interface: `docs/user-guide/commands/update.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- the Behavior Surface record — consumers: `./internal/docscontract`

## Verification

- `grep -q 'roundfix-reader' docs/user-guide/usage.md && grep -q 'roundfix-reader' docs/user-guide/commands/skills.md && grep -q '^ *reader:$' docs/user-guide/commands/doctor.md && grep -q '^ *reader:$' docs/user-guide/commands/update.md && tr -s '[:space:]' ' ' < docs/user-guide/usage.md | grep -qF -- 'Author Reading Budget' || { echo 'a guide page lacks the Reader Subagent or the budget'; exit 1; }; f="$(mktemp)"; go test -count=1 -timeout 20m -tags docscontract -v -run '^TestTheSkillCoverageMapIsCurrent$' ./internal/docscontract > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -q -- '--- PASS: TestTheSkillCoverageMapIsCurrent ' "$f"` — expected: exit 0; the four pages carry the change and the Behavior Surface record is current.

## References

- `_prd.md` → User Stories 1 and 3; Core Features 2, 4, 5 and 7
- `_techspec.md` → Data Models; API Contracts 2 and 3; Coverage Map (Deviations from the PRD); Build Order 2
