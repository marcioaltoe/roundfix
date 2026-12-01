---
task: task_05
spec: 0422-spec-check-refuses-task-authoring-defects-before-the-queue
status: pending
type: qa
complexity: high
---

# Task 05: Run the final QA gate

## Overview

The terminal gate of this Spec. It executes `qa-gate` over every PRD Success Metric through the built product, and it closes with the glossary check.

## Requirements

1. MUST reproduce `_techspec.md` → Surface Transcript 1 through the built `roundfix` binary over a temporary repository whose Spec leaves a Surface Transcript ungated, under a fresh `HOME` that keeps `GOMODCACHE` and `GOCACHE` from the session, and confirm that no Delivery Queue was created.
2. MUST run the built `roundfix spec check --strict` over temporary Specs copied from `references/sources.md` section 2: the `task_04.md` Verification before Legatus PR #13, the Requirement 13 before Legatus PR #14, and a resource ceiling with no build named. Each is refused with `SC-VERIFY-SELECTOR-UNPROVEN`, `SC-REQUIREMENT-PATHS-EXCLUSIVE` or `SC-MEASUREMENT-BUILD-UNNAMED`, and the text after each fix passes. This is the outside-evidence row of Success Metric 7, whose source is the Legatus repository's own account, committed in `references/sources.md`.
3. MUST run the built `roundfix spec check` over a temporary Spec holding the command quoted in the adopted 2026-11-20 entry and confirm `SC-VERIFY-VACUOUS-COMMAND`.
4. MUST confirm Success Metric 6: `roundfix spec check` reports no error on any active Spec of this repository, the corpus golden lists the three new codes at 0, and ADR-0455, ADR-0456, the glossary entry **Measured Build** and the `write-tasks` skill state the rules.
5. MUST audit the changed files against `_authorization.md`: the three Governed Paths it bounds are the only Governed Paths changed, and no Makefile, CI workflow, `go.mod`, lint configuration, `CHANGELOG.md` or version file changed, compared with the Delivery Base.
6. MUST check the glossary: every term this Spec adds is defined in `CONTEXT.md`, and no term it uses is left undefined.

## Subtasks

- [ ] Reproduce Surface Transcript 1 through the built product.
- [ ] Run the three Legatus rows and the 2026-11-20 row through the built product.
- [ ] Audit the active corpus, the records, the scope and the glossary.

## Acceptance Criteria

- [ ] Every Success Metric of `_prd.md` has a passing row, Success Metric 7 resting on the Legatus account.
- [ ] The scope audit finds only the authorized Governed Paths.

## Verification

- `placeholder` — expected: replaced by the block `roundfix spec check` prints.

## References

- `_prd.md` → Success Metric 1; Success Metric 2; Success Metric 3; Success Metric 4; Success Metric 5; Success Metric 6; Success Metric 7; Acceptance evidence; Unreachable Acceptance
- `_techspec.md` → Surface Transcript 1; API Contract 1; API Contract 2; Coverage Map
- `_authorization.md` → Limits
- [`references/sources.md`](references/sources.md), sections 1, 2 and 3 (reported by legatus, 2026-12-01)
