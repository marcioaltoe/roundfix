---
task: task_02
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
status: completed
type: backend
complexity: medium
---

# Task 02: `spec check` reports a test selector without a pass proof and a formatter-and-vet Verification

## Overview

This Task delivers `_techspec.md` → Build Order 2. It answers two findings. The first is the stop reported by legatus on 2026-12-01, `references/sources.md` section 2, item 2: a `go test -run` Verification exits zero when no test matches, so the Daemon refused it as vacuous after an earlier Task had created the package. The second is the Backlog Entry of 2026-11-20 adopted by this Spec, [the vacuous Verification spec check called honest](references/2026-11-20-spec-check-called-honest-a-verification-the-daemon-refused-as-vacuous.md): a command made of `test -z "$(gofmt -l …)"` and `go vet`. After this Task, `spec check` reports the first as a gap and the second as an error, before the queue.

This Task is shaped by Delegated Decision of 2026-12-01: What severity does a test selector without a match proof carry?; Delegated Decision of 2026-12-01: What proves that a selected test ran?.

## Requirements

1. MUST add `CodeVerifySelectorUnproven = "SC-VERIFY-SELECTOR-UNPROVEN"` and `UnprovenTestSelectors(task spec.Task) []string` to `internal/speccheck/verification.go`, as `_techspec.md` → Interfaces sketches. It returns, in order, each Verification command that:
   - holds a `go test` invocation with a `-run` flag and does not also hold `grep` and the literal `--- PASS`; or
   - holds a `cargo test` invocation with a test-name filter and does not also hold `grep` and the literal `... ok`.
   The check reads the whole command text, so a loop that greps each name from captured output counts as proof (Delegated Decision of 2026-12-01: What proves that a selected test ran?). It executes no command.
2. MUST report each returned command in the per-Task loop of `detectTaskCoverageAndContextReferences` (`internal/speccheck/citations.go`), beside the existing `VacuousVerificationCommands` call and under its skip of completed Tasks and of the QA gate. Each report is one finding with `SeverityGap` (Delegated Decision of 2026-12-01: What severity does a test selector without a match proof carry?), `Where` naming the Task file, and a `Fix` that shows the proof form of `references/sources.md` section 2, the Legatus fix of PR #13.
3. MUST widen `VacuousVerificationCommands` so that a command is also vacuous when every part joined by `&&` is either `test -z "$(gofmt -l …)"` or `go vet …`. The command quoted in the adopted 2026-11-20 entry is reported with the existing code `SC-VERIFY-VACUOUS-COMMAND`, an error. Every command it reported before is still reported, and a `gofmt` or `go vet` part beside any other part is not.
4. MUST list `CodeVerifySelectorUnproven` as `StageTasks` in `stagedDetectors` (`internal/speccheck/coherence.go`), so `--stage techspec` reports it skipped.
5. MUST add `"SC-VERIFY-SELECTOR-UNPROVEN": 0` to `internal/docscontract/testdata/corpus-golden.json`, with one sentence in its `update` text, and to the pinned copy in `internal/spec/archive_layout_characterization_test.go`. Change nothing else in either file. These are the Governed Paths `_authorization.md` bounds.
6. MUST add `internal/speccheck/verification_selector_test.go`, whose tests each begin with `t.Parallel()`:
   - `TestUnprovenTestSelectorsReportsASelectorWithoutAPassProof`, a table with: the `task_04.md` line before Legatus PR #13 (reported); the line after it (silent); a `go test` without `-run` (silent); a `cargo test some_name` (reported); the same command piped into `grep` for `test some_name ... ok` (silent);
   - `TestVacuousVerificationCommandsReportsAFormatterAndVetCommand`, with the 2026-11-20 command (reported), `go vet ./x && go test ./x` (silent), and the existing cleanliness rows of `VacuousVerificationCommands`' current test (unchanged);
   - `TestSpecCheckReportsAnUnprovenSelectorAsAGapAndStrictRefusesIt`, through `speccheck.Check` over a temporary Spec: the finding is a gap, and `PromoteGaps` turns it into an error.
