---
spec: 0429-the-repository-verification-spends-less-time-and-runs-on-linux
status: active
created: 2026-12-07
surfaces: [cli]
type: refactor
---

# The repository verification spends less time and runs on Linux

The repository's own verification is over its time: the pull request window reads a median of 505 s against 480 s, and the Task settlement window is still open far above its number. Most of the time goes to a few tests that repeat work, not to coverage. An asset sync starts about 480 Git processes, one gate test compiles the standard library into an empty cache, two policy tests run 24 shapes one after another, and 326 CLI tests each build the same seeded repository with five Git processes. The maintainer moved Roundfix development to a Linux droplet, where `make fmt-check` cannot run at all: its recipe passes every Go file as one argument string, beyond Linux's 128 KiB limit. After this Spec, the same tests check the same behavior in less time, the asset sync reads Git in a fixed number of processes, and `make fmt` and `make fmt-check` work on Linux.

## Sources

`references/sources.md` holds the maintainer's decisions (section 1), the continuous integration timings (section 2), the droplet measurement (section 3) and the code read (section 4). No open Backlog Entry or Finding of this repository covers the work.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0259 (a test runs in parallel unless it names why), ADR-0266 (worktrees share one build cache), ADR-0394 (the Makefile follows the Go build cache set with `go env`) and ADR-0453 (the shape of verification) apply unchanged; ADR-0452 (Roundfix verifies on macOS) applies: continuous integration stays on macOS, and this Spec removes one failure only Linux produced, which that ADR left as a known limit, now that the maintainer runs development on a Linux droplet; ADR-0313 and ADR-0370 do not apply — no owner record or cache bound changes. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — the Makefile's format recipes, authorized by the maintainer's decision of 2026-12-07 (`references/sources.md` section 1). Spec-contained authorization record: `docs/specs/0429-the-repository-verification-spends-less-time-and-runs-on-linux/_authorization.md`; bounded files: `Makefile`. Source: `docs/agents/agent-instructions.md`.

## Goals

- The repository's `go test` run spends clearly less time on the same tests and assertions.
- `make fmt` and `make fmt-check` work on Linux as on macOS.

## Core Features

1. An asset sync reads the committed trees and setup files of a revision through a number of Git processes that does not grow with the number of skills, with the same digests and the same findings.
2. The gate test uses the ambient Go build cache; the daemon's and the CLI's partial-shape tests and the cross-platform compile contract run their cases in parallel.
3. A test helper builds a seeded Git repository once per test process and copies it to each test, and the CLI's implement workspace uses it.
4. `make fmt` and `make fmt-check` pass the Go files to `gofmt` without one argument string for the whole tree.

## Non-Goals / Out of Scope

- Removing, narrowing or merging any assertion, test case or contract.
- Changing the shape of verification: the CI parts, timeouts, runners, the `make verify` targets and the gate-time numbers.
- The regeneration contracts' duplicated runs, which need a separate Spec over Governed Paths.
- A release.

## Success Metrics

1. Success Metric: on the droplet, idle, `go test -count=1 -parallel 16 ./...` passes with a wall time at most 215 s, against 251 s in `references/sources.md` section 3.
2. Success Metric: on the droplet, `internal/cli` takes at most 200 s and `internal/baseline` at most 120 s, against 246.4 s and 162.0 s.
3. Success Metric: an asset sync over a source of any number of skills starts at most a fixed number of Git processes, asserted by a test that counts them over two source sizes.
4. Success Metric: `make fmt-check` passes on the droplet and on macOS, and fails naming a misformatted file.
5. Success Metric: the package tests of `internal/baseline`, `internal/spec`, `internal/daemon`, `internal/cli`, `internal/gittest` and `internal/verifyselect` keep their test functions: no test function this Spec's Delivery Base defines is removed.
6. Success Metric, outside evidence: each of `TestTheDaemonSettlesEveryPartialShapeAsTheCommandsDo`, `TestQAReportAcceptArchiveAndSettleAgreeOnEveryPartialShape` and `TestAuthoritativeGateReportsFailure`, which GitHub run 47671016622 lists among the slowest tests, takes at most half its droplet time of section 3.

## Acceptance evidence

Success Metric 6 rests on GitHub's `CI | Verify` run 47671016622 (`references/sources.md` section 2), whose timings this Spec did not produce.

## Unreachable Acceptance

None.

## Decisions

- 2026-12-07: May the Roundfix verification Spec run on the droplet, change the Makefile's format recipes and go up to the merge? — "Liberada a fila de implementações, correções e releases para o roundfix" (ai-memory message `01a2524d-c697-7a30-ba9b-a06d3f4e07ef`, from the Praetor, 17:59 BRT; with `01a25219-5bad-7e11-94a9-ee76d90a7f12`, verbatim in `references/sources.md` section 1).

Autonomous route: no person present; decisions taken from the maintainer's decisions, the measurements and the code read at `dfddde3a`.

## Open Questions

None.
