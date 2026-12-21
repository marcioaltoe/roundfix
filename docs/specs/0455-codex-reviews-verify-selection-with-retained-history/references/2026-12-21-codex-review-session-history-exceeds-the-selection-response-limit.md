---
status: done
created_at: 2026-12-21
updated_at: 2026-12-21
---

# Codex review — a completed prompt fails final selection verification (2026-12-21)

Praetor reported the blocked pre-PR review of Quaestor Legacy Spec 0167 and relayed Marcio's decision 547 in ai-memory message `01a29aa1-5683-7f01-8dcc-e0a8e1a8cc63`. The decision authorizes diagnosis, a regression-tested adapter fix through a pull request, and installation of its release on the Mini.

## 1. The completed review fails when Roundfix rereads the named session

- Symptom and evidence. The review record has `outcome: blocked` and reason `review runtime failure: Codex prompt selection could not be verified during malformed sessions show`. The answer was saved. A read-only `sessions show` of the same working directory and named session with ACPX 0.27.1 exited 0 and returned a valid 1,375,799-byte JSON document. Its literal keys include `"schema":"acpx.session.v1"` and `"messages":[`. The compact value of `messages` occupies 1,328,962 bytes, and the `acpx` value occupies 44,775 bytes.
- Root cause. `readCodexSelection` applies the 1 MiB capability-response limit to the entire session record before unmarshaling it. ACPX grows the top-level message history across the review, so the data unrelated to selection triggers the same error as invalid JSON.
- Action. Scope the fix to the Codex selection readback used by pre-PR review. Prove that large valid history can accompany a matching record, thread, model and effort, and preserve rejection when the selection evidence is invalid.

## Addendum — 2026-12-21 — Spec adoption

Spec 0455 adopts the finding and records the regression and release obligations.
