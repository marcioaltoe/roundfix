---
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
prd: _prd.md
created: 2026-12-07
---

# Every adopting repository gets its authoring agents for Claude Code and for Codex, and the Baseline update suggests the recommended models — Technical Spec

## Executive Summary

The work extends seams that exist and adds no package: the declaration in `internal/config`, the generator in `skills`, and the phase commands, the reports and the Doctor Command in `internal/cli`. Skill installation always receives one declaration per harness, the declared block or else the recommendation, and writes the Claude Code subagents of today and one Codex Role file per entry under `.codex/agents/`. The main trade-off: a Codex fallback is a second generated role, so a repository on the recommendation holds eight role files instead of four. That keeps the fallback on the one fact a measurement must prove anyway, that a role runs on the model of its own file, and off any dependence on a model override at startup. Nothing for Codex is built on an assumption: the Supervisor session measures the Codex of the Run machine before the Spec is queued, and the first step is a gate that fails when that record is missing, of another version or states a fact that does not hold. The Spec is delivered after Specs 0450 and 0451 and uses the names their TechSpecs fix.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted. A Codex Role is named from the subagent name installation already generates, by one fixed rule, and a harness by its key in Project Config. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — every change is in local commands, and the Doctor Command reads one fact of a local file. No endpoint, credential or network call is added. Source: `docs/agents/cli.md`.
- Active ADR obligations: applicable — ADR-0499 and ADR-0500 are this Spec's decisions, written as `proposed` and accepted by step 3; they amend ADR-0401, ADR-0415, ADR-0444, ADR-0447 and ADR-0464 on the maintainer's decisions 01a2672f and 01a2673f. The amendments ADR-0464 made to ADR-0407, ADR-0427, ADR-0428, ADR-0429 and ADR-0430 stand. The design stays inside ADR-0181, ADR-0371, ADR-0402, ADR-0405, ADR-0408, ADR-0416, ADR-0425, ADR-0431, ADR-0441, ADR-0460, ADR-0462, ADR-0465, ADR-0493 and ADR-0494. ADR-0410, ADR-0414, ADR-0418 and ADR-0420 are listed only because they cite ADR-0407, ADR-0446 only because it cites ADR-0444, and ADR-0293 only because ADR-0500 cites it. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: six owned skills, which are plugin declarations. The generated files under `.claude/agents/` and `.codex/agents/` match no Governed Path, and this repository's Project Config, every Baseline asset, every Harness Permission File and the user's Codex configuration stay untouched. The record is proposed; the maintainer's grant is requested by the Supervisor before the Spec is queued, and until it is given the record authorizes no protected change of this plan. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0434-baseline-update-suggests-models-and-codex-authoring-agents/_authorization.md`; bounded files: `.agents/skills/write-idea/SKILL.md`, `skills/write-idea/SKILL.md`, `.agents/skills/write-prd/SKILL.md`, `skills/write-prd/SKILL.md`, `.agents/skills/write-techspec/SKILL.md`, `skills/write-techspec/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/modes.md`, `.agents/skills/roundfix/references/setup.md`, `.agents/skills/roundfix/references/phase.md`, `.agents/skills/roundfix/references/baseline.md`, `.agents/skills/roundfix/references/release.md`, `.agents/skills/setup-context-driven/SKILL.md`, `skills/setup-context-driven/SKILL.md`. These seventeen bounded files are the exact list for Governed Paths only; each tooling Task also changes the ordinary paths its requirements name, which the Daemon records under `## Recorded paths`.

## System Architecture

Every component but three exists and is extended.

| Component | Where | Change |
| --- | --- | --- |
| Codex Role record | `docs/references/model-selection.md`, section `## Codex agent files` | Made by the Supervisor before the Spec is queued; step 1 adds the test that holds the plan to it |
| Authoring Model Declaration | `internal/config/authoring.go` | The harness `codex`; a fallback under `research` and `reader` in Claude only; the block in effect per harness |
| Recommended Authoring Declaration | `internal/config/authoring_recommendation.go` | One table per harness; four phases for Codex, all six entries for Claude |
| Generator | `skills/authoring.go`, `skills/authoring_inspect.go`, `skills/skills.go` | One declaration per harness on every project installation; Codex Role files (new), their ownership, removal and inspection |
| Adopter Maintenance Path | `internal/releaseplan/managed.go` | A generated `.codex/agents/roundfix_*.toml` joins the list |
| Phase commands | `internal/cli/phase.go`, `internal/phaserecord/limit.go`, `internal/phaserecord/fallback.go` | `--harness`, the two reading roles, Codex's limit lines, fallback entries of a reading role |
| Authoring reports | `internal/cli/authoring_models.go`, `internal/cli/authoring_reports.go`, `internal/cli/update_check.go` | One state per harness; no advice to add a block |
| Doctor's `codex-roles` check (new) | `internal/cli/codex_roles.go`, called from `internal/cli/doctor.go` | Reads Codex Folder Trust from the user's Codex configuration and writes nothing |
| Model recommendations block (new) | `internal/cli/model_recommendations.go`, called from `internal/cli/baseline_update.go` | Built once per run from the loaded configuration; rendered in the preview and in the result |
| Skill text | the files of the Tooling authority row | The Codex route, the fallback of the reading roles, the block in the update flow |

