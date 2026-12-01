---
task: task_03
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
status: pending
type: backend
complexity: high
---

# Task 03: `spec check` reports a closed path list beside new files and an unnamed measured build

## Overview

This Task delivers `_techspec.md` → Build Order 3. It answers the two other stops reported by legatus on 2026-12-01, `references/sources.md` section 2. Item 3: Requirement 13 of `task_03.md` allowed changing "only" two files while the same Task asked for new ones, and the Agent stopped without writing code. The last item of What to do: a memory ceiling passed under `go test` and broke under `make verify` with `-race`, because the Task never named the build it measured. After this Task, `spec check` reports the first as an error and the second as a gap. ADR-0456 and the glossary record the three Task authoring rules of this Spec.

This Task is shaped by Delegated Decision of 2026-12-01: How does the check tell a closed path list from a Task's new files?; Delegated Decision of 2026-12-01: What does the measured-build check demand?.

## Requirements

1. MUST create `internal/speccheck/requirement_paths.go` with `CodeRequirementPathsExclusive = "SC-REQUIREMENT-PATHS-EXCLUSIVE"`, `CodeMeasurementBuildUnnamed = "SC-MEASUREMENT-BUILD-UNNAMED"`, `ExclusivePathRequirements` and `UnnamedMeasuredBuild`, as `_techspec.md` → Interfaces sketches:
   - `ExclusivePathRequirements` reads each `## Requirements` line of the Task that holds `MUST`, a closing word (`only`, `só`, `somente`, `apenas`, matched as whole words without regard to case) and two or more backticked repository paths. It reports one `SeverityError` finding when another backticked repository path cited in the Task's Context, Requirements or References does not exist under the repository root, is not in that list and lies under no listed directory (Delegated Decision of 2026-12-01: How does the check tell a closed path list from a Task's new files?). `Where` names the Requirement's line, and `Summary` names the first such path.
   - `UnnamedMeasuredBuild` reports one `SeverityGap` finding for each Requirement line that pairs a memory or time word (`memory`, `memória`, `RSS`, `heap`, `allocation`, `time`, `tempo`, `latency`, `duration`, `duração`) with a number followed by `KB`, `MB`, `MiB`, `GB`, `GiB`, `ms` or `s`, and names no build: neither `-race`, `race detector`, `binary`, `binário`, `build` nor `make` (Delegated Decision of 2026-12-01: What does the measured-build check demand?).
   Both read text and stat paths only, and execute no command.
2. MUST call both in the per-Task loop of `detectTaskCoverageAndContextReferences` (`internal/speccheck/citations.go`), after `ContradictoryRequirements`, under its skip of completed Tasks.
3. MUST list both codes as `StageTasks` in `stagedDetectors` (`internal/speccheck/coherence.go`), and add `"SC-REQUIREMENT-PATHS-EXCLUSIVE": 0` and `"SC-MEASUREMENT-BUILD-UNNAMED": 0` to `internal/docscontract/testdata/corpus-golden.json`, with one sentence in its `update` text, and to the pinned copy in `internal/spec/archive_layout_characterization_test.go`. Change nothing else in those files.
4. MUST add `internal/speccheck/requirement_paths_test.go`, whose tests each begin with `t.Parallel()`:
   - `TestExclusivePathRequirementsReportsAClosedListBesideNewFiles`, over a temporary repository holding `go.mod`, `go.sum` and `cmd/legatus/install.go`. The Requirement 13 before Legatus PR #14, quoted in `references/sources.md` section 2, beside a Context that creates `internal/firebird/reader.go`, is reported. The text after PR #14 is silent, and a closed list whose other cited paths all exist is silent.
   - `TestUnnamedMeasuredBuildReportsACeilingWithoutItsBuild`: a Requirement that keeps the agent's memory under a ceiling in megabytes and names no build is reported; the same Requirement naming the product binary, and the same naming the race detector flag, are silent; a Requirement with a number and no unit is silent. The test holds the literal texts; this Task file quotes none, so the detector never reads a ceiling here.
   - `TestSpecCheckReportsTheNewRequirementCodes`, through `speccheck.Check` over a temporary Spec: the path finding is an error, the build finding is a gap that `PromoteGaps` turns into an error.
5. MUST create `docs/adr/0456-a-task-proves-its-selected-tests-keeps-its-path-list-open-and-names-its-measured-build.md`, titled `A Task proves its selected tests, keeps its path list open and names its measured build`, with the lifecycle header of `docs/agents/docs-layout.md`, `status: accepted` and `knowledge: true`. It states the three rules of `SC-VERIFY-SELECTOR-UNPROVEN`, `SC-REQUIREMENT-PATHS-EXCLUSIVE` and `SC-MEASUREMENT-BUILD-UNNAMED`, their severities, the Legatus stops as context and the rejected alternative of asking the advisory judge. Add its path to `.secondbrain-export` in sorted order.
6. MUST add the glossary entry **Measured Build** to `CONTEXT.md` through `domain-modeling`: the build a Task's resource ceiling is measured on, such as the product binary or a test binary built with the race detector, which the Task names beside the ceiling, linking ADR-0456.
7. MUST add both codes to the finding list of `.agents/skills/roundfix/references/spec.md`, beside `SC-REQUIREMENT-CONTRADICTORY`, then run `make skills-sync` and the `-record-skill-versions` step, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, and hand-edit none of their outputs.
8. MUST keep every active Spec of this repository free of errors, this Spec included.

