### spec judge

```bash
roundfix spec judge <slug> [--stage <prd|techspec|tasks>] [--format <text|json>]
roundfix spec judge --stage idea (--item <reference> [--messages <path>] | --request <path>) [--format <text|json>]
```

Raises advisory judgments about ADR attributions and goal-to-mechanism links
in one active Spec, resolved through the configured Spec Root. By default it
reads both the PRD and TechSpec. `--stage prd` judges PRD attributions;
`--stage techspec` judges TechSpec attributions and its Coverage Map against
the PRD's goals; `--stage tasks` asks for an advisory `light`, `standard`, or
`heavy` model-tier suggestion for each non-QA Task and prints
`suggested model-tier <task file>: <answer> at confidence <c>`. The suggestion
does not change any file and is never read at dispatch. These judgments read
the PRD, TechSpec, and accepted ADRs.

At every stage (`prd`, `techspec`, or both), the `source-grouping` question
also asks whether each Finding or Backlog Entry the Spec adopted belongs in
the same Spec as each open Backlog Entry (`open`) or unresolved Finding
(`pending` or `partial`). Adopted sources come from `references/_index.md`;
open sources come from this repository's `docs/backlog/` and `docs/findings/`.
For this question, only Findings and Backlog Entries are sent, with front
matter removed, Spec and ADR numbers scrubbed, and text cut to 1,500 Unicode
characters. Inbox Entries, terminal sources, and source code are excluded.

A pair with `P(same Spec)` at or above 0.3 prints
`suggested source-grouping <anchor> → <candidate>: P(same Spec) <probability>`,
with the probability to two decimal places. Answer it by adopting the open
source within the grouping bound, one context and Tasks that each earn their
verification cycle, or by stating why it stays apart. Four implementation Tasks
plus its QA gate is a reference, not a cap.
A suggestion never gates. Its recall is low:
the measured question found 27% of true pairs, so no suggestion does not
mean no source fits.

Text output lists `advisory`, `suggested`, and `skipped` results followed by
`Judge: <a> advisory, <s> suggested, <c> clear, <k> skipped; …` and the cost
and transport. Clear judgments appear only in `--format json`, whose
schema is `roundfix/spec-judge/v1`. An advisory asks the author to correct the
artifact or explain why the text stands. A skipped result proves neither a
failure nor a clean result.

When `ROUNDFIX_RUN_ID` is non-empty in the command's environment, the judge
selects no transport, reads no key or Judge Log, writes no Judge Log and sends
no request. The summary is
`Judge: skipped: inside Run <run-id>, named by ROUNDFIX_RUN_ID; <n> judgment(s) not asked`.
Every Agent Session and Verification command of a Run receives this marker
with the Run's ID. Roundfix also withholds the Judge Key Variables, including
`TYPESAFE_API_KEY`, from those children; the marker keeps the judge silent even
if a runtime restores a key from the user's shell startup.

Keys, first set wins: `ROUNDFIX_OPENROUTER_JUDGE_API_KEY`, then the shared
`ROUNDFIX_OPENROUTER_API_KEY` (both OpenRouter), then
`ROUNDFIX_TYPESAFE_API_KEY` for TypeSafe directly. Empty values count as unset.
The shared key keeps existing setups working when the judge key is absent.
The generic `OPENROUTER_API_KEY` is never read. The text summary names the
selected variable with `via <transport> on <variable>`; the JSON report and
every Judge Log line name it in `key_variable`, never by value. Without a
key, JSON has `key_variable: null` and the skip names the judge key first.
Each response's versioned model ID is recorded;
thresholds apply only to the pinned Jev 1.13 model family.

Every request appends its answer, model, transport, and cost to the Judge Log
at `<home>/.roundfix/judge/<YYYY-MM>.jsonl`, using the UTC month. The monthly
ceiling is `jev.monthly_ceiling_usd` in User Config, US$5 by default, across
both transports and every repository using that Roundfix Home. The log
contains no API key.

