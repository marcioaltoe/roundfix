---
spec: 0432-review-runs-on-sol-and-doctor-checks-the-model-declaration
prd: _prd.md
created: 2026-12-07
---

# Review leaves Luna and the Doctor Command checks the model declaration — Technical Spec

## Executive Summary

The Recommended Profile is one map in `internal/config/recommendations.go`, and the built-in profiles, the generated configuration, `roundfix profiles show`, the Update Check and `roundfix profiles check` already derive from it. The snapshot of 2026-12-08 is therefore a change of that map, of the Model Catalog and of the two Baseline analysis constants, plus the tests and documents that state the old values. The Doctor Command gains a comparison inside its existing `authoring-models` line and one new line, `claude-auto-compact`, which reads the user's Claude settings through the home directory Doctor already receives. No package, command, flag or configuration key is new. The trade-off accepted: Roundfix cannot know which Claude identifier a name such as `opus` resolves to on a machine, so the auto-compact check reads every settings entry of that model family and may name an entry Claude no longer uses; a warning that names the entry it read is preferred to a guess about versions. This Spec is delivered after Spec 0431, which changes the Recommended Authoring Declaration that the comparison reads.

## Project Constraints

- Identifier strategy: not applicable — the work adds no identifier, record or stored entity; it changes recommended values and two reports. Source: `docs/agents/spec-routing.md`.
- Authentication and HTTP: not applicable — both checks read local files and open no connection. Source: `docs/agents/specific-repository.md`.
- Active ADR obligations: applicable — ADR-0180, ADR-0181, ADR-0220, ADR-0235, ADR-0405, ADR-0415, ADR-0416, ADR-0430, ADR-0441, ADR-0069, ADR-0461 and ADR-0462 bind the snapshot and the two checks; each is related under ADR Alternatives. ADR-0217, ADR-0231, ADR-0238, ADR-0344, ADR-0386, ADR-0395, ADR-0401 and ADR-0444 do not apply: they bind Cursor selections, the Jev ceiling, the light tier, the profile proof, user skill copies older than the binary, the Delivery Queue, how a phase runs on its declared model and the permission file `roundfix permissions` writes, which this Spec does not change. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: the Roundfix skill, which is a plugin declaration, one historically bounded test file and the `chore` profile of this repository's Project Config; the grant also covers the `review` profile, which this Spec leaves unchanged. express maintainer authorization: granted 2026-12-07 in the maintainer's decision 01a252e5, quoted in the operative record. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0432-review-runs-on-sol-and-doctor-checks-the-model-declaration/_authorization.md`; bounded files: `.agents/skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/profiles.md`, `.agents/skills/roundfix/references/setup.md`, `skills/roundfix/SKILL.md`, `internal/cli/cli_test.go`, `.roundfixrc.yml`. Mutation allowlist: the bounded files above are the exact list for Governed Paths only; as the Spec routing guide states, "An ordinary path a Task changes without declaring it is not refused", so each tooling Task of this Spec also changes the ordinary paths its requirements name, which the Daemon records under `## Recorded paths`, and stops only before a Governed Path outside the grant.

## System Architecture

Three existing places change and one check is added.

- **Recommended Profile** (`internal/config/recommendations.go`): the snapshot constant and the selections of `recommendedProfilesByCategory`. `builtinProfiles()`, `Builtin()`, the profile commands and `CheckRecommendations` read it and hold no model name, so they need no edit.
- **Model Catalog** (`internal/agent/catalog.go`): two Codex entries are added and three descriptions change.
- **Baseline semantic analysis** (`internal/baselineacp/analyzer.go`): `PreferredModel` and `FallbackModel`.
- **Declaration comparison**: a pure function beside `RecommendedAuthoringDeclaration()` in `internal/config/authoring_recommendation.go`, read by `doctorAuthoringModelsResult` in `internal/cli/authoring_reports.go`.
- **`claude-auto-compact` check**: one new file in `internal/cli`, called by `runDoctorCommand` right after the `authoring-models` line. It reads `settings.json` in the Claude folder the user-skill report already resolves (ADR-0405): `$CLAUDE_HOME` when set, else `<home>/.claude`, where the home directory is `Loaded.HomeDir`.

The Baseline decision default in `internal/baseline/assets/decisions.json`, and the guidance generated from it under `docs/agents/`, keep their values, as the PRD's Non-Goals say.

## Implementation Design

### Interfaces

