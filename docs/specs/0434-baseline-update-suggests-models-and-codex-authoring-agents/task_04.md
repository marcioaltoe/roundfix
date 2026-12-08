---
task: task_04
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: backend
complexity: high
---

# Task 04: The Baseline update shows the model recommendations, and each report names its harness

## Overview

`roundfix baseline update` prints and returns one read-only block that names each differing profile and each differing authoring field of each declared harness, with what adopts it. Doctor, the Update Check and skill installation report each declared harness on its own and never recommend the Claude block to a repository that authors only with Codex.

## Requirements

1. MUST build the block once per run with `buildModelRecommendations` from the loaded configuration and print it with `printModelRecommendations` between the skills lines and `Plan Digest`, in the preview and in the result, with the human lines of API Contract 4: the differing block, `Model recommendations: nothing to adopt.` and `Model recommendations: not compared: <reason>.`
2. MUST return the member `modelRecommendations` of Data Models in the JSON result, always present: `profiles` holds the Update Check's `recommendations.categories` rows unchanged; each authoring row has `harness`, `state` (`differs` or `undeclared`), `differences` with the keys `entry`, `field`, `declared` and `recommended` (`entry` carries `AuthoringDifference.Phase`), `adopt` and `block`; an unreadable Project Config gives the single member `error`.
3. MUST keep invariants 1 to 4: no file opened for writing and no connection; `planDigest`, `state`, `nextAction` and the exit code equal those of the same run without the block; the research tools are not compared, and the Claude fallbacks of `research` and the reader entry are compared as any other field; a missing entry or fallback is one row.
4. MUST implement API Contract 5 in Doctor, the Update Check and skill installation: one report per declared harness, `Authoring models (codex):` human lines, the `codex ` prefix of Doctor's Codex items, the JSON member `codex` when both are declared, and, with no harness declared, the sentence and the JSON member `codexHarness` naming `skills.authoring.codex`. The Update Check names no difference of a declared block (Core Feature 5). A repository that declares the Claude harness alone keeps the bytes of these reports, apart from the two Claude fallbacks the recommendation gained in task_02.
5. MUST update the guides of the Baseline update, the Doctor Command, the Update Check and skill installation, then record the Behavior Surface record with the `-record-skill-coverage` step.

## Subtasks

- [ ] `buildModelRecommendations` and `printModelRecommendations`, wired into `roundfix baseline update`.
- [ ] The JSON member and its states.
- [ ] Per-harness reports in Doctor, the Update Check and skill installation.
- [ ] Fixture-repository tests for Success Metrics 1 and 3 and invariant 2.
- [ ] The four guides and the Behavior Surface record.

## Acceptance Criteria

- [ ] With one profile and one authoring field differing, the block names exactly those two with both values and what adopts each; Project Config and User Config keep their bytes; with no difference the single line prints (Success Metric 1).
- [ ] A second run without the differences gives the same `planDigest`, state and exit code as the run with them.
- [ ] In a Codex-only repository, Doctor, the Update Check and `roundfix baseline update` print no Claude block and report no missing declaration; after one Codex field changes, Doctor and `roundfix baseline update` name exactly that field (Success Metric 3).
- [ ] For a repository that declares the Claude harness alone, Doctor, the Update Check and installation print today's lines, apart from the two recommended Claude fallbacks.

## Context

- instruction: `docs/adr/0465-the-baseline-update-shows-where-declared-models-differ-from-the-recommendation-and-never-writes-them.md`
- instruction: `internal/cli/update_check_recommendations.go`
- interface: `internal/cli/baseline_update.go`
- interface: `internal/cli/authoring_reports.go`
- interface: `internal/cli/authoring_models.go`
- interface: `internal/cli/doctor.go`
- interface: `internal/cli/update_check.go`
- interface: `internal/cli/baseline_update_test.go`
- interface: `internal/cli/authoring_models_test.go`
- interface: `internal/cli/authoring_reports_test.go`
- interface: `internal/cli/authoring_recommendation_test.go`
- creates: `internal/cli/model_recommendations.go`
- creates: `internal/cli/model_recommendations_test.go`
- interface: `docs/user-guide/commands/baseline.md`
- interface: `docs/user-guide/commands/doctor.md`
- interface: `docs/user-guide/commands/update.md`
- interface: `docs/user-guide/commands/skills.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- `roundfix baseline update` human and JSON output, Doctor's `authoring-models` lines, the Update Check's `authoringModels` and the installation lines — consumers: `./internal/cli`
- The command guides held by the Behavior Surface record — consumers: `./internal/docscontract`

## Verification

- `out="$(go test -count=1 -v -run '^(TestBaselineUpdateShowsEachDifferingProfileAndAuthoringField|TestBaselineUpdateSaysNothingToAdoptWhenEverythingMatches|TestBaselineUpdateModelRecommendationsChangeNeitherPlanNorExitCode|TestBaselineUpdateNeverRecommendsClaudeToACodexOnlyRepository|TestDoctorNamesEachDifferingCodexField|TestTheReportsDescribeEachDeclaredHarness|TestTheUndeclaredAdviceNamesTheCodexHarness)$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestBaselineUpdateShowsEachDifferingProfileAndAuthoringField TestBaselineUpdateSaysNothingToAdoptWhenEverythingMatches TestBaselineUpdateModelRecommendationsChangeNeitherPlanNorExitCode TestBaselineUpdateNeverRecommendsClaudeToACodexOnlyRepository TestDoctorNamesEachDifferingCodexField TestTheReportsDescribeEachDeclaredHarness TestTheUndeclaredAdviceNamesTheCodexHarness; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -q 'buildModelRecommendations' internal/cli/baseline_update.go && go test -count=1 ./internal/cli` — expected: exit 0.
- `grep -q 'modelRecommendations' docs/user-guide/commands/baseline.md && grep -q 'skills.authoring.codex' docs/user-guide/commands/doctor.md && grep -q 'codexHarness' docs/user-guide/commands/update.md && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Stories 1 and 2, Goals 1, 2 and 4, Core Features 1, 2, 3, 5 and 12, Success Metric 1, Success Metric 3.
- `_techspec.md` → Build Order 3, Interfaces (`buildModelRecommendations`, `printModelRecommendations`), Data Models (invariants 1 to 4), API Contract 4, API Contract 5.
- ADR-0181, ADR-0416, ADR-0462, ADR-0465.