The judge also skips without a key, with an unreadable Judge Log, or when the
monthly ceiling is already reached. Non-English artifacts skip. Individual
judgments skip when their source does not qualify, the answering model does
not match the pin, the answer is unreadable, or another client error refuses
the request. A refused key (HTTP 401, 402, or 403), exhausted service retries,
a server failure, timeout, network error, reached ceiling, or unreadable or
unwritable log stops further requests. Judgments not asked count as skipped.

The command exits `0` whenever it ran, including advisory, suggested,
skipped, and stopped results. It never gates authoring or changes another
command's exit code. Exit `2` means invalid arguments, an unknown active Spec,
a missing PRD, or a missing TechSpec with `--stage techspec`. An unknown stage
fails with `unsupported --stage "<value>"; use idea, prd, techspec or tasks`.

### spec judge --stage idea

```bash
roundfix spec judge --stage idea --item docs/backlog/<file>.md
roundfix spec judge --stage idea --item message:<id> --messages <path> --format json
roundfix spec judge --stage idea --request <path>
```

Before the PRD of a feature is written, `--stage idea` judges whether the
feature needs the Idea stage. It takes no Spec slug and one of two inputs.
`--item` names one item that is not yet a Spec, by the reference `roundfix
follow-up` prints for it: an open Backlog Entry, a note in `docs/_inbox/` or,
with the same `--messages` file, a message entry. `--request` names a file
that holds a request the user made in the session: write the request to a
file in a temporary directory outside the repository, run the command and
remove the file. The judge receives the project's name and the one item's
kind, type, origin, title and the first 4,000 characters of its text, after
the secret scan, in whatever language it is written. Of a request file it
receives only the first line, as the title, and the first 4,000 characters;
nothing else is sent.

The judge answers three criteria, each as the probability of yes:
`shape_open` (the right shape of the solution is still open),
`unverified_assumption` (it rests on an assumption about its users, the
business or the market that it gives no evidence for) and `market_question`
(deciding to build it depends on a market or competitive question). An answer
is yes at 0.70 or more, no at 0.30 or less and unsure between. The verdict is
`indicated` when any criterion is yes, `not indicated` when every criterion is
no and `undecided` otherwise. The output always shows each answer with its
probability, and ends with a `Record:` block to copy into the
`## Idea-stage judgment` section of the Idea or the PRD.

Follow the repository's Spec routing: indicated starts `write-idea` and shows
the answers, and the user may dismiss the stage at its first question;
undecided is the user's choice, seeing the same answers; not indicated goes to
`write-prd`. The judgment never gates and changes no other command.

The command exits `0` whenever it ran. When the judge did not answer (inside a
Run, without a key, at the monthly ceiling, with an unreadable Judge Log, on a
service failure, for an item that matches a secret pattern, or when another
model answered), the first line reads `not judged: <reason>` and the output
lists the three criteria with their yes and no meanings: answer them yourself,
say that the judge did not answer, and never present your answers as the
judge's. An item typed `fix`, `perf`, `refactor` or `finding` and a Waiting
Item are not judged and nothing is sent; an active Spec, an unknown reference,
an unreadable or empty request file and a usage error exit `2`. The keys, the Judge Log, the monthly ceiling and
the Run Marker are those of the Advisory Judge above.

`--format json` prints one document with the schema
`roundfix/idea-stage-judgment/v1`: the `item` (its `ref`, `kind`, `type` and
`title`), the `state` (`answered`, `judge_unavailable` or `not_applicable`),
the `reason` when the item was not judged, the `verdict`, `judged_by`, the
`criteria` (each with its `id`, `summary`, `yes` and `no` meanings,
`probability` and `answer`), the `thresholds`, and the judge's `model`,
`transport`, `key_variable`, `calls`, `input_tokens`, `cost_usd`,
`month_cost_usd` and `month_ceiling_usd`.


These four gaps hold every active Spec, whatever its age. Before an active
Spec's next Run, add the sections and lines each finding names; the fix of every
finding names the section or line and the skill rule that requires it.


