---
spec: 0436-the-qa-verdict-covers-what-a-run-can-reach
prd: _prd.md
created: 2026-12-09
---

# The QA verdict covers what a Run can reach — Technical Spec

## Executive Summary

The four rules land in seams that exist: the reader of the PRD's `## Unreachable Acceptance` section, the one QA Report rule in `internal/spec`, the mechanical stage, the QA gate step of the Daemon, the Archive Record builder, Project Config and the status view. One command group is new, `roundfix post-merge`, with one tracked file kind for closures. No package is new. The main trade-off: the rules reach an existing PRD and an existing QA Report only through what the author wrote. A declaration is a Post-Merge Check only when it names an owner and a deadline, the Spec Consistency Check asks for them only in a PRD committed after the reference that documents them, and a report that still holds a pre-PR Pull Request row or a declared-blocked row reads as before. That keeps two readers of the declaration alive and costs no rewrite of any Spec, report or record. The Spec is delivered after Spec 0434: both change the write-tasks skill and the record of owned skill versions, so `requires` in `_tasks.md` names Spec 0434.

## Project Constraints

- Identifier strategy: not applicable — nothing mints an identifier. A Post-Merge Check is addressed by its Spec and its position in the Archive Record, and a Machine Fact Row by the fixed labels `M1` and `M2`. Source: `docs/agents/domain.md`.
- Authentication and HTTP: applicable — Roundfix adds no endpoint and no authentication. The host check of the QA Environment Profile opens one TCP connection to a declared `host:port` and closes it: it sends no byte, no credential and no repository content. A variable is looked up by name and its value is never printed, stored or logged. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0467, ADR-0468 and ADR-0469 are this Spec's decisions and amend ADR-0088, ADR-0167, ADR-0240, ADR-0247, ADR-0096 and, on one point, ADR-0104. The design stays inside ADR-0080, ADR-0154, ADR-0194, ADR-0195, ADR-0256, ADR-0261, ADR-0343 and ADR-0376, and inside ADR-0093, ADR-0097, ADR-0117, ADR-0229, ADR-0249, ADR-0260, ADR-0262, ADR-0276, ADR-0278, ADR-0308, ADR-0345, ADR-0348, ADR-0355, ADR-0381, ADR-0457, ADR-0168, ADR-0183, ADR-0184, ADR-0265, ADR-0280, ADR-0295, ADR-0455 and ADR-0258. ADR-0091, ADR-0182, ADR-0210, ADR-0248, ADR-0251, ADR-0269, ADR-0272, ADR-0277, ADR-0335, ADR-0349, ADR-0156, ADR-0176, ADR-0377, ADR-0456, ADR-0237, ADR-0312, ADR-0299, ADR-0282, ADR-0459, ADR-0092, ADR-0120, ADR-0254, ADR-0440, ADR-0442 and ADR-0452 do not apply. `## ADR Alternatives` relates each. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: five owned skills, which are plugin declarations, two Baseline modules with the files derived from them, one file of the Archive Record and one test file of the mechanical stage. express maintainer authorization: granted in the maintainer's decisions 01a258bb of 2026-12-08 and 01a258d5 of 2026-12-09, both quoted in the operative record, which the Supervisor writes. The list below was measured with `speccheck.GovernedPath` in a `go test -overlay` probe over every file the Build Order names; it stays inside the families the second decision grants. The grant also covers the write-techspec and implement-task skills, the checker's corpus and the coverage record, which this design does not change. The Makefile, the CI workflows, `go.mod` and this repository's Project Config stay untouched, and the Spec asks for no release and no tag. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`; Spec-contained authorization record: `docs/specs/0436-the-qa-verdict-covers-what-a-run-can-reach/_authorization.md`; bounded files: `.agents/skills/qa-gate/SKILL.md`, `skills/qa-gate/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`, `.agents/skills/write-prd/SKILL.md`, `skills/write-prd/SKILL.md`, `.agents/skills/write-prd/references/prd-template.md`, `skills/write-prd/references/prd-template.md`, `.agents/skills/write-prd/references/unreachable-acceptance.md`, `.agents/skills/archive-spec/SKILL.md`, `skills/archive-spec/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/spec.md`, `.agents/skills/roundfix/references/settle.md`, `.agents/skills/roundfix/references/archive.md`, `.agents/skills/roundfix/references/implement.md`, `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/references/follow-up.md`, `.agents/skills/roundfix/references/modes.md`, `.agents/skills/roundfix/references/spec-delivery.md`, `internal/spec/archive.go`, `internal/speccheck/mechanical_test.go`, `internal/baseline/assets/modules/autonomous-work.json`, `internal/baseline/assets/modules/spec-workflow.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `docs/agents/autonomous-work.md`, `docs/agents/spec-routing.md`, `docs/agents/setup-context.json`.

## System Architecture

Every component but the last two exists and is extended.

| Component | Where | Change |
| --- | --- | --- |
| Unreachable Acceptance reader | `internal/spec/spec.go` | Reads `owner:` and `due:`; reads a `None.` paragraph as no declaration |
| Spec Consistency Check | `internal/speccheck/unreachable.go` | The detector that reports `SC-UNREACHABLE-UNREAD` also reports a missing section, a missing owner or deadline and a deadline that is no whole number, from a horizon |
| QA prompt | `internal/agent/spec_prompt.go` | Names the Success Metrics the Run verifies and the criteria that wait; no Pull Request row while none is open |
| QA Report rule | `internal/spec/qa.go` | Refuses a `skipped` row under every verdict; reads Machine Fact Rows and their seal |
| Mechanical stage | `internal/speccheck/mechanical.go`, `report.go`, `evidence_record.go` | Audits with no authorization record; returns the two Machine Fact Rows; never carries them |
| QA gate step | `internal/daemon/task_engine.go` | Reads the Agent Selections, checks the QA Environment Profile, seals and compares the Machine Fact Rows, returns the QA turn once for a skipped row |
| Run store | `internal/store` | One query: the Run that completed each Task of a Spec |
| Project Config | `internal/config` | The optional section `qa.environment` |
| Delivery Queue | `internal/delivery/engine.go`, `park_class.go`, `internal/cli/deliver_workflow.go` | The blocker `qa-environment-profile` in the environment Park Class; the next action of `qa-environment-partial` names the profile |
| Archive Record | `internal/spec/archive_record.go`, `archive.go` | The optional key `post_merge_checks`; a declaration that is a check leaves `unproven` |
| Status view | `internal/cli/follow_up_status.go` | One section and one JSON key |
| Post-Merge Check closures (new) | `internal/spec/post_merge_checks.go` | Reads and writes `docs/references/post-merge-checks/<slug>.md` |
| Post-merge commands (new) | `internal/cli/post_merge.go`, `cli.go`, `internal/flowpermissions/list.go` | `roundfix post-merge list` and `roundfix post-merge close` |

