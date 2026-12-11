---
task: task_08
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: backend
complexity: medium
---

# Task 08: Name each missing coordination value at exit 3 instead of failing

## Overview

`roundfix baseline update --decision coordination.enabled=true` without the three values ends with exit 3, category `decision`, one `New decision: <id> (<summary>)` line for each missing decision with no `suggested=` part, and the next action of Surface Transcript 1, instead of failing with `has no suggested value`. `roundfix baseline plan` with the switch on and a value missing names each missing decision and exits 3.

## Requirements

1. MUST make both callers of `resolveDecisionSuggestions` in `internal/baseline/update.go` (`ResolveManifestInput` and `DeclareManifestDecisions`) report a required decision with no suggested value as a missing decision, not as an invalid manifest, so the command ends with exit 3 and category `decision`.
2. MUST print `New decision: <id> (<summary>)` with no `suggested=` part for such a decision, keep `New decision: <id> suggested=<value> (<summary>)` for a decision with a suggestion, and print `Next action: rerun roundfix baseline update with a --decision for each named decision` when at least one named decision has no suggested value; the next action is unchanged otherwise.
3. MUST NOT let `--adopt-suggested` answer a decision with no suggested value.
4. SHOULD keep the line Spec 0440 plans for its own decision if that Spec merged first, adding only what this Task's tests need (`_techspec.md` → Risks & Considerations → Overlap with Spec 0440).
5. MUST add the test TestDeclaredDecisionsNameARequiredDecisionWithoutASuggestedValue in the new file `internal/baseline/missing_value_decisions_test.go`, with a synthetic required decision without a suggestion.
6. MUST add the tests TestBaselineUpdateNamesEachMissingCoordinationValue, TestBaselinePlanNamesEachMissingCoordinationValue, TestAdoptSuggestedAnswersNoCoordinationValue in the new file `internal/cli/baseline_coordination_missing_test.go`: the first asserts Surface Transcript 1 whole (every shown line in order, `...` read as elided lines, `<summary>` and `<recorded>` as the controlled variations, exit 3).

## Subtasks

- [ ] Report a required decision without a suggestion as missing in both callers
- [ ] Print the line without suggested= and the matching next action
- [ ] Keep --adopt-suggested from answering it
- [ ] Add the unit test and the Surface Transcript 1, plan and adopt-suggested tests

## Acceptance Criteria

- [ ] Surface Transcript 1 reproduces with exit 3 and the three `New decision` lines in id order.
- [ ] `baseline plan` with the switch on and a value missing exits 3 naming each missing decision.
- [ ] The existing Reader Language update tests pass unchanged.

## Context

- interface: `internal/baseline/update.go`
- interface: `internal/cli/baseline_update.go`
- creates: `internal/baseline/missing_value_decisions_test.go`
- creates: `internal/cli/baseline_coordination_missing_test.go`

## Consumers

- The update's decision result and its text printer — consumers: `./internal/baseline`, `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/baseline -run '^(TestDeclaredDecisionsNameARequiredDecisionWithoutASuggestedValue)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestDeclaredDecisionsNameARequiredDecisionWithoutASuggestedValue; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli -run '^(TestBaselineUpdateNamesEachMissingCoordinationValue|TestBaselinePlanNamesEachMissingCoordinationValue|TestAdoptSuggestedAnswersNoCoordinationValue|TestTheUpdateNamesTheReaderLanguageDecision|TestAnUpdateStopsForTheReaderLanguageAndThenChangesThreeFiles)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestBaselineUpdateNamesEachMissingCoordinationValue TestBaselinePlanNamesEachMissingCoordinationValue TestAdoptSuggestedAnswersNoCoordinationValue TestTheUpdateNamesTheReaderLanguageDecision TestAnUpdateStopsForTheReaderLanguageAndThenChangesThreeFiles; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_techspec.md` → Build Order 2; API Contracts 1 and 3; Surface Transcript 1; Risks & Considerations → Overlap with Spec 0440
- `_prd.md` → Core Feature 3; User Experience
- ADR-0497
