### review

```bash
roundfix review [--base <ref>]
roundfix review dispose <finding-id> --dismiss --evidence <text>
roundfix review dispose <finding-id> --fixed-by <commit> [--class <class> --reason <text> [--artifact <artifact>] | --correction <id>] [--spec <slug>]
```

Runs the configured pre-Pull-Request reviewer over the current candidate. The
workflow computes the candidate diff from the merge base of the current head
and the selected base, then hands that diff to the configured reviewer in a
read-only session; it does not ask the reviewer to discover the candidate. Every
review prompt lets the reviewer open repository files and, right after that
line, adds: `A diff hunk shows only the lines near a change. Before a finding
states that an import, declaration, symbol or closing part of a block is missing
or undefined, read the whole file in the repository, which holds the head
commit, and raise the finding only if the file confirms it. Before a finding
states that a file, ADR or other record the change names or links to does not
exist, look for it in the repository, which holds files the diff leaves out, and
raise the finding only if it is not there.`
Directly after it, the prompt adds: ``Read `docs/agents/agent-instructions.md` when the repository has it. When it states a language for code and infrastructure names, report as a finding each name the candidate adds that breaks that rule: an identifier, a file or folder, a database name or another kind the rule lists. Do not report a name the candidate did not add or a business term the guide lets keep its original form. When the guide states no such rule, report nothing for it.`` The
resulting record names the repository, that merge base as `baseCommit`, the
resolved base tip as `baseTipCommit`, the head commit, effective provider, and
policy source. A head with no shared history with the selected base exits `2`
before any reviewer call or readiness probe.

The review prompt forbids the reviewer a cross-project message.

Every reviewed diff omits changed paths under a Spec's `qa/evidence/` in
both the resolved Specs Root and its archive root, with reason `qa-evidence`.
The QA Report stays in the diff. It also omits `.agents/skills/<name>/` for
names in the `skills` map of `skills-lock.json` at either end of the diff,
with reason `upstream-skill`; a skill dropped from the head lock remains
omitted. A missing lock omits no skills for that revision. An unreadable or
malformed lock blocks with `review scope: read skills-lock.json: <error>`.
Deleted files under `docs/history/`, except Archive Records, are omitted as
`retired-history`. A file matched by an exact or glob entry in
`delivery.derived_paths[].paths` is omitted as `generated`. Matching uses
whole-path Go `path.Match`; directory entries ending in `/` never omit files.
Declarations come from Project Config at the candidate's base commit, never
from its head or an intermediate segment head. A base without Project Config
omits no generated files. An unreadable base configuration blocks with
`review scope: read derived paths: <error>` before a provider call.

A file matched by an entry in `pre_pr_review.omit_paths` in the Project Config
at the candidate's base commit is omitted as `omit-path`. Entries use the same
grammar as `delivery.derived_paths[].paths`; a directory entry ending in `/`
omits every file beneath it. The key is read from the base commit and never
from the candidate's head or an intermediate segment head.

Omission precedence is `archived-spec-source`, `qa-evidence`, `upstream-skill`,
`retired-history`, `generated`, then `omit-path`. These rules apply to round one's
candidate, round two's delta and the Correction Review delta.

A changed file matched by `pre_pr_review.data_paths` in the Project Config at the candidate's base commit, and by no omission above, is a Review Data Path with reason `data-path`. It leaves every code diff, in every round, and is reviewed apart: after the omission list the code prompt adds `Reviewed apart, after this diff, in Data Review Segments: <n> path(s) of pre_pr_review.data_paths.` and one `<path> (data-path)` line each. The record's `omittedPaths` never lists it.