The QA gate step keeps its order and gains two stops:

```mermaid
flowchart LR
  A[import prior pass] --> B[mechanical stage: facts and Machine Fact Rows]
  B --> C[repository Verification]
  C --> D{QA Environment Profile met?}
  D -- no --> E[no report, no session: QA Task fails with the reason]
  D -- yes --> F[seed the report with M1, M2 and the seal]
  F --> G[QA Agent Session]
  G --> H{skipped row or broken table?}
  H -- yes --> I[return the turn once]
  H -- no --> J[settle on the shared rule and the seal]
  I --> J
```

The profile is checked only when the mechanical stage did not block, because a blocked stage already ends the gate with its own report. The mechanical stage stays hermetic: the Daemon reads the Run store and hands the selections to the stage in its request, and the profile check is a step of its own in `internal/daemon`.

A report from a repository whose skills are older than its binary still holds a Pull Request row and declared-blocked rows. The rule in `internal/spec/qa.go` keeps reading them as it does today, so nothing there changes for the first rule of the PRD. What changes the matrix is the prompt and the qa-gate skill.

## Implementation Design

### Interfaces

```go
// internal/spec/spec.go
type UnreachableDeclaration struct {
	Criterion   string
	Criteria    []string
	Reason      string
	SatisfiedBy string
	Owner       string // empty when the declaration has no owner line
	DueDays     int    // 0 when the declaration has no due line
	Line        int
}

// PostMergeCheck reports whether the declaration names an owner and a deadline.
func (d UnreachableDeclaration) PostMergeCheck() bool
```

```go
// internal/spec/qa.go
type QAMachineFactRow struct{ ID, Status, Provenance string }

// QAReport gains:
//   SkippedRows     []string           // the # cell of each skipped row
//   MachineFactRows []QAMachineFactRow // rows whose # is M<n>
//   MachineFactSeal string             // front matter machine_fact_rows

// MachineFactSeal returns "sha256:<hex>" over the trimmed cells of the rows.
func MachineFactSeal(rows []QAMachineFactRow) string
```

```go
// internal/speccheck: MechanicalRequest gains AgentSelections and
// AgentSelectionsError; MechanicalResult gains MachineFacts.
type TaskAgentSelection struct {
	TaskID, RunID, Runtime, Model, Effort string
	OutsideRun bool // no Run of this store completed the Task
}
type MachineFactRow struct{ ID, Status, Provenance string }

// internal/store
func (s *Store) CompletedTaskRuns(ctx context.Context, gitRoot, specSlug string) (map[string]string, error)
```

```go
// internal/config
type QAEnvironmentProfile struct {
	Variables []string
	Storage   []QAStorage // exactly one of Path or Variable
	Hosts     []string    // host:port
	Services  []QAService // Name, Ready, Timeout
}

// internal/daemon: the seam tests replace.
type QAEnvironmentCheck interface {
	Missing(ctx context.Context, profile config.QAEnvironmentProfile, workDir string, sessionEnv []string) []string
}
```

```go
// internal/spec/archive_record.go and post_merge_checks.go
type PostMergeCheck struct {
	Criterion, Owner, SatisfiedBy string
	DueDays                       int
}
type PostMergeClosure struct {
	Check                                         int // 1-based position in the record
	Criterion, Outcome, Evidence, Record, Closed, By string
}

func ReadPostMergeClosures(repoRoot, slug string) ([]PostMergeClosure, error)
func ClosePostMergeCheck(repoRoot string, record ArchiveRecord, closure PostMergeClosure) (path string, err error)
```

```text
1. A declaration is a Post-Merge Check only when it holds both an owner and a deadline.
2. A record that holds no Post-Merge Check has the bytes it has today.
3. A report that holds a skipped row is refused before its verdict is read.
4. A Machine Fact Row is written at seeding on every pass and is never carried.
5. No command of this Spec rewrites an Archive Record.
6. The profile check prints names and never a variable's value.
```

### Data Models

**Declaration.** A declaration gains two field lines, after `satisfied-by:`:

```markdown
- criterion: Success Metric 4
  reason: the count needs 30 days of archives after the release
  satisfied-by: the census repeated over those 30 days
  owner: the Supervisor of this repository
  due: 45
```

`due` is a whole number of days from 1 to 3650. A section with no declaration holds one paragraph that begins `None.` and gives the reason.

**Archive Record.** One optional key, written after `unproven` and only when the Spec has a check, so the schema stays `roundfix/archive-record/v1` and its reader, which ignores a key it does not know, needs no change in an older binary:

```yaml
post_merge_checks:
  - criterion: Success Metric 4
    owner: the Supervisor of this repository
    due_days: 45
    satisfied_by: the census repeated over those 30 days
```

A declaration with several criteria is one check whose `criterion` joins them with `; `. The key is written under every disposition but `cancelled`. A declaration that is a check is no longer written under `unproven`; a declaration without an owner and a deadline is written there as today, only under a `partial`.

**Closure file.** `docs/references/post-merge-checks/<slug>.md`, one per Spec, rewritten whole by the close command:

