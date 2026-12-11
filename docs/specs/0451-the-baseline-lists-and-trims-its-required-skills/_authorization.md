---
status: proposed
granted: null
action: remove twenty-two skills from the required skills and the skill dispatch of seven Baseline modules, with the embedded files derived from them and the two files this repository receives from its own Baseline; name the command `roundfix baseline skills list` in the Roundfix skill; and add to the release workflow the step that publishes the Required Skills List as the asset `baseline-required-skills.json`
consuming: 0451-the-baseline-lists-and-trims-its-required-skills
paths:
  - .github/workflows/release.yml
  - internal/baseline/assets/modules/backend.json
  - internal/baseline/assets/modules/frontend.json
  - internal/baseline/assets/modules/go.json
  - internal/baseline/assets/modules/python.json
  - internal/baseline/assets/modules/rust.json
  - internal/baseline/assets/modules/tui-surface.json
  - internal/baseline/assets/modules/typescript.json
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/skill-dispatch.md
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/baseline.md
  - docs/agents/skill-dispatch.md
  - docs/agents/setup-context.json
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0451 (proposed)

Nothing is granted. This record is a proposal written with the PRD on 2026-12-11, and it grants no governed mutation and no delivery operation until the maintainer answers and the record becomes `approved` with a grant date.

The maintainer decided the scope of the Spec on 2026-12-11: the command, the schema and the release asset (DECISÃO DE MARCIO, ai-memory message `01a264e2`, with the contract relayed by the Praetor in `01a264e5`), and the twenty-two skills that leave the modules (DECISÃO DE MARCIO `01a264f0`, with the final list in `01a264f6`). Those decisions name no exact Governed Path and no operation, so they are not a grant.

## What the proposal asks

The five operations above, the fifteen paths above and the commands under `## Sanctioned regeneration`, and nothing else:

- the release workflow, which gains the step that writes the asset from the built binary;
- the seven Baseline modules that hold the twenty-two skills;
- the formatter golden of the skill dispatch guide and the profile digest pin that `make baseline-digests` rewrites from those modules;
- the Roundfix skill's `SKILL.md` pair, which must name the new command and whose version rises with the reference, and the reference that describes the Baseline Command;
- the two files of this repository that the Managed Refresh writes: its skill dispatch guide, which loses the entries of `bubbletea` and `golang-lint`, and the record of its Baseline.

## What is not measured yet

The paths were read from the patterns that make a path governed. They were not measured with `speccheck.GovernedPath` in a `go test -overlay` probe, as `docs/agents/specific-repository.md` requires, because the PRD was written without running tests. The TechSpec measures them over every file its Build Order names and every file the regeneration commands rewrite on a scratch copy, and corrects this list before the grant is asked. Three points are open until then:

- whether `make baseline-digests` rewrites a governed file besides the golden and the profile named above;
- whether a test is renamed or removed, which would add `docs/references/coverage-record.json` and its record command;
- the complete outputs of `make baseline-digests`, which the block below does not list.

Paths that are not Governed Paths are not bounded here: Go sources and tests, the user guide, the mirror of the Roundfix skill reference, `skills/testdata/owned-skill-versions.json`, `internal/baseline/module-versions.json`, the catalog snapshots and goldens under `internal/baseline/testdata/`, `docs/references/behavior-surfaces.json`, `docs/references/skill-coverage.json`, `.secondbrain-export`, `CONTEXT.md` and the decision records.

## Sanctioned regeneration

Proposed with the paths; nothing here is granted. Each command would write only its listed outputs.

```yaml
command: go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1
outputs:
  - internal/baseline/module-versions.json
  - internal/baseline/assets/modules/backend.json
  - internal/baseline/assets/modules/frontend.json
  - internal/baseline/assets/modules/go.json
  - internal/baseline/assets/modules/python.json
  - internal/baseline/assets/modules/rust.json
  - internal/baseline/assets/modules/tui-surface.json
  - internal/baseline/assets/modules/typescript.json
```

```yaml
command: make baseline-digests
```

```yaml
command: make skills-sync
outputs:
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/baseline.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/testdata/owned-skill-versions.json
```

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
  - docs/references/skill-coverage.json
```

```yaml
command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text
outputs:
  - docs/agents/skill-dispatch.md
  - docs/agents/setup-context.json
```

## Limits

No Setup Snapshot, Vendored Skill or entry of `skills-lock.json` changes: only the Catalog Skill Bump writes them, and the pin to the catalog's commit is a step of the release, outside this Spec. No installed skill is deleted, here or in an adopter. No Makefile, CI workflow other than the release workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, release, tag, `CHANGELOG.md` or version file changes. No Governed Path beyond the list above.