The diff of the Review Data Paths, from the start of the round's code diff to the head, is sent after the code prompts, in the same session, as at most four Data Review Segments. Whole files are packed in path order while a segment fits the provider's bound, the 917504-byte diff bound for `codex` or the token budget for `claude`; a file that does not fit alone is cut at its hunks, and a hunk at its lines, each piece keeping the file header and a recomputed hunk header. Each prompt starts with `Data Review Segment <i> of <d>: pre_pr_review.data_paths changes <from>..<head> of the candidate; answer for this segment only.` The record lists `dataSegments` with their `paths`, `diffBytes` and, for `claude`, `estimatedPromptTokens`; a finding from one carries `dataSegment` and is anchored against that segment's diff; the answer file joins the answers under `--- Data Review Segment <i> of <d> ---`, after the code answer under `--- Review ---` or its Review Segment headers. A fifth segment blocks with `review data too large: <bytes> bytes of pre_pr_review.data_paths needs <d> data review segments; a review allows at most 4`, and a line that fits no segment with `review data too large: line <n> of <path> does not fit one data review segment`, each with the size suffix.

For an Archive Record added under the archive root, the diff also omits
deletions under its `source`, with reason `archived-spec-source`, and keeps
the record. PRD Decisions and the TechSpec come from Git at
`source_revision`. Only a file named `NNNN-<slug>.md` that declares the Archive
Record schema is read as a record. Other Markdown files directly under the
archive root are ignored. The reader first fetches `refs/pull/<N>/head` when
the commit is absent; only when that fetch fails is context skipped while the
Spec stays in `archivedSpecs`; blocking findings still require a corrective
Spec.

After the diff block, the prompt lists the sorted omitted paths and their
reasons, introduced by `Omitted from this diff (not reviewed): <q> path(s) of
QA evidence, <u> of upstream-managed skills, <a> of archived Spec sources, <r>
of retired history, <g> of generated files`; only when `<o>` is not zero does
the summary gain `, <o> of pre_pr_review.omit_paths.` The record's
`omittedPaths` is the same sorted array of `{path, reason}`, always present as
`[]` when empty. `diffBytes` measures the diff text sent in that round, or the
measured diff when the bound blocks it. Older records without these fields
remain readable.

For `codex` round 1, a scoped candidate diff above 917504 bytes is reviewed
in at most four Review Segments. A Review Segment is a consecutive
first-parent commit range whose scoped diff fits the bound. Roundfix lists
`git rev-list --first-parent --reverse <base>..<head>` and greedily grows each
range while its scoped diff stays within the bound. It prepares one read-only
Agent Session and sends each segment prompt in order through `RunPrepared`.
Each prompt starts with:

```text
Review Segment <i> of <k>: commits <segment base>..<segment head> of the candidate <base>..<head>; answer for this segment only.
```

Only the first prompt carries the Spec context. The first blocked or failed
answer stops the sequence. Otherwise one record merges the findings as `F1`,
`F2`, and so on in segment order, each carrying a one-based `segment` number.
Each anchor is checked against its own segment's diff. The record's optional
`segments` array holds `{base, head, diffBytes}` for each range; `diffBytes`
on the record is their sum. The answer file joins the answers under
`--- Review Segment <i> of <k> ---` lines. Unsegmented and older records omit
both `segments` and the finding's `segment` field. Verdict reuse,
dispositions, convention validation and round accounting remain per candidate
head: all segments are one round.

Each diff the segment plan measures starts from the Effective Base of the commit it ends at, the merge base of that commit with the review's merge base. A commit cut from an older default branch is measured from that older commit, and a merge of the default branch from the earlier commit's change carried onto the merged base with `git merge-tree --write-tree`, so no segment shows the default branch's own work. A segment whose diff starts elsewhere than its base records `measuredFrom`, the commit or tree it starts from, and its prompt adds a second header line: `This segment's diff starts from <measuredFrom> instead of <segment base>, so it leaves out what the default branch changed.` A carry that conflicts measures the segment from its Conflicted Carry, and the prompt adds, after that header line, `Carrying <segment base> onto the default branch conflicted; where tree <measuredFrom> holds Git's conflict markers, the diff shows how the candidate resolved the conflict.` and, when Git lists conflicted paths, `Conflicted paths: <path>, <path>.`

