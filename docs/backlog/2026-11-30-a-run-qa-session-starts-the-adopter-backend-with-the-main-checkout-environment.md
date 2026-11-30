---
type: fix
status: open
created: 2026-11-30
spec: null
reason: null
---

# A Run QA session starts the adopter backend with the main checkout's environment

## Symptom

In the QA Task (`qa-gate`) of a Vortex Run, the QA session starts the Vortex backend, which refuses to start with `RawPayloadDirectoryNotWritableError` (EPERM) on `/Users/marcio/dev/vortex/packages/backend/.storage/visio/raw-payloads`, a path in the main checkout and outside the Run sandbox. Every real-flow row of the QA matrix is then `blocked (environment)` and the item parks at `qa-environment-partial`.

The Run worktree's `packages/backend/.env` set `VISIO_RAW_PAYLOAD_DIRECTORY=/tmp/vortex-run-raw-payloads`, and the QA session still started the backend with the main checkout's path. The variable reaches the QA session from another source: the inherited process environment, a `.env` read from the main checkout, or a start command run outside the Run worktree.

Occurrences: Vortex Spec 0181 (2026-11-11) and Spec 0223 (2026-11-30, `run_20261130T133911Z_5f2b994ce2373464` and `run_20261130T135541Z_24f8dd1718beb5cf`, 12 blocked rows each, zero findings). Spec 0223 was QA'd by hand and archived with `--qa-override` on the operator's decision.

## Expected

The Run's QA session starts an adopter's services only with the Run worktree's environment, or Roundfix exports a writable directory inside the sandbox for them. When a path outside the sandbox is refused, the QA report names where the offending variable came from.

## Source

Vortex, cross-project message `01a22cd1-0af0` of 2026-11-30, opened on the Praetor's request after the operator's decision `01a22cd0` (11:15 BRT). Nature: reported.
