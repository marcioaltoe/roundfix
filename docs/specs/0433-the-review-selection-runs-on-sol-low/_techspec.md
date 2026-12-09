---
spec: 0433-the-review-selection-runs-on-sol-low
prd: _prd.md
created: 2026-12-07
---

# The review selection runs on Sol at low effort — Technical Spec

## Executive Summary

The `review` selection is one entry of the Recommended Profile map in `internal/config/recommendations.go`, and the built-in profiles, the generated configuration, `roundfix profiles show`, the Update Check and `roundfix profiles check` already derive from that map. The snapshot of 2026-12-09 is therefore a change of that entry, of its rationale line and of two Model Catalog descriptions, plus the tests and documents that state the old `review` values and this repository's own `review` profile. No package, command, flag or configuration key is new, and no reader of the map changes. The trade-off accepted: code, tests, the model reference, the guides, the skill reference and the Project Config change in one Task, because the documentation contract tests hold the documents to the snapshot constant, so a split would leave the tree failing between two Tasks. This Spec is delivered after Spec 0432: every value called current here is the value Spec 0432 leaves, and [references/sources.md](references/sources.md) lists where each one is stated.

## Project Constraints

- Identifier strategy: not applicable — the work adds no identifier, record or stored entity; it changes one recommended selection and the places that state it. Source: `docs/agents/spec-routing.md`.
- Authentication and HTTP: not applicable — the change opens no connection. Source: `docs/agents/specific-repository.md`.
- Active ADR obligations: applicable — ADR-0180, ADR-0235, ADR-0416, ADR-0461 and ADR-0463 bind the snapshot; each is related under ADR Alternatives. ADR-0069, ADR-0181, ADR-0217, ADR-0231 and ADR-0238 do not apply: they bind the Baseline semantic analysis, where a configuration is compared with the recommendation, Cursor selections, the Jev ceiling and the light tier, which this Spec does not change. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — protected tooling mutation proposed: the Roundfix skill, which is a plugin declaration, and the `review` profile of this repository's Project Config. express maintainer authorization: granted 2026-12-07 in the maintainer's decisions 01a252e5 and 01a2531d, quoted in the operative record. Source: `docs/agents/agent-instructions.md`; Spec-contained authorization record: `docs/specs/0433-the-review-selection-runs-on-sol-low/_authorization.md`; bounded files: `.roundfixrc.yml`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/profiles.md`. Mutation allowlist: the bounded files above are the exact list for Governed Paths only; as the Spec routing guide states, "An ordinary path a Task changes without declaring it is not refused", so each tooling Task of this Spec also changes the ordinary paths its requirements name, which the Daemon records under `## Recorded paths`, and stops only before a Governed Path outside the grant.

## System Architecture

Two existing places change in code, and nothing is added.

- **Recommended Profile** (`internal/config/recommendations.go`): the snapshot constant, and the preferred selection and its rationale in the `review` entry of `recommendedProfilesByCategory`. `builtinProfiles()`, `Builtin()`, the profile commands and `CheckRecommendations` read the map and hold no model name, so they need no edit.
- **Model Catalog** (`internal/agent/catalog.go`): two descriptions.

The rest states what those two say: the pinned tests, `docs/references/model-selection.md`, the configuration and usage guides, the Roundfix skill's profile reference with its version record, the Behavior Surface record and the `review` profile of `.roundfixrc.yml`.

`internal/cli/cli_test.go` holds no pin of the `review` selection and reads the snapshot date from the constant, so it is not changed and is not among the bounded files.

## Implementation Design

### Interfaces

```go
// internal/config/recommendations.go
const ModelRecommendationSnapshotVersion = "2026-12-09"

// recommendedProfilesByCategory[CategoryReview]
//   preferred: {Runtime: "codex", Model: "gpt-6.2-sol", ReasoningEffort: "low"}
//   fallback:  {Runtime: "codex", Model: "gpt-6.1-sol", ReasoningEffort: "high"}
```

Rationale lines of the `review` entry, in order:

```text
1. The latest Sol at low effort found the most real defects in the review measurement of 2026-12-07.
2. Stays on Codex, because every review selection must use the pre-PR review provider's runtime.
```

The second line keeps its bytes. A rationale constant that no entry reads after the change is removed.

Invariants:

```text
1. The review entry is codex / gpt-6.2-sol / low, then codex / gpt-6.1-sol / high.
2. No selection of the snapshot names a model whose identifier contains "luna".
3. Every selection of the review profile has the runtime codex.
4. Every category other than review keeps the selections and the rationale
   lines of the snapshot of 2026-12-08.
5. Every model the snapshot names is in the Model Catalog, and no identifier
   leaves the catalog or changes its place in it.
6. internal/cli/cli_test.go keeps every byte.
7. In .roundfixrc.yml only the review profile and the comment lines that
   describe it change.
```

