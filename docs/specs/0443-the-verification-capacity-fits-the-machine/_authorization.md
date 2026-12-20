---
status: approved
granted: "2026-12-17"
action: align the owned Roundfix skill with the verification-capacity contract
consuming: 0443-the-verification-capacity-fits-the-machine
paths:
  - .agents/skills/roundfix/references/implement.md
  - .agents/skills/roundfix/references/setup.md
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
operations:
  - implement
  - commit
  - release
release_ceiling: minor
release_paths:
  - CHANGELOG.md
  - internal/app/version.go
  - dist/npm/roundfix/package.json
---

# Authorization for Spec 0443

Marcio approved planning in ai-memory `01a27c3f-a952-7481-b4b2-913a2708eeb0`. The Praetor recorded the planning decisions in `01a27c6b-bd92-78c2-9bce-b9cde75c7633`.

Decision 302 approves the four listed files, the skill version and the recorded generated updates. It answers `01a27c94-d14f-75d0-aafd-0460d8e4c589`. CI, dependencies, User Config and other skills are outside this grant.

Decision 304 approves one individual release up to minor after the required checks. A breaking change, a grouped release or work outside the approved plan requires a new decision from Marcio. The Praetor relayed both decisions in ai-memory `01a28544-81af-77e2-9b97-159762414870`.

Decision 285 (ai-memory `01a283c9-1a09-7911-ab83-ebbc9c909aeb`) places the serial Run and native Verification on the MacBook. The governed changes and regeneration apply only inside that Run. The Praetor closes the plan, confirms that Legacy 0166 is in production and gives the explicit notice to start.

## Sanctioned regeneration

```yaml
command: make skills-sync
outputs:
  - skills/roundfix/SKILL.md
  - skills/roundfix/references/implement.md
  - skills/roundfix/references/setup.md
```

```yaml
command: go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions
outputs:
  - .agents/skills/roundfix/SKILL.md
  - skills/roundfix/SKILL.md
  - skills/testdata/owned-skill-versions.json
```

```yaml
command: make baseline-digests
```

```yaml
command: go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage
outputs:
  - docs/references/behavior-surfaces.json
```

The decision also covers `docs/references/skill-coverage.json`. The coverage command reads and validates this map and writes the Behavior Surface Record.