The command layer builds the two declarations from Project Config and hands them to `skills.Install`. The Declared Skill Header and the settings entry of the Authoring Write Guard read only the Claude declaration, and only when it is declared; the generated files read both.

The Codex route of the skill text is one paragraph per authoring skill and its counterpart in the phase reference. A Codex session runs `roundfix phase model <phase> --spec <slug> --harness codex`, starts the role the line names through Codex's own agent tool, by the role's name and with no model and no effort, and passes the brief a Claude Code session passes. It asks the user the questions the role returns. On an error that names a usage limit it runs `roundfix phase fallback` with `--harness codex` and starts the role that line names. A session that lists no such role says so once, names `roundfix doctor`, and authors in the session. For sweeps and file reads the Codex session does the work itself. The skills promise no isolation and direct only Claude sessions to the reading roles and their fallbacks. The text names no model. It is added text: the sentences Spec 0450 leaves keep their bytes, except the two the setup reference holds that this Spec makes false, the advice to add a block and the refusal of a research fallback.

## Implementation Design

### Interfaces

```go
// internal/config
type AuthoringModels struct {
	Claude *AuthoringHarness `yaml:"claude"`
	Codex  *AuthoringHarness `yaml:"codex"`
}

func AuthoringHarnessNames() []string // "claude", "codex": the order of every report
func (m AuthoringModels) InEffect(harness string) (block AuthoringHarness, declared bool)
func RecommendedAuthoringDeclarationFor(harness string) AuthoringHarness
func RecommendedAuthoringYAMLFor(harness string) string
func AuthoringDeclarationDifferencesFor(harness string, declared AuthoringHarness) []AuthoringDifference
```

`InEffect` returns the declared block whole, or the recommendation when the harness has none. `RecommendedAuthoringDeclaration`, `RecommendedAuthoringYAML` and `AuthoringDeclarationDifferences` stay as the Claude forms.

```go
// skills
type AuthoringEntry struct {
	Model, Effort string
	Tools         []string
	Fallback      *AuthoringEntry // used by the Codex generator only
}
type AuthoringDeclaration struct {
	Harness  string
	Declared bool // false: Entries are the recommendation's
	Entries  map[string]AuthoringEntry
}
type InstallRequest struct {
	Authoring []AuthoringDeclaration // a project installation passes one per harness
	// the other fields are unchanged
}

func CodexRoleName(subagent string) string // every "-" becomes "_"
func GeneratedCodexRole(key string, entry AuthoringEntry) (path string, data []byte, err error)
```

`AuthoringInstall` gains `Roles` and `RemovedRoles` (JSON `roles`, `removedRoles`). The role instructions move out of `GeneratedSubagent` into one function that both generators call; the only thing that differs between the harnesses is the spelling of a role name under `CodexRoleName`.

```go
// internal/cli
func authoringDeclarations(settings roundconfig.Skills) []roundskills.AuthoringDeclaration
func phaseHarness(flag string) (string, error) // "" answers for claude
func codexFolderTrusted(config []byte, root string) bool
func doctorCodexRolesResult(root, codexHome string, lookPath func(string) (string, error)) (CheckResult, bool)
func buildModelRecommendations(loaded roundconfig.Loaded, loadErr error) modelRecommendations
```

### Data Models

A Codex Role, at `.codex/agents/<role>.toml`:

```toml
# roundfix:generated skills.authoring.codex.prd
name = "roundfix_prd_author"
description = "<the description of the Claude Code subagent of the entry>"
model = "gpt-6.2-sol"
model_reasoning_effort = "xhigh"
developer_instructions = """
<the role instructions, every backslash and every double quote escaped>
"""
```

- The four phases use `roundfix_<phase>_author`. The role of an entry's fallback is `<role>_fallback`, with the marker key `<entry>.fallback`, the fallback's model and effort and the same instructions.
- The marker is a TOML comment on the first line of the file, and a file is owned when its first non-blank line equals the marker of its key. The marker names the entry, whether the block is declared or recommended.
- No TOML library is added, because `go.mod` is outside the grant: the generator writes this fixed layout, and the test of step 3 holds it byte for byte to the file the record measured.
- The generator never emits `roundfix_researcher`, `roundfix_reader` or either fallback for Codex. The recommendation yields exactly eight files.

The block of `roundfix baseline update`, as the member `modelRecommendations` of its JSON result, always present:

```json
{
  "snapshot": "2026-12-09",
  "profiles": [],
  "authoring": [
    {"harness": "claude", "state": "undeclared"},
    {
      "harness": "codex",
      "state": "differs",
      "differences": [{"entry": "prd", "field": "reasoning_effort", "declared": "high", "recommended": "xhigh"}],
      "adopt": "replace skills.authoring.codex in .roundfixrc.yml with the block, then run roundfix skills install --target project",
      "block": "skills:\n  authoring:\n    codex:\n ..."
    }
  ]
}
```

