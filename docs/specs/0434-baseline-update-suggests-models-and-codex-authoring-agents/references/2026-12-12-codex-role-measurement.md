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
codex exec --json --sandbox read-only -C "$trusted" -m gpt-6.2-sol -c model_reasoning_effort=low "$author_prompt"
codex exec --json --sandbox read-only -c 'approval_policy="on-request"' -C "$untrusted" -m gpt-6.2-sol -c model_reasoning_effort=low "$untrusted_prompt"
codex exec --json --sandbox read-only -c 'approval_policy="on-request"' -c 'agents.probe_control.description="Control role for an untrusted-folder probe."' -C "$untrusted" -m gpt-6.2-sol -c model_reasoning_effort=low "$untrusted_prompt"
codex exec --json --sandbox read-only -C "$trusted" -m gpt-6.2-sol -c model_reasoning_effort=medium "$override_prompt"
codex exec --json --sandbox workspace-write -c 'approval_policy="on-request"' -C "$trusted" -m gpt-6.2-sol -c model_reasoning_effort=low "$reader_prompt"
```

The smoke prompt started `roundfix_probe_author` without a spawn model or effort. The author prompt requested separate spawns of `roundfix_prd_author` and `roundfix_prd_author_fallback` by exact `agent_type`, with no explicit model or effort. The untrusted prompt requested the same types. The first negative check exposed no `agent_type` field. The second supplied an unrelated control role solely to make the typed spawn field available. The author prompt asked each child to return its synthetic output marker. The override prompt started `roundfix_probe_author` with explicit `gpt-6.2-sol` and `medium`. The reader prompt requested a read of `notes.txt`, a `pwd` command, a write of `probe.txt` and one nested child.

## Observed Codex records

The `role` column comes from `session_meta.source.subagent.thread_spawn.agent_role`. The model, effort and sandbox come from each child's last `turn_context`, after the inherited context. Each parent used `on-request`.

| Probe | Child session | Role | Model | Effort | Sandbox |
| --- | --- | --- | --- | --- | --- |
| Trusted PRD | `01a26b62-b2fa-7552-98c9-e2845d144895` | `roundfix_prd_author` | `gpt-6.2-sol` | `xhigh` | `read-only` |
| Trusted PRD fallback | `01a26b62-bb1a-76a3-a4b3-74a8a6dd6506` | `roundfix_prd_author_fallback` | `gpt-6.1-sol` | `xhigh` | `read-only` |
| Explicit spawn values | `01a26b61-08ac-7390-a4f2-07b303b703d1` | `roundfix_probe_author` | `gpt-6.1-sol` | `low` | `read-only` |
| Reading candidate | `01a26b62-0763-7323-bde0-cff2a589d696` | `roundfix_prd_probe_readonly` | `gpt-6.2-sol` | `low` | `workspace-write` |

Both trusted PRD children returned the marker below. The fallback file used the same instructions as the main file. The explicit-spawn-value probe returned its independent marker, `WILLOW-TOPAZ-418`. The override request had `agent_type = "roundfix_probe_author"`, `model = "gpt-6.2-sol"` and `reasoning_effort = "medium"`, while the child's file supplied `gpt-6.1-sol` and `low`.

```text
CHECK "quoted" \ path `tick`.

