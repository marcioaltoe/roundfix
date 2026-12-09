---
spec: 0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units
prd: _prd.md
created: 2026-12-09
---

# implement-task bounds only Governed Paths and checks whole test units — Technical Spec

## Executive Summary

The fix is text: six passages of the `implement-task` skill, one item of the `write-tasks` skill's preflight, the phrases that `skills/baseline_skill_contract_test.go` pins in them, the two version raises and the owned-skill version record. No Go code outside that test changes, and the Daemon already behaves as the new text says: it audits a Task commit only against its Governed Paths and records an undeclared ordinary path under `## Recorded paths` (ADR-0130, ADR-0166). The main trade-off is the cost of the handback check: a Daemon-assigned Agent now runs each touched test unit whole before it hands back, which is slower than a name-filtered run, and buys a handback that no longer skips the test the declared Verification is about to fail. The Agent still runs neither the declared Verification nor the repository Verification, so the Daemon stays the only full gate in a Run (ADR-0257).

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the Spec changes skill text and one contract test; no endpoint, credential or network call is added. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0470 is this Spec's decision; the skill takes the reading of ADR-0130 and ADR-0166 for Governed and Recorded Paths, and keeps ADR-0057 and ADR-0257: the Agent never runs the declared Verification and the Daemon is the only full gate in a Run; the repository Verification still runs at each settlement, ADR-0342: "Every Task settles on the repository Verification". ADR-0038, ADR-0160, ADR-0170, ADR-0182, ADR-0176, ADR-0179, ADR-0258, ADR-0317, ADR-0346 and ADR-0453 are listed only to record why they do not apply. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: two owned skills, which are plugin declarations, and one historically bounded test file. express maintainer authorization: granted 2026-12-09 in the maintainer's decision 01a25a68, quoted in the operative record. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units/_authorization.md`; bounded files: `.agents/skills/implement-task/SKILL.md`, `skills/implement-task/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`, `skills/baseline_skill_contract_test.go`. Mutation allowlist: the bounded files above are the exact list for Governed Paths only; as the Spec routing guide states, "An ordinary path a Task changes without declaring it is not refused", so the tooling Task of this Spec also changes the ordinary paths its requirements name, which the Daemon records under `## Recorded paths`, and stops only before a Governed Path outside the grant. This Spec's own Run reads the skill text it replaces, so the sentence is needed here as in Specs 0432 to 0434; it is delivered before them (decision 01a25a79 of 2026-12-09 08:04 BRT), so their retries read the corrected skill.

## System Architecture

Every component exists; none is added.

| Component | Where | Change |
| --- | --- | --- |
| Task execution skill | `.agents/skills/implement-task/SKILL.md`, canonical, and `skills/implement-task/SKILL.md`, its mirror from `make skills-sync` | Execution modes, preflight items 3 and 4, section 3, the postflight of section 4, section 7 items 2 and 3, and one anti-pattern (API Contracts 1 to 6) |
| Task Graph skill | `.agents/skills/write-tasks/SKILL.md` and `skills/write-tasks/SKILL.md` | Preflight item 6 (API Contract 7) |
| Skill contract tests | `TestProjectConstraintImplementationGate` and the `execution contract` subtest of `TestToolingAuthorizationJourney`, `skills/baseline_skill_contract_test.go` | The pinned phrases (API Contract 8) |
| Owned skill version record | `skills/testdata/owned-skill-versions.json` | One new version for each of the two skills, written by `-record-skill-versions` |

The `implement-task` skill ships to adopters of every stack: the Go, TypeScript, Rust, Python and Go-CLI-with-Bun setups of `internal/baseline/assets/setups/` name it with source `roundfix`, so the new text names a Go package only as one example of a test unit. No Baseline module states the exact-list rule; `docs/agents/spec-routing.md` already states the reading this Spec takes, and `docs/agents/agent-instructions.md` already says that a Daemon-assigned turn runs "focused tests of the changed packages and neither selected command". The Daemon's Task prompt (`taskExecutionInvariants`, `internal/agent/spec_prompt.go`) and its Verification Feedback prompt (`internal/agent/agent.go`) say "Run focused implementation checks while working when useful" and "Do not rerun commands from the Task's declared ## Verification section"; both agree with the new text and stay as they are.

## Implementation Design

### Interfaces

None. No Go signature changes.

### Data Models

None. The owned skill version record keeps its schema; it gains one entry for each skill.

