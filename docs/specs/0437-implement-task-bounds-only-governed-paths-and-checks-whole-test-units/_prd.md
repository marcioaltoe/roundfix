---
spec: 0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units
status: active
created: 2026-12-09
surfaces: [docs]
type: fix
---

# implement-task bounds only Governed Paths and checks whole test units

The `implement-task` skill contradicts the Spec routing guide. It calls a tooling Task's exact bounded file list the mutation allowlist of every path the Task changes, while `docs/agents/spec-routing.md` and the Daemon bound only Governed Paths with it: "An ordinary path a Task changes without declaring it is not refused: the Daemon records it in the Task file under `## Recorded paths`, and the QA gate discloses it." Agents that followed the skill stopped Runs of Specs 0431 and 0432 with `Decision needed`, and a second Run of the same plan read it the other way and finished. The same skill lets a Daemon-assigned Agent close its handback on focused checks it filters by test name; in Spec 0432 such a filter skipped the test the declared Verification then failed, and the repair turn did not rerun the failing package. After this Spec the skill bounds only Governed Paths with the grant, and the Agent hands back only after running each touched test unit whole.

## Sources

The Spec adopts three open Backlog Entries, which share one context, the `implement-task` skill's rules for a Daemon-assigned Task:

- `references/2026-12-08-implement-task-reads-the-tooling-allowlist-as-the-task-scope.md`: Spec 0431, Run 2, stopped at task_01.
- `references/2026-12-09-implement-task-refuses-the-ordinary-paths-of-a-tooling-task.md`: Spec 0432, Run `run_20261209T034231Z_ddb3d3a3603e8868`, stopped at task_01.
- `references/2026-12-09-a-task-agent-focused-check-misses-tests-its-name-filter-does-not-match.md`: Spec 0432, Run `run_20261209T043341Z_137185afcd368e99`, task_06 failed its Verification twice.

The `write-tasks` skill's Project Constraint preflight, item 6, states the same exact-list rule for the author ("The Task may change only those paths plus its own Task file"), so the Spec corrects it with the skill that reads it. No other open Backlog Entry or Finding shares the context.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the Spec changes skill text and one contract test; no endpoint, credential or network call is added. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0470 is this Spec's decision; the skill takes the reading of ADR-0130 and ADR-0166 for Governed and Recorded Paths, and keeps ADR-0057 and ADR-0257: the Agent never runs the declared Verification and the Daemon is the only full gate in a Run; the repository Verification still runs at each settlement, ADR-0342: "Every Task settles on the repository Verification". ADR-0038, ADR-0160, ADR-0170, ADR-0182, ADR-0176, ADR-0179, ADR-0258, ADR-0317, ADR-0346 and ADR-0453 are listed only to record why they do not apply. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: two owned skills, which are plugin declarations, and one historically bounded test file. express maintainer authorization: granted 2026-12-09 in the maintainer's decision 01a25a68, quoted in the operative record. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units/_authorization.md`; bounded files: `.agents/skills/implement-task/SKILL.md`, `skills/implement-task/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`, `skills/baseline_skill_contract_test.go`. Mutation allowlist: the bounded files above are the exact list for Governed Paths only; as the Spec routing guide states, "An ordinary path a Task changes without declaring it is not refused", so the tooling Task of this Spec also changes the ordinary paths its requirements name, which the Daemon records under `## Recorded paths`, and stops only before a Governed Path outside the grant.

## Goals

- A tooling Task changes the ordinary paths its requirements name and stops only before a Governed Path outside its grant.
- A Daemon-assigned Agent hands back only after each test unit its change touches, or whose tests pin a value it moves, ran whole.

## Core Features

