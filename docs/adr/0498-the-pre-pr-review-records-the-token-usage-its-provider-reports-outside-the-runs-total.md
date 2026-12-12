---
status: accepted
knowledge: true
created_at: 2026-12-10T00:00:00Z
updated_at: 2026-12-10T00:00:00Z
deprecated_at: null
superseded_by: null
---

# The pre-PR review records the token usage its provider reports outside the Run's total

[ADR-0198](0198-a-run-counts-the-tokens-its-adapters-report-by-each-reports-own-scope.md) excluded pre-PR review from token accounting. The maintainer decided on 2026-12-10 (DECISÃO DE MARCIO 01a261cf) to record its provider-reported usage as a stage of delivery, shown apart from the Run's total.

A review records reported usage and prompt coverage, including unreported prompts. Reused review evidence incurs no new usage. The Run total and queue token ceiling continue to count Run usage only; no missing report is treated as zero.

## Consequences

Review usage becomes visible without changing the meaning of existing Run totals or the queue ceiling. Providers that do not report usage leave it unreported.
