---
task: task_09
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: completed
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


## Result

Skills loaded: implement-task, coding-guidelines, golang-cli, golang-testing, testing-boss, systematic-debugging, no-workarounds, tech-writer, evidence-gate.

Addressed F1 of Codex Pre-PR Review round 2 (2026-12-13) only in the named regression. Initial inspection confirmed optional insertion preceded the production owned-hash writer and the absence assertion reused the pre-writer map; all four requested disk-check subtests were absent.

- Both variants now install required skills offline, seed owned entries and call `RecordInstalledOwnedSkills` before optional setup. Each `after_owned_hashes` reads disk into a fresh decode target, rejects read/decode errors, a missing/null/non-object skills map and any optional key (including null), and stops setup on failure. Parent validation also runs when subtest selection excludes the named check.
- The installed variant alone writes the original optional bytes, computes `SkillFolderHash` and inserts exactly the independently expected `computedHash` entry into the validated post-writer lock, retaining owned entries. The absent variant inserts nothing.
- `beforeLock` comes from disk after fixture writes. `absent_on_disk` freshly decodes those bytes and requires both optional paths to report not-exist and the key to be absent. `installed_on_disk` freshly decodes the same bytes, compares the entire entry with the expected hash-only map and reads the actual file against the constant expected bytes. Missing keys, extra fields, wrong hashes and altered/missing file contents cannot satisfy those comparisons. These validations also run in the parent for isolated approval selection.
- All existing real preview, approval request/digest/call-count/production-result, full-lock/tree preservation and Doctor assertions remain. The whole-package output explicitly reports passes for both variants, both `after_owned_hashes`, `absent_on_disk`, `installed_on_disk`, both `approved_update` paths and the parent regression. Thus both previews and applies preserved the validated snapshots and Doctor reported `skills: ok` under the existing assertions.

Focused checks:

- Initial isolated-approval check could not compile using the read-only default `/home/dev/.cache/go-build`; no tests ran in that attempt. Subsequent checks used a writable temporary cache and disabled module network lookups.
- `GOCACHE=/tmp/roundfix-task09-go-cache GOPROXY=off GOSUMDB=off go test -count=1 -v ./internal/cli -run '^TestBaselineUpdateNeitherOffersNorDeletesASkillThatLeftTheModules$/^(absent|installed_and_locked)$/^approved_update$'`: exit 0; both approved updates passed with sibling disk checks excluded, demonstrating selection-independent setup.
- Final whole touched unit: `GOCACHE=/tmp/roundfix-task09-go-cache GOPROXY=off GOSUMDB=off go test -count=1 -json ./internal/cli > /tmp/roundfix-task09-cli-tests.json`: exit 1 after 341.72 seconds. The assigned regression and all eight descendant checks passed. The sole failing test path was `TestBaselineMacroJourneysPublicCLI/cross-clone_apply`, which returned exit 3 with `Baseline Plan preimage is stale at ".agents/skills/context7/SKILL.md"` (`baseline_release_gate_test.go:467`). Its parent and package consequently failed. No implementation edits followed this whole-unit run.
- `git diff --check`: exit 0 before recording this Result.

Follow-up for the Supervisor: investigate the cross-clone Plan preimage failure above. Its test and production behavior are outside this Task's expressly bounded slice and remain unchanged. The package failure is not presented as a passing check.

The declared Verification and repository Verification were not run; the Daemon owns them and Task settlement. No Task status, other Task, manifest, repository lock, installed skill, generated record, authorization or product file was changed.
