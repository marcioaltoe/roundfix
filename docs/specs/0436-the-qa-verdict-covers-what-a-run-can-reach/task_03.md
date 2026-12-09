---
task: task_03
spec: 0436-the-qa-verdict-covers-what-a-run-can-reach
status: pending
type: backend
complexity: high
---

# Task 03: The Daemon writes the Machine Fact Rows and checks the QA Environment Profile

## Overview

Before the QA Agent Session opens, the Daemon writes two Machine Fact Rows into the seeded QA Report, the governed-path audit over every Task commit of the Spec and the Agent Selections of every Task read from the Run that completed it, and seals them in the report's front matter; a report whose rows were changed or removed settles nothing. A repository may declare a QA Environment Profile in Project Config; the Daemon checks it after the mechanical stage and, when an entry is missing, opens no Agent Session, writes no report, settles the QA Task `failed` and the Delivery Queue parks the item in the environment Park Class naming what is missing.

## Requirements

1. MUST make the mechanical stage return the two Machine Fact Rows of the TechSpec's API Contract 4, with `MechanicalRequest` gaining `AgentSelections` and `AgentSelectionsError` and `MechanicalResult` gaining `MachineFacts`; the governed-path audit covers every Task commit between the Delivery Base and the head, those of earlier Runs included, and runs with an empty bounded set when the Spec has no authorization record. The stage keeps the `tooling authorization` skip only when the request holds neither an authorization record nor a Task commit, so the characterization test of the Project Constraints, a Governed Path outside this Spec's grant, keeps its bytes (Delegated Decision of 2026-12-09: How does the mechanical stage audit a Spec with no authorization record without changing a Governed Path outside the grant?). The cases of `internal/speccheck/mechanical_test.go` that assert the retired skip are edited in place.
2. MUST add the store query `CompletedTaskRuns`, which names the Run that completed each Task of a Spec; the Daemon reads the selection of each Task as the last attempt that did not fail in that Run, names a Task no Run of the store completed `outside a Run`, prints an empty effort as `-`, leaves the QA Task out, and passes the selections to the stage in its request so the stage stays hermetic.
3. MUST seed the QA Report with `M1` and `M2` first in its Results table and `machine_fact_rows: sha256:<hex>` in its front matter, computed by `spec.MachineFactSeal` over the trimmed cells; the shared rule refuses a report whose Machine Fact Rows do not hash to the seal or that holds one without the other, with the message of API Contract 3; Daemon settlement also requires the seal to equal the value it seeded. A Machine Fact Row is written on every pass and never carried: its disposition is `re-run (always observed: Machine Fact Row)`, and the carry, the evidence snapshot and the import read `M1` and `M2` without error. A blocked Machine Fact Row counts among the seeded environment-blocked rows. A fact that fails stops the gate before the Agent, as today. The seal survives the repository's format step over `qa/`.
4. MUST read the optional `qa.environment` section of Project Config with the refusals and the default of API Contract 6, each naming its key, and check it in the Daemon through the `QAEnvironmentCheck` seam after the mechanical stage and the repository Verification and before seeding, as API Contract 7 states, reading the session's environment through the same function that builds it; the check prints names and never a variable's value (invariant 6), and creates no directory.
5. MUST, with an entry missing, write no QA Report, open no Agent Session, publish the `daemon.qa` event with `phase: environment_profile`, and settle the QA Task `failed` with the reason of API Contract 8; the Delivery Queue parks the item with the blocker `qa-environment-profile: <entries>` in the environment Park Class with the line and next action of API Contract 8, which do not offer the QA Archive Override; a Run outside the queue prints the reason and ends unresolved; the Delivery Retry keeps the completed Tasks and repeats the check. `TestDeliverParksAnUnmetQAEnvironmentProfile` asserts the whole `Park:` line through `cli.Run`. The next action of `qa-environment-partial` keeps its text and gains the clause API Contract 8 names.
6. MUST state in the qa-gate skill, under a heading of its own, that the Agent keeps the Machine Fact Rows as written and answers a QA Requirement about a Task's runtime or model from the row, and keep the command audit of Task commits only for a gate whose seeded report holds no governed-path Machine Fact Row, with the four phrases `skills/baseline_skill_contract_test.go` requires; name the profile in the `## QA environment` section of the write-tasks skill; and describe the rows, the profile, the stop and the park in the Roundfix skill's implement and deliver references.
7. MUST describe `qa.environment` in the user guide's configuration page and the park in its `deliver` command page, update the review note of the `config keys` entry of the Skill Coverage Map, and add **Machine Fact Row** and **QA Environment Profile** to `CONTEXT.md` through domain-modeling.
8. MUST add the tests named in Verification, using the existing QA gate harness for the Daemon cases, with two Tasks completed by an earlier Run of the fixture store for the carried-forward case, and testing the default `QAEnvironmentCheck` alone against a local listener, a temporary directory and an `sh -c` command; every new or changed top-level test calls `t.Parallel()` first.
9. MUST regenerate the mirrors with `make skills-sync`, record each changed skill's version with `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, and record the Behavior Surface Record with `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`; each command writes only the outputs the Spec's `_authorization.md` lists for it.
10. MUST NOT change a Governed Path other than these paths of the Spec's `_authorization.md`: `.agents/skills/qa-gate/SKILL.md`, `skills/qa-gate/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/implement.md`, `.agents/skills/roundfix/references/deliver.md` and `internal/speccheck/mechanical_test.go`. The `_authorization.md` list bounds the Governed Paths and no other path; this Task also changes the ordinary paths its Context declares, which are not Governed Paths: the Go sources and tests of the mechanical stage, the store, Project Config, the Daemon and the Delivery Queue, the mirrors under `skills/roundfix/references/`, the user-guide pages, `docs/references/skill-coverage.json`, `CONTEXT.md`, `skills/testdata/owned-skill-versions.json` and `docs/references/behavior-surfaces.json`. `internal/speccheck/constraints_characterization_test.go` and `internal/speccheck/governed_repocontract_test.go` keep their bytes.