A single commit above the bound, or an oversized round-2 or Correction Review
delta, still blocks with exit `2` before any provider call, readiness probe or
session preparation:
`review diff too large: <bytes> bytes after omitting <n> path(s) exceeds the
review bound of 917504 bytes`. A candidate needing more than four segments
blocks at the same boundary with `review diff too large: <bytes> bytes after
omitting <n> path(s) needs <k> review segments; a review allows at most 4`.
Round 2 and the Correction Review are never segmented. A Correction Review
applies the byte bound with either provider. A Claude round-1 prompt above its
budget is reviewed in at most four Review Segments, each prompt as sent
estimated within the budget. Each Claude segment records
`estimatedPromptTokens`; a segmented record's estimate is the sum of its
segments, and each estimate covers the header, instructions, segment diff,
omissions and, for the first segment, the Spec contexts. A single commit whose
segment prompt does not fit keeps the unchanged Claude refusal, and a fifth
segment refuses with `review prompt too large: <n> estimated tokens after
omitting <k> path(s) needs <s> review segments; a review allows at most 4`.
Round-2 and Correction Review Claude prompts above the budget keep their
unchanged refusal; Correction Review still uses the byte bound. Every size
refusal keeps its existing text and appends the API Contract 6 suffix,
containing `; largest files in the diff: <path> (<bytes> bytes)` and
`; pre_pr_review.omit_paths in the base commit's Project Config leaves
generated files out of the review`. The suffix ranks the measured diff's file
sections by bytes descending, with ties by path ascending, and names up to
three files. On a runtime failure carrying
`agent.BatchFailureError` stderr, `runtimeStderrTail` records its last 10 lines
capped at the last 1,024 bytes. The reason text is unchanged; the tail field
is omitted when empty.

`--base <ref>` selects the base Git ref. When omitted, Roundfix uses the Default Branch Head.

The configured policy accepts `codex`, `claude`, `coderabbit`, and `none`.
Explicit `none` performs no reviewer call and no readiness probe, records a
configured omission, and exits `0`. `claude` runs through the same read-only
review path as `codex`. `coderabbit` remains refused because no supported local
CodeRabbit review surface is installed or specified; it exits `2` as blocked
instead of being treated as an omission.

Roundfix classifies the reviewer's answer by substance rather than exact
formatting. It recognizes a `No findings` verdict after case folding,
surrounding Markdown emphasis, and trailing punctuation are normalized, or a
`Findings:` verdict with its findings text. A leading, sole no-findings verdict (`No findings`, or `Findings:` with
`none`, `n/a`, or `no findings`) may carry later Review Notes in the record's
`notes` field. A later source location with a line number still blocks unless
the line begins with a no-defect phrase. Content before the verdict blocks.
Under a findings verdict, an entry beginning with `no defect`, `not a defect`,
`no issue`, `no finding`, `no problem`, `no change needed`, or `no action needed`
(after removing emphasis and backticks and folding case), either at its start
or after a leading location token and `: `, ` — `, ` – `, or ` - `, is a
Review Note. Notes are never validated, disposed, or sent to correction;
remaining findings are numbered from F1, and an all-notes review passes.
Any other
headerless answer blocks as ambiguous. A line that normalizes to `Findings`
after an optional trailing ASCII or fullwidth colon is removed starts the
findings body. A verdict-shaped line after that header is findings text and does
not create a conflict. Exactly one verdict must be present; both verdicts or
neither verdict block the review. Roundfix reads the verdict from the
reviewer's final message. The answer file keeps every message, separated by a
blank line. The record `pre-pr-review.json` and answer
`pre-pr-review-answer.txt` live under `pre-pr-review/<checkout key>/` in the
Artifact Directory, and the review record's `answerPath` names that answer
file. Roundfix never reads another checkout's record.