`profiles` holds the rows of the Update Check's `recommendations.categories`, unchanged. `state` is `matches`, `differs` or `undeclared`. When Project Config cannot be loaded the member holds only `error`.

Invariants:

```text
1. A repository that declares its Claude block gets the bytes of each Claude Code file, of each Declared Skill Header and of the settings entry that it gets before this Spec.
2. The Declared Skill Header, the withheld-header line, the uncovered-skill notice and the settings entry of the Authoring Write Guard read only a declaration whose Declared is true and whose Harness is claude.
3. Every refusal of installation, for either folder, is decided before the first file is written.
4. Roundfix opens no file under the Codex home for writing. Skill installation and the skills stage of roundfix baseline update write under .codex/ only inside .codex/agents/.
5. A Codex Role is generated only with the keys of the layout above, and its bytes are those the record's measured file has for the same values.
6. The model recommendations block is computed from the loaded configuration alone; planDigest, state, nextAction and the exit code equal those of the same run without it.
7. A field the recommendation of a harness does not hold is not compared: the research tools.
8. A fallback entry of the Phase Record names a phase or a Claude reading role; phase entries and roundfix phase start accept only the Supervisor Phases, as today.
9. A user-level installation target receives neither set.
```

### API Contracts

1. API Contract: the Codex Role record. The section `## Codex agent files` of `docs/references/model-selection.md` holds one record, with the raw commands and output kept as a measurement in this Spec's `references/`.
   - Who and when. The Supervisor session makes it, outside the Agent sandbox, on the machine that executes this Spec's Run, and commits it with the planning change before the Spec is queued, as it did for the record of 2026-12-10. No Agent of the Run makes it: `codex exec` does not start inside the Agent sandbox, a Task cannot wait for a person, and nobody commits to the branch of an Active Run.
   - How. A scratch Git repository holds role files of the layout under Data Models, written by the measurement: `roundfix_prd_author`, `roundfix_prd_author_fallback` on another model, and a reading candidate. Their instructions hold a double quote, a backslash, a backtick and a blank line. Each fact is one `codex exec --json` turn that asks the session to start a role by its name and to return what it answered or the exact error; the model, effort, role and instructions of the child are read from the session files Codex writes. The measurement leaves the user's Codex configuration file with the bytes it had, and the record says how the trust reached a configuration file.
   - Lines. `Codex version:`, `Measured:`, `Trust given by:` (`configuration file` or `invocation override`), `Reading setting: none` and `Reading setting check: not needed`.
   - Facts, each `holds` or `fails` with its command and what it returned: (a1) with the trust mark for the repository root in the configuration file, a session starts each role of `.codex/agents/` by name; (a2) without the mark, it starts none; (b1) a started role runs on the `model`, the `model_reasoning_effort` and the `developer_instructions` of its file; (b2) the role `roundfix_prd_author_fallback` runs on the model of its own file; (d) nothing outside the repository other than the mark was needed. Fact (c) states `file wins`, `start value wins` or `start value refused` for a model passed when a role starts. The trust comparison concerns named project roles. Generic children without the project instructions do not count.
   - Reading probe. Use a trusted scratch project and a writable parent (`on-request`, `workspace-write`, no YOLO). Record the candidate file's `sandbox_mode = "read-only"` separately from the child's effective permissions. Read the child's own turn context after inherited history. Record whether it returned the token from `notes.txt`, ran `pwd`, created `probe.txt` and started another reader when asked. On codex-cli 0.177.3 the child retained `workspace-write` and did all four. A read-only parent, a role file or instructions alone cannot establish isolation. This measurement selects the no-setting case of Core Feature 10 (01a26b02-ee0f-7980-b7c4-0a810730945b).
   - Samples, fenced: the measured role file; the lines of the configuration file that carried the trust, with the scratch path written as `<repository root>`; and Codex's usage-limit lines, copied from `codex-rs/protocol/src/error.rs` at the tag of the measured version.
   - The gate. `TestTheCodexRoleRecordHoldsThePlan` fails when a line or a sample is missing; when (a1), (a2), (b1), (b2) or (d) is not `holds`; when the trust was given only by an invocation override; when (c) is not stated; or when either reading line differs, the writable parent or effective child permissions are missing, or any probe outcome is absent. A failed isolation probe supports the four authoring phases only. No record can enable a Codex reading role in this Spec. With the flag `-codex-version <text>` it also fails when the text differs from the record's version, and the Task's Verification passes `"$(codex --version)"`. Without the flag, as in CI, the version is not compared.
