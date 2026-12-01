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
- Active ADR obligations: applicable — ADR-0093, ADR-0148, ADR-0182, ADR-0265, ADR-0315, ADR-0280 and ADR-0342 bind the design; this Spec writes ADR-0455 and ADR-0456; the others listed under `## ADR Alternatives

- ADR-0093: every new detector reads citations, Requirement text and the tree's paths, never infers intent. The exclusive-path rule tests the existence of a cited path, which is a citation fact, rather than judging the verbs around it.
- ADR-0148: the one prober stays as it is. The new Verification detectors are static and judge each command, the Daemon's unit, as `VacuousVerificationCommands` already does.
- ADR-0182: the settlement check calls `speccheck.Check` and gains the detectors. A gap the baseline already held before the Agent ran stays excused, so a Task in delivery is never failed for text it did not write.
- ADR-0265: the corpus golden lists each new code at 0, and every active Spec stays free of errors.
- ADR-0315: the same kind of rule, a test selector refused at authoring by reading the command; the new selector rule reads Go and Cargo where ADR-0315 reads pytest, and neither executes the command.
- ADR-0280: task_01 changes a guide page and records its own surface fingerprint in the same Task.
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
