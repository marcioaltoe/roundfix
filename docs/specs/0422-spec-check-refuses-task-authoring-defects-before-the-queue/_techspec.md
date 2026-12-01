---
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
prd: _prd.md
created: 2026-12-01
---

# `spec check` refuses Task authoring defects before the queue — Technical Spec

## Executive Summary

The four stops reported by legatus have two causes. `deliver start` never runs the check that `deliver plan` and the first revalidation run, so a Spec the strict check refuses enters the queue and parks later. And three classes of Task text escape the checker: a test selector that may match nothing, a closed path list beside a Task's new files, and a resource ceiling with no build named. The design moves the existing strict check into `deliver start` and adds three text-and-tree detectors beside the Task-level detectors in `internal/speccheck`, with no model, no new probe and no new command. The trade-off it accepts is that two of the detectors are gaps by heuristic: they can flag a command or a sentence that would have been harmless, and the author answers with one more `grep` or one more word, which is cheaper than a parked Run.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. New finding codes join the `SC-` family as constants, and the ADRs take 0455 and 0456. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0093, ADR-0148, ADR-0182, ADR-0265, ADR-0315, ADR-0280, ADR-0442 and ADR-0342 bind the design; this Spec writes ADR-0455 and ADR-0456; the others listed under ADR Alternatives do not apply. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — nine Governed Paths change: the stage table, the corpus golden and its pinned copy. express maintainer authorization: the maintainer's decision of 2026-12-01, "Sim, com os 3 caminhos (Recomendado)" (ai-memory message `01a233a9-af48-7ea2-93df-f6bf76111c40`). Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0422-spec-check-refuses-task-authoring-defects-before-the-queue/_authorization.md`; bounded files: `internal/speccheck/coherence.go`, `internal/docscontract/testdata/corpus-golden.json`, `internal/spec/archive_layout_characterization_test.go`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/references/spec.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`; the six skill paths by the maintainer's decision of 2026-12-01, "Sim, os 6 arquivos (Recomendado)" (ai-memory message `01a233b7-d309-77d1-8951-9c1bdc5ae88d`).

## System Architecture

Everything extends two existing modules.

- **Queue entry** (`internal/cli/deliver.go`, `runDeliverStart`). After the authorization refusals and before the readiness checks, it calls `strictSpecFindings` (`internal/cli/deliver_plan.go`), the function `deliver plan` and `Revalidate` already use, for each slug whose `requires` names no other slug of the same command. A Spec that waits on an earlier Spec of the same queue keeps the Delivery Revalidation against its own starting main, because its findings may depend on files that earlier Spec adds. Any finding refuses the command with the slugs and their codes. The queue is not created, so nothing is written.
- **Spec Consistency Check** (`internal/speccheck`). Three detectors join the per-Task loop in `detectTaskCoverageAndContextReferences` (`citations.go`), after the existing `VacuousVerificationCommands` and `ContradictoryRequirements` calls, and so inherit its skip of completed Tasks:
  - `UnprovenTestSelectors(task)` in `verification.go`: a `go test` command with `-run`, or a `cargo test` command with a name filter, that does not also hold a `grep` for the runner's pass line: the literal `--- PASS` for Go, `... ok` for Cargo. The check reads the whole command, so a loop that greps each name from a captured output counts as proof. Gap, code `SC-VERIFY-SELECTOR-UNPROVEN`.
  - `VacuousVerificationCommands(task)` widened in `verification.go`: a command whose every `&&` part is either `test -z "$(gofmt -l …)"` or `go vet …` is vacuous. Error, existing code `SC-VERIFY-VACUOUS-COMMAND`.
  - `ExclusivePathRequirements(task, repoRoot)` in a new file `requirement_paths.go`: a `## Requirements` line that states MUST together with a closing word (`only`, `só`, `somente`, `apenas`) and two or more backticked paths. It is reported when another backticked path cited in the same Task's Context, Requirements or References does not exist under `repoRoot` and is neither in the list nor under a listed directory. Error, code `SC-REQUIREMENT-PATHS-EXCLUSIVE`.
  - `UnnamedMeasuredBuild(task)` in the same new file: a Requirement that pairs a memory or time word with a number and a unit (`KB`, `MB`, `MiB`, `GB`, `ms`, `s`) and does not name a build (`-race`, `race detector`, `binary`, `binário`, `build`). Gap, code `SC-MEASUREMENT-BUILD-UNNAMED`.
- The stage table `stagedDetectors` (`coherence.go`) lists the three new codes as `StageTasks`, so `--stage techspec` reports them skipped, not clean.

The Daemon's settlement check and the revalidation call `speccheck.Check`, so they gain the detectors with no change.

## Implementation Design

### Interfaces

