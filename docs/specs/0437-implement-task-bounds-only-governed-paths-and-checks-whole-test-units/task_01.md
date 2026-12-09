---
task: task_01
spec: 0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units
status: completed
type: docs
complexity: medium
---

# Task 01: The Task skills bound only Governed Paths and hand back after whole test units

## Overview

The `implement-task` skill stops reading a tooling grant as the bound of every path a Task changes, and stops letting a Daemon-assigned Agent close its handback on a name-filtered test run. The `write-tasks` preflight stops stating the same exact-list rule to the author. The contract tests pin the new phrases, and both skills get a new version in the owned skill version record.

## Requirements

1. MUST answer the three adopted Backlog Entries: `references/2026-12-08-implement-task-reads-the-tooling-allowlist-as-the-task-scope.md` of 2026-12-08, `references/2026-12-09-implement-task-refuses-the-ordinary-paths-of-a-tooling-task.md` of 2026-12-09 and `references/2026-12-09-a-task-agent-focused-check-misses-tests-its-name-filter-does-not-match.md` of 2026-12-09.
2. MUST replace, in the canonical `implement-task` skill under `.agents/skills/`, the passages that the TechSpec's API Contracts 1 to 6 name with the words those contracts give, and keep the bytes of every other line of the skill (invariant 5).
3. MUST replace, in the canonical `write-tasks` skill under `.agents/skills/`, preflight item 6 with the words of API Contract 7, and keep the bytes of every other line of that skill.
4. MUST raise the two `version` keys of each of the two skills to the next patch version above the one at this Task's base, the same value in both keys; for `implement-task` that is `0.0.9`.
5. MUST run `make skills-sync` so the mirrors under `skills/` are byte-identical to the canonical copies, and then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, and keep the bytes each command writes; neither output is written by hand.
6. MUST change, in `skills/baseline_skill_contract_test.go`, only the phrase lists of `TestProjectConstraintImplementationGate` and of the `execution contract` subtest of `TestToolingAuthorizationJourney`, to the lists of API Contract 8. No test function is added, removed or renamed, and no other assertion of the file changes.
7. MUST, before editing the skill text, run the two contract tests with the new phrase lists against the old skill text and record in `## Result` that both fail, naming the missing phrases.
8. MUST NOT change a Governed Path other than these paths of the Spec's `_authorization.md`: `.agents/skills/implement-task/SKILL.md`, `skills/implement-task/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md` and `skills/baseline_skill_contract_test.go`. That list bounds the Governed Paths and no other path; this Task also changes the ordinary path its Context declares, `skills/testdata/owned-skill-versions.json`, which is not a Governed Path.
9. MUST NOT change any Go file other than `skills/baseline_skill_contract_test.go`, the Daemon's prompts, `docs/agents/spec-routing.md`, the Roundfix skill or the qa-gate skill.

## Subtasks

- [ ] Pin the new phrases and record that the contract tests fail on the old text.
- [ ] Rewrite the six passages of `implement-task` and item 6 of the `write-tasks` preflight.
- [ ] Raise both versions, sync the mirrors and record the versions.
- [ ] Run the `./skills` contract tests whole.

## Acceptance Criteria

- [ ] Both copies of `implement-task` say that the grant bounds Governed Path mutations only, that a Task whose paths include no Governed Path is not a tooling Task, and that the postflight fails only on a Governed Path outside the grant; neither holds "those exact paths plus the assigned Task file itself".
- [ ] Both copies say that the Agent runs each touched test unit whole before handback, that a name filter never closes it, and that the repair turn reruns the whole unit of each failed command.
- [ ] Both copies of `write-tasks` say that the list bounds Governed Path changes only, and neither holds "The Task may change only those paths plus its own Task file".
- [ ] `TestProjectConstraintImplementationGate`, `TestToolingAuthorizationJourney`, `TestLegacySpecConstraintExemption` and `TestEveryOwnedSkillVersionIsRecorded` pass, and the first two pin the new phrases.

## Context

- instruction: `docs/agents/spec-routing.md`
- instruction: `internal/speccheck/governed.go`
- instruction: `docs/adr/0470-a-tooling-grant-bounds-only-governed-paths-and-a-task-agent-hands-back-after-whole-test-units.md`
- interface: `.agents/skills/implement-task/SKILL.md`
- interface: `skills/implement-task/SKILL.md`
- interface: `.agents/skills/write-tasks/SKILL.md`
- interface: `skills/write-tasks/SKILL.md`
- interface: `skills/baseline_skill_contract_test.go`
- interface: `skills/testdata/owned-skill-versions.json`

## Consumers

- The text of the `implement-task` and `write-tasks` skills and the owned skill version record — consumers: `./skills`

## Verification

