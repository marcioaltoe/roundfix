# Configuration

Every Roundfix config key, where it lives, and the local state it produces.
For per-command behavior see the [command reference](commands.md); for the
task-oriented walkthrough see the [operational guide](usage.md).

## Sources and precedence

Roundfix reads YAML config in this order, later sources overriding earlier
ones per key:

1. Built-in defaults.
2. User Config at `~/.roundfix/config.yml`.
3. Project Config at `<repo>/.roundfixrc.yml`.
4. CLI flags.

Create config with `roundfix init` (Project Config) or
`roundfix init --scope user`; `--force` overwrites an existing file.

Removed keys that Roundfix registers as deprecated never break an existing
config — they are ignored with one stderr warning per key naming its
replacement or retirement:

- `resolve.concurrent` → `worktree.concurrency`
- `defaults.model` → `profiles.<category>.preferred.model`
- `jev.router_min_credit_usd` — removed with the Jev Router; it is ignored
  with this warning: `config: jev.router_min_credit_usd is deprecated and ignored; the Jev Router was retired, so remove it`.
- `delivery.linux_lane` — ignored with this warning: `config: delivery.linux_lane is deprecated and ignored; the Linux Lane was retired, so remove it`.
- `delivery.linux_lane_image` — ignored with this warning: `config: delivery.linux_lane_image is deprecated and ignored; the Linux Lane was retired, so remove it`.
- `secondbrain.root` — the Secondbrain inbox source was retired; it is ignored
  with this warning: `config: secondbrain.root is deprecated and ignored; the Secondbrain inbox source was retired, so remove it`.
- `secondbrain.inbox_namespace` — the Secondbrain inbox source was retired; it is ignored
  with this warning: `config: secondbrain.inbox_namespace is deprecated and ignored; the Secondbrain inbox source was retired, so remove it`.

Unknown keys that are not registered as deprecated fail strict validation.

### Omitted and empty values

An omitted key inherits the value from the next lower-precedence source. For
example, a Project Config that omits `notify.command` keeps the User Config
value when one exists, then falls back to the built-in default.

An explicit empty string (`""`) or empty list (`[]`) overrides the lower
source. Empty values are valid only where this page defines their behavior:

| Explicit empty value | Behavior |
| --- | --- |
| `defaults.artifact_dir: ""` | Uses `~/.roundfix/artifacts/<repo-id>` |
| `worktree.copy: []` | Copies no ignored files into Run or Task Worktrees |
| `worktree.bootstrap: ""` | Disables Worktree Bootstrap |
| `watch.push_remote: ""` and `watch.push_branch: ""` | Uses the upstream remote and branch detected by Preflight Validation |
| `notify.command: ""` | Uses the native desktop notifier when available |
| `profiles.<category>.*.reasoning_effort: ""` | Lets the model manage reasoning effort |

Do not use a bare YAML value such as `command:` to mean an empty string. Use
the explicit value shown above or omit the key to inherit it.

Setting `verification.repository_at_settlement: false` turns off the repository
Verification appended at settlement for every graph and also turns off the
Integrated Repository Verification. Declared Task commands, entry
preconditions, and the QA gate keep their existing Verification. A repository
without the built-in `make verify` target must configure `defaults.verification`
or turn this key off.

`verification.tools` lists additional tools Doctor checks on `PATH` without
running them, such as tools used inside a Makefile. It defaults to `[]` and is
accepted in both User and Project Config; a Project Config list replaces the
User Config list, including an explicit empty list. Each entry must be a bare
executable name matching `^[A-Za-z0-9][A-Za-z0-9._+-]*$`, for example `go` or
`gofmt`. Paths, arguments, empty names and duplicate entries are config errors
naming `verification.tools`. Doctor also checks the tools named at the start
of the effective Verification, bootstrap and regeneration commands and the
Setup Manifest's Verification decisions.

### Format Command

`verification.format` is the optional Project Config Format Command for QA
reports. Its built-in default is the empty string, so nothing runs when the
key is omitted or empty. Project Config replaces the User Config value for the
same key; it does not append to it. The command runs from the Run Worktree
root, and Roundfix appends each selected file as its own argument after the
configured command.

The Format Command covers every QA Report the Daemon commits, the Precondition
Refusal report included; without `verification.format`, the Daemon commits its
reports as written, and a repository whose Verification checks the formatting
of `qa/` files configures it.

The Daemon runs the command at two points: after the mechanical stage and
before the repository Verification precondition when it has imported a prior
pass, and immediately before the QA Report commit over the files that commit
stages. Only regular files under the Spec's `qa/` directory are selected.
Task files and other Spec artifacts are outside this scope. Each run has a
five-minute cap. If the command fails, cannot start, times out, or changes the
QA verdict, Roundfix restores every selected file's original bytes and lets
the step continue with the unformatted bytes. A failed or reverted run writes
one stderr diagnostic beginning with `roundfix: QA format`, naming its stage,
outcome, and reason.

The command receives file arguments, so configure a formatter that accepts
them. Examples include `gofmt -w`, `prettier --write --ignore-unknown`, and
`dprint fmt`. A formatter that rejects unknown file types needs its own ignore
option, such as Prettier's `--ignore-unknown`. This documents `_techspec.md` →
API Contract 1 and API Contract 2.

## Authoring models

Project Config can declare the model and reasoning effort of each authoring
phase for Claude Code under `skills.authoring.claude`. Every key is optional;
without a declaration, installation writes the shipped bundle unchanged.

The block below is the Recommended Authoring Declaration that Doctor and the
Update Check print. Roundfix applies no model name by itself.

```yaml
skills:
  authoring:
    claude:
      idea:
        model: fable
        reasoning_effort: high
        fallback:
          model: opus
          reasoning_effort: high
      prd:
        model: fable
        reasoning_effort: high
        fallback:
          model: opus
          reasoning_effort: high
      techspec:
        model: fable
        reasoning_effort: high
        fallback:
          model: opus
          reasoning_effort: high
      tasks:
        model: opus
        reasoning_effort: high
        fallback:
          model: sonnet
          reasoning_effort: high
      research:
        model: sonnet
        reasoning_effort: medium
        tools: [WebSearch, WebFetch]
      reader:
        model: haiku
        reasoning_effort: low
```

The reader entry declares only a model and reasoning effort. It generates a Reader Subagent with Read, Grep and Glob to summarize named files; fallback and tools keys are refused.

The block gives the Research Subagent the built-in web tools `WebSearch` and
`WebFetch` and no MCP tool, because MCP tool names differ from one machine to
another. A repository may add MCP tools that read to `research.tools`, or write
`tools: []` to keep the Research Subagent off the network. A research entry
without a `tools` key makes Doctor and the Update Check name the recommended
tools; neither writes the file.

If the file already holds `skills:`, take the lines under it and merge them
there.

`skills` accepts only `authoring`, which accepts only the harness `claude`.
That harness accepts `idea`, `prd`, `techspec`, `tasks` and `research`.
Each phase accepts `model`, `reasoning_effort` and `fallback`; `research`
accepts `model`, `reasoning_effort` and `tools`, but refuses `fallback`. The
`skills`, `authoring`, `claude` and entry nodes must be mappings.
An empty `authoring` or `claude` mapping declares nothing; a phase entry must
set a model, an effort or both, and a research entry must set a model, an
effort or at least one tool.

A model must be a string matching
`^[A-Za-z0-9][A-Za-z0-9._:/@\[\]-]{0,199}$`: one to 200 characters,
starting with a letter or digit, with no spaces. It is never checked against
a list of model names. `reasoning_effort` must be a string: `low`, `medium`,
`high`, `xhigh` or `max`. Unknown keys and invalid values stop configuration
loading with a message naming the key or value.

Each Authoring Phase may declare `fallback`, a mapping with a required `model`
and optional `reasoning_effort`, using the same model pattern and effort values
as the entry. Its model is a name the harness accepts when a subagent is
started, an alias in Claude Code. The entry must declare its own model, and
a fallback must name another model, compared ignoring letter case. A fallback
cannot declare another fallback. Installation ignores it: adding a fallback
changes neither the Declared Skill Header nor the generated subagent files.
A Roundfix older than the release that introduces `fallback` refuses a
Project Config that holds it; upgrade every machine before declaring it.

`research.tools` must be a list of strings with no duplicate. Each name must
be `WebSearch`, `WebFetch` or match `^mcp__[A-Za-z0-9_.*-]+$`. The Research
Subagent always receives `Read, Grep, Glob` first, followed by those names in
declared order; it cannot receive `Bash`, `Write`, `Edit`, `NotebookEdit`,
`PowerShell` or `Agent`. List only MCP tools that read: Roundfix cannot tell
whether an MCP tool writes, and web and MCP tools can send out what they read.

The whole `skills` section in User Config is ignored before validation, with
one warning:

```text
config: skills in User Config is ignored; set skills in Project Config
```

