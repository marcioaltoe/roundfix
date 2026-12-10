---
spec: 0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test
prd: _prd.md
created: 2026-12-10
---

# A stray .git directory above the temporary root breaks no test — Technical Spec

## Executive Summary

Three loops of `internal/spec` change: `archiveGitWorkTree` in `live_citations.go`, the Git root fallback of `UnresolvedEvidenceLinks` in `qa_evidence_links.go` and that of `FindBorrowedEvidence` in `qa_evidence_binding.go`. Each walks from the folder to `/` after `git rev-parse` fails and refuses at the first ancestor with any `.git` entry. Each now calls one new unexported helper that refuses only at a `.git` regular file or a `.git` directory holding a `HEAD` entry, and skips any other `.git` entry. The trade-off accepted is that a `.git` directory without `HEAD`, which Git cannot use either, is read as stray (ADR-0489). The adopted entry is `references/2026-12-10-the-qa-report-git-root-search-breaks-on-a-stray-git-directory-above-it.md`.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; the change is to how three checks read a `.git` entry. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — local files and local `git` only; no endpoint, credential or network call. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0489 is this Spec's decision. ADR-0362 decides that only a .git entry that Git accepts marks a Git root, and it keeps deciding that for configuration; the three checks follow its reading of a stray entry: ADR-0362: "Any other `.git` entry is skipped and the walk continues with the parent". ADR-0357 is amended by ADR-0362 and keeps its decision. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0446-a-stray-git-directory-above-the-temporary-root-breaks-no-test/_authorization.md`; bounded files: none.

## System Architecture

No new component. The helper lives in `internal/spec/live_citations.go`, beside `archiveGitRead` and `archiveGitWorkTree`, which the other two checks already share. The `git rev-parse` call, its error text, the `ctx.Err()` and "not a git repository" checks after the loop, and every caller (`roundfix archive`, `roundfix cancel`, the History Sanitize Command, `roundfix qa-report accept` and the QA Report checks of the Delivery Queue) stay as they are. `config.FindGitRoot` (ADR-0362) is not used: its test skips a repository with a corrupt `HEAD`, which these checks must keep refusing, as `TestUnresolvedEvidenceLinksNameTheReason` asserts; measured on 2026-12-10 with that walk in place, the test failed with "broken Git = [], <nil>; want infrastructure error".

## Implementation Design

### Interfaces

```go
// gitMetadataAbove returns the first ancestor-or-self .git entry of start that
// is a regular file or a directory holding HEAD, and the Lstat error of that
// entry; found is false when there is none (ADR-0489).
func gitMetadataAbove(start string) (entry string, found bool, err error)
```

### Data Models

None. No record, report or configuration changes shape.

### API Contracts

1. API Contract: Git metadata above a non-Git folder. When `git rev-parse` fails for a folder, `archiveGitWorkTree`, `UnresolvedEvidenceLinks` and `FindBorrowedEvidence` refuse with the error they return today when an ancestor holds a `.git` regular file or a `.git` directory with a `HEAD` entry, or when the failure is not "not a git repository" or the context ended. A `.git` entry of another kind, an empty directory included, is skipped. Otherwise the folder is outside Git: the Archive Relink plans nothing, evidence links are read from the disk, and borrowed evidence checks nothing.

### Surface Transcripts

None. No command gains or loses output; a refusal keeps its text, and the case this Spec changes stops refusing.

### Invariants

1. A `.git` file above the folder still refuses, whether or not its target exists.
2. A repository whose `.git` holds a corrupt `HEAD` still refuses.
3. The error text of every refusal keeps its bytes; `internal/config` keeps its bytes.

## Coverage Map

- Goal 1, Core Feature 1, Success Metrics 1, 3 and 4 → `gitMetadataAbove` and the three checks (API Contract 1).
- Goal 2, Success Metric 2 → API Contract 1, invariants 1 and 2.

Deviations from the PRD: None.

## Absence Evidence

1. Shared .git metadata walk — command: `grep -rn "func gitMetadata\|func gitEntry" internal/spec`; result: no match; the three checks each hold their own loop over `os.Lstat` of `.git`.

## ADR Alternatives

- ADR-0489: this Spec's decision; the design takes it as written, skipping a `.git` directory without `HEAD` rather than using ADR-0362's walk, a ceiling in the tests or a sandbox setting.
- ADR-0362: rejected asking Git and a narrower directory test for the Git root; the design keeps that walk for configuration and does not use it here, because its exact test skips a corrupt repository these checks must refuse.
- ADR-0357: not applicable — its read-only commands and worktree location warning are unchanged; it is listed because it cites ADR-0362.

## Integration Points

None outside the repository. The Codex sandbox that creates `/tmp/.git` is not changed; with this fix its stray directory no longer matters to the three checks.

## Testing Approach

Unit tests at the existing seams `PlanArchiveRelink`, `UnresolvedEvidenceLinks` and `FindBorrowedEvidence` of `internal/spec`:

- `TestAStrayGitDirectoryAboveIsNotGitMetadata` (new, `internal/spec`): with an empty `.git` directory, and a `.git` directory holding just `info/`, in the parent of the folder, each of the three checks reads the folder as outside Git; with a `gitdir: missing` file there, or a `.git` directory whose `HEAD` holds `invalid HEAD`, each refuses.
- The suite run with `TMPDIR` under an empty `.git` reproduces the droplet: the six tests Success Metric 1 names fail at the Delivery Base and pass after the change.
- `TestPlanArchiveRelinkRefusesGitFailureInAWorkTree` and `TestUnresolvedEvidenceLinksNameTheReason` keep their bytes and pass (invariants 1 and 2).

## Build Order

1. The helper, the three checks that call it, the new test and the rename of the pull request record proof test.
2. Final QA gate (depends on: 1).

## Risks & Considerations

- A queue item's step executable is built from its item branch, so a branch that predates this fix still fails under a stray `/tmp/.git`; the droplet's cleanup loop stays until the fix reaches main, and Spec 0445's item, already delivering, keeps its override.
- The fake `TMPDIR` of the reproduction lives outside the repository, so the suite guard's fingerprint is not affected.
- A `.git` directory with `HEAD` and nothing else above a folder outside Git still refuses; the droplet's stray directory is empty, so this keeps the safe side.

## Glossary

- not a term: **stray .git** — ADR-0489 names it.

## Decisions

- The three checks skip a `.git` directory without `HEAD`. See ADR-0489.
- One implementation Task: the three loops are the same code in one package.
