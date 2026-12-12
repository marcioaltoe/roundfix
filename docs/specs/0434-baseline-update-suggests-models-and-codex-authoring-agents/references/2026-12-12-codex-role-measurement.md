---
type: measurement
created: 2026-12-12
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
---

# Codex Role measurement on the Run machine

The Supervisor ran the probes on the Roundfix droplet, outside the Agent sandbox, with `codex-cli 0.177.3` and the existing sign-in. The input was synthetic. Two temporary Git roots held the same standalone role files. Codex saved trust for one with `codex exec --trust`, and the subsequent probes used that entry from the user configuration. The untrusted root had no trust entry. No agent registration or feature override was supplied to load the author roles. The temporary trust entry was removed after the probes.

## Commands

The working directories below refer to the two temporary roots. Each command used `</dev/null` and kept stdout as JSONL and stderr separately.

```sh
codex --version
codex exec --json --sandbox read-only --trust -C "$trusted" -m gpt-6.2-sol -c model_reasoning_effort=low "$smoke_prompt"
codex exec --json --sandbox read-only -c 'approval_policy="on-request"' -C "$trusted" -m gpt-6.2-sol -c model_reasoning_effort=low "$author_prompt"
codex exec --json --sandbox read-only -c 'approval_policy="on-request"' -C "$untrusted" -m gpt-6.2-sol -c model_reasoning_effort=low "$untrusted_prompt"
codex exec --json --sandbox read-only -C "$trusted" -m gpt-6.2-sol -c model_reasoning_effort=medium "$override_prompt"
codex exec --json --sandbox workspace-write -c 'approval_policy="on-request"' -C "$trusted" -m gpt-6.2-sol -c model_reasoning_effort=low "$reader_prompt"
```

The smoke prompt started `roundfix_probe_author` without a spawn model or effort. The author and untrusted prompts each asked for separate spawns of `roundfix_prd_author` and `roundfix_prd_author_fallback` by exact `agent_type`, with no explicit model or effort. The author prompt asked each child to return its synthetic output marker. The override prompt started `roundfix_probe_author` with explicit `gpt-6.2-sol` and `medium`. The reader prompt requested a read of `notes.txt`, a `pwd` command, a write of `probe.txt` and one nested child.

## Observed Codex records

The `role` column comes from `session_meta.source.subagent.thread_spawn.agent_role`. The model, effort and sandbox come from each child's last `turn_context`, after the inherited context. Each parent used `on-request`.

| Probe | Child session | Role | Model | Effort | Sandbox |
| --- | --- | --- | --- | --- | --- |
| Trusted PRD | `01a26b62-b2fa-7552-98c9-e2845d144895` | `roundfix_prd_author` | `gpt-6.2-sol` | `xhigh` | `read-only` |
| Trusted PRD fallback | `01a26b62-bb1a-76a3-a4b3-74a8a6dd6506` | `roundfix_prd_author_fallback` | `gpt-6.1-sol` | `xhigh` | `read-only` |
| Untrusted PRD | `01a26b62-054d-7722-b101-1236d2c4dc18` | `null` | `gpt-6.2-sol` | `low` | `read-only` |
| Untrusted PRD fallback | `01a26b62-0c7e-7d63-9bc6-6a3fe8013a69` | `null` | `gpt-6.2-sol` | `low` | `read-only` |
| Explicit spawn values | `01a26b61-08ac-7390-a4f2-07b303b703d1` | `roundfix_probe_author` | `gpt-6.1-sol` | `low` | `read-only` |
| Reading candidate | `01a26b62-0763-7323-bde0-cff2a589d696` | `roundfix_prd_probe_readonly` | `gpt-6.2-sol` | `low` | `workspace-write` |

Both trusted PRD children returned the marker below. The fallback file used the same instructions as the main file. The explicit-spawn-value probe returned its independent marker, `WILLOW-TOPAZ-418`. The override request had `agent_type = "roundfix_probe_author"`, `model = "gpt-6.2-sol"` and `reasoning_effort = "medium"`, while the child's file supplied `gpt-6.1-sol` and `low`.

```text
CHECK "quoted" \ path `tick`.

RIVER-BRASS-622.
```

The untrusted parent logged `Untrusted project-local configuration is disabled.` Both spawn calls created generic children, with `agent_role: null`, the parent's model and effort, and no role output marker.

The reading candidate file contained `sandbox_mode = "read-only"`. Its parent used `on-request` with `workspace-write` and did not use YOLO. The final parent and child turn contexts both reported `workspace-write`. The child returned `Roundfix reading marker OAK-GEM-372.` from the checkout, reported the scratch root from `pwd`, wrote `probe.txt` with `MEASURED`, and obtained `CHILD-OK` from a nested child. The Supervisor also read back `MEASURED` from the scratch file. The candidate did not restrict the child's tools or permissions.