2. API Contract: Project Config `skills.authoring.codex`. It accepts `idea`, `prd`, `techspec` and `tasks`, each with `model`, `reasoning_effort` and an optional `fallback` of the same two keys, under the rules of the Claude entries and the efforts `low`, `medium`, `high`, `xhigh` and `max`. `skills.authoring.claude.research.fallback` and `skills.authoring.claude.reader.fallback` are accepted under the rules of a phase fallback. Refusals:
   - `skills.authoring.<name> is not a supported harness; this Roundfix supports claude and codex`;
   - `skills.authoring.codex.<entry> is not a supported key; this Roundfix generates no reading role for Codex`, for `research` and `reader` including entries with a fallback;
   - `skills.authoring.codex.research.tools is not a supported key; a Codex Role carries no tool list; expected model, reasoning_effort or fallback`, when a tool list is supplied. This more specific refusal takes precedence.

   Codex uses only the four phase entries of the PRD's Core Feature 5; the Claude recommendation gains the fallbacks `haiku` / `medium` for `research` and `sonnet` / `low` for `reader`. The comparison of a declared block covers the six entries of Claude and the entries Codex accepts.
3. API Contract: generation. `roundfix skills install --target project` and the skills stage of `roundfix baseline update` write, for each harness, the files of the block in effect, and remove an owned file whose key is no longer in effect.
   - Lines of installation: `Generated subagent: <path>` and `Removed generated subagent: <path>` as today, `Generated Codex role: <path>`, `Removed generated Codex role: <path>`, and last `Authoring models: claude <state>; codex <state>`, where a state is `declared, applied` or `not declared, follows the recommendation of this Roundfix`.
   - Line of the Baseline update: `Authoring models: <n> header(s), <n> generated subagent(s), <n> generated Codex role(s), <n> removed`.
   - An unmarked file at a generated path of either folder is refused with today's sentence, for a declared and for a recommended block. `.codex/agents` as a symbolic link or as a file is refused with the sentences `.claude/agents` has.
4. API Contract: `roundfix phase model <role> --spec <slug> [--harness claude|codex]` and `roundfix phase fallback <role> --spec <slug> --error <line> [--harness claude|codex]`. A role is `idea`, `prd`, `techspec`, `tasks`, `research` or `reader`. Both answer from the block in effect for the harness; without the flag the harness is `claude`. No environment variable names a Codex session, because none is measured. Exit codes keep their meaning.

   | Case | Claude | Codex |
   | --- | --- | --- |
   | Model in effect | `Start <agent> with no model and no effort: the <declared\|recommended> model <model>.` | `Start <role> with no model and no effort: its role file holds the <declared\|recommended> model <model> at effort <effort>.` |
   | Fallback | `Start <agent> with model <m> and effort <e>, the fallback of <model>: …` | `Start <role>_fallback with no model and no effort: its role file holds model <m> at effort <e>, the fallback of <model>: …` |
   | Entry left out of a declared block | today's line for a phase; `No subagent model for <role>: the Authoring Model Declaration declares no model for it.` for a reading role | `No Codex Role for <role>: the Authoring Model Declaration declares no model for it under codex.` |
   | No reading role in Codex | — | `No Codex Role for <role>: this Roundfix generates no reading role for Codex.` |

   - For `research` and `reader` with `--harness codex`, both commands print the no-reading-role line above on stdout before resolving a model or applying a fallback. Keep the existing exits for an absent model (`0`) and an unavailable fallback (`3`). Neither command writes a Phase Record entry or suggests a role to start.
   - The tail of a fallback line is today's. `<agent>` is `roundfix-researcher` for `research` and `roundfix-reader` for `reader`.
   - Refusals, exit `2`: `unknown role "<name>"; use idea, prd, techspec, tasks, research or reader` and `unknown harness "<name>"; use claude or codex`. `roundfix phase start` still refuses both reading roles and takes no `--harness`.
   - Limit lines. `ReadUsageLimit` reads `You’ve hit your usage limit for <name>.`, with either apostrophe, as a model limit named `<name>`, where the name ends at the full stop that a space or the end of the line follows. It reads `You’ve hit your usage limit` with no `for <name>` as a limit every model shares: `No fallback for <role> of <spec>: a usage limit is shared by every model.`, exit `3`. Every other line keeps today's reading.
   - Names. A limit is a model's when the model's name contains the limit's name, both reduced to their letters and digits and compared without letter case. `phaseLimitMatches` holds the rule.
   - Fallback entries. `roundfix phase fallback` records the harness it answered for. `phaserecord.Fallbacks`, which skips a row of a reading role today, returns it, and `roundfix phase model` applies a recorded fallback of the Spec to the role that asks when its limit matches that role's model in effect.
5. API Contract: the authoring reports. A harness is reported when the repository holds the installed authoring skills, a declared block or a generated file. Across reports and Baseline recommendations, human and JSON, only the four phases and their fallbacks count for Codex. Neither reading role appears as expected, missing or recommended for Codex.
   - Doctor's `authoring-models` detail names both, as `claude: declared, applied (<entries>); codex: not declared, follows the recommendation of this Roundfix`. Files that do not match give `warn`, `<harness>: the installed files do not match <the Authoring Model Declaration|the recommendation of this Roundfix>: <problems>` and the next action `roundfix skills install --target project`. The differences of a declared block and the research tools keep today's text, each prefixed with its harness.
   - The Update Check's `authoringModels` keeps its fields for Claude and gains `source` (`declared` or `recommendation`) and the member `codex` with the same fields. `state` is `applied` or `unapplied`; `undeclared`, `installed` and `recommendation` are retired. Its human output and that of `roundfix skills check` print a line only for a harness whose files do not match, with `(codex)` after `Authoring models` for Codex.
   - No report prints a block to add.
