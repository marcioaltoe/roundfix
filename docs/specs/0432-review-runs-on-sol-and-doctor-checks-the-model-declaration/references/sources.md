# Sources: the model choice and the auto-compact proof

Evidence behind the PRD of this Spec. Quotes are verbatim; each page was
fetched on 2026-12-07.

## Models the Codex account lists

Read by the Supervisor on 2026-12-07 from the Codex account's model cache, in
the order the account gives them:

| Model | Account's description |
| --- | --- |
| `gpt-6.2-sol` | priority 1, "Fast, go-to model for coding and everyday work" |
| `gpt-6.2-astra` | priority 2, "most capable" |
| `gpt-6.1-terra` | listed |
| `gpt-6.1-sol` | "Previous generation" |
| `gpt-6-astra` | listed |
| `gpt-6-sol` | "Legacy" |
| `gpt-6-luna` | "Fast and affordable" |
| `gpt-5.6-luna` | "Legacy fast" |

The list holds no `gpt-5.6-sol` and no `gpt-5.6-terra`. Reasoning efforts go
from `low` to `ultra`; the Luna models stop at `max`.

## Codex rate card

<https://help.openai.com/en/articles/20001106-codex-rate-card>, Standard mode,
credits per million tokens (input | cached input | output):

- "GPT-6.2 Astra | 200 credits | 10 credits | 1,000 credits"
- "GPT-6.2 Sol | 50 credits | 2.5 credits | 250 credits"
- "GPT-6.1 Sol | 50 credits | 2.5 credits | 250 credits"
- "GPT-6.1 Terra | 25 credits | 1.25 credits | 125 credits"
- "GPT-6 Astra | 250 credits | 25 credits | 1,250 credits"
- "GPT-6 Sol | 50 credits | 5 credits | 250 credits"
- "GPT-6 Luna | 2.5 credits | 0.25 credits | 12.5 credits"
- "GPT-5.6 Luna | 5 credits | 0.5 credits | 30 credits"

## Models page

<https://learn.chatgpt.com/docs/models>:

- "Choose GPT-6.2 Sol for everyday coding, writing, and work across several sources."
- "For demanding work across code, apps, or research, choose GPT-6.2 Astra."
- GPT-6.1 Sol: "Performance close to GPT-6 Astra for complex work at a lower cost."
- GPT-6.1 Terra: "A fast, efficient model for clear writing, visual understanding, and computer use."
- GPT-6 Luna: "Our most efficient model for focused, high-volume tasks, including summarization, extraction, and focused coding."
- "GPT-6.2 Astra and GPT-6.2 Sol each support a context window of up to 1 million tokens." The GPT-6.2 Sol card gives a default Codex context of 500,000 tokens.

The page recommends no model for code review in particular and labels no model
as deprecated.

## What was chosen and why

| Use | Chosen | Why |
| --- | --- | --- |
| `review`, preferred | `codex / gpt-6.2-sol / high` | The latest Sol the account lists, which the maintainer named. `high` is the balance of cost and quality: Luna ran at `max` only because it was cheap, and a higher effort waits for a measured gain. |
| `review`, fallback | `codex / gpt-6.1-sol / high` | The same rate as `gpt-6.2-sol`, described as close to GPT-6 Astra at a lower cost, and the same runtime, so a machine with only Codex keeps a fallback. |
| Not chosen for `review` | `gpt-6.2-astra` | Four times the rate of Sol. |
| Other Codex selections on `gpt-6.1-sol` | `gpt-6.2-sol` | The latest Sol at the same rate. |
| `chore` | `codex / gpt-6.1-terra / high` | The cheapest listed model that is not Luna, already the `docs` choice. |

Cost of leaving Luna: a `review` input token goes from 2.5 to 50 credits per
million, twenty times as much, before the effort drops from `max` to `high`.

## Claude's auto-compact window

Each quote is one line of the page, kept as text so that its links stay as the
page wrote them.

<https://code.claude.com/docs/en/model-config.md>:

```text
For the current model, in this session and later ones: run `/autocompact` with a value, like `/autocompact 500k`. Claude Code saves it to your user settings under the current model in [`modelSettings`](https://code.claude.com/docs/en/settings-reference#modelsettings) and applies it to the current session.
Before v2.1.288, the command saved one window for every model, as the top-level `autoCompactWindow`.
A window you saved for a model with `/autocompact` takes precedence over this key in the same file for that model.
On the main conversation's model, a subagent or teammate with no other level set runs at the level you pick in the session or set with `--effort`. On another model, that level doesn't apply. To pick a subagent's level, set `effort` in its definition.
```

<https://code.claude.com/docs/en/settings-reference.md>, the `modelSettings` entry:

```text
`autoCompactWindow`: a token count of `100000` or more, or `"auto"` for the window tuned for the model.
For that model, the value takes precedence over a top-level [`autoCompactWindow`](#autocompactwindow) in the same settings file. Requires Claude Code v2.1.288 or later
```

<https://code.claude.com/docs/en/sub-agents.md>:

```text
| `autoCompactWindow` | No | Lower the [auto-compact window](#subagent-auto-compact-window) for this subagent to a token count of `100000` or more. Requires Claude Code v2.1.296 or later |
By default, a subagent you define runs on the same model as the conversation that starts it.
a subagent's context window is sized by its own model, not the parent's.
```

### Does the per-model window reach a subagent?

Not by any documented rule. No sentence of the three pages, as far as they were
read, says that `modelSettings` or its per-model `autoCompactWindow` applies to
a subagent. The only documented way to set a subagent's window is the
`autoCompactWindow` field of its own definition, and the session's effort does
not carry to a subagent on another model. The settings reference was read up to
character 200,000 of 474,640, and the top-level `autoCompactWindow` entry was
not in that part.

The user's Claude settings on 2026-12-07 hold a per-model window for
`claude-opus-5-5` (300000), `claude-sonnet-5-5` (200000) and
`claude-fable-5-2` (300000), after the maintainer's decision to compact at
300,000 tokens.
