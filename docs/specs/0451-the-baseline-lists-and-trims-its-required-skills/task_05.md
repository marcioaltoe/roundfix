---
task: task_05
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: completed
type: docs
complexity: medium
---

# Task 05: The glossary and the user guide tell adopters what the cut leaves and how to remove the copies

## Overview

After the modules are trimmed, the glossary and the user guide still state the old Baseline. This Task defines the Required Skills List and corrects Retired Skill in the glossary. It also writes the adopters' passage of Core Feature 12 in the user guide of the Baseline Command and corrects the guide's sentence that says the `backend` module requires seven `inngest-*` skills. The release's notes take their text from this passage. The slice is verifiable on its own through the glossary checks, the guide's text and the Skill Coverage Map test.

## Requirements

1. MUST define **Required Skills List** in `CONTEXT.md` through the domain-modeling skill, in the entry format of the glossary: `**Required Skills List**:` followed by one definition line saying that it is the list of the skills each module of the Context-Driven Baseline itself requires, printed by `roundfix baseline skills list` and published with each release as `baseline-required-skills.json`, with a link to ADR-0495, and an `_Avoid_:` line.
2. MUST change the definition of **Retired Skill** in `CONTEXT.md` through the domain-modeling skill so that it says that a skill is retired only when Roundfix names it in the Retired Skills, that a skill which only leaves a module's required skills is not one, and that the `backend` module requires five of the seven `inngest-*` skills, with a link to the decision record numbered 0496 that task_04 writes. The definition contains the exact words `five of the seven`.
3. MUST add to `docs/user-guide/commands/baseline.md` the section `### Skills the Baseline no longer requires`, written for adopters. It names the twenty-two skills by module as Core Feature 5 lists them. It names the commands an adopter runs to take the release: the Upgrade Command, then `roundfix baseline update` with its preview and approval. It names the check that validates the result: the Doctor Command reports the Repository Skill Set ready, and a second update preview plans no change. It tells how to remove a copy by hand, the way the guide's `### Retired skills` section already tells for a kept copy of a Retired Skill: the skill's folder, the harness's entry for it and its lock entry. It says that removal is the adopter's choice and that no Roundfix command performs it.
4. MUST correct the guide's sentence in `### Retired skills` that says the seven `inngest-*` skills are what the `backend` module requires instead, so that it says the module requires five of them.
5. MUST run the `-record-skill-coverage` step, `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, after the last edit of the guide, keeping the bytes it writes to `docs/references/behavior-surfaces.json`, and update the `review` line of the entry `guide docs/user-guide/commands/baseline.md` in `docs/references/skill-coverage.json` with the date and the reason the Roundfix skill's Baseline reference needs no text for this passage: an Agent follows the guide, and no Roundfix command removes a skill.
6. MUST NOT change a Baseline module, the Roundfix skill, a decision record, a Go source or test, or a Governed Path.

## Subtasks

- [ ] Define the Required Skills List and correct Retired Skill through domain-modeling.
- [ ] Write the adopters' section of the guide and correct the `inngest-*` sentence.
- [ ] Run the skill coverage record and update the guide entry's review.

## Acceptance Criteria

- [ ] `CONTEXT.md` defines the Required Skills List, and its Retired Skill says that leaving a module's required skills does not retire a skill.
- [ ] The guide's adopters' section names the twenty-two skills by module, the Upgrade Command, `roundfix baseline update`, the validation by the Doctor Command and a second preview, and the manual removal as the adopter's choice.
- [ ] The Skill Coverage Map test passes.

## Context

- instruction: `.agents/skills/domain-modeling/SKILL.md`
- instruction: `docs/agents/domain.md`
- interface: `CONTEXT.md`
- interface: `docs/user-guide/commands/baseline.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`

## Consumers

- The guide page's Behavior Surface fingerprint and its Skill Coverage Map entry — consumers: `./internal/docscontract`

## Verification

- `grep -F -- '**Required Skills List**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Required Skills List\*\*(:| —( |$))'` — expected: exit 0.
- `grep -F -- '**Retired Skill**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Retired Skill\*\*(:| —( |$))' || exit 1; tr -s '[:space:]' ' ' < CONTEXT.md | grep -qF -- "five of the seven" || { printf 'missing phrase in %s: %s\n' CONTEXT.md "five of the seven" >&2; exit 1; }` — expected: exit 0.
- `grep -q '^### Skills the Baseline no longer requires$' docs/user-guide/commands/baseline.md || { echo 'guide lacks the adopters section' >&2; exit 1; }; for s in inngest-middleware inngest-setup vertical-slice-architecture core-web-vitals fixing-motion-performance frontend-docs react-hook-form-zod tanstack-table wcag-audit-patterns web-design-guidelines golang-lint fastapi developing-with-streamlit clap-rust cut-release bubbletea architectural-analysis business-storyteller git-rebase typescript-advanced; do grep -qF -- "$s" docs/user-guide/commands/baseline.md || { printf 'guide does not name %s\n' "$s" >&2; exit 1; }; done; f="$(mktemp)"; go test -count=1 -v -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- '--- PASS: TestTheSkillCoverageMapIsCurrent ' "$f" || { echo 'missing pass: TestTheSkillCoverageMapIsCurrent' >&2; exit 1; }` — expected: exit 0.

## References

- `_prd.md` → Goals (fourth), User Story 4, Core Features 10 and 12, Glossary, Decisions (the Delegated Decision of the PRD phase).
- `_techspec.md` → Coverage Map (Core Features 10 and 12), Build Order 2 and 6, Risks & Considerations (Restore).
- ADR-0495, ADR-0350, ADR-0380; the decision record numbered 0496 that task_04 writes.

## Result

Skills loaded: implement-task, domain-modeling, tech-writer, evidence-gate

- Defined Required Skills List and distinguished skills leaving module requirements from Retired Skills; the glossary states the five of seven Inngest requirement and links the decisions.
- Added the adopter passage listing all 22 skills by module, upgrade and update steps, Doctor and second-preview checks, and optional manual removal; corrected the retired-skills count.
- Ran the required skill coverage record command successfully (`ok roundfix/internal/docscontract`); it updated the behavior surface fingerprint. Updated the coverage review rationale.
- Attempted the whole `go test -count=1 -tags docscontract ./internal/docscontract` package; it did not return during the session and was interrupted, so its outcome remains unverified. The Daemon owns the declared Verification.

Verification feedback repair: restored the Retired Skill entry's original `_Avoid_` line after the glossary contract identified it missing. After that edit, `go test -count=1 -tags docscontract ./internal/docscontract` passed (140.446s), including the glossary and Skill Coverage Map contracts.

## Carry-forward provenance

- Source Run: `run_20261213T010749Z_5770889e55e2cc19`
- Source commit: `ce998afe81e6615130b93bac3338031f35c29947`
