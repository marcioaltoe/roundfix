### baseline

Profile-change output carries valid recorded decisions as `Carried decisions:`.
Apply names each Root Backup with `baseline.preservation.backup.written`;
reconcile names the Setup Snapshot revision. Restoration uses `create-link`
and never moves an installed skill.

```text
roundfix baseline skills list [--format <text|json>]
roundfix baseline [--repo <path>] [--format <text|json>]
roundfix baseline update [--repo <path>] [--format <text|json>] [--yes | --confirm-plan <digest>] [--adopt-suggested] [--decision <id=value> ...] [--no-skills] [--no-history] [--skills-source-dir <path>]
roundfix baseline plan --profile <id> [--decision <id=value> ...] [--decision-file <path> ...] [--repo <path>] [--format <text|json>]
roundfix baseline apply --plan <file> --confirm-plan <digest> [--repo <path>] [--format <text|json>]
roundfix baseline capabilities check [--profile <id>] [--repo <path>] [--format <text|json>]
roundfix baseline profile init --id <id> [--from <built-in-id>]
roundfix baseline profile show <id> [--format <text|json>]
roundfix baseline profile validate [<id>|<path>] [--format <text|json>]
roundfix baseline skills restore --profile <id> [--skill <name> ...] [--source-dir <path>] [--confirm-plan <digest>] [--repo <path>] [--format <text|json>]
roundfix baseline skills reconcile --profile <id> --source <owner/repo> --revision <commit> [--source-dir <path>] [--confirm-plan <digest>] [--repo <path>] [--format <text|json>]
roundfix baseline starters --profile <id> [--confirm-plan <digest>] [--repo <path>] [--format <text|json>]
roundfix baseline assets sync --source-dir <path> [--check] [--format <text|json>]
```

The root command is the terminal-only human workflow for first adoption and
later updates. It detects existing state, collects instruction preservation,
one Baseline Profile, and repository decisions, then presents one consolidated
Change Plan. Rejecting the plan returns to a selected decision area and
recalculates the complete plan. Mutation requires one explicit confirmation of
the current displayed Plan Digest.

#### Recorded Roundfix Version

The Setup Manifest's `roundfixVersion` records the release of the Roundfix that
last applied a Baseline change. A plan records the running release only when
it changes a file and that release is higher; a plan without a file change
keeps the value. Development and pre-release builds record none. `roundfix
baseline`, `baseline update`, `baseline plan`, `baseline apply`, `baseline
skills restore` and `baseline skills reconcile` refuse a newer value before
they read anything else, exit `2` and change no file:

```text
roundfix: baseline update failed: Setup Manifest "<path>" records Roundfix <recorded>, newer than this binary's <running>; a newer roundfix wrote this repository's Baseline, so use that binary or run 'roundfix upgrade'
Category: version
Next action: run roundfix upgrade, then rerun roundfix baseline update
```

#### Capability evidence and remediation

Profile alignment groups unsatisfied Repository Capabilities by requirement
strength: blocking, advisory, and informational. A blocking divergence prevents
readiness until it is resolved. An advisory divergence never blocks readiness
or apply; any optional next action appears after that statement. Informational
divergences record evidence without requesting a decision.

Executable discovery inspects each PATH candidate and resolves a bounded
symlink chain without executing the candidate or its target. A rejected
candidate reports one of these reasons:

- `link-cycle`: the chain revisited a link or exceeded the bounded hop count.
- `broken-link`: a link could not be read or its target does not exist.
- `not-executable`: the resolved target is not a regular executable file or
  lacks an executable permission bit.

When Profile alignment is blocked, the interactive prompt offers four
outcomes:

1. Change the Baseline Profile and recalculate alignment.
2. Create a reviewed repository-owned Profile adaptation. Adaptation is
   removal-only: it can remove repository-inapplicable Profile modules or
   Repository Capabilities, but cannot add policy, waive a universal
   requirement, or weaken one.
3. Remediate in the repository and re-run. This exits without writing, prints
   remediation for every unsatisfied divergence, prints the exact capability
   re-check command, and records an outcome distinct from decline.
4. Decline without writing.

After applying the printed remediation, run the exact
`roundfix baseline capabilities check` command from the prompt before returning
to planning. The re-check evaluates the same capability evidence and produces
the same capability outcomes as a full plan. It requires no decisions, resolves
no decisions, and writes nothing: no repository file, journal entry, or
configuration.

#### Retention and completion evidence

When the Baseline identifier is unchanged but the Profile or catalog digest
changes, planning requires retention accounting for every previously managed
Normative Clause. Each clause must have an explicit disposition. An
unaccounted clause stops planning with an action-required result, and Roundfix
does not offer apply.

The final result reports five independent status axes. Each axis is `verified`
or `not run`:

| Axis | Evidence reported |
| --- | --- |
| Approved postimages | The approved repository postimages were written and verified. |
| Semantic retention | Every applicable prior Normative Clause has an accounted disposition. |
| Profile alignment | The resulting Setup Manifest and selected Baseline Profile align. |
| Repository Verification | The repository's declared Verification command ran successfully. |
| Idempotence | A repeated check found no further Baseline change to apply. |

Verified postimages alone do not mean the Baseline update is complete.
Completion language appears only when semantic retention is `verified` and the
idempotence check passed.

`baseline plan` is read-only, non-interactive, local, and network-free. JSON
exit `0` emits one complete `roundfix/baseline-plan/v1` document. Missing
decisions, manual classification, or unresolved alignment exit `3` with a
`roundfix/baseline-result/v1` next action and no partial plan.

`baseline apply` accepts only a strict portable JSON plan and its exact
`planDigest`. It validates clone-stable Git lineage, the embedded catalog,
profile identity, every bounded preimage, the complete managed-entry ledger,
and its derived file projection. It never substitutes a newer plan. Matching
postimages make an exact reapply an idempotent success.

`baseline profile init` creates
`.roundfix/baseline/profiles/<id>.json` from one embedded built-in profile.
`show` resolves one built-in or repository-owned profile; `validate` checks one
ID, one direct profile path, or every repository-owned profile. Repository
profiles can use embedded entry IDs only and cannot compose profiles or load
remote executable content.

A repository profile must list every decision a template it renders requires. When it does not, `baseline profile validate` exits `2` with `custom.profile.decision.template-required`, and `baseline plan` and `baseline update` exit `3` with category `decision`. Each names the decision, the template, the entry to add to the profile's `decisions` and a `--decision` flag with the suggested value, and none writes a byte or edits the profile. Once the profile lists the decision, `baseline update` asks for it as a new decision.

A guide under `docs/agents/` that has no `setup-context-driven` marker line and sits at a path the Baseline does not manage belongs to the repository and raises no `baseline.inventory.nested-carrier-conflict`; naming the marker in its prose changes nothing. A nested `AGENTS.md` or `CLAUDE.md`, an unmarked guide at a managed path and a guide with an unknown marker still warn.

A nested `AGENTS.md` or `CLAUDE.md` enters the inventory only when `git ls-files --cached --others --exclude-standard` lists it: a tracked one, or an untracked one Git does not ignore. A copy in a path Git ignores, and a carrier inside a linked worktree, a nested repository or a submodule, is not a file of the repository: it raises no `baseline.inventory.nested-carrier-conflict` and does not enter the Plan Digest.

`baseline skills restore` is a separate confirmation-gated Repository Skill
Set operation. Its non-empty preview exits `3` with a current Plan Digest;
`--confirm-plan` applies only that exact preview. `--source-dir` selects an
offline Git checkout or bare object store containing the declared immutable
source commit. The command reads `skills-lock.json` after the source is
acquired. If the lock changes during planning before its transaction preimage
is captured, the command refuses with `lock.changed-during-plan`, exits `3`,
and writes nothing.

Restore, lock reconciliation, and the managed refresh accept both built-in
and repository-owned Baseline Profiles. A repository profile's restorable
skills are the external skills its modules require, with contracts taken
from the embedded Setup Snapshots that agree on each skill. Its restore and
reconcile payloads carry `setup: null` because it names no single snapshot.
`restore.profile-unresolved` says the profile is neither built-in nor
resolvable and names the searched `.roundfix/baseline/profiles/<id>.json`
path. `restore.snapshot-conflict` names a skill whose embedded snapshot
contracts disagree; no contract is chosen by catalog order.

The managed refresh previews its Plan without writing. `--yes` approves the
Plan Digest computed in that invocation; `--confirm-plan <digest>` approves a
previously reviewed digest. `--adopt-suggested` explicitly adopts and reports
suggestions only for decisions absent from the manifest.

`--decision <id=value>` records or changes a decision the repository's profile
selects before the plan is built; repeat it for several decisions. The value is
parsed as `baseline plan --decision` parses it, the plan and its digest cover
the changed Setup Manifest, and the result lists each one under
`declaredDecisions` with its previously recorded value. A decision the profile
does not select or fixes, `preservation.mode`, or a malformed pair exits `2` and
writes nothing. A declared decision also answers a new decision without
`--adopt-suggested`. A repository that mounts Better Auth at `/auth` runs
`roundfix baseline update --decision auth.base_path=/auth`.

`language.reader` is the required Reader Language for text the product's users
read, including MCP tool names, descriptions and parameters. An update without
a recorded answer stops with exit `3` and writes nothing; answer with
`roundfix baseline update --decision language.reader=<language>`.
`--adopt-suggested` records `English`, so use it only for a product whose users
read English.

`language.code_exception` declares that an existing codebase keeps its language
for code and infrastructure names, citing the source of its owner's decision:

```bash
roundfix baseline update --decision 'language.code_exception={"language":"<language>","source":"<source>"}'
```

