---
task: task_06
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: completed
type: docs
complexity: medium
---

# Task 06: The user guide, the Roundfix skill and the glossary describe the Verification Rerun

## Overview

The Verification Rerun that task_04 and task_05 add is described where people and agents read it: the user guide's `deliver` and `events` pages, the Roundfix skill's `deliver` and `events` references with their mirrors, and the **Verification Rerun** entry of `CONTEXT.md`. The skill's version rises, and the version record, the surface record and the Skill Coverage Map follow through the sanctioned regenerations. The slice is verifiable on its own through the phrase checks, the mirror comparison and the skill and documentation contract tests.

## Requirements

1. MUST describe the Verification Rerun, its blocker and its park in `docs/user-guide/commands/deliver.md`, the `failure_kind` field and the `rerun` field in `docs/user-guide/commands/events.md`, and both in the Roundfix skill's `deliver` and `events` references, as task_04 and task_05 implement them.
2. MUST raise, in the skill's `SKILL.md`, its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys, and leave the rest of that file as it is. Run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, in that order, keeping the bytes each writes. The existing `TestEveryOwnedSkillVersionIsRecorded` keeps passing with the raised skill version. No test is renamed or removed.
3. MUST write the glossary entry **Verification Rerun** in `CONTEXT.md` through the domain-modeling skill.
4. MUST NOT change a Governed Path the Spec's `_authorization.md` does not list. When a test or guide that pins the changed text is a Governed Path outside that list, the Task MUST NOT edit it: it writes a Decision Needed Line that names the path and hands back. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.

## Subtasks

- [ ] Document the Verification Rerun in the user guide and the skill's `deliver` and `events` references.
- [ ] Raise the skill version, and record the version record, the surface record and the Skill Coverage Map.
- [ ] Write the **Verification Rerun** glossary entry.

## Acceptance Criteria

- [ ] The user guide's `deliver` page and the skill's `deliver` reference name `verification-rerun-environment`, and the user guide's `events` page and the skill's `events` reference name `failure_kind`.
- [ ] The skill's `SKILL.md` pair and its `deliver` and `events` reference pairs are byte-identical, and the version record holds the raised version.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the Roundfix skill's `SKILL.md` pair and its `deliver` and `events` references.

## Context

- instruction: `docs/adr/0492-a-retry-proves-handed-back-work-again-without-an-agent-turn-when-only-the-environment-failed-its-verification.md`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/user-guide/commands/events.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/references/events.md`
- interface: `skills/roundfix/references/events.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`
- interface: `CONTEXT.md`

## Consumers

- The Roundfix skill text, its version record, the surface record and the skill coverage map — consumers: `./skills`, `./internal/docscontract`

## Verification

- `for p in docs/user-guide/commands/deliver.md skills/roundfix/references/deliver.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "verification-rerun-environment" || { printf 'missing phrase in %s: %s\n' "$p" "verification-rerun-environment" >&2; exit 1; }; done; for p in docs/user-guide/commands/events.md skills/roundfix/references/events.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "failure_kind" || { printf 'missing phrase in %s: %s\n' "$p" "failure_kind" >&2; exit 1; }; done; cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md && cmp .agents/skills/roundfix/references/deliver.md skills/roundfix/references/deliver.md && cmp .agents/skills/roundfix/references/events.md skills/roundfix/references/events.md` — expected: exit 0.
- `grep -F -- '**Verification Rerun**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Verification Rerun\*\*(:| —( |$))'` — expected: exit 0.
- `tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/events.md | grep -qF -- "failure_kind" || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/events.md "failure_kind" >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Core Feature 9, User Experience (Retry), Glossary (**Verification Rerun**).
- `_techspec.md` → API Contract 2, Data Models, Coverage Map, Build Order 2, Decisions.
- ADR-0492.

## Result

Skills loaded: implement-task, domain-modeling, tech-writer, evidence-gate, systematic-debugging

- The deliver guide and skill reference describe eligibility, the running blocker and the environment park; both events surfaces describe `failure_kind` and `rerun`. A focused `rg` inspection found the requested phrases on all four surfaces. The glossary now defines Verification Rerun with its ADR.
- Raised both skill version keys to 0.1.302. `make skills-sync`, the owned-skill version recording command, and the skill coverage recording command ran in the required order and exited 0. The version record contains 0.1.302; the coverage map generator left its existing bytes unchanged. `sha256sum` showed matching hashes for each of the three skill file pairs.
- The changed-file postflight (`git status --short` and `git diff --stat`) showed that the only changed Governed Paths are the authorized Roundfix SKILL.md pair and the canonical deliver and events references. The embedded reference mirrors and records are ordinary paths under the authorization. `git diff --check` passed.
- `go test ./skills` passed. `go test -tags docscontract ./internal/docscontract` initially found the glossary entry lacked an `_Avoid_` line; after adding it, the whole package passed (126.108s). The Daemon owns the declared Verification and settlement.

## Carry-forward provenance

- Source Run: `run_20261211T165013Z_06d55148be1da3f8`
- Source commit: `0610a0b2259a7c77de6496b93127f6821cfc750b`
