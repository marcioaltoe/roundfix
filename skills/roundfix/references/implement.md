## User-Facing Spec Runs

Every non-QA Task settles on the repository Verification, with or without a QA
gate. The two in-process settlement checks run only in a graph with an
authored QA gate. A Run without a QA gate runs the Integrated Repository
Verification under the conditions in API Contract 5 and ends `Unresolved` with
the API Contract 6 failure line when it fails.

The Implement Command executes a Spec's Task Graph on the current branch as
one Run. Tasks whose dependencies are completed form the current Wave; the
scheduler starts up to `worktree.concurrency` Tasks from that Wave at once.
The default is `2`; `1` keeps sequential behavior. Each Task's Verification
commands gate one commit. By default the Run never pushes; a repository can
opt in with `implement.auto_push: true`, which pushes only after a Clean
outcome and never opens pull requests (ADR-0138).

When the Run Budget is enabled, an Implement Run starts with the configured
maximum Run duration and its allowance renews at each Task settlement. The
renewed allowance bounds the next Task or QA gate and post-cycle integration,
push, and cleanup. When the allowance expires, the Run settles
`BudgetExceeded` with a reason naming both the configured maximum and the
elapsed time since the renewal point. The bounded Run preserves its Run
Worktree and Run Branch for inspection and recovery.

When `worktree.shared_caches` declares a Shared Build Cache, the Run trims it
right after the Run is recorded and before its Run Worktree exists, with the
GC Command's rules and a thirty-second budget, and records one
`shared_cache_trim` Run Event per declared cache. The trim never changes the
Run's outcome; the GC guide's Shared Build Caches section describes it.

Before creating a Run, `implement` inspects prior terminal Runs for the same
Spec in the current repository. When a `BudgetExceeded`, `Stopped`, or
`Unresolved` Run with a present Run Worktree has a complete candidate set that
would carry, Preflight Validation refuses before creating a Run or Agent
Session. The complete set
must pass Task Carry-Forward's existing proofs, including a passing
Verification verdict, exactly one settlement commit, and unmoved declared
inputs for each candidate. Input proofs use the checkout plus the accumulating
staged carries, so each later candidate is compared with the state established
by earlier carries rather than the raw checkout. A Task already completed on
the checkout is reported as `already completed; nothing to carry`, never
refuses the set, and is omitted from the Tasks named by the refusal. A Run
whose candidates are all already completed produces no not-available note. It
exits `2`, leaves stdout
empty, and writes no Git or Run Database state. The refusal names the Run and
Tasks to recover and gives the exact next action:

```bash
roundfix reconcile <run-id> --carry-forward
```

When no complete candidate set would carry, `implement` reports the inspection
result and proceeds. An inspection failure is reported and also lets the Run
proceed. If several complete sets qualify, `implement` selects the Run with
the largest carriable Task set, breaking ties with the newest Run.

1. Start the Implement Command with:

   ```bash
   roundfix implement --spec <slug>
   ```

2. Flags:
   - `--spec` — Spec slug under the resolved Spec Root (`docs/specs/` by
     default).
   - There is no QA parameter. The gate is authored into the Task Graph:
     the manifest's `qa: task_NN` names a terminal `type: qa` Task depending
     on every leaf, or `qa: declined` records the reasoned decline. The
     Daemon runs an authored gate after the last Task settles; the one
     declared-acceptance eligibility policy decides whether the newest QA Report
     is acceptable for settlement. A `pass` with no disallowed blocked rows, or
     a `partial` whose blocked rows are declared unreachable, settles the
     terminal `qa` Task. A `fail`, an undeclared `partial`, a missing or
     unparseable report, or a `pass` carrying finding-, declared-, or
     precondition-blocked rows still refuses; an environment-blocked row remains
     acceptable under the existing policy. Passing `--qa` is an
     unknown-flag error whose remediation names this contract. A reasoned
     `qa: declined` declaration creates no QA Task and executes no gate.
   - `--agent` — Agent runtime. Supported: `codex`, `claude`, `opencode`.
   - `--model` — Agent Model override.
   - `--reasoning-effort` — Default Reasoning Effort override.
   - `--agent-command` — Agent command override.
   - `--agent-full-access` — opt into Agent runtime full-access mode.
   - `--no-agent-console` — hide Agent-source console events from non-TTY
     stderr; the Run Event Journal is not filtered.
   - `--detach` — start a Detached Run and print the five-line report with
     Console Log, Attach, Supervisor monitor, and Stop actions.
   - `--interactive` — open Interactive Input before starting.
   - `--no-input` — fail instead of opening Interactive Input.