6. API Contract: the Doctor Command's `codex-roles` line, after `authoring-write-guard`, present only when the repository holds an owned Codex Role. The Codex home is `CODEX_HOME` or `.codex` under the home directory. `codexFolderTrusted` finds the mark for the absolute root of the checkout in the two forms a configuration file gives it: the table `[projects."<root>"]` holding `trust_level = "trusted"`, and the dotted key `projects."<root>".trust_level = "trusted"`.
   - `codex-roles: ok (<n> generated role(s); Codex trusts this folder)`
   - `codex-roles: warn (Codex does not trust this folder, so a Codex session here lists none of the <n> generated role(s); next: trust the folder in Codex, then start a new Codex session)`
   - `codex-roles: skipped (Codex is not installed on this machine; <n> generated role(s) wait for it)`, when `config.toml` is absent and no `codex` command is found
   - `codex-roles: warn (<path> cannot be read: <error>)`
7. API Contract: `roundfix baseline update`. Between the skills lines and `Plan Digest`, in the preview and in the result, when something differs:

   ```text
   Model recommendations (nothing is written):
     <the Update Check's line of each differing profile>
     Authoring (claude): not declared, follows the recommendation of this Roundfix.
     Authoring (codex): prd.reasoning_effort high, recommended xhigh; tasks.fallback not declared, recommended gpt-6.1-sol / high.
       Replace skills.authoring.codex in .roundfixrc.yml with the block below, then run roundfix skills install --target project.
       <the recommended block of that harness>
   ```

   With nothing to adopt, the single line `Model recommendations: nothing to adopt.` With an unreadable Project Config: `Model recommendations: not compared: <reason>.`

### Surface Transcripts

Each transcript runs in this repository, which declares its Claude block and no Codex block, on a machine whose Phase Record holds no fallback entry of this Spec.

1. Surface Transcript: the phase commands answer for a reading role.

   ```transcript
   $ roundfix phase model research --spec 0434-baseline-update-suggests-models-and-codex-authoring-agents
   stdout:
   Start roundfix-researcher with no model and no effort: the declared model sonnet.
   stderr:
   exit: 0
   ```

2. Surface Transcript: a Codex session asks, and the harness follows the recommendation.

   ```transcript
   $ roundfix phase model prd --spec 0434-baseline-update-suggests-models-and-codex-authoring-agents --harness codex
   stdout:
   Start roundfix_prd_author with no model and no effort: its role file holds the recommended model gpt-6.2-sol at effort xhigh.
   stderr:
   exit: 0
   ```

3. Surface Transcript: another harness is refused by name.

   ```transcript
   $ roundfix phase model prd --spec 0434-baseline-update-suggests-models-and-codex-authoring-agents --harness opencode
   stdout:
   stderr:
   roundfix: phase model failed: unknown harness "opencode"; use claude or codex
   Run 'roundfix phase --help' for usage.
   exit: 2
   ```

Skill installation, `roundfix baseline update`, the Doctor Command and the Update Check have no transcript: their output depends on the Baseline state, the installed files and the Codex home of the machine, so the tests of steps 3 and 5 pin them in fixture repositories.

## Coverage Map

- Goal 1, Story 1, Core Features 1 and 2, Success Metric 1 → Generator, `InEffect`, `authoringDeclarations`.
- Goal 3, Story 2, Core Feature 2, Success Metric 2 → `InEffect` and the Generator's removal and refusal; invariants 1 and 3.
- Core Feature 3 → invariant 2.
- Core Features 4 and 5 → Authoring Model Declaration, Recommended Authoring Declaration (API Contract 2).
- Core Feature 6 → `CodexRoleName`, `GeneratedCodexRole`, the layout under Data Models.
- Goal 4, Story 5, Core Feature 7 → invariant 4.
- Story 4, Core Feature 8, Success Metric 4 → Doctor's `codex-roles` check.
- Core Feature 9, Success Metric 3 → Codex Role record and its gate (API Contract 1), invariant 5.
- Core Feature 10 → the writable-parent probe, declaration and command refusals, generator omissions and in-session reading.
- Goal 2, Story 3, Core Feature 11 → Skill text.
- Core Feature 12, Success Metric 5 → Phase commands.
- Core Feature 13, Success Metric 6 → Authoring reports.
- Goal 5, Stories 6 and 7, Core Features 14 and 15, Success Metric 7 → Model recommendations block, invariants 6 and 7.
- Core Feature 16 → Skill text (`--update` Skill Mode, the Baseline reference, the Baseline skill).
- Core Feature 17 → no component: no Agent Session reads the declaration or a generated file.
- Core Feature 18 → the decision records, changed in step 3.
- Core Feature 19 → the guides and the glossary, changed in the step that changes their subject.

