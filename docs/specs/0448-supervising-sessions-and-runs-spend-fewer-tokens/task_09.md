---
task: task_09
spec: 0448-supervising-sessions-and-runs-spend-fewer-tokens
status: completed
type: docs
complexity: medium
---

# Task 09: An ADR, the user guide, the Roundfix skill and the glossary describe the Turn Usage of each stage

## Overview

The Turn Usage per stage that task_07 records and task_08 prints is decided and described where people and agents read it. A new ADR amends ADR-0198 so that the pre-PR review records the usage its provider reports, apart from the Run's total; the user guide's `runs`, `deliver`, `review` and `events` pages and the Roundfix skill's matching references with their mirrors describe the stage lines, the `Pre-PR review` line, the `stage` field and the `delivery.review_usage` event; and the **Turn Usage** entry of `CONTEXT.md` changes. The skill's version rises, and the version record, the surface record and the Skill Coverage Map follow through the sanctioned regenerations. The slice is verifiable on its own through the phrase checks, the mirror comparison and the skill and documentation contract tests.

## Requirements

1. MUST write a new ADR at the path this Task's Context creates, `knowledge: true`, that amends ADR-0198 so that the pre-PR review records the usage its provider reports as a stage of the delivery, shown apart from the Run's total, by the maintainer's decision of 2026-12-10 (DECISÃO DE MARCIO 01a261cf); add the `Amended by` notice to ADR-0198 and the new ADR's line to `.secondbrain-export` after the line of ADR-0492. The decision changes through the lifecycle of `docs/agents/docs-layout.md`.
2. MUST describe the stage lines and the `Pre-PR review` line in `docs/user-guide/commands/runs.md`, `docs/user-guide/commands/deliver.md` and `docs/user-guide/commands/review.md`, the `stage` field and the `delivery.review_usage` event in `docs/user-guide/commands/events.md`, and the same in the Roundfix skill's `runs`, `deliver`, `review` and `events` references, as task_07 and task_08 implement them.
3. MUST raise, in the skill's `SKILL.md`, its two `version` keys to the next patch version above the one at this Task's base, the same value in both keys, and leave the rest of that file as it is. Run `make skills-sync`, then `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, then `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`, in that order, keeping the bytes each writes. The existing `TestEveryOwnedSkillVersionIsRecorded` keeps passing. No test is renamed or removed.
4. MUST change the glossary entry **Turn Usage** in `CONTEXT.md` through the domain-modeling skill so that it names the stage of each prompt and the pre-PR review's usage, recorded apart from the Run's total, and cites the new ADR beside ADR-0198.
5. MUST NOT change a Governed Path the Spec's `_authorization.md` does not list. When a test or guide that pins the changed text is a Governed Path outside that list, the Task MUST NOT edit it: it writes a Decision Needed Line that names the path and hands back. The grant bounds Governed Paths and no ordinary path: the Governed Paths the Task changes are those the Acceptance Criteria list, and the ordinary paths of the Context change freely.

## Subtasks

- [ ] Write the ADR that amends ADR-0198, its notice and its export line.
- [ ] Document the usage lines in the user guide and the skill's `runs`, `deliver`, `review` and `events` references.
- [ ] Raise the skill version, and record the version record, the surface record and the Skill Coverage Map.
- [ ] Change the **Turn Usage** entry.

## Acceptance Criteria

- [ ] The new ADR is `knowledge: true`, ADR-0198 carries its `Amended by` notice, and `.secondbrain-export` lists it.
- [ ] The user guide's `runs`, `deliver` and `review` pages and the skill's matching references name the `Pre-PR review` line, and the user guide's `events` page and the skill's `events` reference name `delivery.review_usage`.
- [ ] The **Turn Usage** entry cites the new ADR.
- [ ] Every Governed Path the Task changes is one of the Spec's `_authorization.md`: the Roundfix skill's `SKILL.md` pair and its `runs`, `deliver`, `review` and `events` references.

## Context

- instruction: `docs/agents/docs-layout.md`
- creates: `docs/adr/0498-the-pre-pr-review-records-the-token-usage-its-provider-reports-outside-the-runs-total.md`
- interface: `docs/adr/0198-a-run-counts-the-tokens-its-adapters-report-by-each-reports-own-scope.md`
- interface: `.secondbrain-export`
- interface: `docs/user-guide/commands/runs.md`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/user-guide/commands/review.md`
- interface: `docs/user-guide/commands/events.md`
- interface: `.agents/skills/roundfix/references/runs.md`
- interface: `skills/roundfix/references/runs.md`
- interface: `.agents/skills/roundfix/references/deliver.md`
- interface: `skills/roundfix/references/deliver.md`
- interface: `.agents/skills/roundfix/references/review.md`
- interface: `skills/roundfix/references/review.md`
- interface: `.agents/skills/roundfix/references/events.md`
- interface: `skills/roundfix/references/events.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`
- interface: `CONTEXT.md`

