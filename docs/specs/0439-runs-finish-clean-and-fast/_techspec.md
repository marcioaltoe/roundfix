---
spec: 0439-runs-finish-clean-and-fast
prd: _prd.md
created: 2026-12-09
---

# A Run records where its time goes, and one report shows it per repository and per machine — Technical Spec

## Executive Summary

Schema version 24 of the Run Database adds two tables: `run_time_ledgers`, one row per Implement Run with how it was started, its Machine Label, its Repository Identity and its checkout, and `run_time_spans`, one row per Run Time Span. It also adds two columns to `delivery_queue_items`, where every Delivery Retry records when it happened and adds one to a total, so a Run's origin comes from the retry itself and not from the count the retry limit reads. The Daemon, the `roundfix implement` process and the Delivery Queue owner hand finished spans to one best-effort batching writer in `internal/store`. `roundfix runs report` reads the two tables and the `runs` table through the reader that never migrates and prints the Delivery Report as text or as `roundfix/delivery-report/v1` JSON. The primary trade-off is durability for speed: a span is written after its interval ended, by a goroutine that drops what it cannot write, so a crash or a locked database loses spans, and the loss shows as unattributed time. The second trade-off is the schema bump: a binary older than this Spec refuses the migrated database, as with every schema bump.

## Project Constraints

- Identifier strategy: applicable — no identifier scheme is minted. Ledger rows key on the existing Run id, a span that precedes its Run joins it by a natural key (checkout directory, Spec slug and the time the start attempt began), and a repository is named by the Repository Identity (ADR-0421: "it is the same in every full clone"). Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work reads and writes the local Run Database and User Config and adds no endpoint, credential or network call. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0475 is this Spec's decision, and ADR-0255, ADR-0357, ADR-0214, ADR-0008, ADR-0342 and ADR-0421 bind the design as the PRD records. ADR-0038, ADR-0098, ADR-0127, ADR-0136, ADR-0266, ADR-0298, ADR-0335, ADR-0398 and ADR-0452 stay listed only to record that the Spec measures what they decided and changes none of it. ADR-0030, ADR-0033, ADR-0182, ADR-0279, ADR-0290, ADR-0296, ADR-0301, ADR-0361, ADR-0362, ADR-0363, ADR-0395, ADR-0420 and ADR-0426 cite a listed ADR, and ADR-0225 is cited under Risks for a fact of delivery; all fourteen are listed only to record why they do not apply to the design. ADR-0450 binds the record a Delivery Retry now leaves on its item: a retry that fails its owner proof restores that record with the rest of the item. `## ADR Alternatives` relates each. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: the Roundfix skill, a plugin declaration, gains the text that describes the report, the ledger and the Machine Label. express maintainer authorization: recorded — the Praetor's grant of 2026-12-09, ai-memory message 01a25bdf-926d, approved in the operative record. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`; Spec-contained authorization record: `docs/specs/0439-runs-finish-clean-and-fast/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/runs.md`, `.agents/skills/roundfix/references/storage.md`.

The four bounded files are every Governed Path among the 58 paths this design touches, measured with `speccheck.GovernedPath` in a `go test -overlay` probe. The plan review of 2026-12-09 added three of the 58, `internal/store/delivery.go` and the new test files `internal/store/delivery_retry_record_test.go` and `internal/delivery/run_origin_test.go`, and the same probe reports none of the three as a Governed Path. The record also needs three sanctioned regenerations: `make skills-sync` (outputs `skills/roundfix/SKILL.md`, `skills/roundfix/references/runs.md`, `skills/roundfix/references/storage.md`), `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` (outputs both `SKILL.md` files and `skills/testdata/owned-skill-versions.json`) and `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` (output `docs/references/behavior-surfaces.json`). No Makefile, CI workflow, Go module file, lint configuration, Project Config, CLI contract test file or public-docs contract test change is proposed.

## System Architecture

Existing modules are extended; one package is new.

- **Ledger tables** (`internal/store/store.go`, new `internal/store/time_ledger.go`). Migration case 23 creates both tables, and the fresh schema and the tails of the older cases gain them. The same case adds the columns `retries_total` and `retried_at` to `delivery_queue_items`. Both reference `runs(id)` with `ON DELETE CASCADE`, so `RemoveRetainedRun` removes a Run's ledger with no new statement.
- **Ledger writer** (new `internal/store/time_ledger_writer.go`, beside `journal_writer.go`). One goroutine takes spans from a bounded queue and commits them in batches through `withWriteTx`. It is the only code that writes the two tables.
- **Machine Label** (`internal/config/config.go`). `runs.machine_label` joins the User-Config-only keys of the `runs` section; a resolver returns the label, else the host name, else `unknown`.
- **Retry record** (`internal/store/delivery.go`). `RetryDeliveryQueueItem` writes the instant of the Delivery Retry and adds one to the item's total in the statement that already moves the item, and `RevertDeliveryQueueItemRetry` restores both. The queue owner reads them when it starts the item's Run.
- **Recording sites.** The table below names each. `internal/daemon` gets a recorder on `TaskPlan` (a pointer field beside `verificationGate` and `runBudget`, created in `TaskCycle`), fed through a new `Dependencies.TimeLedger`. `internal/cli/implement.go` opens the ledger after `CreateRun` and times the profile proofs. `internal/delivery/engine.go` times the Run Slot Wait and hands the runner the item's retry record, from which the runner tells the child how the Run was started.
- **Run-less sweep** (`internal/store/run_retention.go`, called from `internal/cli/run_retention.go`). Spans with no Run that ended before the Run Retention cutoff are deleted in the same sweep. The `Rows` line of `roundfix gc` and the stderr line of the start sweep keep their fields.
- **Delivery Report** (new package `internal/deliveryreport`, new `internal/cli/runs_report.go`). The package is a pure function from rows to a report value and its two renderings; the command parses flags, resolves the scope, reads the rows through `store.OpenReader` and prints.

| Kind (stored value) | Site | Process | `detail` | `result` |
| --- | --- | --- | --- | --- |
| `run_slot_wait` | `delivery.(*Engine).waitRunSlot`, one span per wait | queue owner | — | `slot_acquired`, `expired`, `queue_deadline`, `stopped` |
| `profile_proof` | each `proveProfileSelectionWithRetry` call, retry waits included | `roundfix implement` | the profile selection | `passed`, `failed` |
| `pre_work_probe` | `probeCommandsForRun` call in `verifyTaskPreWork` | Daemon | — | `passed`, `failed` |
| `agent_work` | `runAgentSession` in `runTaskAgent` (attempt 1) and `repairTaskVerification` (attempt 2) | Daemon | — | — |
| `capacity_wait` | the waiting branch of `acquireRunVerificationCapacity` and of `acquireMachineVerificationCapacity` | Daemon | `run`, `machine` | — |
| `declared_verification` | each command of `runVerificationAttempt` that is not the repository Verification command | Daemon | — | `passed`, `failed` |
| `repository_verification` | each repository Verification command of `runVerificationAttempt` | Daemon | `pre_work`, `settlement`, `qa_gate`, `integrated` | `passed`, `failed` |
| `qa_gate` | in `runQAGate`: each `runAgentSession`, the mechanical stage, and the report checks up to `settleQAVerdict` | Daemon | `agent`, `checks` | — |

A new field on `verificationAttemptRequest` carries the place of a repository Verification, because today only the free-text `Step` tells the four call sites apart and the settlement site leaves it empty. A capacity wait is recorded only when the fast path did not acquire.

```mermaid
flowchart LR
  Y[roundfix deliver retry] -->|retried_at, retries_total| O[queue owner: Run Slot Wait]
  O -->|ROUNDFIX_RUN_START| I[roundfix implement: profile proofs, CreateRun]
  I --> D[Daemon: kinds 3 to 8]
  O --> W[TimeLedgerWriter]
  I --> W
  D --> W
  W --> T[(run_time_ledgers, run_time_spans)]
  T --> R[roundfix runs report]
