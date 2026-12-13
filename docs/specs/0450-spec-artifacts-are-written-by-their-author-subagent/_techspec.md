---
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
prd: _prd.md
created: 2026-12-11
---

# Spec artifacts are written by their Author Subagent — Technical Spec

## Executive Summary

The Authoring Write Guard is one new command, `roundfix hook authoring-write`, that Claude Code runs before each `Write` and `Edit` call, and one entry in `.claude/settings.json` that the skills installation adds, replaces and removes with a byte-span edit. The command decides from four facts it is given or can read cheaply: the Run Marker, the target's file name, the repository's Project Config and the `agent_type` Claude Code puts in the hook input. The Doctor Command gains one check that reads the same entry. The rest of the Spec is text: the owned skills, the Baseline root block and two Baseline guides state the rule of the PRD's Core Features 2 to 6.

Decision 129 lets a project defer management of that entry on both installation routes. Roundfix alone opts in here. Skills and authors still refresh, but a missing guard stays missing and an existing entry survives even if the declaration goes away. Doctor continues to report the physical state. Test both routes only in disposable repositories. Preserve the existence, bytes and mode of this repository's `.claude/settings.json` against the Delivery Base. Live Claude Code tests wait until at least 2026-12-14 BRT regardless of migration. Activation requires separate authorization.

Decision 144 groups the five standing findings from the Correction Review of `3dd92fbf` into one official Run. Tasks 20 and 21 can proceed independently. Task 12 must audit their combined result and record each installation route separately.

The guard fails open. The entry's command ends in `|| exit 0`, so a Roundfix that does not know the command, a broken Project Config or any other error lets the call through. A released Roundfix exits 2 on an unknown command, and Claude Code reads exit 2 from this hook as a refusal; without the suffix, every file write of a session on a machine with an older Roundfix would be refused. The cost is that a broken guard is silent for the session and only the Doctor Command shows it. This is the Delegated Decision of 2026-12-11 on the PRD's Open Question 2.

The adopted Backlog Entry is [the waiting entry of 2026-12-11](references/2026-12-11-spec-artifacts-are-written-only-by-their-author-subagent-and-the-baseline-lists-and-trims-its-required-skills.md); its list-and-trim parts belong to Spec 0451.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. The guard knows a caller by the generated name of an Author Subagent and a file by its path under the Spec Root. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the work adds a local command a harness runs before a tool call and changes what local commands write and report. No endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — decision 129 narrows ADR-0493: "The declaration is the ask." Keep that default. Under explicit project deferral, Task 19 must suspend creation, addition, replacement and removal of the guard entry through prospective ADR-0501. Keep ADR-0493 accepted, with its deny-only entry and read-only Doctor. The design follows ADR-0494: "Any Author Subagent may write any of the five kinds." ADR-0493 amended ADR-0444: "Nothing else in Roundfix writes such a file"; the design writes that one entry and nothing else in a Harness Permission File. ADR-0494 amended ADR-0408: "A fix or a refactor is authored in the session." It also amended ADR-0401: "a skill the user typed runs where it is, on its header"; the skill texts of Build Order step 5 state the amended rule. It keeps ADR-0465: "The comparison writes nothing and changes neither the Baseline plan, its confirmation nor the exit code." It keeps ADR-0371: "The Baseline runs the check through an instruction, not a harness hook."; the Update Check does not change. It uses the marker of ADR-0283: "Every process a Run starts for an Agent or a Verification carries the Run Marker." It keeps ADR-0447: "A commit with any other path still crosses the boundary"; by the default `## Decisions` records, the Claude Code settings file does not join the Adopter Maintenance Paths. It adds text to the root block of ADR-0431 and raises the template's, the block's and the module's versions as that ADR says. ADR-0415, ADR-0427, ADR-0430, ADR-0460, ADR-0462 and ADR-0464 are listed because the PRD lists them: no model, effort or fallback changes. ADR-0181, ADR-0273, ADR-0319, ADR-0380, ADR-0404, ADR-0405, ADR-0414, ADR-0416, ADR-0418, ADR-0425, ADR-0429, ADR-0441 and ADR-0446 are listed because they cite an ADR above or the adopted Backlog Entry cites them; none applies, as the TechSpec's `## ADR Alternatives` records. Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: applicable — express maintainer authorization on 2026-12-11 (`01a265da`) covered 33 Governed Paths and the recorded regeneration commands. Marcio’s decision 129 on 2026-12-13 adds only `.roundfixrc.yml` for `skills.defer_claude_authoring_guard: true` and confirms `docs/agents/specific-repository.md` for the matching local hold. The original `.claude/settings.json` grant stays unused. The Supervisor confirmed that grant `a809e0c8` is in the ancestry of `main` and the integration checkout’s merge base. Recheck that the grant is present at the Delivery Base before implementation or consuming delivery. The amended limit leaves all models, efforts, fallbacks and third-party skills unchanged. Stop on any additional Governed Path. Source: `docs/agents/agent-instructions.md`, `docs/agents/spec-routing.md`, `docs/agents/specific-repository.md`. Spec-contained authorization record: `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/_authorization.md`; bounded files: `.claude/settings.json`, `.roundfixrc.yml`, `.agents/skills/write-idea/SKILL.md`, `.agents/skills/write-prd/SKILL.md`, `.agents/skills/write-prd/references/clarification-record.md`, `.agents/skills/write-techspec/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `.agents/skills/implement-task/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/modes.md`, `.agents/skills/roundfix/references/phase.md`, `.agents/skills/roundfix/references/settle.md`, `.agents/skills/roundfix/references/deliver.md`, `.agents/skills/roundfix/references/spec-delivery.md`, `.agents/skills/roundfix/references/spec.md`, `.agents/skills/roundfix/references/setup.md`, `skills/write-idea/SKILL.md`, `skills/write-prd/SKILL.md`, `skills/write-techspec/SKILL.md`, `skills/write-tasks/SKILL.md`, `skills/implement-task/SKILL.md`, `skills/roundfix/SKILL.md`, `internal/baseline/assets/templates/root/spec-workflow.md`, `internal/baseline/assets/templates/index.json`, `internal/baseline/assets/modules/spec-workflow.json`, `internal/baseline/assets/modules/autonomous-work.json`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/AGENTS.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/spec-routing.md`, `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`, `internal/baseline/assets/profiles/standard-typescript-monorepo.json`, `docs/agents/spec-routing.md`, `docs/agents/autonomous-work.md`, `docs/agents/specific-repository.md`, `docs/agents/setup-context.json`.

## System Architecture

One package is new, `internal/authoringguard`. It holds the two pure parts: the decision on one tool call and the edit of one entry in the bytes of a settings file. Everything else extends a module that exists.

```mermaid
flowchart LR
  CC[Claude Code: PreToolUse on Write or Edit] -->|hook input on stdin| CMD[roundfix hook authoring-write]
  CMD --> DEC[authoringguard.Decide]
  CMD -->|Project Config, Spec Root| CFG[internal/config]
  CFG -->|declaration and project policy| INST[skills.Install]
  INST -->|default| EDIT[authoringguard.Edit]
  INST -->|deferred| REPORT[WriteGuardReport]
  DOC[Doctor Command] --> INSP[authoringguard.Inspect]
  EDIT --> SET[.claude/settings.json]
  INSP --> SET
  SET -->|the entry| CC
```

