---
status: accepted
knowledge: true
created_at: 2026-12-07T22:40:00Z
updated_at: 2026-12-07T22:40:00Z
deprecated_at: null
superseded_by: null
---

# The Recommended Profile leaves Luna and review leads with the latest Sol

The Recommended Profile of 2026-11-17 put `review` and `chore` on `gpt-6-luna`
at `max`, the cheapest model the Codex account lists. On 2026-12-07 the
maintainer decided that review leaves Luna and that every project standardizes
on the latest Sol the account lists, with a fallback on a current GPT model
that balances quality and cost (verbatim: "Pode sair do Luna também. Já está
bem ultrapassado esse 5.6.").
The snapshot of 2026-12-08 therefore recommends no Luna model.
`review` is `codex / gpt-6.2-sol / high` with the fallback `codex / gpt-6.1-sol / high`.
`chore` is `codex / gpt-6.1-terra / high`, and every other Codex selection that
named `gpt-6.1-sol` names `gpt-6.2-sol`, at the same rate.

This amends ADR-0180 in two places.
The built-in `review` profile no longer leads with a cheaper model than `general`.
It still stays on one runtime.
The Baseline semantic analysis selects `gpt-6.2-sol` and then `gpt-6.1-sol`, both at `xhigh`.
The account no longer lists `gpt-5.6-sol`, the earlier second selection. This
also amends ADR-0069, which names the two selections.

## Considered Options

- **`gpt-6.2-astra` for `review`.** Rejected: four times the rate of Sol.
- **Sol at `xhigh` or above.** Rejected until a measurement shows a gain: Luna
  ran at `max` because it was cheap.
- **A Claude fallback for `review`.** Rejected: the profile stays on one
  runtime, and a machine with only the Codex runtime keeps a fallback.
- **Leaving `chore` on Luna.** Rejected: the maintainer left Luna, and
  `gpt-6.1-terra` is the cheapest listed model that is not Luna.

## Consequences

- An input token of `review` costs twenty times what it cost on `gpt-6-luna`.
  The maintainer accepted that cost for the quality.
- The Model Catalog keeps the Luna identifiers: a repository may still
  configure them, and Roundfix only stops recommending them.
- A repository that configures its own profiles is unaffected until it adopts
  the snapshot, and the Update Check names each profile that differs.
