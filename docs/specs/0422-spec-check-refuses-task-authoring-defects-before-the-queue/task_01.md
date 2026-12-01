---
task: task_01
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
status: pending
type: backend
complexity: medium
---

# Task 01: `deliver start` refuses a Spec the strict check refuses

## Overview

This Task delivers `_techspec.md` → Build Order 1. It answers the stop reported by legatus on 2026-12-01, in `references/sources.md` section 2, item 1: Legatus Spec 0001 entered the queue and parked at settlement with `SC-TRANSCRIPT-UNGATED`, because `deliver start` runs no Spec check. After this Task, `deliver start` runs the strict check that `deliver plan` and the Delivery Revalidation already run. It refuses the command before any queue exists when a Spec that requires no other named Spec has a finding.

This Task is shaped by Delegated Decision of 2026-12-01: Where does the queue refuse a Spec the strict check refuses?; Delegated Decision of 2026-12-01: Does `deliver start` refuse a Spec that requires an earlier Spec of the same queue?.

## Requirements

1. MUST implement `_techspec.md` → API Contract 1 in `internal/cli/deliver.go`, inside `runDeliverStart`, after the delivery authorization refusals and before the readiness checks:
   - for each named slug whose `requires` names no other slug of the same command, call `strictSpecFindings` (`internal/cli/deliver_plan.go`) unchanged;
   - when any such Spec has findings, refuse through `printDeliverFailure("start", …)` with the reason `Delivery Queue contains Specs that spec check refuses:`, one line per refusing Spec in the form `<slug>: <codes>`, codes sorted and comma-separated as `findingCodes` returns them, and a last line `Run 'roundfix spec check <slug> --strict' to see each finding`, naming the first refusing slug;
   - a slug that requires another slug of the same command is not checked here and keeps the Delivery Revalidation (Delegated Decision of 2026-12-01: Does `deliver start` refuse a Spec that requires an earlier Spec of the same queue?).
   The refusal creates no Delivery Queue, Run, worktree or branch. Without findings, the command behaves exactly as before.
2. MUST add `internal/cli/deliver_start_spec_check_test.go` with:
   - `TestDeliverStartRefusesASpecTheStrictCheckRefuses`: a temporary repository whose Spec carries an approved delivery authorization and a TechSpec Surface Transcript that its pending QA Task names in no Requirement, the defect of `references/sources.md` section 2, item 1. It asserts `_techspec.md` → Surface Transcript 1 whole: empty standard output, every standard-error line in order with the slug substituted, and exit `2`. It also asserts that no Delivery Queue exists in the Run Database afterwards.
   - `TestDeliverStartLeavesASpecThatRequiresAnEarlierOneToRevalidation`: two Specs named in one command, the second requiring the first and carrying the same defect. The command creates the queue.
   - `TestDeliverStartQueuesASpecTheStrictCheckAccepts`: the first fixture with the transcript named in the QA Task's Requirement. The command creates the queue.
   Each test begins with `t.Parallel()`, uses a temporary home and repository, and reaches no network.
3. MUST keep every existing `deliver start` and `deliver plan` test passing. Where an existing fixture Spec carries a strict finding unrelated to its test, the fixture gains the missing declaration; no assertion of an existing test changes.
4. MUST create `docs/adr/0455-deliver-start-refuses-a-spec-the-strict-spec-check-refuses.md`, titled `deliver start refuses a Spec the strict Spec check refuses`, with the lifecycle header of `docs/agents/docs-layout.md`, `status: accepted` and `knowledge: true`, stating the decision, the exception for a Spec that requires an earlier Spec of the same command, the Legatus stop as its context and the rejected alternative of refusing every named Spec. Add its path to `.secondbrain-export` in sorted order, as ADR-0454's line is.
5. MUST replace, in `docs/user-guide/commands/deliver.md` and `.agents/skills/roundfix/references/deliver.md`, the sentence "A strict Spec-check finding appears in the plan but does not refuse start; the queue revalidates that Spec against its own starting main." with text stating that `deliver start` refuses a Spec the strict check refuses, names each Spec with its codes and creates no queue, and that a Spec requiring an earlier Spec of the same command keeps the revalidation against its own starting main. Wrap it as each file wraps its neighbours, and keep the rest of each file byte-identical.
6. MUST then run, in this order, and hand-edit none of their outputs:
   1. `make skills-sync`, which copies the reference to `skills/roundfix/references/deliver.md`;
   2. `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, the `-record-skill-versions` step, which raises the Roundfix skill's version fields in both `SKILL.md` copies and records it in `skills/testdata/owned-skill-versions.json`;
   3. `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, the `-record-skill-coverage` step, which re-records the guide page in `docs/references/behavior-surfaces.json`.