The checkout key is named from the resolved checkout path. Each non-reused
`reviewed`, `findings`, `findings-dismissed` or `ceiling-closed` verdict also
keeps a Reviewed Head Record at `heads/<head commit>.json`. A later round never
replaces it at another head; a reused, blocked or omitted record writes none.
Roundfix sets
`answerPath` only when the prompt reached a reviewer; a pre-prompt failure has
no answer path or answer file.

If a read-only `end_turn` session exits after refusing a permission request,
the record sets `permissionRefused` to true and the answer's verdict still
decides the outcome. A findings verdict keeps the usual finding ids `F1`...
`Fn`, disposition rules, and exit `1`; a no-findings verdict is `reviewed`
with exit `0`. A blocked reason ends with ` (after the read-only session
refused a permission request)`.

If the final answer contains a line starting with `Prompt is too long`, the
review blocks with exit `2` and the reason starts with `review prompt too
long:` followed by that line. The line comes from the final answer, whether
the runner returned an error or a parsed result.

Before it classifies the answer, Roundfix drops the Codex CLI warnings that
precede it: a resumed session that changed model, and project instructions cut
or skipped by the `project_doc_max_bytes` budget. Any other text before the
verdict still blocks the review.

For `claude`, Roundfix estimates the whole prompt at two bytes per token and
records the estimate in `estimatedPromptTokens`. An estimate above 500,000
tokens refuses the review before readiness and any provider call, with a
reason containing `half of its 1000000-token context window`. The 917504-byte
diff bound applies to `codex` and to the Correction Review with either
provider; its existing reason text is unchanged.

A findings record keeps the reviewer's original `findings` text and also lists
each finding as `F1`, `F2`, and so on in `findingItems`. The reviewer prompt
asks for one `- ` list item per finding. Start each item with `path:line` or
`path:start-end`, optionally backticked, naming a line of the candidate diff.
For a comma-listed anchor, only the first range counts. An anchor followed by
a period or a semicolon reads as one followed by a space when a space or the end
of the finding comes next, so an anchor may end a sentence; `path:2.5` and
`path:2.md` are not anchors. Describe what breaks in a clause beginning with
`Failure:`. An older record without `findingItems` derives the same identities from its findings text when
Roundfix reads it.

The prompt carries Delivery Conventions version
`roundfix/delivery-conventions/v4`. These describe what a delivery writes by
design, and the prompt carries them verbatim:

- C1. A Spec's QA Report records the head it audited and is committed after
  that head, so it never names the commit that records it.
- C2. The Daemon writes a Task file's status after the Task's Verification
  passes, its `## Carry-forward provenance` section for non-QA Tasks only,
  and `## Recorded paths` only when a Task changed a path it did not
  declare; a QA Task settles on its committed QA Report and carries none of
  these sections. The Agent writes a non-QA Task's `## Result` during its
  turn, while the Daemon holds the Task `in_progress`, so a Result that
  reports the status as `in_progress`, unchanged or Daemon-owned states what
  was true when it was written and does not contradict a `completed` status.
- C3. The archive commit adds an Archive Record at the archive root and removes
  the Spec folder, whose bytes stay in Git at source_revision; legacy archives
  move the folder and stamp its front matter.
- C4. A planning candidate authors a Spec whose Tasks are all pending and
  which has no QA Report; that Spec's own delivery implements it and is
  reviewed then.
- C5. A Spec archived through the QA Archive Override records `qa_override: true`,
  `qa_override_approval` and `qa_override_reason` in its archived `_prd.md`
  front matter; its QA Task keeps its observed status and its QA Report its
  observed verdict. For an Archive Record, these fields are in the record and
  the unchanged QA Task and Report stay in Git at source_revision.

Roundfix checks each anchor against the same candidate diff supplied in the
prompt. Context and added lines count, as does the new-side start line of a
pure deletion. Deleted files and files changed without a hunk, such as binary
or rename-only files, hold every line. A range counts when any line overlaps
a held line. A missing or out-of-diff anchor records
`dismissed-by-validation`, rule `unanchored`, with its reason, and prints a
diagnostic on stderr.