## Subtasks

- [ ] Add the closed-path-list detector as an error.
- [ ] Add the measured-build detector as a gap.
- [ ] Register both codes in the stage table, the corpus golden and its pinned copy.
- [ ] Add the three tests from the Legatus Requirement 13 and the memory rehearsal.
- [ ] Write ADR-0456, its export line and the glossary entry Measured Build.
- [ ] Describe both codes in the skill reference, then sync and record the version.

## Acceptance Criteria

- [ ] The Legatus Requirement 13 before PR #14 is an error, the text after it is silent, and a closed list whose other paths exist is silent.
- [ ] A memory or time ceiling without a named build is a gap that `--strict` refuses. Naming the binary or `-race` silences it.
- [ ] The corpus golden lists both codes at 0, its pinned copy agrees, and no active Spec carries an error.
- [ ] ADR-0456 is accepted, knowledge-marked and exported once. **Measured Build** is defined and links it, and the skill reference and its mirror describe both codes at the next recorded version.

## Context

- instruction: `internal/speccheck/coherence_test.go`
- instruction: `internal/docscontract/corpus_test.go`
- interface: `internal/speccheck/citations.go`
- interface: `internal/speccheck/coherence.go`
- interface: `internal/docscontract/testdata/corpus-golden.json`
- interface: `internal/spec/archive_layout_characterization_test.go`
- interface: `CONTEXT.md`
- interface: `.secondbrain-export`
- interface: `.agents/skills/roundfix/references/spec.md`
- interface: `skills/roundfix/references/spec.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- creates: `internal/speccheck/requirement_paths.go`
- creates: `internal/speccheck/requirement_paths_test.go`
- creates: `docs/adr/0456-a-task-proves-its-selected-tests-keeps-its-path-list-open-and-names-its-measured-build.md`

## Consumers

- the Spec Consistency Check's findings — consumers: `./internal/speccheck`, `./internal/spec`, `./internal/daemon`, `./internal/delivery`, `./internal/cli`
- the corpus golden, the glossary, the decision records and the Standard Export List — consumers: `./internal/docscontract`
- the owned Roundfix skill, its mirror and the owned-skill version record — consumers: `./skills`

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^(TestExclusivePathRequirementsReportsAClosedListBesideNewFiles|TestUnnamedMeasuredBuildReportsACeilingWithoutItsBuild|TestSpecCheckReportsTheNewRequirementCodes)$' ./internal/speccheck 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for name in TestExclusivePathRequirementsReportsAClosedListBesideNewFiles TestUnnamedMeasuredBuildReportsACeilingWithoutItsBuild TestSpecCheckReportsTheNewRequirementCodes; do printf '%s\n' "$out" | grep -q -- "--- PASS: $name" || { printf 'missing PASS: %s\n' "$name" >&2; exit 1; }; done` — expected: exit 0, and each test passes by name.
- `grep -q 'SC-MEASUREMENT-BUILD-UNNAMED' internal/docscontract/testdata/corpus-golden.json && go test -count=1 -timeout 20m -tags docscontract ./internal/docscontract && go test -count=1 -timeout 20m ./internal/speccheck ./internal/spec ./internal/daemon ./internal/delivery ./internal/cli` — expected: exit 0, the golden lists the codes, and the corpus and every package that reads findings pass.
- `f=docs/adr/0456-a-task-proves-its-selected-tests-keeps-its-path-list-open-and-names-its-measured-build.md; test -f "$f" && grep -qx 'status: accepted' "$f" && grep -qx 'knowledge: true' "$f" && grep -qxF -- "$f" .secondbrain-export && grep -F -- '**Measured Build**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Measured Build\*\*(:| —( |$))' && grep -q 'SC-REQUIREMENT-PATHS-EXCLUSIVE' skills/roundfix/references/spec.md && go test -count=1 -timeout 20m ./skills` — expected: exit 0, the ADR is accepted and exported, the term is defined, the mirror describes the codes and the skill contracts pass.

## References

- `_prd.md` → Goals; Core Feature 4; Core Feature 5; Core Feature 6; Success Metric 4; Success Metric 5; Success Metric 6; Success Metric 7; Glossary; Decisions
- `_techspec.md` → System Architecture; Interfaces; API Contract 2; Coverage Map; Testing Approach; Build Order 3; Glossary; Decisions
- `_authorization.md` → Limits
- [`references/sources.md`](references/sources.md), section 2 (reported by legatus, 2026-12-01)
- [`references/2026-12-01-spec-check-passed-a-task-graph-with-an-empty-verification-and-contradictory-requirements.md`](references/2026-12-01-spec-check-passed-a-task-graph-with-an-empty-verification-and-contradictory-requirements.md) (finding of 2026-12-01)
- ADR-0093, ADR-0200, ADR-0265
