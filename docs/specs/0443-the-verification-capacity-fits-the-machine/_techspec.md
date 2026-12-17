---
spec: 0443-the-verification-capacity-fits-the-machine
prd: _prd.md
created: 2026-12-15
---

# The Machine Verification Capacity fits the machine — Technical Spec

> Planning draft. The Praetor closes the plan and gives the start notice for the serial MacBook Run after Legacy 0166 reaches production.

## Executive Summary

Use one machine resource snapshot to resolve the existing User Config default. The estimate is deterministic across loads, with explicit operator values taking precedence. The diagnostic measures recorded waits separately from the sizing estimate because an observed wait and host headroom answer different questions. Existing ticket order, reclaim rules, and budget arithmetic stay the same.

## Project Constraints

- Identifier strategy: not applicable — the change adds no identifier or persistence identity. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — this is local configuration and a read-only CLI diagnostic. No endpoint, credential or authentication behavior changes. Source: `docs/agents/cli.md`.
- Active ADR obligations: applicable — ADR-0384 defines User Config authority, the machine-wide queue and reclaim rules. Its default changes. ADR-0385 defines the existing core budget and operator override. Related execution constraints: ADR-0056 and ADR-0452. Related decisions outside the scope of change: ADR-0252, ADR-0285, ADR-0295, ADR-0395, ADR-0406, ADR-0423, ADR-0453, ADR-0474 and ADR-0492. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — Marcio approved the bounded owned skill refresh for the serial MacBook Run in decision 302, relayed in ai-memory `01a28544-81af-77e2-9b97-159762414870`. Source: `docs/agents/agent-instructions.md`. Spec-contained authorization record: `docs/specs/0443-the-verification-capacity-fits-the-machine/_authorization.md`. Bounded files: `.agents/skills/roundfix/references/implement.md`, `.agents/skills/roundfix/references/setup.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`.

## System Architecture

Config owns the sizing calculation and effective capacity. Its read and proposal paths share the same resolution rules as the init and setup writers. The Daemon and Delivery Queue continue to use the resolved integer through existing entry points. The read-only store owns the measurement of recent acquired waits. The existing Doctor check combines the configuration result, active holders, waiters, and history.

## Implementation Design

### Interfaces

Extend existing producers and consumers. Function names below are proposed package-local signatures or narrow typed store contracts. Keep the public Go surface small.

```go
type verificationResources struct {
	logicalCPUs int
	memoryBytes uint64
}

func computedVerificationCapacity(resources verificationResources) int
func readVerificationResources() verificationResources
```

```go
type MachineVerificationWaitStats struct {
	Count   int
	Total   time.Duration
	Longest time.Duration
}

func (store *Store) MachineVerificationWaitStats(ctx context.Context, since, through time.Time) (MachineVerificationWaitStats, error)
```

### Data Models

1. The computed value is `max(1, min(logicalCPUs/4, memoryBytes/(6*1024^3)))` using safe integer division. Unavailable memory or CPU inputs select one. A synthetic 10-CPU, 16-GiB host selects two slots with the current core budget of two per Verification. Hosts below four CPUs still have capacity one.
2. Keep the effective integer available at the existing Runs configuration field. Retain origin, the computed value, and whether its inputs were available in the configuration result used by Doctor. Use the presence of a successfully parsed User Config field to select an explicit value. Reject negative or nonnumeric values as before. The ignored Project Config field cannot change origin or the effective value.
3. Read logical CPUs through the existing Go runtime source. Use existing Go OS bindings for Darwin host memory and Linux kernel memory information, with a conservative fallback for an unsupported or failing probe. Use deterministic fixtures on the MacBook to exercise both OS inputs, including error and zero. Keep cross-build compatibility for the shipped targets, without adding a module dependency.
4. Read only persisted Daemon Run Events with a typed payload containing `machine_verification: acquired` and a finite nonnegative `waited_seconds`. The window is inclusive from `clock.Now().UTC().Add(-7*24*time.Hour)` through the same captured time. Use a bounded date predicate and exact parsed timestamps so fractional seconds at the edges remain correct. Count each persisted acquisition once by its existing Run ID and cursor. Existing tables, indexes, writer, and event schemas are sufficient. Distinguish no database or unreadable history from a readable history with no matching acquisitions. Do not infer unavailable waits from the live holders, cancellation events, or unrecorded Delivery Queue waits. Bound the read by a context deadline and avoid loading unrelated payloads.
5. Preserve the existing explicit positive `GOMAXPROCS` override, the half-CPU formula, and the `runs.max_active` fallback when capacity is off. The capacity-one example in the original core-budget decision describes its earlier rollout. The default amendment and updated guide present that arithmetic as an example with effective capacity one. ADR-0385: "An explicit `GOMAXPROCS` wins." The proposed core floor is a property of the calculated capacity on adequately sized hosts. It does not override a deliberate operator value. Admission retains the existing files, FIFO tickets, and PID identity proof. ADR-0384: "A holder that dies is reclaimed by proof, never by elapsed time."