Validation has three dismissal rules. `unanchored` is the mechanical anchor
check above. `convention:C1` through `convention:C5` requires the whole anchor
to lie in that convention's mechanically computed region and, except for a
Result Status Note below, a sealed validator judgment that the finding merely
restates it. `no-failure` requires
that the finding has no `Failure:` clause and the validator judges that it
states no failure. A finding with a failure clause cannot receive that rule.
C3 and C5 regions lie only under the archive root; an anchor under the active
Spec root receives neither. C5 applies to an Archive Record,
`<archive-root>/<slug>.md`, only when that record at the review head has
disposition `qa-override` with `qa_override: true` and non-blank
`qa_override_approval` and `qa_override_reason`. It applies to a file under a
Legacy Archive Folder, `<archive-root>/<slug>/`, only when that folder's
`_prd.md` front matter at the review head records `qa_override: true` and
non-blank `qa_override_approval` and `qa_override_reason`; when
`<archive-root>/<slug>.md` is an Archive Record, a file under
`<archive-root>/<slug>/` is judged by that record. Missing or incomplete
records and active Specs are ineligible for C5.
Other anchored findings stand. Each item's validation records `stands` or
`dismissed-by-validation`, with the dismissal's rule and reason.

A Result Status Note is a line of a non-QA Task's `## Result` that contains
`in_progress` or `Daemon-owned` in any letter case; the Agent writes it
while the Daemon holds the Task `in_progress`. Before the validator is
asked, Roundfix dismisses a finding with rule `convention:C2` when, at the
review head, the whole anchor lies in a Task file's C2 region, the Task's
front matter has one `status: completed` line and no `type: qa`, its `##
Result` holds a Result Status Note, and the finding's text contains
`completed` and one of `in_progress`, `in progress` or `Daemon-owned` in any
letter case. Its reason is `Result Status Note: the Agent wrote this Result
while the Daemon held the Task in_progress, and the Daemon wrote completed
after the Task's Verification passed (C2)`. A review whose findings are all
dismissed this way reads `findings-dismissed`, and its `validator` stays
`not-needed`.

Only anchored findings inside a convention region or lacking a failure
clause, and not dismissed as a Result Status Note, are sent to the
validator. It uses the review's selected runtime in a sealed
session and may use no tools. The session works in a new private directory
outside every checkout. When the reviewed checkout's root holds a regular
`.ai-memory.toml` of at most 64 KiB, Roundfix copies it into that
directory, which holds nothing else, so a tool that names its project from
the working directory records the session under the reviewed repository.
The validator fails closed: an unavailable
runner, timeout, tool use, malformed answer, missing or duplicate finding ID,
ineligible rule or blank reason leaves every asked finding standing. The
record's `validation` identifies the conventions version and reports
`validator` as `not-needed`, `ran` or `unavailable`, with the unavailable
reason. Each validation dismissal prints its ID, rule and reason on stderr.

If every finding is dismissed by validation, the outcome is
`findings-dismissed` with exit `0`, without writing a ledger disposition. If
none carries a readable anchor, the review blocks with exit `2` and reason
`findings name no file and line`. Records without validation fields remain
readable and their findings count as standing.

Use `roundfix review dispose` to record one disposition for one finding. A
dismissal requires non-blank evidence. It is accepted at the reviewed `HEAD`,
or at a descendant when the finding's recorded anchored lines are unchanged
byte for byte at the same line numbers. Roundfix reads both commits through
Git, never the working tree; a start line of `0` compares the whole file. It
refuses a head that does not descend from the reviewed head, a finding without
a recorded anchor, or an anchor whose file is missing, whose lines no longer
exist, or whose lines changed or moved. Dismiss before committing a fix that
changes or moves those lines. A fix requires a resolving commit that differs
from and descends from the reviewed head and is reachable from the current
`HEAD`. Evidence is copied as text and is never executed. When the reviewed
head is no longer in the repository, both forms refuse with `reviewed head
"<commit>" is no longer in the repository; run roundfix review to open a new
Reviewer Lineage`.