```markdown
---
schema: roundfix/post-merge-closures/v1
spec: 0498-a-spec
closures:
  - check: 1
    criterion: Success Metric 4
    outcome: met
    evidence: docs/references/2027-01-20-census.md counts 6 overrides
    closed: "2027-01-20"
    by: the Supervisor of this repository
---

# Post-Merge Check closures of 0498-a-spec
```

A closure with `outcome: not-met` holds `record:` and no `evidence:`. `record` is the file name of a Finding or a Backlog Entry, written as text and never as a link, because that file is deleted when it is retired.

**QA Report.** The seeded Results table begins with the two rows, and the front matter gains `machine_fact_rows: sha256:<hex>`. The seal covers, for each row whose `#` is `M<n>`, its three cells with surrounding spaces removed, so the format step that runs over `qa/` cannot break it.

**Project Config.**

```yaml
qa:
  environment:
    variables: [PAYMENTS_API_URL]
    storage:
      - path: tmp/qa-store
      - variable: QA_DATA_DIR
    hosts: ["localhost:5432"]
    services:
      - name: backend
        ready: curl -fsS http://localhost:3000/health
        timeout: 30s
```

### API Contracts

1. API Contract: the declaration fields. `owner:` and `due:` are read as fields of a declaration, in any order after `criterion:`. A `due:` that is not a whole number from 1 to 3650 is an `UnreachableDeclarationError` with the field `due`. A line of an older PRD that is neither of the five labels is read as it is today.
2. API Contract: `SC-UNREACHABLE-UNREAD`, severity error, gains three summaries: `the PRD has no ## Unreachable Acceptance section`, `Unreachable Acceptance declaration names no owner` (or `no due`) and `Unreachable Acceptance declaration has a due that is not a whole number of days`. Each `fix:` line names the field and the reference. They are reported only when the commit that first added `.agents/skills/write-prd/references/unreachable-acceptance.md` is an ancestor of the commit that added the PRD. The check keeps the behavior of the existing horizons: a repository without the file skips the three and names the skip, and an uncommitted PRD or an unreadable history is held to them. The strict check promotes nothing: the three are errors.
3. API Contract: the shared rule `spec.QAReportEligibility`. Before it reads the verdict it refuses a report with a skipped row: `QA Report <path>: skipped row(s) <ids>; a row is run, or blocked with its cause`. It refuses a report whose Machine Fact Rows do not hash to `machine_fact_rows`, or that holds one of the two without the other: `QA Report <path>: a Machine Fact Row was changed or removed; the Daemon's rows are kept as written`. Daemon settlement, `roundfix settle`, `roundfix qa-report accept` and `roundfix archive` call this rule, so the four refuse alike. `roundfix archive --qa-override` is unchanged: it archives a report the rule refuses and records the actual outcome.
4. API Contract: the Machine Fact Rows, in the seeded Results table:
   - `| M1 | pass | Machine Fact Row: governed-path audit; <n> Task commits, <m> Governed Paths, none outside the authorization |`
   - `| M1 | fail | Machine Fact Row: governed-path audit; <k> finding(s) of QA-AUTH-PATHS |`, with the findings rows of today; the gate stops before the Agent.
   - `| M1 | blocked (environment: delivery base unresolved) | Machine Fact Row: governed-path audit; <cause> |`
   - `| M2 | pass | Machine Fact Row: Agent Selections; task_01 <run id> <runtime> / <model> / <effort>; task_02 outside a Run |`
   - `| M2 | blocked (environment: Run store unreadable) | Machine Fact Row: Agent Selections; <cause> |`

   The audit covers every Task commit between the Delivery Base and the head, whether or not it changes a Governed Path. With no authorization record the bounded set is empty and the audit still runs. The selection of a Task is the last attempt that did not fail in the Run that completed it; an empty effort prints `-`. The QA Task itself is not listed. In the Daemon, settlement also requires `machine_fact_rows` to equal the value it seeded. A row of a previous report whose `#` is `M<n>` is never carried, and its disposition is `re-run (always observed: Machine Fact Row)`. The seeded count of environment-blocked rows includes a blocked Machine Fact Row.