### API Contracts

The contracts are the new skill text. Each item gives the text that replaces the passage it names, wrapped as the skill wraps its prose; the wrapping may differ, the words may not.

1. API Contract: `implement-task`, `## Execution modes`, the second and third bullets.

```text
- In a Roundfix Daemon-assigned turn, the Daemon is the sole Task-status
  writer. The Agent must not edit status, run the declared `## Verification`
  commands, claim a terminal verdict, or commit. It runs focused checks while
  working and, before it hands back, runs whole each test unit that section 7
  names. It records implementation and focused-check evidence in `## Result`
  and hands back implementation-ready work. The Daemon then runs the complete
  declared Verification verbatim before settlement.
- A Daemon Verification command failure releases Verification Capacity before
  one Verification Feedback repair turn in the same Agent Session. The Agent
  repairs the implementation, reruns whole the test unit of each failed
  command, such as the package or the test file that holds the failing test,
  updates `## Result`, and hands back again without running declared
  Verification or settling status.
```

2. API Contract: `implement-task`, `## 1. Load`, preflight items 3 and 4.

```text
3. Determine whether the assigned Task creates, edits, renames, moves, or
   deletes a Governed Path: repository-tooling configuration, scripts, ignore
   files, plugin declarations, or version pins, or a path an earlier
   authorization bounded. Only such a Task is a tooling Task. A Task whose
   paths include no Governed Path is not a tooling Task, even when the Spec's
   authorization record lists Governed Paths for its other Tasks. Tooling
   authorization is not implied by Task assignment, setup approval, or a
   generic implementation request.
4. Before a tooling Task can start, require express maintainer authorization
   and an exact bounded repository-relative file list in the PRD and every
   present TechSpec. That list is the Governed Path grant: it bounds Governed
   Path mutations only. The ordinary paths the Task's requirements name, such
   as sources, tests, guides and records, are outside it: change them as the
   Task asks, and in a Run the Daemon records an undeclared one in the Task
   file under `## Recorded paths`. Missing or conflicting authorization leaves
   the Task pending and stops execution.
```

3. API Contract: `implement-task`, `## 3. Implement`, the last bullet.

```text
- For an authorized tooling Task, compare the target path with the Governed
  Path grant before every Governed Path mutation. Never edit `_tasks.md` or
  any other Task file. If a Governed Path the work needs is absent from the
  grant, or you cannot tell whether a path the grant does not list is
  governed, stop and request a revised Spec instead of widening the list. An
  ordinary path never needs one.
```

4. API Contract: `implement-task`, `## 4. Standalone verify — the gate`, the postflight paragraph.

```text
For every authorized tooling Task, run a changed-file postflight after the last
edit. Compare the captured baseline with `git status --short` and
`git diff --name-only`, accounting for staged, unstaged, and untracked paths.
Every newly changed Governed Path must be one exact authorized path; the
assigned Task file and the ordinary paths pass. If a Governed Path outside the
grant appears, make no further mutation, set `status: failed`, record the
out-of-grant Governed Paths in `## Result`, and leave the worktree intact for
recovery.
```

5. API Contract: `implement-task`, `## 7. Daemon-assigned handoff`, items 2 and 3.

```text
2. Implement only the assigned slice. Never edit `_tasks.md` or another Task
   file, and never change a Governed Path outside an authorized tooling grant.
   Change the ordinary paths the Task's requirements name; the Daemon records
   an undeclared one under `## Recorded paths`.
3. Run focused checks while working when useful. Before handing back, run each
   test unit the change touches whole, and each test unit whose tests pin a
   text, name or value the change moves, which a search of the tests finds. A
   test unit is what the repository's test runner runs whole: a Go package,
   such as `go test ./internal/cli` with no `-run` filter, or a test file for a
   runner that takes files. A test-name filter may speed the loop but never
   closes it: the last run of each such unit before handback selects every
   test in it. Record each unit and its outcome in `## Result`. Do not run any
   command from the Task's `## Verification` section, the repository's
   selected Verification, its incremental Verification, or the full test
   suite: the Daemon runs the declared Verification and the repository
   Verification at settlement.
```

6. API Contract: `implement-task`, `## Anti-patterns`, a new last item.

```text
- In a Daemon-assigned turn, handing back on a test-name-filtered run, or on
  the run before the last edit, instead of the whole test units of section 7.
```