Successful dispositions append one JSON line to
`pre-pr-review-dispositions.jsonl` in the Artifact Directory and print that
same line. The line ties the finding's identity and text to its repository and
reviewed head, and records either `evidence` or `fixedBy` with an RFC 3339 UTC
timestamp. An accepted dismissal after a fix keeps `headCommit` equal to the
reviewed head and adds `currentHead` as the last field, naming the HEAD where
the anchor was proven unchanged. A dismissal at the reviewed head omits
`currentHead`. The ledger is append-only. Roundfix refuses a missing or
mismatched findings record, an unknown identity, invalid or blank forms,
dismissals that fail the ancestry or recorded-anchor proof above, invalid
fixing commits, and a second disposition. It also refuses a finding already
`dismissed-by-validation` with
`finding "<ID>" was dismissed by validation (<rule>)`. Every refusal
exits `2`, starts stderr with `roundfix: review dispose refused:`, and appends
nothing.

For `codex` and `claude`, a findings verdict stands for its repository,
`baseCommit`, head commit, and provider while the base branch moves. When the
Artifact Directory already holds a matching `findings` or
`findings-dismissed` record, Roundfix reuses it before preparing, probing, or
prompting an Agent session. The reused record sets `reused` and carries the
ledger entries whose repository, head, finding identity, and text match its
`findingItems` in `dispositions`.

When every finding is dismissed by validation or has one evidence-backed
`dismissed` disposition, the reused record reports `findings-dismissed` and
exits `0`. Otherwise it remains `findings`, exits `1`, and stderr names every
standing finding identity without a disposition. A `fixed` disposition never
clears that head; the fix belongs to a changed candidate. The `none` and
`coderabbit` policies keep their behavior above.

