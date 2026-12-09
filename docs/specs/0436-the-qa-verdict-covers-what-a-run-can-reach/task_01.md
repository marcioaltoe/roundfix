---
task: task_01
spec: 0436-the-qa-verdict-covers-what-a-run-can-reach
status: pending
type: backend
complexity: high
---

# Task 01: A declaration names its owner and its deadline, and the Spec Consistency Check asks for them

## Overview

A declaration under `## Unreachable Acceptance` gains an `owner:` and a `due:` line, a section with no declaration says `None.` with its reason, and the Spec Consistency Check reports a PRD without the section, a declaration without its owner or its deadline, and a deadline that is no whole number of days, from the commit that adds the write-prd reference that documents them. The write-prd and write-tasks skills, the Roundfix skill's Spec reference, the user guide and the glossary say so. The slice is verifiable on its own: a PRD written after the reference is held to the rule and one written before is not.

## Requirements

1. MUST read `owner:` and `due:` as fields of a declaration, in any order after `criterion:`, as the TechSpec's API Contract 1 and Interfaces (`UnreachableDeclaration`, `PostMergeCheck`) state; a `due:` that is not a whole number from 1 to 3650 is an `UnreachableDeclarationError` naming the field `due`; a paragraph that begins `None.` is read as no declaration; a line of an older PRD that is none of the five labels is read as it is today.
2. MUST make the detector that reports `SC-UNREACHABLE-UNREAD` also report, with severity error, the three summaries of API Contract 2, each with a `fix:` line naming the field and the reference, only when the commit that first added `.agents/skills/write-prd/references/unreachable-acceptance.md` is an ancestor of the commit that added the PRD; a repository without the reference skips the three and names the skip; an uncommitted PRD or an unreadable history is held to them.
3. MUST add the reference `unreachable-acceptance.md` to the write-prd skill, stating what a declaration covers (the network, a credential the repository cannot hold, a release, a deploy or a measurement in production), its five fields, that the owner is a role, a session or a project and never a person's contact detail, that `due` is days counted from the merge, that a PRD always carries the section, and that every numbered Success Metric is either named by a declaration or verified in the Run. The PRD template carries the section with an example declaration and the `None.` form; the write-prd skill points to the reference.
4. MUST add to the write-tasks skill, under a heading of its own, what a declaration covers and that a QA Task asks for no Pull Request row while none is open and for no row of a criterion that a declaration with an owner and a deadline names; and to the Roundfix skill's Spec reference the three new reports of `SC-UNREACHABLE-UNREAD`.
5. MUST change the user guide's description of Unreachable Acceptance and the definition of **Unreachable Acceptance** in `CONTEXT.md` through domain-modeling, so the definition names the owner, the deadline and the **Post-Merge Check** a declaration becomes.
6. MUST regenerate the mirrors with `make skills-sync`, record each changed skill's version with `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, and record the Behavior Surface Record with `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`; each command writes only the outputs the Spec's `_authorization.md` lists for it.
7. MUST add the tests named in Verification, beside the existing reader and detector tests, with a Git fixture on each side of the horizon; every new or changed top-level test calls `t.Parallel()` first. `TestCheckCorpusGolden` and `TestCheckActiveCorpusHasNoErrors` stay green with no change to the checker's corpus.
8. MUST NOT change a Governed Path other than these paths of the Spec's `_authorization.md`: `.agents/skills/write-prd/SKILL.md`, `skills/write-prd/SKILL.md`, `.agents/skills/write-prd/references/prd-template.md`, `skills/write-prd/references/prd-template.md`, `.agents/skills/write-prd/references/unreachable-acceptance.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md` and `.agents/skills/roundfix/references/spec.md`. The `_authorization.md` list bounds the Governed Paths and no other path; this Task also changes the ordinary paths its Context declares, which are not Governed Paths: the Go sources and tests of the reader and the detector, the mirrors `skills/write-prd/references/unreachable-acceptance.md` and `skills/roundfix/references/spec.md`, the user-guide page, `CONTEXT.md`, `skills/testdata/owned-skill-versions.json` and `docs/references/behavior-surfaces.json`.

## Subtasks

- [ ] Read `owner:`, `due:` and `None.` in the declaration reader.
- [ ] Report the three cases from the horizon in the Spec Consistency Check.
- [ ] Write the write-prd reference and the PRD template section.
- [ ] State the rule in the write-tasks skill and the Roundfix skill's Spec reference.
- [ ] Update the user guide and the glossary.
- [ ] Mirrors, skill versions and the Behavior Surface Record.