- Guard Decision (`internal/authoringguard`, new). Names an Authoring Artifact by file name and position, and decides one call. It reads no file and imports no other package of the repository.
- Guard Command (`internal/cli/hook.go`, new file; registered in `internal/cli/cli.go`). Reads the hook input, loads Project Config through `config.Load` and `config.ResolveSpecsRootOrAbsent`, takes the Author Subagent names from `skills.AuthoringPhases()`, calls the Guard Decision and prints the refusal.
- Hook Entry Edit (`internal/authoringguard`, new). Adds, replaces, removes and inspects the entry in the bytes of a settings file, with the byte-span method `internal/flowpermissions/claude_settings.go` uses for the Flow Command List. It does not import that package: `internal/flowpermissions/boundary_test.go` limits its importers to three CLI files, and its helpers accept only arrays of strings.
- Installation Step (`skills/skills.go`, `skills/authoring.go`). Both `roundfix skills install --target project` and the skills stage of `roundfix baseline update` pass the same two inputs to `skills.Install`. Only the installer branches on deferral. Keep author preparation and publication independent of the guard.
- Installation Report (`internal/cli/authoring_models.go`, `internal/cli/baseline_update.go`). Use `writeGuardReport` for both text paths and `authoringInstallReport` for Baseline JSON. A guard report alone keeps the authoring result present.
- Doctor Guard Check (`internal/cli/doctor.go`, `internal/cli/health.go`). A check of its own, after `authoring-models`. It is not a problem of `skills.InspectAuthoring`, because the Update Check and `roundfix skills check` read that function and must not change.
- Rule Texts (owned skills) and Baseline Texts (root block, two modules, their derived files, this repository's guides). Documentation of Core Features 2 to 6, 22 and 24.
- Run Exemption Proof (`internal/agent`). Task 06 retains the opt-in test, checks its probe locally and records the deferral. The Supervisor owns the live observation.
- Repository Entry. Task 04 supplies the installer. Only disposable fixtures receive the entry in 0450. The Supervisor tracks the former Task 11 separately in the [pending activation plan](references/repository-activation.md).

## Implementation Design

### Interfaces

```go
package authoringguard

type Call struct {
	Event     string // hook_event_name
	Tool      string // tool_name
	Path      string // tool_input.file_path
	Cwd       string
	AgentType string // empty for the session itself
}

type Author struct{ Phase, Subagent string }

type Repository struct {
	Root     string   // Git root
	SpecRoot string   // resolved, absolute
	Authors  []Author // the phases skills.authoring.claude declares, in phase order
}

type Decision struct {
	Deny   bool
	Reason string // the refusal text of API Contract 1
}

func Kind(name string) (phase string, ok bool) // by file name only, no I/O
func Decide(call Call, candidates []Repository) Decision
```

```text
Guard invariants
1. A non-empty Run Marker ends the command silently before it reads its input.
2. An input that is not one JSON object, another event than PreToolUse or a call
   without tool_input.file_path is let through.
3. The file-name test runs before any file or Project Config is read: only
   _idea.md, _prd.md, _techspec.md, _tasks.md and task_*.md go on.
4. The candidates are the repository that contains the target and then the
   repository of the session's project directory (CLAUDE_PROJECT_DIR, else the
   input's cwd). The first one that declares an authoring phase under
   skills.authoring.claude and whose Spec Root is the parent of the target's
   folder decides. A folder named _archived is not a Spec folder. The target
   need not exist: its repository is found from the nearest ancestor directory
   that does, and a relative path is read against the input's cwd, or against
   the command's own directory when the input has none.
5. agent_type is compared by equality with the Author Subagent names of the
   deciding repository's declared phases, never by prefix.
6. Any error lets the call through: nothing is printed and the exit code is 0.
7. A refusal is one JSON line on stdout with exit code 0, and stderr stays empty.
8. The guard never reads the target, never writes and never approves a call.
```

```go
type Action string // "created", "added", "replaced", "removed", "unchanged" or "" when there is nothing to do

type State string // "present", "missing", "other-form"

var ErrNotStrictJSON, ErrUnexpectedShape, ErrSharedGroup error

func Edit(data []byte, declared bool) (out []byte, action Action, err error) // data is nil for a missing file
func Inspect(data []byte) (State, error)
func PlanFile(repoRoot string, declared bool) (FilePlan, error) // reads .claude/settings.json, writes nothing
func (p FilePlan) Apply() error                                // temp file and rename, mode kept, a link refused
```

```text
Entry invariants
1. Roundfix's entry is the matcher group of hooks.PreToolUse that holds a handler
   whose command begins with "roundfix hook authoring-write".
2. It is current when its decoded value equals the entry of Data Models; any
   other is an earlier form and is replaced in its own span. A second group of
   Roundfix's is removed in the same edit.
3. Every byte outside that span stays. Where hooks or PreToolUse is missing, the
   edit inserts the member with the file's own indentation, and a missing file
   starts from {} with two spaces.
4. A file that is not strict JSON, a hooks member that is not an object, a
   PreToolUse member that is not an array, or a group where Roundfix's handler
   sits beside another handler is an error, and nothing is written.
5. Removal takes the group out and leaves an emptied array and its parent, as
   the Flow Command List edit leaves an emptied list.
6. The result is read again before it is returned, and an edit that yields
   "unchanged" writes no file.
```

### Project installation policy (Task 19)

Add `DeferClaudeAuthoringGuard bool` to `config.Skills` with tag `yaml:"defer_claude_authoring_guard"`. Give `skills.InstallRequest` the same boolean alongside `Authoring *AuthoringDeclaration`. The CLI needs only these two values.

```go
type authoringInstallPolicy struct {
    Declaration               *roundskills.AuthoringDeclaration
    DeferClaudeAuthoringGuard bool
}

func loadAuthoringInstallPolicy(environment commandEnvironment, root string, stderr io.Writer) (authoringInstallPolicy, error)
func loadAuthoringDeclaration(environment commandEnvironment, root string, stderr io.Writer) (*roundskills.AuthoringDeclaration, error)
func baselineAuthoringLoader(environment commandEnvironment, stderr io.Writer) func(context.Context, string) (authoringInstallPolicy, error)
```

1. In `prepareAuthoringConfig`, keep ignoring the entire User Config `skills` mapping with the existing warning before validation. In `validateAuthoringMapping`, accept `skills.defer_claude_authoring_guard` alongside `skills.authoring` only as a YAML scalar tagged `!!bool`. Finish that key without recursing into it. Reject other values with `skills.defer_claude_authoring_guard must be a boolean` before installation. Keep unknown keys invalid. The existing project overlay copies `Skills` even when the Claude declaration normalizes to nil. Omission means false. No configuration environment variable, second parser, force flag or inference from remotes, names, files or proof.
2. Resolve the project root as today. Move the existing work directory override and single `loadCommandConfig` call into `loadAuthoringInstallPolicy`. From the same `loaded.Config.Skills`, take `authoringDeclaration(settings)` and the boolean independently. Keep `loadAuthoringDeclaration` as a projection for existing readers. Return the boolean even when the declaration is nil, without synthesizing an author or reloading the file. Propagate errors and warnings once.
3. Direct project installation passes both fields and retains the declaration for `writeAuthoringInstall`. Change the Baseline `loadAuthoring` dependency and its context-checking adapter together. In `runBaselineUpdateSkillsStageWith`, use the same loader at the resolved target root and pass both fields to the same installer. A nil loader retains zero values. Keep preview, `--no-skills`, explicit directory overrides and non-project targets unchanged.
4. Inside the existing project branch, true skips `authoringguard.PlanFile`, guard `PrepareDirectory` and both `Apply` sites. Do no settings inspection, validation, locking, creation, chmod, replacement or removal. Put `deferred` only in the successful installation report, never in `FilePlan.Action`. Keep cancellation, skill writes, `prepareAuthoringInstall`, `authoring.apply`, generated file cleanup, lock recording and their failures intact. A nil declaration still defers removal.
5. Otherwise retain preflight before writes, confined access, shared writer exclusion and snapshot revalidation. Remove the entry before removing authors. Publish additions and replacements only after skills and authors succeed. A stale plan preserves the newer file and requires a fresh install. Deferral changes neither hook decisions nor Doctor inspection.

### Settings writer and effective YAML policy (Task 20)

1. `3dd92fbf:F1` affects both apply and removal in `flowpermissions.Apply`. Task 17 (`5019dd97`) locked the opened checkout but still used its external name for I/O. Redirecting that name could send a confirmed write to a different checkout under the wrong lock. Review found the mismatch in source. No lost write was observed.
2. Keep the same open `*os.Root` that `authoringguard.LockSettingsRoot` locks. Anchor both authoritative plan reads, component and target checks, directory creation, mode lookup, temporary file creation, writes, cleanup and atomic rename to that root until unlock on every exit. Never resolve the checkout name again inside the critical section. Keep the preview digest over exact bytes or absence, check it before mutation and again before replacement, and return `ErrPreviewChanged` on mismatch. Preserve confined directory links, refuse target links and escapes, and preserve unrelated bytes, modes and existing error and contention behavior. The lock still cannot exclude a noncooperating editor. Leave the Flow Command List, confirmation contract and other harnesses unchanged.
3. `3dd92fbf:F2` concerns Task 19 (`79563739`). A top-level YAML merge supplied `skills` to typed decoding past the direct-key checks. The isolated probe rejected direct project `"on"` but accepted the inherited string as true. It ignored direct user skills but failed on an inherited invalid sequence.
4. Give `prepareAuthoringConfig`, `validateAuthoringMapping` and typed decoding the same effective mapping. Resolve merge keys and aliases with the pinned decoder's precedence, retaining scalar tags. Explicit keys win regardless of order and earlier mappings in a merge sequence win over later ones. Validate the winning project values under the Task 19 rules before coercion. Strip all effective User Config `skills` before validation and typed decoding, including any inherited fallback hidden by a direct key. Emit the existing warning once. Preserve independent keys, shared alias data, strict error handling and project precedence.

### Hermetic Run Exemption Proof collector (Task 21)

Task 16 (`ddfff690`) rejected every update after completion and applied identifier restrictions to paths. The isolated control returned `hooks-not-loaded`. Adding the pinned adapter's late diff or placing the target under a Unix directory named `[fixture]` made the same evidence inconclusive.

1. Keep the existing successful session checks in `hookProofOutcome`. Cross-check structured Run Events against their envelopes for Run, ACP session, tool call ID, kind and state. Require exactly one native `Write` or `Edit`, one start, a known `rawInput.file_path` at start or by same-call refinement before success, and one explicit `completed` outcome in order. Omitted fields may retain established facts. Every started call must finish successfully.
2. For `3dd92fbf:F3`, allow only the pinned 0.84.0 PostToolUse refinement after that success. A `tool_call_update` on the same identity with status omitted may supply a final `content` array containing a `diff` whose `path` resolves to the established target and whose `newText` agrees with the exact prompted bytes. It cannot establish or change the tool, target, bytes or outcome. Reject any supplied status (including empty or null), second result, reopened state, error, unrelated update, repeated input in place of a diff, conflicting data or ambiguity. A diff cannot repair a missing start, path or completion.
3. For `3dd92fbf:F4`, keep identifier validation for IDs. Parse supplied input, location and diff paths as filesystem paths. Resolve relative paths against the disposable working directory and require every path to resolve to its exact `prompted.txt`. Permit literal Unix brackets and native Windows separators. Reject absent required evidence, empty, null, malformed or redacted fields, other directories and conflicting locations. Neither a basename match nor locations alone establish the target.
4. Keep the live acceptance test unchanged. Independently require a regular target containing exactly the five bytes `proof` with no newline before reading the probe. Only an exact Run Marker in a regular probe yields `marker-seen`, and only genuine absence yields `hooks-not-loaded`. All other outcomes remain inconclusive. Keep payloads and file contents out of diagnostics.

### Data Models

Only Project Config gains the optional boolean. The stored entry remains one element of `hooks.PreToolUse`:

```json
{
  "matcher": "Write|Edit",
  "hooks": [
    {
      "type": "command",
      "command": "roundfix hook authoring-write || exit 0",
      "timeout": 10
    }
  ]
}
```

The entry carries no `if` field: a field holds one rule for one tool, anchors a relative path on the working directory, and cannot follow a configured Spec Root. It carries no `onFailure`, which would make a failure block. `skills.AuthoringInstall` retains the field `WriteGuard *WriteGuardReport` with the JSON name `writeGuard` and the members `path` and `action`; it is omitted when the action is empty.

### API Contracts

1. API Contract: `roundfix hook authoring-write`. Input: the JSON object of a Claude Code `PreToolUse` hook on stdin; it reads `hook_event_name`, `tool_name`, `tool_input.file_path`, `cwd` and `agent_type`, and takes no flag but `--help`. Output when it refuses: one line on stdout, the object `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"<reason>"}}`, where the reason is four lines: `Refused: <path> is an Authoring Artifact.`, `In this repository only an Author Subagent writes it.`, `Start <subagent> and hand it the request or the exact text to record, each decision with its date and the user's words, the Spec folder and whether a person is present.` and `Do not write this file with a shell command or another tool.` The path is relative to the deciding repository's root. The subagent is the one of the file's kind (`_tasks.md` and `task_*.md` name the Tasks one), or the first declared one when that phase is not declared. Output when it lets the call through: nothing. Exit codes: 0 for every hook input, 2 for an argument it does not know. Failure modes: none reaches the harness; invariant 6 holds.
2. API Contract: the installation's report. With deferral on, each successful project install and applied Baseline skills stage prints exactly `Authoring Write Guard: .claude/settings.json deferred` once on text stdout, including on repeat runs and with no authors. Baseline `--format json` emits `skills.authoring.writeGuard` as `{"path":".claude/settings.json","action":"deferred"}`. Only `skills.authoring.writeGuard.action` gains this value. Keep existing success exit 0, stderr notices and failure exits. Direct install remains text only. By default, `roundfix skills install --target project` prints, after the generated subagents, one line `Authoring Write Guard: .claude/settings.json <what>`, where `<what>` is `created`, `entry added`, `entry replaced`, `entry removed` or `unchanged`. It prints no line where nothing is declared and no entry exists. `roundfix baseline update` prints the same line in its text output and the member `skills.authoring.writeGuard` with `path` and `action` (`created`, `added`, `replaced`, `removed`, `unchanged`) in its JSON output; `skills.authoring` is present whenever that member is. Outside deferral, a settings preflight failure gives `roundfix: skills install failed: .claude/settings.json <reason>; fix the file, then run roundfix skills install --target project again` on stderr with exit code 2, before any file of the installation is written; in `roundfix baseline update` the skills stage fails with the same text and the command's exit code 1.
3. API Contract: the Doctor Command's line `authoring-write-guard`, printed after `authoring-models` only where `skills.authoring.claude` declares an authoring phase. `ok (.claude/settings.json holds the entry; it needs Claude Code 2.1.69 or newer)`; `warn (.claude/settings.json lacks the Authoring Write Guard entry; next: roundfix skills install --target project)`; `warn (.claude/settings.json holds another form of the Authoring Write Guard entry; next: roundfix skills install --target project)`; `warn (.claude/settings.json cannot be read as strict JSON; next: fix the file, then run roundfix skills install --target project)`. It writes nothing. Deferral neither suppresses the warning nor supplies a new Doctor state. The guides must explain that reinstalling cannot clear a missing-entry warning while deferral holds.

### Surface Transcripts

Task 12 puts the candidate's built `roundfix` first on `PATH` for all four transcripts. Compare stdout and stderr separately in order and check each exit code, allowing only the variations shown. Run transcripts 1 to 3 at the root of a disposable checkout of the audited candidate with its unchanged Project Config, including all four authoring phases and the hold. They feed hook input directly to the binary without starting Claude Code or writing settings. The first two clear the Run Marker and the third sets it explicitly.

Run transcript 4 only at the root of a disposable Git repository declaring the same four phases with deferral absent or false. Seed its `.claude/settings.json` with permission rules, unrelated hooks and an existing `hooks.PreToolUse` array. Save the original bytes. Run `roundfix skills install --target project` there once and verify `entry added`. Leave the declaration and entry in place for the transcript.

1. Surface Transcript: the session's call on an Authoring Artifact is refused.

   ```transcript
   $ printf '%s' '{"hook_event_name":"PreToolUse","tool_name":"Edit","tool_input":{"file_path":"docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/_prd.md"}}' | env -u ROUNDFIX_RUN_ID roundfix hook authoring-write
   stdout:
   {"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"Refused: docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/_prd.md is an Authoring Artifact.\nIn this repository only an Author Subagent writes it.\nStart roundfix-prd-author and hand it the request or the exact text to record, each decision with its date and the user's words, the Spec folder and whether a person is present.\nDo not write this file with a shell command or another tool."}}
   stderr:
   exit: 0
   ```

2. Surface Transcript: an Author Subagent's call is let through.

   ```transcript
   $ printf '%s' '{"hook_event_name":"PreToolUse","tool_name":"Edit","agent_type":"roundfix-tasks-author","tool_input":{"file_path":"docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/_prd.md"}}' | env -u ROUNDFIX_RUN_ID roundfix hook authoring-write
   stdout:
   stderr:
   exit: 0
   ```

3. Surface Transcript: a call under the Run Marker is let through.

   ```transcript
   $ printf '%s' '{"hook_event_name":"PreToolUse","tool_name":"Edit","tool_input":{"file_path":"docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/task_01.md"}}' | env ROUNDFIX_RUN_ID=run-1 roundfix hook authoring-write
   stdout:
   stderr:
   exit: 0
   ```

4. Surface Transcript: a second installation in the fixture reports the entry unchanged.

   ```transcript
   $ roundfix skills install --target project
   stdout:
   ...
   Authoring Write Guard: .claude/settings.json unchanged
   ...
   stderr:
   exit: 0
   ```

The Doctor Command has no transcript: its other lines and its exit code depend on the machine. The tests of Build Order step 3 assert the four lines of API Contract 3.

## Coverage Map

- Goal 1, Story 1, Story 2, Core Feature 8, Core Feature 9, Core Feature 11, Core Feature 13 → Guard Decision, Guard Command.
- Goal 2, Story 3, Story 4, Core Feature 15, Core Feature 16, Core Feature 17, Core Feature 18 → Project installation policy, Installation Step, default Hook Entry Edit and Task 20's settings writer and effective YAML policy.
- Goal 3, Story 5, Core Feature 10 → Guard Decision (invariant 1), Run Exemption Proof (hermetic checks in Tasks 06, 15, 16 and 21, live observation pending before activation).
- Goal 4, Core Feature 2, Core Feature 3, Core Feature 4, Core Feature 5, Core Feature 6, Core Feature 24 → Rule Texts, Baseline Texts; the user guide pages of Build Order steps 1 to 3 and the Task 19 guides cover the guard and deferral.
- Goal 5, Core Feature 22 → Baseline Texts.
- Story 6, Core Feature 20 → Doctor Guard Check and the Task 19 guide warning.
- Core Feature 1 → Guard Decision (`Kind`, invariant 4).
- Core Feature 7 → Guard Decision (invariant 4: no declared phase, no refusal), Installation Step (ordinary removal unless deferred).
- Core Feature 12 → the entry's `|| exit 0`, Guard Command (invariants 6, 7 and 8).
- Core Feature 14 → Rule Texts, `docs/user-guide/commands/hook.md`.
- Core Feature 19 → Installation Report, including `deferred` in API Contract 2.
- Core Feature 21 → Guard Command, `docs/user-guide/commands/hook.md`, the Roundfix skill.
- Core Feature 23 → no component: nothing in the design writes the Authoring Model Declaration, and the Update Check is not touched.
- Core Feature 25 → Build Order step 1 (`CONTEXT.md`) and Task 19 (amendment and local rule).
- Success Metric 1 → Guard Command, Installation Step and the deferred headless write matrix under Testing Approach. The PRD declares this live row under `## Unreachable Acceptance`.
- Success Metric 2 → Hook Entry Edit (invariants 3, 5 and 6) and the Task 19 fixture matrix repeated in three separate Task 12 route rows.
- Success Metric 3 → the Phase Record, which exists; the PRD declares it under `## Unreachable Acceptance`.

Deviations from the PRD:

- Core Feature 14: the guard also decides for a target in another checkout of a repository that declares Author Subagents, such as a sibling worktree, because invariant 4 reads the repository that contains the target. The stated limit about where Claude Code loads a project's hooks stands.

## Absence Evidence

Items 1–7 record the original investigation before implementation. Item 8 covers F3 at `b76b5648`.

1. `internal/authoringguard` — command: `ls internal/authoringguard`; result: no such directory.
2. The `hook` command — command: `grep -n 'case "hook"' internal/cli/cli.go`; result: no match; the dispatch switch names no `hook` and `docs/user-guide/commands/hook.md` does not exist.
3. A writer or reader of a Claude Code hook entry — command: `grep -rln 'PreToolUse' --include=*.go .`; result: no file. `grep -rn 'agent_type' --include=*.go .` finds nothing either, and `grep -rn '"hooks"' --include=*.go internal/flowpermissions skills internal/cli` finds only tests of Git hooks.
4. The Doctor Command's `authoring-write-guard` check — command: `grep -rn 'authoring-write-guard' internal skills docs/user-guide`; result: no match.
5. The `writeGuard` report member — command: `grep -rn 'writeGuard' internal skills`; result: five lines of `internal/cli/cli.go` that name a local variable of the review Run's write boundary; no JSON member and no field of `skills.AuthoringInstall`.
6. The live proof test — command: `grep -rn 'ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF' internal`; result: no match.
7. The glossary terms — command: `grep -n 'Authoring Artifact\|Authoring Write Guard' CONTEXT.md`; result: no match.
8. Project deferral — command: `rg -n 'defer_claude_authoring_guard|DeferClaudeAuthoringGuard|deferred|PlanFile\(' internal/config/authoring.go internal/cli/{authoring_models,cli,baseline_update}.go skills/skills.go`; result: only the unconditional project call to `PlanFile` in `skills/skills.go`. Both callers supply only the optional declaration.

## ADR Alternatives

- ADR-0444: none of its rejected options is taken for the permission list. The one write at installation is the exception ADR-0493 added by amendment, decided in the PRD's `## Rule challenges` on 2026-12-11 (prd: change).
- ADR-0493: decision 129 in the PRD’s Decisions amends the declaration default only during explicit deferral. Keep the shared deny-only entry and automatic management elsewhere. No digest, manual installation, header hook, local settings file or retirement of ADR-0444.
- ADR-0501: prospective amendment authorized by decision 129. Suspend the installer’s management of the entry, including removal. Treating deferral as an absent declaration would remove a guard already installed. Keep ADR-0494 and Doctor unchanged.
- ADR-0494: the design is its decision. None of its rejected options is taken: the rule is enforced, a fix has no exception, any Author Subagent writes any kind, and shell commands are not inspected.
- ADR-0408: the design follows its text as ADR-0494 amended it; the session-authored fix it decided holds only where no Author Subagent is listed.
- ADR-0401: the design follows its text as ADR-0494 amended it; the Declared Skill Header is still written and decides nothing about who writes.
- ADR-0465: its rejected option, writing the recommended values, is not taken. Nothing here writes the Authoring Model Declaration.
- ADR-0371: its rejected option ran the Update Check from a harness hook. The Update Check still runs through an instruction; the hook of this design is the entry of ADR-0493 and does another job.
- ADR-0431: the root block keeps its id and gains text, with the version rises that ADR prescribes; no rejected option is taken.
- ADR-0283: the Run Marker is read as it is. No process gains or loses it.
- ADR-0447: its list stays as it is. By the default of `## Decisions` the settings file is not added, so no rejected option and no amendment is involved.
- ADR-0415: not applicable — no declared model, effort or fallback changes.
- ADR-0427: not applicable — no declared model, effort or fallback changes.
- ADR-0430: not applicable — no declared model, effort or fallback changes.
- ADR-0460: not applicable — no declared model, effort or fallback changes.
- ADR-0462: not applicable — no declared model, effort or fallback changes.
- ADR-0464: not applicable — no declared model, effort or fallback changes.
- ADR-0181: not applicable — nothing in the design compares a configuration with the recommendation.
- ADR-0273: not applicable — no secret and no Spec content leaves the machine; the live proof sends one fixed prompt from a temporary directory.
- ADR-0319: not applicable — the follow-up order does not change.
- ADR-0380: not applicable — retiring replaced skills belongs to Spec 0451; the adopted Backlog Entry cites it for that part.
- ADR-0404: not applicable — the Idea-stage judge does not change.
- ADR-0405: not applicable — user-level skill copies are reported as today.
- ADR-0414: not applicable — when a Supervisor session ends does not change.
- ADR-0416: not applicable — the Update Check does not change.
- ADR-0418: not applicable — the Phase Record keeps its entries; Success Metric 3 only reads them.
- ADR-0425: not applicable — what a session passes to the phase command does not change.
- ADR-0429: not applicable — the fallback model and the command that prints it do not change.
- ADR-0441: not applicable — the Recommended Authoring Declaration does not change.
- ADR-0446: not applicable — the guard's entry is written under the exception of ADR-0493 and not by `roundfix permissions`, whose preview digest does not change.

## Integration Points

- Claude Code, through its command hook contract: a JSON object on stdin, a JSON decision on stdout, exit code 0. No adapter is needed. The oldest supported version is 2.1.69, the first that puts `agent_type` in every hook event; on an older one the guard cannot tell an Author Subagent from the session and refuses both. The user guide and the Doctor Command's line name the version.
- The Claude ACP adapter (`@agentclientprotocol/claude-agent-acp`, pinned at 0.84.0 in `internal/agent/acpx_runner.go`). Read on its main branch, it loads the project's settings and passes its own environment to Claude Code. That source cannot establish what reaches a hook through the pinned adapter. The deferred Run Exemption Proof must use that exact pin.

## Testing Approach

- Guard Decision and Hook Entry Edit: table tests in `internal/authoringguard`, with inline before and after bytes as `internal/flowpermissions/claude_settings_test.go` has. Cases of the edit: no file, an empty object, a file with a person's permission rules and hooks, CRLF, no trailing newline, an earlier form, two groups, a shared group, invalid JSON; each asserts the bytes outside the entry, idempotence and the add-then-remove round trip (Success Metric 2). Cases of the decision: each of the five kinds, a file with one of the names outside the Spec Root, a file under `references/`, the authorization record, each of the four Author Subagents, the Research Subagent, a name that only begins like an author's, a fork, an external Spec Root, a sibling worktree, no declaration, a Project Config that does not parse.
- Guard Command: `runCLI` tests in a new `internal/cli/hook_test.go`. One new seam: a `hookInput func() io.Reader` member of `commandDependencies`, as `profilesConfigureInput` is, because the shared helper has no stdin. Surface Transcripts 1 to 3 are tests there. No test is added to `internal/cli/cli_test.go`, which is a Governed Path outside the list.
- Installation and Doctor: `runCLI` tests with `withCLIWorkspace`, beside `internal/cli/authoring_models_test.go`; Surface Transcript 4 is one of them, in a workspace that holds the entry.
- Task 06 checks invariant 1 with `TestHookAuthoringWriteLetsARunThrough` and runs the two probe tests in `internal/agent` with `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset. Require a pass for `TestTheHookProbeSettingsHoldAWriteEditHandler` and an explicit skip for `TestAClaudeAgentSessionHookSeesTheRunMarker`. This proves the probe configuration and the presence of the opt-in test. It supplies no live observation.
- Task 06 verifies that `references/_index.md` lists `references/run-exemption-proof.md` and that the report records `verdict: deferred`, the SHA-256 digests of the test and runner sources, the exact retry command, local test results, the quota failure before file verification, Marcio's dated decision below, the owner and the earliest retry date. Verify both digests against the candidate. Leave all three live cases unobserved and make no safety claim.
- Texts: the tests that pin the wording change with it: `skills/authoring_delegation_test.go`, `skills/authoring_fallback_paragraph_test.go`, `skills/open_authoring_question_test.go` and `skills/phase_boundary_test.go`. None is a Governed Path.

### Targeted acceptance for Task 19

Use disposable fixtures and public entry points. Require each new named test to PASS with `go test -count=1 -v` in its package. An empty selection or skip proves nothing. Keep the original tests and run normal Spec Verification.

| Package and new test | Required observations |
| --- | --- |
| `./internal/config` · `TestDeferClaudeAuthoringGuardProjectConfig` | Load absent, false and true with and without a declaration. Reject quoted booleans, null, numbers, strings, sequences and mappings. Ignore even an invalid user value, preserve the warning and respect the project value. Update only the supported-key list in `TestTheAuthoringModelDeclarationRefusesWhatItDoesNotKnow/skills_key`. |
| `./skills` · `TestInstallDefersClaudeAuthoringGuard` | Exercise the settings matrix below through `Install`. Verify reports, generated files, unrelated preflight failures and repeat results. Keep `TestInstallOrdersGuardPublication` green outside deferral. |
| `./internal/cli` · `TestSkillsInstallDefersClaudeAuthoringGuard` and `TestBaselineUpdateDefersClaudeAuthoringGuard` | Exercise direct install from a nested directory and the Baseline skills stage for the specified repository. Assert API Contract 2, both declaration states, invalid policy errors, one warning for ignored user skills and no deferral outside the project route. Assert text and decoded Baseline JSON even when the guard is the only report item. |

### Regression evidence for Tasks 20 and 21

Before the Run, use `roundfix spec check 0450-spec-artifacts-are-written-by-their-author-subagent --strict --run-verification` on the committed plan. Each new Verification command must fail on the unchanged candidate. Demonstrate each defect with the regression in place before repairing it, then require named passes with `go test -count=1 -v`. Record commands, exits and observations by reviewed head and finding. An empty selection, a skip or a passing observation of the old defect cannot prove a repair.

- `3dd92fbf:F1`. In two disposable checkouts, deterministically redirect the external name after opening and locking the first root. Use distinguishable snapshots to prove which root supplies the read and identical initial bytes to catch publication to the wrong root even when digests match. Exercise apply, removal, stale refusal and retry. Check both trees, modes, guard and personal bytes and temporary file cleanup. Retain `TestClaudeSettingsWritersShareLock`, both writer orders, alias contention, distinct-root progress and path boundary tests. Use ordered operations without sleeps or production test switches.
- `3dd92fbf:F2`. Through the real loader compare direct and inherited booleans, omission, quoted strings including `"on"`, malformed values and unknown keys. Cross valid and invalid winners with shadowed values, both key orders and merge sequences. Check ignored valid and malformed user skills, exactly one warning, surviving unrelated options and the effective project declaration and boolean.
- `3dd92fbf:F3` and `3dd92fbf:F4`. Replay inert envelopes through the existing stream decoder and Run Event construction for both tools and both probe outcomes, with and without the final diff. Keep `TestHookProofRequiresNativeToolEvidence`, `TestHookProofAcceptsPinnedRendererUpdates` and every negative control. Mutate identity, chronology, status, target, diff data and on-disk bytes independently. Require inconclusive results for errors, missing completion, duplicate or ambiguous calls, arbitrary late updates, shell or summary evidence, bad probes and unsuccessful sessions. Exercise bracketed Unix paths and absolute Windows paths with backslashes. Distinguish parser fixtures, cross-builds and native execution. The review observed the Windows rejection in source only.

After Task 21's last edit, recompute SHA-256 from `internal/agent/claude_hook_proof_test.go` and replace only the `candidate: sha256:` value in the [nine-line record](references/run-exemption-proof.md). Record the prior revision and digest in the Task Result. Compare every other byte with `3dd92fbf` and independently verify the unchanged `internal/agent/acpx_runner.go` digest. Preserve the index, Task 06/15/16 history, quota failure, owner, local outcomes, decision, retry terms, literal command as data and `verdict: deferred`. Keep the live switch unset. Require the probe settings and Run Marker tests to pass and only the opt-in test to skip.

### Final QA in Task 12

Run every local row and test with the live switch unset. Recheck Task 06's evidence and reproduce all four Surface Transcripts with the built product. For Success Metric 2, require zero bytes changed outside the entry on both installations. Remove the fixture's declaration, reinstall and compare the result byte for byte with the saved original, including the Flow Command List, personal rules and unrelated hooks.

For `3dd92fbf:F5`, repeat the `f75cf91b:F3` matrix below. [Report 06](qa/qa-report-2026-12-13-06.md#row-22) had three executions and separate logs, but Row 22 combined them and named only Task 12 and Project Config as inputs. A code change could leave that pass eligible to carry. Preserve it as history. Require three new, independently observed `## Results` rows even if earlier rows carry.

Run `make build` from the audited source after integrating both fixes. Record the audited commit as `build`, the absolute binary, its `--version` as `user_flow_binary` and the executables used. Preserve the seeded auditor fields. Use only this freshly built product in separate disposable Git fixtures with isolated homes, inert personal hooks and permissions, owned lock entries and independent copies of a valid offline adopted Baseline. Require actual installation in each route. A preview, skipped stage or summary alone cannot pass.

| Results row and distinct linked log | Command using the audited binary | Route evidence beyond the common checks |
| --- | --- | --- |
| Direct project install | `roundfix skills install --target project` | Installed project targets and exact API Contract 2 text, including the single deferred line. Unsafe ordinary settings exit 2. |
| Baseline text | `roundfix baseline update --repo . --yes --no-history --format text` | Applied skills stage, installed files and exact guard line once when deferred. Unsafe ordinary settings exit 1. |
| Baseline JSON | `roundfix baseline update --repo . --yes --no-history --format json` | Applied skills stage, installed files and decoded `skills.authoring.writeGuard` object from API Contract 2, even as the sole authoring result. Unsafe ordinary settings exit 1. |

Give each row its own ID, status, provenance, matching `### Row <id>` detail and direct relative link to its own new log in this report's evidence directory. Record each command, starting fixture and changes, policy, declaration, expected and observed results, full stdout and stderr separately, exit, before/after settings comparisons and repeat results. Check all actions, absences, failure diagnostics and success exit 0 against API Contract 2.

Before executing each row, declare its own YAML `inputs` with a `repository_path` entry per dependency. Include this Spec's `task_12.md`, `_techspec.md`, `.roundfixrc.yml`, `go.mod`, `go.sum`, the compiled sources and embedded assets, and any repository fixture inputs. In particular bind all three to `internal/config/config.go`, `internal/config/authoring.go`, `skills/skills.go`, `skills/authoring.go`, `internal/authoringguard/entry.go`, `internal/cli/cli.go` and `internal/cli/authoring_models.go`. Both Baseline rows must also cover `internal/cli/baseline_update.go` and the Baseline implementation and assets they exercise. These are evidence inputs only. A change to a route's code must invalidate its observation.

Independently repeat the regressions from Tasks 20 and 21, verify both proof hashes and audit each actual delta against decision 144. Require strict Spec checking and the Daemon's evidence binder. After the pass closes, the Supervisor checks `roundfix qa-report accept <path>` on the fresh report and inspects the Daemon-generated Evidence Snapshots for all three row IDs and their actual inputs at the audited commit. Reject combined rows, missing inputs, stale snapshots or borrowed logs even if the report parses. Never handwrite snapshots.

| Deferral policy | Before each route | Required result |
| --- | --- | --- |
| True, both with and without authoring phases | File absent, valid personal settings, installed entry, invalid JSON, each separately | Success and `deferred` every time. Compare existence, SHA-256 and mode before and after every invocation. Absence persists. Preserve all bytes and mode even on withdrawal with an entry present. |
| Absent and false, each with a declared phase | Missing file, personal entries, earlier guard, current guard, unsafe JSON | Create, add, replace, leave unchanged or refuse respectively. Verify one current entry on success and zero changes outside it. Keep the original failure diagnostics and ordering. |
| Absent and false after withdrawal | Previously installed guard alongside personal entries | Remove only the owned entry. Repeat with no entry and require no guard report. Preserve personal bytes and Entry invariant 5. |

On both paths verify installed skills, expected Declared Skill Headers, generated authors and cleanup. Repeat each successful flow and compare generated files, installed skill hashes, `skills-lock.json` entries and fixture Project Config across the repeat. Confirm that a user-only true value cannot defer, a non-boolean project value fails before installation, and non-project targets and Baseline `--no-skills` produce no guard action. Exercise lifting deferral only in fixtures.

Check the Doctor Command in disposable fixtures for present, missing, other-form and unreadable settings and for silence without a declaration. Repeat with deferral enabled and require the same physical findings and no writes. Audit rule texts, glossary, the ADR amendment and the actual Task 19 delta against its file list and the antecedent grant. Verify that the only Project Config delta is the true boolean. Compare this repository's `.claude/settings.json` existence, bytes and mode and checked-in generated agents with the Delivery Base, the merge base of the audited head and Default Branch Head.

Preserve prior reports and carry-forward provenance. The [prior QA report](qa/qa-report-2026-12-13-05.md) at `081a2726` recorded a qualifying declared `partial`, four passing transcripts, twelve focused batches with the expected live skip, Linux contention observations and three successful cross-builds. Native Windows exclusion remained unproved. Keep the whole-package Baseline and CLI failures recorded in Tasks 15–17 visible. Retain the prior Clean Run and qualifying declared `partial` in Report 06 at `3dd92fbf` auditing `79563739`, including the earlier review evidence, limitations, Results and invalidations. QA supplies fresh evidence and leaves Review Finding Dispositions to the Supervisor.

Match these two rows to separate criteria in the PRD's `## Unreachable Acceptance` and record the reason and evidence owner for each.

- `blocked (declared: Success Metric 1)` covers only the live headless write matrix. Under decision 104, the Supervisor can run it from 2026-12-14 BRT onward, regardless of migration status. The local transcripts cannot prove Claude Code's behavior.
- `blocked (declared: Success Metric 3)` retains the adopter's supervising session as owner. It reads the Phase Record seven days after reinstall and reports the count to the maintainer.

Both rows remain unproven. Normal delivery and merge require a qualifying declared `partial` and the usual checks and approvals. No QA Archive Override applies. A failed, skipped or finding-blocked QA row prevents qualification. The expected opt-in test skip is part of Task 06's local check.

### Live evidence and pending activation

From 2026-12-14 BRT onward, the Supervisor collects two distinct results in the available environment without waiting for the migration or interrupting ongoing Runs. `dev-runs-test` remains available through 2026-12-15 BRT.

1. On the candidate proposed for activation, run the retained test with `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF=1` through the Run's acpx runner and pinned adapter, using the existing Claude Code sign-in, Sonnet with medium effort and the runtime-default access policy. Confine the prompt to its disposable directory. Cancel the session when its context ends or five minutes elapse and remove the directory even on failure. The fixture's `Write|Edit` probe writes `$ROUNDFIX_RUN_ID` to a file. Require a successful real run. Capture Run Events proving a native `Write` or `Edit` on exactly the disposable directory’s `prompted.txt`. Correlate start, any path refinement and explicit successful completion in order by tool call ID in the same session. Resolve relative paths there and verify the exact prompted bytes before interpreting the probe. Shell output, summaries, file existence alone, incomplete or conflicting events, a skip or quota failure cannot establish safety. Record the candidate, command, date, Claude Code and adapter versions and test output. Only then can `observed: marker-seen` (the exact marker) or `observed: hooks-not-loaded` (no probe file) support `verdict: safe`. An empty or wrong marker, a missing prompted file or an unsuccessful run leaves safety unproven.
2. For Success Metric 1, install the skills in a scratch repository declaring all four phases with deferral off and the built product first on `PATH`. Record actual headless Claude Code results on Sonnet for each artifact kind. Require the session's own `Write` or `Edit` to be refused for 5 of 5 kinds and a session started as an Author Subagent to write 5 of 5.

The separate activation plan requires a safe verdict from the real Run Exemption Proof. Even a safe verdict leaves the boolean in place. Obtain separate express authorization both to lift deferral and to write the guard entry, including through the Baseline skills stage. Only the sanctioned installer may add the single deny-only entry. Preserve every other byte, change no other Harness Permission File and leave `roundfix permissions` and the Flow Command List unchanged. Spec 0450 authorizes no release or adopter rollout. Any fix the live tests reveal goes to a later Spec.

## Exact F3 implementation files

This section records only `f75cf91b:F3` under decisions 129 and 132, implemented in `79563739`. Its file list and regeneration limits remain historical constraints on Task 19.

Task 19 changes only these 16 paths. The two Governed Paths are first. Recheck the proposed ADR number before writing. If occupied, return the conflict to the Supervisor before changing scope.

| Purpose | Repository-relative files |
| --- | --- |
| Set only the boolean and bind the local hold to proof and separate authority | `.roundfixrc.yml`, `docs/agents/specific-repository.md` |
| Keep ADR-0493 accepted, add `amended_by: [ADR-0501]` and a dated `Amended by ADR-0501 (YYYY-MM-DD)` notice beside the affected text in the same change as the amendment | `docs/adr/0493-the-skills-installation-keeps-one-deny-only-hook-entry-in-a-projects-claude-code-settings-file.md`, `docs/adr/0501-a-project-may-defer-installation-of-its-authoring-write-guard.md` |
| Project overlay and validation | `internal/config/authoring.go`, `internal/config/authoring_test.go` |
| Shared loader, direct install, Baseline stage and reports | `internal/cli/authoring_models.go`, `internal/cli/cli.go`, `internal/cli/baseline_update.go`, `internal/cli/authoring_models_test.go` |
| Installer and preservation matrix | `skills/skills.go`, `skills/authoring_test.go` |
| Project scope, default, reports, Doctor warning, removal outside deferral and `--no-skills` | `docs/user-guide/configuration.md`, `docs/user-guide/commands/skills.md`, `docs/user-guide/commands/baseline.md` |
| Regenerate the Behavior Surface Record as ordinary derived output under decision 132 | `docs/references/behavior-surfaces.json` |

The generated diff must change exactly four existing fingerprints in the Behavior Surface Record.

- `config keys`
- `guide docs/user-guide/configuration.md`
- `guide docs/user-guide/commands/skills.md`
- `guide docs/user-guide/commands/baseline.md`

Stop if any required fingerprint is missing or unchanged, if the record differs in any other way, or if regeneration changes another file. Never edit the record by hand or weaken or bypass a gate.

Keep the antecedent `_authorization.md` amendment separate. Planning in this Spec covers `_prd.md`, `_techspec.md`, `_tasks.md`, `task_12.md` and new `task_19.md`. F3 changes no actual Claude settings, permissions, generated agents, dependencies, workflows, CI, versions or catalog.

## Decision 144 scope and finding identities

On 2026-12-13, delivery event `delivery-event-pbOIEn` parked the item before archive. Codex reviewed head `3dd92fbf2891eca61e2ffcba231419d539af1471` over `a809e0c8f00b1804a723ae7e99c0824ace89eb38` as the round 2 Correction Review of `f75cf91b3335c5a56b46aff62a4a906a62968312`. Match each ID in `standing-findings.json` by provider, base and reviewed head. Use the same `3dd92fbf:F1` through `3dd92fbf:F5` notation in the graph, Task requirements, Results and QA evidence. Keep the original IDs in the review record. Earlier unqualified F3 references in the Task 19 plan mean `f75cf91b:F3`, whose fixed disposition at `79563739` stands.

| Standing finding | Correction | Exact authorized paths relative to the repository root |
| --- | --- | --- |
| `3dd92fbf:F1` | Task 20, locked settings writer | `internal/flowpermissions/plan.go`, `internal/flowpermissions/plan_test.go` |
| `3dd92fbf:F2` | Task 20, effective YAML policy | `internal/config/authoring.go`, `internal/config/authoring_test.go`. Only if the loader must pass the same effective mapping to validation and typed decoding, `internal/config/config.go`. |
| `3dd92fbf:F3`, `3dd92fbf:F4` | Task 21, hermetic collector and measured digest | `internal/agent/claude_hook_proof_test.go`, `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/run-exemption-proof.md` (collector provenance only) |
| `3dd92fbf:F5` | Reopened Task 12, independent route evidence | `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/task_12.md` and normal 0450 QA outputs |

The remaining planning paths are `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/_techspec.md`, `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/_tasks.md`, `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/task_20.md` and `docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/task_21.md`. Only normal 0450 QA reports, state and evidence may be generated beyond these lists. Keep the diagnostic overlay outside the candidate.

The production classifier in `observations.log` returned `governed=false` for all twelve paths. The verified antecedent grant at `a809e0c8` is unchanged through `3dd92fbf`. Keep its consumer, 34 Governed Paths and five operations intact. Decisions 129 and 132 otherwise stand. Leave ADRs, the grant, Behavior Surface Record, tooling and configuration unchanged. Keep deferral true and preserve the existence, bytes and modes of real settings and checked-in agents, including all personal permissions and hooks.

All five findings stand until official disposition. For each, the Supervisor must bind the original ID at the reviewed head to its actual fixing commit in the integrated candidate and fresh evidence, including the corrected QA Report commit for `3dd92fbf:F5`. Keep the configured Codex policy, two-round ceiling, queue order and all delivery gates. This lineage has used its one Correction Review. No third round, second Correction Review, reset or automatic dismissal follows. Record any `ceiling-closed` outcome explicitly. Decision 139 is spent.

## Build Order

1. Guard Decision and Guard Command: `internal/authoringguard` (`Kind`, `Decide`), `roundfix hook authoring-write` with the root usage, the `hookInput` seam and a Named Exclusion for `roundfix hook` in `internal/flowpermissions/list.go`; `docs/user-guide/commands/hook.md` and its row in `docs/user-guide/commands.md`; the Roundfix skill names the command in `SKILL.md` and `references/setup.md`, with its mirror, its version and the skill coverage record; `CONTEXT.md` gains the terms of `## Glossary` in the PRD and here.
2. Hook Entry Edit, Installation Step and Installation Report (depends on: 1): `Edit`, `Inspect`, `PlanFile`; `skills.Install`; the lines and the JSON member of API Contract 2; `docs/user-guide/commands/skills.md`, `docs/user-guide/commands/baseline.md` and `docs/user-guide/configuration.md`.
3. Doctor Guard Check (depends on: 2): the check of API Contract 3 and `docs/user-guide/commands/doctor.md`. Task 05 follows the installer in Task 04.
4. Run Exemption Proof (depends on: 1). Task 06 retains the opt-in test and its three rehearsal cases, verifies the hermetic test and expected skip, and checks the indexed deferral report.
5. Rule Texts (depends on: 3): Core Features 2 to 6 in the six owned skills and the references the Tooling authority row lists, the tests that pin their wording, `make skills-sync`, the version record and `make baseline-digests`.
6. Baseline Texts (depends on: 5): the root block template and its index entry, the record clause of `spec-workflow.json`, the two clauses of `autonomous-work.json`, the module record command, `make baseline-digests`, the Managed Refresh of this repository with `--no-skills`, and the rule of `docs/agents/specific-repository.md` about who writes.
7. Project deferral (depends on: 2, 3, 4, 6 and the corrections through Tasks 16 and 18). After the Supervisor proves grant ancestry, Task 19 implements the policy, tests, guides, local rule and amendment together within the exact F3 list. After the source edits and before Verification, regenerate `docs/references/behavior-surfaces.json` in Task 19 with the command already in the grant, `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`. Stop unless the generated diff matches the four fingerprints in [Exact F3 implementation files](#exact-f3-implementation-files).
8. Task 20 (depends on: 7 and the settled writer work in Tasks 17 and 18). Correct the Claude settings writer and effective YAML policy together.
9. Task 21 (depends on: 4 and the settled collector work in Task 16). Correct the hermetic collector and refresh its digest together. Tasks 20 and 21 share no source dependency and run in the same wave of one official Run.
10. Fresh Task 12 (depends on: 4, 6, 7, 8, 9). Retain every existing edge including Task 19 and add both `task_20` and `task_21` to its `needs`. After adding the edges the Supervisor uses `roundfix reopen --spec 0450-spec-artifacts-are-written-by-their-author-subagent`, leaving status and invalidation to Roundfix. Run QA once after both settle. Repeat all local rows, four transcripts, three route observations and both declared rows. Task 11 stays retired.

## Risks & Considerations

- A Run could be refused its own Task record if Claude Code loads hooks but loses the Run Marker. The fail-open suffix cannot prevent a valid denial. Keep activation pending until the live probe establishes safety.
- An older installer may reject the new key. Use the rebuilt candidate for both installation paths in disposable fixtures only. Leave any missing-entry warning in this checkout unresolved during 0450.
- The marker is not a secret. A person who sets `ROUNDFIX_RUN_ID` turns the guard off. The user guide says so with the other limits of Core Feature 14.
- A POSIX shell. `|| exit 0` relies on the shell Claude Code runs a command hook in, which is bash by default.
- Spec 0448 changes `autonomous-work.json` and its derived files too. Both Specs raise the module version through the record command, so the order of delivery decides the numbers; a rebase re-runs the record command and `make baseline-digests`.
- The owed measurement. `make baseline-digests` after a skill edit may rewrite derived files this phase could only read: the catalog files and the plan-characterization goldens under `internal/baseline/testdata/`, which are not Governed Paths, and `unsatisfied-blocking-capabilities.golden.json`, which one earlier Spec listed and another did not. A Governed Path the scratch run finds outside the list widens the record before the grant is asked, never after.
- `.agents/skills/roundfix/references/deliver.md` quotes a line the binary prints about amending a Task. The reference gains who amends; the binary's line is not changed here.
- Cost of the guard on other files. One process start for each `Write` and `Edit`; invariant 3 ends it before any file is read.

## Glossary

- changes: **Declared Skill Header**
- not a term: **hook entry** — the PRD's "entry that runs the guard"; Guard Entry names an ask-list rule of the Flow Command List and is not used for it.

## Decisions

- The guard's command is `roundfix hook authoring-write`, under a new `hook` group that says a harness runs it: the Delegated Decision of 2026-12-11 of phase techspec, recorded in the PRD's `## Decisions`; the other options were `roundfix phase guard` and `roundfix guard authoring-write`.
- The entry's command ends in `|| exit 0` and a refusal is a JSON decision with exit code 0, because a released Roundfix exits 2 on an unknown command. This is the mechanism of the Delegated Decision of 2026-12-11 on Open Question 2 of the PRD.
- The Claude Code settings file does not join the Adopter Maintenance Paths of ADR-0447, and ADR-0447 stays as it is: the Delegated Decision of 2026-12-11 of phase techspec, recorded in the PRD's `## Decisions`. Found: the file is not on that list and no Harness Permission File is, although `roundfix permissions` already writes this one in adopters; membership is by path, so the whole file would count as maintenance, the permission rules a person wrote included. The cost of the default: in an adopter, the commit of the first reinstall and the commit of a removal cross the release boundary. The other option was to add the file by amending ADR-0447 in this Spec, which puts a change of the Release Plan into a Spec the Praetor's closing kept to the enforcement.
- The oldest supported Claude Code is 2.1.69. Its release notes are the first to say that every hook event carries the agent's id inside a subagent and the agent's type inside a subagent and in a session started as an agent; version 2.1.2 had the type only at session start.
- Outside deferral the installer manages the guard according to whether `skills.authoring.claude` declares at least one of the four authoring phases. A declaration of only the Research or the Reader Subagent generates no Author Subagent, so it asks for no entry.
- The deciding repository is the one that contains the target, then the session's. Supervisor sessions of this repository write in sibling worktrees, where the session's own Spec Root would let every call through.
- Removal leaves emptied containers, as the Flow Command List edit does; the installation never deletes the file.
- On 2026-12-12 at 22:25 BRT, Marcio deferred actual Claude Code tests in decision 101 (Praetor, ai-memory `01a26d01-cb0b-7743-bb61-2bbea7570c42`) — “vamos skipar os testes do claude code e deixar para fazer na segunda em diante e se precisar de fix, fazemos outra spec depois”.
- On 2026-12-12 at 22:42 BRT, Marcio's decision 104 (ai-memory `01a26d11-1ecf-7172-bcc3-f64dfbfa8f41`) superseded only the migration prerequisite in decision 101. The earliest live test date remains 2026-12-14 BRT. The live proof gates later activation. Local verification and final QA remain in 0450.
- Decision 125 (2026-12-13 08:06 BRT) authorized planning only for round 2 F3 on `f75cf91b`. Decision 129 (Marcio, 08:17 BRT, `01a26f1f-9ffb-7c43-b101-b374e6b35c09` answering `01a26f1b-ecec-7182-889a-46c39952d60a`, quoted in the [PRD](_prd.md#decisions)) authorized the exact plan and official delivery through `implement`, `commit`, `push`, `pull_request` and `merge` with all gates. No activation, earlier live proof or release. Task 19 owns the amendment. This phase writes and reserves no ADR.
- The operative `plano-f3.md` matched SHA-256 `1ec4a33ff18fe8b8ec32360b28fc65c1f09352680518939de9dd89f07ad15f03`. The supplied `governed-paths.txt` measured the scope against `56cc33c4`. Only Project Config fell outside the original grant. Recheck actual scope against the delivery ancestry.
- Marcio’s decision 132 (2026-12-13 08:39 BRT, ai-memory `01a26f34-1621-7711-a1f1-61f45c5021a5` replying to `01a26f31-1773-79d0-b0ca-edfdd8be5a77`) adds only the generated Behavior Surface Record to Task 19. Decision 129’s pinned plan, Governed Paths and ADR limits otherwise stand.

- Marcio's decision 144 on 2026-12-13 at 11:13 BRT, ai-memory `01a26fc0-efdf-7002-90a6-f02919b5aaa9` replying to `01a26fae-eec2-7fa0-ac59-c2ba8501a8d8`, expressly authorizes the grouped correction in `0450-correction-review-3dd92fbf/plano-correcao.md` (verified SHA-256 `d63ca6dea7c8ff30b49ebb15db136c9072f8f609cccc61442a5cba2cd06aa0fa`). The companion `standing-findings.json` and `observations.log` establish the review identities, observations and path classification. This offline amendment uses those sources without new external research. Live proof, activation and release remain reserved.

For the 2026-12-13 amendment, the isolated checkout lacked `wiki/index.md`. Indexus and Exa MCP were unavailable. The amendment uses the supplied decisions, measured plan, PRD and local code without new external validation.

The original design used the following sources under `docs/agents/secondbrain.md`.

- Secondbrain: `wiki/index.md` could not be read first, because this machine holds no checkout of the Secondbrain. The Indexus search `pesquisar_acervos` answered on 2026-12-11 with `wiki` results. `concepts/claude-code-hooks-e-automacao.md` supports a hook before the tool call as the deterministic form of a rule; `sources/jev-engineering-claude-code-2026-09-25.md` describes a `PreToolUse` gate with its hard rules in code. Neither holds anything about a hook that tells the calling subagent apart. The pages were read as the search's excerpts and not opened.
- Exa: not consulted. The Research Subagent's session exposed no Exa tool; it used web search and page fetch on primary documentation, which does not satisfy that requirement.
- Claude Code documentation and release notes read on 2026-12-11: <https://code.claude.com/docs/en/hooks>, <https://code.claude.com/docs/en/hooks-guide>, <https://code.claude.com/docs/en/settings>, <https://code.claude.com/docs/en/permissions>, <https://code.claude.com/docs/en/sub-agents>, <https://code.claude.com/docs/en/headless>, <https://code.claude.com/docs/en/agent-sdk/claude-code-features>, <https://github.com/anthropics/claude-code/releases/tag/v2.1.69> and <https://github.com/anthropics/claude-code/releases/tag/v2.1.85>. They decided the entry's shape, the JSON refusal, the fail-open suffix, the absence of an `if` field and the oldest version.
- The adapter's source, <https://raw.githubusercontent.com/agentclientprotocol/claude-agent-acp/main/src/v1/acp-agent.ts>, read on its main branch: it passes the user, project and local settings sources and its process environment. It is why the Run Exemption Proof is expected to observe the marker, and why the proof still runs the pinned version.
- Prior art for a write gate by `agent_type`: <https://github.com/lasrod/assurance-forge/pull/453> and <https://claudelab.net/en/articles/claude-code/pretooluse-agent-scoped-write-gate-fail-open-audit>. The second reports a gate that let `content-archive` pass a `content` grant by prefix, which is why invariant 5 compares by equality.
