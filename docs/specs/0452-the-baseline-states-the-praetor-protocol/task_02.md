---
task: task_02
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: docs
complexity: medium
---

# Task 02: State the four coordination decisions in the Baseline user guide

## Overview

The Baseline Command's user guide states the Coordination Protocol's four decisions: what each one is, what turning the switch on renders, that the three values are required once it is on and are named at exit 3 when missing, how a value is refused, what turning it off leaves on disk, and that the adopter provides the Inbox Watch and the stop hook. It also says that the switch renders the committed queue policy and who holds the queue. The Coverage Review the PRD records under `## Skills` is written into the skill-coverage record in the same change.

## Requirements

1. MUST add to `docs/user-guide/commands/baseline.md`, beside the existing documentation of `--decision` and the Reader Language, the decisions `coordination.enabled`, `coordination.destination`, `coordination.user` and `coordination.inbox_watch`, each by its literal id, as `_prd.md` → Core Features 1, 3 and 17 and `_techspec.md` → API Contracts 1 to 4 state them.
2. MUST state that the switch is never asked of an adopter that has not recorded it and is turned on with `--decision coordination.enabled=true`, that with it on the update renders the coordination guide and a section of the root instruction files, and that a missing value ends with exit 3 naming each missing decision while `--adopt-suggested` answers none of them.
3. MUST state the rules a value must meet: the destination is `workspace/project`; every value is one line with no backtick and no control or format character; the user's name renders in capitals in the decision block.
4. MUST state that turning the switch off drops the three recorded values with the warning `baseline.decision.not-carried`, leaves the guide and the root section on disk as unmanaged files, and that the adopter deletes both.
5. MUST state that the adopter provides the Inbox Watch command and any stop hook, and that the Baseline ships neither and writes no Harness Permission File.
6. MUST state, in one paragraph that uses the literal phrase `committed queue policy`, that turning the protocol on also renders that policy in the coordination guide with no further answer, that the adopter's user and Coordinator hold the queue and its board, and that Roundfix enforces none of it (`_prd.md` → Core Feature 28).
7. MUST run the `-record-skill-coverage` step (`go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`) so `docs/references/behavior-surfaces.json` and `docs/references/skill-coverage.json` carry the new guide fingerprint and the Coverage Review that `_prd.md` → `## Skills` records for each of these surfaces: command baseline apply; command baseline assets sync; command baseline capabilities check; command baseline plan; command baseline profile init; command baseline profile show; command baseline profile validate; command baseline skills list; command baseline skills reconcile; command baseline skills restore; command baseline starters; command baseline update; guide docs/user-guide/commands/baseline.md. The step runs once, after the page holds both the four decisions and the paragraph of requirement 6.
8. MUST NOT change any skill file: the Coverage Review is the answer `_authorization.md` → Limits allows.

## Subtasks

- [ ] Document the four decisions and what the switch renders
- [ ] Document the missing-value and invalid-value results
- [ ] Document turning the switch off and what the adopter provides
- [ ] Document the committed queue policy and who holds the queue
- [ ] Record the guide fingerprint and the Coverage Review

## Acceptance Criteria

- [ ] The user guide names each of the four decision ids.
- [ ] The user guide says that the protocol also renders the committed queue policy, that the adopter's user and Coordinator hold the queue and its board, and that Roundfix enforces none of it.
- [ ] The skill-coverage map is current for the edited guide and the docs contract test passes.
- [ ] No file under `.agents/skills/` or `skills/` changes.

## Context

- instruction: `docs/specs/0452-the-baseline-states-the-praetor-protocol/_prd.md`
- interface: `docs/user-guide/commands/baseline.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`

## Consumers

- The Behavior Surface record and the skill-coverage map — consumers: `./internal/docscontract`

## Verification

- `for d in coordination.enabled coordination.destination coordination.user coordination.inbox_watch; do grep -qF -- "$d" docs/user-guide/commands/baseline.md || { printf 'missing decision in guide: %s\n' "$d" >&2; exit 1; }; done; tr -s '[:space:]' ' ' < docs/user-guide/commands/baseline.md | grep -qiF -- 'committed queue policy' || { printf 'missing phrase in %s: %s\n' docs/user-guide/commands/baseline.md 'committed queue policy' >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v -tags docscontract ./internal/docscontract -run '^(TestTheSkillCoverageMapIsCurrent)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestTheSkillCoverageMapIsCurrent; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Core Features 17 and 28; User Story 1; `## Skills`
- `_techspec.md` → Build Order 4; Testing Approach → User guide; API Contracts 1, 2, 3 and 4; Risks & Considerations → Skill coverage, Turning off leaves files
- ADR-0497