### API Contracts

1. API Contract: User Config resolution and generated template. On a fresh file, put the host recommendation on a commented `max_verifying` line. An older parser sees an absent key. An existing explicit value, including zero, is authoritative. Preserve legacy files on normal setup and existing overwrite semantics of init on explicit force.
2. API Contract: Run and queue consumers. On the same host and config, the Daemon, Delivery Queue repository gate, and budget inputs see the same effective capacity. Existing processes keep the config snapshot they started with. Positive `GOMAXPROCS` keeps its existing precedence.
3. API Contract: Doctor verification-capacity check. Keep the check name, output order, read-only behavior and status protocol. Report current hold/wait counts and details, effective value, source (`computed` or `User Config`), computed value and available wait statistics. Display explicit zero as off. Warn and suggest an edit for a smaller positive explicit value if recorded waits exist, or for an explicit value above the estimate when the estimate has complete host inputs. Continue the current independent core-overcommit check and existing unreadable holder/waiter warning. For unavailable history, say so. Doctor's CLI accepts no JSON or format flag, so the plan uses the existing text surface and a typed diagnostic test without adding a flag.

### Surface Transcripts

These draft output contracts are for isolation fixtures. Capture the built candidate's complete streams in the implementing Task and preserve the stable diagnostic line described here. For init and setup, check the generated config bytes through their user entry points. Their success text and flags stay the same.

1. Surface Transcript: Doctor reports a lower explicit value when a retained acquisition waited. Fixture: ten logical CPUs, sixteen GiB, explicit one, empty live counters, two acquired waits of sixty and 120 seconds. All unrelated Doctor checks use the healthy offline fixture.

   ```transcript
   $ roundfix doctor
   stdout:
   ...
   verification-capacity: warn (runs.max_verifying 1 from User Config; computed 2; 0 held, 0 waiting; acquired waits in 7 days: 2, total 3m0s, longest 2m0s; next: review runs.max_verifying in User Config)
   ...
   stderr:
   exit: 0
   ```

2. Surface Transcript: Doctor reports explicit off even when a prior wait exists. Fixture: the same host and event history, explicit zero, empty live counters.

   ```transcript
   $ roundfix doctor
   stdout:
   ...
   verification-capacity: ok (off from User Config; computed 2; 0 held, 0 waiting; acquired waits in 7 days: 2, total 3m0s, longest 2m0s)
   ...
   stderr:
   exit: 0
   ```

## Coverage Map

- Goal 1 → config resolver, machine resource snapshot, existing Run and queue consumers.
- Goal 2 → User Config overlay, init and setup renderers, previous-binary reader.
- Goal 3 → Doctor verification-capacity check and read-only wait summary.
- Story 1 → config resolver and existing machine-capacity admission gate.
- Story 2 → User Config overlay and existing budget calculation.
- Story 3 → Doctor verification-capacity check, store measurement, and command guide.
- Core Feature 1 → configuration resolver and platform resource readers.
- Core Feature 2 → overlay presence and preserved Verification Core Budget.
- Core Feature 3 → generated config and compatibility fixture through init and setup.
- Core Feature 4 → Doctor check and Run Event history reader.
- Core Feature 5 → configuration and command guides plus Roundfix setup and implementation references.
- Success Metric 1 → Run Event aggregate and comparable post-release operations report.
- Success Metric 2 → operations report with host metrics, overlapping Verification intervals and failure classification.
- Success Metric 3 → Doctor states and operator rollout record.

Deviations from the PRD: None.

## Absence Evidence

1. Host-sized config default — command: `rg -n 'defaultRunsMaxVerifying|MaxVerifying|memsize|Sysinfo' internal/config internal/corebudget`; result: the config uses a constant default and existing code has no RAM input to this calculation.
2. Doctor wait summary — command: `rg -n 'waited_seconds|machine_verification|MachineVerificationWaitStats' internal/daemon/task_engine.go internal/cli/machine_verification_status.go internal/store`; result: the Daemon already emits typed wait acquisitions and Doctor currently reads only live entry counters. There is no current aggregate for this diagnostic.

## ADR Alternatives

