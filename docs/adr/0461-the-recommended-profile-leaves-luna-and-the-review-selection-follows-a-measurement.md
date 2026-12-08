---
status: accepted
knowledge: true
amended_by: [ADR-0463]
created_at: 2026-12-07T22:40:00Z
updated_at: 2026-12-08T00:52:17Z
deprecated_at: null
superseded_by: null
---

# The Recommended Profile leaves Luna and the review selection follows a measurement

The Recommended Profile of 2026-11-17 put `review` and `chore` on `gpt-6-luna`
at `max`, the cheapest model the Codex account lists. On 2026-12-07 the
maintainer decided that review leaves Luna and that every project standardizes
on the latest Sol the account lists, with a fallback on a current GPT model
that balances quality and cost (verbatim: "Pode sair do Luna também. Já está
bem ultrapassado esse 5.6.").
The snapshot of 2026-12-08 therefore recommends no Luna model outside `review`.
`chore` is `codex / gpt-6.1-terra / high`, and every other Codex selection that
named `gpt-6.1-sol` names `gpt-6.2-sol`, at the same rate.

The `review` selection keeps its 2026-11-17 values in that snapshot. Later on
2026-12-07 the maintainer answered "Medir e decidir (Recomendado)" (decision
`01a252e5`): the model and the effort of review stay open until a measurement
runs review on `gpt-6.2-sol` at `low` and on `gpt-6.1-terra` at `medium` and
`high` over the same five to ten merged Pull Requests with known defects, and
the maintainer chooses the selection from its table of correct findings,
noise, cost and time. A later snapshot, delivered by its own Spec, carries the
chosen selection.

**Amended by ADR-0463 (2026-12-07).** The maintainer chose `gpt-6.2-sol` at
`low` from the measurement. The snapshot of 2026-12-09 recommends
`codex / gpt-6.2-sol / low` for `review`, with the fallback
`codex / gpt-6.1-sol / high`, and names no Luna model.

This amends ADR-0180 in two places.
The built-in `review` selection is the one the maintainer chooses from the
review measurement; it no longer has to lead with a cheaper model than
`general`, and it still stays on one runtime.
The Baseline semantic analysis selects `gpt-6.2-sol` and then `gpt-6.1-sol`, both at `xhigh`.
The account no longer lists `gpt-5.6-sol`, the earlier second selection. This
also amends ADR-0069, which names the two selections.

## Considered Options

- **`gpt-6.2-astra` for `review`.** Rejected: four times the rate of Sol.
- **Fixing `review` on `gpt-6.2-sol` at `high` before a measurement.**
  Rejected by the maintainer on 2026-12-07: no measurement says whether Sol at
  a low effort or Terra at a higher one reviews better.
- **Waiting for the measurement before shipping the rest of the snapshot.**
  Rejected: the other selections and the Doctor checks do not depend on which
  review candidate wins.
- **A Claude fallback for `review`.** Rejected: the profile stays on one
  runtime, and a machine with only the Codex runtime keeps a fallback.
- **Leaving `chore` on Luna.** Rejected: the maintainer left Luna, and
  `gpt-6.1-terra` is the cheapest listed model that is not Luna.

## Consequences

- Until the later snapshot, `review` still runs on `gpt-6-luna` at `max`.
- Leaving Luna will raise the cost of an input token of `review`: ten times on
  `gpt-6.1-terra` and twenty times on `gpt-6.2-sol`, against `gpt-6-luna`.
- The Model Catalog keeps the Luna identifiers: a repository may still
  configure them, and Roundfix only stops recommending them.
- A repository that configures its own profiles is unaffected until it adopts
  the snapshot, and the Update Check names each profile that differs.
