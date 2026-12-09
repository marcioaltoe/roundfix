---
task: task_02
spec: 0431-an-author-delegates-its-code-sweeps-to-the-researcher
status: completed
type: backend
complexity: high
---

# Task 02: Project Config declares the Reader Subagent and the new recommendation

## Overview

This Task delivers `_techspec.md` → Build Order 2 for code and configuration: the `reader` entry of the Authoring Model Declaration, its mapping to the generator, the Recommended Authoring Declaration with the decided values, this repository's declaration, the configuration guide that a contract test holds equal to it, and the generated Reader Subagent of this repository. The other guide pages are task_03.

## Requirements

1. MUST accept the `reader` entry of the Authoring Model Declaration for Claude Code with `model` and `reasoning_effort` and refuse a `fallback`, a `tools` list, any other key and an entry that declares nothing, with the four errors of `_techspec.md` → Interfaces; the unknown-key error names `reader` last.
2. MUST map the entry to the generator's `reader` entry, so a declared entry generates the Reader Subagent and prints `Generated subagent: .claude/agents/roundfix-reader.md` after the other generated names, as API Contract 2 says.
3. MUST set the Recommended Authoring Declaration to the table of `_techspec.md` → Data Models, rendering `reader` last; the Doctor Command and the Update Check print it as API Contract 3 says and write nothing, and their list of declared keys names `reader` after `research`.
4. MUST set the `skills.authoring` block of `.roundfixrc.yml` to the table's values, keeping the research entry's two extra tools, and leave its other blocks, `profiles` among them, as they are.
5. MUST make the first yaml block under `## Authoring models` of `docs/user-guide/configuration.md` equal the rendered recommendation and describe the `reader` entry beside `research` in that section; then run `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, never editing `docs/references/behavior-surfaces.json` by hand.
6. MUST regenerate this repository's subagent files with `go run -buildvcs=false ./cmd/roundfix skills install --target project`, never editing them by hand; the run writes `.claude/agents/roundfix-reader.md` and the new effort of the Idea author.
7. MUST cover it with tests, each new one calling `t.Parallel()` first unless it changes process state: `TestTheReaderEntryHoldsOnlyAModelAndAnEffort` in `internal/config`; the pinned recommendation constants of `internal/config` and `internal/cli` take the new values; `TestSurfaceTranscript2InstallGeneratesTheReaderSubagent` and `TestSurfaceTranscript3InstallRefusesAReaderFallback` in `internal/cli` through `runCLI`, each asserting its whole transcript of `_techspec.md` → Surface Transcripts; the existing `TestSurfaceTranscript1UpdateCheckRecommendsTheDeclaration` asserts Surface Transcript 1; the subtest `a_declaration_without_the_reader_entry_fails` of `TestTheRecommendedAuthoringDeclarationMatchesThisRepository`, whose comparison gains `reader`. No existing test function is renamed or removed.

## Subtasks

- [ ] Accept and validate the `reader` entry and map it to the generator.
- [ ] Set the recommendation and this repository's declaration.
- [ ] Update the configuration guide and record the surfaces.
- [ ] Regenerate the subagent files.
- [ ] Add and update the tests.

## Acceptance Criteria

- [ ] A `reader` entry with a model and an effort loads and generates the Reader Subagent; a fallback, a tool list, another key or an empty entry fails configuration loading with its error.
- [ ] The Doctor Command and the Update Check print the table's values with `reader` last, and this repository's declaration and configuration guide equal them.

## Context

- interface: `internal/config/authoring.go`
- interface: `internal/config/authoring_test.go`
- interface: `internal/config/authoring_recommendation.go`
- interface: `internal/config/authoring_recommendation_test.go`
- interface: `internal/cli/authoring_models.go`
- interface: `internal/cli/authoring_models_test.go`
- interface: `internal/cli/authoring_recommendation_test.go`
- interface: `internal/docscontract/authoring_recommendation_test.go`
- interface: `.roundfixrc.yml`
- interface: `docs/user-guide/configuration.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `.claude/agents/roundfix-idea-author.md`
- creates: `.claude/agents/roundfix-reader.md`

## Consumers

- the Project Config `reader` entry and the Recommended Authoring Declaration — consumers: `./internal/config`, `./internal/cli`, `./internal/docscontract`

## Verification