[`roundfix skills install --target project`](commands/skills.md) and the
skills stage of [`roundfix baseline update`](commands/baseline.md) write each
declared phase's `model` and `effort` into its installed `SKILL.md` under
`.agents/skills/`, and generate `.claude/agents/roundfix-<phase>-author.md`.
The `research` entry generates `.claude/agents/roundfix-researcher.md`.
Generated files carry the marker
`<!-- roundfix:generated skills.authoring.claude.<key> -->` as their first
non-blank body line; installation refuses a file it did not generate at any
of the five names before writing anything, and removes only its own files
whose entries are gone. Commit the headers and generated files with the
installed skills; a user-level target or `--dir` receives neither.

A repository that holds `skills/<skill>/SKILL.md` for a declared authoring
skill receives no Declared Skill Header for it. Installation writes the
shipped skill and still generates every declared subagent. The rule is read
from the tree; no configuration key turns it on. A Roundfix older than the
release that introduced the rule writes the header into such a skill, so
upgrade it before installing there.

The section needs the Roundfix release that introduced it. An older binary refuses every command that loads configuration with `field skills not found in type config.configOverlay`, and its `roundfix skills install` writes the skills without the header; run `roundfix upgrade` there. Once a Baseline change applied by a newer release has recorded its version in the Setup Manifest, an older binary names both versions and `roundfix upgrade` instead. Claude Code applies the header only to a skill the user types, never in auto mode with a model that mode does not support, and a managed setting that forces one subagent model or an allowlist that excludes the declared one overrides the generated subagents. The external skills CLI's `skills update` can replace an installed skill and its header; the checks then name `roundfix skills install --target project`.

## Task and Verification capacities

Task Capacity and Verification Capacity are independent, config-only limits
for one Implement Run. Use the built-in Task Capacity `2` and Verification
Capacity `1` when two implementation-ready Tasks can overlap but the
repository gate must run sequentially:

```yaml
worktree:
  concurrency: 2

verification:
  concurrency: 1
```

`worktree.concurrency` limits concurrent Task Worktree lifecycles, including
Agent work. `verification.concurrency` limits concurrent Task Verification
attempts inside that Run. The built-in values are `2` and `1`, respectively;
User Config overrides each built-in value, and Project Config overrides the
User Config value for the same key. Neither capacity has a command-line flag.

Both values must be positive integers. Zero, negative, fractional, and
otherwise invalid values fail strict configuration validation before the Run
is created. Omitting `verification.concurrency` uses `1`; it never inherits
`worktree.concurrency`.

Verification Capacity is not a machine-wide lock. The Machine Verification
Capacity below bounds Verifications across repositories. The Run's own
Verification Capacity does not coordinate other Roundfix Runs, CI jobs,
manually started commands, or other processes.
Projects must still choose a safe Task Capacity for Worktree Bootstrap, Agent
work, and resources used outside Daemon Verification.

## Active Implement Run ceiling

`runs.max_active` limits Active Implement Runs across every repository in the
Run Database. The built-in value is `3`; set it in User Config to the measured
capacity of the machine:

```yaml
runs:
  max_active: 3
  slot_wait: 2h
```

When the number of Active Implement Runs reaches the ceiling, `implement`
refuses before creating another Run and lists each holding Run's id,
repository, and Spec. Set `max_active: 0` to disable the bound. Negative values
fail configuration validation. Only User Config can set this machine-wide
ceiling. A `runs.max_active` value in Project Config is ignored with a warning,
so a repository cannot raise or disable the user's limit.

`runs.slot_wait` is a Go duration, default `2h`. When the ceiling is the only
refusal, the Delivery Queue waits for a Run slot until that duration expires
or the queue deadline arrives, whichever comes first. Set `slot_wait: 0` to
park at once. Only the Delivery Queue waits; `roundfix implement` itself still
refuses at the ceiling. Negative or invalid durations fail configuration
validation.

Only User Config can set `runs.slot_wait`. A Project Config value is ignored
with this warning:
`config: runs.slot_wait in Project Config is ignored; set runs.slot_wait in User Config`.
An older Roundfix binary refuses a User Config that sets `runs.slot_wait` as
an unknown key; the default needs no setting.

## Machine Verification Capacity

`runs.max_verifying` limits Verifications across every repository sharing the
Roundfix Home on one machine. It is an integer, defaults to `1`, and `0`
disables the bound. Negative or non-integer values fail configuration
validation. Set it only in User Config at `~/.roundfix/config.yml`:

```yaml
runs:
  max_verifying: 1
```

After the update every machine verifies one repository at a time; set
`runs.max_verifying` to a higher number, or to `0`, to change that.
`roundfix init --scope user` and `roundfix setup` write the default into the
User Config they create. A Project Config value is ignored with this warning:

```text
config: runs.max_verifying in Project Config is ignored; set runs.max_verifying in User Config
```

Every Verification attempt the Daemon starts takes the Run's own Verification
Capacity first, then one machine unit, and releases the machine unit first:
the pre-work probe, the repository precondition, each Task attempt with the
repository Verification appended at settlement, the exclusive retry after exit
`75`, the Integrated Repository Verification and the QA Task's repository
Verification the Daemon runs before the QA Agent. The exclusive retry takes
the Run's whole capacity and exactly one machine unit. The Delivery Queue's
repository gate takes one unit for its repository Verification.

Nothing a process runs inside an Agent session is gated: the QA Agent's own
suites and an Agent's focused tests run whenever the Agent runs them.
`roundfix spec check --run-verification`, `roundfix settle`, the item binary
build and the derived-file regeneration of the queue, Worktree Bootstrap,
and the Verification of review Runs (`fetch`, `resolve`, `watch`) are not gated.

Waiters take a unit in arrival order. A cancelled or stopped wait removes its
entry. A dead holder's unit is reclaimed only when its owner PID is absent or
its readable start identity differs from the recorded identity. An unreadable,
foreign or empty identity counts as present; elapsed time never frees a unit.
A holder that is still alive keeps its unit however long it runs; stop its Run with `roundfix stop` to free it.

While a Verification waits for the Machine Verification Capacity, its Run's `budget.max_run_duration` does not run.
Overlapping waits pause the budget until the last wait ends. Each wait journals
and prints its step and holders. The capacity is per Roundfix Home: processes
using another Home do not share its entries. A changed value applies to
processes started after the configuration change. An older Roundfix binary
takes no machine unit and refuses a User Config that names this key.

## Allowed Runtimes

Set `runs.allowed_runtimes: [codex]` in User Config to restrict every resolved
profile to the listed runtimes. An absent or empty list allows every runtime.
Unknown names and duplicates are refused. Disallowed preferred selections are
replaced by the first allowed fallback; disallowed fallbacks are removed.

`config: runs.allowed_runtimes in Project Config is ignored; set runs.allowed_runtimes in User Config`
is emitted once per load on standard error for a Project Config value.
If a category has no allowed selection, resolution fails before a Run with
`profile <category> has no selection whose runtime runs.allowed_runtimes allows (<comma-separated list>)`.

## Verification Core Budget

Roundfix gives every Verification and every Agent Session of an Implement Run, and the repository gate of a Delivery Queue, a Verification Core Budget: half of the logical CPUs, at least 1, divided by `runs.max_verifying`, or by `runs.max_active` while `runs.max_verifying` is `0`, and never below 1.
It sets `GOMAXPROCS` and `ROUNDFIX_VERIFICATION_CORES` to that number.
A `GOMAXPROCS` that holds a positive whole number in the environment of the process that starts the Run or the queue takes its place.

Integer division rounds down. On twelve logical CPUs, the default capacity of
`1` gives each Verification six cores; `runs.max_verifying: 2` gives three.
With both capacities at `0`, the share stays undivided. An explicit value must
contain only ASCII digits and name a number from `1` to `2147483647`; empty,
signed, zero, non-numeric or larger values are ignored. An inherited
`ROUNDFIX_VERIFICATION_CORES` never selects the budget. Roundfix computes the
budget once from the loaded User Config and process environment when the Run
or queue gate starts; it adds no configuration key and stores nothing.

The budget reaches the pre-work probe, repository precondition, every Task
attempt and retry, settlement Verification, Integrated Repository Verification
and QA repository Verification, plus every Agent Session of that Implement
Run. The queue's repository Verification receives it too. Agent commands inherit the budget even
though the Machine Verification Capacity does not gate them. Go reads
`GOMAXPROCS` without a repository change.

