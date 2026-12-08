---
status: accepted
knowledge: true
created_at: 2026-12-08T00:52:17Z
updated_at: 2026-12-08T00:52:17Z
deprecated_at: null
superseded_by: null
---

# The review selection is the latest Sol at low effort

ADR-0461 left the `review` selection of the Recommended Profile to a
measurement. On 2026-12-07 the pre-PR review ran on eight merged Pull
Requests, each with a defect that a later Pull Request fixed, on three
candidates. `gpt-6.2-sol` at `low` found two of the eight known defects and
17 real findings in all, with 16 findings of noise, at about 5.8 credits and
103 seconds per Pull Request. `gpt-6.1-terra` found none of the eight at
`medium` or at `high`, with 5 and 7 real findings and 2 and 3 of noise, at
about 1.4 credits and 48 seconds per Pull Request. All three missed six of
the eight.

The same day the maintainer chose "Sol low (Recomendado)" (decision
`01a2531d`).
The snapshot of 2026-12-09 recommends `codex / gpt-6.2-sol / low` for `review`, with the fallback `codex / gpt-6.1-sol / high`.
After that snapshot the Recommended Profile names no Luna model.

This amends ADR-0461, whose snapshot kept `review` on `gpt-6-luna` at `max`.

## Considered Options

- **`gpt-6.1-terra` at `medium` or `high`.** Rejected by the maintainer: a
  quarter of the cost, half the time and less noise, but none of the known
  defects and fewer than half of the real findings.
- **A fallback on another runtime or model family.** Rejected: the fallback
  stays the previous Sol at `high` on the Codex runtime, because every review
  selection must use the pre-PR review provider's runtime.
- **Keeping `gpt-6-luna` at `max`.** Rejected in ADR-0461: the maintainer
  left Luna.

## Consequences

- A review costs about four times what it would cost on Terra.
- About half of the findings Sol reported were noise, and the review's own
  validation dismissed none of them.
- The `low` effort is deliberate. No higher effort of Sol was measured; a
  later measurement changes the selection through a new snapshot.
- A repository that configures its own `review` profile keeps it until it
  adopts the snapshot, and the Update Check names it.
- The Model Catalog keeps the Luna identifiers.