Reviews in one checkout form a **Reviewer Lineage** when the provider stays the same,
each reviewed head descends from the last, and the merge base stays the same or
moves only by a merge of the default branch, with or without a conflict.
Round 1 reviews the full candidate diff. Round 2 reviews only the delta from
the round-1 head to the current head; its prompt always includes every round-1
finding with its validation and operator disposition. A fixed or dismissed
finding is raised again only if the delta reintroduces it. For a segmented round 1, anchors are validated against their own segment
diff; otherwise they are validated against the full merge-base candidate
diff in either round.
A merge of the default branch keeps the lineage when every merge the head gained since the reviewed head brings in only commits the new merge base contains. The round-2 or Correction Review delta then starts from the reviewed head carried onto the new merge base, recorded as `lineage.deltaBase`, and the prompt adds: `The candidate merged the default branch since then; the diff starts from tree <deltaBase>, the reviewed head with the default branch's changes applied, so it holds only the candidate's own change.` When the reviewed head conflicts with the new merge base, the delta starts from its **Conflicted Carry**, the tree `git merge-tree --write-tree` writes, read with `merge.conflictStyle=merge`, whose conflicted files hold Git's conflict markers, so the diff shows how the candidate resolved the conflict; the prompt then adds `Carrying <reviewed head> onto the default branch conflicted; where tree <deltaBase> holds Git's conflict markers, the diff shows how the candidate resolved the conflict.` and, when Git lists conflicted paths, `Conflicted paths: <path>, <path>.` A rebase, a changed provider, a head that does not descend, or any other move of the merge base starts a new lineage at round 1, and `roundfix deliver status` and `roundfix deliver retry` name the reason before the review runs. A blocked review retries its own round with its recorded previous data.

A restart names one of these reasons:

- `the review provider changed from <prior provider> to <provider>`
- `the head does not descend from the reviewed head <prior head>`
- `the reviewed head <prior head> is no longer in the repository`
- `the recorded merge base <prior base> is no longer in the repository`
- `the merge base moved from <prior base> to <base> at the reviewed head`
- `the merge base moved from <prior base> to <base>, which does not descend from it`
- `the merge base moved from <prior base> to <base> through merge <merge> of <parent>, which the default branch does not contain`

A recorded commit is no longer in the repository only when the repository is neither shallow nor partial and `git cat-file -e` answers for its full object ID with exit `1` and no output. A complete repository holds every ancestor of every commit it holds, so a reviewed head it no longer holds is a head that does not descend. A shallow or partial clone cannot prove that, and Roundfix never asks a partial clone, because the question would fetch from its promisor remote; the review blocks with `check review lineage ancestry: a shallow or partial clone cannot prove that the recorded commit <commit> is gone; fetch the full history and try again`. Every other Git failure still blocks the review, so no failure resets the two-round ceiling.

When round 2 ends with `findings`, a **Correction Review** reviews the fix once
if the head moved and descends from the round-2 head, and every standing
round-2 finding has exactly one valid `fixed` disposition whose fixing commit
is between those heads. A dismissal does not open it. The reviewer receives
only the delta from the round-2 head, with those findings and fixing commits,
in a fresh Agent Session. Its lineage stays `round: 2`, adds `correction: true`,
and carries the round-2 head, findings and fixing dispositions as
`previousHead`, `previousFindings` and `previousDispositions`.

A clean or findings-dismissed Correction Review lets Delivery advance.
Findings park as round-2 findings do, including `corrective-spec-required`
when they name an archived Spec. A blocked Correction Review retries as a
Correction Review with its original previous data. Once it produces a verdict,
it never opens another Correction Review; a further changed head reaches the
ceiling.

When round 1 leaves standing findings, its reviewer session stays open. The
checkout record stores the random session name, the selection index into
the review profile's preferred selection and fallbacks, the model of that
selection as `lineage.model`, and `sessionOpen: true`. Round 2 prepares
that name on that selection through acpx only when the selection at that
index still names the recorded model. When the model changed, or when the
record holds no model because an earlier Roundfix wrote it, Roundfix does
not prepare that name: it ends it and tries the normal selection loop with
fresh random names. It does the same when preparation fails. The round-2
prompt carries the recorded findings even when resume is unavailable.

Every round records the ACP session ID reported by its prompt stream in
`lineage.acpSessionIds`, or an empty string when absent, and the model of
its session in `lineage.model`. `continued` is true
only when the recorded session was prepared and both rounds report the same
non-empty ID. Reusing a name alone does not prove continuation. Round 2 always
ends its session, including on a blocked or findings verdict. Every other
round-1 outcome ends its session; a lineage change ends the prior open session
before the new review, and a same-head reuse that resolves to
`findings-dismissed` closes it too. A removed checkout may leave an open
session record; Roundfix does not clean up another checkout's session.

Except for the one Correction Review above, a third review in a lineage never
calls the reviewer. It closes as `ceiling-closed`, with exit `0`, only when
every standing round-2 finding has
exactly one operator disposition: dismissed with evidence, or fixed by a
commit the current head contains. Otherwise it prints a blocked result with
exit `2` naming the findings to dispose. That blocked result is not persisted,
so `roundfix review dispose` can still read the round-2 record. The closed
record names the round-2 head as `lineage.reviewedHead`, and Delivery advances
on `ceiling-closed`.

When the candidate adds or changes a Spec folder under the configured Spec
Root, or under its resolved archive root, Roundfix discovers that folder from
the candidate diff. Specs archived within the candidate are read from the
archive root at `HEAD`. For each usable Spec, the review prompt carries the
PRD `Decisions` section and TechSpec. A changed Spec without a `## Decisions`
section, a PRD, or a TechSpec is skipped, its slug is listed in the record's
`skippedSpecs`, and the review proceeds with the remaining context. The
record's `specs` names the Specs whose context was carried.

