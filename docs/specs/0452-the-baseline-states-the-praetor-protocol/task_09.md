---
task: task_09
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: chore
complexity: medium
---

# Task 09: Turn the Coordination Protocol on in this repository

## Overview

This repository answers the four decisions with the values its own rules hold today, receives the coordination guide with its committed queue policy, the root section and the two gated clauses through the Managed Refresh, and its own rules lose what the guide now states, so each coordination rule has one place.

## Requirements

1. MUST run the third command of `_authorization.md` → Sanctioned regeneration exactly as written, with `coordination.enabled=true`, `coordination.destination=default/praetor`, `coordination.user=Marcio` and `coordination.inbox_watch=~/.vault/scripts/vigiar-caixa.sh`, and then the fourth, the plain Managed Refresh, which MUST report `File changes: 0`.
2. MUST change `AGENTS.md`, `docs/agents/agent-instructions.md`, `docs/agents/coordination.md` and `docs/agents/setup-context.json` only through those two commands, never by hand, and write by hand only `docs/agents/specific-repository.md` and the new test file `internal/baseline/coordination_repocontract_test.go`; `CLAUDE.md` stays the link to `AGENTS.md`.
3. MUST remove from `docs/agents/specific-repository.md` → `## Coordination between sessions` every rule the coordination guide now states — the Run sessions that send no message, the inbox watch, the single channel without acknowledgements, the `URGENTE:` subject rule and the naming of the decision and Spec event blocks — and keep what is only this repository's, such as following Runs and the queue by script and the `PEDIDO DE ENVIO` block, which the protocol does not hold. Nothing leaves that file for the committed queue policy, which it never held.
4. MUST add the test TestThisRepositoryStatesTheCoordinationProtocolOnlyInItsGuide in the new file `internal/baseline/coordination_repocontract_test.go` with the build tag `repocontract`: `docs/agents/specific-repository.md` holds none of the headers `PEDIDO DE DECISÃO`, `DECISÃO DE` and `SPEC PARA O QUADRO`, no `URGENTE:` rule and not `vigiar-caixa`, and `docs/agents/coordination.md` holds all of them. The test MUST also find the committed queue policy in `docs/agents/coordination.md`, by the phrase Task 12 fixes for the queue-commitment rule.
5. MUST NOT change any Governed Path outside `_authorization.md` → paths.

## Subtasks

- [ ] Run the Managed Refresh with the four answers
- [ ] Run the plain Managed Refresh and confirm no file changes
- [ ] Remove the duplicated coordination rules from this repository's own rules
- [ ] Add the repository contract test

## Acceptance Criteria

- [ ] `docs/agents/coordination.md` exists and names `default/praetor` and the watch command; `docs/agents/setup-context.json` records the four answers.
- [ ] `docs/agents/coordination.md` states the committed queue policy, written there by the Managed Refresh and never by hand.
- [ ] No coordination rule is stated both in the coordination guide and in `docs/agents/specific-repository.md` (Success Metric 3).
- [ ] A second Managed Refresh reports `File changes: 0`.

## Context

- interface: `AGENTS.md`
- interface: `docs/agents/agent-instructions.md`
- creates: `docs/agents/coordination.md`
- interface: `docs/agents/setup-context.json`
- interface: `docs/agents/specific-repository.md`
- creates: `internal/baseline/coordination_repocontract_test.go`

## Consumers

- This repository's rendered guides and Setup Manifest — consumers: `./internal/baseline`

## Verification

- `test -f docs/agents/coordination.md || exit 1; grep -qF -- 'coordination.enabled' docs/agents/setup-context.json || exit 1; f="$(mktemp)"; go test -count=1 -v -tags repocontract ./internal/baseline -run '^(TestThisRepositoryStatesTheCoordinationProtocolOnlyInItsGuide)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestThisRepositoryStatesTheCoordinationProtocolOnlyInItsGuide; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_techspec.md` → Build Order 6; Testing Approach → Repository contract
- `_prd.md` → Core Features 16 and 18; Success Metric 3; User Story 1
- ADR-0497
