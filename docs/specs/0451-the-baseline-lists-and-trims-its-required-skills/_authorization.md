---
status: approved
granted: 2026-12-11
action: remove twenty-two skills from the required skills and the skill dispatch of seven Baseline modules, with the embedded files derived from them, the two files this repository receives from its own Baseline and the coverage record that follows two renamed tests; name the command `roundfix baseline skills list` in the Roundfix skill; and add to the release workflow the step that publishes the Required Skills List as the asset `baseline-required-skills.json`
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
  - docs/references/coverage-record.json
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0451

Granted on 2026-12-11 13:05 BRT by the maintainer's express authorization, DECISÃO DE MARCIO in ai-memory message `01a265da-211a-7353-9adb-54aa27b33e24`, answering request `01a26599-9dbb-7be0-b53e-693ffafd1161`, relayed by the Praetor. The answer, verbatim: "Autorizar as duas (Recomendado)". It grants the paths and operations above and the commands under `## Sanctioned regeneration`, on derived files only. It grants no release and no tag. A path outside this list needs a new decision.

## What the proposal asks

The five operations above, the sixteen paths above and the seven commands under `## Sanctioned regeneration`, and nothing else:

- the release workflow, which gains the step `Stage the Required Skills List` between the build and the comparison of the published packages;
- the seven Baseline modules that hold the twenty-two skills;
- the formatter golden of the skill dispatch guide and the profile digest pin, which `make baseline-digests` rewrites from those modules;
- the Roundfix skill's `SKILL.md` pair, whose version rises with the reference, and the reference that describes the Baseline Command, which must name the new command;
- the two files of this repository that the Managed Refresh writes: its skill dispatch guide, which loses the entries of `bubbletea` and `golang-lint`, and the record of its Baseline;
- the coverage record, because the two tests whose names say that the `backend` module takes seven Inngest skills are renamed. This is the one path the TechSpec added. If it is left out of the grant, the two tests keep their names and nothing else changes.

## How the paths were measured

Each path the TechSpec's Build Order names, and each file a regeneration command writes, was classified by reading every rule of `internal/speccheck/governed.go` at commit `ca1081de`:

- `.github/workflows/release.yml`: the build-tool rule, which matches `.github/workflows/`.
- The seven modules, the formatter golden and the profile: the code-generator rule, which matches everything under `internal/baseline/assets/`.
- `.agents/skills/roundfix/SKILL.md` and `.agents/skills/roundfix/references/baseline.md`: the plugin rule, which matches everything under `.agents/skills/`. `skills/roundfix/SKILL.md`: the same rule, which under `skills/<name>/` matches only `SKILL.md` and `agents/`.
- `docs/agents/skill-dispatch.md`, `docs/agents/setup-context.json` and `docs/references/coverage-record.json`: the set of exact paths.

Read as not governed, and so not bounded here: every new or edited Go source and test of the Build Order, among them `internal/cli/baseline_skills_list.go`, `internal/cli/baseline_profile.go`, `internal/cli/cli.go`, `internal/baseline/required_skills_list.go` and the tests under `internal/verifyselect`; `skills/roundfix/references/baseline.md`; `skills/testdata/owned-skill-versions.json`; `internal/baseline/module-versions.json`; everything under `internal/baseline/testdata/`; `docs/references/behavior-surfaces.json` and `docs/references/skill-coverage.json`; `docs/user-guide/commands/baseline.md`; `CONTEXT.md`; the decision records; `.secondbrain-export`.

Six tests of `internal/cli` are in the set of exact paths: `baseline_documentation_contract_test.go`, `baseline_human_test.go`, `baseline_plan_test.go`, `baseline_release_gate_test.go`, `cli_test.go` and `releaseplan_documentation_contract_test.go`. The design edits none of them. A search found nothing in them that pins the old usage error, a skill that leaves, a catalog digest, a module version or a count of required skills, and the TechSpec's invariant 9 keeps the new command out of the fenced examples that `baseline_documentation_contract_test.go` parses.

## Measured before the ask

Run on 2026-12-11 at `ce16b100`: the `speccheck.GovernedPath` probe under `go test -overlay` returned true for all sixteen paths; `make baseline-digests` on a scratch copy with the seven modules trimmed changed no Governed Path outside the list and left the Setup Snapshots and `source-baselines` unchanged; the Managed Refresh wrote only `docs/agents/skill-dispatch.md` and `docs/agents/setup-context.json`. `make skills-sync`, the two skill records and the coverage record command were not run.

## Sanctioned regeneration

Granted with the paths. Each command would write only its listed outputs. The Build Order runs them in this order: in the step that adds the command, the third, fourth and fifth; in the step that trims the modules, the first, second, sixth and seventh; in the step that writes the documents of the cut, the fifth again.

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
outputs:
  - internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/skill-dispatch.md
  - internal/baseline/assets/profiles/standard-typescript-monorepo.json
  - internal/baseline/testdata/catalog.normalized.json
  - internal/baseline/testdata/catalog.digest
  - internal/baseline/testdata/catalog.diagnostics.golden.json
  - internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json
  - internal/baseline/testdata/plan-characterization/clean-adoption.golden.json
  - internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json
  - internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json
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
```

```yaml
command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text
outputs:
  - docs/agents/skill-dispatch.md
  - docs/agents/setup-context.json
```

```yaml
command: go test ./internal/spec -run '^TestCoverageEquivalence$' -update-coverage-record -count=1
outputs:
  - docs/references/coverage-record.json
```

Two corrections against the first proposal: the skill coverage command writes only `docs/references/behavior-surfaces.json`, and `docs/references/skill-coverage.json` is edited by hand; and the coverage record command is new. That command rewrites the whole record for its three platforms and also adds every test the record does not hold yet, so its diff is wider than the two renamed names.

## Merge order

Specs 0436, 0440 and 0448 are active, with every Task pending when this record was written, and each proposes the first five commands above, so each rewrites `internal/baseline/module-versions.json`, the catalog files and plan goldens under `internal/baseline/testdata/`, the digest pin of `standard-typescript-monorepo.json`, `docs/agents/setup-context.json`, `docs/references/behavior-surfaces.json` and the version of the Roundfix skill. None of them edits one of the seven modules of this Spec, `docs/agents/skill-dispatch.md`, the coverage record or the release workflow.

Whichever of the four merges later rebases and regenerates; it never resolves these files by hand. It takes the default branch's copy of `module-versions.json` and of `skills/testdata/owned-skill-versions.json`, reruns the commands above in the order first, second, third, fourth, fifth, sixth, seventh, and commits the result. Keeping its own copy of either record would drop a digest or a version that another Spec recorded. The outputs listed here were read at commit `ca1081de`: after a rebase onto another of these Specs, the session measures `make baseline-digests` again, because that Spec may have added a golden.

## Limits

No Setup Snapshot, Vendored Skill or entry of `skills-lock.json` changes: only the Catalog Skill Bump writes them, and the pin to the catalog's commit is a step of the release, outside this Spec. No installed skill is deleted, here or in an adopter. No Makefile, CI workflow other than the release workflow, `go.mod`, lint configuration, `.roundfixrc.yml`, release, tag, `CHANGELOG.md` or version file changes. None of the six governed tests of `internal/cli` changes. No Governed Path beyond the list above.
