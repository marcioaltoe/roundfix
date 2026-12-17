---
spec: 0443-the-verification-capacity-fits-the-machine
status: active
created: 2026-12-15
surfaces: [backend, cli, docs]
type: feat
---

# The Machine Verification Capacity fits the machine

> Planning draft. The Praetor closes the plan and gives the start notice for the serial MacBook Run after Legacy 0166 reaches production.

Operators who share a machine across repositories can wait for Verifications even when the host has room. New installations and machines with no explicit Machine Verification Capacity should have a predictable, host-sized default. Existing operators keep control of the effective setting and can see what the machine would choose and what the queue has measured.

## Project Constraints

- Identifier strategy: not applicable — the change adds no identifier or persistence identity. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — this is local configuration and a read-only CLI diagnostic. No endpoint, credential or authentication behavior changes. Source: `docs/agents/cli.md`.
- Active ADR obligations: applicable — ADR-0384 defines User Config authority, the machine-wide queue and reclaim rules. Its default changes. ADR-0385 defines the existing core budget and operator override. Related execution constraints: ADR-0056 and ADR-0452. Related decisions outside the scope of change: ADR-0252, ADR-0285, ADR-0295, ADR-0395, ADR-0406, ADR-0423, ADR-0453, ADR-0474 and ADR-0492. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — Marcio approved the bounded owned skill refresh for the serial MacBook Run in decision 302, relayed in ai-memory `01a28544-81af-77e2-9b97-159762414870`. Source: `docs/agents/agent-instructions.md`. Spec-contained authorization record: `docs/specs/0443-the-verification-capacity-fits-the-machine/_authorization.md`. Bounded files: `.agents/skills/roundfix/references/implement.md`, `.agents/skills/roundfix/references/setup.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`.

## Goals

1. Choose a safe, repeatable Machine Verification Capacity when the operator has supplied no value.
2. Keep existing explicit settings effective and new config templates compatible with the previous binary.
3. Give operators enough evidence to decide whether to keep or change an explicit setting.

## User Stories

1. As an operator of a shared host, I want a capacity sized from the machine so eligible Verifications spend less time waiting for an unnecessary single slot.
2. As an operator who chose a value, I want my User Config to keep precedence, including the option to disable the admission bound.
3. As an operator diagnosing contention, I want Doctor to explain the effective value, calculated value, source, and recent waits so I can decide whether a change is warranted.

## Core Features

1. Compute the default from logical CPUs and total memory when the User Config omits `runs.max_verifying`. The default is at least one. Leave the operator-only setting and Project Config warning in place.
2. Preserve any valid explicit integer and report explicit zero as off. Keep the existing Verification Core Budget and the precedence of a positive `GOMAXPROCS`.
3. Generate a comment showing the computed value when init or setup creates a User Config. An older Roundfix reader treats the commented key as absent. Existing files keep their contents unless the operator invokes an existing overwrite action.
4. Doctor shows the effective capacity and its source, the calculated capacity, the current holders and waiters, and the count, total and longest acquired waits over seven days. Warn on a smaller positive explicit value when waits are observed, and on an explicit value above the calculated resource estimate. Explain an unavailable history separately from a measured zero. Keep the existing core-budget warning and never edit User Config during diagnosis.
5. Publish revised configuration and Doctor examples, and align the Roundfix setup and implementation references with the host-derived default. Explain explicit values, degraded resource inputs, and the limits of wait measurements.

## User Experience

A newly initialized file shows the host recommendation in a comment the operator can activate. An operator carrying a previous explicit pin sees its source and the calculated alternative in Doctor. The report gives a suggested edit when a warning applies. A consistent host and config produce a consistent recommendation even as live load changes.

## Non-Goals / Out of Scope

- Live-load admission, priority between waiters (0442), lossless pause (0441), and changing test runners in adopter projects.
- New configuration keys, changes to the existing Mini configuration, or production load tests during planning.
- Restoring the retired droplet, adding a host, incurring test costs, or grouping another Spec into this release.

