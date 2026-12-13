---
type: fix
status: open
created: 2026-12-11
spec: null
reason: null
---

# A Codex Run requests high reasoning effort and the prompted thread runs on low

## Symptom

On 2026-12-11 on the droplet, every one of the eight Codex session logs of the day (`~/.codex/sessions/2026/12/11/rollout-*.jsonl`) records `gpt-6.1-sol` with `"effort":"low"` in `turn_context`, while the usage events and selections of the Run (`run_20261211T133424Z_9ee99d01d313fcef`) record `reasoning_effort` `high`. Codex sessions of Roundfix worktrees sampled from 2026-12-07 to 2026-12-10 also show `low`. `~/.codex/config.toml` set no effort.

Task 03 of Spec 0448 ended both turns after reading only, writing no code, with about 65k of 475k context used. Task 02 passed on `low`, so the link between `low` and the early stop is likely and not proven.

## Cause, as read

The acpx session log of task_03 shows a failed resume (`no rollout found for thread id`), a replacement thread with `reasoning_effort` `low`, and only the model sent again before the prompt. The inference, not traced to one command, is that Roundfix sets and proves the effort on a first thread that is never prompted and is then discarded.

## Reproduction on 2026-12-12

The isolated Run `run_20261212T154946Z_65dfcf4c81a7a67f` used Roundfix
`a4d72da3`, codex-acp 2.13.0 and the adapter's Codex 0.172.0. The test
configuration had no `model_reasoning_effort`. Roundfix selected
`gpt-6.1-sol` at `high`. The ACP journal and Codex turn agree on the following
sequence.

1. `session/resume` failed for thread `01a26af2-46da` with
   `no rollout found for thread id`.
2. `session/new` created `01a26af2-53c2` with `reasoning_effort` set to `low`.
3. The only `session/set_config_option` before `session/prompt` selected the
   model. The response still reported `low`. The prompted thread's
   `turn_context` recorded `low` and the Run reached Clean.

The reverse mismatch occurred in the review of Spec 0448 at `e0ad67a5`.
The review profile selects `gpt-6.2-sol` at `low`. After a failed resume,
the replacement thread `01a26a39-fafd` started at the configured default
`high` and received the prompt at that effort. A default can therefore mask
a lost selection or change a different profile's effective effort.

The ACP selection and prompt code is unchanged from v0.157.0. The only
change in `internal/agent` through `a4d72da3` adds usage stage metadata.

## Expected

- The thread that receives the prompt has the requested reasoning effort, and a Run proves it from that thread before or after the prompt, failing or reporting when it differs.
- The Run records the effort that ran, not only the effort requested.
- Check whether Codex Runs on the mini also ran on `low`; not verified there.

## Temporary measure

`model_reasoning_effort = "high"` in `~/.codex/config.toml` of the droplet, since 2026-12-11 11:37 BRT. Remove it when the defect is fixed, and tell the Praetor.

Source: the Praetor, 2026-12-11 11:35 BRT (ai-memory message `01a26587-75c9-73d1-a823-7ba32ef00a4a`), which approved a fix Spec after the plans of that day.
