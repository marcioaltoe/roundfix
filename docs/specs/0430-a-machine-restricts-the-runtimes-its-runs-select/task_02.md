---
task: task_02
spec: 0430-a-machine-restricts-the-runtimes-its-runs-select
status: pending
type: qa
complexity: high
---

# Task 02: Run the final QA gate

## Overview

The terminal gate of this Spec. It executes `qa-gate` over every PRD Success Metric through the built product.

## Requirements

1. MUST confirm Success Metrics 1–3 by running the built `roundfix profiles validate` and `roundfix deliver start` under a fresh `HOME` that keeps `GOMODCACHE` and `GOCACHE`, over a temporary repository whose Project Config has a `codex` preferred with a `claude` fallback and a `claude`-only category, with and without `runs.allowed_runtimes: [codex]` in User Config and with the key in Project Config, using the fake ACP proof the CLI tests use when no real runtime is reachable.
2. MUST confirm Success Metric 4, the outside-evidence row resting on `references/sources.md` section 2: on the droplet `dev-runs-test`, `roundfix profiles validate` with the built binary and `runs.allowed_runtimes: [codex]` in a temporary User Config lists only Codex tuples.
3. MUST confirm that the guide documents the key, both messages and the User-Config-only rule.
4. MUST record in the report the runtime and model each Task's Run used.

## Subtasks

- [ ] Reproduce the restriction through the built product.
- [ ] Record the evidence and each Task's profile.

## Acceptance Criteria

- [ ] Every Success Metric of `_prd.md` has a passing row, Success Metric 4 resting on the droplet evidence.


## References

- `_prd.md` → Success Metrics 1–4; Acceptance evidence
- `_techspec.md` → API Contract 1; API Contract 2; Testing Approach
