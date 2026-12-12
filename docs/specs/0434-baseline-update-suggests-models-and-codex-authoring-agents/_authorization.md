---
status: approved
granted: 2026-12-12
action: generate in every adopting repository the Claude Code authoring subagents and the Codex Roles under .codex/agents from the declared block of each harness or else its recommendation, let the phase commands answer for the harness and for the two reading roles, let Doctor read Codex Folder Trust, show the model recommendations in the Baseline update without writing them, and state the Codex route, the reading-role fallbacks, the model recommendations and the Codex Roles among the Adopter Maintenance Paths in the owned authoring skills, the Roundfix skill and the Baseline skill
consuming: 0434-baseline-update-suggests-models-and-codex-authoring-agents
paths:
  - .agents/skills/write-idea/SKILL.md
  - skills/write-idea/SKILL.md
  - .agents/skills/write-prd/SKILL.md
  - skills/write-prd/SKILL.md
  - .agents/skills/write-techspec/SKILL.md
  - skills/write-techspec/SKILL.md
  - .agents/skills/write-tasks/SKILL.md
  - skills/write-tasks/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - .agents/skills/roundfix/references/modes.md
  - .agents/skills/roundfix/references/setup.md
  - .agents/skills/roundfix/references/phase.md
  - .agents/skills/roundfix/references/baseline.md
  - .agents/skills/roundfix/references/release.md
  - .agents/skills/setup-context-driven/SKILL.md
  - skills/setup-context-driven/SKILL.md
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0434

Granted on 2026-12-12 07:27 BRT by the maintainer's express authorization, DECISÃO DE MARCIO in ai-memory message `01a269cb-26eb-7b92-9b2b-61ac8c296f02`, answering request `01a26782-a55f-7802-a12a-3d88164db115`, relayed by the Praetor. The answer, verbatim: "Autorizar os 17 (Recomendado)". It grants the 17 paths above for implement, commit, push, pull_request and merge, without release and without tag, and the regeneration of the eight `.codex/agents/roundfix_*.toml` files of this repository. The rewrite itself rests on `01a2672f` of 2026-12-11 ("Sim, pode seguir."). A path outside this list needs a new request.

The grant of 2026-12-07, ai-memory message `01a25342-e389-7543-a053-ab2485c06911` answering request `01a2533e-21fe-7bb3-8584-05a509af3d6f` ("Autorizar e dar reserva a todos"), covered the first plan, which compiled a Codex block into agents for a repository that authors only with Codex. That plan was returned for rewriting after the measurement of 2026-12-10, so its grant is history here and authorizes nothing of this plan. The earlier decisions of that day, `01a2532e-ea73-7700-afd5-3977bbd2b0ca` and `01a25331-146c-7220-ae05-0aa357bdfd2b`, still give the Spec its scope and the Codex models.

## How the list was measured

On 2026-12-11, in the planning worktree at `754259b0` with the rewritten PRD and TechSpec, the `speccheck.GovernedPath` probe ran under `go test -overlay` over all 93 paths the Tasks declare and wrote nothing to the repository. It returned true for the seventeen paths above and false for every other one.

The sixteen paths of the PRD's and the TechSpec's Tooling authority row are all governed. The seventeenth, `.agents/skills/roundfix/references/release.md`, joins them because task_03 adds a generated `.codex/agents/roundfix_*.toml` to the Adopter Maintenance Paths and their release guide, and the release reference is the skill text that lists those paths and covers the guide in the Skill Coverage Map; task_06 changes it.

Files the work changes that are not Governed Paths, listed so that nobody looks for them above: the mirrors under `skills/roundfix/references/`, `skills/testdata/owned-skill-versions.json`, the eight generated `.codex/agents/roundfix_*.toml` of this repository, the Go sources and tests under `internal/config/`, `internal/cli/`, `internal/phaserecord/`, `internal/releaseplan/`, `internal/docscontract/` and `skills/`, the decision records ADR-0401, ADR-0415, ADR-0444, ADR-0447, ADR-0464, ADR-0499 and ADR-0500, `CONTEXT.md`, `docs/user-guide/**`, `docs/references/model-selection.md` and `docs/references/behavior-surfaces.json`.

## Sanctioned regeneration

Proposed with the rest. Each block lists the outputs this Spec's edits cause.

```yaml
command: make skills-sync
outputs:
  - skills/write-idea/SKILL.md
  - skills/write-prd/SKILL.md
  - skills/write-techspec/SKILL.md
  - skills/write-tasks/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/modes.md
  - skills/roundfix/references/setup.md
  - skills/roundfix/references/phase.md
  - skills/roundfix/references/baseline.md
  - skills/roundfix/references/release.md
  - skills/setup-context-driven/SKILL.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - .agents/skills/write-idea/SKILL.md
  - .agents/skills/write-prd/SKILL.md
  - .agents/skills/write-techspec/SKILL.md
  - .agents/skills/write-tasks/SKILL.md
  - .agents/skills/roundfix/SKILL.md
  - .agents/skills/setup-context-driven/SKILL.md
  - skills/write-idea/SKILL.md
  - skills/write-prd/SKILL.md
  - skills/write-techspec/SKILL.md
  - skills/write-tasks/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/setup-context-driven/SKILL.md
  - skills/testdata/owned-skill-versions.json
```

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
```

```yaml
command: go run -buildvcs=false ./cmd/roundfix skills install --target project
outputs:
  - .codex/agents/roundfix_idea_author.toml
  - .codex/agents/roundfix_idea_author_fallback.toml
  - .codex/agents/roundfix_prd_author.toml
  - .codex/agents/roundfix_prd_author_fallback.toml
  - .codex/agents/roundfix_techspec_author.toml
  - .codex/agents/roundfix_techspec_author_fallback.toml
  - .codex/agents/roundfix_tasks_author.toml
  - .codex/agents/roundfix_tasks_author_fallback.toml
```

The installation keeps the bytes of the six `.claude/agents/roundfix-*.md` files, of the Declared Skill Headers and of `.claude/settings.json`, because this repository declares its Claude block. When the Codex Role record names a confirmed reading setting, it also writes `.codex/agents/roundfix_researcher.toml` and `.codex/agents/roundfix_reader.toml`.

## Limits

- No release, tag, `CHANGELOG.md` or version file. The release that carries this Spec is asked for separately, after Specs 0451 and 0450.
- No change to `.roundfixrc.yml`, the declared models, efforts or fallbacks, `internal/baseline/assets/**`, any Harness Permission File, the Makefile, CI workflows or `go.mod`.
- No file of the user's Codex configuration or anything else under the Codex home, and no Codex update on any machine.
- No Governed test file: the bounded tests under `internal/cli/`, `internal/docscontract/` and `skills/` keep their bytes.