7. MUST add `SC-VERIFY-SELECTOR-UNPROVEN` to the finding list of `.agents/skills/roundfix/references/spec.md`, beside `SC-VERIFY-VACUOUS-COMMAND`, saying what it reports and the proof that silences it, and extend the `SC-VERIFY-VACUOUS-COMMAND` description with the formatter-and-vet case. Then run `make skills-sync` and the `-record-skill-versions` step, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, and hand-edit none of their outputs.
8. MUST keep every active Spec of this repository free of errors, this Spec included. A fixture of another package's test that the new gap now refuses keeps its assertion; its Verification text gains the proof.

## Subtasks

- [ ] Add the selector detector and wire it as a gap.
- [ ] Widen the vacuous detector to formatter-and-vet commands.
- [ ] Register the code in the stage table, the corpus golden and its pinned copy.
- [ ] Add the three tests from the Legatus and 2026-11-20 commands.
- [ ] Describe both codes in the skill reference, then sync and record the version.

## Acceptance Criteria

- [ ] A `go test -run` or `cargo test` filter without a pass-line `grep` is a gap that `--strict` refuses. The Legatus fixed line is silent.
- [ ] The 2026-11-20 command is reported `SC-VERIFY-VACUOUS-COMMAND`, and every command reported before still is.
- [ ] The corpus golden lists the new code at 0, its pinned copy agrees, and no active Spec carries an error.
- [ ] The skill reference and its mirror describe both codes, and both `SKILL.md` copies carry the next recorded version.

## Context

- instruction: `internal/speccheck/verification_test.go`
- instruction: `internal/docscontract/corpus_test.go`
- interface: `internal/speccheck/verification.go`
- interface: `internal/speccheck/citations.go`
- interface: `internal/speccheck/coherence.go`
- interface: `internal/docscontract/testdata/corpus-golden.json`
- interface: `internal/spec/archive_layout_characterization_test.go`
- interface: `.agents/skills/roundfix/references/spec.md`
- interface: `skills/roundfix/references/spec.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- creates: `internal/speccheck/verification_selector_test.go`

## Consumers

- the Spec Consistency Check's findings — consumers: `./internal/speccheck`, `./internal/spec`, `./internal/daemon`, `./internal/delivery`, `./internal/cli`
- the corpus golden — consumers: `./internal/docscontract`
- the owned Roundfix skill, its mirror and the owned-skill version record — consumers: `./skills`

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^(TestUnprovenTestSelectorsReportsASelectorWithoutAPassProof|TestVacuousVerificationCommandsReportsAFormatterAndVetCommand|TestSpecCheckReportsAnUnprovenSelectorAsAGapAndStrictRefusesIt)$' ./internal/speccheck 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for name in TestUnprovenTestSelectorsReportsASelectorWithoutAPassProof TestVacuousVerificationCommandsReportsAFormatterAndVetCommand TestSpecCheckReportsAnUnprovenSelectorAsAGapAndStrictRefusesIt; do printf '%s\n' "$out" | grep -q -- "--- PASS: $name" || { printf 'missing PASS: %s\n' "$name" >&2; exit 1; }; done` — expected: exit 0, and each test passes by name.
- `grep -q 'SC-VERIFY-SELECTOR-UNPROVEN' internal/docscontract/testdata/corpus-golden.json && go test -count=1 -timeout 20m -tags docscontract ./internal/docscontract && go test -count=1 -timeout 20m ./internal/speccheck ./internal/spec ./internal/daemon ./internal/delivery ./internal/cli` — expected: exit 0, the golden lists the code, the corpus and every package that reads findings pass.
- `grep -q 'SC-VERIFY-SELECTOR-UNPROVEN' skills/roundfix/references/spec.md && go test -count=1 -timeout 20m ./skills` — expected: exit 0, the mirror describes the code and the skill contracts pass.

## References