```go
// internal/config/recommendations.go
const ModelRecommendationSnapshotVersion = "2026-12-08"

// internal/config/authoring_recommendation.go
const RecommendedAutoCompactWindow = 300000

type AuthoringDifference struct {
	Phase       string // idea, prd, techspec, tasks, research
	Field       string // "", model, reasoning_effort, fallback
	Declared    string // "" when not declared
	Recommended string
}

func AuthoringDeclarationDifferences(declared AuthoringHarness) []AuthoringDifference
```

```go
// internal/cli/health.go
const HealthCheckClaudeAutoCompact = "claude-auto-compact"

// internal/cli/claude_auto_compact.go
func usedClaudeModels(config roundconfig.Config) []string
func claudeAutoCompactFindings(models []string, settings []byte) ([]string, error)
func doctorClaudeAutoCompactResult(loaded roundconfig.Loaded) (CheckResult, bool)
```

Invariants:

```text
1. No selection of the snapshot outside review names a model whose identifier
   contains "luna", and the review selections keep their 2026-11-17 values.
2. Every selection of the review profile has the runtime codex.
3. Every model the snapshot names is in the Model Catalog, and no identifier leaves it.
4. The comparison reads RecommendedAuthoringDeclaration(); no recommended authoring
   value is repeated in code or in a test.
5. The research tools list is never compared.
6. Neither check returns the status failed, and neither changes Doctor's exit code.
7. Doctor opens the Claude settings for reading only; that file and the Project
   Config hold the same bytes after the command.
8. A repository whose declaration equals the recommendation prints the
   authoring-models line it prints today, byte for byte.
```

Auto-compact matching rule, which settles the PRD's third open question:

```text
1. A used model is each model and fallback model of skills.authoring.claude and each
   claude selection, preferred or fallback, of every effective Agent Selection
   Profile. An empty name and the name default are skipped.
2. A used name and a settings key are compared after trimming, lowercasing and
   dropping one trailing bracketed suffix such as [1m].
3. A used name that begins claude- matches the key equal to it. Any other name
   matches the key equal to it and every key that begins claude-<name>-.
4. Each matched key whose entry holds autoCompactWindow gives one window, labelled
   with the key. When no matched key gives one, the top-level autoCompactWindow
   gives one, labelled with the used name. With neither, the name is not set.
5. A window passes when it is a JSON integer from 1 to 300000. A larger integer is
   above the recommendation. Any other value, "auto" included, is not a token count.
6. Items are unique by label and sorted by label.
```

### Data Models

No stored entity changes. The settings file is read as JSON with two keys and nothing else is interpreted:

```json
{ "autoCompactWindow": 200000,
  "modelSettings": { "claude-opus-5-5": { "autoCompactWindow": 300000 } } }
```

Codex entries of the Model Catalog, in order: `gpt-6.2-sol` (current Codex workhorse; built-in implementation default), `gpt-6.2-astra` (most capable), `gpt-6.1-sol` (previous generation; built-in review fallback), then the present entries in their present order. `gpt-6-luna` keeps "built-in review default".

### API Contracts

1. API Contract: the Recommended Profile snapshot. The date is `2026-12-08` and the selections are the table of the PRD's Core Feature 1. Each selection keeps one rationale line; the rationale of a changed selection names the latest Sol or the cheapest listed model that is not Luna. The `review` selections and their rationales keep their 2026-11-17 values; a follow-up Spec, planned after the maintainer chooses from the review measurement, changes them. The Baseline analysis selects `gpt-6.2-sol`, then `gpt-6.1-sol`, at the unchanged effort `xhigh`.
2. API Contract: the `authoring-models` difference warning. Compared only when the repository declares `skills.authoring.claude`. Items follow the order idea, prd, techspec, tasks, research and, inside a phase, model, reasoning effort, fallback:
   - `<phase>.model <declared>, recommended <recommended>`
   - `<phase>.reasoning_effort <declared>, recommended <recommended>`
   - `<phase>.fallback <model>/<effort>, recommended <model>/<effort>`, with `not declared` or `none` where one side has no fallback
   - `<phase> not declared, recommended <model>/<effort>`, the only item of a phase the declaration leaves out

   Model names compare without regard to case. The fallback is compared for the four Authoring Phases and never for `research`. With at least one item the status is `warn`, the detail is `claude: <items joined by "; ">`, and the next action is `set skills.authoring in .roundfixrc.yml to the recommended values, then run roundfix skills install --target project`. When the line already reports that the installed files do not match the declaration, that text stays first and `; claude: <items>` follows it; when the research entry declares no tools, today's suffix follows the items. In both cases the next action is the one above.