## Consumers

- The Roundfix skill text, its version record, the surface record, the skill coverage map and the knowledge export — consumers: `./skills`, `./internal/docscontract`

## Verification

- `for p in docs/user-guide/commands/runs.md docs/user-guide/commands/deliver.md docs/user-guide/commands/review.md skills/roundfix/references/runs.md skills/roundfix/references/deliver.md skills/roundfix/references/review.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "Pre-PR review" || { printf 'missing phrase in %s: %s\n' "$p" "Pre-PR review" >&2; exit 1; }; done; for p in docs/user-guide/commands/events.md skills/roundfix/references/events.md; do tr -s '[:space:]' ' ' < "$p" | grep -qF -- "delivery.review_usage" || { printf 'missing phrase in %s: %s\n' "$p" "delivery.review_usage" >&2; exit 1; }; done; for p in SKILL.md references/runs.md references/deliver.md references/review.md references/events.md; do cmp ".agents/skills/roundfix/$p" "skills/roundfix/$p" || exit 1; done` — expected: exit 0.
- `a=docs/adr/0498-the-pre-pr-review-records-the-token-usage-its-provider-reports-outside-the-runs-total.md; test -f "$a" && grep -q '^knowledge: true' "$a" && grep -qxF -- "$a" .secondbrain-export && grep -qF -- "0498-the-pre-pr-review-records-the-token-usage-its-provider-reports-outside-the-runs-total.md" docs/adr/0198-a-run-counts-the-tokens-its-adapters-report-by-each-reports-own-scope.md && grep -F -- '**Turn Usage**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Turn Usage\*\*(:| —( |$))' && grep -qF -- "0498-the-pre-pr-review-records-the-token-usage-its-provider-reports-outside-the-runs-total.md" CONTEXT.md` — expected: exit 0.
- `tr -s '[:space:]' ' ' < .agents/skills/roundfix/references/runs.md | grep -qF -- "Pre-PR review" || { printf 'missing phrase in %s: %s\n' .agents/skills/roundfix/references/runs.md "Pre-PR review" >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./skills > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; grep -q -- "--- PASS: TestEveryOwnedSkillVersionIsRecorded " "$f" && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → Core Feature 12, Core Feature 13, Core Feature 14, User Experience (Reports), Glossary (**Turn Usage**), Decisions (2026-12-10, the pre-PR review records its token usage).
- `_techspec.md` → API Contract 3, Data Models, Coverage Map, Build Order 3, ADR Alternatives (ADR-0198, ADR-0199), Decisions.
- ADR-0198, ADR-0199.

## Result

Skills loaded: implement-task, domain-modeling, tech-writer, knowledge-workspace, evidence-gate, systematic-debugging

- ADR-0498 records the maintainer's decision with `knowledge: true`; ADR-0198 carries its amendment notice and the export list includes the new record after ADR-0492 in sorted order.
- The runs, deliver and review guides and both skill copies describe stage and Pre-PR review usage; the events pages describe `stage` and `delivery.review_usage`. `make skills-sync` succeeded; the version and coverage record commands succeeded, and `go test ./skills` passed. `make baseline-digests` succeeded with no changes.
- The Turn Usage glossary entry names stages and separate review usage and cites ADR-0498. `git diff --check` passed.
- The changed governed skill paths match the authorization list; reference mirrors and generated records are ordinary paths under that authorization. The first documentation contract run exposed unsorted export paths; the repair places ADR-0498 after ADR-0495, still after ADR-0492.

Verification feedback repair: sorted the export list, keeping ADR-0498 after ADR-0492. The whole `go test -tags docscontract ./internal/docscontract` package passed, as did the focused baseline update transcript tests in `./internal/cli`. `git diff --check` passed. The whole CLI and configuration package runs were interrupted before results; an earlier configuration run failed because the default Go cache was read-only in the sandbox. The Daemon owns the configured verification retry.

## Carry-forward provenance

- Source Run: `run_20261211T165013Z_06d55148be1da3f8`
- Source commit: `6144735f842258bbc11096093b53373f20aa6f39`
