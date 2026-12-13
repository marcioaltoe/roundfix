---
task: task_09
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: pending
type: test
complexity: low
---

# Task 09: Verify the optional skill on disk before Baseline update

## Overview

The adopter regression can preserve an invalid fixture. It seeds `golang-lint` before the owned hash writer runs and checks absence in the old map. Establish both starting states from disk before comparing what preview and approval preserve.

## Requirements

1. MUST address F1 of Codex Pre-PR Review round 2 (2026-12-13, head `9476a0ad09cee4d0daae3b8c6a4b2c5df574cc96`) in `TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules` alone. Change only the existing ordinary test file in Context. Leave every other test, the parser, product, repository lock, installed skills, generated records and authorization unchanged.
2. MUST prepare the required skills offline in each disposable adopter, seed all owned lock entries and run the baseline package's `RecordInstalledOwnedSkills` before creating any optional fixture. In each variant, check `after_owned_hashes` by reading `skills-lock.json` from disk and decoding into fresh state. Fail on a read or decode error, a missing or malformed skills map or any `golang-lint` key, even a null value. Stop before insertion on failure so setup cannot overwrite an unexpected entry.
3. MUST then seed only the installed variant. Write `.agents/skills/golang-lint/SKILL.md` with the existing `# Optional lint guidance\n` bytes, compute the folder hash with the skills package's `SkillFolderHash` and add exactly `{"computedHash": <folder hash>}` under `skills.golang-lint` in the post-writer lock. Keep the owned hashes. Leave the absent variant unseeded.
4. MUST read the final lock bytes from disk into `beforeLock` after all fixture writes and before preview. Decode those same bytes afresh in `absent_on_disk` or `installed_on_disk`. Require absence of both the key and the optional directory and file in the former, and compare the entire entry and actual file bytes with the independently expected values in the latter. Only a missing path proves absence. Never take expected values from the entry under test or reuse a populated decode target.
5. MUST keep both existing variants, isolated configuration, empty local skills source, real preview, both `approved_update` paths and Doctor readiness. Keep setup independent of subtest selection so either approved path still runs in isolation. Compare fresh full lock bytes and the complete tree against the same validated pre-preview snapshots after preview and again after apply. Preserve all request, Plan Digest, call count and verified production result assertions. No simulated stage or network access.

## Subtasks

- [ ] Move owned hash preparation ahead of optional setup and check the writer's output in both variants.
- [ ] Establish each final fixture from disk and bind the preservation checks to those bytes.
- [ ] Exercise the existing regression and inspect the named subtest results for both approved updates.

## Acceptance Criteria

- [ ] Both `after_owned_hashes` subtests reject an unexpected optional key before either fixture can mask it.
- [ ] `absent/absent_on_disk` rejects an empty directory, file or lock entry. `installed_and_locked/installed_on_disk` rejects missing or altered contents, a missing key, a wrong hash or extra entry fields.
- [ ] In both cases preview offers no missing skill and makes zero stage calls. Approval uses the preview digest and calls `runBaselineUpdateSkillsStage` exactly once with the fixture repository and offline source. The result is verified with no restoration, drift, retirement or deletion. Both comparisons preserve every byte and Doctor reports `skills: ok`.

## Context

- interface: `internal/cli/baseline_update_skills_that_left_test.go`

## Consumers

None. The fixture and its assertions are private to this regression. No Shared Contract changes.

## Verification

- `out="$(go test -count=1 -v ./internal/cli -run '^TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules$' 2>&1)" || { printf '%s\n' "$out" >&2; exit 1; }; name=TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules; missing=0; for t in "$name" "$name/absent" "$name/installed_and_locked" "$name/absent/approved_update" "$name/installed_and_locked/approved_update" "$name/absent/after_owned_hashes" "$name/installed_and_locked/after_owned_hashes" "$name/absent/absent_on_disk" "$name/installed_and_locked/installed_on_disk"; do printf '%s\n' "$out" | grep -qF -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t" >&2; missing=1; }; done; test "$missing" -eq 0` — require the parent, both variants, all four disk checks and both approved updates. The unchanged regression lacks the four disk checks.

## References

- `_prd.md` → User Stories 3 and 4, Core Feature 6, Success Metric 3.
- `_techspec.md` → Invariant 8, Testing Approach (The cut), Build Order 5.
