---
task: task_03
spec: 0426-a-run-agent-never-sends-a-cross-project-message
status: completed
type: docs
complexity: medium
---

# Task 03: The skills and the Baseline exempt a Daemon-assigned turn from messages

## Overview

This Task delivers the skills and Baseline text of `_techspec.md` → Build Order 2. The `implement-task` and `qa-gate` skills carry the Run Message Rule in their Daemon-assigned instructions, and the core module's clause that obliges a message to the owning project stops obliging a message in a Daemon-assigned turn. Every adopter receives the clause at its next `roundfix baseline update`.

## Requirements

1. MUST add to `skills/implement-task/SKILL.md`, section 7, Daemon-assigned handoff, one numbered item: send no cross-project message, whether a decision request, a finding or a Spec event, through ai-memory or any other channel; record a decision the Task needs on its own line `Decision needed: <question>` in `## Result`, and an observation for another project in `## Result` too, for the Supervisor session. MUST add to the Daemon-assigned paragraph of `skills/qa-gate/SKILL.md` the same rule, with the decision recorded in the QA report. Mirror both files byte for byte to `.agents/skills/implement-task/SKILL.md` and `.agents/skills/qa-gate/SKILL.md`, then run `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`.
2. MUST append to the `guidance` of the clause whose id ends in `message-the-owning-project`, in `internal/baseline/assets/modules/core.json` exactly this sentence: `In a Daemon-assigned turn, send no message: record the observation in the Task's ## Result, and a decision the Task needs on its own line, Decision needed: <question>; the session that follows the Run sends what remains.` MUST raise the `version` of the cross-project continuity rule that holds it from `4` to `5`, keep every clause id, `enforcement` and `replaces` list, every other clause, rule and module, and the file's two-space JSON formatting; MUST NOT add or remove a clause.
3. MUST add `TestADaemonAssignedTurnSendsNoMessage` to `internal/baseline/message_reply_clause_test.go`, calling `t.Parallel()` first: a resolved profile's `docs/agents/agent-instructions.md` holds `In a Daemon-assigned turn, send no message` exactly once. MUST NOT change the existing tests of that file; they keep passing.
4. MUST regenerate, in this order and never by hand: the module record with `go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1`; the derived Baseline files with `make baseline-digests`; and, as the last step, this repository's managed guide and setup manifest with `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text`, whose second run reports no change.
5. Among the Governed Paths, MUST change only `skills/implement-task/SKILL.md`, `skills/qa-gate/SKILL.md`, `.agents/skills/implement-task/SKILL.md`, `.agents/skills/qa-gate/SKILL.md`, `internal/baseline/assets/modules/core.json`, and, only through the commands of Requirement 4, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/agent-instructions.md`, `docs/agents/agent-instructions.md` and `docs/agents/setup-context.json`.

## Subtasks

- [ ] Add the rule to the two skills, mirror them and record their versions.
- [ ] Reword the clause and raise the rule version, with its test.
- [ ] Record the module version, regenerate the derived files and refresh this repository's guide.

## Acceptance Criteria

- [ ] Both skills and their mirrors carry the rule, and the skill version record is current.
- [ ] A resolved profile's agent instructions exempt a Daemon-assigned turn once, and the earlier message clause tests pass unchanged.
- [ ] The derived Baseline files, this repository's guide and its setup manifest are current, and a second managed refresh reports no change.

## Context

- instruction: `docs/adr/0458-a-run-agent-sends-no-cross-project-message-and-records-the-decision-it-needs.md`
- instruction: `internal/baseline/cross_project_continuity_test.go`
- interface: `skills/implement-task/SKILL.md`
- interface: `skills/qa-gate/SKILL.md`
- interface: `.agents/skills/implement-task/SKILL.md`
- interface: `.agents/skills/qa-gate/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `internal/baseline/assets/modules/core.json`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/message_reply_clause_test.go`
- interface: `internal/baseline/assets/profiles/standard-typescript-monorepo.json`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/agent-instructions.md`
- interface: `internal/baseline/testdata/catalog.diagnostics.golden.json`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `docs/agents/agent-instructions.md`
- interface: `docs/agents/setup-context.json`

## Consumers

- the reworded clause and the derived catalog files — consumers: `./internal/baseline`, `./internal/cli`
- this repository's managed guide and setup manifest, and the owned skills — consumers: `./internal/docscontract`, `./skills`

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^(TestADaemonAssignedTurnSendsNoMessage|TestEveryBaselineModuleVersionIsRecorded)$' ./internal/baseline 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- '--- PASS: TestADaemonAssignedTurnSendsNoMessage ' || { echo 'missing PASS: TestADaemonAssignedTurnSendsNoMessage' >&2; exit 1; }; go test -count=1 -timeout 30m ./internal/baseline && go test -count=1 -timeout 30m -run 'Baseline|Guidance|SetupManifest' ./internal/cli` — expected: exit 0; the clause renders once and the Baseline suite and the CLI's Baseline tests pass.
- `tr -s '[:space:]' ' ' < docs/agents/agent-instructions.md | grep -qF -- 'In a Daemon-assigned turn, send no message' && tr -s '[:space:]' ' ' < skills/implement-task/SKILL.md | grep -qF 'Decision needed:' && tr -s '[:space:]' ' ' < skills/qa-gate/SKILL.md | grep -qF 'Decision needed:' && cmp -s skills/implement-task/SKILL.md .agents/skills/implement-task/SKILL.md && cmp -s skills/qa-gate/SKILL.md .agents/skills/qa-gate/SKILL.md && f="$(mktemp)" && go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --format json > "$f"; grep -q '"state":"current"' "$f" || { cat "$f"; exit 1; }; go test -count=1 -timeout 20m ./skills && go test -count=1 -timeout 30m -tags docscontract ./internal/docscontract` — expected: exit 0; this repository's guide carries the exemption, both skills and their mirrors carry the rule, a managed refresh reports current, and the skill and documentation contracts pass.

## References

- `_prd.md` → Goals; Core Feature 4; Core Feature 5; Success Metric 4
- `_techspec.md` → System Architecture; Coverage Map; Testing Approach; Build Order 2
- `_authorization.md` → Limits
- ADR-0458, ADR-0396

## Result

Skills loaded: implement-task, golang-testing, testing-boss, tech-writer, setup-context-driven, roundfix, evidence-gate.

- Both Daemon-assigned skills now prohibit cross-project messages and direct decisions and observations to the Task result or QA report. Both mirrors matched with `cmp`; the owned-skill version recorder passed after the final wording edit.
- The continuity clause includes the prescribed exemption and its rule version is 5. The new resolved-profile test and three existing message-clause tests passed together (`go test ./internal/baseline -run '^(TestADaemonAssignedTurnSendsNoMessage|TestTheMessageClausesAskForAReplyOnlyForBlockedWork|TestTheReceivingClauseSendsOneCompletionNoticeOnlyWhenAMessageAsksForIt|TestTheReceivingClauseAnswersQuestionsAndBoundsTheDeclaredPrecedence)$' -count=1`).
- The module version recorder and `make baseline-digests` succeeded. The managed Baseline update changed two files; its second run reported `File changes: 0` and `Idempotence: verified`. It reported two existing nested-carrier conflict warnings. Declared Verification remains for the Daemon.