The full Spec Consistency Check reports `SC-SPEC-PATH-PINNED` as an error for
each line in a non-Markdown file that names the checked Spec's active
directory. It searches tracked and untracked non-ignored files outside the
Spec Root, its archive root and `docs/history`, regardless of Task status.
Read a fixture or an exported constant instead of the Spec's file; a Spec
archives and may be deleted. The Daemon's Settlement Check refuses a pin
introduced by the Task. Staged PRD and TechSpec checks do not run this detector.

A Task Context entry whose path under the Spec Root is missing resolves to
the same relative path under the archive root when that file exists. The
built-in `docs/specs` root resolves through `docs/history/specs`; other roots
resolve through `<spec-root>/_archived`. Existing active paths keep resolving,
and a path missing in both places still reports `SC-REF-UNRESOLVED`. An
`interface:` or `instruction:` path missing from the checked tree also resolves
when `HEAD` or the Delivery Base tracks it and the checked root is the top level
of its Git work tree, so a Task that removes a file it lists settles and the QA
gate accepts the committed removal; any other missing path reports
`SC-REF-UNRESOLVED`, whose fix says to remove the Task Context entry or declare
the path under `deletes:`.


A non-completed Task reports one `SC-VERIFY-TRUNCATED` error for each
Verification bullet whose first code span ends in a backslash or whose text
after that span has an odd number of backticks. Completed Tasks retain their
historical evidence. Repair the span before starting a Run.

With `--run-verification`, the check runs authored commands from the
working-tree Spec in a disposable checkout of `HEAD`. The shared prober first
runs `sh -n -c <command>` without executing the command. A rejected command
reports `malformed` with the shell's parser message, is never executed, and
makes the check exit `1`. A parsable command that fails remains `honest`;
a command that passes remains `vacuous`. The Daemon refuses malformed commands
before opening an Agent Session. If the parser cannot start, the existing
command probe still runs.

Before the first command it probes, the check prepares the disposable checkout as the Daemon prepares a Task Worktree: it copies the `worktree.copy` files from the repository and runs the Worktree Bootstrap once, with the configured command and `worktree.bootstrap_timeout`, so a command that needs installed dependencies or a copied file gets the verdict the Daemon gives it. A check that probes no command runs no bootstrap, and one bootstrap serves every Spec of the invocation. A Spec report whose commands ran after the bootstrap prints `Verification tree bootstrap: "<command>"` after `Verification tree: HEAD`, and JSON adds `verification.bootstrap`, a key present only then. When the bootstrap fails, no command is probed: standard output stays empty, standard error names the failure, says that no Verification command was probed and shows the bootstrap's last output, and the check exits `1`. A repository without `worktree.copy` and `worktree.bootstrap` is checked as before.

The probe runs only the commands of Tasks a Run would still execute, except
its QA gate. A completed Task's commands are not run, because
they pass once its work exists and may need preparation the disposable
checkout lacks. Each is reported as
`- <task>: not probed — "<command>" (Task completed)`, the clean verdict line
adds `; not probed (completed Tasks): <n>`, and JSON lists them under
`verification.notProbed` as `{task, command, reason}` objects with reason
`completed`, a key present only when the list is not empty. The QA gate is never probed, whatever its status,
because the Daemon routes the Task of type `qa` to its QA step and Roundfix
derives its Verification. A pending gate's command is reported as
`- <task>: not probed — "<command>" (QA gate)`, the clean verdict line adds
`; not probed (QA gate): <n>`, and JSON lists it with reason `qa_gate`;
a completed gate keeps reason `completed`. A not-probed command never changes
the exit code. A vacuous, unknown or malformed command of a pending,
in-progress or failed non-QA Task still makes the check exit `1`, and the
uncommitted-source lines still name every Task file, completed ones included.

After `Verification tree: HEAD`, the text report names each Task Graph or Task
file listed by Git status as an uncommitted Verification source:

