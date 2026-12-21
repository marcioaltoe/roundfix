---
status: approved
granted: 2026-12-21
action: correct Codex selection verification for pre-PR review when the ACPX session record includes retained message history
consuming: 0455-codex-reviews-verify-selection-with-retained-history
paths: []
operations:
  - implement
  - commit
  - push
  - pull_request
  - merge
  - release
---

# Authorization — Spec 0455

Marcio's decision 547 came through the Praetor in ai-memory `01a29aa1-5683-7f01-8dcc-e0a8e1a8cc63` on 2026-12-21. The scope reads “Diagnóstico e correção, por PR com release, do adaptador Codex da revisão antes do PR (seleção do prompt verificada pelo sessions show). Nada mais da fila do Roundfix, sem Spec nova além da necessária para essa correção.”

The grant covers the internal adapter correction, its regression and the individual patch release with installation on the Mini. It covers no Governed Path for implementation. The release uses the version files and changelog named by the existing [release runbook](../../user-guide/release-runbook.md).
