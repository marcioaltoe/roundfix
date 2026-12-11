### runs, runs list and runs show

```bash
roundfix runs                     # Run Browser at an interactive terminal
roundfix runs list [--state active|terminal|all] [--limit N] [--all] [--format table|plain] [--wide]
roundfix runs show <run-id> [--json]
```

Bare `runs` opens the machine-wide read-only Run Browser: every repository's
Runs newest first, Active only by default, `a` toggles active/all, `Enter`
attaches read-only, `q`/`Esc`/`Ctrl-C` quits with exit `0` and no side
effects. In a non-interactive context it exits `2` naming `runs list`.
When the Run Browser closes without a selection it prints
`roundfix: Run Browser closed (<key>); no Run selected.` on stderr and exits
`0`.

`runs list` prints one Run per line, newest first:
`<run-id>  <state>  <kind>  <target>  <agent>  <started-utc>  <duration>
<branch>`. Targets are `pr:<number>` or `spec:<slug>`. Default scope is the
current repository's 20 newest Active Runs; outside a Git repository it lists
every repository, as `--all` does, including the repository column. `--state`
widens the state filter, `--limit N` changes the bound (`0` unbounded), and
`--all` lists every repository and adds a repository column. When Runs are
hidden, exactly one trailing stderr note names the hidden count and the
widening flag. Empty results print
`No Runs found.` and exit `0`.

At an interactive terminal, or with `--format table`, `runs list` prints a
table instead: a header and the columns `RUN` (short id), `REPO` (only when
the listing spans repositories), `STATE`, `TARGET`, `AGENT`,
`STARTED (<zone>)` in local time and `DURATION`, with only `TARGET` cut to
the terminal width. `--wide` shows the full Run id and adds `KIND`, `BRANCH`
and `WORKTREE`. Piped output, and `--format plain`, keep the stable line, so
scripts and Agents pass `--format plain`.

`runs`, `runs list` and `runs show` are Read-Only Run Commands: they run from
any directory and print a `worktree.location` refusal as one stderr warning,
then continue. The refusal names the detected Git root and the `.git` path it
found, including one in a parent such as the home directory. Only a `.git`
entry that Git accepts marks a Git root: a directory with a valid `HEAD` and
`objects` and `refs` directories, or a file that starts with `gitdir:`. Any
other `.git`, such as a directory that holds only `gk` and `info`, is skipped
as Git skips it.
Commands that create a Run Worktree still refuse that location. A detected
Git root, including one in a parent directory, keeps `runs list` scoped to
that repository unless `--all` is passed.

When the selected repository scope contains retained terminal Run Worktrees or
Run Branches, Runs List keeps the stdout row shape unchanged and writes one
diagnostic to stderr:

```text
(2 terminal Run Worktrees retained; run 'roundfix reconcile' to inspect)
```

The count can appear even when the default Active view has no rows. It is
discovery guidance, not a `safe` or unsafe classification; use the Reconcile
Command to classify each retained Run. When present, this retained-worktree
diagnostic is the one trailing stderr note.


#### Machine Verification Capacity

The command reads the Machine Verification Capacity across every repository
sharing its Roundfix Home, using the reader's User Config `runs.max_verifying`.
It writes nothing. When entries or unreadable paths exist, it prints:

```text
Machine Verification Capacity: <held> of <capacity> held, <waiting> waiting
  holding: <holder description>, <step>, since <acquired_at>
  waiting <n>: <holder description>, <step>, since <since>
  unreadable: <path>
```

With `runs.max_verifying: 0`, the first line is:

```text
Machine Verification Capacity: off, <held> held, <waiting> waiting
```

Holders appear first, then waiters numbered from 1, each in ticket order,
then unreadable paths. Times are RFC3339 UTC. A holder description is
`Run <run-id> of <spec> in <repository>` or
`Delivery Queue item <spec> in <repository>`.
An empty view adds no block. A read error adds one stderr warning and keeps
the exit code:

```text
roundfix: warning: read Machine Verification Capacity: <error>
```

`runs list` prints the block after its listing in both plain and table
formats, including after `No Runs found.` when no Run Database exists.

#### Show a Run's token usage

`roundfix runs show <run-id>` reads the Run Database without creating a Run,
starting an Agent or changing recorded state. It prints a header, one
tab-separated row per Work Item scope, then a Run total:

`<run-id>` may also be the eight-digit short id that the
`runs list` table shows, or a longer prefix of the id's random suffix, when
it names one Run; a prefix that names several Runs exits `2` and lists
them ([ADR-0363](../../adr/0363-runs-list-prints-a-table-at-a-terminal-and-a-short-run-id-names-a-run.md)).

```text
Run <run-id>: implement <spec-slug> Clean
task_01	codex/gpt-6.1-sol/high	5639755 tokens (request-sum) from 1 of 1 prompt(s)	cost not reported
qa	codex/gpt-6.1-sol/high	none reported by 1 prompt(s)	cost not reported
Tokens: 5639755 from 1 of 2 prompt(s); cost not reported
```