- `cmp .agents/skills/implement-task/SKILL.md skills/implement-task/SKILL.md || exit 1; tr -s '[:space:]' ' ' < skills/implement-task/SKILL.md | grep -qF -- "it bounds Governed Path mutations only" || { printf 'missing phrase in %s: %s\n' skills/implement-task/SKILL.md "it bounds Governed Path mutations only" >&2; exit 1; }; tr -s '[:space:]' ' ' < skills/implement-task/SKILL.md | grep -qF -- "A Task whose paths include no Governed Path is not a tooling Task" || { printf 'missing phrase in %s: %s\n' skills/implement-task/SKILL.md "A Task whose paths include no Governed Path is not a tooling Task" >&2; exit 1; }; tr -s '[:space:]' ' ' < skills/implement-task/SKILL.md | grep -qF -- "Every newly changed Governed Path" || { printf 'missing phrase in %s: %s\n' skills/implement-task/SKILL.md "Every newly changed Governed Path" >&2; exit 1; }; tr -s '[:space:]' ' ' < skills/implement-task/SKILL.md | grep -qF -- "never closes it" || { printf 'missing phrase in %s: %s\n' skills/implement-task/SKILL.md "never closes it" >&2; exit 1; }; tr -s '[:space:]' ' ' < skills/implement-task/SKILL.md | grep -qF -- "reruns whole the test unit of each failed command" || { printf 'missing phrase in %s: %s\n' skills/implement-task/SKILL.md "reruns whole the test unit of each failed command" >&2; exit 1; }; grep -qE '^version: 0[.]0[.]9$' skills/implement-task/SKILL.md` — expected: exit 0.
- `cmp .agents/skills/write-tasks/SKILL.md skills/write-tasks/SKILL.md || exit 1; ! tr -s '[:space:]' ' ' < skills/implement-task/SKILL.md | grep -qF -- "those exact paths plus the assigned Task file itself" || { printf 'old phrase in %s: %s\n' skills/implement-task/SKILL.md "those exact paths plus the assigned Task file itself" >&2; exit 1; }; ! tr -s '[:space:]' ' ' < skills/implement-task/SKILL.md | grep -qF -- "Every newly changed path must be either one exact authorized path" || { printf 'old phrase in %s: %s\n' skills/implement-task/SKILL.md "Every newly changed path must be either one exact authorized path" >&2; exit 1; }; ! tr -s '[:space:]' ' ' < skills/write-tasks/SKILL.md | grep -qF -- "The Task may change only those paths plus its own Task file" || { printf 'old phrase in %s: %s\n' skills/write-tasks/SKILL.md "The Task may change only those paths plus its own Task file" >&2; exit 1; }; tr -s '[:space:]' ' ' < skills/write-tasks/SKILL.md | grep -qF -- "The list bounds Governed Path changes only" || { printf 'missing phrase in %s: %s\n' skills/write-tasks/SKILL.md "The list bounds Governed Path changes only" >&2; exit 1; }` — expected: exit 0.
- `grep -qF '"Every newly changed Governed Path"' skills/baseline_skill_contract_test.go || exit 1; f="$(mktemp)"; go test -count=1 -v ./skills -run '^(TestProjectConstraintImplementationGate|TestToolingAuthorizationJourney|TestLegacySpecConstraintExemption|TestEveryOwnedSkillVersionIsRecorded)$' > "$f" 2>&1; s=$?; cat "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestProjectConstraintImplementationGate " "$f" && grep -q -- "--- PASS: TestToolingAuthorizationJourney " "$f" && grep -q -- "--- PASS: TestLegacySpecConstraintExemption " "$f" && grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f"` — expected: exit 0.

## References

- `_prd.md` → Goals, Core Features 1-8, Success Metrics 1-4.
- `_techspec.md` → API Contracts 1-8, invariants 1-5, Testing Approach, Build Order 1.
- `references/2026-12-08-implement-task-reads-the-tooling-allowlist-as-the-task-scope.md`, `references/2026-12-09-implement-task-refuses-the-ordinary-paths-of-a-tooling-task.md`, `references/2026-12-09-a-task-agent-focused-check-misses-tests-its-name-filter-does-not-match.md`.
- ADR-0470, ADR-0130, ADR-0166, ADR-0057, ADR-0257.

## Result

Skills loaded: implement-task, golang-testing, testing-boss, evidence-gate

- Grant bounds: both canonical skills now use the specified Governed Path language; `make skills-sync` generated their mirrors. The whole `skills` package check passed.
- Whole test units: the implementation skill now requires whole units before handback and on repair; the whole `skills` package check passed.
- Task authoring: the preflight now bounds Governed Paths only; the synchronized mirror and whole `skills` package check passed.
- Contract and version evidence: before editing skill text, `go test ./skills -run '^(TestProjectConstraintImplementationGate|TestToolingAuthorizationJourney)$' -count=1` failed both tests. Missing phrases were `it bounds Governed Path mutations only`, `A Task whose paths include no Governed Path is not a tooling Task`, `Governed Path grant`, `before every Governed Path mutation`, `Every newly changed Governed Path`, `Before handing back, run each test unit`, `never closes it`, and `reruns whole the test unit of each failed command`. After the changes, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` passed and generated the record, and `go test ./skills -count=1` passed the entire package, including all four named contract tests.
