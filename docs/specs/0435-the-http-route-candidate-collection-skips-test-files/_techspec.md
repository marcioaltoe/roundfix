---
spec: 0435-the-http-route-candidate-collection-skips-test-files
prd: _prd.md
created: 2026-12-08
---

# The HTTP route candidate collection skips test files and names what exceeds its bound — Technical Spec

## Executive Summary

The fix changes one function, `collectHTTPRouteCandidates` in `internal/baseline/profile_alignment.go`, and two failure writers in `internal/cli`. The walk gains a test-path predicate beside its existing directory skip, and a bound that is exceeded returns a typed refusal instead of a bare string. The main trade-off: to name the measured total and the five largest files, the walk no longer stops at the first bound it exceeds. It stops keeping candidates and goes on measuring to the end, which costs a refused repository the same walk a repository inside the bounds already pays, and buys a message that does not depend on the order of the walk. No package, flag, setting or profile field is added.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the collection reads local source files of a repository, and no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0466 is this Spec's decision. Repositories still own their HTTP contract, ADR-0063: "requires each repository to persist an HTTP Contract Decision"; a route candidate records a fact and sets no policy. Source: `docs/agents/domain.md`.
- Tooling authority: not applicable — no protected tooling mutation is proposed: the work changes Go source and tests under `internal/baseline` and `internal/cli`, and `CONTEXT.md`. Source: `docs/agents/agent-instructions.md`.

## System Architecture

Every component but two exists.

| Component | Where | Change |
| --- | --- | --- |
| Candidate collection | `collectHTTPRouteCandidates`, `internal/baseline/profile_alignment.go` | Skips test paths; measures past a bound; returns the bound refusal |
| Test-path predicate (new) | `httpTestDirectory`, `httpTestFile`, same file | The four directory names and the two file-name marks |
| Bound refusal (new) | `HTTPCandidateBoundError`, `HTTPCandidateSource`, same file | The measure, the five largest sources, the Next action |
| Update and plan failure writers | `writeBaselineUpdateOperationFailure` in `internal/cli/baseline_update.go`, `printBaselinePlanFailure` in `internal/cli/baseline_profile.go` | Take the Next action of a bound refusal in place of their fixed text |
| Release plan Baseline check | `collectReleasePlanBaselineCheck`, `internal/cli/releaseplan_checks.go` | No code change: its detail is the error text; a test pins it |
| Glossary | `CONTEXT.md` | Defines the term of the Glossary section |

`ResolveProfileAlignment` returns the collection's error unchanged and `BuildPlan` is its caller for `baseline update`, `baseline plan` and `release plan`; the guided flow of `internal/cli/baseline_human.go` prints the error it receives and needs no change. The existing skip list (`node_modules`, `.git`, `dist`, `build`, `coverage`), the extensions of `httpSourceExtension`, the call shapes of `httpMethodCall` and the one-file bound `maxCapabilityFileBytes` stay as they are.

## Implementation Design

### Interfaces

```go
// HTTPCandidateSource is one source file that counted toward the bounds.
type HTTPCandidateSource struct {
	Path  string
	Bytes int
}

// HTTPCandidateBoundError reports route sources above a bound of the collection.
type HTTPCandidateBoundError struct {
	Root          string                // "packages/backend"
	Files         int                   // route sources measured, tests excluded
	Bytes         int                   // their total bytes
	FilesExceeded bool                  // Files > maxHTTPSourceFiles
	BytesExceeded bool                  // Bytes > maxHTTPSourceBytes
	Largest       []HTTPCandidateSource // at most five
	NextAction    string
}

func (err *HTTPCandidateBoundError) Error() string

func httpTestDirectory(name string) bool // tests, test, __tests__, e2e
func httpTestFile(name string) bool      // base name holds ".test." or ".spec."
```

```go
// internal/cli: the Next action of a bound refusal, or the fallback.
func baselineBoundNextAction(err error, fallback string) string
```

Invariants:

```text
1. The walk enters no directory named tests, test, __tests__ or e2e, at any depth under packages/backend. The names match exactly, as the existing skip list does.
2. The walk reads no file whose base name contains ".test." or ".spec.".
3. A skipped path yields no candidate, counts toward no bound and is no evidence path of the plan.
4. maxHTTPSourceFiles stays 256 and maxHTTPSourceBytes stays 2*1024*1024; a measure equal to a bound passes, as today.
5. After a bound is exceeded the walk keeps no candidate and goes on measuring to the end, so Files and Bytes are the whole measure and do not depend on the walk order.
6. Largest holds at most five sources, by Bytes descending and then by Path ascending.
7. Error() holds, for each exceeded bound, today's phrase ("HTTP candidate source count exceeds 256", "HTTP candidate source bytes exceed 2097152"), joined by " and " when both are exceeded, then the measured files and bytes, then each of Largest as "<path> (<bytes> bytes)".
8. The collection wraps the refusal with "collect bounded HTTP route candidates: " through %w, and errors.As finds *HTTPCandidateBoundError in the error BuildPlan returns.
9. Cancellation, a walk error and the error of one unreadable file keep their current path and text.
10. No test function that exists at the Delivery Base is removed or renamed, so docs/references/coverage-record.json stays untouched.
```