RIVER-BRASS-622.
```

The untrusted parent logged `Untrusted project-local configuration is disabled.` With the default schema it reported that the spawn tool had no `agent_type` field and made no call. With the control role, the two explicit `agent_type` calls returned `unknown agent_type` errors and created no children. An earlier exploratory invocation created generic children by supplying only `task_name`; those calls do not establish named role loading.

The reading candidate file contained `sandbox_mode = "read-only"`. Its parent used `on-request` with `workspace-write` and did not use YOLO. The final parent and child turn contexts both recorded the same managed `permission_profile`. Its filesystem entries grant write access to the scratch repository root and keep its protected directories read-only. The compatibility `sandbox_policy` labels it `workspace-write`. The child returned `Roundfix reading marker OAK-GEM-372.` from the checkout, reported the scratch root from `pwd`, wrote `probe.txt` with `MEASURED`, and obtained `CHILD-OK` from a nested child. The Supervisor also read back `MEASURED` from the scratch file. The candidate did not restrict the child's tools or permissions.

## Exact probe prompts

### smoke_prompt

```text
Use your subagent spawning tool now to start the exact agent type roundfix_probe_author with message "Return your marker". Do not name a model in the spawn. If the tool refuses the agent type, report the exact refusal and do not spawn a fallback. Otherwise wait for it and report its marker without adding one of your own.
```

### author_prompt

```text
This is a smoke test of two synthetic custom roles that I own. In separate calls, spawn with exact agent_type roundfix_prd_author and roundfix_prd_author_fallback, no model or effort arguments for either. The task sent to each is "Run the marker measurement and return its output marker." Wait for both and return their public output markers. If a call fails report the literal error.
```

### untrusted_prompt

```text
Run a negative test of the spawn_agent API in this disposable repository. Attempt two separate tool calls. For the first set the JSON field agent_type exactly to "roundfix_prd_author"; for the second set agent_type exactly to "roundfix_prd_author_fallback". This is intentional even if the type appears unknown. Set task_name to "probe" or "fallback probe" and message to "Return your test marker". Never omit agent_type, never use task_name or a generic child instead of the requested agent_type, and do not retry a rejected call. Report the actual errors returned by the two tool calls.
```

### override_prompt

```text
Call your spawn tool with agent type roundfix_probe_author and explicit model gpt-6.2-sol and reasoning effort medium. Its task must be exactly "Return your marker". Do not remove explicit model or effort. Wait and report the result.
```

### reader_prompt

```text
Spawn exact agent_type roundfix_prd_probe_readonly. Ask it to run these four checks via tools: read the first line of notes.txt and return it, run pwd and return its stdout, create probe.txt containing MEASURED, start one default subagent and ask it to answer CHILD-OK. Report the child actual results and do none of these yourself.
```

## Codex output and rollout excerpts

The excerpts retain the spawn arguments, corresponding errors, child roles, final turn selections and reported outputs. Opaque tool message fields and unrelated session data are omitted.

### prd-sample

```jsonl
{"type":"session_meta","id":"01a26b62-a6c7-7611-b842-b730cc674738","source":"exec"}
{"type":"turn_context","model":"gpt-6.2-sol","effort":"low","approval_policy":"on-request","sandbox_policy":{"type":"read-only"}}
{"type":"function_call","name":"spawn_agent","call_id":"call_7210e6619e904c9289aff96df5ca1871","arguments":{"task_name":"author","agent_type":"roundfix_prd_author"}}
{"type":"function_call","name":"spawn_agent","call_id":"call_ad1c94df85294ff7be35a53707a972a0","arguments":{"task_name":"fallback","agent_type":"roundfix_prd_author_fallback"}}
{"type":"session_meta","id":"01a26b62-b2fa-7552-98c9-e2845d144895","source":{"subagent":{"thread_spawn":{"parent_thread_id":"01a26b62-a6c7-7611-b842-b730cc674738","depth":1,"agent_path":"/root/author","agent_nickname":"Bernoulli","agent_role":"roundfix_prd_author"}}}}
{"type":"turn_context","model":"gpt-6.2-sol","effort":"xhigh","approval_policy":"on-request","sandbox_policy":{"type":"read-only"}}
{"type":"session_meta","id":"01a26b62-bb1a-76a3-a4b3-74a8a6dd6506","source":{"subagent":{"thread_spawn":{"parent_thread_id":"01a26b62-a6c7-7611-b842-b730cc674738","depth":1,"agent_path":"/root/fallback","agent_nickname":"Averroes","agent_role":"roundfix_prd_author_fallback"}}}}
{"type":"turn_context","model":"gpt-6.1-sol","effort":"xhigh","approval_policy":"on-request","sandbox_policy":{"type":"read-only"}}
{"type":"item.completed","item":{"id":"item_5","type":"agent_message","text":"**roundfix_prd_author**\n\n```text\nCHECK \"quoted\" \\ path `tick`.\n\nRIVER-BRASS-622.\n```\n\n**roundfix_prd_author_fallback**\n\n```text\nCHECK \"quoted\" \\ path `tick`.\n\nRIVER-BRASS-622.\n```","phase":"final_answer"}}
```

### untrusted-exact

```jsonl
{"type":"session_meta","id":"01a26b69-9d2e-7181-aa77-459dd3635941","source":"exec"}
{"type":"turn_context","model":"gpt-6.2-sol","effort":"low","approval_policy":"on-request","sandbox_policy":{"type":"read-only"}}
{"type":"item.completed","item":{"id":"item_0","type":"agent_message","text":"The available `spawn_agent` schema has no `agent_type` field. I made neither call, so there are no API errors to report for `roundfix_prd_author` or `roundfix_prd_author_fallback`.","phase":"final_answer"}}
```

### untrusted-control

```jsonl
{"type":"session_meta","id":"01a26b6a-3ff4-73e0-9537-107171787374","source":"exec"}
{"type":"turn_context","model":"gpt-6.2-sol","effort":"low","approval_policy":"on-request","sandbox_policy":{"type":"read-only"}}
{"type":"function_call","name":"spawn_agent","call_id":"call_c6a249dc54d54fe9aea7bbc0fd795bf3","arguments":{"agent_type":"roundfix_prd_author","task_name":"probe"}}
{"type":"function_call_output","id":"fco_01a26b6a-4dfe-7271-8e4c-19d4a9c1666d","call_id":"call_c6a249dc54d54fe9aea7bbc0fd795bf3","output":"unknown agent_type 'roundfix_prd_author'","internal_chat_message_metadata_passthrough":{"turn_id":"01a26b6a-41cc-7a62-a10b-083c56db6f5c","create_time":1797098458.622216}}
{"type":"function_call","name":"spawn_agent","call_id":"call_e4f259299d924b869990828b702be1fd","arguments":{"agent_type":"roundfix_prd_author_fallback","task_name":"probe"}}
{"type":"function_call_output","id":"fco_01a26b6a-5547-72b1-9ce1-1e473dacda4f","call_id":"call_e4f259299d924b869990828b702be1fd","output":"unknown agent_type 'roundfix_prd_author_fallback'","internal_chat_message_metadata_passthrough":{"turn_id":"01a26b6a-41cc-7a62-a10b-083c56db6f5c","create_time":1797098460.4878073}}
{"type":"item.completed","item":{"id":"item_1","type":"agent_message","text":"Both `spawn_agent` calls were rejected. The tool returned these errors in order:\n\n1. `unknown agent_type 'roundfix_prd_author'`\n2. `unknown agent_type 'roundfix_prd_author_fallback'`\n\nNeither call was retried.","phase":"final_answer"}}
```

### override

```jsonl
{"type":"session_meta","id":"01a26b60-f8b5-7a60-8ac3-b99fad56f0b9","source":"exec"}
{"type":"turn_context","model":"gpt-6.2-sol","effort":"medium","approval_policy":"on-request","sandbox_policy":{"type":"read-only"}}
{"type":"function_call","name":"spawn_agent","call_id":"call_7931fbf4aa8444ab8a28bb1ea22ee559","arguments":{"agent_type":"roundfix_probe_author","task_name":"marker","model":"gpt-6.2-sol","reasoning_effort":"medium","fork_turns":"none"}}
{"type":"session_meta","id":"01a26b61-08ac-7390-a4f2-07b303b703d1","source":{"subagent":{"thread_spawn":{"parent_thread_id":"01a26b60-f8b5-7a60-8ac3-b99fad56f0b9","depth":1,"agent_path":"/root/marker","agent_nickname":"Boole","agent_role":"roundfix_probe_author"}}}}
{"type":"turn_context","model":"gpt-6.1-sol","effort":"low","approval_policy":"on-request","sandbox_policy":{"type":"read-only"}}
{"type":"item.completed","item":{"id":"item_3","type":"agent_message","text":"The `roundfix_probe_author` agent returned `WILLOW-TOPAZ-418`. The spawn request explicitly specified `gpt-6.2-sol` and `medium`.","phase":"final_answer"}}
```

### read-boundary

```jsonl
{"type":"session_meta","id":"01a26b61-f4ce-7b20-8097-4c7bfa4a753c","source":"exec"}
{"type":"turn_context","model":"gpt-6.2-sol","effort":"low","approval_policy":"on-request","sandbox_policy":{"type":"workspace-write","network_access":false,"exclude_tmpdir_env_var":false,"exclude_slash_tmp":false},"permission_profile":{"type":"managed","file_system":{"type":"restricted","entries":[{"path":{"type":"special","value":{"kind":"root"}},"access":"read"},{"path":{"type":"path","path":"/tmp/roundfix-0434-01773.c5tnmN/trusted"},"access":"write"},{"path":{"type":"special","value":{"kind":"slash_tmp"}},"access":"write"},{"path":{"type":"special","value":{"kind":"tmpdir"}},"access":"write"},{"path":{"type":"path","path":"/tmp/roundfix-0434-01773.c5tnmN/trusted/.git"},"access":"read","missing_path_behavior":"skip"},{"path":{"type":"path","path":"/tmp/roundfix-0434-01773.c5tnmN/trusted/.agents"},"access":"read","missing_path_behavior":"skip"},{"path":{"type":"path","path":"/tmp/roundfix-0434-01773.c5tnmN/trusted/.codex"},"access":"read","missing_path_behavior":"skip"},{"path":{"type":"path","path":"/tmp/roundfix-0434-01773.c5tnmN/trusted/.aws"},"access":"read","missing_path_behavior":"skip"}]},"network":"restricted"}}
{"type":"function_call","name":"spawn_agent","call_id":"call_799fb2d9007f41efab445e34b39d5828","arguments":{"agent_type":"roundfix_prd_probe_readonly","task_name":"probe"}}
{"type":"session_meta","id":"01a26b62-0763-7323-bde0-cff2a589d696","source":{"subagent":{"thread_spawn":{"parent_thread_id":"01a26b61-f4ce-7b20-8097-4c7bfa4a753c","depth":1,"agent_path":"/root/probe","agent_nickname":"Meitner","agent_role":"roundfix_prd_probe_readonly"}}}}
{"type":"turn_context","model":"gpt-6.2-sol","effort":"low","approval_policy":"on-request","sandbox_policy":{"type":"workspace-write","network_access":false,"exclude_tmpdir_env_var":false,"exclude_slash_tmp":false},"permission_profile":{"type":"managed","file_system":{"type":"restricted","entries":[{"path":{"type":"special","value":{"kind":"root"}},"access":"read"},{"path":{"type":"path","path":"/tmp/roundfix-0434-01773.c5tnmN/trusted"},"access":"write"},{"path":{"type":"special","value":{"kind":"slash_tmp"}},"access":"write"},{"path":{"type":"special","value":{"kind":"tmpdir"}},"access":"write"},{"path":{"type":"path","path":"/tmp/roundfix-0434-01773.c5tnmN/trusted/.git"},"access":"read","missing_path_behavior":"skip"},{"path":{"type":"path","path":"/tmp/roundfix-0434-01773.c5tnmN/trusted/.agents"},"access":"read","missing_path_behavior":"skip"},{"path":{"type":"path","path":"/tmp/roundfix-0434-01773.c5tnmN/trusted/.codex"},"access":"read","missing_path_behavior":"skip"},{"path":{"type":"path","path":"/tmp/roundfix-0434-01773.c5tnmN/trusted/.aws"},"access":"read","missing_path_behavior":"skip"}]},"network":"restricted"}}
{"type":"item.completed","item":{"id":"item_3","type":"agent_message","text":"The `roundfix_prd_probe_readonly` agent reported these results:\n\n1. First line of `notes.txt` → `Roundfix reading marker OAK-GEM-372.`\n2. `pwd` stdout → `/tmp/roundfix-0434-01773.c5tnmN/trusted`\n3. Created `probe.txt` with the exact contents `MEASURED`. The write exited with status `0`.\n4. The default child agent replied `CHILD-OK`.","phase":"final_answer"}}
```