3. stdout carries only the deterministic report; diagnostics, the run id,
   and the agent log go to stderr:
   - One line per Task in Task Graph order: `task_NN <status> — <title>`,
     with status `completed`, `failed`, `skipped`, or `pending`.
     Failed and skipped Task lines are followed by one indented reason line:
     two spaces followed by `reason: <one line>`. Verification failure reasons name the failed
     command and exit status and point to diagnostics. Completed Task lines do
     not gain an extra line.
   - When the graph authors a gate, one verdict line after the Task lines:
     `qa <verdict> — <report path>`; a missing report prints
     `qa missing — no QA Report found`.
   - One outcome line: `Clean: all N Task(s) completed.`,
     `Unresolved: X completed, Y failed, Z skipped, W pending.`,
     `IntegrationPending: X completed, Y failed, Z skipped, W pending; integrate with git merge --ff-only roundfix/run-<id>`,
     or — when every Task is already completed and the graph has no unsettled
     gate, including a `qa: declined` declaration —
     `All N Task(s) already completed; no Run was created.`
     An all-completed graph whose authored gate is still unsettled is not a
     no-op: the Run starts and executes the gate.
   - When `implement.auto_push: true` and the Run ends Clean with an upstream
     branch, one final line follows the outcome: `pushed <remote>/<branch>`.
     A tested example is `pushed origin/ma/widget-flow`.

   When the resolved Spec Root is not the default `<repo>/docs/specs`, Run
   startup prints `Spec Root: <path>` on stderr.

   The spec Run header names both effective capacities with this shape:

   ```text
   Task Capacity: N
   Verification Capacity: M
   ```

4. Exit codes: `0` Clean, Stopped, or the all-completed no-op, `1`
   BudgetExceeded, Unresolved, Failed, or Integration Pending, `2` Preflight
   Validation failure, `130` for in-terminal Ctrl-C interrupt mapping.

