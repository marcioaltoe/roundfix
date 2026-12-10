---
task: task_01
spec: 0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test
status: pending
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
6. MUST rename `TestDeliveryRecordProofAllowsOnlyTheRenderedOutcomeShortening` in `internal/cli/deliver_record_pull_request_test.go` to `TestDeliveryRecordProofAcceptsTheKeptRecordBody`, keeping its body, because since Spec 0445 the pull request write keeps the record body and no longer shortens it.
7. MUST NOT change a skill file, a user guide page, a Governed Path, Spec 0433 or Specs 0438 to 0440.

## Subtasks

- [ ] Write the new test and see it fail on the current code.
- [ ] Add `gitMetadataAbove` and call it from the three checks.
- [ ] Rename the pull request record proof test.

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
- interface: `internal/cli/deliver_record_pull_request_test.go`

## Consumers

- The three checks — consumers: `./internal/spec`, `./internal/cli`
- The renamed test — consumers: `./internal/cli`

## Verification

- `f="$(mktemp)"; go test -count=1 -v -run '^(TestAStrayGitDirectoryAboveIsNotGitMetadata|TestPlanArchiveRelinkRefusesGitFailureInAWorkTree|TestUnresolvedEvidenceLinksNameTheReason)$' ./internal/spec > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestAStrayGitDirectoryAboveIsNotGitMetadata TestPlanArchiveRelinkRefusesGitFailureInAWorkTree TestUnresolvedEvidenceLinksNameTheReason; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `d="$(mktemp -d)"; mkdir "$d/.git" "$d/tmp"; f="$(mktemp)"; TMPDIR="$d/tmp" go test -count=1 -v -run '^(TestArchiveRecordStaysWithinTheTargetSize|TestPlanArchiveRelinkIsEmptyOutsideAGitWorkTree|TestUnresolvedEvidenceLinksOutsideGitReadTheDisk|TestBorrowedEvidenceOutsideGitChecksNothing)$' ./internal/spec > "$f" 2>&1 && TMPDIR="$d/tmp" go test -count=1 -v -run '^(TestRunQAReportAcceptCommandAcceptsAQualifyingPartial|TestQAReportAcceptMatchesEachDeclaredRowToItsCriterion)$' ./internal/cli >> "$f" 2>&1; s=$?; rm -rf "$d"; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; for t in TestArchiveRecordStaysWithinTheTargetSize TestPlanArchiveRelinkIsEmptyOutsideAGitWorkTree TestUnresolvedEvidenceLinksOutsideGitReadTheDisk TestBorrowedEvidenceOutsideGitChecksNothing TestRunQAReportAcceptCommandAcceptsAQualifyingPartial TestQAReportAcceptMatchesEachDeclaredRowToItsCriterion; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v -run '^TestDeliveryRecordProofAcceptsTheKeptRecordBody$' ./internal/cli > "$f" 2>&1; s=$?; test "$s" -eq 0 || { tail -80 "$f"; exit 1; }; grep -q -- "--- PASS: TestDeliveryRecordProofAcceptsTheKeptRecordBody " "$f" && ! grep -rq "AllowsOnlyTheRenderedOutcomeShortening" internal/cli` — expected: exit 0.

## References

- `_prd.md` → Goals, Core Feature 1, Success Metrics 1 and 2.
- `_techspec.md` → API Contract 1, Invariants 1 to 3, Testing Approach, Build Order 1.
- `references/2026-12-10-the-qa-report-git-root-search-breaks-on-a-stray-git-directory-above-it.md`.
- ADR-0489, ADR-0362.
