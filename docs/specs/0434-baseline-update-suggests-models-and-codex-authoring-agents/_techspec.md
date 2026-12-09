---
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
prd: _prd.md
created: 2026-12-07
---

# The Baseline update suggests the recommended models, and a repository that authors only with Codex gets Codex authoring agents — Technical Spec

## Executive Summary

The work extends four seams that exist and adds no package: the declaration in `internal/config`, the generator in `skills`, and the phase commands and the reports in `internal/cli`. `roundfix baseline update` gains one read-only block, built from the comparisons that `roundfix profiles check` and the Doctor Command already make. The Codex harness is a second value of the same declaration type, compiled into TOML agent files under `.codex/agents/`. The main trade-off: Codex gives the model of an agent file precedence over the starting call, so a declared Codex fallback is a second generated file of its entry. That doubles the generated files and keeps every role on a declared model without a session passing one. What no Codex document states is measured by the first step, before any code. The Spec is delivered after Specs 0431 and 0432 and uses the names their TechSpecs fix. Neither is delivered when this plan is written; `requires` in `_tasks.md` names Specs 0431, 0432 and 0433, so their delivery precedes this Spec's Run.

## Project Constraints

- Identifier strategy: not applicable — the work adds no identifier, record or stored entity; it adds one configuration section, generated files and a report. Source: `docs/agents/spec-routing.md`.
- Authentication and HTTP: not applicable — Roundfix is a local command-line tool, and the comparison reads local configuration and opens no connection. Source: `docs/agents/specific-repository.md`.
- Active ADR obligations: applicable — ADR-0464 and ADR-0465 are this Spec's decisions and amend ADR-0401, ADR-0407, ADR-0415, ADR-0427, ADR-0428, ADR-0429, ADR-0430 and ADR-0181; the design stays inside ADR-0402, ADR-0416, ADR-0462, ADR-0371, ADR-0430, ADR-0431 and ADR-0441. Source: `docs/agents/domain.md`. ADR-0425 applies to the phase commands, with the amended ADR-0407, ADR-0428 and ADR-0429; ADR-0405, ADR-0408, ADR-0410, ADR-0414, ADR-0418, ADR-0420 and ADR-0444 do not apply.
- Tooling authority: applicable — protected tooling mutation proposed: six owned skills, which are plugin declarations. This repository's Project Config, every Baseline asset, every harness permission file and every historically bounded test file stay untouched. express maintainer authorization: granted 2026-12-07 in the maintainer's decision 01a25342-e389, quoted in the operative record, which the Supervisor writes. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0434-baseline-update-suggests-models-and-codex-authoring-agents/_authorization.md`; bounded files: `.agents/skills/write-idea/SKILL.md`, `skills/write-idea/SKILL.md`, `.agents/skills/write-prd/SKILL.md`, `skills/write-prd/SKILL.md`, `.agents/skills/write-techspec/SKILL.md`, `skills/write-techspec/SKILL.md`, `.agents/skills/write-tasks/SKILL.md`, `skills/write-tasks/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/modes.md`, `.agents/skills/roundfix/references/setup.md`, `.agents/skills/roundfix/references/phase.md`, `.agents/skills/roundfix/references/baseline.md`, `.agents/skills/setup-context-driven/SKILL.md`, `skills/setup-context-driven/SKILL.md`. Mutation allowlist: the bounded files above are the exact list for Governed Paths only; as the Spec routing guide states, "An ordinary path a Task changes without declaring it is not refused", so each tooling Task of this Spec also changes the ordinary paths its requirements name, which the Daemon records under `## Recorded paths`, and stops only before a Governed Path outside the grant.

## System Architecture

Every component but one exists and is extended.

| Component | Where | Change |
| --- | --- | --- |
| Authoring Model Declaration | `internal/config/authoring.go` | The harness `codex`; a fallback under `research` and the reader entry, in both harnesses |
| Recommended Authoring Declaration | `internal/config/authoring_recommendation.go` | One table per harness; block and comparison per harness |
| Subagent generator | `skills/authoring.go`, `skills/authoring_inspect.go` | Codex agent files, their ownership, removal and inspection |
| Phase commands | `internal/cli/phase.go`, `internal/phaserecord/limit.go`, `internal/phaserecord/fallback.go` | The harness of the answer, the two reading roles, the Codex limit lines, fallback entries that name a reading role |
| Authoring reports | `internal/cli/authoring_models.go`, `internal/cli/authoring_reports.go` | One report per declared harness |
| Model recommendations block (new) | `internal/cli/model_recommendations.go`, called from `internal/cli/baseline_update.go` | Built once per run from the loaded configuration; rendered in the preview and in the result |
| Skill text | the six skills of the Tooling authority row | The Codex route, the fallback of the reading roles, the block in the update flow |
| Codex agent record | `docs/references/model-selection.md` | The measured facts of step 1 and the equivalence of each role |