```text
Uncommitted Verification source: <path> (<untracked|modified>)
```

These lines disclose provenance and do not refuse execution. JSON includes
`verification.uncommitted`, an array of `{path, state}` objects, empty when
all sources are committed, and reports `malformed` plus the parser message in
`verification.commands` through the `verdict` and `cause` fields.

`SC-HISTORY-RETAINED` is an error from the PRD stage once the manifest-recorded
`guide.docs-layout` region carries “A retirement deletes the file” after
whitespace collapses. Until then the detector is listed as skipped with its
reason. It reports files under the History Root's Findings, Backlog, ADR,
Review and Handoff families, terminal Findings left active, broken relative
links in Archive Records, Live Documents and the user guide, record self-links,
and Git Locators whose commit lacks the path or is unreachable from the default
branch and tags. Each diagnostic names the file and line and the deletion or
replacement Git Locator. For a broken Archive Record link to a file the record
promoted, the fix names the relative link to its `docs/references/` copy instead
(ADR-0308). Outside Git, locator resolution and validation are
listed as skipped; file checks still run. It also reports a citation that cites a removed history file without a Git Locator in any Citation Source outside docs/history, and skips a link to a file a pending Task declares in creates:. The check reads only local files and Git, including tracked and untracked, unignored Citation Sources, and sends nothing anywhere.

Claim Receipts resolve `ADR-NNNN` in `docs/adr/`, then read the newest addition
or modification reachable from `HEAD` in Git, including removed ADRs. Rollup
members resolve as unresolved Findings, existing archived files or deletions
under the active or history Findings family in Git. `SC-BACKLOG-UNMOVED` tells
a terminal Backlog Entry to be deleted, with Git retaining its text.

### Glossary Declaration

The Spec Consistency Check reads the `## Glossary` section of the PRD or
TechSpec. Each non-blank line declares a term added or changed, or explains
why a bold phrase is not a domain term:

```markdown
## Glossary

- adds: **New Term**
- changes: **Existing Term** — revise its definition
- not a term: **Example Label** — a test label
```

Use `None.` as the section's only entry when there are no declarations.
`adds` and `changes` allow an optional note after ` — `; `not a term` requires
a non-empty reason.

The glossary is each existing root `CONTEXT.md` and `GLOSSARY.md`, plus existing
files with either name reached by relative Markdown links in `CONTEXT-MAP.md`
or `GLOSSARY-MAP.md`.

A Glossary Definition is a line that starts with `**Term**:`, `**Term** —`,
`- **Term**:` or `- **Term** —`, where the list marker may also be `*` or `+`.
The em dash must be followed by a space or the end of the line. Headings,
indented or ordered list items and bold text inside a sentence define nothing.
Matching folds case and collapses whitespace; bold phrases also match a
defined term followed by `s` or `es`.

The skills rule reads `docs/references/skill-coverage.json`, the Skill Coverage
Map. Both skills detectors skip repositories without that map and PRDs whose
adding commit does not descend from the oldest commit that added the map.
An uncommitted PRD is held. The Skills Declaration is optional; omit it when
no surface is excused. Every excuse needs a non-QA Task declaring the map
under `interface:` or `creates:` to record its Coverage Review.
A Go test file, whose name ends in `_test.go`, is never a Behavior Surface source,
because no fingerprint reads it, so declaring one needs no skills Task even
when a source pattern matches it.

