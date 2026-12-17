---
task: task_01
spec: 0443-the-verification-capacity-fits-the-machine
status: pending
type: backend
complexity: medium
---

# Task 01: Resolve machine-sized capacity and generate compatible User Config

## Overview

Implement the computed default at the shared configuration boundary. The actual init and setup paths write a legacy-readable comment. Existing Run and Delivery Queue consumers receive the effective value from the same resolver.

## Requirements

1. MUST resolve the capacity and origin from the same host snapshot in configuration and proposal resolution, with the exact arithmetic and conservative fallback in the TechSpec.
2. MUST keep User Config value precedence, the existing negative-value refusal, and the existing warning and ignore behavior for Project Config.
3. MUST use the same default renderer for init and setup. The generated file must have no active machine capacity key. A commented example names the computed value and the effect of zero.
4. MUST keep Run and Delivery Queue use of the effective integer, existing FIFO and reclaim semantics, the core budget formula and the explicit environment override, without a dependency change.
5. MUST add the named candidate-specific tests and retain the existing consumer checks. Use fresh homes for product commands and injected machine inputs for test determinism.

## Subtasks

- [ ] Introduce the pure capacity rule and platform resource readers.
- [ ] Resolve the source consistently and update the User Config template.
- [ ] Exercise default, explicit settings, template compatibility and existing consumers.

## Acceptance Criteria

- [ ] Synthetic 10-CPU/16-GiB input yields capacity two. CPU-bound, memory-bound, invalid and tiny inputs prove the integer boundaries and fallback.
- [ ] Missing, explicit one, explicit two, explicit zero, invalid and ignored Project Config values produce the specified effective state and origin.
- [ ] Init and setup write a comment with the computed recommendation, preserve an existing file in their normal modes, and leave the new file readable with the key absent to a pre-change reader.
- [ ] Daemon and queue configuration consumers receive the same effective integer. The pre-existing exported Go budget and positive environment override still pass.

## Context

- instruction: `docs/adr/0384-a-machine-verification-capacity-bounds-the-verifications-of-every-repository.md`
- instruction: `docs/adr/0385-each-verification-receives-a-verification-core-budget-in-its-environment.md`
- interface: `internal/config/config.go`
- interface: `internal/config/config_test.go`
- interface: `internal/config/machine_verification_config_test.go`
- creates: `internal/config/verification_resources.go`
- creates: `internal/config/verification_resources_darwin.go`
- creates: `internal/config/verification_resources_linux.go`
- creates: `internal/config/verification_resources_other.go`
- creates: `internal/config/verification_resources_test.go`
- creates: `internal/cli/verification_config_defaults_test.go`

## Consumers

- User Config precedence and generated schema — consumers: `./internal/config`, `./internal/cli`
- Effective capacity in the Run and Delivery Queue — consumers: `./internal/cli`, `./internal/daemon`, `./internal/store`
- Verification Core Budget through existing consumers — consumers: `./internal/corebudget`, `./internal/daemon`

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./internal/config -run '^(TestComputedVerificationCapacityResources|TestLoadVerificationCapacityHierarchy|TestTheUserConfigTemplateWritesRunsMaxVerifying)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestComputedVerificationCapacityResources TestLoadVerificationCapacityHierarchy TestTheUserConfigTemplateWritesRunsMaxVerifying; do grep -q -- "--- PASS: $t " "$f" || { cat "$f"; printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0 and a PASS line for every selected test.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./internal/cli -run '^(TestInitAndSetupWriteACompatibleComputedCapacityComment|TestImplementGivesTheEngineTheUserConfigMachineCapacity|TestTheRepositoryGateHoldsTheMachineCapacityWhileItRuns)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestInitAndSetupWriteACompatibleComputedCapacityComment TestImplementGivesTheEngineTheUserConfigMachineCapacity TestTheRepositoryGateHoldsTheMachineCapacityWhileItRuns; do grep -q -- "--- PASS: $t " "$f" || { cat "$f"; printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0 and a PASS line for every selected test.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./internal/store -run '^(TestMachineVerificationCapacityServesWaitersInTicketOrder|TestMachineVerificationCapacityNeverHoldsMoreThanItsUnits|TestMachineVerificationCapacityOffWritesNothing)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestMachineVerificationCapacityServesWaitersInTicketOrder TestMachineVerificationCapacityNeverHoldsMoreThanItsUnits TestMachineVerificationCapacityOffWritesNothing; do grep -q -- "--- PASS: $t " "$f" || { cat "$f"; printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0 and a PASS line for every selected test.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./internal/corebudget -run '^(TestTheVerificationCoreBudgetIsHalfTheLogicalCPUsDividedByTheMachineCapacity|TestAnExplicitGOMAXPROCSWinsTheVerificationCoreBudget)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestTheVerificationCoreBudgetIsHalfTheLogicalCPUsDividedByTheMachineCapacity TestAnExplicitGOMAXPROCSWinsTheVerificationCoreBudget; do grep -q -- "--- PASS: $t " "$f" || { cat "$f"; printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0 and a PASS line for every selected test.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./internal/daemon -run '^(TestEveryRunVerificationAndAgentSessionReceivesTheCoreBudget)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestEveryRunVerificationAndAgentSessionReceivesTheCoreBudget; do grep -q -- "--- PASS: $t " "$f" || { cat "$f"; printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0 and a PASS line for every selected test.

## References

- [_prd.md](./_prd.md) → Goals 1–2, Stories 1–2, Core Features 1–3.
- [_techspec.md](./_techspec.md) → API Contract 1, API Contract 2, Data Models 1–3 and 5, Build Order 1.
- ADR-0384, ADR-0385.