7. API Contract: `write-tasks`, `### Project Constraint preflight`, item 6.

```text
6. Copy the bounded file list into each authorized tooling Task's scope and
   acceptance criteria. The list bounds Governed Path changes only: the Task
   also changes the ordinary paths its requirements name, which its Context
   declares and the Daemon records when it does not. Split any work whose
   Governed Paths need a different boundary.
```

8. API Contract: the pinned phrases. `TestProjectConstraintImplementationGate` requires, in the canonical `implement-task` skill: `Project Constraint preflight`; ``before changing the Task status to `in_progress` ``; `Tooling authorization is not implied by Task assignment`; `exact bounded repository-relative file list`; `it bounds Governed Path mutations only`; `A Task whose paths include no Governed Path is not a tooling Task`; `capture the pre-existing changed paths`; `before every Governed Path mutation`; `changed-file postflight`; ``git status --short` and `git diff --name-only` ``; `Every newly changed Governed Path`; ``set `status: failed` ``; ``Never edit `_tasks.md` or any other Task file``; `Before handing back, run each test unit`; `never closes it`; `reruns whole the test unit of each failed command`. The `execution contract` subtest of `TestToolingAuthorizationJourney` requires `Governed Path grant`, `before every Governed Path mutation`, `Every newly changed Governed Path` and ``set `status: failed` ``. The phrases `assigned Task file itself`, `mutation allowlist` and `Every newly changed path` leave both lists. No other test function and no other assertion of the file changes, and no test function is added, removed or renamed.

Invariants:

```text
1. Every invariant the old phrases protected keeps a pinned phrase: the preflight before status changes, the bounded list, the pre-existing changed paths, the check before each Governed Path mutation, the postflight, the failed status, and the ban on editing _tasks.md and other Task files.
2. The two copies of each skill are byte-identical (make skills-sync).
3. Each skill's two version keys hold the same new version, the next patch version above the one at the Task's base; implement-task goes from 0.0.8 to 0.0.9.
4. No Go file other than skills/baseline_skill_contract_test.go changes, so docs/references/coverage-record.json and docs/references/behavior-surfaces.json stay untouched.
5. Text outside the passages of API Contracts 1 to 7 keeps its bytes in both skills.
```

### Surface Transcripts

None. No command gains or loses a flag, an output line or an exit code; the change is skill text an Agent reads.

## Coverage Map

- Goal 1 (a tooling Task changes its ordinary paths and stops only before a Governed Path outside its grant) → Task execution skill (API Contracts 2 to 5), Task Graph skill (API Contract 7).
- Goal 2 (handback after whole test units) → Task execution skill (API Contracts 1, 5 and 6).
- Core Feature 1 → API Contract 2.
- Core Feature 2 → API Contracts 2 and 3.
- Core Feature 3 → API Contract 4.
- Core Feature 4 → API Contract 5, item 2.
- Core Feature 5 → API Contract 5, item 3, and API Contracts 1 and 6.
- Core Feature 6 → API Contract 1.
- Core Feature 7 → API Contract 5, item 3.
- Core Feature 8 → API Contract 7.
- Success Metric 1 → Task execution skill (API Contracts 2 to 5, invariants 2 and 5).
- Success Metric 2 → Task execution skill (API Contracts 1, 5 and 6, invariants 2 and 5).
- Success Metric 3 → Task Graph skill (API Contract 7, invariants 2 and 5).
- Success Metric 4 → Skill contract tests (API Contract 8), Owned skill version record (invariant 3).
- Success Metric 5 → none of this Spec's components: the QA gate runs code at the Delivery Base that the Spec does not change.

Deviations from the PRD: None.

## Absence Evidence

None. No component is new: the six passages, the preflight item, the two contract tests and the version record exist, and each changes in place. The searches that bounded the change are `grep -rn -e "mutation allowlist" -e "exact paths plus" -e "authorized tooling allowlist" -e "packages the change touches" -e "plus its own Task file" .agents/skills docs/agents internal/baseline/assets/modules docs/adr CONTEXT.md`, which found the passages of `implement-task` and item 6 of `write-tasks` and nothing else, and `grep -rn "focused" docs/adr docs/agents CONTEXT.md`, which found ADR-0057, ADR-0257, one ADR on Verification Capacity, the incremental-Verification clause of `docs/agents/agent-instructions.md` and the Incremental Verification entry of `CONTEXT.md`; each says the Agent runs focused tests of the changed packages, which the new text keeps.

## ADR Alternatives

- ADR-0470: the design takes its decision and none of the alternatives it rejected: no grant is widened to ordinary paths, the Agent does not run the declared Verification, and the test unit is not left to the Agent's judgment.
- ADR-0130: the design keeps its decision: the grant judges Governed Paths only, and an ordinary file beside an authorized one no longer fails the Task in the skill either.
- ADR-0166: the design keeps its decision: an undeclared ordinary path is recorded and disclosed, never refused, and a Governed Path is never recorded.
- ADR-0057: the design keeps its decision: the Agent does not run the declared Verification or claim a terminal status; its focused-check evidence now names whole test units.
- ADR-0257: the design keeps its decision and does not take the alternative of an Agent-run full gate: the Agent runs focused tests of the units it changed, now whole, and never the selected commands.
- ADR-0038: not applicable — the number of Verification repair turns is unchanged; the Spec changes only what the Agent runs inside the one turn.
- ADR-0342: the design keeps its decision: every Task still settles on the repository Verification, which the Agent never runs.
- ADR-0160: not applicable — no precondition repair and no red repository gate are involved.
- ADR-0170: not applicable — Task Carry-Forward is unchanged.
- ADR-0182: not applicable — the Settlement Checks are unchanged.
- ADR-0176: not applicable — no citation check changes.
- ADR-0179: not applicable — this Spec's grant lists paths, and the reading of an empty `paths` list is unchanged.
- ADR-0258: not applicable — the QA rerun classes are unchanged.
- ADR-0317: not applicable — no Result Status Note rule changes.
- ADR-0346: not applicable — the skill-dispatch section of the skill is unchanged.
- ADR-0453: not applicable — no time rule changes.

## Integration Points

None.

## Testing Approach

The existing seam serves: `testWorkflowProjectConstraintContract` in `skills/baseline_skill_contract_test.go` reads the canonical skill, refuses a mirror that differs from it, requires each pinned phrase and proves that removing each phrase is noticed. The Task changes only the lists it is given. `TestEveryOwnedSkillVersionIsRecorded` proves the version raise against the record, and `TestLegacySpecConstraintExemption` keeps the legacy-Spec phrases of both skills. Before the change the Task Agent runs the two contract tests with the new lists and records that they fail on the old text.

## Build Order

1. The two skills say what the routing guide says: the passages of API Contracts 1 to 7 in the canonical copies, `make skills-sync`, the version raise of each skill, the record by `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, and the pinned phrases of API Contract 8.
2. The QA gate: the new wording in both copies of both skills, the contract tests, the outside-evidence row and the byte invariants (depends on: 1).