`roundfix baseline update` loads Project Config as it does today for its skills stage, builds the block, and prints it between the skills lines and `Plan Digest`. Nothing else in the command reads the block.

## Implementation Design

### Interfaces

```go
// internal/config: AuthoringHarness, AuthoringEntry and ResearchEntry keep their fields.
type AuthoringModels struct {
	Claude *AuthoringHarness `yaml:"claude"`
	Codex  *AuthoringHarness `yaml:"codex"`
}

func AuthoringHarnessNames() []string // "claude", "codex": the order of every report
func (m AuthoringModels) Harness(name string) *AuthoringHarness
func RecommendedAuthoringDeclarationFor(harness string) (AuthoringHarness, bool)
func RecommendedAuthoringYAMLFor(harness string) string
func AuthoringDeclarationDifferencesFor(harness string, declared AuthoringHarness) []AuthoringDifference
```

`RecommendedAuthoringDeclaration`, `RecommendedAuthoringYAML` and `AuthoringDeclarationDifferences` stay as the Claude forms, and their Claude output gains only the two fallbacks of the maintainer's decision 01a25356-2d1c.

```go
// skills: GeneratedSubagent accepts the harness "codex"; a fallback is the entry key "<key>.fallback".
type InstallRequest struct {
	// ...
	Authoring []AuthoringDeclaration // one per declared harness, in AuthoringHarnessNames order
}

// internal/cli
func authoringDeclarations(settings roundconfig.Skills) []roundskills.AuthoringDeclaration
func phaseHarness(flag string, lookup func(string) string, declared roundconfig.AuthoringModels) (string, error)
func buildModelRecommendations(loaded roundconfig.Loaded, loadErr error) modelRecommendations
func printModelRecommendations(stdout io.Writer, report modelRecommendations)
```

`phaseHarness` returns the flag's value when given; otherwise `claude` when `CLAUDE_CODE_SESSION_ID` is set; otherwise the only declared harness when exactly one is declared; otherwise `claude`.

### Data Models

A generated Codex agent file, at `.codex/agents/<name>.toml`:

```toml
# roundfix:generated skills.authoring.codex.prd
name = "roundfix-prd-author"
description = "<the description of the Claude file of the entry>"
model = "gpt-6.2-sol"
model_reasoning_effort = "xhigh"
developer_instructions = """
<the role instructions of the Claude file of the entry>
"""
```

- The names are those of the Claude files: `roundfix-<phase>-author`, `roundfix-researcher`, `roundfix-reader`.
- The marker is a TOML comment on the first line of the file, where ADR-0401 fixed an HTML comment on the first line of a Markdown body; ADR-0464 amends ADR-0401 with this form.
- A declared fallback is the file `<name>-fallback.toml`, with the marker key `<entry>.fallback`, which ADR-0464 also fixes, the fallback's model and effort and the same instructions. ADR-0464: "each declared Codex fallback is generated as a second agent".
- A file is owned when its first non-blank line equals its marker.
- The files of `research` and of the reader entry, and their fallback files, exist only when step 1 records a setting of an agent file that keeps a reading agent from running a command or writing a file and the Praetor's check confirms it, and carry that setting; the documented candidate is `shell_tool = false` under `[features]`, which by its name answers only the first clause, so the record names the key that enforces each clause. With `Reading setting: none`, the Codex harness neither accepts, recommends nor generates those two entries, and the authors of a Codex session sweep and read the files themselves.

The block, as the member `modelRecommendations` of the command's JSON result, always present:

