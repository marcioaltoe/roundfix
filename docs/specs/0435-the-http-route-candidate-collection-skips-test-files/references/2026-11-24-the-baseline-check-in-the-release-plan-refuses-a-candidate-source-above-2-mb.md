---
type: fix
status: promoted
created: 2026-11-24
spec: 0435-the-http-route-candidate-collection-skips-test-files
reason: null
---

# The Baseline check in the release plan refuses a candidate source above 2 MB

## Symptom

On 2026-11-23, about 18:00 BRT, the release plan of Vortex v0.69.0 (gesttione-solutions/vortex) failed its Baseline verification with `HTTP candidate source bytes exceed 2097152`. The release went on. Expected by the sender: the verification reads the candidate source without exceeding the limit, or the limit and the message say what to do.

## Open question

Evaluate whether the 2 MB per-HTTP-source limit is too low for the current Baseline, and decide whether the fix belongs to Roundfix or to the repository. Not measured here: the size of the Baseline source today and where the limit is defined.

## Follow-up owed

Answer the Vortex project (`default/gesttione-solutions-vortex`) with that decision. The sender is not running `baseline update` until the answer comes; no urgency.

## Source

Cross-project message `01a20b17-73b6-7481-bbc2-be217b275724` from the Vortex project, 2026-11-24. Nature: reported. Recorded by triage on 2026-11-24.

## Addendum 2026-11-26: second report from Vortex

On 2026-11-25, Vortex (a Bun/TypeScript monorepo with about 2,300 backend files) ran `roundfix release plan --from v0.70.0 --to HEAD --impact minor` and got `baseline: failed: collect bounded HTTP route candidates: HTTP candidate source bytes exceed 2097152`. The check never runs in that repository, so the plan always asks for the manual check. Expected by the sender: split the batch, or a configurable ceiling.

This answers part of the open question above: the limit is the aggregate `maxHTTPSourceBytes` at `internal/baseline/profile_alignment.go:28`, summed over every route-bearing source file, not a per-source limit.

Source: cross-project message `01a2147a-6d14-7d93-9c98-00da08f5009c` from the Vortex project, 2026-11-25. Nature: reported. Recorded by triage on 2026-11-26.

## Addendum 2026-12-08: third report from Vortex, with a measurement

On 2026-12-08, 09:30 BRT, Vortex (commit `07a29af1d`) ran `roundfix baseline update --decision language.reader=pt-BR` with Roundfix 0.155.3. The command failed before the plan with `collect bounded HTTP route candidates: HTTP candidate source bytes exceed 2097152` (`Category: invalid`, `File changes: 0`). The message names no file, and no flag excludes a path or raises the bound. Vortex's `roundfix release plan` keeps reporting the Baseline as `action_required`.

Measured by the Supervisor session of Roundfix on 2026-12-08, 09:40 BRT, over the local Vortex checkout: the collection counts 174 files and 2,247,791 bytes, 150,639 bytes above the bound. The largest files that count are integration tests under `packages/backend/tests/integration/`; the four largest hold about 77 KB, 62 KB, 61 KB and 55 KB. The collection is `collectHTTPRouteCandidates` in `internal/baseline/profile_alignment.go`: it counts every source file under `packages/backend` in which it finds a route call, tests included, and stops at the first bound it exceeds.

This answers the open question. The four largest tests alone hold about 255 KB, more than the excess, so the route sources of Vortex stay under the bound once the tests stop counting: the bound is not too low, and the fix belongs to Roundfix.

Source: cross-project message `01a25597-7ecd` from the Vortex project, 2026-12-08. Nature: reported, with the Supervisor's measurement. Recorded on 2026-12-08 by the author of Spec 0435, which adopts this entry.
