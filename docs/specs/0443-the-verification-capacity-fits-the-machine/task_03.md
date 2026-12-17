---
task: task_03
spec: 0443-the-verification-capacity-fits-the-machine
status: pending
type: docs
complexity: medium
---

# Task 03: Align the capacity decision and shipped guidance

## Overview

Update the existing capacity contract, the operator documentation, and the Roundfix setup reference to match the two product slices. This Task requires the bounded owned-skill grant before execution.

## Requirements

1. MUST amend the default and template rule in ADR-0384 through the next ADR, retaining its authority and sharing rules. Reserve the next ordinal named in Context and recheck it before freezing the plan. Keep ADR-0385's budget rule. In the new ADR and configuration guide, identify the earlier capacity-one budget example as arithmetic for an effective capacity of one.
2. MUST revise the **Machine Verification Capacity** glossary definition through domain-modeling, describe the setting source and Doctor behavior in the public guides, and keep the setup, init and configuration content consistent with their observable behavior.
3. MUST align the owned Roundfix skill's setup and implementation references with the computed default, update its version fields, and stay within the four governed paths in the bounded grant. Use `make skills-sync`, the existing `-record-skill-versions` step, and `make baseline-digests` in their sanctioned update modes. Verify byte equality of both reference pairs and the version ledger.
4. MUST run the existing `-record-skill-coverage` step for the affected guide fingerprints and coverage review. The record stays in this same slice with the guide edits.
5. MUST keep the width and byte-limit of the Roundfix skill entry and leave all unrelated skills, profiles, workflows, tools, and pins unchanged.

## Subtasks

- [ ] Record the default-only amendment and update the glossary.
- [ ] Align init, setup, configuration and Doctor guides with implementation.
- [ ] Refresh and verify the owned skill and surface records under the grant.

## Acceptance Criteria

- [ ] The accepted amendment points to ADR-0384, which carries its lifecycle reference. No shared admission or budget obligation is altered beyond the default.
- [ ] The guides and setup reference agree on the commented template, precedence including off, and Doctor warning and wait reporting. The implementation reference describes the host-derived default and retains the existing admission and core-budget rules.
- [ ] The canonical and embedded setup references match byte for byte, as do the implementation references. The skill version is recorded and the changed behavior matches the guide fingerprints.

## Context

- instruction: `docs/agents/domain.md`
- instruction: `docs/agents/docs-layout.md`
- interface: `CONTEXT.md`
- interface: `docs/adr/0384-a-machine-verification-capacity-bounds-the-verifications-of-every-repository.md`
- creates: `docs/adr/0502-the-machine-verification-capacity-default-uses-host-cpu-and-memory.md`
- interface: `docs/user-guide/configuration.md`
- interface: `docs/user-guide/commands/init.md`
- interface: `docs/user-guide/commands/setup.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`
- interface: `.agents/skills/roundfix/references/implement.md`
- interface: `.agents/skills/roundfix/references/setup.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/references/implement.md`
- interface: `skills/roundfix/references/setup.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`

## Consumers

- Roundfix setup reference, version record and embedded mirror — consumers: `./skills`
- Public Behavior Surface and Skill Coverage records — consumers: `./internal/docscontract`

## Verification

- `grep -F -- '**Machine Verification Capacity**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Machine Verification Capacity\*\*(:| —( |$))'` — expected: exit 0.
- `grep -qF -- 'the-machine-verification-capacity-default-uses-host-cpu-and-memory' docs/adr/0384-a-machine-verification-capacity-bounds-the-verifications-of-every-repository.md && cmp -s .agents/skills/roundfix/references/setup.md skills/roundfix/references/setup.md && cmp -s .agents/skills/roundfix/references/implement.md skills/roundfix/references/implement.md` — expected: exit 0 for the amendment marker and both mirror comparisons.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./skills -run '^(TestEveryOwnedSkillVersionIsRecorded|TestRoundfixSkillEntryFileStaysWithinItsBudget)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestEveryOwnedSkillVersionIsRecorded TestRoundfixSkillEntryFileStaysWithinItsBudget; do grep -q -- "--- PASS: $t " "$f" || { cat "$f"; printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0 and a PASS line for every selected test.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v -tags docscontract ./internal/docscontract -run '^(TestTheSkillCoverageMapIsCurrent)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestTheSkillCoverageMapIsCurrent; do grep -q -- "--- PASS: $t " "$f" || { cat "$f"; printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0 and a PASS line for every selected test.

## References

- [_prd.md](./_prd.md) → Core Feature 5, Glossary.
- [_techspec.md](./_techspec.md) → API Contracts 1–3, ADR Alternatives, Build Order 3.
- ADR-0384, ADR-0385.