A scope row contains its ID, Agent Selections (`runtime/model/effort`, joined
by `, `), token phrase with the reported bases, and cost phrase. Unreported
prompts stay absent. A Run without usage rows prints `Tokens: no prompts
recorded; cost not reported`. See [Token usage](../usage.md#token-usage) for counting rules.

`--json` emits one document with schema `roundfix/runs-show/v1`:

| Field | Value |
| --- | --- |
| `schema` | `roundfix/runs-show/v1` |
| `run_id`, `kind`, `spec_slug`, `state` | Recorded Run identity and outcome |
| `scopes` | Array of scope usage objects |
| `total` | Run usage totals |

Each scope has `scope_kind`, `scope_id`, `selections` (objects containing
`runtime`, `model`, `reasoning_effort`) and the totals below. `total` has the
same totals without those three scope fields:

| Totals field | Value |
| --- | --- |
| `prompts`, `reported_prompts` | Recorded and reported prompt counts |
| `tokens` | Sum of reported counts; null when none reported |
| `bases` | Distinct reported bases |
| `input_tokens`, `output_tokens`, `cached_read_tokens`, `cached_write_tokens`, `thought_tokens` | Sum when every reported prompt carried that split; otherwise null |
| `costs` | Array of `currency` and `amount` objects; empty when absent |
| `sessions`, `cost_sessions` | Recorded Agent Sessions and those reporting cost |

Exit `0` means the Run exists. Exit `2` means usage is invalid (including a
missing or extra Run ID), the Run is unknown, or the database cannot be read.
An unknown ID such as `run_missing` prints this diagnostic on stderr:

```text
roundfix: runs show failed: Run "run_missing" does not exist
Run 'roundfix runs show --help' for usage.
```

#### Why Verification failed

```bash
roundfix runs causes [--since <YYYY-MM-DD>] [--until <YYYY-MM-DD>] [--format <text|json>]
```

This read-only command reports failed Verification attempts and corrective
Tasks for this repository's terminal Spec Runs, oldest first. The window
uses Run creation dates: `--since` includes its UTC midnight and `--until`
excludes its UTC midnight. Omit either flag for an open end. The command
changes no repository file and no Git ref. When an Archive Record's
`source_revision` is missing locally and the record names its pull request,
Source Revision Recovery fetches that pull request's head from the configured
remote and adds the missing Git objects. SQLite may create the WAL and
shared-memory sidecars when opening a WAL database read-only; the database,
lock and artifact logs stay unchanged.

Each item names its class, the first matching signature, and its check. The
five classes are `scope-or-authorization`, `shared-section-contract`,
`repository-convention`, `implementation-defect` and `environment`. The first
three count as repository knowledge. An unmatched item is `unclassified`,
which is counted separately and is not a class. The summary counts every
class and gives the embedded signature table's digest.

A secret refusal of a Task commit is its own item of kind `secret-scan`, one per
`secret_scan` event, with its Spec, Task, Run and attempt (`null` for an event
an earlier release wrote) and its locations as the check; JSON adds `matches`
with each path, line and kind, and never the value. Its class is
`repository-convention`, set by its kind rather than by a signature, so its
signature and evidence are null, and the attempt's failed
`settlement check: secret scan` is not listed again as a `verification` item.
Every other item has `matches: null`.

A failed attempt's diagnostic is read under the Artifact Root the Run wrote to,
resolved the way `roundfix storage report` resolves it: a blank recorded Artifact
Directory uses the repository's default root, a relative one resolves under the
Run's Git root, and an absolute one is used as recorded. For older Runs with a
blank recorded Artifact Directory, the checkout's default root is used when it
holds the Run's directory and the repository's default does not, or when the
repository's default cannot be resolved. A diagnostic outside the Run's own
`runs/<run-id>` directory, reached through a symbolic link, or not a regular
file gives the attempt no evidence.

A corrective Task is a graph node numbered after the QA Task, excluding the
QA Task itself. The command reads the active Task Graph first, then its
archive. A missing graph produces `corrective: null` in JSON and lists the
Spec under `specs_not_found`. Corrective Tasks appear once, attached to their
first Run in the window. Their title and Overview determine the trigger:
`pre-pr-review`, `qa-gate`, `verification`, or `unknown`, in that order.

An Archive Record supplies the graph and Task files from Git at its
`source_revision`. The reader first fetches `refs/pull/<N>/head` when the
commit is absent; only when that fetch fails does the Spec stay archived in the
report with its disposition and the revision remain unavailable. It is not
listed under `specs_not_found`.
JSON adds `archived_specs` entries with `spec`, `disposition` and
`source_available`. Text reports the unavailable revision. Corrective
classification remains unknown without the graph.

`--format json` emits schema `roundfix/runs-causes/v1`, including the window,
signature digest, items, per-Task passed and failed verdict counts, feedback
rounds, Run counts, QA and corrective flags, summary, and missing Specs. An
unclassified item's signature and evidence are null; a corrective item's
attempt is null. Diagnostic text, absolute paths and keys are excluded.

Exit `0` means the report ran, including an empty window or absent Run
Database. Exit `2` means invalid flags, dates, format, a non-increasing window,
or no Git repository. Exit `1` means the Run Database could not be read.

An unknown Run ID exits `2`. When its `run_<YYYYMMDD>T<HHMMSS>Z_<hex>`
creation time predates the configured Run Retention cutoff, the diagnostic
adds `; Run Retention may have removed it, because it removes terminal Runs
that completed more than <N> days ago`, using `store.run_retention_days` from
User Config (30 by default). Other IDs, including `run_missing`, keep their
existing refusal. The hint describes a possible removal, not proof of one.

Usage reports break Run prompts down by stage (`Task`, `Repair`, `Review`, and `QA`) when retained events account for the total. A Verification Rerun line says `no Agent turn`. The `Pre-PR review` line reports provider usage and unreported prompt coverage separately from the Run total; it does not count toward the queue token ceiling.