The error text, for a backend of nine route sources:

```text
collect bounded HTTP route candidates: HTTP candidate source bytes exceed 2097152: 9 files and 2516582 bytes of route sources under packages/backend; largest: packages/backend/src/a.ts (419430 bytes), packages/backend/src/b.ts (398000 bytes), packages/backend/src/c.ts (377000 bytes), packages/backend/src/d.ts (356000 bytes), packages/backend/src/e.ts (335000 bytes)
```

The Next action, one constant of `internal/baseline`:

```text
look at the files this refusal names: every source file under packages/backend that holds a route call counts, except a file in a directory named tests, test, __tests__ or e2e and a file named *.test.* or *.spec.*; shrink or split the route sources, or move test code under one of those names, and rerun the command
```

The glossary definition, written into `CONTEXT.md` beside the HTTP Contract Decision:

```text
**HTTP Route Candidate**:
A route call the Baseline observes in a source file of a repository's backend package: the file, its digest, the path and the methods. It is a fact beside the HTTP Contract Decision and carries no policy. Test directories (`tests`, `test`, `__tests__`, `e2e`) and test files (`*.test.*`, `*.spec.*`) yield none ([ADR-0466](docs/adr/0466-the-http-route-candidate-collection-stays-bounded-reads-no-test-and-names-the-files-that-exceed-a-bound.md)).
_Avoid_: route, endpoint, HTTP source
```

### Data Models

None. `HTTPRouteCandidate` and the `httpRouteCandidates` field of the alignment keep their shape; a repository whose tests held route calls gets fewer entries.

### API Contracts

1. API Contract: `roundfix baseline update`, when the collection refuses. Standard error carries `baseline update failed: collect bounded HTTP route candidates: <refusal>`. The result keeps category `invalid`, no file change and the preflight exit code, and its Next action is the refusal's Next action, in text and in JSON. Any other `BuildPlan` error keeps the fixed Next action.
2. API Contract: `roundfix baseline plan`, when the collection refuses. Standard error carries `baseline plan failed: collect bounded HTTP route candidates: <refusal>`; the JSON result keeps category `preflight`, and its `nextAction` is the refusal's Next action.
3. API Contract: `roundfix release plan`, when the collection refuses. The line `baseline: failed: collect bounded HTTP route candidates: <refusal>; next: <the release runbook action, unchanged>` carries the five files. The check's Next action stays, because the manual check of the runbook is still what the release needs.

### Surface Transcripts

None. No command gains or loses a flag, an output line or an exit code; one refusal changes its text and its Next action, and only a generated repository above 2 MiB produces it, which a transcript's single command line cannot build. The command tests of Build Order step 3 pin the three outputs, and the QA gate runs them on a generated repository.

## Coverage Map

- Goal 1 (a repository whose tests call HTTP methods gets its plan) → Test-path predicate, Candidate collection.
- Goal 2 (the refusal says which bound, the total and the files) → Bound refusal, Update and plan failure writers.
- Core Feature 1 → Test-path predicate, Candidate collection (invariants 1 to 3).
- Core Feature 2 → Bound refusal (invariants 5 to 7).
- Core Feature 3 → Update and plan failure writers, Release plan Baseline check (API Contracts 1 to 3).
- Core Feature 4 → Candidate collection (invariant 4).
- Success Metric 1 → `TestHTTPRouteCandidatesSkipTestPaths`.
- Success Metric 2 → `TestHTTPRouteCandidateByteBoundNamesTheLargestSources`.
- Success Metric 3 → `TestHTTPRouteCandidateLimitRejectsTooManyRelevantSources`, extended.
- Success Metric 4 → the command tests of Build Order step 3.
- Success Metric 5 → `TestHTTPRouteCandidatesResolveARepositoryOfTheMeasuredShape`.

Deviations from the PRD: None.

## Absence Evidence

1. Bound refusal (`HTTPCandidateBoundError`, `HTTPCandidateSource`) — command: `rg -n "HTTPCandidateBoundError|HTTPCandidateSource" internal cmd`; result: no match. The two bound errors are bare `fmt.Errorf` strings in `collectHTTPRouteCandidates`, and the only typed error of the package with a Next action is `ApplyError`, which the apply path alone returns.
2. Test-path predicate — command: `rg -n -e '__tests__' -e '"e2e"' -e '\.spec\.' -e '\.test\.' internal/baseline --glob '*.go' --glob '!*_test.go'`; result: no match. Outside the package, `rg -n "func (isTestOrFixturePath|migrationTestFile)" internal` finds `internal/releaseplan/classifier.go:260` and `internal/speccheck/migration_consumers.go:28`: both are unexported, neither knows `test`, `__tests__` or `e2e` as a directory, and each serves another judgment.