```

## Implementation Design

### Interfaces

```go
// internal/store/time_ledger.go
type TimeSpan struct {
	RunID, SpecSlug                         string // RunID is empty before a Run exists
	RepositoryID, CheckoutDir, MachineLabel string
	StartAttemptAt                          time.Time // run_slot_wait and profile_proof only
	Kind, Detail                            string
	TaskID                                  string
	Batch, Attempt                          int
	StartedAt, EndedAt                      time.Time
	Result, Command, Signature              string
	RepeatedRunID                           string
	RepeatedAttempt                         int
	LateSignature                           func() string // run by the writer when Signature is empty
}

type TimeLedger struct {
	RunID, SpecSlug, StartedBy              string // direct, delivery_queue, delivery_retry
	DeliveryRetries                         int
	StartAttemptAt                          time.Time
	MachineLabel, RepositoryID, CheckoutDir string
}
```

```go
// internal/store/time_ledger_writer.go
func NewTimeLedgerWriter(store *Store) *TimeLedgerWriter
func (writer *TimeLedgerWriter) Begin(ledger TimeLedger) // header row, then adoption
func (writer *TimeLedgerWriter) Record(span TimeSpan)    // never blocks, never fails
func (writer *TimeLedgerWriter) Close(ctx context.Context)

// internal/store/time_ledger.go, read side and sweep
func (store *Store) ReportRuns(ctx context.Context) ([]ReportRun, error) // every Implement Run, with its ledger when it has one
func (store *Store) ReportTimeSpans(ctx context.Context, since, until time.Time) ([]TimeSpan, error)
func (store *Store) RemoveRunlessTimeSpans(ctx context.Context, cutoff time.Time) (int64, error)
```

```go
// internal/store/delivery.go: DeliveryQueueItem gains the record of its Delivery Retries
RetriesTotal int       // every Delivery Retry of the item, counted against the retry limit or not
RetriedAt    time.Time // the latest of them; zero when the item had none

// internal/daemon: Dependencies.TimeLedger; nil records nothing
type TimeLedger interface{ Record(span store.TimeSpan) }

// internal/delivery: CandidateRunner gains the start information
type RunOrigin struct {
	RetriedAt       time.Time // the item's latest Delivery Retry; zero when it had none
	DeliveryRetries int       // the item's retries_total
	AttemptAt       time.Time
}

// StartedBy returns delivery_retry or delivery_queue by invariant 12. latestRun is the
// creation time of the Spec's latest Implement Run, zero when the Spec has none.
func (origin RunOrigin) StartedBy(latestRun time.Time) string

RunSpec(ctx context.Context, gitRoot, specSlug string, origin RunOrigin) (RunResult, error)

// internal/deliveryreport
func Build(input Input) Report
func (report Report) WriteText(out io.Writer) error

