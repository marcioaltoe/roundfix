---
task: task_04
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: pending
type: docs
complexity: medium
---

# Task 04: The Roundfix skill and the glossary describe the Queue Wait

## Overview

The Queue Wait that task_03 adds and documents in the user guide is described where agents read it: the Roundfix skill's `deliver` reference with its mirror, and the **Queue Wait** entry of `CONTEXT.md`. The skill's version rises, and the version record and the surface record follow through the sanctioned regenerations. The slice is verifiable on its own through the phrase checks, the mirror comparison and the skill and documentation contract tests.

## Requirements

1. MUST describe the Queue Wait, its lines, its JSON form with its schema name and its exit codes in the Roundfix skill's `deliver` reference, as API Contract 1 states them and the command of task_03 prints them.
2. MUST raise, in the skill's `SKILL.md`, its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys, and leave the rest of that file as it is. Run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, in that order, keeping the bytes each writes. The existing `TestEveryOwnedSkillVersionIsRecorded` keeps passing with the raised skill version. No test is renamed or removed.
3. MUST write the glossary entry **Queue Wait** in `CONTEXT.md` through the domain-modeling skill.
4. MUST NOT change a Governed Path the Spec's `_authorization.md` does not list. When a test or guide that pins the changed text is a Governed Path outside that list, the Task MUST NOT edit it: it writes a Decision Needed Line that names the path and hands back. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.

## Subtasks

- [ ] Document the Queue Wait in the skill's `deliver` reference.
- [ ] Raise the skill version, and record the version record and the surface record.
- [ ] Write the **Queue Wait** glossary entry.

## Acceptance Criteria

- [ ] The skill's `deliver` reference names `roundfix deliver wait` and the schema `roundfix-deliver-wait/v1`.
- [ ] The skill's `SKILL.md` pair and its `deliver` reference pair are byte-identical, and the version record holds the raised version.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the Roundfix skill's `SKILL.md` pair and its `deliver` reference.

## Context

- instruction: `docs/adr/0491-a-supervisor-waits-on-a-delivery-queue-with-one-command-that-reports-each-decision-once.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The Roundfix skill text, its version record and the surface record — consumers: `./skills`, `./internal/docscontract`

## Verification

- `for p in skills/roundfix/references/deliver.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "roundfix deliver wait" || { printf 'missing phrase in %s: %s\n' "$p" "roundfix deliver wait" >&2; exit 1; }; done; cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md && cmp .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md` — expected: exit 0.
- `grep -F -- '**Queue Wait**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Queue Wait\*\*(:| —( |$))'` — expected: exit 0.
- `tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/deliver.md | grep -qF -- "roundfix-deliver-wait/v1" || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/deliver.md "roundfix-deliver-wait/v1" >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Core Feature 3, User Experience (Waiting on a queue), Glossary (**Queue Wait**).
- `_techspec.md` → API Contract 1, Coverage Map, Build Order 1c, Decisions.
- ADR-0491.