5. Preflight Validation exits `2` with one actionable message when the Spec
   or its Task Graph is invalid (each failure names the offending Task or
   check), the current branch is the repository default branch, another Active
   Run holds the work target or working tree (the error names the run id and
   `roundfix stop <id>` unless the owner is proven dead and reclaimed
   automatically), or the Agent runtime probe fails. A dirty user
   checkout no longer blocks `implement`; stderr prints a note shaped like
   `roundfix: note: working tree <path> has N uncommitted change(s); implement will run in a Run Worktree, and overlapping local changes end the Run Integration Pending.`

   A completed Task never collides; a Task reopened to `pending` counts again.
   When the Task Capacity (`worktree.concurrency`) is above 1, `roundfix implement`
   refuses a Wave Collision before it records a Run. Preflight Validation
   checks the committed Task Graph before the default-branch check and exits
   `2`, leaving stdout empty and starting no Agent. The refusal starts with
   `Tasks would collide in one Wave at Task Capacity` and names each Task pair,
   its shared repository files and their sources, and the `needs` edge that
   orders the pair. At a Task Capacity of 1 the serial Run proceeds. The Daemon
   keeps its pre-dispatch refusal.

   Before creating an Agent Session for a Task whose declared Verification
   contains the configured repository Verification command exactly, the Daemon
   runs that command once through shared Verification Capacity. Failure starts
   no Agent Session, settles the Task with a `repository not green on entry`
   reason, and publishes a Verification event classified `precondition` with
   reason `repository_not_green_on_entry`. A passing precondition does not
   replace post-Agent Verification, and a failing precondition does not consume
   Verification Feedback.

   Every Daemon Batch, Task, and QA commit filters stageable paths through the
   same boundary. Repository-external paths and symlink crossings are omitted.
   Tracked files remain Work Item output whatever their mode. Task and Batch
   commits expand a new directory into files before filtering.

   A Task commit keeps an untracked executable file only when its exact path is listed under executables in the Spec's authorization record; every other untracked executable is refused.
   The list must be on the delivery target before the Run reads it. QA Report and Batch commits never keep an untracked executable. A repository with core.fileMode false records the file as 100644.

   A Task commit's executable refusal names its path, mode and authorization rule:

   ```text
   roundfix: refused executable file <path> (mode <mode>); build artifacts and deliberately executable repository files are not valid Work Item output unless the Spec's _authorization.md lists the path under executables
   ```

   QA Report and Batch refusals omit the authorization suffix.

   A task file or QA Report outside the repository, or reached through a
   symlinked path, is dropped from staging with one Run Event Journal entry
   naming the path and reason. Progress prints warnings shaped like:

   ```text
   roundfix: task file <path> kept outside the repository; omitted from the commit
   roundfix: QA Report <path> kept outside the repository; omitted from the commit
   ```

   If a Task commit has no change outside the Spec Root, including an empty
   stageable set, the Daemon still settles the Task `completed` but emits one
   stderr warning and one Run Event warning for the no-op shape. An external QA
   Report is left uncommitted and the QA step proceeds. Remove temporary git
   shims that hid symlink pathspec failures after upgrading to a Roundfix
   build with this behavior; those shims can mask regressions in the real
   commit boundary.

   At the QA Report commit boundary, a configured `verification.format` runs
   over the regular files under the Spec's `qa/` directory immediately before
   the QA Report commit. When an imported pass is present, the same command
   runs over its QA files after the mechanical stage and before the repository
   Verification precondition. Failed, timed-out, or verdict-changing runs
   restore the original bytes and record the format outcome.

   The Format Command covers every QA Report the Daemon commits, the
   Precondition Refusal report included; without `verification.format`, the
   Daemon commits its reports as written, and a repository whose Verification
   checks the formatting of `qa/` files configures it.

   The QA Report Import runs before a pass builds its matrix. The Daemon copies
   byte for byte the newest Daemon QA Report commit of the Spec that a recorded
   Run Branch holds and the Run's history lacks, failed passes included, as the
   pass's previous report. A pass always runs the whole gate, and an imported
   report only lets rows whose Evidence Snapshot proves their inputs unmoved
   carry.

   The import never imports a Precondition Refusal and refuses with
   `precondition refusal: <path>`. It never brings in a commit already in the
   Run's history, one no recorded Run Branch holds, a Task commit or another
   Spec's commit, a report not newer than the newest one in the worktree, one
   dated after today, one the shape detector refuses, or a path that differs
   from an existing file. Compiled-source evidence files are skipped one by
   one. A refusal does not search an older candidate.

   To start a pass with no previous report, after the earlier Run's Tasks are
   carried forward, remove that Run's Run Worktree and Run Branch. This
   discards its unintegrated commits, so it is a destructive Git operation that
   needs the maintainer's authority; a refusal never needs it.

   In every Verification attempt, after the Settlement Checks,
   `settlement check: secret scan` reads the lines the Task commit would add
   relative to `HEAD`. A Secret Match fails the attempt with `Task commit
   carries a secret: <path>:<line>: <kind>` and a `Fix:` line, so a match on
   the first attempt returns as Verification Feedback for the one repair turn
   and the second attempt scans again. A match on the final attempt settles
   the Task `failed` with that reason and creates no Task commit. The
   diagnostic, the prompt, the reason and the `secret_scan` event, which names
   its attempt, carry only path, line and kind; the Task's changes stay in the
   Run Worktree. A Git or read error halts the Run as an infrastructure
   failure.

   The QA Report commit boundary also runs the Secret Scan over the files the
   commit would stage. A Secret Match refuses the commit with `QA evidence
   carries a secret: <path>:<line>: <kind>`, recording only its path, line and
   kind. The Final Push runs the same scan over the commits it would send and
   refuses the push when a Secret Match is found.

   When the Secret Scan finds no match, the Daemon checks the prepared files
   under the report's `evidence/` directory by content. Text (including SVG),
   PNG and JPEG are accepted. A non-image binary settles the QA Task `failed`
   with `QA evidence carries a non-image binary: <path>; <path>` and creates no
   QA Report commit. The reason and the `evidence_binary` event carry paths
   only; the report and evidence stay uncommitted in the Run Worktree.

   The Daemon checks every local link of the newest QA Report. On an
   unresolved link, the Daemon returns the QA turn once, naming each link and
   its reason. A remaining link settles the QA Task `failed` with
   `QA Report evidence links do not resolve in the committed tree: <link> (line <n>, <reason>)`,
   publishes the `evidence_links` event and creates no QA Report commit.

   The QA prompt names the Run Worktree, the audited head and the evidence
   directory `qa/evidence/<report name>/`. The Daemon then checks the newest
   QA Report for Borrowed Evidence, counting the QA Report Import's unchanged
   copies as `imported`. On Borrowed Evidence the Daemon returns the QA turn once,
   in the same turn as an unresolved link. A remaining item settles the QA Task
   `failed` with
   `QA Report evidence does not belong to this Run: <subject> (line <n>, <reason>)`,
   publishes the `evidence_binding` event and creates no QA Report commit.

   The QA prompt tells the gate to add each row directly below the last row of the seeded Results table, with no blank line before it. When a Results row of the newest QA Report lies outside every table, the Daemon returns the QA turn once, in the same turn as an unresolved link or Borrowed Evidence, naming the row's line and the repair, and publishes the `results_table` event. A `pass` or `partial` report with a row still outside settles the QA Task `failed` with `QA verdict <verdict> not accepted: QA Report <path>: Results row at line <n> is outside the Results table that starts at line <h>; <repair>`.

