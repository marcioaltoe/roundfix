---
status: accepted
knowledge: true
created_at: 2026-12-08T12:40:00Z
updated_at: 2026-12-08T12:40:00Z
deprecated_at: null
superseded_by: null
---

# The HTTP route candidate collection stays bounded, reads no test, and names the files that exceed a bound

The Baseline collects HTTP Route Candidates from the source files of
`packages/backend` under two bounds: 256 files that hold a route call and
2 MiB for the bytes of those files. The bounds are deliberate, like the other
bounded reads of local evidence, so that a plan carries a small record of route
facts whatever the size of the repository. Vortex reached the byte bound three
times, the last with 174 files and 2,247,791 bytes on 2026-12-08, because
integration tests that call HTTP methods counted as route sources, and the
refusal named no file.

A test is not a route source. The collection enters no directory named `tests`,
`test`, `__tests__` or `e2e` and reads no file whose name holds `.test.` or
`.spec.`. Both bounds keep their values. A refusal names each bound it
exceeded, the measured files and bytes, and the five largest files that
counted, and its Next action says which files count.

A flag or a setting that raises or removes a bound, and a larger built-in
bound, were rejected: either one hides the files that should not count, and a
repository still above a bound after the test skip is a fact to look at, which
the named files make possible. A route file that lives under one of the skipped
names stops yielding candidates; that is accepted, because a candidate is a
locally observed route fact and never a policy: the repository owns its HTTP
Contract Decision (ADR-0063).
