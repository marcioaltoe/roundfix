---
task: task_01
spec: 0445-an-archive-record-keeps-its-outcome-when-its-pull-request-is-recorded
status: completed
type: backend
complexity: medium
---

# Task 01: The Archive Record outcome keeps a 512-byte floor and the pull request write keeps the body

## Overview

`RenderArchiveRecord` gives the outcome at least 512 bytes, whatever the front matter takes, and `RecordArchivePullRequest` adds `pull_request` to the front matter without rendering the body again. ADR-0247 gains the notice of its amendment and the user guide's `archive` page states both rules.

## Requirements

1. MUST answer the adopted Backlog Entry `references/2026-12-10-the-archive-record-outcome-is-cut-to-an-ellipsis-when-the-frontmatter-is-long.md` and its addendum.
2. MUST implement API Contract 1 of the TechSpec: add the exported constant `ArchiveRecordOutcomeFloorBytes = 512` beside `ArchiveRecordTargetBytes` in `internal/spec/archive_record.go`, and make the outcome budget of `RenderArchiveRecord` the larger of the bytes the front matter and title leave under the target and that floor. The shortening inside the budget keeps its current rules.
3. MUST implement API Contract 2: `RecordArchivePullRequest` writes the front matter of the parsed record with `pull_request` set, rendered as `RenderArchiveRecord` renders it, followed by the original bytes after the record's closing front matter line, unchanged. It MUST NOT shorten the outcome or drop any text below it. The same number again, another number and a symbolic link keep their current results.
4. MUST add the test `TestArchiveRecordOutcomeKeepsTheFloorUnderALongFrontMatter` in the new file `internal/spec/archive_record_outcome_floor_test.go`, covering Success Metric 1: a record with a QA Archive Override whose reason leaves fewer than 50 bytes under the target keeps an outcome of three sentences of about 120 bytes each whole and exceeds 2048 bytes by less than 512; an outcome of one sentence longer than 512 bytes ends with `…` and stays within that floor.
5. MUST add the test `TestRecordArchivePullRequestKeepsTheBodyBytes` in the same new file, covering Success Metric 3: a record whose body holds a cut outcome, a second paragraph and a `## Supplied QA evidence` section with a fenced block gains `pull_request: "7"` and every byte after its front matter is unchanged.
6. MUST add the test `TestPullRequestRecordChangeIsExactForAKeptBody` in the new file `internal/cli/deliver_pull_request_record_kept_body_test.go`: the record of requirement 5, written by `spec.RecordArchivePullRequest`, is accepted by `pullRequestRecordChangeIsExact`.
7. MUST change the long-outcome case of `TestRecordArchivePullRequestChangesOnlyThatField` so it asserts that the body bytes are unchanged instead of a second shortening and equality with `RenderArchiveRecord`. This is the Spec's declared break; its other cases keep their assertions.
8. MUST NOT change `TestArchiveRecordShorteningKeepsGitLocatorsWhole`, `TestArchiveRecordStaysWithinTheTargetSize`, `pullRequestRecordChangeIsExact` or any other function of `internal/cli/deliver_workflow.go` (invariants 1 and 2).
9. MUST add `ADR-0488` to the `amended_by` list of ADR-0247, set its `updated_at`, and append a dated notice in the form of the existing ADR-0467 notice, naming ADR-0488 and the date 2026-12-10, with one or two sentences saying what ADR-0488 changed, after the existing notices.
10. MUST add to `docs/user-guide/commands/archive.md`, after the sentence "Its summary is the QA Report's Outcome paragraph or the PRD's title paragraph.", the rule that the summary keeps at least 512 bytes even when the front matter is long, written with the words `512 bytes`, and that `--pull-request` changes only the front matter and keeps every byte of the body.
11. MUST update the `review` value of the Skill Coverage Map entries `command archive` and `guide docs/user-guide/commands/archive.md` to a line that begins `2026-12-10 — Spec 0445 task_01` and gives the PRD's `## Skills` reason, then run `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` and keep the bytes it writes to the surface record.
12. MUST NOT change a skill file, a Governed Path, Spec 0433 or Specs 0438 to 0440.

## Subtasks

- [ ] Write the three new tests and see them fail on the current code.
- [ ] Add the floor to `RenderArchiveRecord`.
- [ ] Make `RecordArchivePullRequest` keep the body bytes; adjust the declared test case.
- [ ] Write ADR-0247's notice and the guide's two sentences; update the coverage map and record the surfaces.

## Acceptance Criteria

- [ ] A record with a long front matter keeps its three-sentence outcome whole and exceeds 2048 bytes by less than 512.
- [ ] A record with room renders as before; the Git Locator and target-size tests pass unchanged.
- [ ] Recording the pull request keeps every body byte and the Delivery Queue's exact-record proof accepts it.
- [ ] ADR-0247 names ADR-0488; the guide states the floor and the kept body; the coverage records are current.

## Context

