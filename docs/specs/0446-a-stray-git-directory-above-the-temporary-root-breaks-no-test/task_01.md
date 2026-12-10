---
task: task_01
spec: 0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test
status: completed
type: backend
complexity: low
---

# Task 01: The archive and QA evidence checks read a .git entry as Git does

## Overview

`archiveGitWorkTree`, `UnresolvedEvidenceLinks` and `FindBorrowedEvidence` stop refusing a folder outside Git because some ancestor holds a stray `.git` directory without `HEAD`. All three call one helper instead of their own walk (ADR-0489).

## Requirements

1. MUST answer the adopted Backlog Entry `references/2026-12-10-the-qa-report-git-root-search-breaks-on-a-stray-git-directory-above-it.md`.
2. MUST implement API Contract 1 of the TechSpec: add the unexported helper `gitMetadataAbove(start string) (entry string, found bool, err error)` to `internal/spec/live_citations.go`. It walks from `start` to the file system root and stops at the first `.git` entry that is a regular file or a directory holding a `HEAD` entry, returning that entry, `true` and the error of reading it; every other `.git` entry is skipped.
3. MUST replace the loop that looks for a `.git` entry in every ancestor, in `archiveGitWorkTree`, `UnresolvedEvidenceLinks` (`internal/spec/qa_evidence_links.go`) and `FindBorrowedEvidence` (`internal/spec/qa_evidence_binding.go`), with a call to `gitMetadataAbove` on the same start folder, and refuse with the same error whenever it reports an entry, never otherwise. The `git rev-parse` call and the checks after the loop keep their bytes.
4. MUST add the test `TestAStrayGitDirectoryAboveIsNotGitMetadata` in the new file `internal/spec/stray_git_directory_test.go`. For each of the three checks, a folder under `t.TempDir()` whose parent holds an empty `.git` directory, and one whose parent holds a `.git` directory holding just an `info` folder, is read as outside Git: `PlanArchiveRelink` returns an empty plan, `UnresolvedEvidenceLinks` reads the links from the disk, and `FindBorrowedEvidence` returns no entry, each without error. A parent holding a `.git` file with `gitdir: missing`, and one holding a `.git` directory whose `HEAD` file holds `invalid HEAD`, make each one return an error.
5. MUST NOT change any file under `internal/config/`, `TestPlanArchiveRelinkRefusesGitFailureInAWorkTree`, `TestUnresolvedEvidenceLinksNameTheReason`, ADR-0362 or any error text (invariants 1 to 3).
6. MUST NOT change a skill file, a user guide page, a Governed Path, Spec 0433 or Specs 0438 to 0440.

## Subtasks

- [ ] Write the new test and see it fail on the current code.
- [ ] Add `gitMetadataAbove` and call it from the three checks.

## Acceptance Criteria

- [ ] A stray `.git` directory without `HEAD` above the folder refuses none of the three checks.
- [ ] A `gitdir:` file and a `.git` directory with a corrupt `HEAD` above the folder still refuse all three.
- [ ] Under `TMPDIR` below an empty `.git`, the tests the PRD's Success Metric 1 names pass.

## Context

- instruction: `docs/adr/0489-a-git-directory-without-head-above-a-folder-outside-git-is-not-git-metadata.md`
- instruction: `docs/adr/0362-only-a-git-entry-that-git-accepts-marks-a-git-root.md`
- instruction: `internal/spec/qa_evidence_links_test.go`
- interface: `internal/spec/live_citations.go`
- interface: `internal/spec/qa_evidence_links.go`
- interface: `internal/spec/qa_evidence_binding.go`
- creates: `internal/spec/stray_git_directory_test.go`

## Consumers

- The three checks — consumers: `./internal/spec`, `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v -run '^(TestAStrayGitDirectoryAboveIsNotGitMetadata|TestPlanArchiveRelinkRefusesGitFailureInAWorkTree|TestUnresolvedEvidenceLinksNameTheReason)$' ./internal/spec > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestAStrayGitDirectoryAboveIsNotGitMetadata TestPlanArchiveRelinkRefusesGitFailureInAWorkTree TestUnresolvedEvidenceLinksNameTheReason; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `d="$(mktemp -d)"; mkdir "$d/.git" "$d/tmp"; f="$(mktemp)"; TMPDIR="$d/tmp" go test -count=1 -v -run '^(TestArchiveRecordStaysWithinTheTargetSize|TestPlanArchiveRelinkIsEmptyOutsideAGitWorkTree|TestUnresolvedEvidenceLinksOutsideGitReadTheDisk|TestBorrowedEvidenceOutsideGitChecksNothing)$' ./internal/spec > "$f" 2>&1 && TMPDIR="$d/tmp" go test -count=1 -v -run '^(TestRunQAReportAcceptCommandAcceptsAQualifyingPartial|TestQAReportAcceptMatchesEachDeclaredRowToItsCriterion)$' ./internal/cli >> "$f" 2>&1; s=$?; rm -rf "$d"; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestArchiveRecordStaysWithinTheTargetSize TestPlanArchiveRelinkIsEmptyOutsideAGitWorkTree TestUnresolvedEvidenceLinksOutsideGitReadTheDisk TestBorrowedEvidenceOutsideGitChecksNothing TestRunQAReportAcceptCommandAcceptsAQualifyingPartial TestQAReportAcceptMatchesEachDeclaredRowToItsCriterion; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.

## References

- `_prd.md` → Goals, Core Feature 1, Success Metrics 1 and 2.
- `_techspec.md` → API Contract 1, Invariants 1 to 3, Testing Approach, Build Order 1.
- `references/2026-12-10-the-qa-report-git-root-search-breaks-on-a-stray-git-directory-above-it.md`.
- ADR-0489, ADR-0362.

## Result

Skills loaded: implement-task, coding-guidelines, golang-error-handling, golang-testing, no-workarounds, systematic-debugging, testing-boss, evidence-gate, tech-writer.

Added the shared metadata walk and replaced all three fallback walks, preserving Git commands and refusal text. Added the four-case regression through all three public checks.

- Criterion 1: the new regression exercises empty and info-only ancestor directories, an empty archive plan, disk link classification, and no borrowed evidence.
- Criterion 2: the same regression checks refusal for a missing gitdir target and corrupt HEAD.
- Red evidence: go test ./internal/spec -run '^TestAStrayGitDirectoryAboveIsNotGitMetadata$' -count=1 failed for both stray-directory cases in all three checks before implementation.
- Whole package evidence: go test ./internal/spec encountered two coverage checks blocked by a read-only default Go cache. GOCACHE=/tmp/roundfix-task01-cache go test ./internal/spec then exited 0.
- Criterion 3: the declared TMPDIR reproduction remains for Daemon Verification; it was not executed in this turn.

Task status and Verification commands remain owned by the Daemon. No commit or cross-project message was made.

### Verification feedback repair

Inspected the attempt-1 diagnostic artifact. The repository parallel-test contract identified the new regression's missing first-statement Parallel call. Added t.Parallel() to the isolated test without changing its assertions or production behavior.

Fresh whole-unit check after that edit: GOCACHE=/tmp/roundfix-task01-cache go test ./internal/spec ./internal/testfixture exited 0. This covers the regression's four metadata cases and the repository parallel-test contract. Declared Verification and configured make gates were not rerun; the Daemon owns their next execution. No status change or commit.
