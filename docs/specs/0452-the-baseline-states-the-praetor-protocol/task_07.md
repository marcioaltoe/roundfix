---
task: task_07
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: backend
complexity: medium
---

# Task 07: Drop a recorded answer the profile no longer selects when the update turns a switch off

## Overview

`roundfix baseline update` with `--decision coordination.enabled=false` on a repository that recorded yes reaches `plan ready`: the three recorded values are dropped, each with the warning `baseline.decision.not-carried`, the module and the two artifacts leave the Setup Manifest, and no file is deleted. The same repair lets `autonomous.enabled=false` reach a plan, which today fails with `decision "runtime.backend" is not selected by profile`.

## Requirements

1. MUST add `dropDeselectedDecisions(recorded map[string]any, selected map[string]bool) (dropped []string)`, as `_techspec.md` → Implementation Design → Interfaces shapes it, and use it on the update path before recorded answers are normalized, so a recorded answer that the profile and the effects no longer select is dropped with `baseline.decision.not-carried` instead of failing the command.
2. MUST keep the refusal of a declared (`--decision`) answer that the profile does not select: only recorded answers are dropped.
3. MUST delete no file when the switch goes from yes to no: the guide and the root section stay on disk and leave the Setup Manifest.
4. MUST add the test TestUpdateDropsARecordedAnswerTheProfileNoLongerSelects in the new file `internal/baseline/deselected_decisions_test.go`.
5. MUST add the tests TestBaselineUpdateTurningCoordinationOffDropsItsValues, TestBaselineUpdateAfterCoordinationOffChangesNoFile, TestBaselineUpdateTurningAutonomousWorkOffReachesAPlan in the new file `internal/cli/baseline_coordination_off_test.go`: the first asserts Surface Transcript 3 whole (every shown line in order, `...` read as elided lines, `<reason>` and `<digest>` as the controlled variations, exit 3); the second applies yes and then no and proves that a further update reports `File changes: 0` and that `docs/agents/coordination.md` and the root section are still on disk; the third proves `autonomous.enabled=false` reaches `plan ready`.

## Subtasks

- [ ] Add the drop of deselected recorded answers on the update path
- [ ] Keep the refusal of declared answers
- [ ] Add the unit test
- [ ] Add the Surface Transcript 3, yes-then-no and autonomous-off tests

## Acceptance Criteria

- [ ] Surface Transcript 3 reproduces, with one `baseline.decision.not-carried` warning per dropped value.
- [ ] A yes-then-no update applied and run again reports `File changes: 0`.
- [ ] `autonomous.enabled=false` reaches `plan ready`.

## Context

- interface: `internal/baseline/update.go`
- interface: `internal/baseline/recorded_decisions.go`
- creates: `internal/baseline/deselected_decisions_test.go`
- creates: `internal/cli/baseline_coordination_off_test.go`

## Consumers

- The update's plan result and recorded-decision warnings — consumers: `./internal/baseline`, `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/baseline -run '^(TestUpdateDropsARecordedAnswerTheProfileNoLongerSelects)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestUpdateDropsARecordedAnswerTheProfileNoLongerSelects; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli -run '^(TestBaselineUpdateTurningCoordinationOffDropsItsValues|TestBaselineUpdateAfterCoordinationOffChangesNoFile|TestBaselineUpdateTurningAutonomousWorkOffReachesAPlan|TestBaselineUpdateRecordsADeclaredDecision|TestBaselineUpdateRefusesAnUndeclarableDecision)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestBaselineUpdateTurningCoordinationOffDropsItsValues TestBaselineUpdateAfterCoordinationOffChangesNoFile TestBaselineUpdateTurningAutonomousWorkOffReachesAPlan TestBaselineUpdateRecordsADeclaredDecision TestBaselineUpdateRefusesAnUndeclarableDecision; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_techspec.md` → Build Order 2; API Contract 2; Surface Transcript 3; Risks & Considerations → Turning off leaves files
- `_prd.md` → Core Feature 2; User Story 2
- ADR-0497
- Delegated Decision of 2026-12-11: What happens to the guide and the root section on disk when the switch goes from yes to no?
