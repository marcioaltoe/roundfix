---
task: task_01
spec: 0439-runs-finish-clean-and-fast
status: pending
type: data
complexity: high
---

# Task 01: The Run Database keeps a Run Time Ledger with a writer that never blocks, and a Machine Label

## Overview

The Run Database gains the two ledger tables, the functions that read them and sweep their Run-less spans, and the one best-effort writer that every later Task hands spans to. User Config gains `runs.machine_label` and the resolver that falls back to the host name. Nothing records a span yet; the slice is verifiable through the store, config and retention tests and through the documentation of the tables, the key and the retention rule.

## Requirements

1. MUST raise the schema version by one from the version on the Delivery Base (23 when this plan was written) and add `run_time_ledgers` and `run_time_spans` with the columns, the `ON DELETE CASCADE` references to `runs(id)` and the two indexes of the TechSpec's Data Models, in the fresh schema, in a new migration case for the previous version and in the tails that the older migration cases already append, so a database migrated from any supported version has both tables. In the same places, MUST add to `delivery_queue_items` the columns `retries_total` and `retried_at` of the TechSpec's Data Models, with their defaults; this Task writes no value into them and adds no field that reads them.
2. MUST add the types `TimeSpan` and `TimeLedger`, the read functions `ReportRuns` and `ReportTimeSpans`, and `RemoveRunlessTimeSpans`, with the signatures of the TechSpec's Interfaces. `ReportRuns` returns every Run of kind `implement` with its ledger when it has one.
3. MUST define, in one place of the store package, the stored values of the eight kinds, of each kind's `detail` and of each kind's `result`, exactly as the kind table of the TechSpec's System Architecture writes them; later Tasks use these values and never repeat the strings.
4. MUST implement adoption in both directions as the TechSpec's Data Models states: `Begin` sets `run_id` on every Run-less span with the same checkout directory, Spec slug and start attempt time, and a Run-less span inserted after its ledger takes that ledger's `run_id`.
5. MUST add `TimeLedgerWriter` with `NewTimeLedgerWriter`, `Begin`, `Record` and `Close`, holding invariants 1 to 6 of the TechSpec's Interfaces: a span row is written once; `Record` does no I/O, takes no lock a database transaction holds, never blocks and never fails; the queue holds 1,024 spans and drops one that arrives full; a batch commits at 256 spans or 2 s after its first span in one transaction through the store's write transaction, and a failed batch is dropped and not retried; `Close` waits at most 2 s; `LateSignature` runs on the writer's goroutine. The commit function is an unexported field so a test can stall or fail it.
6. MUST delete, in the Run Retention sweep that `roundfix gc` and the start sweep already run, the Run-less spans that ended before the Run Retention cutoff, and keep the fields of the `Rows` line of `roundfix gc` and of the start sweep's stderr line unchanged.
7. MUST add `runs.machine_label` to User Config with `config.MachineLabel(cfg, hostname)`: 1 to 64 characters of letters, digits, `.`, `_` and `-`, starting with a letter or a digit; the label when set, else the host name, else `unknown`. A value in Project Config is removed with the existing `warnIgnoredProjectSetting` warning, as for `runs.max_verifying`. The User Config template writes the key, commented, after the `max_verifying` lines.
8. MUST migrate no existing row into the new tables: a Run recorded before this change has no ledger and nothing is backfilled (PRD Core Feature 11).
9. MUST add the tests named in the Verification below, in the packages they run in; `TestMigrateAddsRunTimeLedgerTables` is a sibling of `TestMigrateAddsRunRetentionSweeps` that starts at the previous version, `TestMigrateAddsTheDeliveryRetryRecordColumns` asserts the two columns of `delivery_queue_items` and their defaults on a database migrated from the previous version and on a fresh one, and the writer tests stall or fail the commit function to prove invariants 2 to 5 (with the writer stalled, 1,000 `Record` calls return in under 100 ms together).
10. MUST document, in the same change: one row per new table in the durable table lifecycle block of the Run Database lifecycle guide, so `TestDurableTableLifecyclePolicyCoversEveryTable` passes; that Run Retention removes a Run's ledger with the Run and removes Run-less spans older than its window, in the Run Retention section of the `gc` guide; and `runs.machine_label`, its default, its form, that it is User Config only, and that an operator sets it only after every Roundfix on the machine carries it, in the configuration guide.
11. MUST write the glossary entries **Run Time Ledger**, **Run Time Span** and **Machine Label** in `CONTEXT.md` through the domain-modeling skill, and revise the **Run Retention** definition so it says that the Run Time Ledger leaves with the Run and that Run-less Run Time Spans leave when they are older than the same window.
12. MUST run `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` after the guide edits and keep the bytes it writes to the surface record.
13. MUST NOT add a Run Event kind or payload field, change `PruneTerminalRuns`, add a counter to the `Rows` line of `roundfix gc`, or record any span from the Daemon, the queue owner or `roundfix implement`; those are later Tasks.
14. Before handing back, MUST run whole each test unit this change touches: the Go packages `./internal/store`, `./internal/config` and `./internal/cli`, and `./internal/docscontract` with the `docscontract` tag (the implement-task skill's handback rule).

## Subtasks

- [ ] Add the two tables to the fresh schema, the new migration case and the older tails.
- [ ] Add the row types, the kind values, the read functions, adoption and the Run-less sweep.
- [ ] Add the batching writer with its stallable commit seam and its tests.
- [ ] Add `runs.machine_label`, its resolver, its template line and its tests.
- [ ] Wire the Run-less sweep into the Run Retention sweep of `internal/cli`.
- [ ] Document the tables, the retention rule and the key; write the glossary entries; record the surface record.

## Acceptance Criteria

- [ ] A database migrated from the previous schema version, and a fresh one, both have `run_time_ledgers` and `run_time_spans`, and `PRAGMA user_version` equals the store's schema version.
- [ ] On both databases `delivery_queue_items` has `retries_total`, an integer that defaults to 0, and `retried_at`, a text that defaults to empty, and an item written before the migration reads those defaults.
- [ ] Removing a Run through `RemoveRetainedRun` removes its ledger row and its spans with no new statement, because the cascade does it. Outside evidence: the SQLite foreign key documentation, section 2, "Foreign key constraints are disabled by default (for backwards compatibility), so must be enabled separately for each database connection." (https://www.sqlite.org/foreignkeys.html); the test opens the store through `openTestStore` so the connection's own setting is what is proven, not a test-only pragma.
- [ ] A Run-less span is adopted whether its ledger is written before or after it, and only when checkout directory, Spec slug and start attempt time all match.
- [ ] The sweep deletes Run-less spans that ended before the cutoff and keeps newer Run-less spans and every span of a Run.
- [ ] With the commit stalled, 1,000 `Record` calls return in under 100 ms together; a full queue and a failed batch drop spans and return no error; `Close` returns within 2 s.
- [ ] `config.MachineLabel` returns the configured label, else the host name, else `unknown`; an invalid value is refused; a Project Config value is ignored with the warning.
- [ ] The lifecycle guide, the `gc` guide, the configuration guide and the glossary hold the text of Requirements 10 and 11.

## Context

- instruction: `docs/adr/0475-a-run-records-where-its-time-went-on-the-machine-that-ran-it-and-each-machine-reports-its-own-runs.md`
- instruction: `docs/adr/0255-run-retention-removes-terminal-runs-whole-and-compacts-incrementally.md`
- instruction: `internal/store/journal_writer.go`
- interface: `internal/store/store.go`
- interface: `internal/store/run_retention.go`
- interface: `internal/store/run_retention_test.go`
- interface: `internal/store/migrate_test.go`
- creates: `internal/store/time_ledger.go`
- creates: `internal/store/time_ledger_test.go`
- creates: `internal/store/time_ledger_writer.go`
- creates: `internal/store/time_ledger_writer_test.go`
- interface: `internal/config/config.go`
- creates: `internal/config/machine_label_test.go`
- interface: `internal/cli/run_retention.go`
- creates: `internal/cli/run_retention_time_spans_test.go`
- interface: `docs/user-guide/run-database-lifecycle.md`
- interface: `docs/user-guide/commands/gc.md`
- interface: `docs/user-guide/configuration.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The Run Database schema version and its tables — consumers: `./internal/store`, `./internal/cli`
- The User Config `runs` section and its template — consumers: `./internal/config`
- The durable table lifecycle block of the Run Database lifecycle guide — consumers: `./internal/store`

## Verification

- `f="$(mktemp)"; go test -count=1 -v ./internal/store > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestMigrateAddsRunTimeLedgerTables TestMigrateAddsTheDeliveryRetryRecordColumns TestTimeLedgerAdoptsARunlessSpanInEitherOrder TestRemoveRetainedRunRemovesItsTimeLedger TestRemoveRunlessTimeSpansDeletesOnlyRunlessSpansBeforeTheCutoff TestReportRunsReturnsEveryImplementRunWithItsLedger TestTimeLedgerWriterRecordReturnsWhileTheCommitStalls TestTimeLedgerWriterDropsSpansAtAFullQueueAndAFailedCommit TestTimeLedgerWriterCommitsAtTheBatchSizeOrAfterTheLinger TestTimeLedgerWriterCloseWaitsAtMostTwoSeconds TestTimeLedgerWriterRunsLateSignatureOnItsOwnGoroutine TestDurableTableLifecyclePolicyCoversEveryTable; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/config > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestMachineLabelDefaultsToTheHostName TestMachineLabelRefusesAnInvalidValue TestMachineLabelInProjectConfigIsIgnoredWithAWarning TestTheUserConfigTemplateWritesRunsMachineLabel TestTheUserConfigTemplateWritesRunsMaxVerifying; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v ./internal/cli > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestRunRetentionSweepRemovesOldRunlessTimeSpans TestRunRetentionSweepKeepsTheRowsLineFields; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `grep -qE '^[|] .run_time_ledgers. [|]' docs/user-guide/run-database-lifecycle.md && grep -qE '^[|] .run_time_spans. [|]' docs/user-guide/run-database-lifecycle.md && grep -qF 'runs.machine_label' docs/user-guide/configuration.md && tr -s '[:space:]' ' ' < docs/user-guide/commands/gc.md | grep -qF -- "Run Time Span" || { printf 'missing phrase in %s: %s\n' docs/user-guide/commands/gc.md "Run Time Span" >&2; exit 1; }` — expected: exit 0.
- `grep -F -- '**Run Time Ledger**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Run Time Ledger\*\*(:| —( |$))' && grep -F -- '**Run Time Span**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Run Time Span\*\*(:| —( |$))' && grep -F -- '**Machine Label**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Machine Label\*\*(:| —( |$))'`
- `grep -F -- '**Run Retention**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Run Retention\*\*(:| —( |$))' || exit 1; d="$(mktemp)"; grep -A1 -F -- '**Run Retention**:' < CONTEXT.md > "$d" || exit 1; tr -s '[:space:]' ' ' < "$d" | grep -qF -- "Run Time Ledger" || { printf 'missing phrase in the Run Retention definition: %s\n' "Run Time Ledger" >&2; exit 1; }` — expected: exit 0; the revised Run Retention definition names the Run Time Ledger.
- `grep -qF 'runs.machine_label' docs/user-guide/configuration.md && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0; the surface record matches the guides this Task changed.

## References

- `_prd.md` → Goals 1 and 5, Core Feature 1, Core Feature 2, Core Feature 7, Core Feature 8, Core Feature 9, Core Feature 10, Core Feature 11 and Core Feature 27, Success Metric 5.
- `_techspec.md` → System Architecture (Ledger tables, Ledger writer, Machine Label, Run-less sweep, the kind table), Interfaces and invariants 1 to 6, Data Models, API Contract 4, Testing Approach (`internal/store`, `internal/config`), Build Order 1, Risks (config decoding is strict).
- ADR-0475, ADR-0255, ADR-0421, ADR-0098.
- Delegated Decision of 2026-12-09: How is a machine named in the ledger?
- Delegated Decision of 2026-12-09: How long is a Run's ledger kept?
- Delegated Decision of 2026-12-09: Which User Config key names the Machine Label?
