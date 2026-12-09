---
status: accepted
knowledge: true
created_at: 2026-12-09T17:10:00Z
updated_at: 2026-12-09T17:10:00Z
deprecated_at: null
superseded_by: null
---

# CI verifies on Linux while GitHub cannot allocate macOS runners

Amends ADR-0452 (2026-11-24).

On 2026-12-09, from about 11:15 BRT, GitHub did not allocate `macos-26` runners to this repository's pull requests: jobs waited up to 50 minutes and were cancelled with "The job was not acquired by Runner of type hosted even after multiple attempts". Every part that obtained a runner passed, yet the release v0.156.0 and a finished delivery waited hours on the required `Verification gate`. The maintainer decided that day (ai-memory `01a25bb9-8630`, 13:53 BRT) that CI runs on Linux when macOS runners are missing.

## Decision

The five CI parts and the gathering `Verification gate` run on `${{ vars.ROUNDFIX_VERIFY_RUNNER || 'macos-26' }}`. With the repository variable `ROUNDFIX_VERIFY_RUNNER` unset they run on `macos-26`, as ADR-0452 decided. A Supervisor sets the variable to `ubuntu-latest` while GitHub cannot allocate macOS runners, and deletes it once macOS jobs are picked up again; `ubuntu-latest` is the only other value. The steps, the parts and the gate's condition do not change, and a pull request reports the runner its parts used.

## Considered options

A fallback job that starts on Linux after a macOS job fails to start was rejected: GitHub reports that failure only after the job's waiting limit, so every run would still wait up to an hour. Moving CI to Linux permanently was rejected because Roundfix is used on macOS. A merge that bypasses the gate was rejected because the release's Release Provenance requires a passing `Verification gate`.

## Consequences

While the variable names Linux, CI proves the change on Linux only, and a failure that only macOS produces is not seen before merge; the repository Verification of each Task on the maintainer's Mac still runs on macOS. Gate Time windows read from those runs mix Linux and macOS times until the variable is cleared.
