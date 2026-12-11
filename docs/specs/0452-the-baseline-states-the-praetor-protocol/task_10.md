---
task: task_10
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: docs
complexity: low
---

# Task 10: Accept ADR-0497, mark ADR-0354 amended and define the protocol's terms

## Overview

ADR-0497 becomes `accepted` with its Knowledge Mark and its export line, ADR-0354 records that ADR-0497 amends it for an adopter with the protocol on, and the glossary gains the four terms the Spec coins and the changed definition of the Spec Event Announcement.

## Requirements

1. MUST set ADR-0497's `status` to `accepted`, its Knowledge Mark `knowledge` to `true`, update `updated_at`, and add its path to `.secondbrain-export` between the standard-export markers.
2. MUST add `amended_by: [ADR-0497]` to ADR-0354's header and, after the text that changed, a dated notice beginning `Amended by ADR-0497 (YYYY-MM-DD)` that says the adopter's answer to a Baseline decision may define the destination, as `docs/agents/docs-layout.md` requires; ADR-0354 stays `accepted`.
3. MUST write through domain-modeling the `CONTEXT.md` entries **Coordination Protocol**, **Coordinator**, **Coordination Block** and **Inbox Watch**, each a Glossary Definition line followed by its definition and `_Avoid_:` line, as `_prd.md` → Core Features 1, 6 and 10 define them.
4. MUST change the definition of **Spec Event Announcement** to say that the destination and format may also be defined by the adopter's answer to a Baseline decision, citing ADR-0497 (`_prd.md` → Core Feature 15).

## Subtasks

- [ ] Accept ADR-0497 and add its export line
- [ ] Mark ADR-0354 amended
- [ ] Add the four glossary entries
- [ ] Change the Spec Event Announcement entry

## Acceptance Criteria

- [ ] ADR-0497 is accepted with `knowledge: true` and listed in `.secondbrain-export`.
- [ ] ADR-0354 carries `amended_by: [ADR-0497]` and the dated notice.
- [ ] Each new term has a Glossary Definition line, and the Spec Event Announcement entry cites ADR-0497.

## Context

- interface: `docs/adr/0497-the-baseline-states-the-coordination-protocol-for-an-adopter-that-turns-it-on.md`
- interface: `docs/adr/0354-the-spec-skills-announce-spec-events-only-through-the-users-own-instructions.md`
- interface: `CONTEXT.md`
- interface: `.secondbrain-export`

## Consumers

None. The Task changes decision records and the glossary, which no code consumes.

## Verification

- `grep -q '^status: accepted$' docs/adr/0497-the-baseline-states-the-coordination-protocol-for-an-adopter-that-turns-it-on.md || exit 1; grep -q '^knowledge: true$' docs/adr/0497-the-baseline-states-the-coordination-protocol-for-an-adopter-that-turns-it-on.md || exit 1; grep -qxF -- 'docs/adr/0497-the-baseline-states-the-coordination-protocol-for-an-adopter-that-turns-it-on.md' .secondbrain-export || exit 1` — expected: exit 0.
- `grep -q '^amended_by: .ADR-0497.$' docs/adr/0354-the-spec-skills-announce-spec-events-only-through-the-users-own-instructions.md || exit 1; tr -s '[:space:]' ' ' < docs/adr/0354-the-spec-skills-announce-spec-events-only-through-the-users-own-instructions.md | grep -qF -- 'Amended by ADR-0497 (' || { printf 'missing phrase in %s: %s\n' docs/adr/0354-the-spec-skills-announce-spec-events-only-through-the-users-own-instructions.md 'Amended by ADR-0497 (' >&2; exit 1; }` — expected: exit 0.
- `grep -F -- '**Coordination Protocol**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Coordination Protocol\*\*(:| —( |$))'` — expected: exit 0.
- `grep -F -- '**Coordinator**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Coordinator\*\*(:| —( |$))'` — expected: exit 0.
- `grep -F -- '**Coordination Block**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Coordination Block\*\*(:| —( |$))'` — expected: exit 0.
- `grep -F -- '**Inbox Watch**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Inbox Watch\*\*(:| —( |$))'` — expected: exit 0.
- `grep -F -- '**Spec Event Announcement**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Spec Event Announcement\*\*(:| —( |$))' || exit 1; grep -A1 -F -- 'Announcement**:' CONTEXT.md | grep -q 'ADR-0497'` — expected: exit 0.

## References

- `_techspec.md` → Build Order 5; Coverage Map → Core Feature 15
- `_prd.md` → Core Feature 15; `## Glossary`
- ADR-0497; ADR-0354