Deviations from the PRD:

- Core Feature 1 and Core Feature 6 — a fallback in effect is a second Codex Role of its entry, so an entry holds one or two role files; the reason is that a fallback starts only on fact (b2), and the decision that generates it is accepted in ADR-0464.
- Success Metric 1 — on the recommendation the repository holds eight Codex Roles: the four the metric names and the fallback role of each, on `gpt-6.1-sol` at the effort of its phase.
- Success Metric 2 — a block whose only entry is `prd` at `high`, with no fallback, leaves one Codex Role and removes seven: the other three and the four fallback roles.

## Absence Evidence

1. The Codex harness of the declaration and of the recommendation — command: `rg -n -i "codex" internal/config/authoring.go internal/config/authoring_recommendation.go`; result: no match; `internal/config/authoring.go:108` refuses every harness but `claude`.
2. The Codex Role generator — command: `rg -n -e "\.codex/agents" -e "developer_instructions" skills internal --glob "*.go"`; result: no match.
3. The Model recommendations block — command: `rg -n -e "CheckRecommendations" -e "RecommendedAuthoring" -e "modelRecommendations" internal/cli/baseline_update.go`; result: no match; the command compares nothing with a recommendation today.
4. The harness of the phase commands — command: `rg -n -e "--harness" -e "CODEX_" internal/cli/phase.go`; result: no match; `harnessSession` reads only `CLAUDE_CODE_SESSION_ID`.
5. Doctor's `codex-roles` check — command: `rg -n -e "trust_level" internal skills --glob "*.go"`; result: no match; no Go code reads a Codex configuration file.
6. The gate of the Codex Role record — command: `ls internal/docscontract | grep -i codex`; result: no file; `rg -n -e "^Codex version" -e "^Reading setting" docs/references/model-selection.md` finds only the record of 2026-12-10, `codex-cli 0.174.0` and `Reading setting: not measured`.
7. The Codex Roles among the Adopter Maintenance Paths — command: `rg -n -i "codex" internal/releaseplan/managed.go`; result: no match; line 35 names only `.claude/agents/roundfix-*.md`.

## ADR Alternatives

- ADR-0181: the block compares only when a person runs the Baseline update, as ADR-0465 amended it; a profile whose Profile Deviation names the current snapshot stays quiet.
- ADR-0293: not applicable — the Spec selects no full-access mode and starts no Agent Session; ADR-0500 cites it only for its refusal to edit the user's Codex configuration, which the design keeps.
- ADR-0371: the `--update` Skill Mode still previews and applies only the previewed digest; the block is one more thing it shows.
- ADR-0401: amended by ADR-0499 on the maintainer's decision 01a2673f. A repository that declares nothing now gains generated files; the models are still printed and generated, never written into Project Config, and its marker rule holds for a Codex Role as a TOML comment on the first line.
- ADR-0402: preserved. The candidate could execute, write and delegate, so the Codex session reads files itself.
- ADR-0405: not applicable — the Spec installs and removes no user-level copy.
- ADR-0407: its amendment by ADR-0464 stands: a fallback entry of the Phase Record may name `research` or `reader`. The record stays one place under Roundfix Home, written by the phase commands.
- ADR-0408: the Declared Skill Header keeps its rules, a published skill still receives none, and Codex gets no header.
- ADR-0410: not applicable — the status view reads phase entries, which are unchanged.
- ADR-0414: not applicable — no phase command marks a session boundary.
- ADR-0415: amended by ADR-0499. Its warning and its block to add are retired for a harness without a block; none of its rejected options is taken: nothing is written and no check fails.
- ADR-0416: the block reuses its rows and its adopt command, and adds no status and no command that re-pins.
- ADR-0418: not applicable — a phase entry and the model `roundfix phase start` records are unchanged.
- ADR-0420: not applicable — the Spec reads and writes no corrections record.
- ADR-0425: `roundfix phase start` keeps the model the session passes, and takes no harness flag.
- ADR-0427: its amendment by ADR-0464 stands. For Codex the design takes the generated fallback role it rejected for Claude Code, and rests it on fact (b2) of the record instead of the premise ADR-0464 gave; for Claude Code nothing changes.
- ADR-0428: its amendment by ADR-0464 stands: the fallback of a Spec, by limit and by model, also covers `research` and `reader` under Claude.
- ADR-0429: its amendment by ADR-0464 stands: the two commands take the reading roles, read Codex's limit lines and compare names on letters and digits. The rules stay in the two commands, and the answer is one line and an exit code.
- ADR-0430: its amendment by ADR-0464 stands: the Claude recommendation gains `haiku` / `medium` for `research` and `sonnet` / `low` for `reader`. A fallback this repository does not declare is still not compared by its contract test.
- ADR-0431: the root instruction keeps its text; no root block and no Baseline clause is added.
- ADR-0441: the Claude research tools stay, the Codex block holds no tool list, and no tool list is compared.
- ADR-0444: amended by ADR-0500 in one consequence: the Doctor Command reads whether Codex trusts the folder. None of its rejected options is taken: Roundfix writes no permission file here and no file of the user.
- ADR-0446: not applicable — the Spec writes no Harness Permission File and runs no preview of `roundfix permissions`; a Codex Role is not a permission file.
- ADR-0447: amended by ADR-0499: a generated Codex Role joins the Adopter Maintenance Paths. The list stays a list of what Roundfix manages, not a key and not every path.
- ADR-0460: the Author Subagent keeps its reading budget and its delegation; in Codex the same instructions make it sweep itself.
- ADR-0462: the design names the entries and fallbacks a declared block lacks, as it decided, and takes none of its rejected options: no failing check, no written file and no difference of a declared block in the Update Check.
- ADR-0464: amended by ADR-0499 in the name of a generated Codex agent and in the sentence about a repository that authors only with Codex. Its fallback as a second generated agent is kept, as `<role>_fallback`.
- ADR-0465: unchanged; the block shows, writes nothing and changes neither the plan nor the exit code.
- ADR-0493: the settings entry keeps its condition, a declared Claude block, as invariant 2 states.
- ADR-0494: Codex keeps the written rule; the Spec adds no enforcement there.
- ADR-0499: this Spec's decision; the design takes none of its rejected options: no harness is generated only from its own block, and no key turns a harness off.
- ADR-0500: this Spec's decision; the design takes none of its rejected options: nothing writes the user's Codex configuration, and no registration is passed to an invocation.