A test runner that reads neither variable keeps its own parallelism; changing its configuration is a tooling change your repository authorizes.
After that authorization, a Vitest configuration can opt in through
[`maxWorkers`](https://vitest.dev/config/maxworkers):

```ts
import { defineConfig } from 'vitest/config'

export default defineConfig({
  test: {
    maxWorkers: process.env.ROUNDFIX_VERIFICATION_CORES
      ? Number(process.env.ROUNDFIX_VERIFICATION_CORES)
      : undefined,
  },
})
```

Roundfix adds no budget to `roundfix spec check --run-verification`,
`roundfix settle`, the queue's item binary build or derived-file regeneration,
Worktree Bootstrap, review Runs (`fetch`, `resolve`, `watch`) or commands run
by hand. It does not set CPU affinity, scheduling priority or container CPU
quotas, and cannot constrain child processes that ignore both variables.
The Baseline does not change an adopter's test-runner configuration.

## Jev monthly ceiling

`jev.monthly_ceiling_usd` is a finite number of US dollars greater than zero.
Set it only in User Config at `~/.roundfix/config.yml`; when unset, the
effective ceiling is US$5. The judge reads this ceiling:

```yaml
jev:
  monthly_ceiling_usd: 50
```

A `jev.monthly_ceiling_usd` value in Project Config is ignored with this
warning on standard error:
`config: jev.monthly_ceiling_usd in Project Config is ignored; set jev.monthly_ceiling_usd in User Config`.
An invalid User Config value fails with:
`jev.monthly_ceiling_usd must be a finite number greater than 0`.

An older Roundfix binary refuses a User Config containing this key as an
unknown key. Set it only after every Roundfix binary on the machine includes
this change.

Past `router-prompt` lines written before the retirement stay in the Judge Log
and count toward their month's ceiling.

## OpenRouter keys per stage

Each stage uses its first non-empty variable in this preference order:

- Spec judge keys: `ROUNDFIX_OPENROUTER_JUDGE_API_KEY`,
  `ROUNDFIX_OPENROUTER_API_KEY`, then `ROUNDFIX_TYPESAFE_API_KEY` for TypeSafe
  directly.
- Open-model implementation keys through OpenCode:
  `ROUNDFIX_OPENROUTER_IMPLEMENT_API_KEY`, then `ROUNDFIX_OPENROUTER_API_KEY`.

Both stages fall back to the shared `ROUNDFIX_OPENROUTER_API_KEY` when their
stage key is unset. With only the shared key set, both stages bill to it as
before; separate stage keys let OpenRouter's activity export distinguish
their costs. The generic `OPENROUTER_API_KEY` is never read.

`roundfix doctor` lists both stages' variables by name as `set` or `not set`
in that order. The Judge Log and each implementation spend record carry
`key_variable`, the name of the variable used, never its value. Each stage
keeps its own ceiling whichever key it reads: `jev.monthly_ceiling_usd` for
the judge and `openrouter.implement_monthly_ceiling_usd` for implementation.
A key's own OpenRouter limit remains the hard stop on that key.

## Light implementation tier

A Task is `light` when its `complexity` is `low`, its `type` is not `qa`, and
none of the files it declares to create, change, or delete is a Governed Path.
Every other Task, every QA gate, and every review Batch remains `standard`. A
one-Run Agent Selection override turns the light tier off for that Run.

Light Tasks try the configured OpenRouter models on the `opencode` runtime in
order, with no reasoning effort and no warm-up prompt. The default is
`deepseek/deepseek-v4.1-flash`. If those candidates cannot start, the Task
uses its category's Preferred Selection and Fallback Chain. The light model
list is a User Config value; an empty list turns the tier off, a model must be
`<author>/<slug>`, and the subscription rule refuses models that could reach
OpenAI or Anthropic through OpenRouter.

The light session reads its key through Roundfix's key helper, preferring
`ROUNDFIX_OPENROUTER_IMPLEMENT_API_KEY` and falling back to
`ROUNDFIX_OPENROUTER_API_KEY`. It reads the key under
`ROUNDFIX_OPENROUTER_IMPLEMENT_API_KEY`, never receives the Judge Key
Variables, and Roundfix removes the generic `OPENROUTER_API_KEY`. No Agent
Session and no Verification command receives the Judge Key Variables. Every
light Task's prompt, the files its agent reads,
and its Verification diagnostics reach OpenRouter and the selected model's
provider. Without the named key, the light tier is skipped and the category
profile runs instead.

`openrouter.implement_monthly_ceiling_usd` is a finite User Config number
greater than zero and defaults to US$10. `openrouter.light_models` defaults to
`[deepseek/deepseek-v4.1-flash]`; both keys are ignored with a warning when
placed in Project Config. Before each light Task, Roundfix sums the current
month's Light Spend Log. A reached ceiling or unreadable log skips the light
tier and uses the category profile.

When `defaults.agent_full_access` or `--agent-full-access` requests full access
and no light runtime offers a full-access mode, as OpenCode offers none, the
light tier is skipped before any other check with the reason code
`access_mode_unavailable`, and the Task runs on its category profile with the
same access request. A light session refused for any other reason before Agent
work, such as a failed setup or a prompt that fails before any Agent output,
yields: Roundfix prints `roundfix: warning: light tier yielded for Task <id>
before Agent work: <cause>; it runs on its <category> profile`, publishes the
Task event phase `light_tier_yielded`, and opens the category's Preferred
Selection without trying the remaining light models. `roundfix doctor` warns
about the first case on its `light-tier:` line ([ADR-0314](../adr/0314-a-light-tier-that-cannot-serve-the-run-yields-to-the-category-profile.md)).

The Light Spend Log is one JSONL file per UTC month at
`<home>/.roundfix/openrouter/implement/<YYYY-MM>.jsonl`. Each line records
`schema`, `time`, `repository`, `run_id`, `spec`, `task`, `session`, `model`,
`cost_usd`, `cost_source` (`opencode` or `unreported`), and `key_variable`, the
selected variable's name. It contains no key value, prompt, or diagnostic.
A skipped Task prints
`roundfix: warning: light tier skipped for Task` and names one of the four
reasons: the light runtime offers no mode for the requested access policy, the
key variable is not set, the Light Spend Log could not be read, or this month's
light spend reached the ceiling.

## Context-Driven Baseline state

User Config and Project Config are operational Roundfix state. They do not
select, version, or authorize a Context-Driven Baseline. The
`setup-context-driven` workflow stores its Setup Manifest and resolved setup
decisions in `docs/agents/setup-context.json`; structured setup and Baseline
Readoption answers use a separate
`setup-context-driven/decisions/0.0.1` decision file supplied with
`--decision-file`.

The `0.0.1` reset does not recreate, migrate, or renumber User Config, Project
Config, Runs, or Run Database state. See
[CONTEXT-driven development](context-driven-development.md#configure-or-audit-the-baseline)
for the audit, decision, preview, apply, formatter, Verification, audit, and
reapply workflow.

## Agent harness permission files

No Project Config key records the Flow Command List: the Harness Permission File itself is the record, and `roundfix permissions` shows or applies it.

Each Harness Permission File is a Governed Path, so a Task that changes one needs a grant that names it.

## Full example

```yaml
defaults:
  # false keeps each ACP Runtime's normal sandbox or permission mode.
  agent_full_access: false
  # Verification command for review Batches; Spec Tasks use their task file commands.
  verification: make verify
  # Empty uses Roundfix Home artifacts/<repo-id>; set a path to override.
  artifact_dir: ""
  auto_commit: true

profiles:
  general:
    preferred:
      runtime: codex
      model: gpt-6.2-sol
      reasoning_effort: "high"
    fallbacks:
      - runtime: claude
        model: opus
        reasoning_effort: "high"
  backend:
    preferred:
      runtime: codex
      model: gpt-6.2-sol
      reasoning_effort: "high"
    fallbacks:
      - runtime: claude
        model: opus
        reasoning_effort: "high"
  frontend:
    preferred:
      runtime: claude
      model: opus
      reasoning_effort: "high"
    fallbacks:
      - runtime: codex
        model: gpt-6.2-sol
        reasoning_effort: "xhigh"
  qa:
    preferred:
      runtime: codex
      model: gpt-6.2-sol
      reasoning_effort: "high"
    fallbacks:
      - runtime: claude
        model: opus
        reasoning_effort: "high"
  review:
    preferred:
      runtime: codex
      model: gpt-6.2-sol
      reasoning_effort: "low"
    fallbacks:
      - runtime: codex
        model: gpt-6.1-sol
        reasoning_effort: "high"

# Legacy PR-feedback Review Source, read only by fetch, watch and resolve; it never selects or requests a pre-PR reviewer.
review_source:
  name: coderabbit
  # false excludes CodeRabbit findings whose severity is nitpick.
  include_nitpicks: false

watch:
  until_clean: true
  max_rounds: 6
  poll_interval: 30s
  review_timeout: 30m
  quiet_period: 30s
  # How long watch polls for the Review Source check on the pushed HEAD
  # before ending CleanUnverified instead of Clean.
  check_grace_period: 5m
  # Final Push uses the detected upstream when both values are empty.
  auto_push: true
  push_remote: ""
  push_branch: ""

implement:
  auto_push: false

notify:
  # Send one notification when resolve, watch, or implement reaches a terminal outcome.
  enabled: true
  # Empty uses the native desktop notifier when available.
  command: ""

specs:
  # Directory holding Spec folders; relative values resolve against the repo root.
  root: "docs/specs"

runs:
  # Maximum Active Implement Runs across repositories; 0 disables the bound.
  max_active: 3

worktree:
  # Parent directory; Roundfix always appends <repo-slug>/<run-id>[.<task_id>].
  location: "~/.roundfix/worktrees"
  # Maximum concurrent Task Worktrees for spec Runs; 1 keeps sequential behavior.
  concurrency: 2
  # Repository-relative untracked files copied into each new Run or Task Worktree.
  # List only files that are already gitignored.
  # Empty copies no files.
  copy: []
  # Rebuildable directories Doctor reports and GC removes from ended worktrees.
  caches: []
  # Command run in each new worktree after copy and before Agent work; empty disables it.
  bootstrap: ""
  # Maximum time before the bootstrap command fails the owning Run or Task.
  bootstrap_timeout: 10m

Roundfix refuses a `worktree.location` inside the current Git root. The refusal
names both paths: `worktree.location must not be inside the repository tree:
"<location>" is inside the Git root "<root>" (found "<root>/.git")`. Only a `.git` entry that Git accepts marks a Git root: a directory with a valid `HEAD` and `objects` and `refs` directories, or a file that starts with `gitdir:`. Any other `.git`, such as a directory that holds only `gk` and `info`, is skipped as Git skips it. Read-Only Run Commands only warn
with `roundfix: warning: <refusal>; commands that create a Run Worktree refuse
it`; commands that create a Run Worktree still refuse the location.

verification:
  # Maximum concurrent Task Verification attempts within one Implement Run.
  concurrency: 1
  # Optional command that formats regular files under a Spec's qa/ directory.
  format: ""
  # Tools Doctor checks on PATH without running them.
  tools: [go, gofmt, git, make]
  # Append repository Verification when a non-QA Task of a gated graph settles.
  repository_at_settlement: true

store:
  # Terminal Run journals older than this duration are eligible for pruning; 0 keeps everything.
  journal_retention: 336h
  # Whole-Run retention, User Config only; accepts 7, 15 or 30 days.
  run_retention_days: 30

logs:
  # false keeps Agent payloads only in the lossless Run Event Journal.
  agent: false

budget:
  enabled: true
  # budget.max_run_duration bounds how long a Run may run; the Run Window bounds when one may start.
  # An Implement Run's allowance renews at each Task settlement.
  max_run_duration: 2h

resolve:
  batch_size: 3
```

## Key reference

The defaults below apply when neither User Config nor Project Config sets the
key. Duration values use Go duration syntax such as `30s`, `10m`, and `2h`.

### General settings

| Key | Built-in default | Effect |
| --- | --- | --- |
| `defaults.agent_full_access` | `false` | Keeps the ACP Runtime's normal sandbox or permission mode. `true` requests the full-access mode the Agent Session advertises before Agent work. |
| `defaults.verification` | `make verify` | Verification command for review Batches. Spec Tasks use the commands in each task file. |
| `defaults.artifact_dir` | `""` | Uses `~/.roundfix/artifacts/<repo-id>`. An absolute or repository-relative value overrides it. |
| `defaults.profile_proof_setup_timeout` | `30s` | Bounds each disposable profile proof setup. A Go duration greater than zero and at most 10m; accepted in User and Project Config, with Project Config winning. |
| `defaults.auto_commit` | `true` | Enables Daemon-owned review commits. `watch.auto_push: true` requires it. |
| `specs.root` | `docs/specs` | Locates active and archived Specs. Relative paths resolve from the repository root. |
| `update.mode` | `notify` | Selects what a session does with the report of `roundfix update check`: `notify` reports a newer release and this repository's Baseline plan and applies nothing; `auto` asks the session to apply them through the Roundfix skill's `--update` mode before its first task. Accepted in User and Project Config, with Project Config winning. |

### Review and Run settings

| Key | Built-in default | Effect |
| --- | --- | --- |
| `pre_pr_review.provider` | `codex` | Selects the independent reviewer for a candidate before a Pull Request exists. Supported values are `codex`, `claude`, `coderabbit`, and `none`. Project Config takes precedence over User Config, which takes precedence over this built-in default; an absent key inherits and never means `none`. Declaring a provider invokes nothing by itself; `roundfix review` runs the selected policy over the current candidate. Publication and merge gating remain separate. |
| `pre_pr_review.omit_paths` | `[]` | Leaves matching files out of the pre-PR review, recorded as `omit-path`. Accepts clean repository-relative files, directories ending in `/`, and whole-path Go `path.Match` patterns. Project Config replaces the User Config list; `[]` clears it. The review reads only Project Config at its base commit, so an item sees a new value once its merge base includes it. |
| `pre_pr_review.data_paths` | `[]` | Reviews matching authored data files apart from the code diff, in Data Review Segments, recorded as `data-path`. Accepts the same paths as `pre_pr_review.omit_paths`; Project Config replaces the User Config list; `[]` clears it. The review reads only Project Config at its base commit, and an omission reason wins over it. |
| `review_source.name` | `coderabbit` | Selects the legacy PR-feedback Review Source, read only by `fetch`, `watch`, and `resolve`; it never selects or requests a pre-PR reviewer. CodeRabbit is the only supported value. |
| `review_source.include_nitpicks` | `false` | Excludes CodeRabbit findings whose severity is `nitpick`. Set `true` to include them. |
| `watch.until_clean` | `true` | Continues the watch cycle until its clean-outcome contract or another bound ends the Run. |
| `watch.max_rounds` | `6` | Limits the number of review Rounds in one watch Run. |
| `watch.poll_interval` | `30s` | Sets the delay between Review Source polls. |
| `watch.review_timeout` | `30m` | Bounds the review wait across the watch Run. |
| `watch.check_grace_period` | `5m` | Bounds the final wait for Review Source evidence on the pushed head. |
| `watch.quiet_period` | `30s` | Requires this quiet interval before Roundfix fetches a settled review. |
| `watch.auto_push` | `true` | Runs Final Push after no Unresolved Review Issues remain. |
| `watch.push_remote` | `""` | Uses the upstream remote detected by Preflight Validation. A value that starts with `-` is refused, because Roundfix passes it to `git fetch` as a remote. |
| `watch.push_branch` | `""` | Uses the upstream branch detected by Preflight Validation. |
| `implement.auto_push` | `false` | Leaves a Clean Spec Run local. `true` pushes its upstream branch but never opens a pull request. |
| `runs.max_active` | `3` | Limits Active Implement Runs across every repository in the Run Database. Only User Config can set it; Project Config is ignored with a warning. `0` disables the bound. |
| `runs.allowed_runtimes` | `[]` | Allowed ACP Runtime names for every resolved profile. User Config only; empty allows all. |
| `runs.slot_wait` | `2h` | How long the Delivery Queue waits for a Run slot, capped by the queue deadline. Go duration; `0` parks at once. User Config only; Project Config is ignored with a warning. |
| `delivery.check_timeout` | `60m` | Bounds each Delivery Queue Check Wait for current-head checks. Go duration greater than 0 and at most 24h. User Config only; Project Config is ignored with a warning. |
| `delivery.review_concurrency` | `2` | Sets the Review Capacity: how many Delivery Queue items the Queue Owner reviews at once, beside the one item it advances through every other stage. An integer of at least `1`. User Config only; Project Config is ignored with a warning. |
| `jev.monthly_ceiling_usd` | `5` | Sets the shared monthly Jev ceiling in User Config, in US dollars. Project Config is ignored with a warning. |
| `openrouter.light_models` | `[deepseek/deepseek-v4.1-flash]` | User Config list of `<author>/<slug>` OpenRouter models for light Tasks. An empty list turns the tier off; subscription-rule refusals fail validation. Project Config is ignored with a warning. |
| `openrouter.implement_monthly_ceiling_usd` | `10` | Finite positive User Config ceiling in US dollars for light implementation spend. Project Config is ignored with a warning. |
| `notify.enabled` | `true` | Sends one terminal outcome notification for `resolve`, `watch`, and `implement`. |
| `notify.command` | `""` | Uses the native desktop notifier. A non-empty shell command replaces it. |
| `budget.enabled` | `true` | Enforces the configured Run duration budget. |
| `budget.max_run_duration` | `2h` | Sets one Run Budget allowance. An Implement Run's allowance renews at each Task settlement; the Run Window bounds when a Run may start. |
| `resolve.batch_size` | `3` | Limits how many Review Issues one Agent Batch receives. |

### Worktree, log, and retention settings

| Key | Built-in default | Effect |
| --- | --- | --- |
| `worktree.location` | `~/.roundfix/worktrees` | Sets the parent directory for Run and Task Worktrees. |
| `worktree.concurrency` | `2` | Limits concurrent Task Worktrees. `1` keeps Task execution sequential. |
| `verification.concurrency` | `1` | Limits concurrent Task Verification attempts within one Implement Run, independently from Task Capacity. |
| `verification.format` | `""` | Optional Format Command for regular files under a Spec's `qa/` directory at the imported-pass and QA Report commit boundaries; Project Config replaces User Config. |
| `verification.tools` | `[]` | Declares tools Doctor must find on `PATH` without executing them. Project Config replaces the User Config list. |
| `verification.repository_at_settlement` | `true` | Appends `defaults.verification` after declared Verification for every non-QA Task and enables the Integrated Repository Verification for a Run without a QA gate. `false` turns off both settlement checks. |
| `worktree.caches` | `[]` | Declares rebuildable directories of ended worktrees for Doctor and GC. |
| `worktree.shared_caches` | `[]` | Declares shared build caches for GC, each Implement Run start and the queue's repository gate to trim above their size limits. |
| `worktree.copy` | `[]` | Copies no ignored files. Entries must be repository-relative and already ignored by Git. |
| `worktree.bootstrap` | `""` | Disables Worktree Bootstrap. A non-empty command runs after copy and before Agent work. |
| `worktree.bootstrap_timeout` | `10m` | Bounds each Worktree Bootstrap command. |
| `logs.agent` | `false` | Writes no per-Batch Agent log files; the Run Event Journal remains lossless. |
| `store.journal_retention` | `336h` | Keeps terminal Run journals and Run artifacts for 14 days. `0` disables journal pruning. |
| `store.run_retention_days` | `30` | Removes terminal Runs older than 7, 15 or 30 days. User Config only; a Project Config value is ignored with a warning. |

## Agent selection profiles

Roundfix owns Agent Selection Profiles in Project Config, User Config, and
built-ins. Each profile is one atomic object: a complete Preferred Selection
plus a non-empty ordered Fallback Chain. Project Config replaces User Config,
User Config replaces built-ins, and no tuple field or fallback entry merges
across scopes.

### Profile proof setup deadline

`defaults.profile_proof_setup_timeout` bounds each attempt's setup and the
close of its disposable Agent Session. It defaults to `30s` and accepts a Go duration
greater than zero and at most 10m in User Config or Project Config, with
Project Config winning.

Every profile-readiness consumer passes it: `profiles validate`, operational
Preflight, pre-PR review, Doctor, Setup, `profiles configure` and `profiles check --apply`.
`profiles configure` and `profiles check --apply` read the key from User Config
and Project Config before they prove, with Project Config winning, even when
another key of those files would stop loading, and an invalid value refuses
the command before any proof.
Every configured tuple is still proven. The value reaches each attempt's setup and
close context; when a setup deadline expires, Roundfix stops the acpx command
and closes the disposable Session. A setup timeout names its step as
`profile proof step "<step>"`. If setup passes but close fails, the proof still
passes with a warning and an Unclosed Proof Session record under
`~/.roundfix/unclosed-proof-sessions/`; the first proof of a later command
closes that record. The Fallback Chain probe keeps the built-in setup deadline,
and Run sessions and sealed prompts keep their cleanup deadlines.

A timed-out attempt is retried after 5 seconds and again after 10 seconds. If
all three attempts time out, the proof is classified `temporary`; adjust
`defaults.profile_proof_setup_timeout` when a slow machine needs more setup
time.

### OpenAI and Anthropic subscription rule

OpenAI and Anthropic models run only through the codex and claude
subscriptions. For `opencode` and `opencode-custom`, Roundfix refuses the
retired `roundfix-openrouter` provider, and under the `openrouter` provider it
refuses authors `openai` and `anthropic`, router authors `openrouter` and
`typesafe`, and `@` presets. The refusal holds in every scope, including
`roundfix profiles configure`.

The configuration refusal for an OpenRouter selection is:
`<field> "<model>" can reach OpenAI or Anthropic models through OpenRouter; OpenAI and Anthropic models run only through the codex and claude subscriptions`.
At the runner boundary, the refusal reason is `subscription_only`. Other
OpenRouter models stay selectable through OpenCode.

### Access policy readiness

When `defaults.agent_full_access: true`, profile readiness applies the
requested full-access mode during the disposable proof for the Preferred
Selection and every Fallback Selection. Roundfix checks the Agent Session's
`mode` config option and selects the first advertised candidate in this order:
`agent-full-access`, `full-access` and `bypassPermissions`, according to the
runtime's candidate list. If no candidate is advertised, the proof records the
degraded policy `full-access (degraded: no advertised mode grants full access;
advertised modes: <values>)`, publishes the status
`full_access_mode_not_advertised`, and lets the Run continue. The remedy is to
disable full access or select a runtime that advertises a full-access mode.

When full access is not requested, readiness keeps the runtime's normal access
policy and performs no additional access-mode proof.

Required profiles are `general`, `backend`, `frontend`, `qa`, and `review`.
Optional Task Type profiles `data`, `infra`, `docs`, `test`, and `chore`
inherit the effective `general` profile when absent. `roundfix profiles show`
labels that inherited effective profile source instead of duplicating stored
config; its Recommended Profile remains specific to the requested category.

Built-in required profiles use these official identifiers:

- `general`, `backend`, and `qa`: preferred
  `codex / gpt-6.2-sol / high`, fallback `claude / opus / high`.
- `frontend`: preferred `claude / opus / high`, fallback
  `codex / gpt-6.2-sol / xhigh`.
- `review`: preferred `codex / gpt-6.2-sol / low`, fallback
  `codex / gpt-6.1-sol / high`.

The snapshot recommends `codex / gpt-6.2-sol / high` with `claude / opus / high`
for `data`, `infra`, and `test`, and `codex / gpt-6.1-terra / high` with
`claude / sonnet / high` for `docs` and `chore`. Review retains its 2026-11-17
selections until the follow-up Spec applies the maintainer’s measurement choice.

The Model Catalog recognizes `gpt-6.2-sol`, `gpt-6.2-astra`,
`gpt-6.1-sol`, `gpt-6-astra`,
`gpt-6.1-terra`, `gpt-6-sol`, `gpt-6-luna`, `gpt-5.6-sol`, `gpt-5.6-terra`,
and `gpt-5.6-luna` as official Codex identifiers, plus `opus`, `sonnet`,
`fable`, `haiku`, and `default` as Claude
identifiers. Those are the values the
Claude adapter advertises, with the bracketed context suffix removed as the
capability parser removes it — the adapter advertises Opus 5.5 as `opus[1m]`.
Identifier validity does not prove operational availability. Recommendations are advisory
profiles only; the effective adapter in each environment must complete Exact
Agent Selection Proof before Roundfix can use a tuple. This exact proof is the
operational readiness authority. Custom model strings remain accepted verbatim
for forward-compatible proof and are never added to an allowlist. The dated
Recommended Profile supplies each required built-in Preferred Selection and
Fallback Chain; User Config and Project Config can replace them.

When an adapter advertises an independent reasoning control, Roundfix treats
every advertised Agent Model identifier as opaque. A bracketed identifier such
as `opus[1m]` is selectable exactly as printed, and its canonical prefix
`opus` remains selectable with a separate reasoning effort. The `[1m]` suffix
is a context-window annotation, not a reasoning effort. See
[ADR-0079](../adr/0079-independent-reasoning-controls-make-model-identifiers-opaque.md).

For Codex, Adapter Readiness requires the official
`@agentclientprotocol/codex-acp` package at version `2.0.1` or newer. For
Claude, it requires official `@agentclientprotocol/claude-agent-acp` at
version `0.84.0` or newer. The deterministic install actions are
`npm install -g @agentclientprotocol/codex-acp@2.0.1` and
`npm install -g @agentclientprotocol/claude-agent-acp@0.84.0`.

Setup writes `npx -y @agentclientprotocol/codex-acp@2.0.1` or
`npx -y @agentclientprotocol/claude-agent-acp@0.84.0` when an explicit
override needs migration. Migration follows from failed official lineage proof
rather than from recognizing any particular superseded package, so it covers a bare
override that resolves to a differently scoped package as well as an earlier
explicit pin such as `1.1.4`. Setup and Doctor report the effective command,
the required official package, and the applicable install action.

An explicit empty `reasoning_effort: ""` means model-managed reasoning;
omitted `reasoning_effort` is invalid because the runtime would not receive a
complete tuple. Roundfix never changes an explicit `high` request to empty
reasoning when proof fails.

Manage profiles with:

```bash
roundfix profiles show --category backend
roundfix profiles show --all --json
roundfix profiles configure --scope project --file profiles.yml --dry-run --json
roundfix profiles validate --category review --json
```

`profiles configure` prepares the candidate in memory, validates it, and
proves every distinct Preferred Selection and fallback before confirmation or
write. `--dry-run` performs the same proof, leaves config bytes unchanged, and
reports `changed: false` in JSON. Proof failure, cleanup failure, declined
confirmation, or output failure preserves the target bytes. `profiles
validate` performs the same read-only Exact Agent Selection Proof over the
effective profiles, deduplicates exact tuples, and closes every disposable ACP
Session without creating a Run, worktree, prompt, credential, or
runtime-owned setting. A close failure after a passing proof is a warning, not
a proof failure.

Agent-starting commands have two supported selection forms: omit `--agent`,
`--model`, and `--reasoning-effort` to use the effective profiles, or provide
all three together for one complete one-Run override. A complete override
replaces only the Preferred Selection for each relevant category and preserves
that category's Fallback Chain. Any partial subset exits `2` before config
load, proof, Session creation, or Run mutation. An explicitly empty
`--reasoning-effort ""` counts as present. When one complete override spans
multiple Task or QA categories, text and JSON output include a cross-category
warning.

The Recommended Profile shown by `profiles show` is dated `2026-12-09`.
Each of the ten categories has a Preferred Selection and Fallback Chain with
a rationale for each selection. JSON schema `roundfix/profiles/v2` lists
these rows in order with `preferred` and `fallback` roles, the selection,
source date, and rationale. Interactive configure prints the same advisory
rows. The Recommended Profile never selects, routes, or writes configuration.

A configured Agent Selection Profile can carry a **Profile Deviation**: a
dated, reasoned record that its difference from the Recommended Profile is
deliberate for the snapshot it names. Put it after `fallbacks`:

```yaml
profiles:
  backend:
    preferred: {runtime: codex, model: gpt-5.6-sol, reasoning_effort: high}
    fallbacks:
      - {runtime: codex, model: gpt-5.5, reasoning_effort: xhigh}
    deviation:
      from: 2026-09-30
      reason: Keep the model validated for this repository
```

- `deviation` must be a mapping containing exactly `from` and `reason`; both
  are required.
- `from` must be a calendar date written `YYYY-MM-DD`, and `reason` must be a
  non-empty string after trimming.

`profiles configure` writes a deviation its fragment carries. Replacing a
profile with a fragment without a deviation removes the old record.
A Roundfix older than this release refuses a configuration that uses it.

Automatic fallback is pre-prompt only. Roundfix records and shows the fallback
notification before activating the next configured tuple. Once
`agent_work_started` is recorded, prompt, tool, verification, cancellation and
rate-limit failures keep their normal failure semantics. A Lost Rollout gets no
repair: the Task continues in a new Agent Session, using the next Fallback
Selection before the First Handoff or while a QA report is pending, and the
same selection otherwise. A Provider System Error lets the next Fallback
Selection take the Task in any Task or QA turn, a repair turn after the First
Handoff and a QA turn that already wrote a verdict included, gets no retry on
the same selection, does not count toward the Lost Rollout budget, and settles
the Task as runtime infrastructure only when the chain has no next selection.
An Agent Session owner gets at most two
Lost Rollout recoveries; the third Lost Rollout settles the Task as runtime
infrastructure.

Legacy configs with `defaults.agent` or top-level `runtimes` still load during
the compatibility window only when the same file has no `profiles` section.
Do not edit runtime-owned settings or credentials for migration; write complete
profiles with `roundfix profiles configure --scope user|project`.

Setup treats configuration as one fail-before-mutation proposal. It resolves
the effective adapters, proposes migration of stale Codex or Claude overrides,
builds User Config and Project Config bytes in memory, and proves every
generated selection before asking to write. `--yes` authorizes offered
changes; `--no-input` reports diagnosis and writes nothing. Declining an
adapter migration or any later write leaves every unauthorized target
unchanged.

The durable contract is [ADR-0140](../adr/0140-an-agent-selection-is-proven-as-the-exact-advertised-tuple.md).
Its environment evidence is preserved in the
archived Spec 0041 validation record.
Spec 0036 remains ordered after
this profile-aware Doctor readiness work so it can append Repository Skill Set
readiness without duplicating exact proof.

### Cursor runtime

`cursor` is opt-in and runs as `cursor-agent acp` through acpx. A Cursor
selection names the advertised model value verbatim, including its brackets:

```yaml
{runtime: cursor, model: "grok-4-20[thinking=true]", reasoning_effort: ""}
```

A non-empty `reasoning_effort` is refused: Cursor states effort, thinking,
context and speed inside the model value. The value states speed, so choosing
`fast=false` avoids Fast billing when Cursor offers that variant. Copy the
advertised value rather than composing one. `cursor` is not supported in the
legacy `runtimes:` section or `defaults.agent`; name it in profiles.

## Spec Root

`specs.root` is the directory holding Spec folders; default `docs/specs`.
Relative values resolve against the repository root; absolute values are used
as-is. Roundfix resolves the root once at command start and carries the
absolute path into Run and Task Worktrees, so every surface reads the same
Spec artifacts. When the resolved root is outside the repository working tree
after symlink evaluation, Spec artifacts are external and are never staged
into code-repository commits.

An absent Spec Root inside the repository reads as an empty one. A root is
absent when its resolved path has no filesystem entry and its nearest existing ancestor, after symbolic links are evaluated, lies inside
or at the evaluated repository root.
The follow-up list and status views, `spec check` and `deliver plan` without
slugs, `deliver status`, `stop` and `resume`, `history sanitize` (plan and
apply), and the history plan of `baseline update` read it as empty.
A named Spec, a dangling link, a file, an unreadable root or a missing
external root is still refused. Archive and Cancel keep removing only the
Spec folder and write no placeholder
([ADR-0348](../adr/0348-an-absent-spec-root-inside-the-repository-holds-no-spec.md)).

## Worktrees and bootstrap

Spec Runs execute in Run Worktrees; concurrently executing Tasks get sibling
Task Worktrees (`<location>/<repo-slug>/<run-id>.<task_id>`). Review Runs run
in the user's checkout and create no worktree. `worktree.location` sets only
the parent directory — the final path segments are fixed.

A new worktree starts from committed Git state: untracked files are absent
unless listed in `worktree.copy` (repository-relative, inside the repository,
and already gitignored). `worktree.bootstrap` runs once in each new worktree
after copy and before Agent work, bounded by `worktree.bootstrap_timeout`
(default `10m`); a start failure, non-zero exit, or timeout fails the owning
Run or settles the owning Task failed with
`worktree bootstrap failed: <command>: <reason>`. Dependency installation,
migrations, seeding, and caching belong in the configured command. For a
stateful monorepo with one shared database, keep execution sequential so
bootstrap runs once:

```yaml
worktree:
  concurrency: 1
  copy: [".env", "packages/backend/.env"]
  bootstrap: "bun install && bun run db:migrate && bun run db:seed"
  bootstrap_timeout: 10m
```

`worktree.concurrency: 2` (the default) can run two Verification commands at
once — with heavy gates like `make verify`, expect matching CPU and cache
load.

## Notifications

`notify.enabled` defaults to `true`. With the default empty `notify.command`,
Roundfix uses the native desktop path (`osascript` on macOS, `notify-send` on
Linux, silent no-op elsewhere). A non-empty command replaces the native path
and runs through the shell with a 30s timeout, receiving `ROUNDFIX_RUN_ID`,
`ROUNDFIX_OUTCOME`, `ROUNDFIX_KIND`, and `ROUNDFIX_TARGET`. Only `resolve`,
`watch`, and `implement` notify, once, at the terminal outcome; Detached Runs
notify from the detached child. Notification failures warn on stderr and never
change the Run outcome.

## Logs and retention

`logs.agent` defaults to `false`: no per-Batch Agent log files are written,
while the Run Event Journal still records every Agent payload losslessly. Set
it to `true` to write `<artifact-dir>/runs/<run-id>/agent/batch-<nnn>.log`
files for debugging. The Detached Run console log is always written.

`store.journal_retention` defaults to `336h` (14 days); `0` disables journal
pruning. Terminal Runs older than this inner window become eligible for journal
and run artifact pruning through `roundfix gc` and the best-effort sweep at
`implement`/`resolve`/`watch` startup. Journal Retention keeps Run rows and locks.

`store.run_retention_days` is the outer window: it defaults to `30` and accepts
only the integers `7`, `15` and `30` in User Config. A Project Config value is
ignored with a warning. `roundfix gc` removes older terminal Runs whole,
including their journal, Agent Selections, token usage and locks, then compacts
the database. Setting Journal Retention to `0` still runs Run Retention.
Run Retention keeps Active Runs, queue-referenced Runs, Runs with an existing
recorded Run Worktree, and Runs with artifacts under an unproven Artifact Root.
Review artifacts under the Spec Root stay intact. Preview the removal and its
estimated bytes with `roundfix gc --dry-run`; see [gc](commands/gc.md).
See [Run Database lifecycle](run-database-lifecycle.md) for the owner and
retention rule of every durable table.

## Local state

When `worktree.location` is a symbolic link, a recorded Run Worktree is
resolved within its Worktree Root.

- Run Database: `~/.roundfix/roundfix.db`
- Run Worktrees: `<worktree.location>/<repo-slug>/<run-id>` (spec Runs only)
- Task Worktrees: `<worktree.location>/<repo-slug>/<run-id>.<task_id>`
- Spec Root: `specs.root`, default `<repo>/docs/specs`
- Default Artifact Directory: Roundfix Home `artifacts/<repo-id>`
- Review Issue artifacts (ADR-0029 resolver):
  - Explicit `--artifact-dir` or `defaults.artifact_dir`:
    `<artifact-dir>/reviews/pr-<number>/round-<nnn>/issue_<nnn>.md`
  - PR associated with a Spec:
    `<specs.root>/<slug>/reviews/round-<nnn>/issue_<nnn>.md`
  - No Spec association:
    `<specs.root>/_reviews/pr-<number>/round-<nnn>/issue_<nnn>.md`
- Per-Batch Agent logs (only `logs.agent: true`):
  `<artifact-dir>/runs/<run-id>/agent/batch-<nnn>.log`
- Detached Run console log: `<artifact-dir>/runs/<run-id>/console.log`
- Failed Verification diagnostics:
  `<artifact-dir>/runs/<run-id>/verification/batch-<nnn>-attempt-<1|2>.log`
- Exclusive retry diagnostics:
  `<artifact-dir>/runs/<run-id>/verification/batch-<nnn>-attempt-<1|2>-retry-1.log`

For review commands, explicit `--spec <slug>` wins over trailer discovery;
otherwise Roundfix uses the newest `Roundfix-Spec: <slug>` trailer on the PR
head commit when that Spec folder exists, falling back to the `_reviews` path.

## How Runs use context

Roundfix keeps Agent context bounded by design:

- Agent prompts receive the assigned Work Item contract and bounded guidance.
  Successful Verification output never enters Agent context. On a
  deterministic first-attempt failure, the Daemon releases Verification
  Capacity and sends exactly one Verification Feedback prompt with the failed
  command, wrapped failure, and diagnostic artifact path, then queues and runs
  the final complete Verification sequence. A Temporary Verification Failure
  uses the separate exclusive retry protocol and sends no Agent feedback.
- Spec Task prompts include one complete assigned Task plus a Spec Context
  Bundle: paths for standard Spec artifacts, Task-authored `## Context`
  entries (capped at 50 unique paths), and sorted files changed by prior
  integrated Tasks — the whole manifest capped at 200 paths. The bundle embeds
  no full PRD, TechSpec, skill document, source file, or prior diff.
- Console Logs and the Live Run View render file reads and edits as compact
  lines (`edit internal/daemon/task_engine.go (+8/-3)`); the Run Event Journal
  remains the lossless evidence boundary.

## Known constraint: acpx message buffer

acpx `0.12.0` has a hard 10 MiB queue-owner per-message buffer with no
override. Turns that print or return very large file content can trigger
`-32603 Message buffer exceeded 10485760 bytes`. Roundfix proceeds to
verification when acpx delivered a parsed prompt result before that exit
(ADR-0020); if completed work is preserved but a Task stays failed, recover it
with the Settle Command. For latency-sensitive setups, configure direct
adapter binaries in acpx config so default adapters do not launch through
`npx -y` on first use.

## Delivery Queue check wait

`delivery.check_timeout` bounds each Check Wait of the Delivery Queue: the
wait of an item in `checking` for its Head Check Set and a mergeable
state, and the wait for an existing Pull Request to report the candidate head.
It is a Go duration, default `60m`, greater than `0` and at most `24h`. For
example:

```yaml
delivery:
  check_timeout: 90m
```

Each wait starts its own deadline, and a re-run of a failed check restarts it
once. At the deadline of the `checking` wait the item parks as
`checks-timeout: current-head checks not settled within
delivery.check_timeout <duration>; pending: <check>; <check>`, with the
duration in Go's form such as `1h0m0s` and the members of the Head Check Set
still pending. At the deadline of the Pull Request head wait, publication fails
with `find or create pull request: PR Head Branch is at "<sha>", expected
"<sha>"` instead of parking `checks-timeout`. `0`, a negative value or a
value above `24h` fails configuration validation with
`delivery.check_timeout must be greater than 0 and at most 24h`.

Only User Config can set `delivery.check_timeout`. A Project Config value, in
the checkout or on the fetched default branch, is ignored with this warning:
`config: delivery.check_timeout in Project Config is ignored; set
delivery.check_timeout in User Config`. A Queue Owner or `roundfix deliver
retry` reads the value when it starts; an owner already running keeps the
value it read. An older Roundfix binary refuses a User Config that sets
`delivery.check_timeout` as an unknown key; the default needs no setting.

## Delivery Queue review concurrency

`delivery.review_concurrency` sets the Review Capacity of a Queue Owner: the
number of items in `reviewing` whose pre-PR review it runs at once, beside the
one item it advances through every other stage. It is an integer, default
`2`, at least `1`; `0` or a negative value fails configuration validation with
`delivery.review_concurrency must be greater than 0`. For example:

```yaml
delivery:
  review_concurrency: 3
```

Each review reads only its own item worktree in a read-only session, so the
reviews and the owner's Implement Run never write the same files. Reviews
count neither against `runs.max_active` nor a Run's `verification.concurrency`,
and their tokens stay outside the queue's token ceiling. Only User Config can
set it; a Project Config value is ignored with this warning:
`config: delivery.review_concurrency in Project Config is ignored; set
delivery.review_concurrency in User Config`. A Queue Owner reads the value
when it starts, and `roundfix deliver start` and `roundfix deliver status`
print it on their `Limits:` line.

## Delivery conflict recovery

`delivery.derived_paths` declares generated paths and the command that rebuilds
each group. It defaults to `[]`. Project Config replaces the User Config list;
an explicit empty list disables those declarations.

```yaml
delivery:
  derived_paths:
    - paths: [generated/catalog.json, generated/cache/]
      regenerate: make generate
```

Each entry needs a non-empty `paths` list and a non-empty `regenerate` command.
Paths must be clean repository-relative files, directories ending in `/`, or
Go `path.Match` patterns over the whole path. Absolute paths and `..` segments
are refused with a `delivery.derived_paths` config error.

An entry can also declare optional `lines` for files that contain source and
regenerated lines:

```yaml
delivery:
  derived_paths:
    - paths: [skills/testdata/owned-skill-versions.json]
      lines:
        paths: [.agents/skills/*/SKILL.md, skills/*/SKILL.md]
        match: '^ *version: '
      regenerate: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
```

`lines` needs a non-empty `paths` list with the same path rules and a non-empty
`match` that compiles as a Go regular expression. An incomplete or invalid
value is refused with a `delivery.derived_paths[<n>].lines` config error.
Whole-file `paths` takes precedence over `lines.paths`.

For a conflicted `lines.paths` file, the owner takes the default branch's side of
each conflict hunk only when its sides have the same number of lines and differ
only on lines matching `match` on both sides; identical lines between them are
kept. Other hunks keep the file a source conflict and park the item. The resolver
uses two-sided merge hunks, regardless of the user's conflict style.
Regeneration may change matching
lines only when they match before and after, with the file's line count kept;
any other change aborts with `regenerated <path> outside delivery.derived_paths`.

A file the review should skip but nobody regenerates belongs in
`pre_pr_review.omit_paths`, not in `delivery.derived_paths`. Declare it in the
default branch's Project Config; the review reads the list from its base
commit, so an item sees the value once its merge base includes that change.
This list affects review scope and requires no regeneration command.

An authored data file too large for the review, such as a rules catalog, belongs in `pre_pr_review.data_paths`, not in `delivery.derived_paths` or `pre_pr_review.omit_paths`: the review then reads it apart instead of skipping it.

`delivery.numbered_files` declares the files a repository numbers in
sequence, such as database migrations. It defaults to `[]`, which turns the
check off; Project Config replaces the User Config list, and an explicit
empty list disables it.

```yaml
delivery:
  numbered_files: [drizzle/*.sql, drizzle/meta/*_snapshot.json]
```

Entries use the path grammar of `delivery.derived_paths[].paths`; an unsafe
path or an invalid pattern is refused with a `delivery.numbered_files`
config error. A matching file whose name starts with digits is a Numbered
File; a matching `drizzle/meta/_journal.json` is not. The queue reads the
list from the fetched default-branch commit, with User Config beneath it,
and Delivery Revalidation parks an item whose Numbered File collides; see
[deliver](commands/deliver.md). Declare only directories numbered in
sequence, because names that start with a date also start with digits.

`delivery.item_binary` declares the Roundfix binary the Delivery Queue builds
and can run for an item's `implement`, `archive` and `review` steps. It has two
fields, `build` and `path`; Project Config replaces User Config for this value.
For example:

```yaml
delivery:
  item_binary:
    build: make build
    path: bin/roundfix
```

`delivery.item_binary requires build and path` when either field is empty.
`delivery.item_binary has unsafe path "<path>"` when `path` is absolute, uses a
backslash, contains a `..` segment, is `.`, or is not already its clean form.
An unknown nested key is refused with
`delivery.item_binary.<key> is not a supported config key`.

The Delivery Queue reads these declarations from the fetched default-branch
commit, with User Config beneath it. A declaration added or changed only on an
item branch takes effect after that branch merges. During a derived conflict,
the owner takes the default branch's conflicted files and runs each matched
command once in declaration order through the Verification executor. Logs are
under the artifact directory's `delivery/<slug>/derived-regeneration-<n>.log`.
Declare only files that can be regenerated; a regeneration that changes an
undeclared path aborts the merge and parks the item.

## Worktree Build Caches

`worktree.caches` accepts a list of clean, relative, slash-separated directory
paths in User Config or Project Config. It defaults to `[]`; Project Config
replaces the User Config list, and duplicate entries collapse. Absolute paths,
empty paths, `.` or `..` segments, `.git` and paths under `.git` are refused
with a configuration error naming the key and the entry.

```yaml
worktree:
  caches:
    - .gocache
```

Declare only rebuildable output. Doctor reports these caches in ended
worktrees, and `roundfix gc --dry-run` lists them without writing.
`roundfix gc` removes only the declared directories, retaining worktree source
files. Ended worktrees belong to terminal Runs (including retained sibling
Task Worktrees) or merged Delivery Queue items. Active Runs and every other
item stage keep their caches. Paths outside `worktree.location`, symlink
cache entries and resolved escapes are skipped. The cache in your own checkout
is outside this reclamation. Shared caches are reclaimed only when declared
under [Shared Build Caches](#shared-build-caches).

See [Doctor](commands/doctor.md) for its bounded storage measurement and
[GC](commands/gc.md) for the reclamation report.

## Shared Build Caches

`worktree.shared_caches` declares caches shared across worktrees in User
Config or Project Config. It defaults to `[]`; a later scope's list replaces
the earlier list, including when the later list is empty. Each entry has:

| Field | Required value |
| --- | --- |
| `path` | A clean absolute path after expanding the supported placeholders, with no `..` segment or remaining brace. |
| `kind` | `go-build`, the only supported kind. |
| `max_size_mb` | A positive integer limit in MiB (1,048,576 bytes), representable as a byte count. |
| `idle` | A Go duration of at least `2h`. |

`{tmpdir}` expands to the operating system's temporary directory, `{home}`
to the loaded home directory and `{uid}` to the user ID (`-1` on Windows).
Unknown placeholders, relative or unclean paths, parent segments, unsupported
kinds, missing or nonpositive limits, and idle times below two hours fail
configuration loading with an error naming `worktree.shared_caches`.

```yaml
worktree:
  shared_caches:
    - path: "{tmpdir}/roundfix-go-build-{uid}"
      kind: go-build
      max_size_mb: 20480
      idle: 4h
```

GC measures every declared cache and, only above its limit, trims idle
entries oldest first. The minimum idle time covers twice the go command's
hourly refresh interval for a used entry; GC rereads each entry's time before
removal. It refuses a symlinked cache or one without the go command's README,
and keeps files outside the Go cache entry naming rules. A cache can remain
above its limit when too few entries are idle.

Use `roundfix gc --dry-run` to preview without writing; `roundfix gc` applies
the trim. See [GC](commands/gc.md#shared-build-caches) for the report and
refusal behavior.

The start of every Implement Run and every repository gate of the Delivery
Queue apply the same trim by themselves under a thirty-second budget; see
[GC](commands/gc.md#automatic-trims).

## Require a Defect Class before delivery merge

`delivery.require_defect_class` is a Project Config boolean, `false` when absent. With `true`, the Delivery Queue reads Correction Signs at its candidate head and parks as `defect-class-undeclared` while any sign has no standing declaration. Declare the cause with `roundfix corrections declare --spec <slug>`, then run `roundfix deliver retry <slug>`. The five classes are `plan`, `implementation`, `environment`, `operator` and `unclear`; `not-a-correction` covers a change that repaired no defect.

The Queue Owner and `roundfix deliver status` read the key at the default branch head, preferring its remote-tracking ref and falling back to its local branch, rather than the Item Branch or the owner's working tree. With the key off or absent, the step records signs silently and cannot stop a merge. In User Config, the key is removed before validation, even if its value is invalid, with one warning: `config: delivery.require_defect_class in User Config is ignored; set delivery.require_defect_class in Project Config`. A non-boolean in Project Config is refused by name.

A Roundfix older than the release that introduces this key refuses a Project Config that holds it. Turn it on only after every machine that runs Roundfix for the repository has upgraded to that release or later.

## Open authoring questions

`authoring.open_questions` is a Project Config value, `wait` when absent. It says what a session does when the author of a PRD, a TechSpec or a Task Graph ends its phase with a question that no source settles and nobody is present. With `wait`, the Spec waits for the user. With `follow`, the session adopts the option the author recommends as a Delegated Decision. If the session lists an Author Subagent, it gives that author the exact Delegated Decision to record in the PRD. Otherwise the session records it in the PRD. A Reserved Question waits with either value; the [CONTEXT-driven workflow guide](context-driven-development.md) lists them.

```yaml
authoring:
  open_questions: follow
```

`roundfix follow-up --status` reads the key at the default branch head, preferring its remote-tracking ref and falling back to its local branch, rather than the working tree or the current branch, and prints the value in force with its source. A value that the checkout gives and the default branch does not hold yet is named on the same line and changes nothing. Roundfix never writes the key. In User Config, the key is removed before validation, even if its value is invalid, with one warning: `config: authoring.open_questions in User Config is ignored; set authoring.open_questions in Project Config`. Any other value in Project Config is refused with `authoring.open_questions must be wait or follow`.

A Roundfix older than the release that introduces this key refuses a Project Config that holds it. Declare it only after every machine that runs Roundfix for the repository has upgraded to that release or later.

Project Config may set `skills.defer_claude_authoring_guard: true` (a YAML
boolean, default `false`). Both `roundfix skills install --target project` and
the applied skills stage of `roundfix baseline update` read the target
project's setting, even without an authoring declaration. User Config's entire
`skills` mapping is ignored before validation, with one warning:
`config: skills in User Config is ignored; set skills in Project Config`.
Quoted booleans and other non-boolean project values fail before installation
with `skills.defer_claude_authoring_guard must be a boolean`.

While true, installation skips all guard inspection and writes, including
removal on declaration withdrawal; it preserves a preinstalled entry. Skills,
headers, generated authors, cleanup and lock recording still run. Each
successful project installation prints exactly once on stdout:
`Authoring Write Guard: .claude/settings.json deferred`.
Baseline JSON includes `skills.authoring.writeGuard` as
`{"path":".claude/settings.json","action":"deferred"}`, even when this is the
only authoring result. Deferred is a policy report, not a file action or proof
of installation, and does not disable an existing guard. Failed installation
never reports successful deferral. Direct install is text only; success exits
0. Existing stderr notices and failure exits remain: direct install exits 2,
and a failed Baseline skills stage exits 1. Reports contain no settings text.

Doctor continues to inspect the physical entry. Reinstalling cannot clear its
missing-entry warning while deferral holds. Remove the key or set it to false
to resume normal management, including entry removal when the declaration is
withdrawn. Non-project targets and explicit directory overrides do not use this
policy. Baseline preview and `--no-skills` skip installation and report no
deferral.

By default, the Authoring Write Guard is installed in `.claude/settings.json` when
`skills.authoring.claude` declares an authoring phase. Installation reports
`Authoring Write Guard: .claude/settings.json created`, or `entry added`,
`entry replaced`, `entry removed`, or `unchanged`. Baseline JSON includes
`skills.authoring.writeGuard` with `path` and `action`.
Outside deferral, remove the declaration and reinstall to remove the guard entry. With no declaration
and no entry, no report is printed. Settings that cannot be edited safely stop
the skills installation before any installation file is written; fix the file
and run `roundfix skills install --target project` again.


Settings access stays confined to the intended checkout: linked or non-regular
settings paths and changed directory identities are refused. Doctor uses the
same confinement for read-only inspection. Outside deferral, all settings and generated-author
preflight checks finish before installation writes. A preflight refusal writes
no installation files. Installation publishes a new or replacement guard only
after skills and authors succeed; outside deferral, withdrawal removes the guard before authors.

If settings change during installation, publication is refused and the newer
file is preserved. This late failure can leave skills or authors installed;
it does not roll back unrelated writes. Run a fresh
`roundfix skills install --target project` to replan and retry. Snapshot checks
cover existence, file identity, contents and permissions. Cooperating Roundfix
settings applies serialize on the checkout directory on Unix. External editors
can still race the final check and atomic rename; this is not filesystem
compare-and-swap.

The first governing repository decides the hook call, including silent
acceptance of an exact declared author. Session configuration is consulted only
when the target checkout does not govern. Existing directory aliases resolve
consistently for the Spec Root and target parent; uncreated directory suffixes
remain valid. The guard still covers only Write/Edit on the five Authoring
Artifact kinds directly inside a Spec folder, with archive paths excluded.