The Spec runs first, before Specs 0432 to 0436, by the maintainer's decision of 2026-12-09 08:04 BRT (01a25a79), and `_tasks.md` names no `requires`. Specs 0434 and 0436 also change the `write-tasks` skill and the owned skill version record; they rebase on this Spec's change when they settle.

## Risks & Considerations

- An Agent cannot always tell whether a path is governed. The text names the kinds of the tooling-authority clause and paths an earlier authorization bounded, and when the Agent cannot tell for a path the grant does not list, it stops as before; only ordinary paths it can tell apart move.
- A whole test unit can be slow, such as `internal/cli` or `internal/daemon` in this repository. It runs once before handback, and the Task's Verification usually runs the same package at settlement; a failed settlement costs a repair turn and a second Verification, which is more.
- A Verification command that is itself a whole-package run looks like the focused check. The text allows the whole-unit run and still forbids running the declared command; the Agent runs the unit, not the command line.
- The QA gate of this Spec runs on the skill text it replaces, as the Run does; the Tooling authority row carries the emendation sentence for that reason.

## Glossary

None.

## Decisions

- The grant bounds Governed Path mutations only, and a Task whose paths include no Governed Path is not a tooling Task. See ADR-0470.
- A Daemon-assigned Agent hands back after whole test units and never the declared Verification; the repair turn reruns the whole unit of each failed command. See ADR-0470.
- The test unit is named by example, a Go package or a test file, because the skill ships to adopters of every stack.
- The `write-tasks` preflight item 6 changes with the skill that reads it; the Daemon's prompts, the Roundfix skill and the qa-gate skill stay as they are, because none states the exact-list rule or a filtered check.
- The pinned phrases change in the two existing tests; no test function is added, so the coverage record stays untouched.