5. API Contract: the QA prompt. The line on non-waivable sources names the outside-evidence row, the repository Verification, each numbered Success Metric that no declaration names, the Pull Request row only while a Pull Request is open, each criterion of a declaration that has no owner and deadline, and the frontend sweep. The checkout facts list `Success Metrics verified in this Run: <numbers>` and `Declared for after the merge, no row: <criteria>`. With no Pull Request open the facts say `Pull Request: none open; write no Pull Request row. The delivery proves the Pull Request's controls and the merge closes it.` The line for a Pull Request that could not be resolved is unchanged. The verdict line no longer names skipped rows and says that the Machine Fact Rows are kept as written.
6. API Contract: `qa.environment` in Project Config. Each key is optional. Refusals when the file is read, each naming the key: an unknown key under `qa` or `qa.environment`; a variable name that is not `[A-Za-z_][A-Za-z0-9_]*`; a storage entry with both or neither of `path` and `variable`; a host without a port; a service without `name` or `ready`, a repeated service name, or a `timeout` that is no duration from `1s` to `5m`. The default `timeout` is `30s`.
7. API Contract: the profile check. A variable passes when its name is present in the environment the QA Agent Session receives. A storage entry passes when its directory exists and a probe file can be created and removed in it; a relative path is resolved against the Run Worktree, and the check creates no directory. A host passes when a TCP connection opens within 5 seconds. A service passes when `sh -c <ready>` exits zero within its timeout, run in the Run Worktree with the session's environment. Every entry is checked. The missing ones read `variable <NAME> is not set`, `storage <path> is not a writable directory`, `storage $<NAME> is not a writable directory`, `host <host:port> accepted no connection`, `service <name> did not answer in <timeout>` and `service <name> is not ready (exit <code>)`.
8. API Contract: the stop. With an entry missing the Daemon writes no QA Report and opens no Agent Session. It publishes a `daemon.qa` event with `phase: environment_profile` and the missing entries, and settles the QA Task `failed` with the reason `QA Environment Profile not met: <entries joined with "; ">`. A Run outside the queue prints that reason on the Task line and ends unresolved. The Delivery Queue parks the item with the blocker `qa-environment-profile: <entries>`, in the environment Park Class, with the line `Park: <slug> environment: QA Environment Profile not met: <entries>; provide what is missing, then run roundfix deliver retry <slug>`. The next action of `qa-environment-partial` keeps its text and ends with `; to stop before the QA Agent Session next time, declare the need under qa.environment in Project Config`.
9. API Contract: `roundfix post-merge list [--format <text|json>]`. Read-only. It reads every Archive Record of the working tree that holds `post_merge_checks`, subtracts the closures, and reads the day of the merge as the committer day, in UTC, of the commit that added the record on the first-parent history of the Default Branch Head. The due date is that day plus `due_days`; a check is overdue when today's UTC date is later. A record that is not on the default branch waits for the merge. Order: due date, then Spec, then position; the checks that wait for the merge come last. An absent archive root is read as empty. The text is the header `Post-merge checks: <n> open, <m> overdue` and one line for each open check, indented two spaces: `<slug> <position>: <criterion> | owner: <owner> | due <YYYY-MM-DD> | satisfied by: <text>`, where the third part reads `due <YYYY-MM-DD>, overdue` for an overdue check and `waits for the merge` for a Spec that is not merged. Exit 0 for a result, 2 for invalid usage, 1 for a record or a closure file that cannot be read. JSON: `{"schema":"roundfix/post-merge-checks/v1","open":<n>,"overdue":<n>,"checks":[{"spec","check","criterion","owner","due_days","merged","due","overdue","satisfied_by","record"}]}`, with `merged` and `due` null while the Spec waits for the merge.
10. API Contract: `roundfix post-merge close <spec> <check> (--met --evidence <text> | --not-met --record <path>) --by <who>`. `<spec>` is the slug or its four digits, and `<check>` the position the list prints. It writes the closure file and commits nothing. `--record` names an existing file under `docs/findings/` or `docs/backlog/`. Refusals, exit 1, one line `roundfix: post-merge close refused: <reason>`: no Archive Record for the Spec, no such check, a check already closed, a Spec that is not merged, a `--record` that is no such file. Invalid usage exits 2 with the usage hint. The day is today's UTC date.
11. API Contract: the status view. `roundfix follow-up --status` prints, after `Delegated decisions` and before `Sources`, the line `Post-merge checks: <n> open, <m> overdue` and one indented line for each overdue check, in the form of the list. Its JSON gains `post_merge_checks` with `open`, `overdue` and `overdue_checks`. An open or overdue check does not change `state`. When the records cannot be read the line is `Post-merge checks: unavailable (<reason>)` and the view still exits 0.
12. API Contract: the two Baseline clauses, each keeping its `id` and gaining no `replaces` key.
    - `clause.autonomous.loop-01-qa-once`: the sentence that ends `never decides a qualifying partial` becomes two: `An environment-blocked row can still reach pass when the report carries equivalent evidence. With no Pull Request open the gate writes no Pull Request row, and in a report already written the row blocked only because no Pull Request is open never decides a qualifying partial.` The code spans of the current text are kept, and the sentence that follows, on the network-denied row, keeps its bytes.
    - `clause.spec.project-constraints-06-outside-evidence`: `declare a criterion that needs the network or an open Pull Request under Unreachable Acceptance when the row is authored` becomes `declare under Unreachable Acceptance, when the row is authored, a criterion whose evidence needs the network, a credential the repository cannot hold, a release, a deploy or a measurement in production, naming the owner who proves it and the deadline in days counted from the merge`. Every other sentence of the clause keeps its bytes.