```json
{
  "snapshot": "2026-12-09",
  "profiles": [],
  "authoring": [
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

`profiles` holds the rows of the Update Check's `recommendations.categories`, unchanged. `state` is `differs` or `undeclared`. When Project Config cannot be loaded, the member holds only `error`.

Invariants:

```text
1. The block is computed from the loaded configuration alone: no file is opened for writing and no connection is made.
2. planDigest, state, nextAction and the exit code equal those of the same run without the block.
3. A field the recommendation of a harness does not hold is not compared: the research tools.
4. An entry the recommendation holds and the declaration lacks is one row with an empty field; a missing fallback is one row with the field fallback.
5. A repository that declares only the Claude harness gets the generated bytes, the installation lines and the report bytes it gets before this Spec.
6. Skill installation and the skills stage of roundfix baseline update write under .codex/ only inside .codex/agents/; roundfix permissions keeps writing .codex/rules/roundfix-flow.rules under ADR-0444, which this Spec does not change.
7. Every sentence the changed skills hold today keeps its bytes; the Codex route and the fallback of the reading roles are added sentences.
8. A fallback entry of the Phase Record names a phase or a reading role; phase entries and roundfix phase start accept only the Supervisor Phases, as today.
```

### API Contracts

1. API Contract: Project Config `skills.authoring.codex`. It accepts `idea`, `prd`, `techspec` and `tasks`, and `research` and `reader` only when step 1 recorded a reading setting, each with `model`, `reasoning_effort` and an optional `fallback` of the same two keys, under the rules of the Claude entries and the reasoning efforts of the `codex` runtime. `skills.authoring.claude.research.fallback` and `skills.authoring.claude.reader.fallback` are accepted under the rules of a phase fallback. Refusals: `skills.authoring.codex.research.tools is not a supported key; a Codex agent file carries no tool list; expected model, reasoning_effort or fallback`, and, for any other harness, `skills.authoring.<name> is not a supported harness; this Roundfix supports claude and codex`, and, with `Reading setting: none`, `skills.authoring.codex.<entry> is not a supported key; Codex generates no reading agent without a read-only setting`.
2. API Contract: generation. `roundfix skills install --target project` and the skills stage of `roundfix baseline update` write, for each declared Codex entry, its file and its fallback file, and print `Generated subagent: <path>` and `Removed generated subagent: <path>` as for Claude. An unmarked file at a generated path is refused with today's sentence; an owned file whose key is no longer declared is removed. The Declared Skill Header is written for Claude only.
3. API Contract: `roundfix phase model <phase|research|reader> --spec <slug> [--harness claude|codex]` and `roundfix phase fallback <phase|research|reader> --spec <slug> --error <line> [--harness claude|codex]`. Exit codes keep their meaning. Lines:

   | Case | Claude | Codex |
   | --- | --- | --- |
   | Declared model | `Start <agent> with no model and no effort: the declared model <model>.` | `Start <agent> with no model and no effort: its agent file holds the declared model <model> at effort <effort>.` |
   | Fallback | `Start <agent> with model <m> and effort <e>, the fallback of <model>: …` | `Start <agent>-fallback with no model and no effort: its agent file holds model <m> at effort <e>, the fallback of <model>: …` |
   | No model, a phase | today's line | today's line ending `for it under codex.` |
   | No model, a reading role | `No subagent model for <role>: the Authoring Model Declaration declares no model for it.` | the same line ending `for it under codex.` |

   The tail of a fallback line is today's. `<agent>` is `roundfix-researcher` for `research` and `roundfix-reader` for `reader`. The rules below are those ADR-0464 amends in ADR-0407, ADR-0427, ADR-0428 and ADR-0429.

   - Roles. Both commands take `research` and `reader` besides the four Authoring Phases. Another name is refused with today's sentences, whose list of names becomes `idea, prd, techspec, tasks, research or reader`. `roundfix phase start` still refuses both.
   - Limit lines. `ReadUsageLimit` reads Codex's line `You’ve hit your usage limit for <name>.` as a model limit named `<name>`, where the name ends at the full stop that a space or the end of the line follows, and Codex's line `You’ve hit your usage limit` with no `for <name>` as a limit shared by every model: `No fallback for <role> of <spec>: a usage limit is shared by every model.`, exit `3`. Under ADR-0429's rule both lines read as a model limit named `usage`, which no declared model contains. Every other line keeps today's reading.
   - Names. A limit is a model's when the model's name contains the limit's name, both reduced to their letters and digits and compared without letter case. `phaseLimitMatches` holds the rule for the trigger, for the limited-family test of a fallback and for ADR-0428's rule.
   - Fallback entries. `roundfix phase fallback research` and `roundfix phase fallback reader` record a fallback entry whose `phase` is the role, and `phaserecord.Fallbacks`, which skips such a row today, returns it. `roundfix phase model` answers with the fallback of the role that asks, a phase or a reading role, when a fallback entry of the Spec, whichever role recorded it, names a limit that matches that role's declared model.
4. API Contract: `roundfix baseline update`. Human output, when something differs:

   ```text
   Model recommendations (nothing is written):
     <the Update Check's line of each differing profile>
     Authoring (codex): prd.reasoning_effort high, recommended xhigh; tasks.fallback not declared, recommended gpt-6.1-sol / high.
       Replace skills.authoring.codex in .roundfixrc.yml with the block below, then run roundfix skills install --target project.
       <the recommended block of that harness>
   ```

   With nothing to adopt: `Model recommendations: nothing to adopt.` With an unreadable Project Config: `Model recommendations: not compared: <reason>.` A repository with the authoring skills installed and no harness declared gets the Update Check's advice as the authoring row, with the Claude block.
5. API Contract: the reports. `authoringModels` describes one harness: Claude when it is declared or when none is, Codex when only Codex is. With both declared it describes Claude, and its new member `codex` holds the same fields for Codex. Human lines of the Codex harness begin `Authoring models (codex):`, and the Doctor Command prefixes its Codex items with `codex `. With no harness declared, the advice keeps the Claude block and gains the sentence `A repository that authors only with Codex declares skills.authoring.codex instead: see "Authoring models" in the Roundfix configuration guide.`, in the human output and as the JSON member `codexHarness`.

### Surface Transcripts

1. Surface Transcript: the phase commands answer for a reading role, in this repository.

   ```transcript
   $ roundfix phase model research --spec 0434-baseline-update-suggests-models-and-codex-authoring-agents
   stdout:
   Start roundfix-researcher with no model and no effort: the declared model <model>.
   stderr:
   exit: 0
   ```

2. Surface Transcript: this repository declares no Codex harness.

   ```transcript
   $ roundfix phase model prd --spec 0434-baseline-update-suggests-models-and-codex-authoring-agents --harness codex
   stdout:
   No Author Subagent model for prd: the Authoring Model Declaration declares no model for it under codex.
   stderr:
   exit: 0
   ```

`roundfix baseline update`, the Doctor Command, the Update Check and skill installation have no transcript: their output and exit code depend on the Baseline state and the declaration of the repository they run in, so the tests of step 3 pin them in fixture repositories.

## Coverage Map

- Goal 1, Story 1, Core Features 1 and 2, Success Metric 1 → Model recommendations block, `AuthoringDeclarationDifferencesFor`, `CheckRecommendations`.
- Goal 2, Story 2, Core Feature 3 → invariants 1 and 2 of the Model recommendations block.
- Core Feature 4 → Skill text (`--update` Skill Mode, the Baseline reference, the Baseline skill).
- Core Feature 5 → Authoring reports: the Update Check gains nothing but the per-harness state.
- Goal 3, Story 3, Core Features 6 and 7 → Authoring Model Declaration, Recommended Authoring Declaration.
- Core Feature 8, Success Metric 2 → Subagent generator.
- Core Feature 9 → step 1 and the Codex agent record.
- Story 4, Core Feature 10, Success Metric 4 → Phase commands.
- Core Feature 11 → Skill text (the four authoring skills, the phase and setup references).
- Goal 4, Core Feature 12, Success Metric 3 → Authoring reports, Model recommendations block.
- Goal 5 → invariants 5 and 7.
- Core Feature 13 → the guides and the glossary, changed in the step that changes their subject.

Deviations from the PRD: None.

## Absence Evidence

1. The Codex harness of the declaration and of the recommendation — command: `rg -n -i "codex" internal/config/authoring.go internal/config/authoring_recommendation.go`; result: no match; `internal/config/authoring.go:107` refuses every harness but `claude`.
2. The Codex agent files — command: `rg -n -e "\.codex/agents" -e "developer_instructions" skills internal --glob "*.go"`; result: no match.
3. The Model recommendations block — command: `rg -n -e "CheckRecommendations" -e "RecommendedAuthoring" -e "modelRecommendations" internal/cli/baseline_update.go`; result: no match; the command compares nothing with a recommendation today.
4. The harness of the phase commands — command: `rg -n -e "--harness" -e "\"harness\"" internal/cli/phase.go`; result: no match; `harnessSession` reads only `CLAUDE_CODE_SESSION_ID`.
5. The Codex limit line — command: `rg -n -i "usage limit for" internal/phaserecord`; result: no match.
6. The Codex agent record — command: `rg -n -i -e "custom agent" -e "gpt-6.1-terra" docs/references/model-selection.md`; result: lines 21, 39, 56 and 61, which name `gpt-6.1-terra` in the Recommended Profile table and the model lists; no line about a Codex agent file or an authoring role.

## ADR Alternatives

- ADR-0181: amended by ADR-0465 on the maintainer's decision 01a2532e-ea73; a profile whose Profile Deviation names the current snapshot stays quiet, as it decided.
- ADR-0371: the `--update` Skill Mode still previews and applies only the previewed digest; the block is one more thing it shows.
- ADR-0401: amended by ADR-0464 on the same decision. The design takes none of its rejected options: the Codex models are printed as a recommendation and never shipped as defaults, the section stays in Project Config, and an unapplied declaration warns. Its marker rule holds for the Codex files in the TOML form ADR-0464 fixes: a comment on the first line of the file, with the key `<key>.fallback` in a fallback file.
- ADR-0402: kept as it is. The Codex reading files exist only with a setting that step 1 proves clause by clause, no command and no written file, and that the Praetor's check confirms before step 2 generates them; an instruction is not a setting, which is the boundary it rejected. When none holds, Codex generates neither reading agent and the authors sweep themselves (the maintainer's decision 01a25356-2d1c).
- ADR-0405: not applicable — the Spec installs no user-level copy.
- ADR-0407: amended by ADR-0464 on the maintainer's decision 01a25342-e389. A fallback entry of the Phase Record may name `research` or `reader`, which are not Supervisor Phases; phase entries, prompt entries and `roundfix phase start` are unchanged. The design takes none of its rejected options: the record stays one place under Roundfix Home, written by the phase commands, and nothing is refused at a boundary.
- ADR-0408: not applicable — the Codex harness writes no Declared Skill Header, and the Claude header rule is unchanged.
- ADR-0410: not applicable — the status view reads phase entries, which are unchanged, and no fallback entry.
- ADR-0414: not applicable — no phase command marks a session boundary.
- ADR-0418: not applicable — a phase entry and the model `roundfix phase start` records in it are unchanged.
- ADR-0420: not applicable — the Spec reads and writes no corrections record.
- ADR-0425: `roundfix phase start` keeps the model the session passes, unchanged.
- ADR-0428: amended by ADR-0464 on the maintainer's decision 01a25342-e389, which gives the reading roles a fallback. Its rule, by Spec and by model, also covers `research` and the reader entry, in both harnesses, and in Codex `roundfix phase model` then names the fallback agent. The design takes none of its rejected options: the declared model is not tried again, a role whose model did not run out keeps it, and the Phase Record holds the fallback.
- ADR-0429: amended by ADR-0464 on the maintainer's decisions 01a25331-146c and 01a25342-e389. The two commands also take `research` and `reader`, read Codex's limit lines, compare names on letters and digits and, for Codex, print the agent to start. The design takes none of its rejected options: the rules stay in the two commands, `roundfix phase start` is unchanged, no model family is shipped, and the answer is one line and an exit code.
- ADR-0444: not applicable — this Spec writes no harness permission file, and a Codex agent file is not one; `roundfix permissions` keeps writing its Codex rules file, `.codex/rules/roundfix-flow.rules`, which invariant 6 leaves to it.
- ADR-0415: amended by ADR-0464. The Codex block is rendered from the table in `internal/config` and is never written; no check fails.
- ADR-0416: the block reuses its rows and its adopt command, compares only when a person runs the update, and adds no status and no command that re-pins.
- ADR-0427: amended by ADR-0464 on the maintainer's decisions 01a25331-146c and 01a25342-e389, which give every Codex role a fallback. For Codex the design takes the generated fallback subagent it rejected; for Claude nothing changes. Its trigger, a limit line as Claude Code writes it, also reads the line Codex writes. See Risks.
- ADR-0430: amended by ADR-0464 on the maintainer's decision 01a25356-2d1c: the Claude recommendation keeps its phase fallbacks and gains `haiku` at `medium` for `research` and `sonnet` at `low` for the reader entry.
- ADR-0431: the root instruction keeps its text; no root block and no Baseline clause is added.
- ADR-0441: the Claude research tools stay, the Codex block holds no tool list, and no tool list is compared.
- ADR-0462: the design names the entries and fallbacks a declaration lacks, as it decided, and takes none of its rejected options: no failing check, no written file, no silencing key and no difference of a declared block in the Update Check. Spec 0432 delivers it before this Spec's Run, through `requires`.
- ADR-0464: this Spec's decision; the design takes none of its rejected options.
- ADR-0465: this Spec's decision; the design takes none of its rejected options.

## Integration Points

- Codex reads `.codex/agents/*.toml` when a session starts; the generated file is the whole boundary. Roundfix starts no Codex process outside step 1's measurement.
- Claude Code: unchanged.

## Testing Approach

No new seam. Each change is asserted where its neighbour is:

- Declaration and recommendation: the table tests of `internal/config/authoring_test.go`, `authoring_fallback_test.go` and `authoring_recommendation_test.go`; `internal/docscontract/authoring_recommendation_test.go` holds the configuration guide's Codex block equal to the rendered one.
- Generator: `skills/authoring_test.go` and `skills/authoring_inspect_test.go`, in a temporary repository: the bytes of each file, a second run, a removed entry, an unmarked file, both harnesses together, and invariant 5 against today's Claude bytes.
- Phase commands: `internal/cli/phase_model_test.go`, `internal/cli/phase_fallback_test.go`, `internal/phaserecord/limit_test.go` and `internal/phaserecord/fallback_test.go`, with Codex's limit lines copied from `codex-rs/protocol/src/error.rs` at the version step 1 records, the line without a name read as shared, and a fallback entry of a reading role written, read back and applied to a later role of the same Spec.
- Block and reports: `internal/cli/baseline_update_test.go` and `internal/cli/authoring_models_test.go`, in fixture repositories: one profile and one authoring field differ, nothing differs, only Codex is declared, and Project Config has the same bytes after the run. A second run without the differences proves invariant 2 on `planDigest` and the exit code. The tests that compare the whole output of `roundfix baseline update` gain the block's line.
- Skill text: new assertions beside `skills/authoring_delegation_test.go` and `skills/roundfix_modes_test.go`.
- Step 1 has no Go seam for the measurement. A `docscontract` test asserts that the Codex agent record states each measured fact with the Codex version and the date.

`internal/cli/cli_test.go`, `skills/baseline_skill_contract_test.go`, `internal/cli/baseline_human_test.go` and `internal/cli/baseline_plan_test.go` hold no assertion on the changed text or output and keep every byte.

## Build Order

1. Codex agent characterization. On the installed Codex, in a scratch repository with files of the shape under Data Models, measure and record in `docs/references/model-selection.md`, with the commands, the Codex version and the date: (a) a session starts a project agent by its hyphenated `name` from a file whose first line is the marker comment; (b) the agent runs on the model and effort of its file, and a model passed at the start does not replace them; (c) with the candidate setting, a reading agent returns the content of a file of the checkout; (d) with it, the agent, told to run a command, to write a file and to start an agent, does none of them; (e) how the measurement was driven, `codex exec` or a session. When (a) or (b) fails, the step stops, records the decision it needs, and nothing else is built. When (c) and (d) do not hold together under any setting, the step records `none` and the build goes on without Codex reading agents. When they hold, the record names, for ADR-0402's two clauses, no command and no written file, the key that enforces each and the command that proved it, and the step ends without completing until the PRD's `## Decisions` holds the Praetor's check of that setting: the Supervisor sends the record to the Praetor and writes the answer there. A check that confirms lets step 2 generate the two reading agents; one that refuses records `none`.
2. The Codex harness, from the declaration to the phase commands (depends on: 1). API Contracts 1 to 3: the declaration and its validation, the fallback of the reading roles in both harnesses, the recommendation per harness, the generator, installation and removal, and the phase commands. With it: the configuration guide's Codex block, the equivalence of each role in the model reference document, the guides of the phase commands and of skill installation, the four glossary definitions and **Authoring Fallback**, and the Behavior Surface records of the changed commands.
3. The reports per harness and the block of `roundfix baseline update` (depends on: 2). API Contracts 4 and 5, the guides of the Baseline update, the Doctor Command and the Update Check, and the Behavior Surface records of the changed commands.
4. The skill text (depends on: 2, 3). The Codex route and the fallback of the reading roles in the four authoring skills and in the phase and setup references; the block in the `--update` Skill Mode, the Baseline reference and the Baseline skill; the version of each changed skill, the mirrors under `skills/`, and the skill coverage record.
5. QA gate (depends on: 1, 2, 3, 4).

## Risks & Considerations

- Step 1 decides the Codex reading agents; a failure of (a) or (b) stops the Spec, and a setting that holds stops it until the Praetor's check. A setting that takes the shell away may leave Codex's file-patching tool, so the record proves the two clauses apart. ADR-0402 rejected an instruction as the boundary: "the measurement shows the list is the boundary and the prompt is not". Codex documents that `sandbox_mode` in an agent file is not applied and that `shell_tool` can be turned off, and says nothing of how an agent reads without a shell. When no setting holds, Codex generates no reading agent, by the maintainer's decision 01a25356-2d1c.
- ADR-0427 rejected a generated fallback subagent for a reason that is a fact of Claude Code: "the model and effort passed at the start already override the file". In Codex the file wins and no starting value replaces it, so the design takes that option for Codex only. The maintainer decided the Codex fallbacks, not this route; the Supervisor confirms that the amendment needs no further answer.
- A Codex usage limit cannot be provoked in a test. Its lines come from Codex's source, where the name is the one Codex's server gives the limit, and the limits named `codex` and `gpt-reserve` print the line without a name. The name may differ from the model identifier in case and punctuation, which is why names are compared on letters and digits; a name the declared model does not contain stops the role as before.
- The names `Reader`, `AuthoringDeclarationDifferences` and `AuthoringDifference` come from the TechSpecs of Specs 0431 and 0432. The Tasks stage makes this Spec wait for both deliveries through `requires`, which also names Spec 0433, and reads the delivered names; ADR-0462 and the reader entry are cited here before either is delivered.
- Spec 0431 refuses a fallback under the reader entry and reports no missing reader entry. The maintainer's decision 01a25342-e389 changes the first, and invariant 4 names a missing reader entry in both harnesses.
- A repository that declares only Codex gets no Declared Skill Header. The reports count its authoring skills as covered by the Codex declaration and print no notice of an uncovered skill.

## Glossary

- changes: **Authoring Fallback**
- not a term: **model recommendations** — the heading of one block of `roundfix baseline update`, not a concept of the domain.

## Decisions

- A declared Codex fallback is a second generated agent, and the phase commands name the agent to start. See ADR-0464.
- The Claude recommendation gains the fallbacks of `research` and the reader entry, and Codex generates the reading agents only with a setting step 1 proves: the maintainer's decision 01a25356-2d1c.
- The generated fallback agent that ADR-0427 rejected is taken for Codex only: a Delegated Decision of 2026-12-07, phase techspec, recorded in the PRD's `## Decisions`.
- The phase commands take `--harness`; without it they answer for Claude in a Claude Code session, and otherwise for the only declared harness. `roundfix phase start` is unchanged.
- The reading roles ask for a fallback through the phase commands, with `--spec`; outside a Spec there is no fallback and the session reads the files itself.
- The measured Codex facts live in the model reference document, beside the equivalence of each role; no new document is created.
- ADR-0464 also amends ADR-0407, ADR-0428 and ADR-0429: the phase commands take the reading roles and read Codex's limit lines, names compare on letters and digits, and a fallback entry may name a reading role. It fixes the TOML marker and the `.fallback` key in its amendment of ADR-0401.
- A reading setting that holds waits for the Praetor's check, recorded in the PRD's `## Decisions`, before step 2 generates the two reading agents.
- Governed Paths: the sixteen files of the Tooling authority row. The grant also covers the profiles reference of the Roundfix skill, the brainstorming skill and four historically bounded test files; the work changes none of them, because the comparison adds nothing to `roundfix profiles check`, the brainstorming skill names no harness, and those tests pin none of the changed text.
