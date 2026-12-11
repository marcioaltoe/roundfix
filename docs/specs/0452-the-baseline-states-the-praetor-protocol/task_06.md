---
task: task_06
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: backend
complexity: medium
---

# Task 06: Refuse a coordination value that cannot render as one safe line

## Overview

The three coordination values are checked when a decision is normalized, before anything renders: the destination must be `workspace/project`, and every value must be one line with no backtick and no control or format character. An invalid value ends the update with exit 2, category `invalid`, naming the decision and the rule it broke, as Surface Transcript 2 shows.

## Requirements

1. MUST add `validateCoordinationValue(decisionID, value string) error`, as `_techspec.md` → Implementation Design → Interfaces shapes it, and call it from decision normalization for the three value decisions only.
2. MUST refuse an empty value, a second line, a backtick and any Unicode control or format character (including zero-width and bidirectional marks), and MUST refuse a destination that is not two non-empty parts around one `/` with no space, with the message `must name a workspace and a project as workspace/project`.
3. MUST accept one-line values such as `default/praetor`, `fixture-space/coordinator`, `Ana Souza`, `scripts/watch-inbox.sh` and `~/.vault/scripts/vigiar-caixa.sh`.
4. MUST add the tests TestCoordinationValuesRefuseWhatCannotRenderAsOneLine, TestCoordinationValuesAcceptOneLineValues in the new file `internal/baseline/coordination_values_test.go`, one case per refused shape.
5. MUST add the test TestBaselineUpdateRefusesACoordinationDestinationWithoutAProject in the new file `internal/cli/baseline_coordination_invalid_test.go`, asserting Surface Transcript 2 whole: every shown line of standard output and standard error in order, with `...` read as elided lines and `<chain>` as the error chain, and exit 2.

## Subtasks

- [ ] Add the value check
- [ ] Call it from decision normalization
- [ ] Add the unit tests per refused shape
- [ ] Add the Surface Transcript 2 test

## Acceptance Criteria

- [ ] Each refused shape returns an error naming the decision; each accepted value normalizes unchanged.
- [ ] Surface Transcript 2 reproduces with exit 2 and category `invalid`.

## Context

- interface: `internal/baseline/custom_profile.go`
- creates: `internal/baseline/coordination_values.go`
- creates: `internal/baseline/coordination_values_test.go`
- creates: `internal/cli/baseline_coordination_invalid_test.go`

## Consumers

- The update's invalid-decision result — consumers: `./internal/baseline`, `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/baseline -run '^(TestCoordinationValuesRefuseWhatCannotRenderAsOneLine|TestCoordinationValuesAcceptOneLineValues|TestACoordinationSwitchAnsweredYesRendersTheGuideWithTheAdoptersValues)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestCoordinationValuesRefuseWhatCannotRenderAsOneLine TestCoordinationValuesAcceptOneLineValues TestACoordinationSwitchAnsweredYesRendersTheGuideWithTheAdoptersValues; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli -run '^(TestBaselineUpdateRefusesACoordinationDestinationWithoutAProject|TestBaselineUpdateRefusesAnUndeclarableDecision|TestBaselineUpdateRecordsADeclaredDecision)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestBaselineUpdateRefusesACoordinationDestinationWithoutAProject TestBaselineUpdateRefusesAnUndeclarableDecision TestBaselineUpdateRecordsADeclaredDecision; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_techspec.md` → Data Models → Decisions; Surface Transcript 2; API Contract 1 (invalid value); Risks & Considerations → Values become instructions
- `_prd.md` → Core Feature 3; Goal 3
- ADR-0497
