---
type: fix
status: open
created: 2026-12-10
spec: null
reason: null
---

# A Claude weekly limit at session/prompt fails the Task instead of falling back

## Symptom

On 2026-12-10 at 18:52 UTC (15:52 BRT), Run `run_20261210T184512Z_db47d9cab86c5d2e` of Spec 0438 on the droplet started task_02 on its backend Preferred Selection, `claude/opus/high`. Seven seconds later the Task settled `failed`:

```text
Agent failed: Agent Batch failed after acpx exited with code 1: agent/protocol error at session/prompt: Internal error: You've hit your weekly limit · resets Dec 14, 5pm (UTC) · out of usage credits (JSON-RPC -32603)
```

The profile declared `codex/gpt-6.1-sol/high` as its fallback, and no fallback session started: the events show `attempt 2 preferred closed` and then task_03 and task_04 skipped. The Delivery Queue parked the item as `run-unresolved`, a counted stop, for a cause that is the provider's usage limit.

## Cause, as read

The Agent Session owner recovers a Provider System Error (`internal/agent/provider_system_error.go`, a `systemError` thread status after a parsed prompt result) by moving to the next Fallback Selection. The Claude adapter reports the weekly limit as a JSON-RPC error `-32603` at `session/prompt`, before any prompt result, so the failure is read as a protocol failure of the Batch and not as a usage limit or a provider error.

## Expected

- A usage-limit answer of the adapter at `session/prompt`, such as the text `You've hit your weekly limit` or `out of usage credits`, moves the turn to the next Fallback Selection, like a Provider System Error, without spending the Task's retry.
- With no fallback left, the Task settles failed as runtime infrastructure, and the queue parks the item with an uncounted retry that names the reset time when the adapter gives one.

Source: the Praetor, 2026-12-10 15:58 BRT, after the 0438 stop.
