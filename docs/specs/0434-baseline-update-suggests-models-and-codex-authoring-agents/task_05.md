---
task: task_05
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: backend
complexity: high
---

# Task 05: The reports name each harness, Doctor reads Codex Folder Trust, and the update shows the model recommendations

## Overview

Doctor, the Update Check, skill installation and `roundfix skills check` report each harness on its own and stop advising a block to add. Doctor gains the conditional `codex-roles` line, which reads whether the user's Codex configuration trusts the folder and writes nothing. `roundfix baseline update` shows, in its preview and its result, each profile and each field of a declared authoring block that differs from the recommendation, with what adopts it, and changes neither the plan, its digest nor the exit code. The Task is verifiable through the command tests, in fixture repositories with a temporary Codex home.

## Requirements

1. MUST report each harness on its own as API Contract 5 states: Doctor's `authoring-models` detail names both harnesses, a declared block as `declared, applied` or not and a harness without a block as following the recommendation; files that do not match give `warn` with the regenerate command; differences of a declared block and the Claude research tools keep today's text, each prefixed with its harness.
2. MUST give the Update Check's `authoringModels` the field `source` (`declared` or `recommendation`) and the member `codex` with the same fields; `state` is `applied` or `unapplied`, and `undeclared`, `installed` and `recommendation` are retired. Its human output and that of `roundfix skills check` print a line only for a harness whose files do not match, with `(codex)` after `Authoring models` for Codex. No report prints a block to add. Restrict Codex inspection, comparisons and recommendations to the four phases and their fallbacks in human and JSON output.
3. MUST add Doctor's `codex-roles` line after `authoring-write-guard`, present only when the repository holds an owned Codex Role, with the four texts of API Contract 6. The Codex home is `CODEX_HOME` or `.codex` under the home directory. `codexFolderTrusted` finds the mark for the absolute root of the checkout in the table form and the dotted-key form, and the user's Codex configuration keeps its bytes. The line fails nothing, and the Doctor test that counts 21 lines keeps its count.
4. MUST add `buildModelRecommendations`, computed once per run from the loaded configuration alone, and render it between the skills lines and `Plan Digest` in the preview and the result with the texts of API Contract 7; add the JSON member `modelRecommendations` with the shape of the TechSpec's Data Models, holding only `error` when Project Config cannot be loaded. `profiles` holds the Update Check's `recommendations.categories` rows unchanged.
5. MUST keep invariant 6: `planDigest`, `state`, `nextAction` and the exit code of a run equal those of the same run without the block, and Project Config and User Config keep every byte; the research tools are not compared (invariant 7).
6. MUST use the Codex Role record's trust sample as one fixture of `codexFolderTrusted`, passing a temporary directory as `codexHome`.
7. MUST update `docs/user-guide/commands/doctor.md`, `docs/user-guide/commands/update.md`, `docs/user-guide/commands/baseline.md` and `docs/user-guide/commands/skills.md`, naming the Codex version the record states for the folder trust; add **Codex Folder Trust** to `CONTEXT.md` through domain-modeling; then re-record `docs/references/behavior-surfaces.json` with the `-record-skill-coverage` step after the last guide edit.
8. MUST update every test that pins the Update Check texts, Doctor's `authoring-models` detail and the `Baseline update:` transcripts.

## Subtasks

- [ ] One state per harness in Doctor, the Update Check and the skills check, with no block to add.
- [ ] Doctor's `codex-roles` check and the folder-trust reader.
- [ ] The model recommendations block in the preview, the result and the JSON.
- [ ] The guides, the glossary term and the Behavior Surface Record.
- [ ] Pinned report tests.

## Acceptance Criteria

- [ ] `TestCodexFolderTrustedReadsBothForms` finds the mark in the table form, the dotted-key form and the record's trust sample, and no mark for another root.
- [ ] `TestDoctorCodexRolesReadsTheFolderTrust` gives `ok` for a trusted folder, `warn` for an untrusted one, `skipped` with no `config.toml` and no `codex` command, `warn` for an unreadable file, and no line without an owned Codex Role; the Codex configuration's bytes are equal before and after (Success Metric 4).
- [ ] `TestAuthoringReportsNameEachHarness`: in a repository with no authoring block, Doctor and the Update Check print no block to add and no warning for a missing declaration; after one field of a declared Codex block changes, Doctor names exactly that field (Success Metric 6). No report or Baseline recommendation lists either reading role or its fallback as supported or missing for Codex, even when Claude recommends both.
- [ ] `TestBaselineUpdateShowsModelRecommendations`: with one profile and one authoring field that differ, the preview and the result name exactly those two with both values and what adopts each; with none, the single line `Model recommendations: nothing to adopt.` (Success Metric 7).
- [ ] `TestBaselineUpdateRecommendationsKeepThePlan`: `planDigest`, `state`, `nextAction` and the exit code equal those of the same repository without the differences, and Project Config keeps its bytes.

## Context

- instruction: `docs/references/model-selection.md`
- interface: `internal/cli/authoring_models.go`
- interface: `internal/cli/authoring_reports.go`
- interface: `internal/cli/update_check.go`
- interface: `internal/cli/doctor.go`
- interface: `internal/cli/baseline_update.go`
- creates: `internal/cli/codex_roles.go`
- creates: `internal/cli/codex_roles_test.go`
- creates: `internal/cli/model_recommendations.go`
- interface: `internal/cli/authoring_models_test.go`
- interface: `internal/cli/authoring_reports_test.go`
- interface: `internal/cli/baseline_update_test.go`
- interface: `internal/cli/update_check_test.go`
- interface: `internal/cli/doctor_test.go`
- interface: `docs/user-guide/commands/doctor.md`
- interface: `docs/user-guide/commands/update.md`
- interface: `docs/user-guide/commands/baseline.md`
- interface: `docs/user-guide/commands/skills.md`
- interface: `CONTEXT.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- Doctor's lines, the Update Check's `authoringModels` report and texts, the `roundfix skills check` lines, and the preview, result and JSON of `roundfix baseline update` — consumers: `./internal/cli`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; nice go test -count=1 -v -run '^(TestCodexFolderTrustedReadsBothForms|TestDoctorCodexRolesReadsTheFolderTrust|TestAuthoringReportsNameEachHarness|TestBaselineUpdateShowsModelRecommendations|TestBaselineUpdateRecommendationsKeepThePlan)$' ./internal/cli > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestCodexFolderTrustedReadsBothForms TestDoctorCodexRolesReadsTheFolderTrust TestAuthoringReportsNameEachHarness TestBaselineUpdateShowsModelRecommendations TestBaselineUpdateRecommendationsKeepThePlan; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done; nice go test -count=1 -tags docscontract ./internal/docscontract ./internal/cli` — expected: exit 0.
- `grep -F -- '**Codex Folder Trust**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Codex Folder Trust\*\*(:| —( |$))' && grep -q 'codex-roles' docs/user-guide/commands/doctor.md && grep -q 'modelRecommendations' docs/user-guide/commands/baseline.md` — expected: exit 0.

## References

- `_prd.md` → User Stories 4, 6 and 7, Core Features 8, 13, 14 and 15, Success Metrics 4, 6 and 7.
- `_techspec.md` → Build Order 5, API Contracts 5, 6 and 7, Interfaces (`codexFolderTrusted`, `doctorCodexRolesResult`, `buildModelRecommendations`), Data Models (the `modelRecommendations` block, invariants 6 and 7), Testing Approach (Reports, Doctor and the block).
- ADR-0181, ADR-0415, ADR-0416, ADR-0444, ADR-0462, ADR-0465, ADR-0499, ADR-0500.