13. API Contract: the sanctioned regeneration. Each command writes only the outputs named here, and the authorization record declares them:
    - `make skills-sync` writes `skills/qa-gate/SKILL.md`, `skills/write-tasks/SKILL.md`, `skills/write-prd/SKILL.md`, `skills/write-prd/references/prd-template.md`, `skills/write-prd/references/unreachable-acceptance.md`, `skills/archive-spec/SKILL.md`, `skills/roundfix/SKILL.md` and `skills/roundfix/references/` `spec.md`, `settle.md`, `archive.md`, `implement.md`, `deliver.md`, `follow-up.md`, `modes.md` and `spec-delivery.md`.
    - `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` writes the `SKILL.md` of qa-gate, write-tasks, write-prd, archive-spec and roundfix under `.agents/skills/` and under `skills/`, and `skills/testdata/owned-skill-versions.json`.
    - `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` writes `docs/references/behavior-surfaces.json`.
    - `go test ./internal/flowpermissions -run '^TestCodexRulesFile$' -record-codex-rules` writes `internal/flowpermissions/testdata/roundfix-flow.rules.golden`.
    - `go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1` writes `internal/baseline/module-versions.json`, `internal/baseline/assets/modules/autonomous-work.json` and `internal/baseline/assets/modules/spec-workflow.json`.
    - `make baseline-digests` writes `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, the two guides under `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/`, `internal/baseline/testdata/catalog.digest`, `catalog.normalized.json`, `catalog.diagnostics.golden.json` and the four files under `internal/baseline/testdata/plan-characterization/`.
    - `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --yes --format text` writes `docs/agents/autonomous-work.md`, `docs/agents/spec-routing.md` and `docs/agents/setup-context.json`.

### Surface Transcripts

1. Surface Transcript: the list in a repository with no open check.

   ```transcript
   $ roundfix post-merge list
   stdout:
   Post-merge checks: 0 open, 0 overdue
   stderr:
   exit: 0
   ```

2. Surface Transcript: the list with one overdue check and one that waits for the merge.

   ```transcript
   $ roundfix post-merge list
   stdout:
   Post-merge checks: 2 open, 1 overdue
     <slug> 1: <criterion> | owner: <owner> | due <date>, overdue | satisfied by: <text>
     <slug> 1: <criterion> | owner: <owner> | waits for the merge | satisfied by: <text>
   stderr:
   exit: 0
   ```

3. Surface Transcript: the list as JSON in a repository with no open check.

   ```transcript
   $ roundfix post-merge list --format json
   stdout:
   {"schema":"roundfix/post-merge-checks/v1","open":0,"overdue":0,"checks":[]}
   stderr:
   exit: 0
   ```

4. Surface Transcript: closing a check as met.

   ```transcript
   $ roundfix post-merge close <slug> 1 --met --evidence <text> --by <who>
   stdout:
   closed <slug> check 1 as met
   wrote docs/references/post-merge-checks/<slug>.md; commit it
   stderr:
   exit: 0
   ```

5. Surface Transcript: closing the same check again.

   ```transcript
   $ roundfix post-merge close <slug> 1 --met --evidence <text> --by <who>
   stdout:
   stderr:
   roundfix: post-merge close refused: check 1 of <slug> is already closed as met on <date>
   exit: 1
   ```

6. Surface Transcript: a QA Report with two skipped rows.

   ```transcript
   $ roundfix qa-report accept <path>
   stdout:
   stderr:
   roundfix: QA Report eligibility refused: QA Report <path>: skipped row(s) <ids>; a row is run, or blocked with its cause
   exit: 1
   ```

7. Surface Transcript: the status view.

   ```transcript
   $ roundfix follow-up --status
   stdout:
   Status for <namespace> in <root>
   ...
   Post-merge checks: <open> open, <overdue> overdue
   ...
   Sources:
   ...
   stderr:
   exit: 0
   ```

## Coverage Map

- Goal 1 → QA prompt, qa-gate skill, QA Report rule
- Goal 2 → Unreachable Acceptance reader, Archive Record, post-merge commands, status view
- Goal 3 → Mechanical stage, QA gate step, Run store query
- Goal 4 → Project Config, QA gate step, Delivery Queue
- Goal 5 → QA Report rule, QA gate step, qa-gate skill
- Story 1 → QA prompt, qa-gate skill, QA Report rule
- Story 2 → Archive Record, post-merge commands, status view
- Story 3 → Mechanical stage, QA gate step, Run store query
- Story 4 → Project Config, QA gate step, Delivery Queue
- Story 5 → Spec Consistency Check
- Story 6 → QA Report rule, QA gate step
- Core Feature 1 → Unreachable Acceptance reader; the PRD template and the reference `unreachable-acceptance.md` of the write-prd skill; API Contract 1
- Core Feature 2 → QA prompt (API Contract 5), qa-gate skill, write-tasks skill
- Core Feature 3 → Spec Consistency Check (API Contract 2)
- Core Feature 4 → QA prompt (API Contract 5), qa-gate skill, write-tasks skill
- Core Feature 5 → QA Report rule, unchanged for the rows it already reads; QA prompt
- Core Feature 6 → QA Report rule (API Contract 3), QA gate step, qa-gate skill
- Core Feature 7 → Mechanical stage, Run store query, QA gate step (API Contract 4)
- Core Feature 8 → QA Report rule and QA gate step (the seal), QA prompt, qa-gate skill
- Core Feature 9 → Project Config (API Contract 6), QA gate step (API Contract 7)
- Core Feature 10 → QA gate step, Delivery Queue (API Contract 8)
- Core Feature 11 → Archive Record
- Core Feature 12 → post-merge commands (API Contract 9), status view (API Contract 11)
- Core Feature 13 → post-merge commands (API Contract 10), Post-Merge Check closures
- Core Feature 14 → QA Report rule, Archive Record, invariants 1, 2 and 5
- Core Feature 15 → the five owned skills, the user guide and `CONTEXT.md`, by Build Order step
- Core Feature 16 → Baseline modules (API Contract 12)
- Success Metric 1 → QA prompt, Archive Record, post-merge commands
- Success Metric 2 → QA Report rule (Surface Transcript 6)
- Success Metric 3 → Mechanical stage, Run store query, QA gate step
- Success Metric 4 → Project Config, QA gate step, Delivery Queue
- Success Metric 5 → Spec Consistency Check
- Success Metric 6 → QA Report rule, read against the QA Report of Spec 0430 in Git
- Success Metric 7 → declared in the PRD; no component, and no row of the Run

Deviations from the PRD:

- Core Feature 8 — the qa-gate skill stops asking the Agent for the command audit in every gate whose seeded report holds the governed-path Machine Fact Row, which is every gate of a Run. It keeps the audit for a gate with no such row, a QA Task executed outside a Run, where no Daemon writes the row and the audit would otherwise be lost. The passage also keeps the four phrases that `skills/baseline_skill_contract_test.go` requires of the skill; that file is a Governed Path outside the grant.
- Core Feature 15 — the write-techspec and implement-task skills hold no passage about the changed rows, so neither changes. The settlement table that three skills share keeps its bytes, as `docs/agents/specific-repository.md` requires, and the new rules go under a heading of their own in each of the three.
- Core Feature 10 — the park is one line, the form every park has, and not the two lines the PRD sketches.

## Absence Evidence

1. The command `roundfix post-merge` — command: `rg -n -i 'post-merge|PostMerge|post_merge' internal cmd --glob '*.go'`; result: one match, a comment in `internal/cli/deliver_release_moved_main_test.go:1` about cleanup after a merge; no command and no type.
2. Machine Fact Row — command: `rg -n -i 'Machine Fact Row|MachineFact' internal cmd --glob '*.go'`; result: only the test type `journalHarnessMachineFacts` in `internal/store/journal_baseline_test.go`; nothing in `internal/spec`, `internal/speccheck` or `internal/daemon`, and `rg -l -i 'Machine Fact Row' CONTEXT.md .agents/skills docs/agents docs/user-guide` finds no file.
3. QA Environment Profile — command: `rg -n -i 'QA Environment Profile|QAEnvironment|qa_environment' internal cmd --glob '*.go'`; result: only `BlockerQAEnvironmentPartial` and `QAEnvironmentPartial` in `internal/delivery/engine.go`; `rg -n 'yaml:"qa"|yaml:"environment"|yaml:"hosts"|yaml:"services"' internal/config --glob '*.go'` finds nothing.
4. The `owner` and `due` fields of a declaration — command: `rg -n '"owner|"due|owner:|due:' internal/spec internal/speccheck --glob '*.go'`; result: matches only in test fixtures of `_ownership.yml` and in one glossary test path; the reader in `internal/spec/spec.go` accepts the labels `criterion`, `reason` and `satisfied-by`.
5. The skipped-row list and the seal of a QA Report — command: `rg -n -i 'SkippedRows|machine_fact' internal --glob '*.go'`; result: no match; `internal/spec/qa.go` counts `RowsSkipped` and refuses it only under a `partial`.
6. The query of the Run that completed a Task — command: `rg -n -i 'func \(.*\) (CompletedTask|TaskCompletion|TaskRuns)' internal/store --glob '*.go'`; result: no match; the only scan of `daemon.task` settled events by Run is `loadReconcileTaskCoverage` in `internal/cli/reconcile.go`, which the Daemon cannot import.
7. The reference `unreachable-acceptance.md` and the closure folder — command: `ls .agents/skills/write-prd/references/ docs/references`; result: the references are `clarification-record.md`, `glossary.md` and `prd-template.md`, and no entry of `docs/references` is named `post-merge-checks`.

## ADR Alternatives

- ADR-0467: this Spec's decision. The design takes none of the seven alternatives it rejected: no Pull Request row is kept, no check is closed by hand for a Pull Request, the deadline is days and not a date, an overdue check holds nothing, the closure is its own file, older `unproven` entries are not listed, and `skipped` is refused under every verdict.
- ADR-0468: this Spec's decision. The Daemon reads the Run store and the Agent does not, the audit covers the commits of earlier Runs, and the facts are rows of the Results table, so none of its three rejected alternatives is taken.
- ADR-0469: this Spec's decision. The check starts nothing and creates nothing, runs at the gate and not at the Run start, and accepts no QA made outside the Run.
- ADR-0080: stays inside. Neither rejected alternative is taken: the gate is not loosened in silence, and no Agent gains push authority. A Machine Fact Row the Daemon cannot establish uses the environment cause this record defines.
- ADR-0088: amended by ADR-0467, which the maintainer decided in 01a258bb. The gate stays an authored terminal Task; the advisory cap and the implicit gate it rejected are not taken.
- ADR-0096: amended by ADR-0468, which the maintainer decided in 01a258bb. It lists no alternative. The stage stays hermetic: the Daemon reads the store and passes the selections in, and the profile check is another step.
- ADR-0154: stays inside. It lists no alternative. The override still archives a report that the shared rule refuses, a skipped row included, and its record lists the Post-Merge Checks.
- ADR-0167: amended by ADR-0467, which the maintainer decided in 01a258bb. It lists no alternative. Its reading of the pre-PR row is kept for a report that holds one.
- ADR-0194: stays inside. It lists no alternative. A Machine Fact Row is written at seeding and has no evidence snapshot, and the import is unchanged.
- ADR-0195: stays inside. It lists no alternative. The Machine Fact Rows join the rows observed on every pass, under the reason form it already has.
- ADR-0240: amended by ADR-0467, which the maintainer decided in 01a258bb. The design takes the alternative this record rejected for the Pull Request row, a `pass` while only that row is unmet, in the form the maintainer decided: the row is not written, so the report claims nothing about it. One policy in `internal/spec` still serves the four readers, and the network rows keep their rule.
- ADR-0247: amended by ADR-0467, whose owner and deadline the maintainer confirmed in 01a258d5. Neither rejected alternative is taken: the record stays small and keeps schema v1, with one optional key.
- ADR-0256: stays inside. None of its rejected alternatives is taken: each step that changes a surface changes the skill that covers it and records the Behavior Surface Record again.
- ADR-0261: stays inside. The key is written when the Spec is archived, before the merge, so nothing is archived after the merge, backfilled or pushed as a ref, and no record already written changes.
- ADR-0343: stays inside. The matching of a declared row to its declaration is kept for a report that holds one, and none of its rejected alternatives is taken.
- ADR-0376: stays inside. The Agent Selections row names an earlier Run by its id and cites no path of another Run Worktree, and no rejected alternative is taken.
- ADR-0091: not applicable — the Spec changes neither the node type of the gate nor how its verdict is read.
- ADR-0093: stays inside. It lists no alternative. The detector reads structure only, and where a metric is proven is what the author wrote, never inferred.
- ADR-0097: stays inside. A Machine Fact Row declares no input, so the rule never carries it; recency-only and whole-report carry stay rejected.
- ADR-0104: amended by ADR-0467 on one point, which the maintainer decided in 01a258bb: an outside-evidence criterion declared with an owner and a deadline is recorded as a Post-Merge Check and not as a blocked row. Every Spec still rests one row on outside evidence, and the deferred alternative, separate authors, is not taken.
- ADR-0117: stays inside. The governed-path audit needs commits and stays a gate row, and the declaration check runs at authoring, so its rejected alternative is not taken.
- ADR-0182: not applicable — no check that a Task settlement runs changes.
- ADR-0210: not applicable — a Machine Fact Row declares no input and has no snapshot.
- ADR-0229: stays inside. The `qa-environment-partial` park keeps its recovery and gains one clause in its next action; the queue still archives no such `partial` by itself.
- ADR-0248: not applicable — the conversion of a Legacy Archive Folder is unchanged, and a record with no check keeps its bytes.
- ADR-0249: stays inside. The seal covers trimmed cells, so the format step over `qa/` cannot break it; its rejected alternatives concern the import and are not touched.
- ADR-0251: not applicable — no Legacy Archive Folder is read or converted differently.
- ADR-0260: stays inside. The closure file is a Live Document under `docs/references/` and holds no link, and the text of a check is relinked with the `unproven` entries. No rejected alternative is taken.
- ADR-0262: stays inside. A cancelled record gains no key, and no rejected alternative is taken.
- ADR-0269: not applicable — neither the guard on ignored files nor the recovery of a failed removal changes.
- ADR-0272: not applicable — the review record and the correction retry are untouched.
- ADR-0276: stays inside. The Network-Prohibited Row and its sentences in the two clauses keep their bytes, and the settlement table is not changed, which is one of the alternatives it rejected.
- ADR-0277: not applicable — the conversion of a Legacy Archive Folder is untouched.
- ADR-0278: stays inside. The closure file lives outside the History Root, and it names a Finding or a Backlog Entry by file name, so a retirement breaks no link.
- ADR-0308: stays inside. One code path rebases the links of the `unproven` entries and of the text of a check; the separate rewrite it rejected is not taken.
- ADR-0335: not applicable — the Fallback Chain and the Network-Prohibited Row are untouched.
- ADR-0345: stays inside. Each derived record a step rewrites is written by its recorded command, declared in the authorization. The closure file is written by a command a person runs and by no test. No rejected alternative is taken.
- ADR-0348: stays inside. The list and the status view read an absent archive root as empty, and name no Spec.
- ADR-0349: not applicable — the Spec asks for no release.
- ADR-0355: stays inside. The profile stop writes no QA Report, so nothing of it is imported as a prior pass; its rejected alternatives are not touched.
- ADR-0381: stays inside. One reader reads every Results row, the Machine Fact Rows included, and the skipped-row repair joins the single return of the QA turn.
- ADR-0457: stays inside. The shape check of the import is unchanged: a Machine Fact Row is a well-formed Results row, and a report with a skipped row is not malformed.
- ADR-0168: stays inside. The new reports use the ancestry horizon it decided, held when the PRD is uncommitted or the history unreadable.
- ADR-0183: stays inside. The horizon is the commit that adds a reference of an authoring skill, the pattern it decided, with a named skip in a repository without the file.
- ADR-0184: stays inside. The new command surfaces are stated as Surface Transcripts.
- ADR-0265: stays inside. This document carries its three proofs. The horizon it rejected for its own gaps is not reopened: the horizon here is for the three new reports only.
- ADR-0280: stays inside. Each step that changes a user-guide page declares the Behavior Surface Record.
- ADR-0295: stays inside. The day of the merge is read from the Default Branch Head it decided.
- ADR-0455: stays inside. The three new reports are errors, so the strict check and the start of a delivery refuse them, from the horizon on.
- ADR-0156: not applicable — no rule about a numbered promise changes.
- ADR-0176: not applicable — the citation walk is unchanged.
- ADR-0377: not applicable — it decides how this section is read and nothing the design changes.
- ADR-0456: not applicable — its three Task-authoring detectors are untouched.
- ADR-0237: not applicable — the Delivery Retry and its merge detection are unchanged.
- ADR-0312: not applicable — the proof of an archived item branch is unchanged.
- ADR-0299: not applicable — no history conversion and no `SC-HISTORY-RETAINED` rule changes.
- ADR-0282: not applicable — the history cleanup and the Review Segments are untouched.
- ADR-0459: not applicable — the Spec adds no migration.
- ADR-0258: stays inside. Each reworded Baseline clause keeps its identity, and the outside-evidence row is still one the QA gate can check without the network.
- ADR-0092: not applicable — a Backlog Entry is named by a closure only by its file name, and nothing of its type or lifecycle changes.
- ADR-0120: not applicable — nothing is retired, and no file is added to the History Root.
- ADR-0254: not applicable — the Baseline update's history sanitize is untouched.
- ADR-0440: not applicable — no Lesson Learned is written or retired.
- ADR-0442: not applicable — it decides how the open questions of this plan were answered and nothing the design changes.
- ADR-0452: not applicable — no verification platform and no lane changes.

## Integration Points

- Git, through the runners the commands already use: `git log --first-parent --diff-filter=A` on the Default Branch Head for the day of the merge, and the ancestry test of the horizon.
- The Run store of the machine, read by the Daemon for the Agent Selections. A Task completed on another machine is named as settled outside a Run.
- The environment of the QA Agent Session, read through the same function that builds it for the session, so the variable check sees what the session will see.
- The network, only for a declared host: one TCP connection from the Daemon, which runs beside the session with the same reach.
- A declared readiness command, run with `sh -c` as the repository Verification is run, under a time limit.

## Testing Approach

Every new or changed top-level test calls `t.Parallel()` first, or carries a `// Sequential:` comment with its reason where it changes process-wide state. No recorded top-level test is renamed or removed, so `docs/references/coverage-record.json` is not recorded again; a test whose behavior changes is edited in place.

