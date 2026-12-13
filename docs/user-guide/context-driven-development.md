# CONTEXT-driven development

CONTEXT-driven development is how this repository plans and builds: every change
flows through a pipeline of planning artifacts — idea, PRD, tech spec, tasks —
that live as local markdown under `docs/specs/<slug>/`, grounded in a shared
vocabulary (`CONTEXT.md`) and recorded decisions (`docs/adr/`). Downstream stages
read the artifacts, not the conversation, so any fresh agent session continues
from the files alone.

The method is adapted from Matt Pocock's **skills** work; see
[Source and attribution](#source-and-attribution).

### Language Rule

The Baseline's Language Rule requires English for new code and infrastructure
names, while each repository declares its Reader Language for product text with
`language.reader`. Specs, ADRs, agent guides, commits and pull requests keep the
repository's existing language. A business term without a faithful translation
keeps its official acronym or its original form without accents inside an
English name.

When a term is translated or kept without accents, its Glossary Definition
records the Name in Code on an `_In code_:` line, with the name in backticks,
after the definition and before `_Avoid_`. The Spec that introduces or touches
the term records it; existing entries are not swept.

A Code Language Exception (`language.code_exception`) records the language and
the source of the owner's decision to keep an existing codebase's language.
It covers that existing codebase only; the Reader Language and Name in Code
still apply. See [Baseline decisions](commands/baseline.md).

## Why "CONTEXT-driven"

The name points at the artifact at the center of the method: `CONTEXT.md`, the
project glossary. Code, docs, prompts, task names, and TUI copy all draw their
vocabulary from it, so an agent and a human describe the same thing the same way.
Shared, written-down language is what keeps artifacts consistent across sessions
and models — it is the context that drives the work, rather than a single long
conversation an agent cannot reload.

Three artifacts carry that context:

- **`CONTEXT.md`** — the domain vocabulary. New terms are added as Specs
  introduce them.
- **`docs/adr/`** — Architecture Decision Records. Product and technical
  decisions are recorded here in the same authoring pass, never only in chat.
- **`docs/specs/<slug>/`** — the planning artifacts for one change, the only home
  of that work's plan.

## The pipeline

```text
write-idea -> write-prd -> write-techspec -> write-tasks -> implement -> qa-gate -> roundfix archive
```

Each stage reads and writes `docs/specs/<slug>/` and produces one artifact:

| Stage | Produces | Altitude |
| --- | --- | --- |
| `write-idea` | `_idea.md` — the opportunity, scored and debated | Why |
| `write-prd` | `_prd.md` — user stories and acceptance criteria | What and why |
| `write-techspec` | `_techspec.md` — contracts, data models, failure modes | How |
| `write-tasks` | `_tasks.md` + `task_NN.md` — a dependency-ordered Task Graph | Work units |
| `implement` | Completed Tasks, each with verification evidence | Execution |
| `qa-gate` | `qa/` report validating the feature against the PRD | Verdict |
| `roundfix archive` | The Archive Record is written under the archive root and the Spec folder is removed; its bytes remain in Git at `source_revision` | Record |

Not every change runs the full pipeline. The entry point depends on the change —
a large initiative starts at `write-idea`, a standard feature at `write-prd`, a
refactor or bug fix at `write-techspec`, and a trivial fix skips the spec folder
entirely. The routing rules live in
[`docs/agents/spec-routing.md`](../agents/spec-routing.md); every route converges on
`write-tasks`, so implementation always executes from a Task Graph rather than an
ad-hoc plan.

### Rule Challenges

In brainstorming, the Idea and the PRD, a recorded decision guides the solution and never bounds the goal in silence. When an accepted ADR, a Normative Clause of a guide, a glossary definition or a binding document under `docs/references/` blocks the goal, the author puts a Rule Challenge to the user: it names the rule, what the rule imposes and up to three things it prevents for this goal, and offers keep, change and retire. The rule binds until the user answers, and a recommendation, silence, a dismissal or a timeout is never an answer.

| Answer | What follows |
| --- | --- |
| keep | The solution stays inside the rule, and a Task of the Spec adds a Kept Line after the rule's text: `Kept (YYYY-MM-DD): <what was asked>; <why it stays>.` The rule is asked about again only with a new fact. |
| change | The PRD states the change of the rule as a requirement, and a Task of the same Spec changes the rule together with the work that depended on it. |
| retire | The PRD states the retirement as a requirement, and a Task of the same Spec removes the rule as the retirement rule below says. |

The Idea and the PRD record each question under `## Rule challenges`, and write `None.` there when no rule blocked the goal. An author asks at most three Rule Challenges in one Authoring Phase or brainstorming session, and the TechSpec author asks one before a design takes what an accepted ADR rejected. With nobody present to answer, only that Spec waits, as a Backlog Entry with a Waiting Declaration, and other work goes on. A rule inside a Managed Region changes only in the Baseline: the user's decision goes to the Baseline's owner as one ai-memory message, and the rule stays in force until the Baseline changes. In a Run, in a Task and in the QA gate a rule is a guard-rail, and no Rule Challenge is asked there ([ADR-0436](../adr/0436-an-authoring-phase-questions-a-rule-that-blocks-the-goal-and-the-rule-binds-until-the-user-answers.md), [ADR-0437](../adr/0437-a-rule-the-user-keeps-carries-a-kept-line-and-is-asked-about-again-only-with-a-new-fact.md)).

### Open authoring questions

An Open Authoring Question is a question the author of a PRD, a TechSpec or a Task Graph needs answered to finish its phase and that no source settles. The author states it with two or three options and the one it recommends. A user who is present is asked, and a recommendation, silence, a dismissal or a timeout adopts nothing. With nobody present, the project's Authoring Question Preference decides:

| `authoring.open_questions` | What happens with nobody present |
| --- | --- |
| `wait`, or absent | The Spec waits: no artifact of that phase is written, and an open Backlog Entry names the Spec, holds the question and carries a Waiting Declaration. Other work goes on. |
| `follow` | The session adopts the option the author recommends as a Delegated Decision. If the session lists an Author Subagent, it gives that author the exact Delegated Decision to record in the PRD. Otherwise the session records it in the PRD. The Spec goes on through authoring and delivery inside the authorization it already holds. |

In a project that declares nothing, the `unattended` Skill Mode asks once before the flow, with waiting as the recommended option, and the answer holds for the Specs of that flow.

A Reserved Question waits whatever the preference: the Idea stage and the choice an Idea Stage Judgment leaves to the user; a Rule Challenge; every authorization; a recommended option that adds scope, spends, sends data outside or contradicts a recorded answer of the user; a question without two or three options and a recommended one; and a question the author or the session cannot classify. The author says whether a question is reserved, and the session checks that before it adopts anything.

A Delegated Decision is an entry of the PRD's `## Decisions`, never a dated answer of a person:

```markdown
- delegated: 2026-11-20, prd
  - question: which failure behavior does an expired import have?
  - options: retry automatically up to 3 times; fail fast and notify the user; park it for manual review
  - adopted: retry automatically up to 3 times — it preserves the sync retry behavior
  - under: Project Config
  - answer: none yet
```

The report of the session lists every Delegated Decision of the flow, and `roundfix follow-up --status` lists the ones of every active Spec. The user's later answer wins. If the session lists an Author Subagent, it gives that author the exact later answer to record; otherwise the session records it. The answer replaces `none yet` as `YYYY-MM-DD, kept` or `YYYY-MM-DD, changed` with the user's words while no Run and no delivery of the Spec has started; after that a changed answer becomes a correction of the Spec in delivery or a Backlog Entry ([ADR-0442](../adr/0442-an-open-authoring-question-waits-unless-the-project-declares-that-the-session-follows-the-author.md)).

### Knowledge a repository publishes

When the Secondbrain is enabled, `.secondbrain-export` holds the Standard Export List between markers. The Baseline update maintains the README, glossary, user guide, references, design, lessons and marked ADR paths. Lines outside the markers are the Export Variation: repository additions or exclusions, each with a reason. For example:

```text
# roundfix:standard-export:begin
# Kept by the Baseline: roundfix baseline update rewrites the lines between these two markers.
README.md
CONTEXT.md
docs/user-guide/
docs/references/
docs/design/
docs/lessons/
docs/adr/0007-a-credit-note-never-reopens-a-closed-period.md
docs/adr/0012-a-price-change-takes-effect-at-the-next-opening.md
# roundfix:standard-export:end

# The design contract the interface follows.
DESIGN.md
# API contracts (uncomment when present)
# openapi.json
```

The Knowledge Mark says whether an ADR holds a business or product rule useful beyond development. An ADR without the Knowledge Mark is not published. The marks of the ADRs a repository already has are one change a person reviews. An Amendment List names later accepted ADRs that change part of a decision; the update fills it from notices in the ADR.

A Lesson Learned records a proven cause and solution in `docs/lessons/`. A Lesson Learned is written only when there is a lesson, and it leaves when a rule takes it in. Its form is:

```markdown
---
created: YYYY-MM-DD
---
# <The lesson in one line>

- Context: <the work it happened in>
- Tried: <what was tried>
- Went wrong: <what was observed>
- Cause: <the proven cause>
- Solved by: <what solved it>
- Applies when: <when a reader should use this lesson>
- Does not apply when: <what looks alike and is different>
- Links: <the Finding, Spec, Pull Request or commit that holds the evidence>
```

### Spec Event Announcements

A user who follows Specs on a board, a tracker or an assistant can have the
Spec skills announce each Spec Event as it happens. The skills never name a
destination: the user's own instructions, global or for the repository,
define the destination and the format, and without them no skill announces
anything or adds a report line. Each announcement carries the project, the
Spec number and full slug, the title, the event, the event date, the start
date, the proposed deadline or none, and the Spec path, plus any field the
instructions add; `completed` and `cancelled` add a summary of one to three
sentences for a business reader. An announcement never waits for a reply and
never blocks the step it follows, and an Agent inside a Daemon-assigned Run
never announces ([ADR-0354](../adr/0354-the-spec-skills-announce-spec-events-only-through-the-users-own-instructions.md)).

| Spec Event | Announced by | When |
| --- | --- | --- |
| `new` | `write-prd`, or `write-techspec` on its correction route | the Spec's first `_prd.md` is written |
| `authorized` | `write-tasks` | the first Task Graph is written for an approved `_authorization.md` |
| `deadline proposed` | `write-prd` or `write-techspec` | a real deadline is recorded in the PRD of a Spec already announced |
| `started` | the Supervisor session that started the Run or queued the item | the first Task of the Spec enters `in_progress` |
| `blocked` | the same Supervisor session | a Run of the Spec ends `Unresolved`, `BudgetExceeded` or `Failed`, or the Delivery Queue parks its item |
| `completed` | `archive-spec`, or the Supervisor session when the Delivery Queue archives | the Archive Record is written, or the queue item merges |
| `cancelled` | `archive-spec` | the Cancel Command writes the Archive Record |

### QA report reachability and verdicts

Roundfix gives the QA Agent an explicit Pull Request fact resolved from the
Spec's target branch. When that fact names an Open Pull Request, the gate can
observe approval, checks and statuses, unresolved threads, Merge-Ready
acceptance, and review-artifact ancestry through read-only `gh` and Review
Source calls. The gate never looks for a Pull Request on the Run Worktree
branch and never commits, pushes, resolves threads, or otherwise mutates the
Pull Request. When no Pull Request is open, those journeys are
environment-blocked. The pre-PR Pull Request row, recorded as `blocked
(environment: no open Pull Request)` with the Pull Request row named in its
provenance, never decides a qualifying partial and needs no Unreachable
Acceptance declaration. An outside-evidence row blocked only because the Run
sandbox denied network access, recorded as `blocked (environment: network denied: <host>)` with the outside-evidence row named in its provenance, also
never decides a qualifying partial and needs no Unreachable Acceptance
declaration. So does an outside-evidence row the gate did not look up because
the Spec's own authorization forbids that lookup, recorded as `blocked
(environment: <subject> prohibited by Spec authorization)` with the
outside-evidence row named in its provenance, where the subject names what the
authorization forbids in 1 to 80 characters without parentheses (ADR-0276,
ADR-0335). Any other blocked outside-evidence row still blocks Pull Request
preparation.

Every blocked row records its cause. A row the environment makes unreachable
counts in `rows_blocked_environment`; it does not by itself prevent `pass` when
the report contains equivalent observed or supervised evidence. A row stopped
by a finding counts in `rows_blocked_finding` and does prevent `pass`. Both
counts live in QA Report frontmatter and appear in the coverage summary.

The first QA Report on a date is
`docs/specs/<slug>/qa/qa-report-YYYY-MM-DD.md`. Same-day reruns use numeric
siblings such as `qa-report-YYYY-MM-DD-NN.md`; scope and build suffixes are not
part of the contract.

A gate can also stop before it builds its matrix, at a precondition check such
as `roundfix spec check <slug> --strict`. What that refusal leaves behind is a
complete report, not an empty one: verdict `fail`, `build` naming the commit
the gate audited, as a full report does, `rows_blocked_precondition`
counting the `blocked` rows whose provenance is `precondition`,
`precondition_check` naming the check that refused, `precondition_reason`
carrying every refusing code with the sentence beside it, and a Results table
holding the single terminal row
`| 0 | blocked | precondition |`. Row `0` is the whole matrix — `blocked`
because nothing ran, provenance `precondition` because the stop is a refusal
rather than a measurement — so a maintainer whose gate refused reads the check
and the reason from the frontmatter and decides whether to fix the Spec or the
tree. The prose justifying that row is written as a list rather than as a second
table: under the `## Results` heading only tables whose header has a `Status`
column are read as results, so every other table a report carries is evidence a
reader weighs, never a row a later run can be blocked by, and a table line there
that no header leads, such as a row after a blank line, refuses the report,
naming its line. A gate that reached its matrix writes none of those
three keys. The Daemon also records `build` in the report it closes for a
blocking mechanical result, and the pending report it seeds for the gate carries
none, because the gate's full report writes its own.

Before a later gate run, the mechanical stage validates the newest report in
that directory and nothing else, ranking by the embedded date first and the
rerun sequence second, exactly as the names above define them. Older reports are
read by nothing, so a refusal one run recorded cannot block the run that
supersedes it, and unblocking a Spec never requires deleting the evidence of why
it was blocked.

### Evidence snapshots and row carry-forward

An **Evidence Snapshot** is the Daemon's record of the repository inputs a
passing row observed at the audited head. When a failed pass is not integrated,
the next pass imports its newest QA Report and its evidence byte for byte,
proves the carry on those bytes, and then runs the Format Command before the
repository Verification precondition sees the imported files. The import is
reported by the `prior_report` phase with outcome `imported`, `none`, or
`refused`, and its payload names `commit`, `report`, `files`, and `reason`.
The `daemon.qa` phase `format` records its `stage` (`imported` or `commit`) and
`outcome` (`formatted`, `unchanged`, `failed`, or `reverted`).

Each snapshot holds one line per declared input: its ref, the number of files it
matched, and one SHA-256 digest over their sorted paths and content digests. Its
size therefore depends on rows and inputs, never on how many files a glob
matches; a report recorded in the earlier per-file form is still read.

The mechanical stage proves a carry by checking the establishing report and
head, then comparing every declared input by content. A **Carried Row** keeps
its identifier, status, original provenance, and the report and head that
established it; it counts as passed and is not executed again. The seeded
`## Row carry-forward` section records a **Carry Disposition** for every prior
row: `carried` or `re-run: <reason>`. Reasons include `re-run: not pass`, `no inputs`,
`non-repository input`, `always observed: repository Verification`, `always observed: Pull Request row`, `always observed: commit_range input`, `no evidence
snapshot`, `establishing report unavailable`, `establishing head unproven`,
`input moved: <refs>`, which names the declared inputs whose matched files
changed, and `evidence differs`.

Rows naming the repository Verification or the Pull Request row are always
observed. A row declaring the `commit_range` input kind is also always observed;
it covers a row that reads Task commits, their authorization, or their
changed-file scope. Every executed row declares its inputs, including all
sources a built binary compiles from and the module manifest. The Agent never
writes `evidence_snapshots`; the Daemon records them after the turn.

After the Agent turn, the `evidence_snapshots` phase reports outcome `recorded`,
`none`, `skipped`, or `error`, with payload fields `head`, `rows`, `report`, and
`error` as applicable. The mechanical event reports `carried_rows` and
`rerun_rows`, so the report and event stream show which rows were retained and
which were executed again.

## Adopt or update the Context-Driven Baseline

The Baseline Command is the sole public authority for adopting, updating, and
verifying a Context-Driven Baseline. It manages declared root blocks,
setup-owned guides, immutable root-instruction backups, and the Setup Manifest
at `docs/agents/setup-context.json`. It preserves repository-authored content
outside managed boundaries.

One selected Baseline Profile composes Repository Capabilities. Each selected
skill is a Skill Activation. During Baseline Readoption, the Source Baseline's
independent Normative Clause Manifest accounts for every Normative Clause,
recommendation, and Operational Contract. The interactive questions and strict
Decision Documents form the Decision Plan; the projected repository mutation
is the Change Plan. Repository policy such as an HTTP Contract Decision remains
repository-owned input; implementation evidence cannot answer it.

An Agent may start the `setup-context-driven` skill itself when its trigger
matches; the skill does not turn off model invocation. Starting it writes
nothing: the Baseline Command still writes only after the person approves the
exact Plan Digest, through `--confirm-plan <digest>`, `--yes` or the
interactive confirmation.

### Instruction hierarchy

The generated root index applies only the active tiers, in this order:

1. Universal instructions.
2. Context and documentation.
3. Spec workflow.
4. Autonomous work, when enabled.
5. Stack guidance.
6. Surface guidance.
7. Optional knowledge sources.
8. Repository-Specific Normative Rules, only when accepted residual rules
   exist.

A narrower guide may add constraints for its concern but cannot weaken a
universal Normative Clause or confirmed project decision. Each operative rule
has one semantic owner, and each active guide has one root pointer. Read the
universal tier first, then continue through the active tiers that match the
work; do not use file order or a narrower guide to override earlier policy.

Refresh a repository with a compatible Setup Manifest through the dedicated,
non-interactive update path:

```bash
roundfix baseline update --repo . --format json
```

Without confirmation, a changed managed-refresh Plan is presented and the
repository remains unchanged. The preview also lists each installed
Roundfix-owned skill older than the version the binary carries, and then
reports `plan_ready` even when the guidance is unchanged. Approve the Plan
Digest computed in the same invocation for a fleet sweep:

```bash
roundfix baseline update --repo . --yes --format json
```

The command reads the Baseline Profile and recorded decisions from the Setup
Manifest, prompts for nothing, and never invokes semantic classification. It
rewrites only Baseline-managed blocks, setup-owned guides, skills, and the Setup
Manifest. Every byte outside managed boundaries remains byte-identical,
including Repository-Specific Normative Rules, repository-rule blocks, and
authored prose in touched files.

When a plan includes History Relocations, it will report each tracked file whose
citations its History Relocations would break. These warnings use
`baseline.history.citation` for each citing file,
`baseline.history.citation.omitted` when more citing files exist than the report
lists, and `baseline.history.citation.unscanned` when a tracked file could not
be scanned. The Plan Digest covers these warnings. Planning never rewrites a
citation, and apply writes the same files.

| Option | Contract |
| --- | --- |
| `--repo <path>` | Git worktree or a path inside it; defaults to the current directory. |
| `--format <text\|json>` | Output format; defaults to `text`. JSON uses `roundfix/baseline-update-result/v1`. |
| `--yes` | Approve the Plan Digest computed in this invocation. Mutually exclusive with `--confirm-plan`. |
| `--confirm-plan <digest>` | Approve the exact Plan Digest reviewed in a previous invocation. Mutually exclusive with `--yes`. |
| `--adopt-suggested` | Adopt and report catalog suggestions only for decisions absent from the Setup Manifest. Without it, a new decision requires action and no bytes are written. |
| `--no-skills` | Skip the Repository Skill Set refresh after guidance apply. |
| `--skills-source-dir <path>` | Use an explicit offline Git checkout or bare object store for external skill restoration. |

The update exit categories are stable for automation:

| Exit | Category |
| --- | --- |
| `0` | The repository is already current, or an approved managed refresh applied and verified. |
| `1` | Apply, verification, output, rollback, or recovery failed. |
| `2` | Input is invalid, the manifest is incompatible, or the repository is unsafe. |
| `3` | First adoption, a new decision, confirmation, or retention action is required; nothing is written. |
| `130` | The operation was canceled. |

Use the interactive workflow from a terminal for first adoption, a Baseline
Profile change, or a decision the Setup Manifest does not carry:

```bash
roundfix baseline --repo . --format text
```

The interactive command detects the current state, resolves exactly one
Baseline Profile, shows one consolidated Change Plan with file changes first,
and asks once whether to apply the displayed Plan Digest. With a compatible
Setup Manifest it skips every settled question and semantic classification,
prompting only for decisions the manifest does not carry and for final Plan
Digest confirmation. It writes nothing before that final confirmation.

Each decision prompt and the contextual preservation prompt mark one visible
default. Press Enter to accept it. A still-valid value from the existing Setup
Manifest takes precedence, even when a changed Profile Digest requires
adoption again. Without a stored value, the embedded catalog suggests:

| Decision | Suggested value |
| --- | --- |
| Generated language | `English` |
| Reader Language | `English`; answer with the language the product's users read |
| Verification gate | `make verify` |
| Incremental Verification | `make verify-incremental` |
| Identifier strategy | `{"kind":"uuid-v7"}` |
| HTTP contract | `REST` |
| Frontend layout | `systems` (applies while none is recorded) |
| Branch prefix | `<type>/` (optional) |
| Better Auth provider exception | `GET` and `POST` under `/api/auth/*`, owned by Better Auth |
| Spec artifacts | Yes |
| Domain layout | `single-context` |
| External triage | No |
| Autonomous work | Yes |
| Backend runtime | `codex gpt-6.1-sol high` |
| Design runtime | `claude opus high` |
| Secondbrain | Yes |
| Repository-Specific Normative Rules carrier | Permitted when non-empty |

The branch prefix is optional. While none is recorded, the guide says "No
branch prefix is recorded" and names new work branches
`<type>/<description>` from the work's Conventional Commit type. A recorded
prefix keeps its existing sentence, and an update never asks for the branch
prefix.

The frontend layout is optional. While none is recorded, the suggested
`systems` layout applies. Recording `repository-defined` binds the layout
stated in the repository's own rules. A recorded value is kept.

UUID version 7 is a visible suggestion for `identifier.strategy`, not an
inferred answer. It applies only to new project-owned Internal Identifiers;
external provider identifiers, protocol identifiers, natural keys, and
business codes keep their source contracts. The maintainer must explicitly
keep the suggestion or provide
`{"kind":"repository-defined","guidance":"<non-empty operative rule>"}`.

When the selected Profile retains Better Auth, `auth.provider` proposes the
complete provider-owned exception: `GET` and `POST` under `/api/auth/*`, owner
`Better Auth`, with a reason covering Session, OAuth redirect, callback, and
related provider protocol routes. The maintainer must keep or change that
typed proposal. The CLI derives the matching `http.contract` exception and
refuses conflicting provider and HTTP values.

The Better Auth base path is the optional `auth.base_path` decision. While none
is recorded, the recorded provider exception stands, and `/api/auth` is Better
Auth's own default. A repository that mounts Better Auth elsewhere records its
path; the provider exception and the matching `http.contract` exception then
cover that path followed by `/*`, and the backend guide names the recorded
path.

Existing root instructions make Preservation the default; an empty instruction
inventory makes Greenfield the default. A recoverable existing profile is the
profile default. Classification, plan approval, and apply never accept an empty
answer.

The interactive command refuses redirected or absent terminal input. Scripts,
CI jobs, and Agents use `baseline update` for an adopted repository, or the
non-interactive `baseline plan` and `baseline apply` commands described under
[Automation](#automation) for first adoption and Profile changes.

### Greenfield composition and update redistribution

Greenfield composition selects exactly one Baseline Profile and renders only
the semantic guides and root pointers selected by its modules. It does not
generate a generic repository guide. With no accepted residual rules, it also
creates no `docs/agents/specific-repository.md` carrier and no root pointer to
that path.

Managed refresh does not redistribute repository-authored rules; it preserves
their exact bytes and regenerates only Baseline-managed regions. Profile changes
and Baseline Readoption account for every existing repository rule before
mutation.

Roundfix segments the current carriers without changing their
exact source bytes, then proposes one reviewed disposition for each segment:

- move the exact bytes into a repository-owned block in the active semantic
  owner, such as the domain, backend, frontend, Spec, or documentation guide;
- retain genuinely ambiguous or unmodeled rules as Repository-Specific
  Normative Rules in `docs/agents/specific-repository.md`;
- retain a recognized typed repository document at its typed destination; or
- reject or classify non-governed evidence with an individual reason.

The Change Plan exposes each source identity and digest, proposed semantic
owner, residual disposition, root-pointer effect, before and after identity,
and Upgrade Retention Contract entry. Review that complete ledger before
confirmation. No source rule can disappear or be weakened without an explicit,
reasoned disposition.

Confirmed redistribution removes recognized legacy carriers after their exact
rules have destinations. If no residual remains, the plan removes the empty
repository-specific carrier and its root pointer. If residuals remain, the
carrier contains only those accepted exact rules. Arbitrary nested instruction
carriers stay repository-owned, byte-identical, and warning-only.

### First adoption

For automation or a profile change, use `baseline plan --profile <id>` with
`preservation.mode`. The plan carries each valid **Carried Decision** and
names every missing answer in one refusal. An apply names each **Root Backup**
with a `baseline.preservation.backup.written` warning; the repository owns
those backups. Reconcile names the Setup Snapshot revision it used.

An unconfigured or incompatible repository enters adoption. Choose one
instruction mode:

- **Greenfield** creates content-addressed backups of safe root instruction
  carriers and imports none of their rules.
- **Preservation** creates the same backups, inventories each root Source
  Baseline Entry, and opens one consolidated classification review. Every entry
  must be retained as a managed entry, a recognized repository document, or a
  Repository-Specific Normative Rule, or rejected with its own reason.

Repository-Specific Normative Rules have one canonical carrier:
`docs/agents/specific-repository.md`. Baseline creates it and adds its managed
root pointer only when approved non-empty rules exist. Greenfield therefore
creates neither an empty carrier nor a dangling pointer. During adoption,
Roundfix safely migrates the exact non-empty bytes from either legacy
`docs/agents/repository.md` or `docs/agents/repository-rules.md` and removes an
empty legacy scaffold. Divergent non-empty legacy carriers block planning for
manual reconciliation; Roundfix never guesses which rules win.
Existing `0.0.1` Decision Documents that name either legacy destination are
normalized to the canonical path before the Plan Digest is computed.

Nested instruction carriers remain repository-owned and unchanged. Conflicts
found in them appear as warnings. Unsafe root carriers—external or escaping
links, cycles, unreadable paths, and special files—block planning and are never
followed.

If semantic classification is unavailable, invalid, too large, or incomplete,
the interactive workflow keeps the immutable snapshot and continues with the
same structured manual review. ACP output is a proposal only; deterministic
validation and the maintainer's confirmation remain authoritative.

### Update, profile change, and rejected plans

`baseline update` keeps the current Baseline Profile and resolves compatible
stored decisions from the Setup Manifest even when the Profile Digest moved.
It stops without writing when the profile no longer resolves, a stored decision
is invalid, a new decision needs an answer, or retention accounting is
incomplete. Use `--adopt-suggested` only when explicitly accepting suggestions
for newly introduced decisions.

The interactive workflow handles a Baseline Profile change. It retains
still-valid stored decisions as defaults, asks whether to keep or change the
profile, and produces a new complete Change Plan and Plan Digest. Profiles are
never combined.

The non-interactive path is `baseline plan --profile <id>` with
`preservation.mode`; it carries valid Carried Decisions and reports all missing
answers together. `baseline update` refuses `--decision profile=<id>` and
names `baseline plan` as the command for that change.

Rejecting a final plan does not authorize a partial write. Select the decision
area to revisit:

- Baseline Profile;
- Repository-Specific Normative Rules;
- repository divergences and decisions;
- projected files.

You can change the structured decision directly or submit a free-form
suggestion within Baseline scope. A valid suggestion is translated into
proposed decisions only. Roundfix recalculates the complete plan, requires the
digest to change, displays the new plan, and asks for confirmation again.

### ADR and Findings lifecycle

New ADRs prepend the repository-owned lifecycle overlay to the body contract in
`.agents/skills/domain-modeling/ADR-FORMAT.md`. Only `accepted` is active;
`proposed`, `rejected`, `deprecated`, and `superseded` are inactive. A legacy
ADR without lifecycle frontmatter stays active unless its body explicitly
marks it inactive, and Baseline never rewrites an existing ADR only to add this
metadata.

<!-- baseline-adr-lifecycle-template:start -->
```markdown
---
status: proposed # proposed | accepted | rejected | deprecated | superseded
created_at: YYYY-MM-DDTHH:MM:SSZ
updated_at: YYYY-MM-DDTHH:MM:SSZ
deprecated_at: null # null or YYYY-MM-DDTHH:MM:SSZ
superseded_by: null # null or ADR-NNNN
---

# <Short title of the decision>

<One to three sentences describing the context, decision, and reason.>
```
<!-- baseline-adr-lifecycle-template:end -->

Findings use `pending`, `partial`, `deferred`, and `done`, with `deprecated`,
`superseded`, `closed`, and `cancelled` as additional terminal dispositions.
Set `done` when the implementation Spec is created and
linked. This records routing completion; implementation and release have their
own evidence. Preserve the original investigation and append later evidence,
routing, and status context as dated addenda.

<!-- baseline-findings-template:start -->
```markdown
---
status: pending # pending | partial | deferred | done | deprecated | superseded | closed | cancelled
created_at: YYYY-MM-DD
updated_at: YYYY-MM-DD
# waiting_on: <who or what it waits on, in one line> # optional, with since
# since: YYYY-MM-DD # optional, the date the wait began
---

# <Area> — <short title> (YYYY-MM-DD)

<Two to four sentences describing the session or investigation, the attempted outcome, and links to adjacent evidence.>

## 1. <Finding title — symptom, not hypothesis>

- Symptom / evidence: <observed behavior, command output, identifiers, and paths needed to reproduce>
- Root cause: <proven cause, or `unknown` with what was ruled out>
- Action / suggestion: <fix, mitigation, or route to a Spec, direct change, or upstream report>

## 2. <Next finding>

## What worked — keep

<Optional evidence about behavior worth preserving.>

## Addendum — YYYY-MM-DD — <short title>

<Append new evidence, root-cause proof, status context, or routing links without rewriting the original observation.>
```
<!-- baseline-findings-template:end -->

Use `pending` for a new finding without an implementation Spec. Use `partial`
when the linked Spec covers only the selected implementation scope and record
why the rest is unnecessary. Use `deferred` only with a recorded reason not to
implement. Update `updated_at` for every lifecycle change or addendum and keep
`created_at` unchanged.

The two commented keys are a Waiting Declaration. A `pending` or `partial`
Finding, or an `open` Backlog Entry, that waits on someone or something outside
the repository may uncomment them; see [Waiting Items](commands/follow-up.md#waiting-items).

A retirement deletes a terminal Finding, Rollup or Backlog Entry, a confirmed
handoff, a finished Review Artifact, or a retired ADR in the change that
records its disposition. Git keeps the text. A citation of a deleted file uses
the Git Locator printed by `roundfix spec check`; the runtime's history
sanitize removes files an earlier layout left under the History Root. A
reference already adopted by a Spec stays in that Spec's `references/` and
archives with it. Unknown statuses require a declaration correction; they do
not imply a terminal disposition.

### Profile alignment and adaptation

The interactive workflow audits the selected Baseline Profile before
instruction classification. It prints each blocking and advisory divergence.
For profile-specific blockers, choose one explicit path:

1. **Change Baseline Profile** and audit the replacement.
2. Review a **repository-owned Profile adaptation**.
3. **Decline without writing**.

An adaptation proposal lists every module and profile-specific Repository
Capability it would remove. Review those removals, choose a valid repository
Profile ID, and let Roundfix validate and re-audit the in-memory draft. Only a
`ready` re-audit proceeds to instruction classification and the consolidated
Change Plan. The Profile file appears in that plan at
`.roundfix/baseline/profiles/<id>.json`; planning does not write it, and apply
writes it only after approval of the final Plan Digest.

Universal required capabilities cannot be removed or waived. Follow the exact
remediation reported by alignment. For example, preview a missing Context7
skill restoration:

An installed `context7` skill, the name earlier snapshots used, still satisfies the Context7 capability.

```bash
roundfix baseline skills restore --repo . --profile standard-typescript-monorepo --skill context7-cli --format json
```

Review the returned restoration Plan Digest, then confirm the same current
preview:

```bash
roundfix baseline skills restore --repo . --profile standard-typescript-monorepo --skill context7-cli --confirm-plan <digest> --format json
```

Rerun the interactive workflow after remediation. Profile alignment must be
`ready` before classification or the final Change Plan.

### Decision Documents

Use repeatable `--decision id=value` flags for scalar answers and repeatable
`--decision-file <path>` flags for strict structured input. A Decision Document
uses `setup-context-driven/decisions/0.0.1`, rejects duplicate keys and unknown
fields, and contains an ordered array of exact `{id, value}` records.

This complete greenfield input is parser-valid. Replace the decisions with the
repository owner's answers:

<!-- baseline-decision-document:start -->
```json
{
  "schemaVersion": "setup-context-driven/decisions/0.0.1",
  "version": "0.0.1",
  "decisions": [
    {
      "id": "autonomous.enabled",
      "value": true
    },
    {
      "id": "branch.prefix",
      "value": "<type>/"
    },
    {
      "id": "domain.layout",
      "value": "single-context"
    },
    {
      "id": "identifier.strategy",
      "value": {
        "kind": "uuid-v7"
      }
    },
    {
      "id": "http.contract",
      "value": {
        "mode": "Post-only"
      }
    },
    {
      "id": "auth.provider",
      "value": {
        "kind": "better-auth",
        "routeException": {
          "scope": "/api/auth/*",
          "methods": ["GET", "POST"],
          "owner": "Better Auth",
          "reason": "Session, OAuth redirect, callback, and related provider protocol routes require provider-owned GET and POST semantics."
        }
      }
    },
    {
      "id": "language.generated",
      "value": "English"
    },
    {
      "id": "language.reader",
      "value": "English"
    },
    {
      "id": "preservation.mode",
      "value": "greenfield"
    },
    {
      "id": "repository.extension.enabled",
      "value": false
    },
    {
      "id": "runtime.backend",
      "value": "codex gpt-5.6-sol"
    },
    {
      "id": "runtime.design",
      "value": "claude opus 5 xhigh"
    },
    {
      "id": "secondbrain.enabled",
      "value": false
    },
    {
      "id": "spec.scaffold",
      "value": true
    },
    {
      "id": "triage.external",
      "value": false
    },
    {
      "id": "verification.gate",
      "value": "make verify"
    },
    {
      "id": "verification.incremental",
      "value": "make verify-incremental"
    }
  ]
}
```
<!-- baseline-decision-document:end -->

For the Standard TypeScript Monorepo Profile, omitting
`identifier.strategy` or `auth.provider` makes planning exit `3` with one
`roundfix/baseline-result/v1` action-required document that names every missing
decision. Roundfix emits no partial Plan and mutates no repository file.
Invalid discriminator fields, an empty repository-defined rule, the wrong
Better Auth owner, unsupported or duplicate methods, or a conflict with
`http.contract` refuse planning the same way.

`verification.gate` selects the complete repository Verification, while
`verification.incremental` selects the fast local command generated guidance
names for Task checks. Updating a Setup Manifest that predates the incremental
decision exits `3`, names `verification.incremental`, and writes nothing. After
the repository declares the suggested command locally, rerun with
`--adopt-suggested` to record `make verify-incremental`; a later update uses
the recorded decision without that flag.

Preservation adds one `readoption` object containing the current
`sourceBaseline` identity and an ordered `dispositions` array. Each disposition
names the exact Source Baseline Entry and digest, one classification, one typed
destination or `null`, and an individual reason when rejected or classified as
non-governed. Start from the current workflow's emitted classification
skeleton; never copy Source Baseline identities or entry digests from another
repository state.

### Project Constraints

Every new PRD and TechSpec records the repository contract under which the Spec
was approved. Each row states whether the constraint is applicable or not
applicable, gives a reason, and names its operative `docs/agents/` source.
Use the confirmed values from the Setup Manifest and generated guides; do not
infer them from dependencies or implementation evidence.

```markdown
## Project Constraints

- Identifier strategy: applicable. New project-owned Internal Identifiers use
  UUID version 7; provider identifiers, protocol identifiers, natural keys, and
  business codes retain their source contracts.
  Source: `docs/agents/domain.md`.
- Authentication and HTTP: applicable. Application routes use Post-only;
  Better Auth owns `GET` and `POST` under `/api/auth/*` for its provider
  protocol.
  Source: `docs/agents/backend.md`.
- Active ADR obligations: applicable. ADR-0123 governs the change.
  Source: `docs/agents/spec-routing.md`.
- Tooling authority: applicable. No protected tooling mutation is authorized.
  Source: `docs/agents/agent-instructions.md`.
```

If a Spec proposes protected tooling work, replace the final row only after
the maintainer records express maintainer authorization and the exact bounded
repository-relative files. For example:

```markdown
- Tooling authority: applicable. The maintainer expressly authorizes edits
  only to `oxfmt.json` and `package.json`; no other tooling file is authorized.
  Source: `docs/agents/agent-instructions.md`.
```

Setup approval, a generic implementation request, or Task assignment does not
authorize tooling mutation. Task decomposition refuses an incomplete Project
Constraints section. Task execution refuses tooling work without the recorded
authorization and exact bounded files, and final QA compares the actual changed
paths with that scope. Completed and archived legacy Specs remain
byte-identical.

### Automation

A profile change runs `baseline plan --profile <id>` with `preservation.mode`.
It carries each valid Carried Decision and names every missing answer in one
refusal. Apply names every Root Backup it writes with a
`baseline.preservation.backup.written` warning; the repository must commit
those backups. Reconcile names the Setup Snapshot revision.

For a repository with a compatible Setup Manifest, update directly from the
recorded Baseline Profile and decisions:

```bash
roundfix baseline update --repo . --yes --format json
```

Omit `--yes` to review the managed-refresh Plan without writing, then rerun with
`--confirm-plan <digest>` after approving its exact Plan Digest. Exit `3` names
any decision or retention action that still needs a maintainer.

Planning is read-only and non-interactive:

```bash
roundfix baseline plan --repo . --profile standard-typescript-monorepo --decision-file baseline-decisions.json --format json
```

Automation can provide the same reviewed repository-owned adaptation as an
explicit strict Profile document:

```bash
roundfix baseline plan --repo . --profile-file team-backend.json --decision-file baseline-decisions.json --format json
```

`--profile-file` and `--profile` are mutually exclusive. The draft must use the
strict `roundfix/custom-baseline-profile/v1` schema, bind the embedded catalog,
and be a valid adaptation of a built-in Profile. A draft that adapts several
built-in Profiles binds to the closest one: the one whose modules it removes
fewest of, then whose capabilities it removes fewest of. Equally close Profiles
are refused as ambiguous. Roundfix resolves it in memory and includes its
canonical repository path and exact bytes in the portable Plan; it does not write the Profile file during planning.

Write its stdout to `baseline-plan.json` using the calling shell or process.
Exit `0` emits one complete `roundfix/baseline-plan/v1` document. Exit `3`
emits a `roundfix/baseline-result/v1` next action and no partial plan. Invalid
or mutually exclusive Profile input exits `2`.

Review the complete document, especially `fileChanges`, `managedEntries`,
`retention`, `warnings`, and `planDigest`. Apply only the reviewed artifact:

```bash
roundfix baseline apply --repo . --plan baseline-plan.json --confirm-plan sha256:<64-lowercase-hex> --format json
```

`--confirm-plan` must equal the exact `planDigest` inside the supplied file.
Apply strictly parses the file, rejects duplicate or unknown fields, verifies
the document digest, validates repository lineage and every bounded preimage,
and applies only the supplied postimages. It never recalculates or substitutes
a newer plan.

Run the reported formatter and repository Verification recommendations outside
Baseline. Repair any failure outside managed guidance. Generate a fresh plan
with the same `--profile-file` and decisions; require no file changes, or an
exact idempotent reapply at exit `0`, before reporting the adaptation current.

Plans use repository-relative paths and clone-stable Git root lineage. A plan
can move to another clone only when its Git object format, root commits,
catalog identity, selected profile, and every bounded preimage still match:

```bash
roundfix baseline apply --repo <matching-clone> --plan baseline-plan.json --confirm-plan sha256:<64-lowercase-hex> --format json
```

Treat a plan as a sensitive review artifact: it contains repository policy,
bounded preimage evidence, and exact generated bytes. Transport it through the
same access-controlled channel used for source changes.

### Automation schemas

`roundfix/baseline-plan/v1` is the portable approval artifact:

| Field | Contract |
| --- | --- |
| `schemaVersion` | Exact value `roundfix/baseline-plan/v1` |
| `repository` | Clone-stable Git identity |
| `catalog` | Embedded catalog schema and digest |
| `profile` | One resolved Baseline Profile |
| `decisions` | Normalized owner decisions |
| `retention` | Complete Upgrade Retention Contract ledger |
| `preimages` / `postimages` | Exact bounded states approved for replacement |
| `warnings` | Non-blocking repository findings |
| `setupManifest` | Proposed Setup Manifest |
| `managedEntries` | Canonical ordered change ledger |
| `fileChanges` | Derived one-row-per-path projection |
| `planDigest` | Digest binding the canonical plan and exact postimages |

`roundfix/baseline-result/v1` is returned when no complete plan exists and by
apply:

| Field | Contract |
| --- | --- |
| `schemaVersion` | Exact value `roundfix/baseline-result/v1` |
| `operation` / `state` | Operation and stable outcome state |
| `category` | Failure or next-action category when applicable |
| `message` / `nextAction` | Human-readable outcome and deterministic recovery action |
| `planDigest` | Relevant digest when one exists |
| `verifiedPostimages` | Exact verified writes; always an array |
| `warnings` | Structured findings; always an array |
| `recommendations` | Commands reported but not executed; always an array |

Requested text or JSON goes to stdout. Diagnostics and progress go to stderr.
JSON mode returns a result document on stdout once argument parsing has selected
the Baseline contract.

| Exit | Category |
| --- | --- |
| `0` | Plan emitted, apply verified, profile operation succeeded, no-op reapply, restoration complete, or assets current |
| `1` | Execution, apply, output, Baseline verification, recovery, asset refresh, or incomplete rollback failed |
| `2` | Invalid arguments or schema, unsafe repository or target, or Preflight Validation failed |
| `3` | A decision, manual classification, renewed approval, current confirmation, or fresh preimage is required |
| `130` | Operation canceled |

### Profiles

Roundfix ships `go-cli-tui`, `go-cli-typescript-monorepo`, `python`, `rust-cli`, and
`standard-typescript-monorepo`. The `go-cli-typescript-monorepo` Profile combines
the Go CLI and Standard TypeScript Monorepo modules on a composed setup.

The composed profile's root gate is expected to run `make verify-go` and
`bun run verify`. Alignment reports a non-blocking
`verification.gate.part.missing` divergence for each part a declared root Make
gate does not reach through its prerequisites or recipes.

The `python` Profile governs a Python project run with uv, ruff and pytest
through `docs/agents/python.md`, whether the project is a command-line tool, a
backend service or a worker. It fixes no application surface: rules for one
surface belong in the repository's own `docs/agents/specific-repository.md`.
Its `python` setup is the Python preset the upstream skills repository
publishes, imported by the asset sync like every other setup. Its guide makes
the gate check the lockfile offline and type-check with ty besides ruff and
pytest. It dispatches the uv, ruff, ty, pytest and Python-services skills
whenever their work arises, and the Typer, FastAPI, file-pipeline and
Streamlit skills only when the repository has chosen that tool. Like every
profile, its alignment needs the repository's declared `make` Verification
targets before a plan is ready.

Inspect a built-in or repository-owned Baseline Profile before selecting it:

```bash
roundfix baseline profile show go-cli-tui --format json
roundfix baseline profile validate go-cli-tui --format text
```

Create a repository-owned profile from one built-in profile:

```bash
roundfix baseline profile init --id team-go-cli --from go-cli-tui
roundfix baseline profile validate team-go-cli --format text
```

Repository-owned profiles live only at
`.roundfix/baseline/profiles/<id>.json`. They can reference only embedded
catalog entry IDs; they cannot compose profiles, load a user-scoped catalog,
declare executable content, or fetch remote content. Review and version the
profile with the repository.

The output keeps three concepts separate:

- A **profile expectation** is a portable role or Repository Capability the
  selected profile expects. It is not proof that the repository implements it.
- A **repository command** is executable only when Roundfix found and
  digest-bound a supported local declaration. The Baseline Command reports it
  but does not run it.
- A **recommendation** is a next command for the maintainer. It is not an
  executed action or readiness claim.

### Repository Skill Set restoration

When `.claude/skills` keeps its links, restore writes a **Claude Skill Link**
for each restored skill missing one and repairs a missing link for an installed
skill in the same transaction.

Baseline adoption reports missing or drifted external skills but never restores
them as a side effect. Preview the explicit operation:

```bash
roundfix baseline skills restore --repo . --profile go-cli-tui --skill <skill-name> --format json
```

A non-empty preview exits `3` and returns an exact Plan Digest. Confirm that
same current preview:

```bash
roundfix baseline skills restore --repo . --profile go-cli-tui --skill <skill-name> --confirm-plan <64-lowercase-hex> --format json
```

Use `--source-dir <path>` for an offline Git checkout or bare object store that
contains the declared immutable commit. Restoration validates provider,
repository, commit, source tree, complete-tree digest, target safety,
`skills-lock.json` compatibility, and the complete preimage. It updates only
the selected skill trees and lock records through the recoverable transaction.

#### When an upstream skill is renamed

The next `roundfix baseline update --yes` installs the new name. Then
`roundfix baseline skills reconcile --profile <id> --source <owner/repo> --revision <commit>` removes the old lock entry. The old directory under `.agents/skills/` is the repository's to delete, because Roundfix never deletes an installed skill tree. A second update reports `current`.

### Canonical asset synchronization

Asset synchronization is a maintainer operation, not part of repository
adoption. Check an explicit immutable canonical setups checkout:

```bash
roundfix baseline assets sync --source-dir <canonical-setups> --check --format json
```

Without `--check`, Roundfix validates the generated catalog in memory and
updates only `internal/baseline/assets/setups` through the recoverable
transaction. Both modes validate the catalog as the refresh would leave it, so a
module edit that names a skill only the refreshed snapshots list lands together
with the refresh. It never installs skills, writes to the canonical source, or
reads an installed setup skill as runtime authority.

### Recovery and troubleshooting

| Outcome | Recovery |
| --- | --- |
| Missing decision or manual classification | Follow `nextAction`, complete the strict Decision Document or structured human review, then rerun planning. No partial plan exists. |
| Confirmation mismatch | Review the supplied plan and copy its exact `planDigest`; do not edit the plan or shorten the digest. |
| Stale plan | Repository bytes, catalog identity, profile, or decisions changed. Run `baseline plan` again, review the complete replacement, and approve its new digest. |
| Cross-clone or lineage mismatch | Use a clone with matching root commits and object format, or generate and approve a plan in the target repository. |
| Unsafe carrier | Repair or remove the reported escaping, external, cyclic, unreadable, or special-file carrier, then rerun planning. Roundfix never follows it. |
| Interrupted transaction | Rerun the same public apply operation. Before validating a new write, Roundfix locks and recovers the Git-private transaction journal. Do not delete recovery state. |
| Incomplete rollback | Stop further Baseline writes, preserve the checkout and Git-private recovery state, inspect every reported path, restore trustworthy bytes from version control or the recorded preimages, then generate a new plan. Do not bypass the journal or confirmation. |
| Repository formatter or Verification fails | Repair the repository outside Baseline, run the command again, then generate a fresh plan or perform an exact empty reapply as appropriate. |

An exact reapply against an already verified postimage is an idempotent exit
`0`. Baseline verification covers only Baseline-owned outcomes: managed
postimages, immutable backups, carrier relationships, Setup Manifest identity,
retention accounting, and resolved Baseline state.

### Security and execution limits

Audit and planning are local, read-only, and network-free. Baseline never:

- installs application or Agent dependencies;
- connects to PostgreSQL or live infrastructure;
- executes repository formatter, build, test, lint, migration, or Verification
  commands;
- follows unsafe links or mutates nested instruction carriers;
- infers Normative Clauses, HTTP policy, exception ownership, or exception
  rationale from implementation evidence;
- lets ACP output authorize repository mutation;
- combines Baseline Profiles or loads user-scoped or remote profiles.

Semantic classification and rejected-plan revision use a fresh sealed ACP
Session with no tools or terminal, denied permissions, one turn, and a
two-minute deadline. Canonical input is limited to 2 MiB and 256 entries;
accepted output is limited to 512 KiB. Limit, proof, schema, tool-use, timeout,
or cleanup failure discards the proposal and returns to deterministic manual
review.

After apply, run reported formatter and Verification recommendations yourself.
Then generate a fresh plan. No file changes means the Baseline is current; do
not treat an advisory profile expectation as an executed command.

### Migrate from the script-backed setup skill

The public Baseline Command replaces direct setup-script operation. Existing
strict `setup-context-driven/decisions/0.0.1` Decision Documents remain useful
input, but old audit or preview output is not a portable Baseline Plan.

1. Install a Roundfix version that exposes `roundfix baseline --help`.
2. Stop invoking setup scripts or treating skill assets as runtime authority.
3. Run `roundfix baseline` for the interactive migration, or generate a new
   `roundfix/baseline-plan/v1` document with `baseline plan`.
4. Review the file projection, complete managed-entry and retention ledgers,
   warnings, repository identity, and Plan Digest.
5. Apply only that exact document and digest through `baseline apply`.
6. Run the reported repository commands yourself, then require a fresh empty
   plan or exact idempotent reapply.

A compatible Setup Manifest enters update. An incompatible manifest enters
Baseline Readoption and requires explicit preservation or greenfield handling;
it is never treated as permission to overwrite. There is no independent skill
engine or script fallback. If the public command refuses, follow its
`nextAction` or repair the reported state.

## How Roundfix executes it

Roundfix is the runtime for the implementation half of the pipeline. `roundfix
implement --spec <slug>` executes the Task Graph as one Run — Tasks in dependency
order, each gated by its own Verification commands — and `roundfix archive`
closes the loop after `qa-gate` passes. The operational flow is documented in the
[usage guide](usage.md); the autonomous role split (an orchestrator authors
Specs, an ACP Runtime implements them) is in
[`docs/agents/autonomous-work.md`](../agents/autonomous-work.md).

Failed QA attempts can retain QA-report-only Run Branches. Branch Integrity
Preflight excludes those branches from automatic fast-forward integration and
directs the operator to the Reconcile Command. Reconciliation classifies a
branch as `superseded` only when Git evidence proves that the target branch
already has a newer QA Report for the same Spec; `roundfix reconcile --apply`
revalidates that proof before releasing the retained branch and worktree.

The result is that planning and execution share one artifact contract: the same
`docs/specs/<slug>/` files a human reads are what the agent implements from and
what QA checks against.

The Spec Consistency Check uses an ADR horizon: `SC-ADR-RELATED` reports an ADR
for a committed Spec only when the commit that added the ADR is an ancestor of
the commit that added the Spec's `_prd.md`. Only an ADR the Spec applies or
changes draws in the ADRs that cite it: an ADR whose line under the TechSpec's
`## ADR Alternatives` begins with `not applicable`, or with `não se aplica` in a Spec written in Portuguese, stays listed, and an ADR that
cites only such ADRs opens no `SC-ADR-RELATED` gap.

The check reads the PRD's `## Unreachable Acceptance` section as the QA gate
does, and `SC-UNREACHABLE-UNREAD` names, at its line, any text in it that no
fielded declaration reads.

When a Spec attributes behavior to a decision record, its paragraph carries a
Claim Receipt: the source and a verbatim quote. The Spec Consistency Check
proves the quote against the source after normalizing whitespace, which makes
the written claim traceable without asking the check to decide whether the
quote supports it.

When a TechSpec changes a command surface, it declares a Surface Transcript
with the command, standard output, standard error, and exit code. The QA gate
reproduces each transcript through the built product; `...` matches zero or
more consecutive lines, angle-bracket text matches one or more characters in
the same line, and all other text and the exit code match exactly.

## Source and attribution

This method is adapted from **Matt Pocock's skills** —
<https://github.com/mattpocock/skills> — described there as "Skills for Real
Engineers. Straight from my .claude directory." Pocock's approach organizes
agent work as composable skills built on software-engineering fundamentals:

- **Alignment before execution** — resolve gaps between developer and agent
  before writing code.
- **Domain-driven language** — build shared terminology through `CONTEXT.md` and
  ADRs to keep agents aligned. This is the origin of the "CONTEXT" in
  CONTEXT-driven development.
- **Tight feedback loops** — test-driven development and fast verification to
  validate quality.

Roundfix adapts those ideas into this repository's pipeline (`write-idea`,
`write-prd`, `write-techspec`, `write-tasks`, `implement-task`,
`qa-gate`, `archive-spec`) and ships the authorial skill bundle in the binary.
The skills are maintained as an adaptation at
[`marcioaltoe/skills`](https://github.com/marcioaltoe/skills) and pinned through
`skills-lock.json`; the wording, task contract, and Roundfix integration are this
repository's own. Credit for the underlying method belongs to Matt Pocock.