// internal/config
func MachineLabel(cfg Config, hostname func() (string, error)) string
```

The recorder handed to the Daemon and to the delivery engine is bound by `internal/cli` to the Run or the queue: it fills the Run id, the Spec slug, the Repository Identity, the checkout directory and the Machine Label, so neither package resolves them.

```text
1. A span row is written once, after its interval ended. Only adoption updates a row, and only its run_id.
2. Record does no I/O and takes no lock a database transaction holds. With the writer stalled, 1,000 calls return in under 100 ms together.
3. The queue holds 1,024 spans. A span that arrives at a full queue is dropped.
4. The writer commits when 256 spans wait or 2 s after the first one, in one transaction. A transaction that fails drops its spans and is not retried.
5. No ledger call returns an error to a Run, a queue or a command. Close waits at most 2 s, after the Run's terminal state is written.
6. LateSignature runs on the writer's goroutine, never on a goroutine of the Run.
7. The report opens the Run Database with OpenReader and writes nothing under Roundfix Home.
8. Figures are never summed across Repository Identities or across Machine Labels.
9. Kind seconds are the sum of the durations of that kind's spans. Unattributed seconds are a terminal Run's elapsed time minus the union of its spans clipped to that time. A share divides by the sum of all kind seconds plus the unattributed seconds.
10. A median and a 90th percentile are the nearest-rank values of the ascending list.
11. Sections order by Repository Identity, then Machine Label, then Spec slug; signatures by Runs, then failures, both descending, then signature.
12. A Run the queue starts is delivery_retry when its item has a Delivery Retry and no Implement Run of the Spec was created at or after that retry's instant. Every other start by the queue is delivery_queue. The retry count that the retry limit reads takes no part in the origin or in the count the ledger records.
13. Every Delivery Retry that RetryDeliveryQueueItem writes sets retried_at and adds one to retries_total in the statement that moves the item, counted against the retry limit or not. A reverted retry restores both. No other write changes them.
14. Every RunSpec call of one start attempt, the call after a Run Slot Wait included, gets the item's RetriedAt and RetriesTotal in its RunOrigin. A refused start creates no Run, so the calls of one attempt decide the same origin.
```

Invariants 2 to 5 are the performance bound: the ledger adds no database write and no file read to a goroutine of a Run, at most one small transaction every 2 s to the machine-wide write lock, and at most 2 s to the exit of a process whose Run has already ended.

### Data Models

`run_time_ledgers`: `run_id` (primary key, references `runs(id)`, cascade), `started_by`, `delivery_retries`, `start_attempt_at`, `machine_label`, `repository_id`, `checkout_dir`, `created_at`. An Implement Run has a ledger when it has this row.

`run_time_spans`: integer `id`; `run_id` (nullable, references `runs(id)`, cascade); `spec_slug`, `repository_id`, `checkout_dir`, `machine_label` (all not null); `start_attempt_at` (nullable); `kind`, `detail`; `task_id`, `batch`, `attempt`; `started_at`, `ended_at`; `result`, `command`, `signature`, `repeated_run_id`, `repeated_attempt`. One index on `run_id`, one partial index on `started_at` where `run_id` is null. Times are UTC text written by `formatTime`, as in every other table; `checkout_dir` is the Run's `repository_root`.

Adoption joins a span that precedes its Run in both directions, so the order of the two writers does not matter: `Begin` sets `run_id` on every Run-less span with the ledger's checkout directory, Spec slug and start attempt time, and a Run-less span is inserted with the `run_id` of the ledger that has the same three values, when one exists.

`delivery_queue_items` gains `retries_total` (integer, not null, default 0) and `retried_at` (text, not null, default empty; a UTC time written by `formatTime`). `RetryDeliveryQueueItem` sets `retried_at` from the store's clock and adds one to `retries_total` in the statement that already moves the item, for every Delivery Retry it writes: one counted against the retry limit, and one that is not, which is a retry from a `runtime-infrastructure` or a `disk-full` park. `RevertDeliveryQueueItemRetry` restores both from the item as it was before the retry (ADR-0450). A Delivery Retry that finds its item merged outside the queue records the merge through `RecordDeliveryQueueItemMerged`, starts no Run and writes neither column. `retry_count` keeps its meaning and its writers: it is the number the retry limit reads, and the ledger reads none of it. `UpdateDeliveryQueueItem` writes neither column, and no command prints them.

`ROUNDFIX_RUN_START` is the start information the queue owner puts in the environment of the `roundfix implement` child: origin, Delivery Retry count and start attempt time, separated by single spaces. An absent or malformed value means a direct start with the child's own start time. The origin follows invariant 12: the engine hands the runner the item's `RetriedAt` and `RetriesTotal` in `RunOrigin`, and the runner, which already reads the Spec's latest Implement Run before it starts the child, calls `RunOrigin.StartedBy` with that Run's creation time. The Delivery Retry count is `retries_total`. So the first Run after a Delivery Retry is `delivery_retry` whether or not the retry was counted, and a later start of the same item with no new retry, as when an owner stopped or died and another one resumes the item, is `delivery_queue` whatever the item's counts are.

`runs.machine_label` accepts 1 to 64 characters of letters, digits, `.`, `_` and `-`, starting with a letter or a digit. A value in Project Config is removed with the existing warning. The label is read once per process and copied into each row.

### API Contracts

1. API Contract: `roundfix runs report [--all] [--spec <slug>] [--since <YYYY-MM-DD>] [--until <YYYY-MM-DD>] [--format <text|json>]`. `--until` defaults to the start of the next UTC day and `--since` to 14 days before `--until`; both bound `runs.created_at`, the first inclusive and the second exclusive, and both are parsed and refused as `runs causes` parses and refuses its own. The scope is the repository of the current checkout, found by its Repository Identity, or with `--all` every repository in the Run Database. Outside a Git repository the command fails with `runs report requires a Git repository` and exit 2, with or without `--all`. Exit codes: 0 for a report, including an absent Run Database or an empty window; 2 for invalid usage; 1 for an unreadable Run Database, which includes one of another schema version. Only Runs of kind `implement` are read.
2. API Contract: the JSON form, schema `roundfix/delivery-report/v1`, one compact object and one newline. Top level: `schema`, `roundfix_version`, `scope` (`repository` or `all`), `spec` (or null), `window` (`since`, `until`), `records_from` (the date of the oldest Implement Run kept, or null), `repositories`, `unplaced_runs`. Each repository: `repository_id`, `checkouts`, `machines`. Each machine: `machine_label`; `runs` (`started`, `ended`, `running`, `with_ledger`, `without_ledger`); `outcomes` (one count per Run state met, keyed by the state as stored) and `clean_rate`; `specs` (`closed`, `open`, `first_run_clean_rate`, `runs_until_close` with `median` and `p90`, `three_or_more`, `items` with `spec`, `closed`, `runs`, `delivery_retries`, `first_run_clean`); `duration_by_outcome` (`median_seconds`, `p90_seconds`); `time` (`kinds` with `kind`, `seconds`, `share`; `unattributed`; `no_run` by kind); `verification` (`repository` with `runs_per_run` and `seconds_by_place`, `declared_seconds`, `pre_work_probes` with `per_batch_median`, `per_batch_max`, `seconds`, `profile_proofs` with `per_run`, `seconds`, `capacity_wait_seconds` by capacity); `repeated_failures` (`runs`, `unresolved_runs`, `signatures` with `signature`, `command`, `spec`, `task`, `runs`, `failures`, at most ten). A rate is a number from 0 to 1, or null when nothing divides it. An added key does not change the version.
3. API Contract: the text form. It holds every figure of the JSON form, in the order of the PRD's User Experience: a header line with the window, the scope and the Roundfix version; `Records exist from <date>.` when the window starts earlier; then per repository its identity and checkout directories, and per Machine Label the Runs, outcomes, Specs, time, Verification and repeated-failure lines. A window with no Implement Run prints `No Implement Run started in the window.` under the header. Seconds are whole in the text form and carry milliseconds in the JSON form; a rate prints as a percentage with one decimal; the text form prints the first 16 hexadecimal characters of a Repository Identity and the JSON form the whole digest. The block below shows the layout with invented figures; the implementing Task's test pins every line.

   ```text
   Delivery Report: window 2026-11-25..2026-12-09 UTC, this repository, roundfix 0.156.0
   Records exist from 2026-11-27.

   Repository 3f9c2a1b7d4e5f60
     checkout /Users/m/dev/roundfix
   Machine mini
     Runs: 40 started, 38 ended, 2 running; 36 with a ledger, 4 without
     Outcomes: Clean 22, Unresolved 9, Failed 4, Stopped 2, Budget Exceeded 1; Clean rate 57.9%
     Specs: 12 closed, 3 open; first Run Clean 41.7%; Runs until close median 2, p90 5; 4 needed 3 Runs or more
       0431-example closed, 3 Runs, 1 Delivery Retry, first Run Unresolved
       0433-other open, 2 Runs, 0 Delivery Retries, first Run Failed
     Duration: Clean median 2470s, p90 4320s; Unresolved median 3100s, p90 5200s
     Time, 36 Runs with a ledger:
       run_slot_wait 1234s 4.1%
       profile_proof 310s 1.0%
       pre_work_probe 95s 0.3%
       agent_work 14800s 49.2%
       capacity_wait 312s 1.0%
       declared_verification 700s 2.3%
       repository_verification 10510s 34.9%
       qa_gate 1249s 4.1%
       unattributed 900s 3.0%
       no Run: run_slot_wait 120s, profile_proof 14s
     Verification: repository 6.2 per Run, pre_work 310s, settlement 9000s, qa_gate 800s, integrated 400s; declared 700s
     Probes: pre-work per Batch median 1, max 2, 95s; profile proofs 2.0 per Run, 310s
     Capacity wait: run 12s, machine 300s
     Repeated failures: 7 Runs, 5 ended Unresolved
       4 Runs, 9 failures, 0431-example/task_02, make verify, 9f8e7d6c5b4a
   ```
4. API Contract: `runs.machine_label` in User Config, as Data Models states. `roundfix runs --help` and the root usage list the new subcommand; `--all` and `--format` name it beside the commands they already serve, and `--spec` is new under `runs`.

A Run without a ledger is counted under the Machine Label the reporting machine resolves now, because a Run Database never leaves its machine, and `without_ledger` says how many they are. Its repository is the identity of a ledger with the same checkout directory, else the identity computed from the checkout when it still exists, else the Run counts in `unplaced_runs`. Runs until a Spec closes, and its Delivery Retries, are counted over every Implement Run of the Spec the database keeps, not only those of the window; the Delivery Retries of a Spec are its Runs, up to and including the closing Run, whose ledger records `delivery_retry`. That is the PRD's "Delivery Retries that started a Run", and it does not depend on the counters of a queue, which a new queue starts again at zero. A Run without a ledger adds none. A Run state outside the five the PRD names is counted under its own name.

### Surface Transcripts

1. Surface Transcript: the help of the new subcommand.

   ```transcript
   $ roundfix runs report --help
   stdout:
   Usage:
     roundfix runs report [--all] [--spec <slug>] [--since <YYYY-MM-DD>] [--until <YYYY-MM-DD>] [--format <text|json>]

   Read-only Delivery Report: how this machine's Implement Runs ended and where their time went.
   Options:
     --all     Every repository in the Run Database, one section each
     --spec    One Spec
     --since   Inclusive UTC date (default: 14 days before --until)
     --until   Exclusive UTC date (default: the day after today, UTC)
     --format  text (default) or json

   Exits 0 for a report, 2 for invalid usage, 1 for an unreadable Run Database.
   stderr:
   exit: 0
   ```

2. Surface Transcript: a date in another form is refused.

   ```transcript
   $ roundfix runs report --since 12/01
   stdout:
   stderr:
   roundfix: runs report failed: --since must be a date in YYYY-MM-DD form, got "12/01"
   Run 'roundfix runs report --help' for usage.
   exit: 2
   ```

3. Surface Transcript: an end before the start is refused.

   ```transcript
   $ roundfix runs report --since 2026-12-02 --until 2026-12-01
   stdout:
   stderr:
   roundfix: runs report failed: --until must be after --since
   Run 'roundfix runs report --help' for usage.
   exit: 2
   ```

4. Surface Transcript: an unknown format is refused.

   ```transcript
   $ roundfix runs report --format xml
   stdout:
   stderr:
   roundfix: runs report failed: unknown --format "xml"; use text or json
   Run 'roundfix runs report --help' for usage.
   exit: 2
   ```

The three refusals copy the lines `roundfix runs causes` printed for the same arguments on 2026-12-09 with Roundfix 0.155.3, with the subcommand's name changed. No transcript reads the Run Database: see the first risk.

## Coverage Map

- Goal 1 → ledger tables, ledger writer, recording sites
- Goal 2 → Delivery Report, API Contracts 1 to 3
- Goal 3 → Machine Label, Repository Identity on every row, invariants 8 and 11
- Goal 4 → Delivery Report `time` and `specs` figures per Machine Label
- Goal 5 → invariants 2 to 6
- Story 1 → recording sites, Delivery Report `time`
- Story 2 → Delivery Report `outcomes` and `specs`
- Story 3 → Machine Label, Repository Identity, invariant 11
- Story 4 → `run_time_spans` failure columns, Delivery Report `repeated_failures`
- Story 5 → `repository_verification` spans by `detail`, Delivery Report `verification`
- Story 6 → API Contract 2
- Core Feature 1 → `run_time_ledgers`, `run_time_spans`
- Core Feature 2 → the kind table of System Architecture
- Core Feature 3 → `result`, `command`, `signature`, `repeated_run_id`, `repeated_attempt`; `LateSignature`
- Core Feature 4 → invariants 1 and 9; one worker goroutine records a Task's spans in sequence
- Core Feature 5 → Run-less spans, adoption, `result` of a wait or a proof
- Core Feature 6 → `run_time_ledgers.started_by` and `delivery_retries`, `ROUNDFIX_RUN_START`, `delivery_queue_items.retried_at` and `retries_total`, invariants 12 to 14
- Core Feature 7 → `runs.machine_label`, `config.MachineLabel`, `machine_label` on both tables
- Core Feature 8 → `repository_id` and `checkout_dir` on both tables
- Core Feature 9 → cascade on both tables, `RemoveRunlessTimeSpans`; `PruneTerminalRuns` deletes only `run_events`
- Core Feature 10 → invariants 2 to 6
- Core Feature 11 → `with_ledger` and `without_ledger`; no backfill in migration case 23
- Core Feature 12 → `roundfix runs report`, invariant 7
- Core Feature 13 → API Contract 1, window
- Core Feature 14 → API Contract 1, scope, `--all`, `--spec`
- Core Feature 15 → `repositories[].repository_id` and `checkouts`
- Core Feature 16 → `machines[].machine_label`, invariant 8
- Core Feature 17 → `runs`, `outcomes`, `clean_rate`
- Core Feature 18 → `specs`; `items[].delivery_retries` counts the Runs, up to and including the closing Run, whose `started_by` is `delivery_retry`
- Core Feature 19 → `duration_by_outcome`, `time`, `runs.with_ledger`
- Core Feature 20 → `verification`
- Core Feature 21 → `repeated_failures`
- Core Feature 22 → `records_from`, `without_ledger`, `unplaced_runs`
- Core Feature 23 → API Contracts 2 and 3, invariants 10 and 11
- Core Feature 24 → `internal/deliveryreport` is pure Go with no platform branch
- Core Feature 25 → no change to `runs list`, `runs show`, `runs causes`, `events` or to any Run Event
- Core Feature 26 → `docs/user-guide/commands/runs.md`, `docs/user-guide/configuration.md`, the Roundfix skill's `runs` and `storage` references
- Core Feature 27 → `CONTEXT.md`
- Success Metric 1 → `roundfix runs report --all`, `time.kinds`
- Success Metric 2 → `time.unattributed` and invariant 9
- Success Metric 3 → `outcomes`, `specs`, `repeated_failures`, `time`, `verification`, `machine_label`
- Success Metric 4 → `clean_rate`, `runs_until_close.median`, `time.kinds`
- Success Metric 5 → invariant 5 and the Daemon test of a failing recorder

Deviations from the PRD:

- Core Feature 3: a failed pre-work probe records the first command the probe found vacuous or could not observe and no diagnostic signature, because a probe's finding has no failure diagnostic to sign.
- Core Feature 21: repeated failures are read from the ledger alone, so a Run without a ledger adds none; `without_ledger` beside the figures says how many Runs that leaves out.

## Absence Evidence

1. `run_time_ledgers` and `run_time_spans` tables, with `RemoveRunlessTimeSpans` — command: `grep -rEn --include='*.go' --include='*.md' -e 'run_time_spans|run_time_ledgers|RemoveRunlessTimeSpans' internal skills .agents/skills docs/user-guide CONTEXT.md`; result: no match. `grep -n -iE 'duration|elapsed|_seconds' internal/store/store.go` also matches nothing: no column of the schema holds a duration.
2. `store.TimeLedgerWriter` and the Daemon recorder — command: `grep -rEn --include='*.go' -e 'TimeLedger|TimeSpan' internal`; result: five lines, all `batchTimeSpan` in `internal/tui/cockpit.go`, a first-to-last Run Event range the Cockpit derives for display and stores nowhere. `grep -rn --include='*.go' 'waited_seconds' internal` finds the only recorded duration, a payload field of one `daemon.status` event in `internal/daemon/task_engine.go`, and its test.
3. `runs.machine_label` and `config.MachineLabel` — command: `grep -rEn --include='*.go' --include='*.md' --include='*.yml' -e 'machine_label|MachineLabel|os\.Hostname' internal skills .agents/skills docs/user-guide CONTEXT.md`; result: no match; no code reads the host name.
4. `ROUNDFIX_RUN_START` and `delivery.RunOrigin` — command: `grep -rn -iE --include='*.go' 'ROUNDFIX_RUN_START|started_by|StartedBy|start_origin|StartOrigin|RunOrigin' internal`; result: no match; `deliveryCommandEnvironment` in `internal/cli/deliver_workflow.go` only rewrites `HOME`.
5. `internal/deliveryreport`, `roundfix runs report` and `roundfix/delivery-report/v1` — command: `grep -rEn --include='*.go' --include='*.md' --include='*.json' -e 'runs report|runsReport|deliveryreport|delivery-report' internal skills .agents/skills docs/user-guide CONTEXT.md`; result: two matches, both the words "runs reported" in a GitHub page-size error of `internal/delivery/github.go` and its test. `roundfix runs --help` lists `list`, `show` and `causes` only.
6. `delivery_queue_items.retried_at` and `retries_total`, with `RunOrigin.StartedBy` — command: `grep -rn -iE --include='*.go' 'retried_at|retries_total|RetriedAt|RetriesTotal' internal`; result: no match. The only record a Delivery Retry leaves on its item today is `retry_count`, which `RetryDeliveryQueueItem` in `internal/store/delivery.go` raises by one, and by zero after a `runtime-infrastructure` or a `disk-full` park.

## ADR Alternatives

- ADR-0475: the design is its decision. It takes none of the five rejected options: durations are rows and not Run Events, they are recorded and not derived at read time, no command reads another machine, the label can be configured, and a repository is named by its identity.
- ADR-0255: Run Retention still removes the Run whole by cascade and the two new tables join that cascade; the new key is User Config only, as its retention key is. It rejected a value that turns retention off, and the ledger adds none.
- ADR-0357: the report does not join the Read-Only Run Commands. It follows the rejected option's own outcome for `runs causes`: it requires a repository.
- ADR-0214: `runs causes`, its classes and its schema are unchanged; the report ranks signatures and classifies nothing, so it does not take the rejected model judgment.
- ADR-0008: no Run Event kind or payload field is added, so no reader meets anything to skip; the rejected normalized payload is not taken, because the ledger is not a payload.
- ADR-0342: the repository Verification at settlement runs as before; the design only times it, and takes none of the rejected ways of skipping it.
- ADR-0421: the ledger and the report name a repository by its digest; the rejected remote, checkout path and configured identifier are not used as the key, and the checkout path is kept only as a listed fact.
- ADR-0038: not applicable to the design's choices: the single Verification repair is timed as attempt 2 and stays single.
- ADR-0098: not applicable: the journal's batches and its durability are unchanged; the ledger writer is a second writer with a weaker guarantee that ADR-0475 decides.
- ADR-0127: not applicable: it is about process residue, which belongs to the Idea's second Spec.
- ADR-0136: not applicable: the signature it defines is stored as computed and its matching is unchanged.
- ADR-0266: not applicable: it is about signals and the build cache.
- ADR-0298: not applicable: the proof attempts and their backoff are unchanged and fall inside one span.
- ADR-0335: not applicable: the fallback it decides is unchanged and falls inside the span of the turn.
- ADR-0398: not applicable: a Delivery Retry returns its item to the same stage as before; it also writes its instant and one more retry on the item, and the ledger records them.
- ADR-0450: the design follows its decision. A Delivery Retry that fails its owner proof still restores the parked item, and `retries_total` and `retried_at` join what the revert restores. It takes neither rejected option: the owner still does not record the Run at its start, which is why the origin compares the retry's instant with the Spec's latest Implement Run and clears no marker, and no stopped Queue Owner is restarted automatically.
- ADR-0452: not applicable: no verification lane, Gate Time Rule or CI job changes.
- ADR-0030: not applicable: it is about Agent log files.
- ADR-0033: not applicable: it prunes `run_events` only, and the ledger tables are not part of the journal.
- ADR-0182: not applicable: what a Task settles on is unchanged; the ledger times the settlement and checks nothing.
- ADR-0225: not applicable to the design: how a queue item's binary is chosen is unchanged. Its rule is why the Run of this Spec records no ledger, as the first risk says.
- ADR-0279: not applicable: it decides what `roundfix deliver status` reports about a Queue Owner, and status prints neither new item column and reports as before.
- ADR-0290: not applicable: it reclaims Item Binaries and Run Worktrees; the ledger is a record of the Run row it already keeps until Run Retention.
- ADR-0296: not applicable: the storage report enumerates tables from `sqlite_schema`, so the new tables are accounted for with no change.
- ADR-0301: not applicable: it is about the Artifact Root of a Run.
- ADR-0361: not applicable: the Secret Match and its Settlement Check are unchanged and are not a ledger kind.
- ADR-0362: not applicable: the report finds its Git root through the loader `runs causes` uses.
- ADR-0363: not applicable: `runs list` and the short Run id are unchanged.
- ADR-0395: not applicable: it decides which stops park an item and that a stopped owner's record is kept; no stop, park or owner record changes.
- ADR-0420: not applicable: it decides where the corrections record lives. It rejected Run Database tables for that record; the ledger is another record, kept in the Run Database so that the cascade removes it (ADR-0475: "it leaves with its Run when Run Retention removes the Run whole").
- ADR-0426: not applicable: the Corrections Report is unchanged; the Delivery Report reads no Archive Record and no Git ref.

## Integration Points

- Git, through `baseline.InspectRepositoryIdentity`: two subprocesses, once per `roundfix implement` process and once per queue, and once per distinct checkout of Runs without a ledger in the report. In `roundfix implement` it runs beside the profile proofs and is joined before `CreateRun`; when it fails, that process records nothing.
- The operating system's host name, through `os.Hostname`, once per process.
- `roundfix deliver retry` and the queue owner, through `retried_at` and `retries_total` on the item: the retry writes them in the Run Database and the owner reads them at the item's next start.
- The queue owner and its child, through `ROUNDFIX_RUN_START` in `deliveryCommandEnvironment`. No other process boundary changes.

## Testing Approach

All seams exist except the two named as new.

- `internal/store`: `openTestStore` and `Store.now` for the tables, adoption in both orders, the cascade through `RemoveRetainedRun`, the Run-less sweep and the migration, with a sibling of `TestMigrateAddsRunRetentionSweeps` that starts at version 23 and a second migration test for the two columns of `delivery_queue_items`. The existing retry seams of `delivery_retry_test.go` prove the retry record: a counted retry and a retry from each uncounted park set the instant and add to the total, a reverted retry restores both, and an item update keeps them. `TestDurableTableLifecyclePolicyCoversEveryTable` needs one row per new table in `docs/user-guide/run-database-lifecycle.md`. New seam: the writer takes its commit function as an unexported field, so a test stalls or fails it and asserts invariants 2 to 5.
- `internal/config`: the template, validation and User-Config-only tests beside those of `runs.max_verifying`; the new template line goes after the `max_verifying` lines, which `machine_verification_config_test.go` asserts adjacent to `max_active`.
- `internal/daemon`: the existing `TaskCycle` harness with its fake Runner and Verifier and `Dependencies.Now`. New seam: `Dependencies.TimeLedger`, given a capturing recorder. Tests assert the kinds and their order for a Task with a repair, a QA gate and an integrated tree, that the spans of one Task do not overlap, and that a Run with a recorder that drops everything ends with the same outcome, Task results and verdict events as a Run with a working one (Success Metric 5).
- `internal/delivery`: the fake `Clock` and sleeper; one test per way a Run Slot Wait ends; the `RunOrigin` passed to the runner for a first start, for a start after a counted and after an uncounted Delivery Retry, and for the call after a Run Slot Wait; and a table over `RunOrigin.StartedBy` for invariant 12.
- `internal/cli`: `runs_report_test.go` on the model of `runs_causes_test.go`: a seeded Run Database, exact stdout, the JSON shape, the unchanged hash of Roundfix Home, the help, the refusal outside a Git repository and exit 1 for another schema version. `implement` tests cover the header, the origin read from the environment and the Run-less proofs of a refused or failed start. Two queue-owner tests seed the Run Database and read the child's environment: the first Run after an uncounted Delivery Retry, with `retry_count` at zero, is `delivery_retry`, and the Run a resuming owner starts for an item whose retry an Implement Run already followed, with `retry_count` above zero, is `delivery_queue`.
- `internal/deliveryreport`: table-driven unit tests over `Build` for every figure, the empty window, two Machine Labels, two checkouts and Runs without a ledger.
- `internal/docscontract`: the three existing tests name the command in the skill and the user guide and keep the surface record current; no test file changes.

## Build Order

1. Ledger storage: schema version 24 with both tables and the two retry columns of `delivery_queue_items`, the store functions, `TimeLedgerWriter`, the Run-less sweep in Run Retention, `runs.machine_label` with `config.MachineLabel`, and their documentation in the same step: the two lifecycle rows, the retention text of `docs/user-guide/commands/gc.md`, the key in `docs/user-guide/configuration.md`, the glossary entries Run Time Ledger, Run Time Span and Machine Label, the revised Run Retention entry, and the surface record.
2. In-Run spans: `Dependencies.TimeLedger`, the recorder on `TaskPlan`, the place field on `verificationAttemptRequest`, and the spans of kinds 3 to 8 (depends on: 1).
3. Start path: the record a Delivery Retry writes on its item, `RunOrigin` with `StartedBy` and `ROUNDFIX_RUN_START`, the Run Slot Wait span in the queue owner, the profile proof spans, the ledger header and adoption after `CreateRun`, the writer's lifecycle in `roundfix implement` and `roundfix deliver`, and the binding of the Daemon's recorder (depends on: 1, 2).
4. Delivery Report: `internal/deliveryreport`, `roundfix runs report` with its help, the user guide section, the Roundfix skill's `runs` and `storage` references with the version of the `SKILL.md` pair, the glossary entry Delivery Report, the new `command runs report` entry of `docs/references/skill-coverage.json` and the surface record (depends on: 1, 2, 3).
5. QA gate (depends on: 1, 2, 3, 4).

The order is a line: step 3 binds the recorder that step 2 adds to the Daemon's dependencies, and step 4 documents what both record. Every Governed Path is in step 4.

## Risks & Considerations

- The Run of this Spec and its QA gate run against a Run Database at schema 23. The queue owner starts the item's children with its own binary when the Item Binary would migrate (ADR-0225: "an item binary that migrated it would leave the installed binary unable to open it if the item never merged"), so the Spec's own Run records no ledger, and the built `roundfix runs report` refuses the machine's database with exit 1. QA evidence that reads data must run the built binary with a Roundfix Home of its own; the four Surface Transcripts fail before the database is opened.
- A binary older than this Spec refuses the database once any newer binary has migrated it (ADR-0255: "An older binary refuses the migrated database as it refuses every newer schema."). A queue item built from a base before this Spec is in that position after the release is installed.
- Config decoding is strict, so a binary older than this Spec fails on `runs.machine_label`. The guide tells the operator to set the key only after every Roundfix on the machine carries it.
- An old queue owner with a new child sets no `ROUNDFIX_RUN_START`, so such a Run records `direct`. This lasts while the installed binary is older than the Item Binary.
- An item retried before the installed Roundfix carries this Spec has an empty `retried_at` and a `retries_total` of zero. Its next start records `delivery_queue` with zero retries, and its later retries count from there.
- The origin compares two times of one machine's clock, the retry's and the creation of a Run. A clock set back between a retry and the Run it starts, by more than the time between them, makes the start after that Run read as a retry once more.
- An Implement Run of the Spec that a person starts directly between a Delivery Retry and the owner's start is the first Run since the retry, so the owner's start then records `delivery_queue`.
- Specs 0441 and 0444 deliver after this one, add item columns of their own and change `RetryDeliveryQueueItem` and `runCandidate`. The two columns here are written in the statement that already moves the item and depend on no count rule, so a later rule that leaves a retry uncounted changes neither the origin nor the total.
- Work with no kind stays unattributed: Settlement Checks, worktree setup, commits, integration and the search for an earlier Repeated Failure. Success Metric 2 shows whether a later decision must add a kind.
- The writer shares the machine-wide write lock with the journal. A ledger transaction can delay another writer by its own length, at most once every 2 s; the batch size and the linger bound that.
- A failed profile proof opens the Run Database only to write its spans, where `roundfix implement` opened none before. The open is best effort and its error is ignored.
- A shallow clone has another Repository Identity than a full clone, and a fork shares its parent's, as ADR-0421 records; the report lists the checkout directories so a reader can tell.
- A span holds a command line, a Task id and a profile name and no Spec content, output or secret; nothing leaves the machine.

## Glossary

- not a term: **start attempt** — the time one attempt to start an Implement Run began; a column value that joins a span to its Run, with no behavior of its own.
- not a term: **Run-less span** — a Run Time Span whose Run does not exist; the PRD's Core Feature 5 describes it under Run Time Span.

## Decisions

- Delegated Decision of 2026-12-09: What is the report's subcommand and which flags does it take?
- Delegated Decision of 2026-12-09: Which User Config key names the Machine Label?
- Delegated Decision of 2026-12-09: What does a share of time divide by when Tasks ran at once?
- Delegated Decision of 2026-12-09: Under which Machine Label does a Run without a ledger count?
- The ledger is two tables in the Run Database and not a file under Roundfix Home: the cascade of Run Retention then removes it with its Run, and the report needs no second source (ADR-0475: "The Delivery Report reads the Run Database of the machine it runs on and nothing else.").
- A span is one row written at its end, not a row opened and later closed: one write per span, and no open row to repair after a crash.
- The ledger has its own writer and does not ride the journal's batches: the spans before a Run have no journal, and a ledger failure must not fail an event append.
- The start information crosses to the child in its environment and not by a write of the owner after the Run, because the owner learns the Run id only when the child exits.
- A Verification is timed per command, at the boundary where the Daemon already publishes `started` and `command-passed`, so the repository Verification at settlement is told apart from the declared commands of the same attempt.
- The `Rows` line of `roundfix gc` gains no counter: the ledger rows leave by the cascade, and tests in five files pin that line.
- `internal/deliveryreport` is a new package and not an addition to `internal/runcause`, which holds the cause classifier and reads Archive Records, or to `internal/cli`, where the aggregation could not be tested without a command.
- Plan review of 2026-12-09 by the Praetor (ai-memory 01a25c45-ba19): a Run's origin comes from a record the Delivery Retry itself writes on its item, its instant and a total, and not from `retry_count`. A retry from an environment park or from a `held` park is not counted, and an item with an earlier counted retry starts again with no new retry when its owner restarts; `retry_count` is wrong in both directions. Clarification of 2026-12-31: the maintainer's decision 160 of 2026-12-13 (ai-memory 01a2704b-20f9) narrowed Spec 0438 to Review Notes and deferred its `held` park, so no Delivery Retry starts from a `held` item today; the rule above does not change.
- The record is an instant compared with the Spec's latest Implement Run, not a flag that the first start clears. The owner learns of the Run only when the child exits, so an owner killed during the Run never clears a flag, and the next start would read as a retry again. The comparison needs no write after the retry's own and no read the runner does not already make.
- The Delivery Retries of a Spec are counted from the origins of its Runs and not from the highest count a ledger holds: a new queue starts its items' counters at zero, and a retry that returns an item to review starts no Run.
- No ADR is added: ADR-0475 holds the decision, and the choices above are reversible inside it.