## Integration Points

- Codex reads `.codex/agents/*.toml` of a trusted folder when a session starts; the generated file is the whole boundary. Roundfix starts no Codex process. The measurement of API Contract 1 is the Supervisor's, outside the product.
- The user's Codex configuration file: read by the Doctor Command only, through `codexFolderTrusted`, never opened for writing.
- Claude Code: unchanged.

## Testing Approach

No new seam. Each change is asserted where its neighbour is.

- Record: `internal/docscontract/codex_role_record_test.go`, with the `-codex-version` flag of API Contract 1.
- Declaration and recommendation: `internal/config/authoring_test.go`, `authoring_fallback_test.go` and `authoring_recommendation_test.go`. `internal/docscontract/authoring_recommendation_test.go` keeps the first block of the configuration guide equal to the Claude one, and a new test holds the second block equal to the rendered Codex one.
- Generator: `skills/authoring_test.go` and `skills/authoring_inspect_test.go`, in a temporary repository: no block, one block, both blocks, a second run, a removed entry, an unmarked file in each folder, and invariant 1 against today's bytes. One docscontract test reads the record's measured role file back by its layout, renders it again through the generator and requires the same bytes (invariant 5).
- Phase commands: `internal/cli/phase_model_test.go`, `phase_fallback_test.go`, `phase_test.go`, `internal/phaserecord/limit_test.go` and `fallback_test.go`, with the limit lines of the record's sample.
- Reports, Doctor and the block: `internal/cli/authoring_models_test.go`, `authoring_reports_test.go`, `baseline_update_test.go` and a new `codex_roles_test.go`. The Codex home is a temporary directory passed as `codexHome`, as the tests of `claude-auto-compact` pass the Claude one; the record's trust sample is one of its fixtures, and the file's bytes are compared before and after.
- Skill text: assertions beside `skills/authoring_delegation_test.go`, `skills/roundfix_modes_test.go` and `skills/phase_reference_test.go`.

Tests that pin whole outputs change with them: the installation transcripts of `internal/cli/authoring_models_test.go`, `published_skill_test.go` and `owned_skills_lock_test.go`, the `Baseline update:` transcripts, the Update Check texts, `phaseUsage` and the refusal sentences of `internal/config`. The Doctor test that counts 21 lines keeps its count, because the new line is conditional.

## Build Order

Before the Spec is queued, and not a Task: the Supervisor session makes the Codex Role record of API Contract 1 and commits it with the planning change. A record that fails a fact returns the Spec to the maintainer instead of being queued.

1. The gate of the Codex Role record. `TestTheCodexRoleRecordHoldsThePlan`, whose Verification passes the Codex version of the Run machine. It fails on the tree before the Task, where the test does not exist, and after it whenever the record is missing, of another version or fails a fact; the Run then ends with nothing built. The record of 2026-12-10 fails it.
2. The Codex harness and the recommendation of each harness (depends on: 1). API Contract 2, with the configuration guide's two blocks, the Codex equivalent of each role in the model reference document and the glossary's two declaration terms.
3. Both sets in every repository (depends on: 1, 2). API Contract 3: the generator, removal, refusal and inspection, the installation lines, the Adopter Maintenance Path, the Codex Roles of this repository, generated by the built command and committed, ADR-0499 and ADR-0500 accepted and the five amended decisions marked, the guides of skill installation and of the release, the release reference of the Roundfix skill, which lists those paths, and the glossary terms **Codex Role**, **Author Subagent**, **Research Subagent** and **Adopter Maintenance Path**.
4. The phase commands (depends on: 2, 3). API Contract 4, the guide of the phase commands and the glossary term **Authoring Fallback**.
5. The reports, Doctor's `codex-roles` and the block of `roundfix baseline update` (depends on: 3, 4). API Contracts 5 to 7, the guides of the Doctor Command, the Update Check and the Baseline update, and the glossary term **Codex Folder Trust**. It follows step 4 only because both re-record the Behavior Surface Record.
6. The skill text (depends on: 4, 5). The Codex route and the fallback of the reading roles in the four authoring skills and in the phase and setup references; the block in the `--update` Skill Mode, the Baseline reference and the Baseline skill; the version of each changed skill, the mirrors under `skills/` and the skill coverage record.
7. QA gate (depends on: 1, 2, 3, 4, 5, 6). It takes Success Metric 3 from the record, through the command of step 1.

