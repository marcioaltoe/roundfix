---
task: task_02
spec: 0443-the-verification-capacity-fits-the-machine
status: pending
type: backend
complexity: medium
---

# Task 02: Report capacity and recent acquired waits in Doctor

## Overview

Read recent acquired waits through the existing read-only Run store and extend the established Doctor line. The CLI retains its command shape and reports missing data independently of the operator's setting.

## Requirements

1. MUST measure count, total and longest waits from eligible retained events in the seven-day window. Keep the Run Event storage schema and writer unchanged.
2. MUST report effective value, source, estimate, holder/waiter details and the wait summary through the existing Doctor check. Preserve existing unreadable entry findings and the independent core-budget diagnostic.
3. MUST warn about a smaller positive explicit value with observed waits and about a value above a complete resource estimate. Explicit zero is off. Distinguish invalid or unavailable data from a measured zero.
4. MUST cover both draft transcript cases with a single named fixture test that verifies complete stdout, stderr, exit code and only declared controlled variation. Keep the existing public CLI text contract, with no new output format.
5. MUST update the public Doctor command guide with the changed line and warning semantics, then use the existing `-record-skill-coverage` step to regenerate that guide's fingerprints.

## Subtasks

- [ ] Add the typed read-only aggregate and reconstruct exact boundary times.
- [ ] Render the Doctor states and warning guidance using the effective and computed data.
- [ ] Add the complete fixture transcripts and preserve existing capacity tests.

## Acceptance Criteria

- [ ] A readable store reports zero or the exact aggregate, including events at the boundaries and excluding events outside the window or without an acquired wait.
- [ ] Unavailable history is visible, no rows or config bytes change, and cancellation or an unreadable store does not become fabricated zero waits.
- [ ] Doctor distinguishes computed, small explicit with or without waits, high explicit with complete inputs, incomplete inputs, and off, with existing holder/waiter reporting.
- [ ] The two declared transcripts pass through the CLI entry and the existing capacity status coverage remains green.

## Context

- instruction: `internal/daemon/task_engine.go`
- instruction: `internal/store/journal.go`
- interface: `internal/cli/machine_verification_status.go`
- interface: `internal/cli/machine_verification_status_test.go`
- interface: `internal/cli/doctor_test.go`
- interface: `docs/user-guide/commands/doctor.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`
- creates: `internal/store/machine_verification_waits.go`
- creates: `internal/store/machine_verification_waits_test.go`

## Consumers

- Doctor verification-capacity line and existing Doctor help/status conventions — consumers: `./internal/cli`
- Retained Run Event payload read contract — consumers: `./internal/store`
- Public Doctor guide fingerprint — consumers: `./internal/docscontract`

## Verification

- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./internal/store -run '^(TestMachineVerificationWaitStatsUsesRetainedAcquisitions)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestMachineVerificationWaitStatsUsesRetainedAcquisitions; do grep -q -- "--- PASS: $t " "$f" || { cat "$f"; printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0 and a PASS line for every selected test.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v ./internal/cli -run '^(TestDoctorMachineVerificationCapacityTranscripts|TestDoctorReportsTheMachineVerificationCapacity|TestMachineCapacityStatusReadFailuresAndOff)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestDoctorMachineVerificationCapacityTranscripts TestDoctorReportsTheMachineVerificationCapacity TestMachineCapacityStatusReadFailuresAndOff; do grep -q -- "--- PASS: $t " "$f" || { cat "$f"; printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0 and a PASS line for every selected test.
- `f="$(mktemp)" || exit 1; trap 'rm -f "$f"' EXIT; go test -count=1 -v -tags docscontract ./internal/docscontract -run '^(TestTheSkillCoverageMapIsCurrent)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestTheSkillCoverageMapIsCurrent; do grep -q -- "--- PASS: $t " "$f" || { cat "$f"; printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0 and a PASS line for every selected test.

## References

- [_prd.md](./_prd.md) → Goal 3, Story 3, Core Feature 4, Success Metrics 1–3.
- [_techspec.md](./_techspec.md) → API Contract 3, Surface Transcript 1, Surface Transcript 2, Data Model 4, Build Order 2.
- ADR-0384, ADR-0385.