### Data Models

No stored entity changes. Two Model Catalog descriptions change, and the order of the catalog does not:

| Model | Description today | Description after |
| --- | --- | --- |
| `gpt-6.2-sol` | `current Codex workhorse; built-in implementation default` | `current Codex workhorse; built-in implementation and review default` |
| `gpt-6-luna` | `fast and affordable; built-in review default` | `fast and affordable` |

`gpt-6.1-sol` keeps `previous generation; built-in review fallback`.

The `review` profile of `.roundfixrc.yml` after the change:

```yaml
review:
  preferred:
    runtime: codex
    model: gpt-6.2-sol
    reasoning_effort: low
  fallbacks:
    - runtime: codex
      model: gpt-6.1-sol
      reasoning_effort: high
```

### API Contracts

1. API Contract: the Recommended Profile snapshot. The date is `2026-12-09`. The `review` entry has the selections of invariant 1 and the two rationale lines above. Every other entry is the entry of the snapshot of 2026-12-08, byte for byte. A configured `review` profile that differs from the entry is reported as `differs` by `roundfix profiles check` and named by the Update Check, through code this Spec does not change.

### Surface Transcripts

1. Surface Transcript: `roundfix profiles show` in a new Git repository with no Project Config, under a home directory with no Roundfix configuration. The `review` block is the last one.

   ```transcript
   $ roundfix profiles show
   stdout:
   ...
   Category: review
   Profile source: built-in
   Profile inherited from: —
   Preferred Selection: codex / gpt-6.2-sol / low
   Fallback Chain:
     1. codex / gpt-6.1-sol / high
   Recommendation status: current
   Recommended profile (snapshot 2026-12-09):
     1. preferred codex / gpt-6.2-sol / low
        rationale: The latest Sol at low effort found the most real defects in the review measurement of 2026-12-07.
     2. fallback codex / gpt-6.1-sol / high
        rationale: Stays on Codex, because every review selection must use the pre-PR review provider's runtime.
   stderr:
   exit: 0
   ```

   Every line but the four that name the selection, the date and the first rationale was copied from a run of Roundfix 0.155.3 in that fixture.

## Coverage Map

- Goal 1, Story 1, Core Features 1 and 2, Success Metric 1 → Recommended Profile snapshot, invariants 1 to 3.
- Core Feature 3 → the first rationale line of the `review` entry.
- Core Feature 4 → Model Catalog descriptions.
- Goal 2, Core Feature 5 → Recommended Profile snapshot, whose readers derive from it, and the documents of Build Order step 1.
- Goal 3, Core Feature 6, Success Metric 3 → the `review` profile of `.roundfixrc.yml`, invariant 7.
- Goal 4, Story 2, Core Feature 7, Success Metric 2 → API Contract 1, through `CheckRecommendations` as it is.

Deviations from the PRD: None.

## Absence Evidence

None. No component is new: the Spec changes values in the Recommended Profile map and in the Model Catalog, and the documents and tests that state them.

## ADR Alternatives

- ADR-0180: the design keeps one dated snapshot that every built-in selection derives from and takes none of the separate places that record retired. Its sentence that `review` leads with a cheaper model than `general` was already amended by ADR-0461.
- ADR-0235: both `review` selections stay on the `codex` runtime; the routed provider that record refused is not used.
- ADR-0416: the Update Check keeps naming each configured profile that differs, now from the snapshot of 2026-12-09; no report is added to it.
- ADR-0461: the design takes none of its rejected options: no Astra, no Claude fallback for `review`, no Luna. It is the later snapshot that record announces, and ADR-0463 amends the sentence that kept `review` on its 2026-11-17 values. The maintainer decided that on 2026-12-07, in the second dated line of the PRD's Decisions.
- ADR-0463: the design takes none of its rejected options: no Terra, no fallback on another runtime or model family, no Luna.
- ADR-0069: not applicable — the two selections of the Baseline semantic analysis keep the values of the snapshot of 2026-12-08.
- ADR-0181: not applicable — no comparison is added or moved; the Update Check and `roundfix profiles check` compare where they compare today.
- ADR-0217: not applicable — no Cursor selection changes.
- ADR-0231: not applicable — the Jev ceiling is not read or changed.
- ADR-0238: not applicable — the light tier's selection is not part of the snapshot change.

## Integration Points

None. No network call, ACP Runtime call or file outside the repository is added. The Codex runtime must accept `gpt-6.2-sol` at `low`; QA proves it with the existing profile proof.

## Testing Approach