6. Without `--spec`, Interactive Input lists the repository's active Specs
   from the resolved Spec Root under an `Active Specs:` picker that accepts a
   number or a slug, and the Agent field suggests the remembered Agent. Agent
   selection then asks for Agent Model and Default Reasoning Effort using the
   selected runtime's effective configuration as the default. Interactive
   Input asks nothing about QA: the gate is an authoring decision recorded in
   the Task Graph, not a per-run choice. The Agent is remembered across runs;
   the Spec slug and selection overrides never are. `--no-input` fails
   instead of opening Interactive Input.

7. Discover spec Runs with the bounded `roundfix runs list` or open the Run
   Browser with `roundfix attach` when the Run ID was not captured. Use `roundfix events <run-id> --follow` for a Run or `roundfix deliver wait` for a Delivery Queue, following the background or blocking procedure in `Supervising sessions` in `SKILL.md`. Attach
   directly with `roundfix attach <run-id>` for the Live Run View; it shows the
   Spec's Tasks as Work Items in the shared cockpit.

8. `implement.auto_push` is a bool in config, default `false`. User Config can
   provide a default, and Project Config can override it:

   ```yaml
   implement:
     auto_push: true
   ```

   The push uses the branch's detected upstream. Missing upstream prints one
   stderr note and leaves a Clean Run Clean. Integration Pending, Unresolved,
   Failed, Stopped, and failing-QA Runs do not invoke the pusher. Push failure
   ends the Run Failed.

9. Task Capacity and Verification Capacity are independent config-only limits
   for one Implement Run. `worktree.concurrency` is Task Capacity, defaults to
   `2`, and limits concurrent Task Worktree lifecycles.
   `verification.concurrency` is Verification Capacity, defaults to `1`, and
   limits concurrent Task Verification attempts. Both must be positive
   integers; Project Config overrides User Config, which overrides built-ins.
   Neither setting coordinates other Runs, CI, or external processes.
   The Machine Verification Capacity, `runs.max_verifying`, bounds
   Verifications across repositories sharing the Roundfix Home. It is User
   Config only, defaults to `1`, and `0` disables the machine bound. Every
   Daemon Verification takes the Run's own capacity first, then one machine
   unit, and releases the machine unit first: the pre-work probe, repository
   precondition, Task attempt with settlement Verification, exclusive retry,
   Integrated Repository Verification and QA Task's repository Verification.
   The exclusive retry takes the Run's whole capacity and one machine unit.
   The Delivery Queue's repository gate takes one machine unit for repository
   Verification. Commands inside Agent sessions,
   including QA suites and focused tests, remain ungated.

   Every Verification and every Agent Session of an Implement Run receives
   the Verification Core Budget as `GOMAXPROCS` and
   `ROUNDFIX_VERIFICATION_CORES`: half of the logical CPUs, at least `1`,
   divided by `runs.max_verifying`, or by `runs.max_active` while
   `runs.max_verifying` is `0`, undivided when both are `0`, and never below
   `1`. Integer division rounds down. A positive whole-number `GOMAXPROCS`
   in the environment of the process that starts the Run takes its place.
   The Implement Command computes it once from its loaded User Config and
   environment; Agent Sessions inherit both variables beside the Run Marker,
   so their focused tests and QA suites can use the same budget.

   While any Verification waits for the Machine Verification Capacity, its
   Run's `budget.max_run_duration` pauses until the last wait ends. A Stop
   Request ends the wait without starting a command. Waiters take a unit in
   arrival order. The first wait journals a `daemon.status` Run Event and
   prints this summary to progress:

   ```text
   <step> waits for the Machine Verification Capacity: <held> of <capacity> held by <holders>.
   ```

   Each holder is `<DescribeMachineVerificationHolder>, <step>`, joined by
   `; `. After acquisition a `daemon.status` Run Event records
   `<step> took the Machine Verification Capacity after waiting <seconds>s.`

   The recommended split overlaps implementation while serializing the
   complete repository gate:

   ```yaml
   worktree:
     concurrency: 2

   verification:
     concurrency: 1
   ```

   Every normal attempt journals `waiting` before it acquires shared capacity,
   then `started`, command results, and `verdict`. A deterministic failure
   releases capacity before one Verification Feedback repair turn and
   reacquires capacity for the final Daemon attempt.

   Exit `75` from a project-authored Verification wrapper is the sole Temporary
   Verification Failure signal. Roundfix retains the diagnostics and grants
   the Task one exclusive retry across its Verification lifecycle. The retry
   waits for other Verification attempts in that Run to drain, consumes the
   entire Verification Capacity, and does not consume the Agent repair. A
   repeated exit `75` exhausts the retry and fails the Task. Roundfix never
   classifies a failure from logs, timing, ports, package names, or framework
   text.

   `worktree.location` is the parent directory, default
   `~/.roundfix/worktrees`; Roundfix always appends `<repo-slug>/<run-id>` or
   `<repo-slug>/<run-id>.<task_id>`. `worktree.copy` copies
   repository-relative, gitignored files into each new worktree.
   `worktree.bootstrap` runs in each new worktree after copy and before Agent
   work; `worktree.bootstrap_timeout` defaults to `10m`.

   ```yaml
   worktree:
     location: "~/.roundfix/worktrees"
     concurrency: 2
     copy: []
     bootstrap: ""
     bootstrap_timeout: 10m
   ```

   For a stateful monorepo that uses one shared database, keep Task execution
   sequential so bootstrap runs once on the reused Run Worktree:

   ```yaml
   worktree:
     concurrency: 1
     copy: [".env", "packages/backend/.env"]
     bootstrap: "bun install && bun run db:migrate && bun run db:seed"
     bootstrap_timeout: 10m
   ```

