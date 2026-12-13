---
task: task_10
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: pending
type: test
complexity: low
---

# Task 10: Report invalid adopter fixtures in the named disk checks

## Overview

The parent calls `checkFixture(t)` before the named disk check can report a malformed fixture. Give the named check the first opportunity to validate the final state and keep the parent guard for an isolated approval.

## Requirements

1. MUST address F5 of Codex Correction Review `cAcWTr` (2026-12-13, head `ff30fc5963d3de9b224dc97f411d2d1479d89161`) only in `TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules` in the existing ordinary test file in Context. Leave the parser, product, catalog, committed fixtures, release and grants unchanged.
2. MUST run `absent_on_disk` or `installed_on_disk` first with the subtest's own `*testing.T`. Track callback entry per variant. If the named check fails, return from that variant before the fixture commit or preview, leaving the diagnostic to the subtest. If it passes, do not repeat the check.
3. MUST call `checkFixture(t)` in the parent only when selection skipped the callback. A successful `t.Run` return alone cannot distinguish a skipped callback from a pass. Keep both parent guards effective when either `approved_update` runs alone.
4. MUST preserve both `after_owned_hashes` checks before optional insertion, fresh decoding of the final `beforeLock` bytes, all disk assertions and both offline preview, approval and Doctor flows. Keep the existing fixture setup and real skills stage.

## Subtasks

- [ ] Trace the early parent call and the selection path in both variants.
- [ ] Move parent validation behind the named check and guard it on callback absence.
- [ ] Check the order and exercise the full regression and each approval in isolation.

## Acceptance Criteria

- [ ] A stray directory, file or lock key fails `absent/absent_on_disk`. Missing or altered file bytes or a mismatched complete lock entry fails `installed_and_locked/installed_on_disk`. Neither failure reaches preview or approval.
- [ ] Each final fixture is checked once before use, including when selection skips both sibling checks. The owned-hash guard still precedes optional setup.
- [ ] Both previews make zero stage calls and offer no missing skill. Each approval calls `runBaselineUpdateSkillsStage` once with the expected repository, offline source and profile, confirms the preview digest and verifies the production result and counts without restoration, drift, retirement or deletion. Full lock and tree comparisons after each operation and Doctor's `skills: ok` still pass.

## Context

- interface: `internal/cli/baseline_update_skills_that_left_test.go`

## Consumers

None. Only the failure attribution and selection handling of a private test change.

## Verification

- `awk 'index($0,"t.Run(fixtureCheck,") { named=NR } /checkFixture\(t\)/ && !named { early=1 } named && /if ![[:alnum:]_]+ *\{/ { guard=NR } guard && /checkFixture\(t\)/ { fallback=NR } /commitBaselinePlanTestRepository\(/ { stop=NR; exit } END { if (early || !named || !(named < guard && guard < fallback && fallback < stop)) { print "expected named disk check before guarded parent fallback and fixture commit"; exit 1 } }' internal/cli/baseline_update_skills_that_left_test.go || exit 1; name=TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules; check_passes() { out="$(go test -count=1 -v ./internal/cli -run "$1" 2>&1)" || { printf '%s\n' "$out" >&2; exit 1; }; shift; for t in "$@"; do printf '%s\n' "$out" | grep -qF -- "--- PASS: $t " || { printf 'missing pass: %s\n%s\n' "$t" "$out" >&2; exit 1; }; done; }; check_passes "^$name$" "$name" "$name/absent" "$name/installed_and_locked" "$name/absent/after_owned_hashes" "$name/installed_and_locked/after_owned_hashes" "$name/absent/absent_on_disk" "$name/installed_and_locked/installed_on_disk" "$name/absent/approved_update" "$name/installed_and_locked/approved_update"; for v in absent installed_and_locked; do check_passes "^$name$/^$v$/^approved_update$" "$name/$v/approved_update"; done` — The order check rejects the original early call. Require explicit passes in the full regression and each isolated approval. Inspect callback entry and failure handling separately since valid fixtures also pass before the fix.

## References

- `_prd.md` → User Stories 3 and 4, Core Feature 6, Success Metric 3.
- `_techspec.md` → Invariant 8, Testing Approach (The cut), Build Order 5.