- Unit, existing seams: the reader in `internal/spec` (fields, `None.`, a bad `due`); `QAReportEligibility` (a skipped row under `pass`, `partial` and `fail`, the seal, an older report with a pre-PR row and a declared row that reads as before); the detector in `internal/speccheck` with a Git fixture on each side of the horizon; `BuildArchiveRecord` (the key under each disposition, none when cancelled, same bytes with no check, link rebase); config refusals by name; park classification.
- The mechanical stage: new cases go to a new file; the cases of `internal/speccheck/mechanical_test.go` that assert the two skips this Spec retires are edited in place.
- Daemon, the existing QA gate harness: the seeded rows before the session opens, with two Tasks completed by an earlier Run of the fixture store; a changed row refused at settlement; one return of the turn for a skipped row, joined with the broken-table repair; no session and no report when the profile is not met.
- One new seam, `QAEnvironmentCheck`, so Daemon tests need no real host or service. Its default implementation is tested alone against a local listener, a temporary directory and a `sh -c` command.
- CLI, through `cli.Run` with exact stdout, stderr and exit code: the two post-merge commands against a temporary Git repository with a merged and an unmerged record and an injected clock; the status view; `qa-report accept` on the report of Spec 0430 read from Git.
- Skills and docs: the existing contract tests stay green without a change to `skills/baseline_skill_contract_test.go`; `TestSettlementGuidanceIsOneTable` keeps the table's bytes; the literal of the reworded sentence in `internal/baseline/authoring_evidence_clauses_test.go` changes with the clause.

