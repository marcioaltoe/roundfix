---
spec: 0429-the-repository-verification-spends-less-time-and-runs-on-linux
prd: _prd.md
created: 2026-12-07
---

# The repository verification spends less time and runs on Linux — Technical Spec

## Executive Summary

Four changes remove repeated work without removing a check. The asset sync opens one Git reader per sync and reads every committed tree and setup file through it. Three slow tests run their independent cases in parallel or reuse the build cache the suite already holds. A new `internal/gittest` helper builds a seeded repository once per test process and copies it, so 326 CLI tests stop building the same repository. The Makefile's format recipes hand the file list to `gofmt` through `xargs`. The trade-off is a little more code in the asset sync and in the test helpers; every assertion stays where it is.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call. Source: `docs/agents/cli.md`.
- Active ADR obligations: applicable — ADR-0259, ADR-0266, ADR-0394, ADR-0452 and ADR-0453 apply unchanged; ADR Alternatives relates each. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — the Makefile's `fmt` and `fmt-check` recipes, authorized by the maintainer's decision of 2026-12-07. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0429-the-repository-verification-spends-less-time-and-runs-on-linux/_authorization.md`; bounded files: `Makefile`.

## System Architecture

- Asset sync Git reader (`internal/baseline/assets_sync_git.go`). One reader per `syncAssets` call lists each revision's tree once with `git ls-tree -r -z --full-tree <revision>`, keeps one `git cat-file --batch` session open, and serves both the committed tree digest of a skill path and the committed bytes of a setup file. `assetsSyncCommittedTreeDigestWithRunner` and `verifyAssetsSyncCommittedFile` keep their checks and error texts and read through the reader; `syncAssets` (`internal/baseline/assets_sync.go`) opens it after inspecting the checkout and closes it before returning, on every path.
- Parallel cases (tests). `TestTheDaemonSettlesEveryPartialShapeAsTheCommandsDo` (`internal/daemon/qa_partial_policy_test.go`) and `TestQAReportAcceptArchiveAndSettleAgreeOnEveryPartialShape` (`internal/cli/qa_partial_policy_test.go`) call `t.Parallel()` in each shape subtest, and in each command subtest of the CLI test, after checking that every fixture they build is owned by that subtest. `TestEveryTestCompilesForLinuxAndWindows` (`internal/verifyselect/platform_test_compile_repocontract_test.go`) runs its platform subtests in parallel.
- Ambient cache in the gate test (`internal/spec/gate_test.go`). `TestAuthoritativeGateReportsFailure` sets `GOCACHE` to the build cache the suite resolves (the `GOCACHE` environment value, else the Go default under the user cache directory), never to an empty directory, and keeps `-count=1` semantics where a case needs a fresh result.
- Seeded repository template (`internal/gittest/template.go`, new). `SeededRepository` builds a repository once per key and test process with the caller's build function, then copies the whole tree with its `.git` into the calling test's temporary directory. `newImplementWorkspace` (`internal/cli/implement_test.go`) keys it by the rendered seeds and keeps its returned paths, branch and environment.
- Format recipes (`Makefile`). `fmt` and `fmt-check` list the Go files with `find ... -print0` and pass them to `gofmt` through `xargs -0`; `fmt-check` still prints the misformatted files and exits non-zero when there are any.

## Implementation Design

### Interfaces

```go
// internal/gittest
// SeededRepository returns a fresh copy, under t.TempDir(), of the repository
// that build creates in an empty directory, building it once per key and process.
func SeededRepository(t testing.TB, key string, build func(dir string)) string
```

### Data Models

None.

### API Contracts

None. No command, flag or output changes.

### Surface Transcripts

None. `make fmt-check` keeps its output; Build Order 2's Verification asserts its failure text.

## Coverage Map

- Goal 1, Core Feature 1, Success Metric 2, Success Metric 3 → Asset sync Git reader.
- Goal 1, Core Feature 2, Success Metric 1, Success Metric 6 → Parallel cases and Ambient cache in the gate test.
- Goal 1, Core Feature 3, Success Metric 1, Success Metric 2 → Seeded repository template.
- Goal 2, Core Feature 4, Success Metric 4 → Format recipes.
- Success Metric 5 → every Build Order item keeps its tests' functions; the QA gate compares them with the Delivery Base.

Deviations from the PRD: None.

## Absence Evidence

1. `SeededRepository` — command: `grep -rn "func Seeded\|sync.Once" internal/gittest`; result: no helper builds a repository once per process.
2. Asset sync Git reader — command: `grep -n "ls-tree\|\"show\"" internal/baseline/assets_sync_git.go`; result: one `ls-tree` per skill path and one `show` per setup file.

## ADR Alternatives

- ADR-0259: applied unchanged; every new subtest runs in parallel, and no top-level test loses `t.Parallel()`.
- ADR-0266: applied unchanged; the gate test reuses the shared build cache that ADR keeps for worktrees.
- ADR-0394: applied unchanged; the gate test resolves the cache as the suite does and never creates one.
- ADR-0452: applied unchanged; CI keeps verifying on macOS, and the format recipes stop failing on Linux, one of the failures only Linux produced that this ADR left as a known limit.
- ADR-0453: applied unchanged; no CI part, timeout, runner or target changes.
- ADR-0313: not applicable — no owner record, signal or Run state changes.
- ADR-0370: not applicable — the build cache bound and the disk warnings are unchanged; the gate test reads the cache the suite already uses.

## Integration Points

None outside the repository. The asset sync is faster for `roundfix baseline assets sync` users, with the same output.

## Testing Approach

- `internal/baseline` gets a test that runs a sync over a recording Git runner for two source sizes and asserts the same, fixed process count, and the existing asset-sync tests keep their assertions.
- `internal/gittest` gets a test that the build function runs once per key and that two copies are independent repositories.
- The changed tests keep every assertion; the QA gate lists the test functions of each touched package against the Delivery Base and measures the suite on the droplet.

## Build Order

1. The asset sync Git reader and its process-count test.
2. Parallel cases, the gate test's ambient cache and the format recipes.
3. The seeded repository template and the CLI implement workspace.
4. Final QA gate (depends on: 1, 2, 3).

## Risks & Considerations

- A parallel shape subtest that shares state with another would turn flaky; each fixture is built inside its subtest, which the Task checks before adding `t.Parallel()`.
- A copied repository keeps the template's commit identifiers; a test that compares identifiers across workspaces would see equal ones, which the Task checks over the CLI package.
- A shared cache may return a cached passing result inside the gate test; cases that need a fresh run keep `-count=1`.

## Glossary

- unchanged: none of this Spec's terms are domain terms; `SeededRepository` is a test helper.

## Decisions

None.
