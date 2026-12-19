---
status: accepted
amends: [ADR-0384]
knowledge: true
created_at: 2026-12-19T22:27:57Z
updated_at: 2026-12-19T22:27:57Z
deprecated_at: null
superseded_by: null
---

# The Machine Verification Capacity default uses host CPU and memory

## Context

[ADR-0384](0384-a-machine-verification-capacity-bounds-the-verifications-of-every-repository.md) chose one machine-wide Verification slot. Larger hosts can accommodate more concurrent Verifications while retaining the shared admission gate.

## Decision

When User Config omits `runs.max_verifying`, compute the capacity as `max(1, min(logical CPUs / 4, memory bytes / (6 * 1024^3)))`, using integer division. If either resource input is unavailable, use one. An explicit User Config value takes precedence, including zero which turns the bound off. Project Config cannot set it.

New User Config templates from init and setup show the computed recommendation on a commented line, so the absent key stays compatible with older readers. Existing explicit values remain authoritative. ADR-0384's admission, sharing and proof-based reclamation rules remain in force.

[ADR-0385](0385-each-verification-receives-a-verification-core-budget-in-its-environment.md) retains its budget formula and explicit `GOMAXPROCS` precedence. Its capacity-one budget example is arithmetic for an effective capacity of one.

## Considered options

- Keep a default of one: rejected because it leaves capable hosts underused.
- Divide dynamically by active holders: rejected because the existing budget is computed from configuration at startup.

## Consequences

The default can admit more concurrent Verifications on larger hosts. Operators can still choose an explicit capacity or disable the bound, and Doctor reports the estimate and recorded waits to inform that choice.