Steps 2 to 5 each re-record `docs/references/behavior-surfaces.json` after their last edit of a help text, a configuration key or a user guide.

## Risks & Considerations

- The earlier codex-cli 0.174.0 test used an invocation override. The 0.177.3 test with project trust in the configuration file loaded the named roles and the role file won over a supplied model. The gate still checks the Run machine’s version.
- Codex 0.177.3 ignored the candidate reading restriction in the measured child. The reading probe is evidence about this setup only. Secondbrain and Exa were unavailable for this amendment.
- How the trust reaches a configuration file during the measurement is the measurer's choice between a scratch Codex home and the person's own trust of the scratch folder. A change of the real file needs the maintainer's word, which this Spec does not give.
- Which path Codex matches for the trust is not measured for a linked worktree or a subfolder. `codexFolderTrusted` matches the root of the checkout exactly, so Doctor can warn in a worktree Codex would trust through its main repository; the warning fails nothing, and the record's trust sample is the form the reader is tested on.
- An unmarked file at a generated name now refuses installation and the Baseline update in every repository, not only in one that declares a block. A repository with a hand-written `.claude/agents/roundfix-reader.md` or `.codex/agents/roundfix_prd_author.toml` must rename it once.
- After this Spec every repository that installs the skills holds a `.codex` folder, and `flowpermissions.Present` reads that folder as the Codex harness. The Doctor Command's `flow-permissions` line and `roundfix permissions` then speak of Codex in every repository. The design leaves `Present` unchanged: the maintainer's decision 01a2673f puts the Codex configuration in the repository, and `roundfix permissions` still writes only what a person confirms.
- This repository's Claude block declares no fallback for `research` and `reader`, and its Project Config is out of scope, so its Doctor names both as not declared after delivery.
- A Codex usage limit cannot be provoked in a test. Its lines come from Codex's source at the measured version, and a name the model in effect does not contain stops the role as before.
- `.agents/skills/roundfix/SKILL.md` holds 20,064 of its 20,500 bytes before Specs 0450 and 0451 change it. The Codex route goes into the references, and the entry file changes by a few words.
- Specs 0450 and 0451 are not delivered when this plan is written. `requires` names both; Specs 0431, 0432 and 0433 are delivered and need no entry. Step 6 changes the `Declared model` sections as Spec 0450 leaves them.

## Glossary

- changes: **Adopter Maintenance Path**
- not a term: **Codex Role record** — the name of one section of the model reference document, not a concept of the domain.
- not a term: **model recommendations** — the heading of one block of `roundfix baseline update`.
- not a term: **reading setting** — a line of the record, defined where the PRD's Core Feature 10 uses it.

## Decisions

- The Supervisor session makes the Codex Role record, outside the Agent sandbox, before the Spec is queued; the first step is the gate, and no Task waits for a person or measures Codex itself. This replaces the Delegated Decision of 2026-12-07 on who measures, which the PRD's `## Decisions` records as overtaken.
- A Codex fallback is the second generated role `<role>_fallback`, started with no model and no effort. It rests on fact (b2) and holds under either answer to fact (c), which is recorded and decides nothing here. This settles again the Delegated Decision of 2026-12-07 on the generated fallback agent, inside ADR-0464.
- The name of a Codex Role is the subagent's name with every hyphen replaced by an underscore. See ADR-0499.
- The phase commands learn the harness from `--harness`, which the skill text of a Codex session passes; without it they answer for Claude Code. No environment variable is read for Codex, and `roundfix phase start` is unchanged.
- On a machine where Codex is not installed, Doctor's line is `skipped` and names the roles that wait for it.
- The Update Check and `roundfix skills check` print a line only for a harness whose files do not match; the state of each harness is in the machine-readable report, as the applied state is today.
- No TOML library is added: the generator writes one fixed layout and Doctor reads two forms of one key.
- `flowpermissions.Present` is unchanged. See Risks.
- Governed Paths: the seventeen files of the Tooling authority row; the release reference of the Roundfix skill is the seventeenth, because it covers the release guide that step 3 changes. The record's sanctioned regeneration stays `make skills-sync`, the two record flags and the project installation of the skills.
