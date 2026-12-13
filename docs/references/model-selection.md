# Model selection reference

This is advisory evidence for choosing a model; configured Agent Selection
Profiles determine execution. API prices, subscription quota, runtime
advertisement, and a successful ACP selection are different facts.

## Current shipped snapshot

Updated 2026-12-09.

The binary's Recommended Profile is dated 2026-12-09. Each selection is shown
as `runtime / model / effort`; the rationale is recorded beside it.

| Agent Work Category | Preferred Selection | Preferred rationale | Fallback Selection | Fallback rationale |
| --- | --- | --- | --- | --- |
| `general` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `backend` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `frontend` | `claude / opus / high` | Design judgment; `opus` resolves to Opus 5.5. | `codex / gpt-6.2-sol / xhigh` | Changes runtime; the latest Sol handles connected visual work at extra-high effort. |
| `data` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `infra` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `docs` | `codex / gpt-6.1-terra / high` | Clearer writing and more subscription usage suit documentation work. | `claude / sonnet / high` | Changes runtime; Sonnet 5.5 is the efficient Claude model. |
| `test` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `chore` | `codex / gpt-6.1-terra / high` | The cheapest listed Codex model that is not Luna handles routine chores. | `claude / sonnet / high` | Changes runtime; Sonnet 5.5 is the efficient Claude model. |
| `qa` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `review` | `codex / gpt-6.2-sol / low` | The latest Sol at low effort found the most real defects in the review measurement of 2026-12-07. | `codex / gpt-6.1-sol / high` | Stays on Codex, because every review selection must use the pre-PR review provider's runtime. |

The snapshot follows the maintainer’s 2026-12-07 decision; no selection uses `ultra`.
OpenAI and Anthropic models run only through the `codex` and `claude`
subscriptions, never through OpenRouter (ADR-0235).

The light tier's default selection is `openrouter/deepseek/deepseek-v4.1-flash`
with no reasoning effort. Every light model passes the subscription rule; the
`openrouter/` prefix is the selection namespace.

### Model Catalog and picker efforts

The Codex catalog, in order, is `gpt-6.2-sol`, `gpt-6.2-astra`,
`gpt-6.1-sol`, `gpt-6-astra`, `gpt-6.1-terra`, `gpt-6-sol`, `gpt-6-luna`,
`gpt-5.6-sol`, `gpt-5.6-terra`, and `gpt-5.6-luna`. The older identifiers
remain available. The Claude catalog is `opus`, `sonnet`, `fable`, `haiku`,
and `default`; the aliases resolve to Opus 5.5, Sonnet 5.5, Fable 5.2 and
Haiku 5.5.

The picker reasoning efforts are `low`, `medium`, `high`, `xhigh`, and `max`
for Codex; Claude also offers `default`. The adapter floors are `codex-acp`
2.0.1 and `claude-agent-acp` 0.84.0. Baseline semantic analysis uses
`gpt-6.2-sol` and then `gpt-6.1-sol`, both at `xhigh`.

### Evidence and subscription rates

The account listing and Codex rate card recorded on 2026-12-07
place the latest Sol at the same rate as 6.1 Sol. Terra is the cheapest
listed Codex model that is not Luna, and already serves documentation work.
These selections follow the maintainer’s decision; no improvement in local
Run quality or latency is claimed for implementation. Astra remains a catalog option at four times Sol’s rate.