3. API Contract: the `claude-auto-compact` line. Printed only when at least one Claude model is used.
   - `ok`, detail `<n> models at or under 300000` (`1 model` for one), where `<n>` counts the used names.
   - `warn`, detail of items `<label> not set`, `<label> <value>, recommended 300000 or less` and `<label> <value> is not a token count`, joined by `"; "`; next action `run /autocompact 300k in Claude on each model named`. A value that is not an integer is printed as its JSON text.
   - An absent file gives every used name the item `not set`.
   - `warn`, detail `<settings path> cannot be read: <reason>`, when the file exists and cannot be read or parsed; next action `repair the file, then run roundfix doctor again`.
   - `skipped`, detail `the home directory is unknown`, when Doctor has no home directory.

### Surface Transcripts

1. Surface Transcript: `roundfix profiles show` in a new Git repository with no Project Config, under a home directory with no Roundfix configuration. The `review` block is the last one; only its snapshot date changes.

   ```transcript
   $ roundfix profiles show
   stdout:
   ...
   Category: review
   Profile source: built-in
   Profile inherited from: —
   Preferred Selection: codex / gpt-6-luna / max
   Fallback Chain:
     1. codex / gpt-6.1-sol / high
   Recommendation status: current
   Recommended profile (snapshot 2026-12-08):
     1. preferred codex / gpt-6-luna / max
        rationale: The current fast Codex model handles bounded work at its highest supported effort.
     2. fallback codex / gpt-6.1-sol / high
        rationale: Stays on Codex, because every review selection must use the pre-PR review provider's runtime.
   stderr:
   exit: 0
   ```

2. Surface Transcript: `roundfix doctor` in a new Git repository with no `origin` remote. Its Project Config holds the Recommended Authoring Declaration with the `prd` reasoning effort changed to another valid value, and `roundfix skills install --target project` ran once. `CLAUDE_HOME` is unset, and the home directory holds `.claude/settings.json` with a top-level `autoCompactWindow` of 200000 and a `modelSettings` entry `claude-opus-5-5` whose `autoCompactWindow` is 500000. Measured on Roundfix 0.155.3: in this fixture the missing remote fails Doctor, so the exit code is 1 without the two warnings too, and the `authoring-models` line already reports skill folders that are not linked.

   ```transcript
   $ roundfix doctor
   stdout:
   ...
   authoring-models: warn (the installed files do not match the Authoring Model Declaration: <problems>; claude: prd.reasoning_effort <declared>, recommended <recommended>; next: set skills.authoring in .roundfixrc.yml to the recommended values, then run roundfix skills install --target project)
   claude-auto-compact: warn (claude-opus-5-5 500000, recommended 300000 or less; next: run /autocompact 300k in Claude on each model named)
   ...
   stderr:
   exit: 1
   ```

## Coverage Map

- Goal 1, Story 1, Core Features 1 and 2, Success Metric 1 → Recommended Profile snapshot.
- Core Feature 3 → Model Catalog.
- Core Feature 4 → Baseline semantic analysis constants.
- Goal 2, Story 2, Core Feature 5 → Recommended Profile snapshot, whose readers derive from it, and the documents of Build Order steps 1 and 4.
- Goal 3, Story 3, Core Features 6 and 7, Success Metric 2 → declaration comparison and the `authoring-models` line.
- Goal 4, Story 4, Core Feature 8, Success Metric 3 → `claude-auto-compact` check.
- Goal 5, Core Feature 9 → invariants 6 and 7, held by both checks.
- Core Feature 10 → Build Order step 4.

Deviations from the PRD: None.

## Absence Evidence

1. Declaration comparison (`AuthoringDeclarationDifferences`, `AuthoringDifference`) — command: `rg -n "AuthoringDeclarationDifferences|AuthoringDifference|differs from the Recommended Authoring" internal skills cmd`; result: no match; `doctorAuthoringModelsResult` reports only installed files that do not match, a missing declaration and missing research tools.
2. `claude-auto-compact` check and its settings reader — command: `rg -n -i "autoCompact|modelSettings|claude-auto-compact|ClaudeAutoCompact" --glob "*.go" .`; result: no match; `rg -n "settings\.json" --glob "*.go" --glob "!*_test.go" .` finds only `internal/flowpermissions/plan.go:94`, which names the project's `.claude/settings.json` as a path.
3. `RecommendedAutoCompactWindow` — command: `rg -n -i "RecommendedAutoCompactWindow|Recommended Auto-Compact Window" --glob "!docs/specs/**" --glob "!docs/adr/046*" .`; result: no match.
4. Model Catalog entries `gpt-6.2-sol` and `gpt-6.2-astra` — command: `rg -n "gpt-6\.2" --glob "!docs/specs/**" --glob "!docs/adr/**" .`; result: no match.