A missing source is refused with exit `2` and writes nothing: no source, no
exception. The exception covers only the codebase that existed when its owner
decided, never a new codebase; the Reader Language and Name in Code still apply.
A repository-owned profile must list `language.reader` in its `decisions`, and
must list `language.code_exception` before it can declare an exception.


#### Claude Instruction Link

`AGENTS.md` is the root instruction file; `CLAUDE.md` is always a relative
symbolic link to `AGENTS.md`, with no repository option to keep a separate file.
Adoption creates the link or replaces a regular file or a safe link elsewhere.
A managed refresh creates an absent link and replaces a regular file or safe
link elsewhere only when it holds no passage of its own. A replaced regular
file gets the root backup `CLAUDE.<digest>.md`; a link's target stays untouched.

When passages remain, the plan leaves `CLAUDE.md` unchanged and refreshes the
rest. Text prints this warning; JSON carries its code, path and message in
`warnings`:

```text
Warning: baseline.root.claude-link.withheld: CLAUDE.md: CLAUDE.md holds <n> passage[s] of its own (<path>:<start>-<end>[, ...]); move each into docs/agents/specific-repository.md, then run roundfix baseline update to replace it with a symbolic link to AGENTS.md
```

Use `1 passage` or `<n> passages`. For a link elsewhere the message begins
`CLAUDE.md links to <target>, which holds`. When `AGENTS.md` is not a regular
file, the same code instead says:

```text
AGENTS.md is not a regular file, so CLAUDE.md cannot link to it; make AGENTS.md the root instruction file, then run roundfix baseline update
```

An unlinked checkout holds exactly `AGENTS.md` as regular-file bytes while Git
records mode `120000`. The plan leaves it unchanged and warns:

```text
Warning: baseline.root.claude-link.unlinked-checkout: CLAUDE.md: this checkout holds the symbolic link CLAUDE.md -> AGENTS.md as a regular file; run git config core.symlinks true, then check CLAUDE.md out again
```

Both warnings preserve the update's exit code. Move every passage into
`docs/agents/specific-repository.md` before the next update converts the file.
The command never moves a passage itself.

#### Misplaced repository rules

After reading a valid Setup Manifest, every update result names each
Misplaced Repository Rule: a passage outside a Managed Region or a region
whose bytes differ from the recorded digest. The section follows
`Unrecorded managed regions` when present and precedes `Retention evidence`:

```text
Misplaced repository rules: <n>
- <path>:<start>-<end>: <firstLine>
  Move to: docs/agents/specific-repository.md
- <path>:<start>-<end> (managed identity <id>): <firstLine>
  Move to: docs/agents/specific-repository.md
```

Each entry uses the matching form above. Paths are repository-relative and
line numbers are 1-based, measured after the apply for an applied result.
An empty report prints `Misplaced repository rules: 0`. With at least one
passage and `repository.extension.enabled` not `true`, the section adds:

```text
Next for misplaced rules: roundfix baseline update --decision repository.extension.enabled=true, then move each passage
```

JSON adds `misplacedRepositoryRules`, an array whose entries have `path`,
`startLine`, `endLine`, `firstLine`, `moveTo` and, only for a digest mismatch,
`managedId`. It is `[]` when empty and omitted before a valid Setup Manifest
is read. The field is outside the Plan Document; it changes neither the Plan
Digest nor any exit code. A detector error is a `Warning:` line and a JSON
`warnings` entry; it adds no failure.

A block another tool delimits with matching `<!-- BEGIN:<name> -->` and
`<!-- END:<name> -->` lines is not reported. The command moves nothing. A
person or a supervised Agent moves each passage into
`docs/agents/specific-repository.md`; the Agent needs the person's approval.

Roundfix checks a required external skill only for presence: an entry in
`skills-lock.json` and a folder under `.agents/skills`. It reads neither the
folder's files nor the entry's `computedHash`, never compares the skill with
its Setup Snapshot, and never replaces a present copy unasked; `roundfix
baseline skills restore --profile <id> --skill <name>` replaces one
deliberately.

The managed refresh restores only a missing skill, under `skills.drifted`.

The preview without `--yes` or `--confirm-plan` lists, under `skills.missing`
(`Skills missing` in text), each external skill the adopted modules require
and dispatch that is absent from `.agents/skills` or `skills-lock.json`: a
Missing Required Skill. Each entry names the skill and the command that
restores it, `roundfix baseline skills restore --profile <id> --skill <name>`.
`skills.status` reads `missing`; with unchanged guidance the state is
`plan_ready` instead of `current` and the exit code is `3`, as for an owned
skill older than the binary's, and `--yes` restores the listed skills. A skill
the upstream catalog retired while the Baseline still dispatches it is a
Baseline defect to report, not a skill to keep restoring by hand.
`--no-skills` skips the list, and an absent or unreadable `skills-lock.json`
adds nothing to it; `roundfix doctor` reports that state.