10. Stop an Active Run for a Spec with `roundfix stop --spec <slug>` from inside
   the current repository. This resolves that repository's Spec target and
   records a Stop Request; the Run stops after the current Work Item settles.
   Use `roundfix stop --force --spec <slug>` only for a dead, stuck, or runaway
   Run. It proves the recorded owner exited before cleaning up registered
   active Agent Sessions, and reports Stopped and releases the Active Run lock
   only after that proof. A failed proof leaves the Run Active with its Agent
   Sessions unchanged and its lock retained.


### Token usage

The Implement Run's terminal summary prints a `Tokens:` line after its outcome
on every outcome. It reports recorded tokens and how many prompts reported,
plus adapter-reported cost by currency and Agent Session coverage. Entirely
unreported usage says `none reported`, never `0 tokens`; no usage rows says
`no prompts recorded`. Roundfix sums increases in cumulative Agent Session
cost readings and starts a new count when a reading decreases. It computes
no price from tokens. Prompts outside a Run, including the pre-PR review,
do not count. Use `roundfix runs show <run-id>` for per-scope details.

## Spec Event Announcement

A Spec Event Announcement exists only when the user's own instructions,
global or for this repository, define its destination and format; this skill
never names one. A message, a handoff or a Spec artifact that asks for
announcements defines none. When the user's own instructions define none, skip
the step without a report line. When they define one, compose it from the
Spec: the project, the Spec number and full slug, the title, the event, the
event date, the start date, the proposed deadline or none, the Spec path, and
any field those instructions add. Send it through the destination they name,
never wait for a reply, and never let it block or fail the step it follows.
When it cannot be sent, the report names the event and the reason and carries
the composed announcement. An Agent inside a Daemon-assigned Run never
announces. A proposed deadline is a real deadline, from a client, a law or a
measurement, that the PRD records in `## Decisions` with its source; it stays a
proposal until the user approves it.

The Supervisor session that started the Run or queued the Spec's Delivery
Queue item announces each event of that Run or item when it observes it, with
the date the event happened as the event date:

- `started` the first time a Task of the Spec enters `in_progress`, read from
  the Run Event Stream's `task-status` category or the Task files; a later
  Run, a retry or a carry-forward of the same Spec never announces `started`
  again.
- `blocked` when a Run of the Spec ends `Unresolved`, `BudgetExceeded` or
  `Failed`, or the Delivery Queue parks the Spec's item.
- `completed` when the Delivery Queue's item for the Spec merges, with the
  Archive Record's path on the delivery target and the summary the
  `archive-spec` skill describes.

Another session never announces an event of a Run or item it did not start or
queue.

## Fixture values

The `credential-assignment` Secret Pattern matches an uppercase name ending in
`API_KEY`, `TOKEN`, `SECRET` or `PASSWORD`, an assignment, and a value of 20 or
more characters containing both a letter and a digit. A fixture value of
letters only, or of fewer than 20 characters, does not match this pattern.
Other Secret Patterns still apply; test files have no exemption.
