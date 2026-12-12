# Replacement after failed resume

The incident source is the open Backlog Entry `2026-12-11-a-codex-run-requests-high-reasoning-effort-and-the-prompted-thread-runs-on-low.md`, reported by the Praetor in `01a26587-75c9-73d1-a823-7ba32ef00a4a`. The following independent observation predates this plan.

The Supervisor ran `probe.sh` with acpx 0.23.0 and codex-acp 2.13.0 under isolated homes. Each fresh named session received `set model gpt-6.1-sol`, then `set reasoning_effort high`. Both records held that current model and that desired effort. Neither thread had received a prompt. Each resume failed with “no rollout found for thread id”. Both replacement threads began at low.

| Prompt option | Saved controls applied to replacement | Effective model and effort at prompt | Codex turn_context |
| --- | --- | --- | --- |
| --model gpt-6.1-sol | model | gpt-6.1-sol / low | gpt-6.1-sol / low |
| absent | model then reasoning_effort | gpt-6.1-sol / high | gpt-6.1-sol / high |

In the successful branch the new, model and effort commands all returned record `943706fb-44c0-4095-b062-f51da9fc2d2f`. Their session IDs ended in `a85b384d6ffb`, `37a1ed6d2493` and `c4094107a29f` respectively. Only the last set response supplied the full effective pair. In strict JSON stdout the replacement session/new result and the two option results precede session/prompt. The final response to the effort assignment contains both gpt-6.1-sol and high. This stream provides runtime evidence. The separate rollout was an independent check of that evidence.

Selected events from the Supervisor's two summaries follow in that order. Each final row comes from the Codex rollout selected by the ID on the preceding prompt.

```text
["session/resume",null,null,"01a26b19-b0c7-7881-a292-13dc8511e8d3"]
"no rollout found for thread id 01a26b19-b0c7-7881-a292-13dc8511e8d3"
[2,"01a26b19-e935-7b12-919b-9e6cf1f51b6e","low"]
["session/set_config_option","model","gpt-6.1-sol","01a26b19-e935-7b12-919b-9e6cf1f51b6e"]
[3,null,"low"]
["session/prompt",null,null,"01a26b19-e935-7b12-919b-9e6cf1f51b6e"]
["turn_context","gpt-6.1-sol","low"]
["session/resume",null,null,"01a26b1a-6ade-7682-bdc3-c4094107a29f"]
"no rollout found for thread id 01a26b1a-6ade-7682-bdc3-c4094107a29f"
[2,"01a26b1a-c345-7022-99b9-a41b0ee1d1c2","low"]
["session/set_config_option","model","gpt-6.1-sol","01a26b1a-c345-7022-99b9-a41b0ee1d1c2"]
[3,null,"low"]
["session/set_config_option","reasoning_effort","high","01a26b1a-c345-7022-99b9-a41b0ee1d1c2"]
[4,null,"high"]
["session/prompt",null,null,"01a26b1a-c345-7022-99b9-a41b0ee1d1c2"]
["turn_context","gpt-6.1-sol","high"]
```

## acpx 0.24.0 with codex-acp 2.13.0

The Supervisor repeated the branch without prompt `--model` in isolation for the Praetor's request `01a26b27`. These projections come from the three setup responses, both sessions show responses, strict prompt stdout and the separate rollout in the Supervisor's effort024 measurement. The record stayed `bc2d04ce-7d2b-4785-bb43-21dacfbc6142` throughout. Session IDs below use their last twelve characters.

| Observation | Identity | Evidence for Interfaces 1–3 |
| --- | --- | --- |
| Setup and set | Same `acpxRecordId`, successive `acpxSessionId` values d07d3dc5a71d, 91d7096353e8, dc9e8564b394 | `model_set.modelId` was gpt-6.1-sol. The final config_set response supplied model gpt-6.1-sol and reasoning_effort high together in `configOptions`. |
| sessions show before and after | Same `acpxRecordId`, `acpSessionId` changed from dc9e8564b394 to 876c40fce2e8 | Both returned `acpx.current_model_id` gpt-6.1-sol, `acpx.desired_config_options.reasoning_effort` high and both effective values in `acpx.config_options`. |
| Strict prompt stream | After failed resume, session/new response 2 gave `result.sessionId` 876c40fce2e8. Both option requests and session/prompt 5 used that `params.sessionId`. | `result.configOptions` began at gpt-6.2-sol / low. Response 3 changed the model to gpt-6.1-sol and kept low. Response 4 changed effort to high before the prompt. |
| Independent rollout | 876c40fce2e8 | Codex turn_context recorded gpt-6.1-sol / high. |

The replacement started at low and remained there after the model change. Only replaying the requested high effort produced the observed pair. The test must reproduce this starting state independently of machine defaults.