The skills stage loads the repository's
[Authoring Model Declaration](../configuration.md#authoring-models) from
Project Config at the repository root, with configuration warnings on stderr.
It uses the same installer as `roundfix skills install --target project`:
declared headers and subagents are written before recording the installed
folder hashes, and only its own leftover generated subagents are removed.
A configuration load or installation error fails the stage with
`apply the Authoring Model Declaration: <error>`. An installed authoring skill
that held a model or effort without a declared entry gets the same notice on
stderr as `skills install`.

After `Skills installed: <n>` and its `- installed <name>` lines, the text
report includes this line when a header, generated file or removal exists:

```text
Authoring models: <h> header(s), <s> generated subagent(s), <r> removed
```

The JSON report carries `skills.authoring` with `headers` (skill names),
`subagents` and `removed` (repository-relative paths). Each list is omitted
when empty, and the whole `authoring` member is omitted when all three are
empty. Without a declaration and without leftover generated files, the stage
prints no authoring line and carries no authoring member. `--no-skills` skips
this application along with the skills stage.

After the bundle install, an existing `skills-lock.json` entry naming an owned
skill receives the installed folder's `computedHash` and loses its `ref`;
every other field is kept. No entry or lock is created when none exists. The
result reports all changed entries in `skills.lockUpdated` and prints
`Skills lock updated: <count>` followed by one `- lock updated <name>` line for
each name. Entries whose `ref` was removed also appear in
`skills.lockUnpinned`, with one `- lock ref removed <name>` line after the
lock-updated lines.

Roundfix reads a `skills-lock.json` of version 1 or 2, the version the skills CLI 1.8 writes; every `computedHash` it writes into the lock or compares with an installed folder follows the hash algorithm of the version the file declares, and it never changes that version. Any other lock version stops the update with the next action `run roundfix upgrade, then rerun roundfix baseline update`.

The history plan names every file it will remove before approval. Each pending
unit carries sorted repository-relative `paths` in JSON: the files a removal
or conversion deletes, the Archive Records `record-links` rewrites, or the live pages `live-links`
rewrites. Text
prints the same paths in the same order as `  - <path>` lines directly under
each unit's summary.

When Pending History exists, the managed refresh adds a `History` section to
the plan. Text lists each planned history unit and its result, then prints
`History: <status>`, `History units:`, `History applied:`, `History refused:`
and `History tag:` lines when those values exist. Refusal reasons are one line.
Uncommitted changes and removed paths held by neither the History Full Tag nor
a commit the default branch reaches are refused by name and left untouched; a refusal does not block the Baseline Plan
or change the update's state. A repository-wide history precondition such as an
invalid tag makes the history section `blocked` with a one-line result.

The update lists each History Citation in text and JSON, and binds the list into
the Plan Digest:

```
History citations: <n>
- cites <path>:<line> names <target>
- cites <path>:<line> names <target> (live)
- cites <path>:<line> names <target> (live; promote with --promote <target>)
- cites <path>:<line> names <target> (promoted to docs/references/<basename>)
History stale citations: <n>
- cites <path>:<line> names <target>; history-full holds it: git show history-full:<target>
```

JSON includes `history.citations` and `history.staleCitations` arrays.
Citation objects carry `path`, `line`, `target` and `live`, with
`offer` for the Live Document promotion offer and `promotedTo` after a
promotion. A rewritten citation also carries `rewrite`. Stale History Citations are reported outside the digest, state,
category and exit code.

The repeatable `--promote <path>` flag copies a selected Legacy Archive
Folder's named file to `docs/references/` during apply. Each value must be a
clean repository-relative file inside a selected folder, outside Refused Units,
non-core, unique by basename among promotions, and absent from
`docs/references/`. The update refuses `--promote` with `--no-history`,
invalid values, refused units or occupied destinations with category `invalid`
and writes nothing.

After removals the update rewrites every History Citation it lists, in every Citation Source: each tracked text file outside the skill trees and testdata directories. A prose path that starts with ./ or ../ is resolved against the directory of the citing file. Outside Markdown the Git Locator is written without backticks. A removed link becomes its label followed by a Git Locator; prose paths become locators too. A Reduced History Entry uses its provenance path and commit when that commit remains reachable from the default branch or a tag. The rewrite reads only this repository and writes only the planned citing files.

History units are Legacy Archive Folder conversions, then `findings`,
`backlog`, `adr`, `reviews`, `handoffs` and `superseded` removals, followed by `record-links` and `live-links` repairs. They include
Reduced History Entries, legacy family trees, terminal active Findings and
Backlog Entries, retired ADRs and finished Review Artifacts the Baseline used
to relocate. A superseded ADR naming an accepted successor leaves, and the plan
appends a missing lineage line to that successor. An ADR without an accepted
successor is refused by its own path while the other ADRs leave. The
`superseded` unit holds only uncited Archive Records without
regeneration grants. Its citation check covers every surviving tracked Markdown
file outside skill trees and `testdata`, including bounded slugs in front matter.
Legacy Spec folder relocations and the live review root rename still apply.

After removal units, `record-links` repairs each surviving Archive Record's
relative links to missing files and to itself. It tries the record-relative
path, then the record's original `source` folder; the first reachable commit
holding the target wins. Before that, a link whose target, resolved against
the `source` folder, is a file whose copy `docs/references/<file>` the record
lists under `promoted` and the tree holds is rewritten to a relative link to
that copy, and the plan names `docs/references/<file>` as its rewrite
(ADR-0308). A self-link becomes the Git Locator of the source
folder. When neither path has a qualifying commit, the record-relative path
and its pull request are used. Code spans, fences, URLs and Git Locators are
not relative links. A record removed by the same plan is skipped.

The repair line is `- record-links: rewrites <l> link(s) in <n> Archive Record(s)`.
A JSON `rewrite` unit carries `links`; `History units` file and byte totals
count only files that leave the tree.


A superseded ADR's accepted successor receives a missing lineage line exactly
as `Supersedes ADR-<number> (<date>); Git keeps its text at <locator>.`
A retired ADR whose file name is not a number followed by a slug is named by its file name without the extension. The date is the day the retired ADR was superseded: its updated_at in UTC, else the committer date of the newest commit that changed it, else the committer date of HEAD.
The locator is the removed path's Git Locator. Apply appends the line after a blank line, preserves the
successor's existing bytes and never adds the same line twice. Several lines
for one successor follow removal-path order. Each line is a History Citation:
`cites <successor>:<n> names <removed>; rewrites to <line>` in history text,
and under `citations` in JSON. Baseline text prefixes the citation with `- `;
its Plan Digest binds the exact line, and an uncommitted successor refuses
the ADR unit. Successors are cited, never listed as removal paths.

`superseded_by` accepts `ADR-NNNN` or `NNNN` to select an accepted ADR
under `docs/adr/` by number. It also accepts `NNNN-slug`, `NNNN-slug.md`,
or a path whose last element is `NNNN-slug.md`; these forms select that
exact filename under `docs/adr/`. An unknown form, a missing file or a
successor without `status: accepted` keeps the refusal below.

No lineage line is appended when the successor already names the retired ADR
in its body, or when its front matter `supersedes` names it as `ADR-NNNN`,
`NNNN`, `NNNN-slug`, `NNNN-slug.md` or a path ending in `/NNNN-slug.md`.
Here the number and slug are the retired ADR's; `supersedes` can be a string
or a list of strings. Naming another ADR does not suppress the lineage line.

A superseded ADR with no accepted successor stays with this reason:
`superseded ADR has no accepted successor; name the accepted ADR that replaces it in superseded_by, or set its status to deprecated`.
History text prints `refused <path>: <reason>`; baseline text prefixes it with
`- `. JSON lists `{"unit":"<path>","reason":"<reason>"}` under `refused`.
The refusal names that ADR's repository-relative path, leaves the other
retired ADRs eligible and does not change the command's exit code.

After `record-links`, `live-links` repairs missing relative links in Live
Documents and `docs/user-guide/` pages, including the configured Spec Root.
It writes the Git Locator printed by `SC-HISTORY-RETAINED`, changes only link
spans and skips Archive Records, removed pages, self-links, code spans,
fences, URLs and existing Git Locators. A second plan after apply has no
`live-links` unit.
The repair leaves a link to a file that a Task of an active Spec declares in creates: and has not completed. It resolves a missing link by its file name when exactly one removed history file has that name.

The repair line is `- live-links: rewrites <l> link(s) in <n> file(s)`.
JSON lists unit `live-links`, action `rewrite`, sorted page `paths`, `files`
and `links`; its citations and replacement text join the Plan Digest.
Text lists each page as `  - <path>` immediately after the repair line.

Removal lines read `- <unit>: removes <n> file(s) (<b> bytes)`. A rewritten
citation appends `; rewrites to <replacement>`. `History applied:` drops the
old reduction count and appends `; rewrote <c> citation(s) in <m> file(s)` after
the History Full Tag clause. JSON unit actions are `convert`, `remove` or `rewrite` and
omit `bytesAfter`; `applied.reduced` stays 0 and the applied object adds
`rewrittenCitations` and `rewrittenFiles`. The Plan Digest binds the removals
and each citation's `rewrite`, with no `bytesAfter`. A plan writes nothing and
a second update reports the applied units current.

Adopter note: if an earlier `roundfix baseline update` or Sanitize Batch
already broke citations, run `roundfix baseline update` with the History Full
Tag present, read the `History stale citations` lines, and restore a target
you keep with `git show history-full:<path>` into `docs/references/` before
fixing the link. Specs already written to link an owner's copy need nothing,
because the owner's archive performs an Archive Relink.

JSON always includes a `history` object whose status is `skipped`, `current`,
`pending`, `applied` or `blocked`. It reports selected units, refusals, tag
action and apply counts when those values exist. Selected history is bound into
the same Plan Digest as the Baseline Plan, so `--yes` or `--confirm-plan
<digest>` approves both. Apply runs the Baseline Plan first, creates the
annotated `history-full` tag at `HEAD` when absent, and converts every selected
unit. The update never moves or pushes the tag; push it with
`git push origin history-full`.

Pass `--no-history` to leave the history section out and use the History
Sanitize Command's reviewed-batch procedure separately.

While Pending History remains, an update with --no-history still writes the retirement rule into the guide, so SC-HISTORY-RETAINED reports every retained history file on each active Spec, and the path to green is the history conversion: rerun roundfix baseline update without --no-history, or apply roundfix history sanitize batches until nothing is pending.

#### Starter Files

A Starter File is a repository tooling file offered by a Baseline module.
The `python` profile offers `Makefile`, `.roundfixrc.yml` (Project Config)
and `.github/workflows/verify.yml` (CI workflow).

```bash
roundfix baseline starters --profile python
roundfix baseline starters --profile python --confirm-plan <digest>
```

The first command previews each path as `create` when absent or `keep` when
anything already exists there, and prints a Plan Digest. It writes nothing.
A non-empty preview exits 3; an empty preview reports `current` and exits 0.
Confirm the exact printed digest with `--confirm-plan` to create only the
absent files. An existing path is never overwritten, compared or removed.

Confirming the exact preview is the maintainer's express authorization for
exactly those paths. An Agent runs the confirmation only with that express
authorization. A stale digest is refused with exit 3 and nothing written;
preview again. If a write fails, the command removes every file it created
before returning exit 1; directories it created may remain.

Once written, the repository owns each Starter File. It is outside the
Change Plan and Setup Manifest, and no refresh changes it. JSON output uses
`roundfix/baseline-starters/v1`; invalid arguments, an unknown profile or an
unsupported format exit 2.

### Documentation part

The Plan Digest covers the documentation part, and the one confirmation applies it.
Where the Setup Manifest's modules include `secondbrain`, the update keeps the
Standard Export List between `# roundfix:standard-export:begin` and
`# roundfix:standard-export:end` in `.secondbrain-export`. It lists `README.md`,
the existing glossary files and the glossary files their maps link, then
`docs/user-guide/`, `docs/references/`, `docs/design/`, `docs/lessons/` and each
non-retired ADR marked `knowledge: true`, in that order. Every standard folder
is listed even when absent. The second line is always:

```text
# Kept by the Baseline: roundfix baseline update rewrites the lines between these two markers.
```

The first update converts the list the file had and names every path that stops being exported.
It removes include lines that equal standard items, name process, lie under
process or contain process (`docs/` whole), and exclusions under process.
Process means `AGENTS.md`, `CLAUDE.md`, `docs/agents/`, `docs/backlog/`,
`docs/findings/`, `docs/handoffs/`, and the configured Spec Root and History
Root inside the repository. A converted file holds the block, a blank line and
the kept lines in their original order and bytes; a new file holds the block
and a final newline. A loss names a removed process path as `process`, or each
immediate child of `docs/` that a removed broad include no longer covers as
`process` or `other`. Later updates replace only the block; the repository's
own lines outside it stay byte-identical. Where the module is off, the export
list action is `none` and the file is neither read nor written.

A missing or repeated marker is refused, and nothing is written to `.secondbrain-export`.
The rest of the plan still applies. An end before a begin is refused too.
The five refusal forms are:

```text
# roundfix:standard-export:begin is missing
# roundfix:standard-export:end is missing
# roundfix:standard-export:begin appears <n> times
# roundfix:standard-export:end appears <n> times
# roundfix:standard-export:end comes before # roundfix:standard-export:begin
```

In every repository the update fills each ADR's `amended_by` with the union of
its listed identifiers and its body's notices: `Amended by`, `Narrowed by`,
`Extended by` or `Superseded in part by`, followed by plain or Markdown-linked
`ADR-<digits>` identifiers joined by a comma or `and`. It ignores fenced and
inline code, excludes the ADR's own identifier, keeps identifiers written by
a person and sorts by number. The line replaces an existing `amended_by` in
place or goes after `knowledge`, after `status` otherwise. A file without
frontmatter gains a header holding only that line. Every other byte stays,
including `updated_at` and CRLF line endings. Retired ADRs are neither counted
nor given a header. The update reports unmarked ADRs and assigns no mark.

JSON adds `documentation` immediately after `history`. Its members are
`status`, `exportList`, `adrs` and `adrHeaders`, in that order. `exportList`
holds `path`, `action`, `standard`, `added`, `removed`, `converted`,
`stopsExporting` (objects with `path` and `kind`) and `refusal`. `adrs` holds
`total` then `unmarked`; each header fill holds `path` and `amendedBy`.
Every array is present, including an empty one. Status is `pending` when the
export action is `create` or `update` or a header fill is planned, `current`
otherwise, and `applied` after applying a pending part. Export actions are
`none`, `unchanged`, `create`, `update` and `refused`.

Only a pending documentation part changes the digest: SHA-256 of the digest
so far and the JSON of the export action, content digest and refusal and each
header fill, written as `sha256:<hex>`. A current part leaves it unchanged.
With no guidance change or history unit, a pending part reports `plan_ready`,
exit `3`, and `guidance matches the current Baseline catalog; <n> documentation
change(s) pending`, counting files. Review the plan and rerun with
`--confirm-plan <planDigest>`, or use `--yes` to approve the digest computed
in one invocation. Each documentation write also appears in `fileChanges`:
`.secondbrain-export` as `create` or `update` with the managed entry
`export.standard-list`, each ADR as `update` with `adr.amendment-list`.

The text section follows history when pending or applied, when a marker is
refused, or when an ADR lacks a mark. Each line below appears only when it
has something to report, in this order:

```text
Documentation: <current|pending|applied>
Export list: <create|update> .secondbrain-export (<n> line(s) in the Standard Export List)
- adds <line>
- removes <line>
- stops exporting <path> (process)
- stops exporting <path> (not in the standard list)
Export list refused: <refusal>; nothing is written to .secondbrain-export
ADRs without a Knowledge Mark: <n> of <m>; they are not exported
ADR headers: <n>
- <path> gains amended_by: [<identifiers>]
```

Apply runs after guidance and history. It fills headers over the bytes the
files hold at that moment, skips files history removed, and plans the export
list again from the resulting tree before writing it. A write failure exits
`1`, reports category `documentation`, and gives this next action:
`restore .secondbrain-export and docs/adr with git restore, then rerun roundfix baseline update`.
A second update of the same tree reports nothing to do.
`--no-history` does not skip the documentation part.
Neither does `--no-skills`; no flag, configuration key or exit code is added.

### Skills the Baseline no longer requires

The Baseline no longer requires these twenty-two skills:

- `backend`: `inngest-middleware`, `inngest-setup`, `vertical-slice-architecture`.
- `frontend`: `core-web-vitals`, `fixing-motion-performance`, `frontend-docs`, `motion`, `react-hook-form-zod`, `tanstack-table`, `wcag-audit-patterns`, `web-design-guidelines`.
- `go`: `golang-lint`.
- `python`: `fastapi`, `developing-with-streamlit`.
- `rust`: `clap-rust`, `cut-release`, `rust-cli`.
- `tui-surface`: `bubbletea`.
- `typescript`: `architectural-analysis`, `business-storyteller`, `git-rebase`, `typescript-advanced`.

Run `roundfix upgrade`, then run `roundfix baseline update` to preview the changes. Review the preview and approve it with `roundfix baseline update --confirm-plan <digest>`, using the Plan Digest from the preview. Run `roundfix doctor` to check that the Repository Skill Set reports `skills: ok`, then run `roundfix baseline update` again and confirm that the second preview plans no change.

Installed copies remain. Removing one is your choice; no Roundfix command removes it. To remove a copy by hand, delete the skill's folder, its harness entry and its lock entry.

### Retired skills

A Retired Skill is a skill the Baseline no longer requires although the
upstream catalog may still list it: `council` and `the-fool` since 0.52.0;
`design-patterns`, `diagnosing-bugs`, `fixing-metadata`,
`game-changing-features`, `refactoring-analysis`, `tdd` and `to-prompt`
since 0.127.0, which the catalog removed; and the Roundfix-owned
`implement-spec` since 0.127.0. `inngest` joined them when the catalog replaced it with seven `inngest-*` skills, five of which the `backend` module requires.
No module requires or dispatches it, and the asset sync drops it from every
Setup Snapshot.

An approved update deletes each Retired Skill it proves unedited. It removes
its `.agents/skills/<skill>` folder, `.claude/skills/<skill>` entry (a link
or a folder copy), and `skills-lock.json` entry. Each folder must match the
lock entry's `computedHash`, and a `.claude/skills/<skill>` link must point
exactly to `../../.agents/skills/<skill>`. A lock entry or that link with no
folder is also deletable. Nothing outside the Retired Skills set is deleted:
`context7-cli`, `exa-web-search` and repository-installed skills stay.

The preview lists each planned deletion under `Skills retired`
(`skills.retired` in JSON), and the Plan Digest binds the deletion set. When
a deletion is the only pending change, the preview reports `plan_ready` and
exit 3. Approve with `--confirm-plan <digest>` or `--yes`; after the skills
stage the update re-inspects the planned copies and deletes nothing if one
changed. It reports deletions under `Skills deleted` (`skills.deleted` in
JSON). A preview with no deletion keeps its Plan Digest unchanged.
`--no-skills` skips both inspection and deletion.

A copy the update cannot prove unedited is kept and listed with its reason:

- `edited`: its copy differs from its skills-lock.json computedHash.
- `unrecorded`: skills-lock.json records no computedHash to prove its copy unedited.
- `unsafe`: an entry is not a skill folder or a link to .agents/skills.

Kept copies do not change the update's state or exit code. If the repository
no longer uses a kept copy, remove it by hand with these commands:

```bash
git rm -r -q --ignore-unmatch .agents/skills/council .agents/skills/the-fool .claude/skills/council .claude/skills/the-fool
rm -rf .agents/skills/council .agents/skills/the-fool .claude/skills/council .claude/skills/the-fool
git rm -r -q --ignore-unmatch \
  .agents/skills/design-patterns .claude/skills/design-patterns \
  .agents/skills/diagnosing-bugs .claude/skills/diagnosing-bugs \
  .agents/skills/fixing-metadata .claude/skills/fixing-metadata \
  .agents/skills/game-changing-features .claude/skills/game-changing-features \
  .agents/skills/implement-spec .claude/skills/implement-spec \
  .agents/skills/inngest .claude/skills/inngest \
  .agents/skills/refactoring-analysis .claude/skills/refactoring-analysis \
  .agents/skills/tdd .claude/skills/tdd \
  .agents/skills/to-prompt .claude/skills/to-prompt
rm -rf \
  .agents/skills/design-patterns .claude/skills/design-patterns \
  .agents/skills/diagnosing-bugs .claude/skills/diagnosing-bugs \
  .agents/skills/fixing-metadata .claude/skills/fixing-metadata \
  .agents/skills/game-changing-features .claude/skills/game-changing-features \
  .agents/skills/implement-spec .claude/skills/implement-spec \
  .agents/skills/inngest .claude/skills/inngest \
  .agents/skills/refactoring-analysis .claude/skills/refactoring-analysis \
  .agents/skills/tdd .claude/skills/tdd \
  .agents/skills/to-prompt .claude/skills/to-prompt
```

Then delete the kept copies' corresponding entries from `skills-lock.json`
by hand, because the skills CLI's `remove` can leave a project lock entry
behind, and commit. The next `roundfix baseline update` no longer lists
those skills.

### Skills that run scripts

The TypeScript setup's `ui-ux-pro-max` runs its searches through Python
scripts in its own folder, so they need Python 3; the standard library is
enough. Without Python, the skill still applies its `SKILL.md` rules and
its quick reference. No Baseline command checks for Python.

`baseline skills reconcile` removes only lock entries proven absent from one
source repository at the exact 40-hex commit passed with `--revision`, and only
when the selected Profile does not require them. A non-empty preview exits `3`
with its Plan Digest; `--confirm-plan` applies that exact plan and retains every
installed skill tree. When a Profile-required skill is absent at the selected
revision, the command blocks with exit `3` and finding
`reconcile.required-removed`, prints `plannedChanges: []` and
`planDigest: null`, and writes nothing. Mutable revisions are refused before
source acquisition. Reconciliation reads `skills-lock.json` after the source
is acquired. If the lock changes during planning before its transaction
preimage is captured, the command refuses with `lock.changed-during-plan`,
exits `3`, and writes nothing. Doctor remains offline and read-only; it never
reconciles or edits the lock.

`baseline assets sync` is a maintainer operation over an explicit canonical
setups directory. `--check` is read-only. Refresh validates the generated
catalog before updating only Go-owned canonical setup snapshots.

Baseline requested output goes to stdout; diagnostics and progress go to
stderr. Exit categories are `0` success or current no-op, `1` execution,
verification, output, recovery, or incomplete-rollback failure, `2` invalid
input/schema or unsafe repository, `3` another owner action or renewed
approval is required, and `130` cancellation. Baseline reports repository
formatter and Verification commands as recommendations but never runs them.

For the adoption, automation, Decision Document, cross-clone, migration,
recovery, and security procedures, read
[CONTEXT-driven development](../context-driven-development.md#adopt-or-update-the-context-driven-baseline).

When `baseline update` or `baseline plan` refuses with
`collect bounded HTTP route candidates`, the message names the exceeded bound,
the measured files and bytes, and the five largest sources with their sizes.
The bounds are 256 files and 2,097,152 bytes and cannot be raised. Under the
backend package, directories named `tests`, `test`, `__tests__` or `e2e` and
files named `*.test.*` or `*.spec.*` count toward no bound.
The Next action names `packages/backend`: inspect the named files, shrink or
split route sources, or move test code under one of those skipped names, then
rerun the command.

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

## List required skills

`roundfix baseline skills list` prints the embedded catalog’s Required Skills List without a repository. Text is the default; `--format json` prints a document with `schema` set to `roundfix/baseline-required-skills/v1` and a `modules` array of objects containing `module` and `skills`. Modules and their direct skills are sorted by identifier. A module without skills has an empty JSON array and prints `<module>: none` in text. Each release publishes `baseline-required-skills.json` containing exactly the bytes printed by `--format json`.