1. The `implement-task` preflight defines a tooling Task as one whose paths include a Governed Path, says that a Task whose paths include none is not a tooling Task, and calls the exact bounded list the Governed Path grant, which bounds Governed Path mutations only.
2. The skill compares the grant before each Governed Path mutation, and asks for a revised Spec only for a Governed Path the grant does not list; ordinary paths the requirements name change freely, and the Daemon records an undeclared one under `## Recorded paths`.
3. The changed-file postflight fails the Task, with `status: failed`, only on a newly changed Governed Path outside the grant; the assigned Task file and ordinary paths pass.
4. The Daemon-assigned handoff never edits `_tasks.md` or another Task file and never changes a Governed Path outside the grant.
5. Before handing back, the Agent runs each touched test unit, and each unit whose tests pin a value the change moves, whole and without a test-name filter, and records each unit and its outcome in `## Result`; a filter may speed the loop but never closes it. The Agent still runs no declared Verification command, no repository Verification and not the full suite.
6. In the Verification Feedback repair turn, the Agent reruns whole the test unit of each failed command before handing back.
7. The wording is language-neutral: a Go package, or the unit the repository's test runner runs whole, such as a test file.
8. The `write-tasks` preflight copies the grant into a tooling Task as the bound of its Governed Path changes, not of every path.

## Non-Goals / Out of Scope

- The Daemon's Go code and prompts, `docs/agents/spec-routing.md`, the qa-gate skill and the Roundfix skill.
- The TechSpecs of Specs 0432 to 0434, which keep their emendation sentence in the Tooling authority row.
- A new term in `CONTEXT.md`, a release.

## Success Metrics

1. Success Metric: both copies of the `implement-task` skill hold the Governed Path rule of Core Features 1 to 4 and no longer hold "those exact paths plus the assigned Task file itself" or "Every newly changed path must be either one exact authorized path", and the two copies are byte-identical.
2. Success Metric: both copies hold the whole-unit rule of Core Features 5 to 7.
3. Success Metric: both copies of the `write-tasks` skill no longer hold "The Task may change only those paths plus its own Task file" and hold the Governed Path bound of Core Feature 8.
4. Success Metric: the contract tests `TestProjectConstraintImplementationGate`, `TestToolingAuthorizationJourney`, `TestLegacySpecConstraintExemption` and `TestEveryOwnedSkillVersionIsRecorded` pass, and the first two pin the new wording.
5. Success Metric, outside evidence: the new wording agrees with code this Spec does not change. At the Delivery Base, `TestTaskCommitRecordsAnUndeclaredTestFile`, `TestTaskCommitNeverRecordsAGovernedPath` and `TestSettlementChecksSkipGrantReadsForOrdinaryPaths` of `internal/daemon` pass, and the name filter recorded in the adopted entry of 2026-12-09, `Test(ProfilesShow|ProfilesValidate|Doctor|Characterization|Setup)`, does not list `TestRunDoctorProfileReadinessReportsLegacyAdapterThroughEffectiveProfile` of `internal/cli`, which the whole package lists.

## Acceptance evidence

Success Metric 5 rests on code this Spec did not build: the Daemon's settlement and recording tests and the test list of `internal/cli` at the Delivery Base, and on the command recorded by Run `run_20261209T043341Z_137185afcd368e99` in the adopted Backlog Entry of 2026-12-09.

## Glossary

None.

## Decisions

Autonomous route: no person present; decisions taken from the Supervisor's brief of 2026-12-09 for Spec 0437 and the maintainer's decision `01a25a68` (ai-memory message `01a25a68-85fa-7ca0-bb7e-e759c042b055`, answering request `01a258ea`), quoted in `_authorization.md`.

The decisions of that brief:

1. The grant of a tooling Task bounds its Governed Path mutations only; a Task whose paths include no Governed Path is not a tooling Task. See ADR-0470.
2. Before handback the Agent runs each touched test unit whole, without a name filter, and still never the declared Verification, the repository Verification or the full suite; the repair turn reruns the whole unit of each failed command. See ADR-0470.
3. The wording stays language-neutral, because the skill ships to adopters of every stack.
4. The `write-tasks` preflight item 6, which states the same exact-list rule, is corrected in the same Task.
5. One implementation Task and the QA gate; the Spec queues after Spec 0436; no release.

## Open Questions

None.