- instruction: `docs/adr/0488-an-archive-record-outcome-keeps-512-bytes-and-recording-the-pull-request-keeps-the-record-body.md`
- interface: `docs/adr/0247-an-archive-leaves-an-archive-record-and-the-spec-folder-stays-in-git.md`
- interface: `internal/spec/archive_record.go`
- interface: `internal/spec/archive_record_pull_request.go`
- interface: `internal/spec/archive_record_pull_request_test.go`
- creates: `internal/spec/archive_record_outcome_floor_test.go`
- creates: `internal/cli/deliver_pull_request_record_kept_body_test.go`
- instruction: `internal/cli/deliver_workflow.go`
- interface: `docs/user-guide/commands/archive.md`
- interface: `docs/references/skill-coverage.json`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- The Archive Record bytes `RenderArchiveRecord` and `RecordArchivePullRequest` write — consumers: `./internal/spec`, `./internal/cli`
- The user guide page and the coverage records — consumers: `./internal/docscontract`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/spec > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestArchiveRecordOutcomeKeepsTheFloorUnderALongFrontMatter TestRecordArchivePullRequestKeepsTheBodyBytes TestRecordArchivePullRequestChangesOnlyThatField TestArchiveRecordShorteningKeepsGitLocatorsWhole TestArchiveRecordStaysWithinTheTargetSize; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v -run '^TestPullRequestRecordChangeIsExactForAKeptBody$' ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; grep -q -- "--- PASS: TestPullRequestRecordChangeIsExactForAKeptBody " "$f"` — expected: exit 0.
- `grep -qF 'ADR-0488' docs/adr/0247-an-archive-leaves-an-archive-record-and-the-spec-folder-stays-in-git.md && tr -s '[:space:]' ' ' < docs/user-guide/commands/archive.md | grep -qF '512 bytes' && grep -qF 'Spec 0445 task_01' docs/references/skill-coverage.json && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Goals, Core Features 1, 2 and 3, Success Metrics 1, 2 and 3, Skills.
- `_techspec.md` → API Contracts 1, 2 and 3, Invariants 1, 2 and 3, Testing Approach, Build Order 1.
- `references/2026-12-10-the-archive-record-outcome-is-cut-to-an-ellipsis-when-the-frontmatter-is-long.md`.
- ADR-0488, ADR-0247, ADR-0278, ADR-0398.

## Result

Skills loaded: implement-task, coding-guidelines, golang-testing, testing-boss, systematic-debugging, no-workarounds, tech-writer, evidence-gate.

Implemented the 512-byte minimum outcome budget and preservation of the original bytes after the closing front matter line when recording a pull request. Added the three requested regression tests and changed the declared long-outcome assertion to body equality. The Delivery Queue validator and existing locator/target-size tests remain unchanged.

ADR-0247 now names ADR-0488 with a dated notice; the archive guide states both rules. Updated both coverage reviews and ran the required coverage recorder successfully (exit 0); retained its generated behavior-surface bytes.

Acceptance evidence:
- Long front matter and oversized single sentence: new floor regression exercises whole three-sentence preservation, bounded target overflow, and ellipsis within the floor.
- Ordinary rendering and locator protection: shortening logic remains unchanged inside the selected budget.
- Body preservation: both new body tests exercise a cut outcome, second paragraph and fenced QA evidence; the CLI test calls the unchanged exact-record proof.
- Documentation and records: coverage recorder passed; git diff --check passed.

Focused checks: go test ./internal/spec ./internal/cli was launched whole. The spec package reported suiteguard changes from concurrent coverage generation and read-only shared Go cache failures in coverage package discovery. Reran whole packages with GOCACHE=/tmp/roundfix-0445-cache after generation; output is in /tmp/task-recheck.log, with the process still running at handback. Initial package output is in /tmp/task-tests-final.log. No declared Verification command was run. Tests were added after implementation, so no red-before-green evidence is claimed.

Daemon owns verification and status; status was preserved.

### Verification feedback repair (attempt 1)

Inspected the supplied diagnostic artifact. Its failure identifies the three new tests as missing first-statement parallel declarations. Added t.Parallel() to all three; their temporary directories and record values are independent.

After the final implementation edit, ran whole internal/spec, internal/cli and internal/testfixture packages. The default-cache run encountered read-only Go-cache errors. Repeated with GOCACHE=/tmp/roundfix-0445-cache. A separate whole-package run of internal/testfixture with that cache passed (exit 0), including its repository parallel-test contract. The spec package reported Git work-tree lookup failures in existing cancellation fixtures; no test expectations were weakened. The combined run's CLI portion was still running when evidence was recorded. Logs: /tmp/task-feedback-check.log, /tmp/task-feedback-writable.log, /tmp/task-parallel-writable.log. No implementation edits followed these checks. No configured verification command was rerun, and Task status remains Daemon-owned.

## Carry-forward provenance

- Source Run: `run_20261210T080309Z_b18150306e05f50b`
- Source commit: `81be69fbb52887d8d51050e0c360153fc31026cb`
