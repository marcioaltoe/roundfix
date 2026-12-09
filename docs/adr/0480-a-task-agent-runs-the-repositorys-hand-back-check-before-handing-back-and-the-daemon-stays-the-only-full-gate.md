---
status: accepted
knowledge: true
created_at: 2026-12-09T18:30:00Z
updated_at: 2026-12-09T18:30:00Z
deprecated_at: null
superseded_by: null
---

# A Task Agent runs the repository's Hand-Back Check before handing back, and the Daemon stays the only full gate

ADR-0257 keeps the repository Verification out of a Daemon-assigned turn. It
measured this repository in October: agents ran the full suite 74 times, and
the Daemon's gate then failed 6 times in 125. From 02/12 to 09/12/2026 the
adopter repositories measured the other side. The repository Verification
failed at settlement in 34 of 193 Runs, 18.4 hours. In a sample of 36 of those
logs, 11 were lint, format, dead-export or architecture rules that a command of
seconds would have shown the Agent, and each one spent the single repair of
ADR-0038. On 2026-12-09 the maintainer answered the Rule Challenge on ADR-0257
with change (ai-memory `01a25bc1-a418`): "Gostei da opção de checagem curta
antes, se for possível, e focar primeiro na performance do Roundfix".

## Decision

A repository declares a Hand-Back Check: one command that runs its convention
checks, such as lint, format, dead exports and architecture rules, and runs no
test suite. It is a Baseline decision beside the two Verification tiers, it is
declared or declared absent and never satisfied by omission, and a command
equal to the repository's selected repository Verification or selected
incremental Verification is refused.

Before a Daemon-assigned Task Agent hands back, in the first turn and in the
Verification Feedback repair turn, it runs the Hand-Back Check after the whole
test units of ADR-0470, repairs what its own change broke, and records the
outcome and the seconds in one line of `## Result`. The check is bounded to 120
seconds: the Agent stops a check that passes the bound, records the overrun and
hands back.

The Hand-Back Check is the Agent's own check and never a Verification. Its
line gates nothing: the Daemon journals it at settlement and decides the Task
from the declared Verification, the repository Verification and the Settlement
Checks, as before. The Agent still runs neither the declared Verification, the
repository Verification, the incremental Verification nor the full suite.

## Consequences

A convention failure reaches the Agent while its turn is open and no longer
costs the one repair. A Task attempt pays up to 120 seconds more of Agent work,
in the first turn and again in a repair turn. A repository that declares none
behaves as before. The journalled line shows, per Run, what the check cost and
whether it passed, so the bound and the declaration can be corrected from
measured Runs.

## Alternatives

- Keep ADR-0257 as it was and have the Daemon run the convention checks during
  the turn: rejected by the maintainer's answer, and it needs a second kind of
  Verification Feedback inside one turn.
- Let the Agent run the repository Verification before handing back: rejected,
  because ADR-0257's measured cost returns.
- A Project Config key for the command: rejected, because an older binary
  refuses a Project Config that holds a key it does not know, and the Agent,
  who runs the check, already reads the Verification tiers from the Baseline.
- No bound: rejected, because a declared command that grows into a test run
  would bring back the cost ADR-0257 removed.