## Build Order

1. Declarations with an owner and a deadline, and the Spec Consistency Check. The reader, API Contracts 1 and 2, the new reference `unreachable-acceptance.md`, the PRD template with the mandatory section, the write-prd skill, the write-tasks skill (what a declaration covers, and that a QA Task asks for no Pull Request row and no row for a declared criterion), `references/spec.md` of the Roundfix skill, the user guide and the glossary entry Unreachable Acceptance. Regeneration: skills sync, skill versions, Behavior Surface Record.
2. A QA Report of the rows a Run can reach, with none skipped (depends on: 1). API Contracts 3, for the skipped row, and 5; the return of the QA turn; the qa-gate skill (no Pull Request row while none is open, no row for a check, no `skipped`, no risk-based cut); the heading of the new rules in the qa-gate, archive-spec and Roundfix skills; `references/settle.md` and `references/archive.md`; the user guide and the glossary entry QA Report. Regeneration as in step 1.
3. Machine Fact Rows and the QA Environment Profile (depends on: 2). API Contracts 3, for the seal, 4, 6, 7 and 8; the store query; the qa-gate skill (the rows are kept; the command audit only without them); the write-tasks skill (`## QA environment` names the profile); `references/implement.md` and `references/deliver.md`; the Skill Coverage Map entry of the config keys; the user guide; the glossary entries Machine Fact Row and QA Environment Profile. Regeneration as in step 1.
4. Post-Merge Checks: the record, the list, the closure and the status view (depends on: 1, 3; on 3 only because both change the Roundfix skill, the version record and the Behavior Surface Record). The Archive Record key, API Contracts 9, 10 and 11, the Flow Command List entry `roundfix post-merge` with its rules record and released list, the archive-spec skill, the Roundfix skill with its index row, `references/archive.md`, `follow-up.md`, `modes.md` and `spec-delivery.md`, the guide page `docs/user-guide/commands/post-merge.md` with its index row and its mention in `usage.md`, three Skill Coverage Map entries, and the glossary entries Post-Merge Check, Archive Record and Follow-up Command. Regeneration as in step 1, and the flow rules record.
5. The two Baseline clauses (depends on: 4). API Contract 12, the literal in `internal/baseline/authoring_evidence_clauses_test.go`, then the module version record, `make baseline-digests` and the Baseline update of this repository.
6. QA gate (depends on: 1, 2, 3, 4, 5). Success Metrics 1 to 6 are rows of the Run; Success Metric 6 is the outside-evidence row. Success Metric 7 is declared.

