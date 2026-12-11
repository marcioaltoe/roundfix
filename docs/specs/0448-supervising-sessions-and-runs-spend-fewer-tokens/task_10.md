---
task: task_10
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: completed
type: docs
complexity: medium
---

# Task 10: The Roundfix skill and the Baseline tell a supervising session how to wait, keep its context small and delegate

## Overview

The Roundfix skill gains a `Supervising sessions` section, and the Baseline's autonomous-work Supervisor clause is extended, with three rules: wait on a Delivery Queue with the Queue Wait and on a single Run by following the Run Event Stream to its outcome, each as one blocking command, arming no watcher that wakes the model on a timer; save a long log, command output or diff to a file and have the Reader Subagent summarize it; and never start a subagent that inherits the whole conversation, run an Authoring Phase only in its Author Subagent, and give a repair or review subagent a short brief. The derived Baseline files and this repository's guide follow through the sanctioned regenerations and the Managed Refresh, and a contract test holds the three rules in both texts.

## Requirements

1. MUST add a section headed `## Supervising sessions` to the Roundfix skill's `SKILL.md` that states the three rules of the Overview, PRD Core Features 5, 7 and 8, and contains the exact phrases `roundfix deliver wait`, `Reader Subagent` and `Author Subagent`. It states that the guidance ends and restarts no session (ADR-0414), that callers pass neither model nor effort to the Reader Subagent (ADR-0460), and that the Author Subagents keep their declared models. New text goes under its own heading; no text inside a `### QA settlement` section changes. `SKILL.md` MUST stay within the entry byte budget that the layout test of `skills/roundfix_layout_test.go` holds (`roundfixSkillEntryByteBudget`, 20,500 bytes; the file held 20,064 bytes when this Task was planned): the section states each rule in one short sentence with the three phrases, and the detail of the rules goes into the skill's `spec-delivery` reference, which the section names.
2. MUST change the monitoring text of the skill's `spec-delivery`, `modes` and `implement` references where it tells a session to poll, sleep or arm a watcher on a timer, so that each waits with one blocking command — `roundfix deliver wait` for a Delivery Queue, `roundfix events <run-id> --follow` to the outcome for a single Run — and each names the `Supervising sessions` section of `SKILL.md`. In `SKILL.md`, raise its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys.
3. MUST extend the guidance of the existing clause `clause.autonomous.delegate-through-roundfix` in `internal/baseline/assets/modules/autonomous-work.json` with the three rules, written as what the Supervisor does and containing the exact phrases `roundfix deliver wait`, `Reader Subagent` and `Author Subagent`. The clause keeps its id and its enforcement; no clause is added or removed, and `clause.autonomous.supervisor-prohibition` stays byte-identical (TechSpec Coverage Map, Deviations from the PRD).
4. MUST run the regeneration commands of `_authorization.md` this Task needs, in this order, keeping the bytes each writes: `make skills-sync`; `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`; `go test ./internal/baseline -run '^TestEveryBaselineModuleVersionIsRecorded$' -record-module-versions -count=1`; `make baseline-digests`; the Managed Refresh with `go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --no-history --yes --format text`; then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`.
5. MUST measure the files those commands and the Managed Refresh rewrite again on this Task's base, because the TechSpec measured them with an approximate edit. When one of them, or a test or guide that pins the changed text, is a Governed Path outside the `paths:` of `_authorization.md`, the Task MUST NOT edit it: it restores that file, writes a Decision Needed Line that names the path and hands back.
6. MUST add a contract test, `TestTheSupervisingSessionGuidanceStatesTheThreeRules`, to the existing `docscontract` file `internal/docscontract/command_documentation_test.go`, never in a new file, because `internal/verifyselect/repository_rules_docscontract_test.go` pins the number of `docscontract` files and runs at every settlement. The test reads the `Supervising sessions` section of `SKILL.md` and the guidance of `clause.autonomous.delegate-through-roundfix` and fails when either lacks one of the three phrases of Requirements 1 and 3. The existing `TestTheSkillCoverageMapIsCurrent`, `TestEveryBaselineModuleVersionIsRecorded` and `TestEveryOwnedSkillVersionIsRecorded` keep passing with the records this Task updates. No existing test is renamed or removed.
7. MUST NOT change the Recommended Auto-Compact Window, the Doctor Command, the skill's `setup` reference or ADR-0462; MUST NOT write, repair or propose a diff for the user's Claude settings; MUST NOT change the models or efforts of the Author, Research or Reader Subagents or any watcher script outside Roundfix (PRD Core Feature 6, Non-Goals). MUST NOT change a Governed Path the Spec's `_authorization.md` does not list. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.

## Subtasks

- [ ] Write the `Supervising sessions` section of the Roundfix skill.
- [ ] Change the monitoring text of the `spec-delivery`, `modes` and `implement` references.
- [ ] Extend the Supervisor clause of the autonomous-work module.
- [ ] Run the regenerations and the Managed Refresh in order, measuring every path they rewrite.
- [ ] Add the contract test of the three rules.

## Acceptance Criteria

- [ ] The `Supervising sessions` section of the Roundfix skill and the clause `clause.autonomous.delegate-through-roundfix` each state the three rules, and the contract test fails when either loses one of its three phrases.
- [ ] This repository's `docs/agents/autonomous-work.md` and the formatter golden carry the extended clause, produced by `make baseline-digests` and the Managed Refresh, and `clause.autonomous.supervisor-prohibition` is byte-identical to the Delivery Base.
- [ ] No reference of the Roundfix skill tells a session to poll, sleep or arm a watcher on a timer to follow a Delivery Queue or a Run.
- [ ] The Doctor Command still recommends a window of 300,000 tokens.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the Roundfix skill's `SKILL.md` pair and its `spec-delivery`, `modes` and `implement` references; `internal/baseline/assets/modules/autonomous-work.json`; `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`; `internal/baseline/assets/profiles/standard-typescript-monorepo.json`; `docs/agents/autonomous-work.md`; and `docs/agents/setup-context.json`.

## Context

- instruction: `docs/agents/specific-repository.md`
- instruction: `docs/adr/0460-an-author-subagent-delegates-its-sweeps-to-the-research-subagent.md`
- instruction: `skills/roundfix_layout_test.go`
- interface: `internal/docscontract/command_documentation_test.go`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/spec-delivery.md`
- interface: `skills/roundfix/references/spec-delivery.md`
- interface: `.agents/skills/roundfix/references/modes.md`
- interface: `skills/roundfix/references/modes.md`
- interface: `.agents/skills/roundfix/references/implement.md`
- interface: `skills/roundfix/references/implement.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `internal/baseline/assets/modules/autonomous-work.json`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md`
- interface: `internal/baseline/assets/profiles/standard-typescript-monorepo.json`
- interface: `internal/baseline/testdata/catalog.diagnostics.golden.json`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `docs/agents/autonomous-work.md`
- interface: `docs/agents/setup-context.json`
- interface: `.secondbrain-export`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`

## Consumers

- The guidance of `clause.autonomous.delegate-through-roundfix`, the module record, the profile digest pin and the catalog snapshots and plan goldens — consumers: `./internal/baseline`
- The Roundfix skill text, its version record, the surface record and the skill coverage map — consumers: `./skills`, `./internal/docscontract`

## Verification

- `for q in "roundfix deliver wait" "Reader Subagent" "Author Subagent"; do tr -s '[:space:]' ' ' < docs/agents/autonomous-work.md | grep -qF -- "$q" || { printf 'missing phrase in %s: %s\n' docs/agents/autonomous-work.md "$q" >&2; exit 1; }; tr -s '[:space:]' ' ' < internal/baseline/assets/formatter-fixtures/standard-typescript-monorepo/golden/docs/agents/autonomous-work.md | grep -qF -- "$q" || { printf 'missing phrase in golden: %s\n' "$q" >&2; exit 1; }; done; f="$(mktemp)"; go test -count=1 -v ./internal/baseline > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryBaselineModuleVersionIsRecorded " "$f"` — expected: exit 0.
- `grep -qE '^## Supervising sessions$' .agents/skills/roundfix/SKILL.md || exit 1; for p in spec-delivery.md modes.md implement.md; do tr -s '[:space:]' ' ' < "skills/roundfix/references/$p" | grep -qF -- "Supervising sessions" || { printf 'missing phrase in %s: %s\n' "skills/roundfix/references/$p" "Supervising sessions" >&2; exit 1; }; cmp ".agents/skills/roundfix/references/$p" "skills/roundfix/references/$p" || exit 1; done; cmp .agents/skills/roundfix/SKILL.md skills/roundfix/SKILL.md` — expected: exit 0.
- `f="$(mktemp)"; go test -count=1 -v -tags docscontract ./internal/docscontract > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestTheSupervisingSessionGuidanceStatesTheThreeRules TestTheSkillCoverageMapIsCurrent; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.
- `grep -qE '^## Supervising sessions$' skills/roundfix/SKILL.md || exit 1; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f"` — expected: exit 0.