## Subtasks

- [ ] The store query and the Agent Selections in the stage request.
- [ ] The two Machine Fact Rows in the mechanical stage, with the audit of every Task commit.
- [ ] The seed, the seal and the settlement comparison.
- [ ] `qa.environment` in Project Config and the profile check in the Daemon.
- [ ] The stop, the park and its next action.
- [ ] Skills, user guide, Skill Coverage Map entry and glossary.

## Acceptance Criteria

- [ ] With two Tasks completed by an earlier Run, the seeded report holds `M1` and `M2` before the Agent Session opens, naming each Task's Run, runtime, model and effort; a Task with no completing Run is named outside a Run.
- [ ] A Spec with no authorization record and Task commits that change no Governed Path gets a passing `M1`; one that changes a Governed Path gets a failing `M1` and the gate stops before the Agent.
- [ ] A report whose `M1` or `M2` was changed or removed is refused by the shared rule and by Daemon settlement; the seal survives the format step.
- [ ] A malformed `qa.environment` is refused naming its key; a profile with a missing variable, storage, host or service opens no session, writes no report, names each entry and never a value, and parks the item in the environment Park Class.
- [ ] The Delivery Retry repeats the check and runs the gate once the profile is met.

## Context

- instruction: `docs/agents/domain.md`
- instruction: `docs/agents/specific-repository.md`
- interface: `internal/speccheck/mechanical.go`
- interface: `internal/speccheck/report.go`
- interface: `internal/speccheck/evidence_record.go`
- interface: `internal/speccheck/mechanical_test.go`
- creates: `internal/speccheck/mechanical_machine_facts_test.go`
- interface: `internal/store/store.go`
- creates: `internal/store/completed_task_runs.go`
- creates: `internal/store/completed_task_runs_test.go`
- interface: `internal/spec/qa.go`
- creates: `internal/spec/qa_machine_fact_rows_test.go`
- interface: `internal/config/config.go`
- creates: `internal/config/qa_environment_test.go`
- interface: `internal/daemon/task_engine.go`
- creates: `internal/daemon/qa_environment_check.go`
- creates: `internal/daemon/qa_environment_check_test.go`
- creates: `internal/daemon/qa_machine_fact_rows_test.go`
- interface: `internal/delivery/engine.go`
- interface: `internal/delivery/park_class.go`
- interface: `internal/delivery/park_class_test.go`
- interface: `internal/cli/deliver_workflow.go`
- creates: `internal/cli/deliver_qa_environment_profile_test.go`
- creates: `internal/delivery/qa_environment_profile_park_test.go`
- interface: `.agents/skills/qa-gate/SKILL.md`
- interface: `skills/qa-gate/SKILL.md`
- interface: `.agents/skills/write-tasks/SKILL.md`
- interface: `skills/write-tasks/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/implement.md`
- interface: `skills/roundfix/references/implement.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `docs/user-guide/configuration.md`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/references/skill-coverage.json`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The mechanical stage result and the QA Report rule with its seal — consumers: `./internal/speccheck`, `./internal/spec`, `./internal/daemon`
- Project Config `qa.environment` and the park classes — consumers: `./internal/config`, `./internal/delivery`, `./internal/cli`
- The skill text of qa-gate, write-tasks and Roundfix — consumers: `./skills`, `./internal/docscontract`