## Acceptance Criteria

- [ ] A declaration with `owner:` and `due: 45` reads as a Post-Merge Check; one with `due: 45d`, `due: 0` or `due: 3651` is an error naming `due`; a `None.` paragraph holds no declaration.
- [ ] For a PRD committed after the reference, the check reports a missing section, a missing owner, a missing due and a due that is no whole number, each by its summary, and the strict check refuses each; a PRD committed before the reference is not reported; an uncommitted PRD is held to the rule.
- [ ] A repository without the reference names the skip and reports none of the three.
- [ ] The write-prd reference exists with its mirror, and the write-tasks skill says that a QA Task asks for no Pull Request row while none is open.
- [ ] The definition of **Unreachable Acceptance** names the Post-Merge Check.

## Context

- instruction: `docs/agents/domain.md`
- interface: `internal/spec/spec.go`
- interface: `internal/spec/spec_test.go`
- interface: `internal/spec/unreachable_unread_test.go`
- interface: `internal/speccheck/unreachable.go`
- interface: `internal/speccheck/unreachable_test.go`
- creates: `.agents/skills/write-prd/references/unreachable-acceptance.md`
- creates: `skills/write-prd/references/unreachable-acceptance.md`
- interface: `.agents/skills/write-prd/references/prd-template.md`
- interface: `skills/write-prd/references/prd-template.md`
- interface: `.agents/skills/write-prd/SKILL.md`
- interface: `skills/write-prd/SKILL.md`
- interface: `.agents/skills/write-tasks/SKILL.md`
- interface: `skills/write-tasks/SKILL.md`
- interface: `.agents/skills/roundfix/references/spec.md`
- interface: `skills/roundfix/references/spec.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The declaration reader and the `SC-UNREACHABLE-UNREAD` reports — consumers: `./internal/spec`, `./internal/speccheck`, `./internal/docscontract`

## Verification

- `out="$(go test -count=1 -v -run '^(TestUnreachableDeclarationReadsOwnerAndDue|TestUnreachableDeclarationRefusesADueThatIsNoWholeNumber|TestUnreachableAcceptanceNoneHoldsNoDeclaration)$' ./internal/spec 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestUnreachableDeclarationReadsOwnerAndDue TestUnreachableDeclarationRefusesADueThatIsNoWholeNumber TestUnreachableAcceptanceNoneHoldsNoDeclaration; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestUnreachableAcceptanceOwnerAndDueFromTheHorizon|TestUnreachableAcceptanceSectionRequiredFromTheHorizon|TestUnreachableAcceptanceRuleSkippedWithoutTheReference)$' ./internal/speccheck 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestUnreachableAcceptanceOwnerAndDueFromTheHorizon TestUnreachableAcceptanceSectionRequiredFromTheHorizon TestUnreachableAcceptanceRuleSkippedWithoutTheReference; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `test -f .agents/skills/write-prd/references/unreachable-acceptance.md && cmp -s .agents/skills/write-prd/references/unreachable-acceptance.md skills/write-prd/references/unreachable-acceptance.md && cmp -s .agents/skills/write-tasks/SKILL.md skills/write-tasks/SKILL.md && grep -q 'owner:' .agents/skills/write-prd/references/prd-template.md && grep -q 'due:' .agents/skills/write-prd/references/prd-template.md && grep -F -- '**Unreachable Acceptance**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Unreachable Acceptance\*\*(:| —( |$))' && grep -A1 -E '^[*][*]Unreachable.Acceptance[*][*]:' CONTEXT.md | grep -q 'Post-Merge' && go test -count=1 ./skills ./internal/spec ./internal/speccheck` — expected: exit 0.
- `grep -q 'unreachable-acceptance' .agents/skills/write-prd/SKILL.md && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Story 5, Core Features 1, 2, 3 and 14, Success Metric 5, Decisions (delegated: the mandatory section, the deadline in days).
- `_techspec.md` → Build Order 1, API Contracts 1 and 2, Interfaces (`UnreachableDeclaration`), Data Models (Declaration, invariant 1), Testing Approach.
- ADR-0467, ADR-0093, ADR-0168, ADR-0183, ADR-0455.