## References

- `_prd.md` → Goals (first to third), User Stories 1, 3, 4 and 7, Core Feature 5, Core Feature 6, Core Feature 7, Core Feature 8, Non-Goals / Out of Scope, Success Metric 2, Success Metric 3, Decisions (2026-12-10, the window stays at 300,000; the Author Subagents keep their models; Success Metric 2 takes a fall below the measured 256,000 average).
- `_techspec.md` → System Architecture 4, Coverage Map (Deviations from the PRD), Testing Approach (Guidance), Build Order 4, Risks & Considerations (Pinned clause text, Derived files), Decisions.
- ADR-0414, ADR-0460, ADR-0462, ADR-0491.

## Result

Skills loaded: implement-task, tech-writer, golang-testing, testing-boss, setup-context-driven, roundfix, evidence-gate, systematic-debugging.

- Added the three supervising rules to the skill and Baseline clause, expanded the reference guidance, and added `TestTheSupervisingSessionGuidanceStatesTheThreeRules`. Updated the existing phase-boundary assertions for the changed wording. Before the change the supervising section was absent. `GOCACHE=/tmp/task10-gocache go test -tags docscontract ./internal/docscontract` passed, as did `GOCACHE=/tmp/task10-gocache go test ./skills`.
- Ran all six sanctioned regeneration commands in the specified order. A scratch clone first measured their changed paths; the managed refresh changed only the two granted managed files. The generated guide and formatter golden contain the clause. `GOCACHE=/tmp/task10-gocache go test ./internal/baseline` passed; comparison with HEAD confirmed the Supervisor prohibition unchanged. An earlier Baseline run's tests passed but its boundary guard failed because a test was edited during the run; the stable-worktree rerun passed.
- The references direct Queue and Run monitoring to blocking commands and name the section; the skills package passes. The skill entry is 20,498 bytes in each copy. The setup reference still states the 300,000-token window.
- Scratch output inspection and `git status --short` showed the changed governed paths within the grant; the version records, snapshots and pinned Go test are ordinary paths. `git diff --check` passed. The Daemon owns the declared Verification and Task status.

## Recorded paths

The Daemon recorded these paths, which this Task changed without declaring them in `## Context`.

- `skills/phase_boundary_test.go`

## Carry-forward provenance

- Source Run: `run_20261211T165013Z_06d55148be1da3f8`
- Source commit: `63ac12fd990405558eec1b41b6c9a231dea9c85b`