7. MUST NOT change any Governed Path, any other command's behavior, or the Delivery Revalidation.

## Subtasks

- [ ] Run the strict check in `deliver start` for each Spec that requires no other named Spec.
- [ ] Add the three CLI tests, the first asserting Surface Transcript 1 whole.
- [ ] Write ADR-0455 and its export line.
- [ ] Replace the sentence in the guide page and the skill reference, then run the sync and the two record steps in order.

## Acceptance Criteria

- [ ] A Spec with an ungated Surface Transcript makes `deliver start` exit `2` with Surface Transcript 1 and no queue. The fixed Spec, and a Spec that requires an earlier Spec of the same command, are queued.
- [ ] Every existing `deliver` test passes with its assertions unchanged.
- [ ] ADR-0455 is accepted with a true Knowledge Mark and listed once in `.secondbrain-export`.
- [ ] The guide page, the skill reference and its mirror state the refusal and the exception. Both `SKILL.md` copies carry the next recorded version, and the Behavior Surface Record is current.

## Context

- instruction: `internal/cli/deliver_plan.go`
- instruction: `internal/cli/deliver_plan_test.go`
- instruction: `internal/cli/deliver_item_branch_test.go`
- instruction: `docs/adr/0454-code-is-written-in-english-and-each-repository-declares-its-reader-language.md`
- interface: `internal/cli/deliver.go`
- interface: `.secondbrain-export`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- creates: `internal/cli/deliver_start_spec_check_test.go`
- creates: `docs/adr/0455-deliver-start-refuses-a-spec-the-strict-spec-check-refuses.md`

## Consumers

- the `deliver start` command and its refusal — consumers: `./internal/cli`
- the owned Roundfix skill, its mirror and the owned-skill version record — consumers: `./skills`
- the `deliver` guide page, the decision records, the Standard Export List and the Behavior Surface Record — consumers: `./internal/docscontract`

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^(TestDeliverStartRefusesASpecTheStrictCheckRefuses|TestDeliverStartLeavesASpecThatRequiresAnEarlierOneToRevalidation|TestDeliverStartQueuesASpecTheStrictCheckAccepts)$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for name in TestDeliverStartRefusesASpecTheStrictCheckRefuses TestDeliverStartLeavesASpecThatRequiresAnEarlierOneToRevalidation TestDeliverStartQueuesASpecTheStrictCheckAccepts; do printf '%s\n' "$out" | grep -q -- "--- PASS: $name" || { printf 'missing PASS: %s\n' "$name" >&2; exit 1; }; done` — expected: exit 0, and each of the three tests passes by name.
- `grep -q 'Delivery Queue contains Specs that spec check refuses' internal/cli/deliver.go && go test -count=1 -timeout 20m ./internal/cli` — expected: exit 0, the refusal exists and the whole CLI package, which holds every `deliver` test, passes.
- `f=docs/adr/0455-deliver-start-refuses-a-spec-the-strict-spec-check-refuses.md; test -f "$f" && grep -qx 'status: accepted' "$f" && grep -qx 'knowledge: true' "$f" && grep -qxF -- "$f" .secondbrain-export && ! grep -qF 'does not refuse start; the queue revalidates' docs/user-guide/commands/deliver.md && ! grep -qF 'does not refuse start; the queue revalidates' .agents/skills/roundfix/references/deliver.md && ! grep -qF 'does not refuse start; the queue revalidates' skills/roundfix/references/deliver.md && go test -count=1 -timeout 20m ./skills && go test -count=1 -timeout 20m -tags docscontract ./internal/docscontract` — expected: exit 0, the ADR is accepted and exported, the old sentence is gone from the page, the reference and its mirror, and the skill and documentation contracts pass.

## References

- `_prd.md` → Goals; Core Feature 1; Success Metric 1; Success Metric 7; Non-Goals / Out of Scope; Decisions
- `_techspec.md` → System Architecture; Interfaces; API Contract 1; Surface Transcript 1; Coverage Map; Testing Approach; Build Order 1; Decisions
- `_authorization.md` → Limits
- [`references/sources.md`](references/sources.md), sections 2 and 3 (reported by legatus, 2026-12-01)
- ADR-0182, ADR-0265
