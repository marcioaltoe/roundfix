---
type: fix
status: open
created: 2026-12-03
spec: null
reason: null
---

# A continued reviewer session resumes on the Codex default model

## Symptom

On 2026-12-03 at 04:16 BRT, round 2 of the pre-PR review of Spec 0424 parked the item as `review-blocked: unclassifiable agent output: no-findings verdict does not account for other content`. The reviewer's answer was:

```text
Warning: This session was recorded with model `gpt-6-luna` but is resuming with `gpt-6.1-sol`. Consider switching back to `gpt-6-luna` as it may affect Codex performance.

No findings.
```

The review profile had not changed. Its preferred selection is codex `gpt-6-luna`/max, and the Pre-PR Review Record shows round 1 and round 2 on selection 0 with `lineage.model` `gpt-6-luna`, `continued: true`. So the rule of Spec 0419 (ADR-0451) correctly continued the session. The round-1 session was `[closed]` in acpx's local records. The round-2 `sessions ensure` reopened it, and Codex resumed it on its own default model, `gpt-6.1-sol`, emitting the warning, although the prompt passes `--model gpt-6-luna`.

The Supervisor moved that session's acpx record (`~/.acpx/sessions/ec41c3c8-….json` and its `.stream.ndjson`) aside. The retry then created a fresh session under the same name, and round 2 reviewed cleanly.

## Expected

A continued reviewer session runs on the recorded model without the runtime's model-change warning reaching the classifier. For example, the ensure step passes the model when it reopens a closed session, or round 2 opens a new session when the recorded one is closed. The classifier's rule stays as it is.

## Source

Observed by the Supervisor of Spec 0424 on 2026-12-03, from the Pre-PR Review Record and the acpx session list, with acpx 0.23.0 and Codex CLI 0.172.0. Nature: measured.