No new seam and no new test. Each test below already exists when this Spec runs, and its expected values change.

- `internal/config/recommended_profile_test.go`: the snapshot literal and the `review` row follow invariant 1. `TestRecommendedProfileRecommendsNoLuna`, which Spec 0432 adds, stops excepting `review` and asserts invariant 2 for every category; it keeps asserting, for the categories other than `review`, the values it asserts today. The existing test that holds `review` to the Codex runtime covers invariant 3.
- `internal/agent/agent_test.go`: the description pins follow the Data Models table.
- `internal/cli/profiles_show_recommended_test.go`: `TestProfilesShowPrintsTheReviewBlockOfTheSnapshot`, which Spec 0432 adds, asserts Surface Transcript 1 line by line with its exit code.
- `internal/docscontract`: the model reference and public guide tests read the snapshot constant and the map, so they pass only when the documents of step 1 state the new values; the Behavior Surface record is re-recorded with the existing `-record-skill-coverage` step.
- `./skills`: `TestEveryOwnedSkillVersionIsRecorded` after one version raise of the Roundfix skill, recorded with the existing `-record-skill-versions` step.
- A test that uses `gpt-6-luna` as fixture data under an explicit configuration, such as the review model change tests and the Update Check tests, keeps it.
- QA runs Surface Transcript 1, proves the three Success Metrics, and runs `roundfix profiles validate` in a repository without configured profiles to prove that the Codex adapter accepts `codex / gpt-6.2-sol / low`.

## Build Order

1. Recommended Profile snapshot of 2026-12-09: `recommendations.go` (date, the preferred `review` selection, its rationale); the two Model Catalog descriptions; the tests of the Testing Approach; `docs/references/model-selection.md` (date lines, the `review` row, the rationale with the summary table of [references/review-measurement.md](references/review-measurement.md) and its limits, the snapshot of 2026-12-08 moved under the history heading); the `review` line, the YAML example where it shows the `review` recommendation, the catalog descriptions and the snapshot date of `docs/user-guide/configuration.md` and `docs/user-guide/usage.md`; the same four in the Roundfix skill's `references/profiles.md`, edited under `.agents/skills/roundfix/` and synced to `skills/roundfix/` with `make skills-sync`, with one version raise in both `SKILL.md` files, `skills/testdata/owned-skill-versions.json` regenerated and `docs/references/behavior-surfaces.json` re-recorded; and the `review` profile of `.roundfixrc.yml` with the header comment lines that describe it.
2. QA gate (depends on: 1).

The Task Graph declares `requires: [0432-review-runs-on-sol-and-doctor-checks-the-model-declaration]`.

## Risks & Considerations

- **Spec 0432 lands first.** It writes the snapshot of 2026-12-08, adds `gpt-6.2-sol` to the Model Catalog and adds the two tests this Spec changes. The Task reads the values Spec 0432 left before it edits; the line numbers in [references/sources.md](references/sources.md) are of the state before Spec 0432.
- **The Codex adapter must accept `gpt-6.2-sol` at `low`.** The measurement ran that selection on the Codex runtime, and QA proves it again with `roundfix profiles validate` before a release.
- **This repository's reviews change at the merge.** From then on its pre-PR review runs on Sol at `low`: about four times the credits of Terra and about half of the findings as noise, as the measurement records. A Run already reviewing keeps the profile its checkout holds.
- **Adopters see nothing until a release.** The Update Check compares with the snapshot of the installed binary; the release point is the Supervisor's choice and is not part of this Spec.
- **Authorization.** The operative record must list the four bounded files and the three regenerations Spec 0432's record names for the skill: `make skills-sync`, `-record-skill-versions` and `-record-skill-coverage`, with their outputs `skills/roundfix/references/profiles.md`, both `SKILL.md` files, `skills/testdata/owned-skill-versions.json` and `docs/references/behavior-surfaces.json`.
- **Dated records keep their names.** The measurement reference, earlier ADRs and the history of the model reference keep `gpt-6-luna` where they recorded it.

## Glossary

None.

## Decisions

- One implementation Task: the documentation contract tests bind the documents to the constant, and the Project Config change is too small to earn a Task of its own.
- The rationale line names the measurement and its date and carries no figure. ADR-0180: "The recommendation carries a rationale and a date, not a benchmark figure."
- `gpt-6-luna` loses "built-in review default" and gains no other label; `gpt-6.2-sol` carries both defaults in one description.
- `TestRecommendedProfileRecommendsNoLuna` keeps its name and widens to every category, instead of a second test with the same loop.
- The snapshot date is 2026-12-09, the day after the snapshot of Spec 0432, from the Supervisor's brief.
- ADR-0463 records the choice and amends ADR-0461. See ADR-0463.