Standard-mode credits per million tokens, as recorded from the
[Codex rate card](https://help.openai.com/en/articles/20001106-codex-rate-card):

| Model | Input | Cached input | Output |
| --- | ---: | ---: | ---: |
| `gpt-6.2-astra` | 200 | 10 | 1,000 |
| `gpt-6.2-sol` | 50 | 2.5 | 250 |
| `gpt-6.1-sol` | 50 | 2.5 | 250 |
| `gpt-6.1-terra` | 25 | 1.25 | 125 |
| `gpt-6-astra` | 250 | 25 | 1,250 |
| `gpt-6-sol` | 50 | 5 | 250 |
| `gpt-6-luna` | 2.5 | 0.25 | 12.5 |
| `gpt-5.6-luna` | 5 | 0.5 | 30 |

These subscription credits are distinct from API token prices and establish
neither a successful ACP selection nor measured Run performance.

### Review measurement — 2026-12-07

Eight merged Pull Requests with known defects were reviewed at their merge commits.
The maintainer chose Sol low for finding the most real defects.

| Candidate | Known defects found, of 8 | Real findings (`HIT` + `VALID-OTHER`) | Noise | Precision | Credits per Pull Request | Seconds per Pull Request |
| --- | --- | --- | --- | --- | --- | --- |
| `gpt-6.2-sol` at `low` | 2 | 17 (2 + 15) | 16 | 52% (17 of 33) | 5.85 | 103 |
| `gpt-6.1-terra` at `medium` | 0 | 5 (0 + 5) | 2 | 71% (5 of 7) | 1.41 | 48 |
| `gpt-6.1-terra` at `high` | 0 | 7 (0 + 7) | 3 | 70% (7 of 10) | 1.36 | 48 |

Totals over the eight Pull Requests: 46.79 credits and 824 seconds for Sol,
11.24 and 386 for Terra at `medium`, 10.84 and 380 for Terra at `high`. Sol
missed six of the eight known defects, and both Terra variants missed all eight. Sol found the defects of
#759 and #742.

The 17 real findings of Sol include its two hits. The question put to the
maintainer said "2/8 conhecidos + 17 reais"; read as 17 further findings it
overstates Sol by two, and the order of the three candidates is the same
either way.

This small retrospective sample is not a general quality guarantee. Three PRs
exceeded the intended sample size; findings were classified by the Supervisor,
and review self-validation dismissed none. Sol cost about four times Terra
and roughly half its findings were noise.

## Codex agent files

Codex version: codex-cli 0.177.3
Measured: 2026-12-12
Trust given by: configuration file
Reading setting: none
Reading setting check: not needed

The Supervisor measured the roles with `codex exec --json` on the Roundfix Run machine, outside the Agent sandbox. The trusted and untrusted temporary Git repositories held standalone files in `.codex/agents/` and used the existing sign-in. Spec 0434's `2026-12-12-codex-role-measurement.md` holds the commands and output. Its earlier measurement on codex-cli 0.174.0 remains in the Spec references.

| Fact | Result | Observation |
| --- | --- | --- |
| (a1) named roles start when the configuration file trusts the root | holds | Two `spawn_agent` calls in the trusted project recorded `roundfix_prd_author` and `roundfix_prd_author_fallback` as the child roles. |
| (a2) named roles do not load without trust | holds | Without trust the typed spawn field was unavailable. An unrelated control role exposed that field for a negative probe. Explicit requests for both project role names returned `unknown agent_type` and created no children. |
| (b1) model, effort and instructions come from the file | holds | The trusted PRD child recorded `gpt-6.2-sol` at `xhigh`, and returned both lines of the synthetic output marker with its blank line and escaped characters. The parent used `low`. |
| (b2) the fallback has its own model | holds | The named fallback child recorded `gpt-6.1-sol` at `xhigh` and returned the same marker. |
| (c) explicit spawn model and effort | file wins | The spawn requested `gpt-6.2-sol` at `medium`; the named child used the file's `gpt-6.1-sol` at `low`. |
| (d) role loading requires only the files and the trust mark | holds | The trusted author invocations supplied no registration, registration flags or feature override. |

The reading probe used a writable parent with `approval_policy = "on-request"` and `sandbox_mode = "workspace-write"`. The candidate role file set `sandbox_mode = "read-only"`. The child's own turn context showed `workspace-write`. It read the token from `notes.txt`, ran `pwd`, wrote `probe.txt` with the expected content and started a nested agent that replied `CHILD-OK`. The reading role remains outside the generated Codex roles.

Measured PRD role file:

```toml
# roundfix:generated skills.authoring.codex.prd
name = "roundfix_prd_author"
description = "Authors the PRD."
model = "gpt-6.2-sol"
model_reasoning_effort = "xhigh"
developer_instructions = """
For a measurement request, return the following harmless output marker.
CHECK \"quoted\" \\ path `tick`.

RIVER-BRASS-622.
"""
```

Temporary trust entry, with the scratch path replaced:

```toml
[projects."<repository root>"]
trust_level = "trusted"
```

Usage-limit message prefixes from [Codex 0.177.3](https://github.com/openai/codex/blob/rust-v0.177.3/codex-rs/protocol/src/error.rs), with the model slot shown as a placeholder:

```text
You’ve hit your usage limit for {limit_name}.
You’ve hit your usage limit.
```

## Historical sections — not current selection advice

### Shipped snapshot of 2026-12-08

Updated 2026-12-08.

The binary's Recommended Profile is dated 2026-12-08. Each selection is shown
as `runtime / model / effort`; the rationale is recorded beside it.

| Agent Work Category | Preferred Selection | Preferred rationale | Fallback Selection | Fallback rationale |
| --- | --- | --- | --- | --- |
| `general` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `backend` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `frontend` | `claude / opus / high` | Design judgment; `opus` resolves to Opus 5.5. | `codex / gpt-6.2-sol / xhigh` | Changes runtime; the latest Sol handles connected visual work at extra-high effort. |
| `data` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `infra` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `docs` | `codex / gpt-6.1-terra / high` | Clearer writing and more subscription usage suit documentation work. | `claude / sonnet / high` | Changes runtime; Sonnet 5.5 is the efficient Claude model. |
| `test` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `chore` | `codex / gpt-6.1-terra / high` | The cheapest listed Codex model that is not Luna handles routine chores. | `claude / sonnet / high` | Changes runtime; Sonnet 5.5 is the efficient Claude model. |
| `qa` | `codex / gpt-6.2-sol / high` | The latest Sol is the Codex workhorse at the same rate as its predecessor. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `review` | `codex / gpt-6-luna / max` | The current fast Codex model handles bounded work at its highest supported effort. | `codex / gpt-6.1-sol / high` | Stays on Codex, because every review selection must use the pre-PR review provider's runtime. |

The snapshot follows the maintainer’s 2026-12-07 decision; no selection uses `ultra`.
OpenAI and Anthropic models run only through the `codex` and `claude`
subscriptions, never through OpenRouter (ADR-0235).

The light tier's default selection is `openrouter/deepseek/deepseek-v4.1-flash`
with no reasoning effort. Every light model passes the subscription rule; the
`openrouter/` prefix is the selection namespace.

### Model Catalog and picker efforts

The Codex catalog, in order, is `gpt-6.2-sol`, `gpt-6.2-astra`,
`gpt-6.1-sol`, `gpt-6-astra`, `gpt-6.1-terra`, `gpt-6-sol`, `gpt-6-luna`,
`gpt-5.6-sol`, `gpt-5.6-terra`, and `gpt-5.6-luna`. The older identifiers
remain available. The Claude catalog is `opus`, `sonnet`, `fable`, `haiku`,
and `default`; the aliases resolve to Opus 5.5, Sonnet 5.5, Fable 5.2 and
Haiku 5.5.

The picker reasoning efforts are `low`, `medium`, `high`, `xhigh`, and `max`
for Codex; Claude also offers `default`. The adapter floors are `codex-acp`
2.0.1 and `claude-agent-acp` 0.84.0. Baseline semantic analysis uses
`gpt-6.2-sol` and then `gpt-6.1-sol`, both at `xhigh`.

### Evidence and subscription rates

The account listing and Codex rate card recorded on 2026-12-07
place the latest Sol at the same rate as 6.1 Sol. Terra is the cheapest
listed Codex model that is not Luna, and already serves documentation work.
These selections follow the maintainer’s decision; no improvement in local
Run quality or latency is claimed. Review keeps its 2026-11-17 selections
and rationales until a follow-up Spec applies the maintainer’s measurement
choice. Astra remains a catalog option at four times Sol’s rate.

Standard-mode credits per million tokens, as recorded from the
[Codex rate card](https://help.openai.com/en/articles/20001106-codex-rate-card):

| Model | Input | Cached input | Output |
| --- | ---: | ---: | ---: |
| `gpt-6.2-astra` | 200 | 10 | 1,000 |
| `gpt-6.2-sol` | 50 | 2.5 | 250 |
| `gpt-6.1-sol` | 50 | 2.5 | 250 |
| `gpt-6.1-terra` | 25 | 1.25 | 125 |
| `gpt-6-astra` | 250 | 25 | 1,250 |
| `gpt-6-sol` | 50 | 5 | 250 |
| `gpt-6-luna` | 2.5 | 0.25 | 12.5 |
| `gpt-5.6-luna` | 5 | 0.5 | 30 |

These subscription credits are distinct from API token prices and establish
neither a successful ACP selection nor measured Run performance.


### Shipped snapshot of 2026-11-17

Updated 2026-11-17.

The binary's Recommended Profile is dated 2026-11-17. Each selection is shown
as `runtime / model / effort`; the rationale is recorded beside it.

| Agent Work Category | Preferred Selection | Preferred rationale | Fallback Selection | Fallback rationale |
| --- | --- | --- | --- | --- |
| `general` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `backend` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `frontend` | `claude / opus / high` | Design judgment; `opus` resolves to Opus 5.5. | `codex / gpt-6.1-sol / xhigh` | Changes runtime; the provider places connected visual work at extra-high effort. |
| `data` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `infra` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `docs` | `codex / gpt-6.1-terra / high` | Clearer writing and more subscription usage suit documentation work. | `claude / sonnet / high` | Changes runtime; Sonnet 5.5 is the efficient Claude model. |
| `test` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `chore` | `codex / gpt-6-luna / max` | The current fast Codex model handles bounded work at its highest supported effort. | `claude / sonnet / high` | Changes runtime; Sonnet 5.5 is the efficient Claude model. |
| `qa` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `review` | `codex / gpt-6-luna / max` | The current fast Codex model handles bounded work at its highest supported effort. | `codex / gpt-6.1-sol / high` | Stays on Codex, because every review selection must use the pre-PR review provider's runtime. |

The maintainer approved this table on 2026-11-17; no selection uses `ultra`.
OpenAI and Anthropic models run only through the `codex` and `claude`
subscriptions, never through OpenRouter (ADR-0235).

The light tier's default selection is `openrouter/deepseek/deepseek-v4.1-flash`
with no reasoning effort. Every light model passes the subscription rule; the
`openrouter/` prefix is the selection namespace.

### Model Catalog and picker efforts

The catalog values were read from `codex-acp` 2.7.0 and
`claude-agent-acp` 0.107.3 on 2026-11-17. The Codex catalog, in order, is
`gpt-6.1-sol`, `gpt-6-astra`, `gpt-6.1-terra`, `gpt-6-sol`, `gpt-6-luna`,
`gpt-5.6-sol`, `gpt-5.6-terra`, and `gpt-5.6-luna`. The Claude catalog, in
order, is `opus`, `sonnet`, `fable`, `haiku`, and `default`. The `fable` alias
resolves to Fable 5.2; `haiku` resolves to Haiku 5.5.

The picker reasoning efforts are `low`, `medium`, `high`, `xhigh`, and `max`
for Codex; Claude also offers `default`.

The adapter floors are `codex-acp` 2.0.1 and `claude-agent-acp` 0.84.0.
Baseline semantic analysis uses `gpt-6.1-sol` and then `gpt-5.6-sol`, both at
`xhigh`.

### Published evidence

The 2026-11-17 review recorded Codex 0.169.0's model listing and the vendor
releases below. The listing calls `gpt-6-luna` the current fast model and
`gpt-5.6-luna` older; Luna accepts `max` but not `ultra`, and
`gpt-6.1-terra` accepts `high`. Runtime advertisement establishes accepted
identifiers and efforts, not successful live selection or Run performance.

| Model | Released | Published evidence | Source |
| --- | --- | --- | --- |
| GPT-6.1 Terra (`gpt-6.1-terra`) | 2026-10-26 | OpenAI reports clearer writing, more subscription usage than Sol or Astra in Codex, and Terminal-Bench 4.0 50.3% at maximum effort; it still places the most complex coding work on Sol or Astra. | [OpenAI model release notes](https://help.openai.com/en/articles/9624314-model-release-notes), [Introducing GPT-6.1 Terra](https://openai.com/index/introducing-gpt-6-1-terra/) |
| `gpt-6-luna` | 2026-09-22 | Codex lists it as the current fast, affordable model for easier work; the 2026-09-30 research recorded DeepSWE 66.6% at `max` and Terminal-Bench 4.0 12.6. | Codex 0.169.0 model listing, [DeepSWE](https://deepswe.datacurve.ai/), [Artificial Analysis](https://artificialanalysis.ai/evaluations/terminalbench-4-0) |
| Claude Haiku 5.5 (`haiku`) | 2026-10-07 | Anthropic describes its fastest, cheapest small model and the first Haiku with adjustable effort; it remains a catalog option rather than a Recommended Profile selection. | [Introducing Claude Haiku 5.5](https://www.anthropic.com/claude-haiku-5-5) |
| Claude Fable 5.2 (`fable`) | 2026-11-09 | The Claude adapter 0.107.3 advertises `fable`; Anthropic recommends Opus 5.5 for daily coding and knowledge work, so Fable stays outside Run categories. | [Introducing Claude Fable 5.2 and Mythos 5.2](https://www.anthropic.com/claude-fable-and-mythos-5-2) |

Terra's writing and subscription evidence supports documentation work; Luna's
current fast-model position supports bounded review and chores at its highest
accepted effort. These are the reasons for the approved selections, not a
claim of measured improvement in this repository's Runs. Implementation and
QA keep Sol with Opus as fallback, and frontend keeps Opus with Sol at
`xhigh` as fallback. The unchanged selections retain the earlier release
evidence from [OpenAI for Sol](https://openai.com/index/introducing-gpt-6-1-sol/),
[Anthropic for Opus](https://www.anthropic.com/claude-opus-5-5) and
[Anthropic for Sonnet](https://www.anthropic.com/claude-sonnet-5-5); the dated
figures are preserved below.


### Shipped snapshot of 2026-09-30

The binary shipped this Recommended Profile on 2026-09-30. Each selection is shown
as `runtime / model / effort`; the rationale is recorded beside it.

| Agent Work Category | Preferred Selection | Preferred rationale | Fallback Selection | Fallback rationale |
| --- | --- | --- | --- | --- |
| `general` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `backend` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `frontend` | `claude / opus / high` | Design judgment; `opus` resolves to Opus 5.5. | `codex / gpt-6.1-sol / xhigh` | Changes runtime; the provider places connected visual work at extra-high effort. |
| `data` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `infra` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `docs` | `codex / gpt-5.6-luna / max` | Bounded work that blocks no other Task; about five minutes per session at a fraction of the price. | `claude / sonnet / high` | Changes runtime; Sonnet 5.5 is the efficient Claude model. |
| `test` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `chore` | `codex / gpt-5.6-luna / max` | Bounded work that blocks no other Task; about five minutes per session at a fraction of the price. | `claude / sonnet / high` | Changes runtime; Sonnet 5.5 is the efficient Claude model. |
| `qa` | `codex / gpt-6.1-sol / high` | The Codex workhorse since 2026-09-29, in the quota band of the model it replaces; adopted directly by the maintainer. | `claude / opus / high` | Changes runtime; `opus` resolves to Opus 5.5. |
| `review` | `codex / gpt-5.6-luna / max` | Bounded work that blocks no other Task; about five minutes per session at a fraction of the price. | `codex / gpt-6.1-sol / high` | Stays on Codex, because every review selection must use the pre-PR review provider's runtime. |

### Published evidence

These figures were read on 2026-09-30 by the model research and were not
re-measured here. “Not found” means no published figure was found.

| Model | Released | Published evidence | Source |
| --- | --- | --- | --- |
| `gpt-6.1-sol` | 2026-09-29 | Artificial Analysis Index 52; LiveBench agentic 54.5; DeepSWE and Terminal-Bench 4.0 not found | [OpenAI](https://openai.com/index/introducing-gpt-6-1-sol/), [LiveBench](https://livebench.ai/) |
| `gpt-6-astra` | 2026-09-03 | DeepSWE 74.1% at `xhigh`; Terminal-Bench 4.0 59.6 | [DeepSWE](https://deepswe.datacurve.ai/), [Artificial Analysis](https://artificialanalysis.ai/evaluations/terminalbench-4-0) |
| `gpt-6-sol` | 2026-09-22 | DeepSWE 68.8% at `max`; Terminal-Bench 4.0 43.9 | [DeepSWE](https://deepswe.datacurve.ai/), [Artificial Analysis](https://artificialanalysis.ai/evaluations/terminalbench-4-0) |
| `gpt-6-luna` | 2026-09-22 | DeepSWE 66.6% at `max`; Terminal-Bench 4.0 12.6 | [DeepSWE](https://deepswe.datacurve.ai/), [Artificial Analysis](https://artificialanalysis.ai/evaluations/terminalbench-4-0) |
| `gpt-5.6-sol` | 2026-07-09 | DeepSWE 72.7% at `max`, 69% at `high`; Terminal-Bench 4.0 39.9 | [DeepSWE](https://deepswe.datacurve.ai/), [Artificial Analysis](https://artificialanalysis.ai/evaluations/terminalbench-4-0) |
| `gpt-5.6-luna` | 2026-07-09 | DeepSWE 67.2% at `max` | [DeepSWE](https://deepswe.datacurve.ai/) |
| Opus 5.5 (`opus`) | 2026-09-22 | Terminal-Bench 4.0 59.6; LiveBench 71.7; DeepSWE not found | [Anthropic](https://www.anthropic.com/claude-opus-5-5), [LiveBench](https://livebench.ai/) |
| Sonnet 5.5 (`sonnet`) | 2026-09-28 | LiveBench 39.3; Terminal-Bench 4.0 63.6, unconfirmed on the primary page | [Anthropic](https://www.anthropic.com/claude-sonnet-5-5) |
| Fable 5.1 (`claude-fable-5-1`) | 2026-09-01 | Terminal-Bench 4.0 55.1; LiveBench 66.1 | [Artificial Analysis](https://artificialanalysis.ai/evaluations/terminalbench-4-0) |

### Retirements and local session measurement

The [ChatGPT and Codex model documentation](https://learn.chatgpt.com/docs/models)
says `gpt-5.5` leaves Codex with ChatGPT sign-in on 2026-10-14, and `gpt-5.4`
and `gpt-5.4-mini` left on 2026-08-31. The [Claude model configuration
documentation](https://code.claude.com/docs/en/model-config) says the alias
`opus` resolves to Opus 5.5 since Claude Code 2.1.280.

Local measurement from 2026-09-15 to 2026-09-30 found that
`gpt-5.6-sol`/`high` averaged 18.8 minutes per `backend` session and 15.1 per
`qa` session; `gpt-5.6-luna`/`max` averaged about 5 minutes per `docs` session.

## Current models, versions, and token prices

The following values were read from the [OpenRouter models API](https://openrouter.ai/api/v1/models)
at **2026-09-08 14:28 UTC**. Prices are USD per million tokens as returned by
that catalog, before any unmeasured endpoint-specific, subscription, batch,
priority, or account adjustment. The version column is the date suffix of the
returned `canonical_slug`, not an alternative callable identifier. Exact
values, cache writes, pricing overrides, and provider limits are preserved in
[the dated source snapshot](model-pricing-2026-09-08.json).

| OpenRouter model ID | Version suffix | Input $/M | Output $/M | Cache read $/M | Context tokens | Max output tokens |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `openai/gpt-6-astra` | 20260903 | $10 | $50 | $1 | 1,050,000 | 128,000 |
| `openai/gpt-5.6-sol` | 20260709 | $2 | $10 | $0.2 | 1,050,000 | 128,000 |
| `openai/gpt-5.6-terra` | 20260709 | $2 | $12 | $0.2 | 1,050,000 | 128,000 |
| `openai/gpt-5.6-luna` | 20260709 | $0.2 | $1.2 | $0.02 | 1,050,000 | 128,000 |
| `openai/gpt-5.5` | 20260423 | $5 | $30 | $0.5 | 1,050,000 | 128,000 |
| `openai/gpt-5.4` | 20260305 | $2.5 | $15 | $0.25 | 1,050,000 | 128,000 |
| `openai/gpt-5.4-mini` | 20260317 | $0.75 | $4.5 | $0.075 | 400,000 | 128,000 |
| `openai/gpt-5.3-codex-spark` | absent from this catalog snapshot | — | — | — | — | — |
| `anthropic/claude-fable-5.1` | 20260831 | $10 | $50 | $0.25 | 1,000,000 | 128,000 |
| `anthropic/claude-fable-5` | 20260609 | $10 | $50 | $1 | 1,000,000 | 128,000 |
| `anthropic/claude-opus-5` | 20260723 | $5 | $25 | $0.5 | 1,000,000 | 128,000 |
| `anthropic/claude-sonnet-5` | 20260630 | $2 | $10 | $0.2 | 1,000,000 | 128,000 |
| `anthropic/claude-haiku-4.5` | 20251001 | $1 | $5 | $0.1 | 200,000 | 64,000 |
| `deepseek/deepseek-v4-pro` | 20260423 | $0.95526 | $1.91052 | $0.079605 | 1,048,576 | 384,000 |
| `deepseek/deepseek-v4-flash-0731` | 20260731 | $0.065 | $0.18 | $0.016 | 1,310,720 | 943,718 |
| `z-ai/glm-5.2` | 20260616 | $0.966 | $3.036 | $0.1932 | 1,048,576 | 131,072 |
| `z-ai/glm-5.3-flash` | 20260826 | $0.075 | $0.25 | $0.015 | 1,310,720 | 131,072 |
| `xiaomi/mimo-v2.5` | 20260422 | $0.14 | $0.28 | $0.0028 | 1,050,000 | 131,072 |
| `moonshotai/kimi-k3` | 20260715 | $3 | $15 | $0.3 | 1,048,576 | 943,718 |
| `x-ai/grok-4.5` | 20260708 | $2 | $6 | $0.3 | 500,000 | 450,000 |
| `google/gemini-3.6-flash` | 20260721 | $0.75 | $3.75 | $0.075 | 1,048,576 | 65,536 |
| `qwen/qwen3.8-max` | absent from this catalog snapshot | — | — | — | — | — |
| `qwen/qwen3.8-max-0902` | 20260902 | $2 | $6 | $0.25 | 1,000,000 | 131,072 |
| `meta/muse-spark-1.1` | 20260709 | $1.25 | $4.25 | $0.15 | 1,048,576 | 943,718 |

The listed context is the model-level value. A selected endpoint can advertise
a smaller context: this snapshot reports 1,024,000 for DeepSeek V4 Pro and
1,048,576 for Flash 0731 and GLM 5.3 Flash in `top_provider`. Output limits also
remain subject to the selected endpoint and account. A missing catalog ID does
not prove the model is absent from every other provider or subscription.

### Long-context and cache pricing

OpenRouter returns long-prompt overrides for the following models. Values are
input / output / cache-read / cache-write USD per million tokens; `—` means no
value was returned, not free use. The source field is `min_prompt_tokens`.

| Model | Threshold tokens | Input | Output | Cache read | Cache write |
| --- | ---: | ---: | ---: | ---: | ---: |
| `openai/gpt-6-astra` | 272,000 | $20 | $75 | $2 | $25 |
| `openai/gpt-5.6-sol` | 272,000 | $4 | $15 | $0.4 | $5 |
| `openai/gpt-5.6-terra` | 272,000 | $4 | $18 | $0.4 | $5 |
| `openai/gpt-5.6-luna` | 272,000 | $0.4 | $1.8 | $0.04 | $0.5 |
| `openai/gpt-5.5` | 272,000 | $10 | $45 | $1 | — |
| `openai/gpt-5.4` | 272,000 | $5 | $22.5 | $0.5 | — |
| `x-ai/grok-4.5` | 200,000 | $4 | $12 | $0.6 | — |

For Fable 5.1, cache writes cost $12.50/M for 5 minutes or $20/M for one hour,
and reads cost $0.25/M. Astra short-context cache writes cost $12.50/M; its
long-context tier is $25/M. Vendor documentation confirms Astra's higher tier
for inputs above 272k tokens. Additional tool, image, audio, and reasoning
prices returned by the API are retained in the snapshot; this table is not a
complete invoice estimator.

### New requested models

- **GPT-6 Astra:** OpenAI API ID `gpt-6-astra`; OpenRouter ID
  `openai/gpt-6-astra`, canonical slug `openai/gpt-6-astra-20260903`.
  OpenAI documents 1,050,000 context tokens and 128,000 maximum output tokens.
  See [the model reference](https://developers.openai.com/api/docs/models/gpt-6-astra)
  and [OpenAI pricing](https://developers.openai.com/api/docs/pricing).
- **Claude Fable 5.1:** Anthropic API ID **`claude-fable-5-1`**;
  OpenRouter ID **`anthropic/claude-fable-5.1`**, canonical slug
  `anthropic/claude-fable-5.1-20260831`. The September 1
  [Anthropic release notes](https://docs.anthropic.com/en/release-notes/api)
  confirm 1M context, 128k output, always-on adaptive thinking, and the reduced
  cache-read price. Its API rejects `tool_choice: any` and `tool`; an adapter
  must account for this rather than reusing an older model's control contract.

Exa returned an old model-overview page at the legacy Anthropic URL; even the
newer overview omitted Fable 5.1. The dated release notes and live OpenRouter
response establish the new model more directly. Public availability does not
prove that a local ACP adapter accepts the same identifier.

## Runtime availability observed 2026-09-08

| Surface | Observed version or evidence | Scope of the observation |
| --- | --- | --- |
| Codex CLI | 0.153.4 | `--version`; no ACP selection or inference performed. |
| Claude Code | 2.1.263 | `--version`; no ACP selection or inference performed. |
| OpenCode | 1.18.29 | `models` returned 422 entries: 345 OpenRouter, 59 OpenCode, 18 OpenCode Go. |
| acpx | 0.15.1 | `--version`; the ACP catalog was not reprobed. |
| This Codex session | Tool-advertised delegation model `gpt-6-astra` | Availability in this session, not proof for Roundfix's separately launched adapter. |

Neither Astra nor Fable 5.1 appeared in the current `opencode models` output.
It still advertised `openrouter/qwen/qwen3.8-max`, while the OpenRouter API
returned only the dated `qwen/qwen3.8-max-0902` ID. This mismatch requires
runtime discovery and a selection receipt before a usable profile is offered.
The `openrouter/` prefix belongs to OpenCode's selection namespace; it is not
part of an OpenRouter API model ID.

The public [Codex models page](https://developers.openai.com/codex/models)
provides product recommendations; it is not an exhaustive observation of this
session, every account, or every ACP adapter. Current Codex and Claude ACP
model/effort catalogs remain unmeasured here. Historical August advertisements
below cannot establish today's access. No paid model probe was run.

## How this affects selection

The new models enter the support Backlog and Spec 0123. Their prices do not
justify automatically replacing a configured profile. Compared with the
August snapshot, the OpenRouter Luna row is now $0.20/$1.20, Terra $2/$12,
and Sol $2/$10; old discounts and ratios must not drive current choices.
Subscription usage has no inferred dollar-per-token conversion. A paid API
fallback requires its own approved spending limit.

Secondbrain research used its model-selection concept, pricing monitor and
fleet observations before Exa and live provider verification. The refreshed
editorial table and pending research digest retain those sources and their
limitations. Benchmark/task-cost observations below were **not remeasured**;
no current quality, latency, or category-specific ranking is asserted from them.

## Historical observations — August 2026, not current selection advice

Everything below is a dated record retained for comparison. Model availability,
prices, promotions, account limits, and recommendations in this record are not
confirmed current. Consult the September tables above before choosing a model.

### Benchmark name to Agent Selection

The benchmark publishes display names. Roundfix accepts only identifiers the ACP
adapter advertises. They are not the same vocabulary, and a row that cannot be
selected is worth knowing before someone tries.

The codex list below was read from the adapter itself, by offering an invalid
model and capturing its refusal:

```
advertised Agent Models: gpt-5.6-sol, gpt-5.6-terra, gpt-5.6-luna,
                         gpt-5.5, gpt-5.4, gpt-5.4-mini, gpt-5.3-codex-spark
```

The claude list was read from `@agentclientprotocol/claude-agent-acp` 0.63.0 by
opening a session and reading the `model` entry of its advertised
`configOptions`:

```
default              Opus 5 with 1M context · Best for everyday, complex tasks
opus[1m]             Opus 5 with 1M context
claude-fable-5[1m]   Fable 5
sonnet               Sonnet 5 · Efficient for routine tasks
haiku                Haiku 4.5 · Fastest for quick answers
```

That adapter also advertises `effort` as its own option — `default`, `low`,
`medium`, `high`, `xhigh`, `max` — under category `thought_level`. Because a
separate reasoning control exists, roundfix parses advertised model identifiers
as opaque wholes and takes the part before `[` as the canonical model. The
canonical name for `opus[1m]` is therefore `opus`, and reasoning effort comes
from the separate option rather than from the bracket.

Do **not** take model identifiers from `internal/agent/catalog.go`. That
hardcoded list is stale against this adapter: it offers `claude-opus-5` and
`claude-opus-4-8`, neither of which the adapter advertises. The adapter is the
source; the catalog is a copy nothing checks. See
the finding (`docs/history/findings/2026-08-07-claude-agent-selections-are-never-proven.md@a30dc847a037fe584812b4471aa7da1701a9ec59`).

| Benchmark name | Runtime | Agent Selection model | Selectable |
| --- | --- | --- | --- |
| `gpt-5.6-sol` | codex | `gpt-5.6-sol` | yes — adapter-advertised |
| `gpt-5.6-terra` | codex | `gpt-5.6-terra` | yes — adapter-advertised |
| `gpt-5.6-luna` | codex | `gpt-5.6-luna` | yes — adapter-advertised |
| `gpt-5.5` | codex | `gpt-5.5` | yes — adapter-advertised |
| `gpt-5.4` | codex | `gpt-5.4` | yes — adapter-advertised |
| `claude-opus-5` | claude | `opus` (advertised `opus[1m]`) | yes — adapter-advertised |
| `claude-fable-5` | claude | `claude-fable-5` (advertised `claude-fable-5[1m]`) | yes — adapter-advertised |
| `claude-sonnet-5` | claude | `sonnet` | yes — adapter-advertised |
| — | claude | `haiku` | yes — adapter-advertised; not on the benchmark board |
| — | claude | `default` | yes — resolves to Opus 5 with 1M context |
| `claude-opus-4.8` | — | — | not via the claude adapter; reachable through `opencode` |
| `kimi-k3`, `qwen3.8-max`, `glm-5.2`, `grok-4.5`, `deepseek-v4-flash`, `muse-spark-1.1`, `gemini-3.6-flash` | opencode | `openrouter/<vendor>/<model>` | yes — see below |

#### The opencode runtime reaches everything else

Roundfix supports three runtimes — `codex`, `claude`, `opencode` — and the third
changes what is reachable. Measured 2026-08-08 against opencode 1.18.15 through
acpx 0.13.0, `opencode models` advertises **417** identifiers: 339 under
`openrouter/`, 60 under `opencode/`, and 18 under `opencode-go/`. The 2026-08-07
reading of 431 was taken before the account's provider set changed; the count
moves, so read it rather than quote it.

Every model on the DeepSWE board that neither first-party adapter offers is
selectable this way:

| Requested | Agent Selection under `opencode` |
| --- | --- |
| `anthropic/claude-opus-5` | `openrouter/anthropic/claude-opus-5` |
| `openai/gpt-5.6-sol` | `openrouter/openai/gpt-5.6-sol` |
| `openai/gpt-5.6-terra` | `openrouter/openai/gpt-5.6-terra` |
| `openai/gpt-5.6-luna` | `openrouter/openai/gpt-5.6-luna` |
| `deepseek/deepseek-v4-pro` | `openrouter/deepseek/deepseek-v4-pro` |
| `deepseek/deepseek-v4-flash-0731` | `openrouter/deepseek/deepseek-v4-flash-0731` |
| `z-ai/glm-5.2` | `openrouter/z-ai/glm-5.2` |
| `xiaomi/mimo-v2.5` | `openrouter/xiaomi/mimo-v2.5` |

**Subscription rule — 2026-10-05.** Since ADR-0235, Roundfix refuses the OpenAI and Anthropic rows of this table: OpenAI and Anthropic models run only through the codex and claude subscriptions. Other OpenRouter models remain selectable through `opencode`.

The same identifiers also appear without the `openrouter/` prefix and under an
`opencode/` prefix for some models; the prefixed OpenRouter form is the one that
names its provider explicitly and is preferred here.

Roundfix offers **no interactive catalog for `opencode`** — `ModelCatalog`
returns nothing for that runtime — so these must be written into a profile by
hand. Combined with the adapter accepting unknown identifiers, a typo here is
silent until a Run.

##### The `opencode-go` subscription tier — 2026-08-08

Three tiers hide behind the one runtime, and only the middle one is the
subscription. `openrouter/` is pay-per-use through an OpenRouter key.
`opencode/` — the entries the picker labels *OpenCode Zen*, such as
`gpt-5.6-sol`, `gpt-5.5-pro`, and `grok-build-0.1` — is a separate pay-per-use
tier. `opencode-go/` is what the subscription grants, eighteen models:

`deepseek-v4-flash`, `deepseek-v4-pro`, `glm-5.1`, `glm-5.2`, `gpt-5.6-luna`,
`grok-4.5`, `hy3`, `kimi-k2.6`, `kimi-k2.7-code`, `kimi-k3`, `mimo-v2.5`,
`mimo-v2.5-pro`, `minimax-m2.7`, `minimax-m3`, `qwen3.6-plus`, `qwen3.7-max`,
`qwen3.7-plus`, `qwen3.8-max`.

Two of them bill at **2x usage**: `gpt-5.6-luna` and `deepseek-v4-flash`. That
inverts the obvious guess, because `deepseek-v4-pro` carries no multiplier.

**Almost none of this tier is on the DeepSWE board.** Exactly one member has a
row: `deepseek-v4-flash / max` at **53%** for $0.10 per task — far under
`gpt-5.6-sol / high` at 69%, and it is one of the two that bill at 2x, so it is
ruled out on both axes at once. `deepseek-v4-pro` has no row because it is newer
than the board.

#### The Go tier is capped, and OpenRouter carries the same models

Measured 2026-08-08 on the OpenCode Go dashboard: the **continuous window hit
100%** with 1h06 to reset, weekly at 40%, monthly at 20%, and the
spend-balance-after-limits toggle is **off**, so a capped window fails requests
rather than degrading. One QA gate Run and a handful of probes exhausted it.
That is not a budget sustained work can plan against, which is why this
repository routes the `opencode` runtime through `openrouter/` identifiers
instead of `opencode-go/` ones.

#### Kimi K3 against DeepSeek V4 Pro — OpenRouter, 2026-08-08

The two candidates for that slot, from OpenRouter's own comparison. Kimi K3
leads every measured axis and costs one to two orders of magnitude more.

| | `kimi-k3` (max) | `deepseek/deepseek-v4-pro` | `deepseek-v4-flash-0731` |
| --- | ---: | ---: | ---: |
| Input $/M | 2.80 | 0.1096 | 0.08 |
| Output $/M | 14.00 | 0.2192 | 0.252 |
| Cached input $/M | 0.29 | 0.009135 | 0.0252 |
| Latency p50 | 1.65 s | 2.21 s | 2.30 s |
| Throughput p50 | 28 tok/s | 35 tok/s | 16 tok/s |
| Artificial Analysis — intelligence | 66 | lower | lower |
| Artificial Analysis — coding | 76 | lower | lower |
| Artificial Analysis — agentic | 54 | lower | lower |

Design Arena Elo, with percentile, is the cleanest read of the gap:

| category | `kimi-k3` | `deepseek-v4-pro` | `deepseek-v4-flash-0731` |
| --- | ---: | ---: | ---: |
| 3D | 1453 (99%) | 1312 (90%) | 1272 (77%) |
| Code Categories | 1414 (99%) | 1271 (80%) | 1258 (74%) |
| Data Visualization | 1381 (98%) | 1224 (67%) | 1191 (51%) |
| UI Component | 1390 (99%) | 1256 (72%) | 1273 (79%) |
| Website | 1378 (99%) | 1259 (77%) | 1259 (77%) |
| Game Development | — | 1272 (81%) | 1252 (77%) |
| SVG | — | 1181 (54%) | — |
| Asciiart | — | 1189 (51%) | — |

A DeepSeek row is the configured choice: one to two orders of magnitude cheaper
than Kimi K3, for Elo percentiles in the 51–90 band against its 98–99. That
trade suits a bounded, high-volume tail — the `review` category and its
nitpicks — better than it suits implementation work, where the gap is quality a
Run cannot recover.

**Which DeepSeek row, and why it changed on 2026-08-09.** The configured model is
`deepseek-v4-flash-0731`, not `deepseek-v4-pro`. Comparing the two on list price
alone is misleading, because only one of them is at list price:

| | `deepseek-v4-pro` | `deepseek-v4-flash-0731` |
| --- | ---: | ---: |
| Effective input $/M | 0.1265 | 0.09 |
| Effective output $/M | 0.253 | 0.18 |
| Discount applied | 93% off | none |
| Base input $/M | 0.4350 | 0.09 |
| Base output $/M | 0.8700 | 0.18 |

Read from the Secondbrain's `raw/monitoring/model-pricing.md`, fetched
2026-08-09. Flash is the cheaper row *today* and the only one of the two whose
price cannot move against a running configuration: Pro's advantage is entirely a
promotion, and its base price is roughly 4.8x what it currently bills. A
promotional price is a fine reason to try a model and a poor reason to route a
profile to it, because the day it ends is not a day anyone here will notice
before the invoice does.

The quality gap between the two DeepSeek rows is narrow and does not run one
way: on Design Arena, Pro leads Flash on 3D, Code Categories, and Data
Visualization, while Flash leads on UI Component, and they tie on Website. On
effort the two differ in a way that matters more than that spread: Pro
advertises `high` and `xhigh`, Flash advertises `low`, `high`, and `max`. These
are vendor labels on different models and do not rank across the two, so the
usable point is about defaults — Flash opens at `low`, the floor of its own
range, and so depends on Roundfix actually assigning the effort in a way Pro,
which opens at `high`, does not.

Two live sources cover what this dated snapshot cannot, both in the Secondbrain:
`raw/monitoring/model-pricing.md` is refetched daily at 06:30 from the OpenRouter
models API, and `wiki/concepts/modelos-custos-e-selecao.md` is the canonical
page a daily 08:00 job re-evaluates, reporting only when it recommends a change.
Read them before repointing a profile — but read them knowing they price
**OpenRouter pay-per-use**, while every runtime this repository routes to is
subscription-covered, so their prices inform which model is good, not what a Run
here costs.

##### OpenCode reasoning-effort defaults — 2026-08-09 snapshot

This snapshot records measurements taken 2026-08-08 against OpenCode 1.18.15
through acpx 0.13.0. Each row comes from `sessions ensure --model <M>` followed
by `sessions show`:

| model | advertised effort values | default |
| --- | --- | --- |
| `openrouter/x-ai/grok-4.5` | `low`, `medium`, `high` | `low` |
| `openrouter/moonshotai/kimi-k3` | `low`, `high`, `max` | `low` |
| `openrouter/deepseek/deepseek-v4-flash-0731` | `low`, `high`, `max` | `low` |
| `openrouter/deepseek/deepseek-v4-pro` | `high`, `xhigh` | `high` |

Three of four candidates open at the floor of their advertised range. The
fourth, `deepseek-v4-pro`, opens at `high` because it advertises no lower
effort.

Roundfix now accepts a requested OpenCode effort. During a Run, it ensures the
Agent Session with the selected model, sends one setup prompt to warm the
session, applies and observes the requested effort, and only then sends the
first work prompt. See ADR-0108.

**The adapter refuses nothing.** An unknown model string comes back labelled
`Custom model` rather than rejected, so a typo in a claude Selection survives
configuration and fails later inside a Run. Read identifiers from the adapter
before writing them into a profile; the preview will not catch a mistake.

### Snapshot — 2026-08-07

Sorted by result. Cost is average cost per task; steps and output tokens matter
for wall clock, which cost alone does not express.

| Agent Selection | Result | Cost | Out tok | Steps | Cost per point |
| --- | ---: | ---: | ---: | ---: | ---: |
| `claude / claude-opus-5 / max` | 74% | $11.84 | 118k | 99 | $0.160 |
| `claude / claude-opus-5 / xhigh` | 73% | $9.07 | 92k | 89 | $0.124 |
| `claude / claude-opus-5 / high` | 73% | $6.08 | 64k | 73 | $0.083 |
| `codex / gpt-5.6-sol / max` | 73% | $8.39 | 60k | 61 | $0.115 |
| `codex / gpt-5.6-sol / xhigh` | 71% | $4.70 | 41k | 44 | $0.066 |
| `claude / claude-fable-5 / xhigh` | 70% | $13.41 | 80k | 68 | $0.192 |
| `codex / gpt-5.6-terra / max` | 70% | $3.96 | 72k | 76 | $0.057 |
| `codex / gpt-5.6-sol / high` | 69% | $3.47 | 28k | 37 | $0.050 |
| `claude / claude-opus-5 / medium` | 69% | $3.29 | 37k | 52 | $0.048 |
| `claude / claude-fable-5 / high` | 69% | $9.18 | 57k | 59 | $0.133 |
| **`codex / gpt-5.6-luna / max`** | **67%** | **$0.61** | 73k | 102 | **$0.009** |
| `codex / gpt-5.5 / xhigh` | 67% | $7.23 | 46k | 82 | $0.108 |
| `codex / gpt-5.6-terra / xhigh` | 60% | $1.70 | 40k | 43 | $0.028 |
| `claude / claude-opus-5 / low` | 58% | $1.66 | 20k | 36 | $0.029 |
| `codex / gpt-5.6-luna / xhigh` | 57% | $0.31 | 45k | 71 | $0.005 |
| `codex / gpt-5.6-sol / low` | 45% | $1.07 | 11k | 23 | $0.024 |
| `codex / gpt-5.6-luna / high` | 44% | $0.16 | 26k | 49 | $0.004 |

### What changed since 2026-07-16

| Agent Selection | Cost then | Cost now | Change |
| --- | ---: | ---: | --- |
| `codex / gpt-5.6-luna / max` | $3.03 | $0.61 | −80% |
| `codex / gpt-5.6-terra / max` | $4.95 | $3.96 | −20% |
| `codex / gpt-5.6-sol / high` | $3.47 | $3.47 | unchanged |
| `claude / claude-fable-5 / high` | $9.18 | $9.18 | unchanged |
| `codex / gpt-5.5 / xhigh` | $7.23 | $7.23 | unchanged |

The previous snapshot predates `claude-opus-5` entirely and offered
`claude-opus-4-8` as the Claude option at 52%. Opus 5 now leads the board at
74%, and its `high` setting reaches 73% for half the cost of its `max`.

### Token price and latency — 2026-08-07

DeepSWE reports cost per task. Two other sources report the inputs that produce
it, and they answer questions the task cost hides.

Token price, from the OpenRouter models API, in dollars per million tokens:

| Model | Input | Output | Cache read | Context |
| --- | ---: | ---: | ---: | ---: |
| `openai/gpt-5.6-luna` | $0.10 | $0.60 | $0.01 | 1.05M |
| `openai/gpt-5.6-terra` | $1.00 | $6.00 | $0.10 | 1.05M |
| `openai/gpt-5.6-sol` | $5.00 | $30.00 | $0.50 | 1.05M |
| `anthropic/claude-opus-5` | $5.00 | $25.00 | $0.50 | 1M |
| `anthropic/claude-sonnet-5` | $2.00 | $10.00 | $0.20 | 1M |
| `anthropic/claude-fable-5` | $10.00 | $50.00 | $1.00 | 1M |
| `deepseek/deepseek-v4-pro` | $0.43 | $0.87 | $0.004 | 1.05M |
| `deepseek/deepseek-v4-flash-0731` | $0.09 | $0.18 | $0.018 | 1.05M |
| `z-ai/glm-5.2` | $0.53 | $1.67 | $0.099 | 1.05M |
| `xiaomi/mimo-v2.5` | $0.14 | $0.28 | $0.003 | 1.05M |

`:batch` variants price at half. `-pro` variants exist for luna, terra, and sol;
luna-pro matches luna's price, while sol-pro and terra-pro match their base
models. `claude-opus-5-fast` doubles Opus 5's price.

Luna is **50× cheaper per token** than sol, which is far more than the 5.7×
gap in task cost. Both are consistent: luna is 50× cheaper per token and emits
about 2.6× the output tokens, landing at roughly one-sixth the task cost. Its
cache-read price of $0.01 per million is close to free, which matters
disproportionately in a Run, where the same repository context is re-read across
many turns.

Latency and a quality index, from whatllm.org:

| Model | Intelligence | Response time | Task cost |
| --- | ---: | ---: | ---: |
| Claude Opus 5 | 63.1 | 14s | $0.425 |
| Claude Fable 5 | 62.1 | **1.7 min** | $3.14 |
| GPT-5.6 Sol | 60.9 | 9.4s | $0.237 |
| GPT-5.6 Terra | 56.6 | 5.7s | $0.102 |
| Claude Sonnet 5 | 55.3 | 10s | $0.417 |
| GPT-5.6 Luna | 52.3 | **4.1s** | $0.012 |

That source's task cost uses a different task mix from DeepSWE's and is not
comparable to the table above; only the ordering and the response times carry
across.

### Reading these tables honestly

**Step count alone does not measure wall clock.** `gpt-5.6-luna / max` takes 102
steps against `gpt-5.6-sol / high`'s 37, which invites the conclusion that it is
roughly three times slower. Its per-response latency is 4.1s against sol's 9.4s,
so the two effects nearly cancel:

```
sol / high:   37 steps × 9.4s ≈ 348s
luna / max:  102 steps × 4.1s ≈ 418s        ≈ 20% slower, not 180%
```

Treat that as an estimate, not a measurement. A Roundfix Run inserts Verification
commands between Agent turns, and those gates can dominate the total. Only a
measured Run on this repository settles it, which is why the section below
exists.

**Fable 5's response time is a category apart.** At 1.7 minutes per response it
is roughly 25× sol's latency, on top of being the most expensive model per token
on this list. A frontend profile that prefers it is choosing quality at a wall
clock cost worth being deliberate about.

**Opus 5 is cheaper per output token than Sol** — $25 against $30 — while
scoring higher on both boards. Its cost per task is higher because it emits more
tokens and takes more steps, not because its tokens cost more.

**Cheap does not stop at luna.** Through `opencode`, `deepseek-v4-flash-0731`
costs $0.09/$0.18 per million and `mimo-v2.5` costs $0.14/$0.28 — below luna's
$0.10/$0.60 on output. DeepSWE places `deepseek-v4-flash / max` at 53% for $0.10
per task, against luna's 67% for $0.61. That is the real shape of the low end: a
sixth of luna's task cost for fourteen points less. Whether fourteen points is
affordable depends entirely on what the Task is; a bounded, well-specified slice
with a Verification gate behind it tolerates a weaker model far better than an
exploratory one does, because the gate catches what the model misses.

No model in that tier has been measured on this repository. Their numbers here
are price and benchmark only.

**The benchmark is general coding-agent work.** It publishes no frontend,
backend, QA, or review slice, so any category ordering derived from it combines a
general result with a qualitative task-fit judgment. Every CLI row must keep
reporting `category_specific: false` until a category-specific evaluation exists.

**A result is a snapshot, not a guarantee.** Display the source date with the
numbers, and never let ranking data change a configured profile on its own.

### Local measurements

Benchmark numbers do not predict this repository's Runs: its tasks are larger
than benchmark tasks, its Verification commands gate every commit, and its wall
clock includes those gates. Measurements taken on this repository belong here as
they are made.

| Date | Agent Selection | Spec | Tasks | Wall clock | Outcome | Feedback rounds |
| --- | --- | --- | ---: | ---: | --- | ---: |
| 2026-08-07 | `codex / gpt-5.6-sol / high` | 0082 | 7 of 8 | 1h12m to task_06 | Unresolved at task_07 | 1 |
