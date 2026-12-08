---
task: task_01
spec: 0429-the-repository-verification-spends-less-time-and-runs-on-linux
status: completed
type: backend
complexity: medium
---

# Task 01: An asset sync reads Git through one reader

## Overview

This Task delivers `_techspec.md` → Build Order 1: the asset sync Git reader. It removes the per-skill `git ls-tree` and `git cat-file` processes and the per-setup `git show` that `references/sources.md` section 4 measures, keeping every digest, finding and error text.

## Requirements

1. MUST add to `internal/baseline/assets_sync_git.go` a reader, opened once per `syncAssets` call in `internal/baseline/assets_sync.go` after the checkout is inspected and closed before it returns on every path, that lists each revision's tree once and reads every object through one `git cat-file --batch` session, as `_techspec.md` → System Architecture describes.
2. MUST read the committed tree digest of every skill path and the committed bytes of every setup file through that reader, keeping the checks, the digest (`portableRestoreDigest`) and the error texts of `assetsSyncCommittedTreeDigestWithRunner` and `verifyAssetsSyncCommittedFile`.
3. MUST add `TestAnAssetSyncStartsTheSameGitProcessesForAnyNumberOfSkills` to `internal/baseline/assets_sync_test.go`, calling `t.Parallel()` first: a sync over a recording Git runner for a source of 2 skills and one of 6 skills starts the same number of Git processes, and both produce the digests a per-skill read produces.
4. MUST keep every existing test function of `internal/baseline` and its assertions.

## Subtasks

- [ ] Add the reader and route the tree digests and setup files through it.
- [ ] Add the process-count test.

## Acceptance Criteria

- [ ] The Git process count of a sync does not grow with its skills, and every asset-sync test passes unchanged.

## Context

- interface: `internal/baseline/assets_sync_git.go`
- interface: `internal/baseline/assets_sync.go`
- interface: `internal/baseline/assets_sync_test.go`

## Consumers

None. The digests, findings and error texts of the asset sync are unchanged; the whole `internal/baseline` package in this Task's Verification is its only consumer.

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^TestAnAssetSyncStartsTheSameGitProcessesForAnyNumberOfSkills$' ./internal/baseline 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- '--- PASS: TestAnAssetSyncStartsTheSameGitProcessesForAnyNumberOfSkills ' || { echo 'missing PASS: TestAnAssetSyncStartsTheSameGitProcessesForAnyNumberOfSkills' >&2; exit 1; }; go test -count=1 -timeout 30m ./internal/baseline` — expected: exit 0; the process-count test passes by name and the whole package passes.

## References

- `_prd.md` → Goals; Core Feature 1; Success Metric 2; Success Metric 3; Success Metric 5
- `_techspec.md` → System Architecture; Testing Approach; Build Order 1

## Result

Skills loaded: implement-task, coding-guidelines, golang-error-handling, golang-structs-interfaces, golang-testing, testing-boss, tech-writer, evidence-gate.

- Added a sync-owned Git reader after checkout inspection, with deferred closure on every return. It caches one full tree per revision, shares one batch session across setup bytes and skill digests, and caches successful provenance resolution.
- Preserved the existing digest parser, portableRestoreDigest, file comparisons, and existing test functions and assertions. Direct snapshot-building callers retain their standalone reader behavior.
- Added the named parallel process-count regression. The reader-level cases use exactly two and six skill trees, compare each digest against independent per-skill reads, and assert two process starts in both cases. Full sync cases retain the catalog-required skill membership and add two versus six source skills, asserting equal recorded process starts.
- Focused check: `go test ./internal/baseline -run 'TestAnAssetSyncStarts|TestAssetsSyncCommittedTreeDigest|TestAssetsSyncCheckIsReadOnly|TestAssetsSync.*Retired|TestAssetsSync.*Owned' -count=1` exited 0 (`ok roundfix/internal/baseline`). `git diff --check` exited 0.
- An earlier full-sync fixture removed catalog-required skills and was rejected by catalog validation; the fixture now preserves those required skills and varies additional source skills.
- Acceptance evidence: focused process-count and digest checks pass. The unchanged complete asset-sync/package suite remains for Daemon Verification; no terminal Task verdict is claimed.
- Declared Verification and repository Verification were not run, as required for this Run. No commits, pushes, cross-project messages, other Task edits, or Task Graph edits.

## Carry-forward provenance

- Source Run: `run_20261208T110548Z_0fb4a4b79a0a5e53`
- Source commit: `080774c82403b1b3a4044656e553885bc6fbc19d`