## ADR Alternatives

- ADR-0466: the design takes its decision and none of the alternatives it rejected; no flag, setting or larger bound is added.
- ADR-0063: the design keeps its decision; ADR-0063 states no rejected alternative, and the collection still records facts and infers no policy.

## Integration Points

None. The collection reads the local file tree of the repository through `os.Root`, as today.

## Testing Approach

The existing seam serves every baseline test: `ResolveProfileAlignment` over a `t.TempDir()` repository built with `newAlignedTypeScriptRepository` and `writeProfileAlignmentFile`, in `internal/baseline/profile_alignment_test.go`. No new seam.

- Large fixtures are generated by the test, never committed: a route call followed by padding. Each file stays under `maxCapabilityFileBytes` (1 MiB), which the one-file read refuses above.
- `TestHTTPRouteCandidatesSkipTestPaths` (new): route calls in one real source, and more than 2 MiB of route calls spread over `tests/integration/`, `test/`, `src/__tests__/`, `e2e/`, `src/orders.test.ts` and `src/orders.spec.ts`. It expects no error and candidates from the real source only.
- `TestHTTPRouteCandidateByteBoundNamesTheLargestSources` (new): seven real sources of distinct sizes above 2 MiB in total. It expects `errors.As` to find the refusal, the exact `Files` and `Bytes`, the five largest in order, the sixth and seventh absent from the text, and the Next action.
- `TestHTTPRouteCandidateLimitRejectsTooManyRelevantSources` (existing, kept by name): gains the assertions on the typed refusal for the count bound.
- `TestHTTPRouteCandidatesResolveARepositoryOfTheMeasuredShape` (new): 174 route sources and 2,247,791 bytes, four of them under `packages/backend/tests/integration/` with 77,000, 62,000, 61,000 and 55,000 bytes. The implementing Task runs it before the change and records the failure text in its Result.
- Command tests in `internal/cli`, beside the existing tests of `baseline update`, `baseline plan` and `releaseplan_checks_test.go`: one generated repository above the byte bound, shared by the three commands, asserting API Contracts 1 to 3 and that another `BuildPlan` error keeps the fixed Next action.

## Build Order

1. The walk skips test paths: the predicate, its use in the walk for directories and files, `TestHTTPRouteCandidatesSkipTestPaths`, `TestHTTPRouteCandidatesResolveARepositoryOfTheMeasuredShape`, and the glossary definition in `CONTEXT.md`.
2. The bound refusal: the two types, the measuring walk, the error text and the Next action, with the byte-bound test and the extended count-bound test (depends on: 1).
3. The commands give the refusal's Next action: `baselineBoundNextAction`, its use in the two failure writers, and the command tests of the three commands (depends on: 2).
4. The QA gate: `roundfix baseline update`, `roundfix baseline plan` and `roundfix release plan` through the built binary on a generated repository whose tests exceed the bound and on one whose sources exceed it (depends on: 1, 2, 3).

Steps 1 and 2 change the same function and its tests and fit one Task; step 3 is the second.

## Risks & Considerations

- A real route file under a directory named `test` or `e2e`, or named `*.spec.ts`, stops yielding candidates. ADR-0466 accepts it: "a candidate is a locally observed route fact and never a policy". The Next action and the glossary name the skipped paths.
- A repository whose tests held route calls gets fewer candidates and fewer evidence paths in its next plan. No file the Baseline writes is expected to change; step 1 runs the existing plan and formatter-fixture tests unchanged to confirm it.
- A refused repository is now walked to the end. The walk already reads every source file of a repository inside the bounds, so the cost has the same ceiling; the refusal keeps five sources and drops the candidates it had kept.
- The generated fixtures write about 2.5 MiB each. The four baseline tests run in parallel like their neighbours, and the command tests share one repository.
- Roundfix has no `packages/backend`, so its own Setup Manifest does not move and no regeneration is needed.

## Glossary

- adds: **HTTP Route Candidate**

## Decisions

- The collection skips test paths, keeps its bounds and names what exceeds them. See ADR-0466.
- The predicate is new and local to `internal/baseline`: the two existing test-path helpers live in other packages, match other sets and serve other judgments (Absence Evidence item 2).
- The directory names match exactly and at any depth, like the existing skip list; no pattern language is added.
- The walk measures to the end after a bound is exceeded, so the refusal reports the whole measure (invariant 5).
- The refusal is a typed error with its own Next action, shaped like `ApplyError`; `baseline update` and `baseline plan` print it, and `release plan` keeps its runbook action.
- Today's two phrases stay in the error text, so a reader who searches a past report finds the same words.
