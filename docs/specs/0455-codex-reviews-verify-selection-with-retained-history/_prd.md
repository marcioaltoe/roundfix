---
spec: 0455-codex-reviews-verify-selection-with-retained-history
status: active
created: 2026-12-21
surfaces: [backend]
type: fix
---

# Codex reviews verify selection with retained history

## Problem

The Codex reviewer answered the Pre-PR Review of Quaestor Legacy Spec 0167, but the final selection proof reported `malformed sessions show`. ACPX returns the full session record and its accumulated messages. The 1 MiB limit meant for selection evidence rejects the whole response when that history grows. The same shape can block preparation of a continued Pre-PR Review before its next prompt.

## Project Constraints

- Identifier strategy: not applicable — preserve existing Agent Session and Agent Selection identifiers. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the existing local ACPX command uses the established runtime and adds no endpoint or credential access. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0105 bounds retained capability evidence and ADR-0151 preserves the configured independent review selection. ADR-0153 and ADR-0375 are related and that relationship is addressed in the TechSpec. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`. Spec-contained authorization record: `docs/specs/0455-codex-reviews-verify-selection-with-retained-history/_authorization.md`; bounded files: none.

## Goals

1. Complete Codex selection verification when a valid named session record carries large history.
2. Keep the existing review refusal when the session or effective selection cannot be proven.

## Core Features

1. Verify the same Agent Session and Agent Selection before and after the prompt, including continued reviews, with valid `messages` history that exceeds the capability evidence limit.
2. Retain the evidence budget for other response bytes. Refuse malformed JSON, oversized evidence and mismatched identity, model or effort. A failed final proof cannot start a fallback prompt.

## Non-Goals

Changes to ACPX, review profile policy, session reuse policy, client repositories, other runtimes and the Roundfix delivery queue are outside this Spec.

## Success Metrics

1. A process regression completes the first Codex prompt and one prompt on the same continued session with `sessions show` JSON larger than 1 MiB. Each successful prompt emits the expected Agent Selection Receipt.
2. Process and parser tests prove that malformed responses, oversized evidence, and selection mismatches still fail. The final proof never submits a second prompt to recover from a failure.

## Unreachable Acceptance

None.

## Glossary

None.

## Decisions

- 2026-12-21: What should Roundfix do about the review failure? — Decision 547, relayed by the Praetor in ai-memory `01a29aa1-5683-7f01-8dcc-e0a8e1a8cc63`, authorizes the adapter diagnosis and correction, a regression-tested pull request and installation of the resulting release on the Mini. The Quaestor Legacy recovery needs a valid review by 2026-12-27 16:00 BRT. The Praetor asked for a forecast if the corrected release cannot be installed by 2026-12-24.

The [adopted finding](references/2026-12-21-codex-review-session-history-exceeds-the-selection-response-limit.md) records the failure and the measured session shape.
