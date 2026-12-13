---
status: approved
granted: 2026-12-12
action: preserve and verify the requested model and reasoning effort on the Codex session that receives the prompt after replacement and cover the observed acpx behavior in the runner tests
consuming: 0453-codex-keeps-the-selected-effort-after-session-replacement
paths: []
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
---

# Authorization — Spec 0453

The Praetor closed the plan on 2026-12-12 at 13:47 BRT in ai-memory message `01a26b27-4162-7c03-88af-e3b8a3b2add7` under the maintainer's continuous-work decision of 2026-12-01 at 21:56 BRT for known defects.

```text
Aplicado o ajuste e com os checks verdes, mescle o plano e siga até o merge da entrega, sem nova consulta. Release e instalação continuam fora deste fechamento.
```

The [isolated acpx 0.24.0 measurement](measurement.md) and both Tasks cover the requested adjustment. Merge the plan after checks pass. The December 12 approval originally placed delivery after 0451, 0450 and 0436 in that order. The six runner and test files declared in Task 01 are outside Governed Paths, as measured with `speccheck.GovernedPath`. No tooling change, release, tag, installation or machine default change is authorized.

## Decision 159 — delivery order

On 2026-12-13 at 13:20 BRT, Marcio authorized continuing 0453 after verifying its approved scope and recording this amendment in the delivery base. Praetor relayed the decision in ai-memory message `01a27035-a845-7372-9829-f9d40308f0e9`.

The December 13 decision removes the waiting condition on 0436 for 0453 and places 0453 first among the two eligible deliveries. Specs 0451 and 0450 already merged in `5062bf2f` and `9d929492`. The Task Graph has no external prerequisite. The operation list and the empty Governed Path list above remain in force. Use the same implementation, QA, review and merge checks. The decision adds no retry, spend, release, installation or activation authority. Retain the historical queue and its parked 0436 item.