## Success Metrics

1. Success Metric: over a seven-day window at comparable Run volume, reduce the measured total acquired wait on the Mini from the Idea's 11.3 hours to under four hours and its longest acquisition wait from 23 minutes to under ten minutes.
2. Success Metric: during fourteen post-release days, observe zero contention-related timeouts in unaffected repository tests during simultaneous Verification, and a one-minute host load below eight on the ten-CPU Mini when two Verifications coexist.
3. Success Metric: on sampled machines using the old explicit setting, the operator can identify the setting and any relevant waits through Doctor. Confirm each decision to keep or change it.

## Unreachable Acceptance

- criterion: Success Metric 1
  criterion: Success Metric 2
  criterion: Success Metric 3 (post-release operator disposition)
  reason: Terminal QA cannot represent a comparable production observation period or operator decision while the Mini keeps its explicit value.
  satisfied-by: The Roundfix Supervisor session takes read-only measurements 7 and 14 days after installation on the Mini and sends both reports to the Praetor. Each report records Run volume and comparability, configuration sources, timestamps, wait and load readings, capacity overlap, and attribution limits. The explicit Mini setting provides an observational baseline.

## Idea-stage judgment

- item: the request in the session
- judged-by: judge (typesafe/jev-1.13-20260917)
- shape_open: yes (0.90)
- unverified_assumption: no (0.17)
- market_question: no (0.08)
- verdict: indicated
- stage: ran
- shape: changed — a fixed host-derived default and preserved operator precedence replaced an open choice between computing and measuring the capacity. Setup and Doctor carry the change to operators.

## Rule challenges

None. The maintainer already authorized changing the fixed default. The adopted architecture respects the remaining capacity and core-budget obligations.

## Glossary

- changes: **Machine Verification Capacity** — record how the default is selected and that an explicit value retains precedence.

## Decisions

- 2026-12-15: May the Spec be planned before implementation? — Marcio authorized planning, with Run execution dependent on Praetor closure and confirmation that Legacy 0166 is in production. Source ai-memory `01a27c3f-a952-7481-b4b2-913a2708eeb0`.
- 2026-12-15: Which capacity and core budget apply? — Praetor approved CPU and RAM bounds and retained the current core-budget formula and explicit override under decision 258, ai-memory `01a27c6b-bd92-78c2-9bce-b9cde75c7633`.
- 2026-12-15: When does Doctor warn? — Praetor approved warnings for observed waits or resource pressure, with zero displayed as off, in the same message.
- 2026-12-15: What ships and where? — Praetor confirmed an individual 0443 release with 0442 paused, the Mini's existing explicit 2, synthetic Linux cases, and a serial Mini window after Legacy 0166 is in production and the Legacy queue has drained. The minor ceiling remains with Marcio.
- 2026-12-17: Where does the Run execute? — Marcio chose the MacBook once Legacy 0166 is in production (decision 285, ai-memory `01a283c9-1a09-7911-ab83-ebbc9c909aeb`). The Praetor gives the explicit start notice.
- 2026-12-17: Which files and release are authorized? — Decision 302 approves the four bounded skill paths and the associated regeneration for the serial Run. Decision 304 approves an individual minor release after the required checks. The Praetor relayed both decisions in ai-memory `01a28544-81af-77e2-9b97-159762414870`.

## Open Questions

- The Praetor confirms the final plan, the Legacy 0166 production milestone and the MacBook Run window.

## Sources

- [Idea 0443](https://github.com/marcioaltoe/roundfix/pull/1040) supplies the motivating observations and alternatives.
- Secondbrain `wiki/entities/roundfix-historico.md` records the Vortex contention and the reasons for the current safeguards.
- [Bazel local resources](https://bazel.build/reference/command-line-reference#flag--local_resources) documents CPU and RAM admission inputs. The specific Roundfix threshold is a planning estimate.