## Risks & Considerations

- This Spec's own declaration, for Success Metric 7, is written in the older form, with its owner and deadline inside `satisfied-by`. Its own Run therefore reads it as today. Whether to rewrite it with the two fields is an open question for the session that started this phase.
- A PRD written between this plan and its delivery is older than the horizon and is not reported. A repository gets the rule when it installs the skills that add the reference. A plan branch cut before the delivery and merged after it is held on the default branch though its own check skipped the rule: such a plan is rebased and gains the section before it merges.
- The Run store is one per machine. A Task completed on another machine is named `outside a Run`, which is true for the store that was read and may surprise a reader.
- A sandbox that denies the network to the session and not to the Daemon is not seen by the host check. That case still ends as a Network-Denied Row, as today.
- The closure file is under `docs/references/`, which a repository may publish. The Roundfix skill says that its text holds no client data and no contact detail.
- A Markdown formatter that rewrites the content of a cell, and not only its padding, would break the seal. The rows hold no emphasis mark; step 3 tests the seal after the repository's own format command.
- The `#` of a Machine Fact Row is not a number. Step 3 proves that the carry, the evidence snapshot and the import read `M1` and `M2` without error.
- The exact files that `make baseline-digests` and the Baseline update rewrite were taken from the last rewording of the same two modules. Step 5 measures them on its worktree and stops if one is outside API Contract 13.
- An older binary refuses a Project Config with `qa`, as ADR-0469 records. Nothing in this repository declares a profile.

## Glossary

None.

## Decisions

- Delegated Decision of 2026-12-09: Where is the closure of a Post-Merge Check recorded, and how is a check addressed?
- Delegated Decision of 2026-12-09: Which commands list and close a check, and does a session run them without a permission prompt?
- Delegated Decision of 2026-12-09: How is the day of the merge read?
- Delegated Decision of 2026-12-09: From which PRD on does the Spec Consistency Check ask for the section, the owner and the deadline, and under which finding code?
- Delegated Decision of 2026-12-09: How does a reader detect a Machine Fact Row that was changed or removed?
- Delegated Decision of 2026-12-09: Does the qa-gate skill keep the command audit of Task commits anywhere?
- Delegated Decision of 2026-12-09: What does the Daemon leave behind when the QA Environment Profile is not met?
- Delegated Decision of 2026-12-09: Is a declaration without an owner and a deadline still a row of the matrix?
- Delegated Decision of 2026-12-09: Does an open or overdue check change the state of the status view?
- The settlement table keeps its bytes, and `roundfix archive --qa-override` still archives a report with a skipped row: the first is a rule of `docs/agents/specific-repository.md`, the second a Non-Goal of the PRD.
- ADR-0467 now also names ADR-0104 among the records it amends. See ADR-0467, ADR-0468 and ADR-0469.