- `f="$(mktemp)"; for run in './internal/config TestTheReaderEntryHoldsOnlyAModelAndAnEffort' './internal/config TestRecommendedAuthoringDeclarationRendersValidProjectConfig' './internal/cli TestSurfaceTranscript2InstallGeneratesTheReaderSubagent' './internal/cli TestSurfaceTranscript3InstallRefusesAReaderFallback' './internal/cli TestSurfaceTranscript1UpdateCheckRecommendsTheDeclaration'; do set -- $run; go test -count=1 -timeout 30m -v -run "^($2)\$" "$1" > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -q -- "--- PASS: $2 " "$f" || { echo "missing test: $2"; exit 1; }; done; go test -count=1 -timeout 20m -tags docscontract -v -run '^TestTheRecommendedAuthoringDeclarationMatchesThisRepository$' ./internal/docscontract > "$f" 2>&1 || { cat "$f"; exit 1; }; grep -q -- '--- PASS: TestTheRecommendedAuthoringDeclarationMatchesThisRepository/a_declaration_without_the_reader_entry_fails ' "$f" || { echo 'missing subtest: a_declaration_without_the_reader_entry_fails'; exit 1; }; tr -s '[:space:]' ' ' < .claude/agents/roundfix-reader.md | grep -qF -- "tools: Read, Grep, Glob" || { printf 'missing phrase in %s: %s\n' .claude/agents/roundfix-reader.md "tools: Read, Grep, Glob" >&2; exit 1; }; tr -s '[:space:]' ' ' < .claude/agents/roundfix-reader.md | grep -qF -- "model: haiku" || { printf 'missing phrase in %s: %s\n' .claude/agents/roundfix-reader.md "model: haiku" >&2; exit 1; }; go test -count=1 -timeout 20m ./internal/config ./skills && go test -count=1 -timeout 30m ./internal/cli && go test -count=1 -timeout 20m -tags docscontract ./internal/docscontract` — expected: exit 0; the new tests and subtest pass by name, this repository's Reader Subagent holds the three tools on `haiku`, and the consuming packages pass.

## References

- `_prd.md` → Goals; User Story 3; Core Features 4 and 5; Success Metrics 3 and 4; Decisions
- `_techspec.md` → System Architecture; Interfaces (Reader entry); Data Models; API Contracts 1–3; Surface Transcripts 1–3; Invariants 2, 3 and 5; Testing Approach; Build Order 2
- ADR-0402, ADR-0415, ADR-0430, ADR-0441


## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-error-handling, golang-structs-interfaces, golang-testing, testing-boss, tech-writer, evidence-gate, roundfix.

- Reader configuration now accepts model and effort, rejects fallback, tools and unknown keys, rejects an empty declaration, and maps to the generator. Added parallel validation cases and full install success/refusal transcript tests.
- The recommendation renders reader last on haiku/low, uses high for Idea and the Opus authoring fallbacks, and returns a fresh reader copy. The repository declaration preserves profiles and additional research tools. Updated pinned CLI/config expectations and the configuration guide.
- The repository documentation contract compares reader and includes the missing-reader subtest. Existing test functions remain.
- Required generation: `go run -buildvcs=false ./cmd/roundfix skills install --target project` exited 0 and generated the reader after the other subagents; Idea now carries high effort. Generated files were not hand-edited.
- Required recording: `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` exited 0 and updated behavior-surfaces.json through its recorder.
- Focused acceptance evidence: `go test ./internal/cli ./internal/config -run 'TestSurfaceTranscript[123]|TestTheReaderEntry|TestRecommendedAuthoring' -count=1` reported both packages ok. This exercises reader validation, install transcripts, Update Check recommendation and recommendation loading/rendering.
- Focused equality evidence: `go test -tags docscontract ./internal/docscontract -run 'TestTheRecommendedAuthoringDeclarationMatchesThisRepository/' -count=1` reported ok, including repository, guide and missing-reader comparisons.
- `git diff --check` reported no whitespace errors. Initial worktree status contained only the Daemon-owned task-file change. No cross-project messages, commits, task-status edits or manifest edits were made. Declared Verification remains for the Daemon.

## Carry-forward provenance

- Source Run: `run_20261209T013524Z_7e47992b7aef021e`
- Source commit: `bf1475746a377b046a190001567b1fa671807996`
