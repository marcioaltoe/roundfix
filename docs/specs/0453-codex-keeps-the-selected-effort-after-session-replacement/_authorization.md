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

The [isolated acpx 0.24.0 measurement](measurement.md) and both Tasks cover the requested adjustment. Merge the plan after checks pass. Deliver after 0451, 0450 and 0436, in that order. The six runner and test files declared in Task 01 are outside Governed Paths, as measured with `speccheck.GovernedPath`. No tooling change, release, tag, installation or machine default change is authorized.