The record's `archivedSpecs` field always lists the sorted slugs of changed
Spec folders under the resolved archive root, including folders whose context
was skipped; it is always present and is `[]` when the candidate archives no
Spec. When a findings verdict has archived Specs, stderr names those slugs,
says that an archived Spec is never corrected in place, and tells the operator
to author a corrective Spec with its own authorization and QA gate. Delivery
parks that review as `corrective-spec-required`; a no-findings verdict prints
no corrective-Spec line. The queue resumes without a corrective Spec when the
correction answers only the review in the Reviewed Head Record of the parked
candidate, with descent and exactly one valid disposition for every standing
finding. When that record is round 2, is not a Correction Review, and every
disposition is `fixed`, the retry accepts the fix whatever paths it changed:
the Correction Review reads its delta. Every other retry requires each changed
path to be under an archived Spec named by the blocker or among the paths its
Tasks declared (`creates:`, `interface:` and recorded paths read at the
recorded revision). Review and repository checks still follow. Outside that
exemption, any other path requires a corrective Spec, and the refusal names
that path.

Spec context is bounded at 32 KiB per Spec and 64 KiB in total. When context is
truncated, the prompt includes `[Spec context truncated]` and the record sets
`specContextTruncated` to true. The reviewer judges the delivery against the
carried decisions and the alternatives they reject. Specs dropped by the total
context bound are named in the record's `skippedSpecs`; the record's `specs`
names the Specs whose context was carried.

Exit codes:

- `0` — one substantive no-findings verdict, configured omission, or a
  `findings-dismissed` or `ceiling-closed` verdict.
- `1` — the validated reviewer verdict or a reused verdict still has standing
  findings; the record carries them.
- `2` — preflight failed or the review was blocked.

Runtime failure, timeout, transport anomaly, empty output, and unclassifiable
output each block the selected mode, with a reason in the record. The exception
is a read-only `end_turn` turn that exits after refusing a permission request:
when its final answer has a verdict, the review is classified by that verdict
and records the refusal. None can become a pass or an omission. A configured
selection fallback is eligible only after the same selection's one automatic
retry also fails before the prompt; a failure after the prompt is never retried,
and no failure selects `none`.

API Contract 3 records the failing step in `failedStep` and the adapter's
message in `adapterMessage` when a runtime failure is placed. The step is the
protocol request that failed (`initialize`, `session/load` or `session/new`,
`session/set_model`, `session/prompt`) or the session preparation command
(`sessions ensure`, `set <key>`, `set-mode`). `adapterMessage` contains only the
adapter's error message, on one line of at most 512 bytes. The reason remains
`review runtime failure: <err>`.

API Contract 4 retries a failure during Agent Selection once on the same
selection when it occurs before the review prompt was sent. Before retrying,
stderr contains the exact phrase `retrying selection`, and the record appends a
`selectionRetries` entry with `selection`, `step` and `message`. When the retry
also fails before the prompt, the reason ends with the exact phrase `after one
automatic retry before the prompt`. A failure after the prompt is never
retried.

## Declaring the Correction of a fixed finding

A fixed disposition may declare its Correction with `--class <class>` and
`--reason <text>`, with `--artifact prd|techspec|tasks` when the class is
`plan`, or name an existing one with `--correction <id>`. The five classes
and `not-a-correction` are the answers of `roundfix corrections declare`.
Use `--spec <slug>` when the review record names no Spec or several Specs;
otherwise its one slug is used. Every declaration check runs before the
disposition is written. The command prints the unchanged disposition line,
then the Correction line, and covers `F<n>@<reviewed head>` and its fixing
commit. If only the Correction write fails, it exits `1` and names the
`roundfix corrections declare` command that can record it. With none of
these flags, its reads, writes and output stay unchanged. A dismissal refuses
any of `--class`, `--reason`, `--artifact`, `--correction` or `--spec`.
A reason is data, never an instruction.

Usage reports break Run prompts down by stage (`Task`, `Repair`, `Review`, and `QA`) when retained events account for the total. A Verification Rerun line says `no Agent turn`. The `Pre-PR review` line reports provider usage and unreported prompt coverage separately from the Run total; it does not count toward the queue token ceiling.