| Code | Reported when |
| --- | --- |
| `SC-SKILLS-MALFORMED` | A non-blank line in the PRD's optional `## Skills` section is not `- unchanged: <surface id> — <reason>`, names an unknown map surface, or has a blank reason. Runs from the PRD stage. |
| `SC-SKILLS-UNTASKED` | A non-QA Task declares a covered Behavior Surface's source under `interface:`, `creates:` or `deletes:` without a non-QA skills Task declaring a covering file under `interface:` or `creates:`, or an unchanged entry plus a non-QA Task declaring the map to record the Coverage Review. Runs from the Tasks stage. |
| `SC-SURFACE-RECORD-UNTASKED` | A pending non-QA Task declares a page under `docs/user-guide/` without declaring `docs/references/behavior-surfaces.json` under `interface:` or `creates:` and naming `-record-skill-coverage` in a requirement, or an authorization Limits line names that record. Another Task cannot cover the guide Task. A gap with no horizon, checked from the Tasks stage; repositories without the record and Specs without a Task Graph skip it. |
| `SC-SKILL-VERSION-UNTASKED` | A pending non-QA Task declares a file under `.agents/skills/<name>/` for an owned skill without its mirror, both `SKILL.md` files, `skills/testdata/owned-skill-versions.json`, or a requirement naming `-record-skill-versions`. Mirror deletions use `deletes:`; other declarations use `interface:` or `creates:`. Another Task cannot cover it. A gap with no horizon from the Tasks stage; repositories without the version record and Specs without a Task Graph skip it. |
| `SC-VERIFY-PATH-UNDECLARED` | A pending non-QA Task's Verification names a literal repository path that the Task does not declare, no Task in its dependency closure creates, and the checked tree does not hold. Declarations include `creates:`, `interface:`, `deletes:`, `instruction:` and `## Recorded paths`; directory prefixes count too. Excludes grep/rg patterns, printf/echo operands, negated test operands, variables, globs, ellipses and paths under the Spec Root. An error with no horizon from the Tasks stage; Specs without a Task Graph skip with the manifest path. Reads files only and executes no command. |
| `SC-VERIFY-SUBSUMED-SELECTOR` | A pending non-QA Task's Verification passes a pytest node id (`<file>::<name>`) together with a collection argument of the same pytest invocation that contains it: its file, a directory above it, `.`, or a node id that prefixes it. pytest 9 runs the containing argument whole and drops the node id without an error, so a test that does not exist yet goes unnoticed and the command passes before the work. Reads `pytest`, `py.test` and `python -m pytest`, also behind `uv run`, `poetry run`, `pdm run`, `pipenv run` or `hatch run` and inside `$(...)`; option values, redirection targets and globs are not collection arguments, and `--keep-duplicates` exempts the invocation. An error with no horizon from the Tasks stage; Specs without a Task Graph skip with the manifest path. Reads files only and executes no command (ADR-0315). |
| `SC-PRD-TYPE` | The PRD's optional frontmatter `type` is not one of `feat`, `fix`, `perf` or `refactor`. An error; remove the key to deliver as `feat`. |
| `SC-DECISIONS-UNRECORDED` | A PRD has no `## Decisions` section with a dated answer or the autonomous-route line naming its decision source, or the section holds a Delegated Decision entry that cannot be read: a head without a valid date and phase, a missing or repeated field, or a field in the wrong form. A gap from the PRD stage, held for uncommitted PRDs and those whose adding commit is at or after the oldest commit that added `.agents/skills/write-prd/references/clarification-record.md`. Earlier PRDs and repositories without that guide skip it; a missing PRD skips with its path. The check reads shape only. |
| `SC-GLOSSARY-UNDECLARED` | A required declaration is absent, a declaration line is malformed, or a bold candidate is neither defined nor declared. Runs from the PRD stage, reading only the PRD at `--stage prd` and both artifacts after it. |
| `SC-GLOSSARY-UNPLANNED` | An added or changed term has no binding Task, or a changed term is not defined (declare it as added). Runs from the Tasks stage with a Task Graph. |
| `SC-GLOSSARY-MISSING` | Every binding Task has completed but the glossary still lacks the declared term. The glossary must hold a Glossary Definition of the term in one of the forms above. Runs from the Tasks stage with a Task Graph. |
| `SC-ABSENCE-UNPROVEN` | A TechSpec has no Absence Evidence declaration or an item lacks its search command or result. Runs from the TechSpec stage. |
| `SC-ADR-ALTERNATIVES-UNRELATED` | A listed ADR has no line relating the design to that ADR's rejected alternatives. Runs from the TechSpec stage. A line whose relation begins with `not applicable` or `não se aplica`, matched without regard to case and also without the accent, keeps the ADR listed, and `SC-ADR-RELATED` then reports no ADR that cites only ADRs marked that way. |
| `SC-UNREACHABLE-UNREAD` | The PRD's `## Unreachable Acceptance` section holds text that no fielded declaration reads, such as a numbered item, a prose paragraph or an unindented line inside a declaration, or a declaration lacks its `criterion:`, `reason:` or `satisfied-by:` field. One finding per run of consecutive unread lines, at its first line, and the fix shows the fielded form. Blank lines, HTML comments and a first paragraph that begins with `None.` in a section that holds no declaration are read. An error from the PRD stage; a missing PRD skips it with its path. |
| `SC-COVERAGE-UNREAD` | A Coverage Map lacks its `Deviations from the PRD:` line or has a deviation that names no PRD unit. Runs from the TechSpec stage. |
| `SC-CONSUMERS-UNPROVEN` | A pending non-QA Task lacks a valid Consumer Declaration, or names a suite no Verification or valid checkpoint runs. Runs from the Tasks stage. |
| `SC-MIGRATION-CONSUMERS-UNNAMED` | A non-completed non-QA Task creates a file in a Migration Directory but names nowhere a tracked test that cites the directory or two of its file names. Name the test in the Task’s Context or consumer suites, or those of its named Integration Checkpoint. An error from the Tasks stage. |
| `SC-QA-BYTES-PINNED` | A requirement of a pending QA Task names a byte invariant and a commit-shaped hexadecimal token together; compare with the Delivery Base instead. A gap that runs from the Tasks stage. |
| `SC-QA-VERIFICATION-AUTHORED` | A pending QA Task's `## Verification` renders a command other than the one Roundfix derives. An error from the Tasks stage. After its `fix:` line the text report prints `expected block:` and the exact section as a fenced `markdown` block; JSON carries it in the finding's `expected` field, present only on a finding that has one. Replace the whole section with it, unchanged. |
| `SC-WAVE-COLLISION` | Two Tasks that are not completed and that the current Task Graph lets run in one Wave are known to touch a common repository file: a literal operand of a Verification command, a `creates:`, `interface:` or `deletes:` path the tree holds, or a path the Task's newest settlement commit on any branch changed (`prior Run settlement commit`). The summary names each shared path with its source and ends with the one edge that orders the pair, ``add a `needs` edge from Task <later> to Task <earlier>``, where the later Task comes later in graph order; the fix says the same. An error from the Tasks stage. A completed Task never collides; a Task reopened to `pending` counts again. The QA gate's precondition, the Daemon's settlement checks and its pre-dispatch refusal share this rule. At a Task Capacity above 1, `roundfix implement` refuses a Wave Collision before it records a Run, using the committed graph in Preflight Validation. |

A binding Task is a non-QA Task whose Context declares a glossary file under
`interface:` or `creates:` and whose `## Verification` text contains
`**Term**` exactly as declared. All three codes are errors, including without
`--strict`. Missing glossary files or a missing Task Graph record detector skips.

The bold rule reads single-line `**…**` spans outside fenced blocks and the
Glossary Declaration. A candidate has two to five words, no backtick, digit or
parenthesis, and does not end in `.`, `:`, `;`, `,`, `?` or `!`. Each word starts
with an uppercase letter, except `a`, `an`, `and`, `at`, `by`, `for`, `from`,
`in`, `of`, `on`, `or`, `per`, `the`, `to` and `with` after the first word.
Each uncovered phrase is reported once per artifact, at its first line.

The glossary horizon is the adding commit of
`.agents/skills/write-prd/references/glossary.md`. A PRD committed at or after
that commit must have the section in either artifact. An uncommitted PRD or
unreadable history is held to the rule once the guide exists. Earlier Specs
without a section record a skip; a Spec declaring the section is checked at
any age. The detector reads local files and Git history and makes no judge or
network call.
