---
spec: 0427-the-roundfix-skill-deliver-reference-names-the-decision-needed-line
prd: _prd.md
created: 2026-12-06
---

# The roundfix skill's deliver reference names the Decision Needed Line — Technical Spec

## Executive Summary

One paragraph goes into `skills/roundfix/references/deliver.md` and its `.agents/skills` mirror, after the `Run:` lines block, with the text of the deliver guide's paragraph. The skill version test records the new version in both `SKILL.md` files and in `skills/testdata/owned-skill-versions.json`, and the coverage map is re-recorded. No code changes.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0458 applies unchanged; ADR Alternatives relates it. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected paths authorized by the maintainer's decision of 2026-12-06. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0427-the-roundfix-skill-deliver-reference-names-the-decision-needed-line/_authorization.md`; bounded files: `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`.

## System Architecture

- Deliver reference (`skills/roundfix/references/deliver.md`, mirrored to `.agents/skills/roundfix/references/deliver.md`): a paragraph after the `Run:` lines block.
- Skill version record (`skills/testdata/owned-skill-versions.json`, and the `version:` lines of both roundfix `SKILL.md` files): written by the skill version test.

## Implementation Design

### Interfaces

None. No code changes.

### Data Models

None.

### API Contracts

None. No command, flag or output changes.

### Surface Transcripts

None. No command surface changes its output.

## Coverage Map

- Goal 1, Core Feature 1, Success Metric 1, Success Metric 2 → Deliver reference.
- Core Feature 2, Success Metric 3 → Skill version record.

Deviations from the PRD: None.

## Absence Evidence

None. Nothing new is created; the paragraph's absence is recorded in `references/sources.md` section 2.

## ADR Alternatives

- ADR-0458: applied unchanged; the paragraph describes the status line that ADR decided, and none of its rejected options.

## Integration Points

Adopters receive the paragraph at their next skill sync.

## Testing Approach

The Task's Verification checks the line in both copies, their byte equality, the skill version test and the documentation contracts.

## Build Order

1. The paragraph in both copies, with the version and coverage records.

## Risks & Considerations

None beyond a version raise of the roundfix skill.

## Glossary

None.

## Decisions

None.