## Verification

- `out="$(go test -count=1 -v -run '^(TestMechanicalStageReturnsTheMachineFactRows|TestMechanicalStageAuditsWithoutAnAuthorizationRecord|TestAMachineFactRowIsNeverCarried)$' ./internal/speccheck 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestMechanicalStageReturnsTheMachineFactRows TestMechanicalStageAuditsWithoutAnAuthorizationRecord TestAMachineFactRowIsNeverCarried; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestCompletedTaskRunsNamesTheRunThatCompletedEachTask)$' ./internal/store 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestCompletedTaskRunsNamesTheRunThatCompletedEachTask " || exit 1` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestQAReportEligibilityRefusesAChangedMachineFactRow|TestMachineFactSealSurvivesTheFormatStep)$' ./internal/spec 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestQAReportEligibilityRefusesAChangedMachineFactRow TestMachineFactSealSurvivesTheFormatStep; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestQAEnvironmentProfileIsRead|TestQAEnvironmentProfileRefusesMalformedEntriesByName)$' ./internal/config 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestQAEnvironmentProfileIsRead TestQAEnvironmentProfileRefusesMalformedEntriesByName; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestTheDaemonSeedsTheMachineFactRowsBeforeTheQASession|TestTheDaemonRefusesAChangedMachineFactRowAtSettlement|TestAnUnmetQAEnvironmentProfileOpensNoSession|TestTheQAEnvironmentCheckProbesEachEntry)$' ./internal/daemon 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestTheDaemonSeedsTheMachineFactRowsBeforeTheQASession TestTheDaemonRefusesAChangedMachineFactRowAtSettlement TestAnUnmetQAEnvironmentProfileOpensNoSession TestTheQAEnvironmentCheckProbesEachEntry; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestAnUnmetQAEnvironmentProfileParksInTheEnvironmentClass|TestTheQAEnvironmentPartialNextActionNamesTheProfile)$' ./internal/delivery 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestAnUnmetQAEnvironmentProfileParksInTheEnvironmentClass TestTheQAEnvironmentPartialNextActionNamesTheProfile; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestDeliverParksAnUnmetQAEnvironmentProfile)$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestDeliverParksAnUnmetQAEnvironmentProfile " || exit 1` — expected: exit 0.
- `grep -q 'qa-environment-profile' internal/delivery/park_class.go && go test -count=1 ./internal/speccheck ./internal/spec ./internal/daemon ./internal/config ./internal/delivery` — expected: exit 0.
- `grep -F -- '**Machine Fact Row**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Machine Fact Row\*\*(:| —( |$))' && grep -F -- '**QA Environment Profile**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*QA Environment Profile\*\*(:| —( |$))' && { tr -s '[:space:]' ' ' < .agents/skills/qa-gate/SKILL.md | grep -qF -- "Machine Fact Row" || { printf 'missing phrase in %s: %s\n' .agents/skills/qa-gate/SKILL.md "Machine Fact Row" >&2; exit 1; }; } && cmp -s .agents/skills/qa-gate/SKILL.md skills/qa-gate/SKILL.md && cmp -s .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md && go test -count=1 ./skills && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Stories 3 and 4, Core Features 7, 8, 9 and 10, Success Metrics 3 and 4, Decisions (delegated: the profile of this repository, the Backlog Entry left open).
- `_techspec.md` → Build Order 3, API Contracts 3, 4, 6, 7 and 8, Interfaces (`TaskAgentSelection`, `MachineFactRow`, `CompletedTaskRuns`, `QAEnvironmentProfile`, `QAEnvironmentCheck`), Data Models (QA Report, Project Config, invariants 4 and 6), Integration Points, Risks & Considerations, Testing Approach.
- `references/2026-12-08-the-qa-gate-cannot-read-the-model-of-a-carried-forward-task.md`.
- Delegated Decision of 2026-12-09: How does the mechanical stage audit a Spec with no authorization record without changing a Governed Path outside the grant?
- ADR-0468, ADR-0469, ADR-0096, ADR-0194, ADR-0195, ADR-0097, ADR-0249, ADR-0355, ADR-0229, ADR-0080.