- ADR-0384: keep machine-wide admission and ticket files with PID proof. Amend the configured default only. Changing the Run Database schema, relying on lease expiry, and limiting whole Runs remain rejected.
- ADR-0385: keep the budget formula and explicit environment override. Live division by holder count and broader effect on review work remain rejected.
- ADR-0056: retain the separate Run-level Verification Capacity and machine-wide admission limit.
- ADR-0395: not applicable to the default or Doctor reporting. Queue stopping and recovery retain their current scope.
- ADR-0406: not applicable to the implementation. The current Verification probe continues to model the Task worktree.
- ADR-0452: keep native macOS Verification and the existing gate. Linux input cases are synthetic.
- ADR-0252: not applicable to selecting contract suites. This Spec keeps the existing gates.
- ADR-0285: not applicable to changing the Windows compile policy. Shipped targets keep the existing compile requirements.
- ADR-0295: not applicable to remote reachability or default-branch lookup.
- ADR-0423: not applicable to Correction Sign recognition or queue parking.
- ADR-0453: not applicable to gate scheduling or the retirement of time limits.
- ADR-0474: not applicable to hosted runner selection. Use the current repository checks.
- ADR-0492: not applicable to environmental retry and handed-back work.

## Integration Points

- Config load and proposal resolution share the sizing function. Init and setup render the same default explanation.
- The Daemon's typed `daemon-status` events are the measurement source. Doctor reads a typed summary with the existing read-only store opening path.
- Existing capacity and budget consumer suites cover the cross-repository contract. The guides and the owned skill setup and implementation references use the same capacity and configuration semantics. Both references have byte-identical generated mirrors. The guide fingerprints follow the sanctioned generators after tooling approval.

## Testing Approach

Use deterministic injected machine resources, a fixed clock, an isolated Roundfix Home, and temporary repositories. Test CPU-bound, RAM-bound and degraded inputs, tiny and odd-CPU hosts, explicit lower and higher overrides, zero and invalid values, Project Config exclusion, and unchanged project output. Assert newly generated User Config bytes from both entry points and decode them with the prior reader in an isolated fixture. Test mixed old/new admission without real CPU load, plus FIFO and proof-based reclamation using existing small fixture commands. Doctor uses retained typed acquisition payloads, including boundary timestamps, duplicate-looking distinct arrivals, malformed input, missing history, and pressure with and without waits. Both transcript streams and exit status are covered by the changed Doctor suite. Where full native QA needs the prior installed binary, capture and identify its published digest before rollout and use it from a temporary path. The production Mini's config is outside the fixture.

Planning uses static checks. Decision 285 places the supervised Roundfix Run on the MacBook, after Legacy 0166 is in production. Wait for the Praetor to close the plan and confirm the Legacy milestone, queue coordination and Run authorization. Pre-work, settlement, final QA and normal hosted Verification remain required. Do not add a manual verification process beside the Daemon or another project. Synthetic Linux inputs and archived measurements require no droplet or paid runner.

## Build Order

1. Resolve machine resources and capacity through configuration, init and setup. Prove compatibility and propagate to the existing Run and queue budget entry points.
2. Expose the read-only wait aggregate and Doctor diagnostic (depends on: 1).
3. Synchronize the init, setup and configuration guides, amend ADR-0384, and update the glossary and owned skill after the bounded grant (depends on: 2).
4. Run terminal QA through the authored gate in the approved MacBook Run window (depends on: 3).

## Risks & Considerations

The six-GiB threshold is a project estimate. After release, compare seven-day wait windows at comparable Run counts and record host RAM headroom, swap or pressure, load and any timeouts with observed overlap over fourteen days. Record the actual host inputs and the capacity source for each observation. The Mini keeps its explicit two, so the change cannot claim a before/after production gain from that setting alone. A separate approved comparison or natural adoption by an unpinned machine can provide stronger attribution. Use historical host telemetry and ordinary Runs without a load-spiking experiment. The retained seven-day window estimates recorded acquisitions only, so missing history must stay visible. The Roundfix Supervisor session reads and reports the first and second seven-day windows to the Praetor on days 7 and 14 after Mini installation. The measurements use retained events and host telemetry in read-only mode, without changing the Mini configuration or starting additional Verifications.

## Glossary

- changes: **Machine Verification Capacity** — tie the existing definition to the host-derived default and explain explicit operator precedence.

## Decisions

- The Praetor confirmed the sizing rule, Doctor warning policy, Mini config preservation and retired droplet boundary in `01a27c6b-bd92-78c2-9bce-b9cde75c7633`.
- ADR-0384 changes only at its default and setup description. ADR-0385 retains its rule. Decision 285 (ai-memory `01a283c9-1a09-7911-ab83-ebbc9c909aeb`) moves the Run and native Verification to the MacBook after Legacy 0166 is in production. The protected skill grant, minor release ceiling, and Run authorization remain open. The Mini remains the site of the read-only post-installation observations.
