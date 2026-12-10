---
spec: 0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test
status: active
created: 2026-12-10
surfaces: [cli]
type: fix
---

# A stray .git directory above the temporary root breaks no test

When `git rev-parse` says a folder is not in a Git repository, three checks of the archive and of QA Report evidence walk every ancestor up to `/` and refuse if any holds a `.git` entry, reading it as a broken worktree. On 2026-12-10 the Codex sandbox on the droplet left an empty `/tmp/.git`, and every test that writes a record or a QA Report under a temporary folder failed with "not a git repository": the QA gates of Specs 0433 and 0445 failed on it, and a user loop on the droplet removes the directory every five seconds. A run of the suite with `TMPDIR` under an empty `.git` on 2026-12-10 failed 24 tests of `internal/spec` and `internal/cli` this way. After this Spec, the three checks refuse only a `.git` file or a `.git` directory that holds `HEAD`; a stray empty `.git` is skipped.

## Sources

The Spec adopts one open Backlog Entry, `references/2026-12-10-the-qa-report-git-root-search-breaks-on-a-stray-git-directory-above-it.md`, written by the Supervisor from the droplet's queue of 2026-12-10, with its section on where the stray directory comes from. The other open entries stay apart: none changes the archive's or the QA Report's Git root check.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; the change is to how three checks read a `.git` entry. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work reads local files and runs local `git`; no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0489 is this Spec's decision. ADR-0362 decides that only a .git entry that Git accepts marks a Git root, and it keeps deciding that for configuration; the three checks follow its reading of a stray entry: ADR-0362: "Any other `.git` entry is skipped and the walk continues with the parent". ADR-0357 is amended by ADR-0362 and keeps its decision. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test/_authorization.md`; bounded files: none.

## Goals

- A stray `.git` directory without `HEAD`, above a temporary folder or above a real report outside Git, never refuses an archive or a QA Report check.
- A broken linked worktree and a corrupt repository still refuse, as they do today.

## Core Features

1. The Archive Relink's work tree check, the QA Report evidence link check and the borrowed evidence check refuse a folder that Git reports outside a repository only when an ancestor holds a `.git` regular file or a `.git` directory that holds a `HEAD` entry.

## Non-Goals / Out of Scope

- Changing the sandbox configuration of Run Agents, or the droplet's cleanup loop, which the Supervisor stops once this fix runs there.
- Setting `GIT_CEILING_DIRECTORIES` in the test suites.
- The `internal/baseline` tests that fail under a long fake `TMPDIR` on macOS because the fsmonitor socket path is too long: a different cause, not seen on the droplet.
- Changing ADR-0362 or the configuration walk it decides, and a release.

## Success Metrics

1. Success Metric: with `TMPDIR` under a folder that holds an empty `.git`, `TestArchiveRecordStaysWithinTheTargetSize`, `TestPlanArchiveRelinkIsEmptyOutsideAGitWorkTree`, `TestUnresolvedEvidenceLinksOutsideGitReadTheDisk`, `TestBorrowedEvidenceOutsideGitChecksNothing`, `TestRunQAReportAcceptCommandAcceptsAQualifyingPartial` and `TestQAReportAcceptMatchesEachDeclaredRowToItsCriterion` pass; they fail at the Delivery Base.
2. Success Metric: `TestPlanArchiveRelinkRefusesGitFailureInAWorkTree`, the broken `gitdir:` case, and `TestUnresolvedEvidenceLinksNameTheReason`, whose corrupt `HEAD` case refuses, pass unchanged.
3. Success Metric: `roundfix qa-report accept` through the built binary accepts a qualifying report in a scratch folder outside Git below an empty `.git`.
4. Success Metric, outside evidence: Git itself, run with `git rev-parse --show-toplevel` in a folder below an empty `.git`, answers "not a git repository", and the delivered checks agree with it.

## Acceptance evidence

Success Metric 4 rests on Git's own repository discovery, a tool this Spec did not build; the QA gate records its answer next to the delivered behavior.

## Glossary

- not a term: **stray .git** — a `.git` entry that is neither a file nor a directory holding `HEAD`; ADR-0489 names it.

## Decisions

Autonomous route: no person present; decisions taken from the Praetor's message of 2026-12-10 05:44 BRT (ai-memory `01a25f1b`), which put this plan before the one of backlog #1050 under the maintainer's continuous-work decision of 2026-12-01 21:56 BRT, the adopted Backlog Entry, and the code read at `344c93f5`.

1. The three checks skip a `.git` directory without `HEAD` instead of setting a ceiling in the tests, so the fix holds for real reports too; ADR-0362's stricter test was measured on 2026-12-10 to let a corrupt repository through. See ADR-0489.
2. One implementation Task and the QA gate: the three checks are the same loop in one package; no release.
3. Amended 2026-12-10: the rename of `TestDeliveryRecordProofAllowsOnlyTheRenderedOutcomeShortening` left this Spec, because the coverage record that names the test is a Governed Path this Spec's authorization does not grant; it returns to the backlog.

## Open Questions

None.