```go
// internal/speccheck/verification.go
const CodeVerifySelectorUnproven = "SC-VERIFY-SELECTOR-UNPROVEN"
func UnprovenTestSelectors(task spec.Task) []string // commands, in order

// internal/speccheck/requirement_paths.go
const CodeRequirementPathsExclusive = "SC-REQUIREMENT-PATHS-EXCLUSIVE"
const CodeMeasurementBuildUnnamed  = "SC-MEASUREMENT-BUILD-UNNAMED"
func ExclusivePathRequirements(task spec.Task, content []byte, repoRoot string) []Finding
func UnnamedMeasuredBuild(task spec.Task, path string) []Finding

// internal/cli/deliver.go, inside runDeliverStart
// for each slug: findings, err := strictSpecFindings(specsRoot.Path, loaded.GitRoot, slug)
// refusal: "Delivery Queue contains Specs that spec check refuses:\n  <slug>: <codes>\n..."
```

### Data Models

None. No record, store or configuration key changes.

### API Contracts

1. API Contract: `roundfix deliver start <slug>...` refuses with exit `2` and the preflight failure block when the strict check finds anything in a named Spec that requires no other named Spec. The reason names each refusing Spec on its own line with its finding codes, sorted and comma-separated, and ends with the `spec check` command to run. On a refusal, no queue, Run, worktree or branch is created. Without findings, the command behaves as today.
2. API Contract: `roundfix spec check` keeps its report format and exit codes. The new codes appear as ordinary findings. `SC-VERIFY-SELECTOR-UNPROVEN` and `SC-MEASUREMENT-BUILD-UNNAMED` are gaps, which `--strict` promotes; `SC-REQUIREMENT-PATHS-EXCLUSIVE` and the widened `SC-VERIFY-VACUOUS-COMMAND` are errors.

### Surface Transcripts

1. Surface Transcript: `deliver start` refuses a Spec the strict check refuses. The command run the Task copies from is the existing refusal of `deliver start` for a missing Spec, measured on `24d2e7ae`; the reason lines follow the existing authorization refusal of the same command.

   ```transcript
   $ roundfix deliver start <slug>
   stdout:
   stderr:
   Preflight failed

   Reason:
     Delivery Queue contains Specs that spec check refuses:
     <slug>: SC-TRANSCRIPT-UNGATED
   Run 'roundfix spec check <slug> --strict' to see each finding

   No side effects:
     Roundfix did not create a Run, fetch Review Source issues, start an Agent, commit, or push.

   Usage:
     Run 'roundfix deliver start --help' for usage.
   exit: 2
   ```

## Coverage Map

- Goal 1, Core Feature 1, Success Metric 1, Surface Transcript 1 → queue entry in `runDeliverStart`, `strictSpecFindings`.
- Goal 2, Core Feature 2, Success Metric 2 → `UnprovenTestSelectors`.
- Goal 2, Core Feature 3, Success Metric 3 → `VacuousVerificationCommands`.
- Goal 3, Core Feature 4, Success Metric 4 → `ExclusivePathRequirements`.
- Goal 4, Core Feature 5, Success Metric 5 → `UnnamedMeasuredBuild`.
- Goal 5, Core Feature 6, Success Metric 6 → the `write-tasks` skill, the glossary, ADR-0455, ADR-0456, the stage table and the corpus golden.
- Success Metric 7 → the fixtures of each detector's test, copied from `references/sources.md` section 2, and the QA gate.

Deviations from the PRD:

- Non-Goal "a Task with no Verification command": the adopted entry of 2026-12-01 asked for a finding. The Task keeps refusing at load with `Task "<id>" has no Verification commands`, in `spec check` and in `deliver start` (`internal/spec/errors.go`, `MissingVerificationError`). The Legatus stop that the decision calls an empty Verification was a selector that matched nothing, covered by Core Feature 2 (delegated decision of 2026-12-01).
- Core Feature 3: the adopted entry of 2026-11-20 expected the authoring probe and the Daemon to agree on that command. The cause was never measured. The Legatus account explains it as a difference of graph position: the probe runs on HEAD, and the Daemon runs after the earlier Tasks. This Spec makes the command's class refused by text, which holds in both places, and does not change either probe (PRD Non-Goals).

## Absence Evidence

1. The `deliver start` strict check — command: `grep -n "strictSpecFindings" internal/cli/*.go`; result: called in `deliver_plan.go` and `deliver_revalidate.go` only, never in `deliver.go`.
2. `SC-VERIFY-SELECTOR-UNPROVEN` and `UnprovenTestSelectors` — command: `grep -rn "SELECTOR\|no tests to run\|--- PASS" internal/speccheck --include=*.go`; result: no detector reads a test selector or its pass line.
3. `SC-REQUIREMENT-PATHS-EXCLUSIVE` and `ExclusivePathRequirements` — command: `grep -rni "only\b\|exclusive" internal/speccheck/coherence.go`; result: `ContradictoryRequirements` pairs MUST with MUST NOT only, and no detector reads a closed path list.
4. `SC-MEASUREMENT-BUILD-UNNAMED` and `UnnamedMeasuredBuild` — command: `grep -rni "race\|measure\|MiB" internal/speccheck --include=*.go`; result: only comments, no detector.
5. `requirement_paths.go` — command: `ls internal/speccheck/requirement_paths.go`; result: no such file.

## ADR Alternatives