- `_prd.md` → Goals; Core Feature 2; Core Feature 3; Success Metric 2; Success Metric 3; Success Metric 7; Decisions
- `_techspec.md` → System Architecture; Interfaces; API Contract 2; Coverage Map; Testing Approach; Build Order 2; Decisions
- `_authorization.md` → Limits
- [`references/sources.md`](references/sources.md), section 2 (reported by legatus, 2026-12-01)
- [`references/2026-11-20-spec-check-called-honest-a-verification-the-daemon-refused-as-vacuous.md`](references/2026-11-20-spec-check-called-honest-a-verification-the-daemon-refused-as-vacuous.md) (finding of 2026-11-20)
- ADR-0093, ADR-0148, ADR-0406, ADR-0265


## Result

Skills loaded: implement-task, coding-guidelines, golang-testing, testing-boss, no-workarounds, tech-writer, evidence-gate.

Implemented this Task's static Verification checks. No Task status, Task Graph, or other Task file was edited; declared Verification remains for the Daemon.

- Selector proof: `UnprovenTestSelectors` returns unproved Go/Cargo commands in order, including tests inside captured-output substitutions. The per-Task check reports `SC-VERIFY-SELECTOR-UNPROVEN` as a gap with the Task's Verification line and the Legatus proof form; completed Tasks and the QA gate are excluded. `PromoteGaps` makes the finding an error. The stage registry reports the detector skipped for TechSpec authoring.
- Vacuous commands: formatter cleanliness and vet-only `&&` chains now report `SC-VERIFY-VACUOUS-COMMAND`; a behavioral assertion beside either remains silent. The adopted formatter-and-vet command and every existing cleanliness table row are covered. Existing pytest-selector tests in the already-present `verification_selector_test.go` remain intact.
- Corpus: the golden and pinned copy gained only the zero-valued code and matching update sentence. The corpus test's explicit code registry also gained the code so the zero entry is actually compared. Focused corpus checks report no active-Spec errors, including this Spec, and the pinned-golden check passes.
- Skill: the canonical reference and mirror describe both findings and the proof forms. Sanctioned sync and version recording raised both `SKILL.md` copies to `0.1.291`; no generated output was hand-edited. Skill coverage recording and the required digest regeneration produced no additional changes.

Focused evidence:

- Before implementation, the selector regression failed to compile because `UnprovenTestSelectors` and `CodeVerifySelectorUnproven` were absent. An added captured-output negative case then exposed an omission, which was repaired by inspecting command-substitution bodies.
- `go test ./internal/speccheck -run 'Test(UnprovenTestSelectors|VacuousVerificationCommandsReports|SpecCheckReportsAnUnprovenSelector|SubsumedSelector|VacuousVerificationCommandIsCaught)' -count=1` — exit 0 after the last detector edit. Covers the three required tests, lifecycle/stage behavior, original cleanliness rows, preserved pytest coverage, Cargo options, and captured Go output.
- `go test -tags docscontract ./internal/docscontract -run '^(TestCheckCorpusGolden|TestCheckActiveCorpusHasNoErrors)$' -count=1` — exit 0 after the last detector edit.
- `go test ./internal/spec -run '^TestArchiveLayoutCharacterizationPinsCorpusGoldenAfterSpec0095$' -count=1` — exit 0.
- `make skills-sync` and `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` — exit 0; both reference and SKILL mirrors compare equal.
- `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` — exit 0. `make baseline-digests` — exit 0, changed false.
- `go test ./internal/cli -run 'DeliverStart.*Spec|DeliverStart.*Transcript|Implement' -count=1` — exit 0.
- `go test ./internal/daemon ./internal/delivery ./internal/cli -run 'SpecCheck|Consistency|Revalidat|Strict' -count=1` — exit 0 after the last detector edit; no fixture assertion needed changing.
- Final Go formatting inspection and `git diff --check` — exit 0, no output.

The initial worktree already had a change to this Task's status; that field was preserved. The executor required approved physical-checkout access because its configured writable root traverses a symlink. No commit, push, or Pull Request was performed.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `internal/docscontract/corpus_test.go`

## Carry-forward provenance

- Source Run: `run_20261201T233608Z_0e328f8b10293e9d`
- Source commit: `276ab25486761665999ca73923e2dfc9502551da`