## ADR Alternatives

- ADR-0180: the design keeps one dated snapshot that every built-in selection derives from and takes none of the separate places that record retired. ADR-0461 amends it so that the `review` selection is the one the maintainer chooses from the review measurement, carried by a later snapshot; this Spec leaves it unchanged. The maintainer decided that on 2026-12-07, in the first and fourth dated lines of the PRD's Decisions.
- ADR-0181: the comparison runs only in `roundfix doctor`, which a person runs, and never in the Update Check.
- ADR-0401: not applicable — how an Authoring Phase runs on its declared model does not change; Doctor only reports a difference and writes nothing.
- ADR-0416: the Update Check keeps naming each configured profile that differs, now from the snapshot of 2026-12-08; no report is added to it.
- ADR-0430: the fallback of each of the four Authoring Phases, which that record added, is compared.
- ADR-0441: the research tools that record gives are never compared.
- ADR-0217: not applicable — no Cursor selection changes.
- ADR-0231: not applicable — the Jev ceiling is not read or changed.
- ADR-0238: not applicable — the light tier's selection is not part of the snapshot change.
- ADR-0344: not applicable — the profile proof is used by QA as it is and not changed.
- ADR-0386: not applicable — user skill copies are reported as before.
- ADR-0395: not applicable — the Delivery Queue is not changed.
- ADR-0405: the auto-compact check reads the Claude folder that record resolves for user skill copies, `$CLAUDE_HOME` before `~/.claude`.
- ADR-0444: not applicable — it covers only the permission file `roundfix permissions` writes; Doctor reads the user's settings and writes no file.
- ADR-0220: both checks warn and never fail, so the design stays on the side that record chose.
- ADR-0235: every selection stays on the `codex` or the `claude` runtime; the routed provider that record refused is not used.
- ADR-0415: the comparison reads the recommendation from `RecommendedAuthoringDeclaration()` and takes none of the rejected sources, does not fail, writes no block and leaves the research tools out. ADR-0462 amends it to report a declaration that differs; the maintainer decided that on 2026-12-07, in the second dated line of the PRD's Decisions.
- ADR-0069: the analysis stays read-only and supervised; only its two selections change, as ADR-0461 amends.
- ADR-0461: the design takes none of its rejected options: no Astra, no `review` selection fixed before the measurement, no wait for the measurement, no Claude fallback for `review`, no Luna for `chore`.
- ADR-0462: the design takes none of its rejected options: no failing check, no write, no comparison of research tools, no report in the Update Check, no silencing key.

## Integration Points

- The user's Claude settings, `settings.json` in `$CLAUDE_HOME`, else in `<home>/.claude`: one read, no write, no other Claude file. ADR-0444 covers only the permission file `roundfix permissions` writes, so this read does not contradict it. No network or ACP Runtime call is added.

## Testing Approach

No new seam. Every test attaches where tests of the same kind already do.

- `internal/config`: `recommended_profile_test.go` pins the new snapshot and asserts invariants 1 to 3. A table test of `AuthoringDeclarationDifferences` starts from `RecommendedAuthoringDeclaration()` and changes one field per case: equal, a missing phase, a missing fallback, another tools list.
- `internal/agent` and `internal/baselineacp`: the catalog tests gain the two entries; the analyzer tests follow the constants.
- `internal/cli`: Doctor tests run `runCLI(t, []string{"doctor"}, ...)` over `withCLIWorkspace(t)` and `configureAuthoringDoctorFixture(t)`, as `authoring_recommendation_test.go` does. They write the fixture home's `.claude/settings.json` and assert the whole line, the unchanged exit code and, with the existing snapshot helpers, that home and repository keep every byte. `claudeAutoCompactFindings` gets a table test per line of the matching rule. `cli_test.go` changes its three pins of `gpt-6.1-sol` as a recommended value and, with `doctor_test.go` and `doctor_characterization_test.go`, its assertions that count four distinct built-in tuples, which become five because the `review` fallback `gpt-6.1-sol / high` no longer equals the `implementation` preferred tuple. `internal/config`'s repository-profile test stops requiring every repository profile to equal the Recommended Profile: it asserts `chore` against the recommendation, `review` against its 2026-11-17 selections and every other profile against its Delivery Base tuples, until the follow-up Spec on `review` restores universal adoption.
- A test that uses a model name as fixture data, and not as the recommendation, keeps it.
- `internal/docscontract` holds the model reference and the public guides to the snapshot constant and the catalog, so step 1 changes them together.
- QA runs both Surface Transcripts, proves the three Success Metrics, and runs `roundfix profiles validate` in a repository without configured profiles to prove that the Codex adapter accepts `codex / gpt-6.2-sol / high`.