- ADR-0093: every new detector reads citations, Requirement text and the tree's paths, never infers intent. The exclusive-path rule tests the existence of a cited path, which is a citation fact, rather than judging the verbs around it.
- ADR-0148: the one prober stays as it is. The new Verification detectors are static and judge each command, the Daemon's unit, as `VacuousVerificationCommands` already does.
- ADR-0182: the settlement check calls `speccheck.Check` and gains the detectors. A gap the baseline already held before the Agent ran stays excused, so a Task in delivery is never failed for text it did not write.
- ADR-0265: the corpus golden lists each new code at 0, and every active Spec stays free of errors.
- ADR-0315: the same kind of rule, a test selector refused at authoring by reading the command; the new selector rule reads Go and Cargo where ADR-0315 reads pytest, and neither executes the command.
- ADR-0280: task_01 changes a guide page and records its own surface fingerprint in the same Task.
- ADR-0442: the seven Delegated Decisions of the PRD were adopted under the project's Authoring Question Preference, as it allows, and none is reserved.
- ADR-0342: unchanged; every Task of this Spec settles on the repository Verification.
- ADR-0455: written by task_01; it records the refusal in `deliver start` and rejects refusing every named Spec.
- ADR-0456: written by task_03; it records the three authoring rules and rejects asking the advisory judge.
- ADR-0200: not applicable — no detector asks the judge, and Jev stays advisory.
- ADR-0406: not applicable — the authoring probe's checkout preparation does not change.
- ADR-0156: not applicable — no new promise kind is declared.
- ADR-0168: not applicable — the related-ADR rule is not changed.
- ADR-0176: not applicable — the citation checks' sources do not change.
- ADR-0183: not applicable — no Claim Receipt rule changes.
- ADR-0276: not applicable — no offline row or byte invariant rule changes.
- ADR-0377: not applicable — the rule on which ADRs draw others in is not changed.
- ADR-0453: not applicable — no time rule is touched.

## Integration Points

None outside the repository. The detectors read the Spec files and stat paths under the repository root.

## Testing Approach

- Each detector gets a table test beside its file (`verification_test.go`, `requirement_paths_test.go`). One row's defective text is copied from `references/sources.md` section 2, and one fixed row is copied from the same source. The vacuous row uses the command quoted in the adopted 2026-11-20 entry.
- The queue entry gets one CLI test over a temporary repository with a Spec whose QA Task leaves a Surface Transcript ungated. It asserts Surface Transcript 1 whole by name, and asserts that no queue file exists after the call. A second case with the transcript gated proves the queue is created.
- The corpus golden and its pinned copy take the three new codes at 0, with a sentence in `update`. `TestCheckActiveCorpusHasNoErrors` proves the live Specs, this one included, stay clean.

## Build Order

1. `deliver start` runs the strict check and refuses with Surface Transcript 1; ADR-0455; the command guide page `deliver` and the Roundfix skill's `deliver` reference replace the sentence that says a strict finding does not refuse start.
2. `UnprovenTestSelectors` and the widened `VacuousVerificationCommands`, with their stage-table rows and corpus-golden entries (depends on: 1, because both steps' Verifications run `spec check` on fixtures and step 1's refusal must already show in the queue path the QA reproduces).
3. `ExclusivePathRequirements` and `UnnamedMeasuredBuild`, their stage-table rows and corpus-golden entries, ADR-0456 and the glossary (depends on: 2, because both change `coherence.go` and the corpus golden).
4. The `write-tasks` skill states how to write a selector proof, a path list and a measured build, with its owned-skill version raise (depends on: 3, so the skill names codes that exist).
5. Final QA gate (depends on: 1, 2, 3, 4).

## Risks & Considerations

- A `go test -run` without a pass-line proof is common in adopters' active Specs. After the update, their strict check reports it, and `deliver start` refuses until the author adds the `grep`. The skill change and the finding's Fix text give the exact form. The release notes must say so, under its own decision.
- The closed-list heuristic can miss a list written without a closing word, and it can flag a cited path that the Task only reads, when that path does not exist yet. A cited path that does not exist and that the Task only reads is itself a defect for the Task's References, so the false positive is narrow.
- Portuguese Specs: the closing words and the build words include Portuguese forms, because the reporting Spec was written in Portuguese.
- Performance: the new checks are string scans plus one `stat` per cited path, which is negligible beside the probe.

## Glossary

- adds: **Measured Build**

## Decisions

- Delegated Decision of 2026-12-01: Where does the queue refuse a Spec the strict check refuses?
- Delegated Decision of 2026-12-01: Does `deliver start` refuse a Spec that requires an earlier Spec of the same queue?
- Delegated Decision of 2026-12-01: What severity does a test selector without a match proof carry?
- Delegated Decision of 2026-12-01: What proves that a selected test ran?
- Delegated Decision of 2026-12-01: How does the check tell a closed path list from a Task's new files?
- Delegated Decision of 2026-12-01: What does the measured-build check demand?
- Delegated Decision of 2026-12-01: Does a Task with no Verification command become a finding?
- `deliver start` refuses what the strict check refuses. See ADR-0455.
- A Task proves the tests it selects, keeps its path list open to its new files and names the build it measures. See ADR-0456.