## Build Order

1. Model Catalog and Baseline analysis constants (task_01), then the Recommended Profile snapshot of 2026-12-08 (task_06): `recommendations.go` (date, selections, rationales), the tests that pin the recommendation, `docs/references/model-selection.md` (date, table, rationale, the rate figures of [references/sources.md](references/sources.md), the earlier snapshot moved under the history), the user guides that state a recommended selection or list the catalog (`configuration.md`, `usage.md`), and the Roundfix skill's `references/profiles.md` in both copies with one version change in both `SKILL.md` files and `skills/testdata/owned-skill-versions.json` regenerated, because the public-documentation contract test reads the snapshot from the skill, with `docs/references/behavior-surfaces.json` re-recorded. The step also sets this repository's `chore` profile, and the header comment lines that describe it, to the snapshot. The `review` selection, in the Recommended Profile and in this repository's `review` profile, stays unchanged; a follow-up Spec, planned after the maintainer chooses from the review measurement, changes it.
2. Declaration comparison: `AuthoringDeclarationDifferences`, the `authoring-models` warning of API Contract 2 and its tests (depends on: none; it shares no file with 1).
3. `claude-auto-compact` check: `RecommendedAutoCompactWindow`, the check of API Contract 3 with the matching rule, its place in `runDoctorCommand` and its tests (depends on: 2). The test of Surface Transcript 2 is its own Task (task_07), after the check.
4. Documents of the two checks and the skill: the Doctor guide `docs/user-guide/commands/doctor.md`, the Roundfix skill's `references/setup.md` in the source under `skills/roundfix/` and in the installed copy under `.agents/skills/roundfix/`, one version change in both `SKILL.md` files with `skills/testdata/owned-skill-versions.json` regenerated, the three glossary entries of `CONTEXT.md`, and `docs/references/behavior-surfaces.json` re-recorded (depends on: 1, 2, 3).
5. QA gate (depends on: 1, 2, 3, 4).

## Risks & Considerations

- **Spec 0431 lands first.** It changes `skills/authoring.go`, `internal/config/authoring*.go` and the Recommended Authoring Declaration. Steps 2 and 3 edit `authoring_recommendation.go` on top of it, and invariant 4 keeps them correct whatever values it ships. The second Surface Transcript uses placeholders for the same reason.
- **The Codex adapter must accept `gpt-6.2-sol`.** The Model Catalog only lists a name; the Exact Agent Selection Proof decides, and QA proves it before the release.
- **Stale settings entries.** A name such as `fable` matches every `claude-fable-*` entry, so an entry of a model Claude no longer runs is named when its window is above 300000, and a newer model with no entry is not noticed while an older entry of the family exists.
- **Authorization.** The operative record of 2026-12-07 grants the six Governed Paths. In `.roundfixrc.yml` only `chore` changes, and the Update Check keeps naming this repository's other profiles.
- **Review stays on Luna.** Until the follow-up Spec ships, `review` runs on `gpt-6-luna` at `max`; nothing in this Spec waits for the maintainer's choice.
- **Step 1 is wide but mechanical.** About forty test and fixture files hold the old names; only the pins of the recommendation change. Dated measurement records, earlier ADRs and the history of the model reference keep the names they recorded.

## Glossary

None.

## Decisions

- Delegated Decision of 2026-12-07: Which model is the second selection of the Baseline semantic analysis?
- The `review` selection is not changed here: the maintainer's decision 01a252e5 leaves it to the review measurement, and a follow-up Spec changes it after the maintainer's choice.
- The auto-compact matching rule above settles the PRD's third open question, inside the rule the Supervisor's brief gave: a name without a version matches the key equal to it and the Claude identifiers of its family.
- Every entry of a family is read, and not only the newest: choosing the newest would parse version numbers to guess what Claude resolves.
- Differences are added to a line that already reports installed files, and never hidden by it, because the PRD's Core Feature 6 holds for every declared repository.
- The check sits in `internal/cli` and the constant beside the Recommended Authoring Declaration; no package is new.
- The help text of `roundfix doctor` does not change: it does not describe the `authoring-models` line today.
- The warning names `reasoning_effort`, the key a maintainer edits.
- No ADR is added in this phase. See ADR-0461 and ADR-0462.
