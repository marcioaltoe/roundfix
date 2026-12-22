---
spec: 0455-codex-reviews-verify-selection-with-retained-history
prd: _prd.md
created: 2026-12-21
---

# Codex reviews verify selection with retained history — Technical Spec

## Executive Summary

ACPX `sessions show` returns a full, valid record including complete message history. The readback will apply the existing 1 MiB limit to all bytes other than the encoded top-level `messages` array when it reads a Codex session with explicit reasoning effort. This uses the current ACPX command and keeps its full JSON syntax check, including the history array. It retains the current process output buffering and avoids an additional copy or decode of the history contents.

## Project Constraints

- Identifier strategy: not applicable — the existing ACPX Record ID, ACP Session ID and Agent Selection values keep their validators. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the existing strict-JSON subprocess boundary supplies all evidence. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0105: "A projection therefore accepts a large advertised set and bounds what it retains"; ADR-0151: "preserving the effective model/effort and declared fallback chain". ADR-0153 and ADR-0375 are related and listed under ADR Alternatives. Source: `docs/agents/domain.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`. Spec-contained authorization record: `docs/specs/0455-codex-reviews-verify-selection-with-retained-history/_authorization.md`; bounded files: none.

## System Architecture

`internal/agent` reads the Codex selection at preparation, after a documented repair, and after prompt completion. Preparation of a continued review can also observe the stored selection through `observeSelectionCapabilities`. Apply the same Codex session response budget at both paths. The final proof still compares the record and thread to the prompt stream, validates the current model, effective reasoning effort and desired effort, and writes the receipt only on success.

## Implementation Design

### Interfaces

1. A private budget check reads the byte length of the top-level `messages` JSON array without retaining its contents or building a map of unrelated keys. Count the braces, field name, separators, whitespace outside the value and every other field against the existing cap. When the document exceeds the cap, malformed JSON still fails and only an actual array under the exact key is eligible to be excluded. Decode typed selection metadata only once the budget is satisfied. Preserve whole-document validation, including trailing content.
2. Apply this budget in `readCodexSelection` and in the explicit-effort Codex call to `observeSelectionCapabilities`. Reuse the same existing typed validation even after a large response. The exported generic parser retains its strict full-response limit, other runtimes retain their existing path, and `set` replies are still bounded by their full size.

### Data Models

None. The `acpx.session.v1` record and Agent Selection Receipt keep their current schemas.

### API Contracts

None. This restores an existing verification path through its current command and result contract.

### Surface Transcripts

None. No flags, outputs, exit conventions or command schemas change.

## Coverage Map

- Goal 1, Core Feature 1, Success Metric 1 → Codex session readback and resumed capability observation.
- Goal 2, Core Feature 2, Success Metric 2 → Existing typed selection validators, the response budget, and prompt-result finalization.

Deviations from the PRD: None.

## Absence Evidence

None. This extends the existing ACPX Runner selection boundary.

## ADR Alternatives

- ADR-0105: Keep the evidence cap and project the history away from the selection budget. A larger whole-response cap would fail again as history grows.
- ADR-0151: The configured model and effort remain the values that the Agent Selection proof must match.
- ADR-0153: not applicable — explicit provider policy is outside the adapter reading change.
- ADR-0375: not applicable — existing projection of grouped select options keeps its schema and validation.

## Integration Points

The [ACPX named session JSON reference](../../references/acpx-named-session-json.md) records the published full-record output contract and a measurement of ACPX 0.27.1. The Secondbrain source `wiki/sources/digest-roundfix-spec-0419-retomar-sessao-do-codex-com-outro-modelo-2026-11-23.md` documents why a changed model must not reuse the same reviewer session. Keep both the reuse policy and final proof independent of history size. The [upstream CLI documentation](https://github.com/openclaw/acpx/blob/main/docs/CLI.md#sessionsquery-command-output-behavior) and installed command expose the full named-session record under strict JSON.

## Testing Approach

1. Generate the large synthetic JSON history inside the fake ACPX subprocess after the first prompt. Confirm the old path fails at final readback and the corrected path proves both one completed prompt and a later continued prompt. Count prompts and inspect each receipt's actual tuple.
2. Exercise malformed history or trailing JSON, oversized non-history metadata, changed selection evidence and an unrelated runtime's unchanged budget. Use the existing test process entry points for receipt and fallback assertions. Keep the outside-evidence input separate from the synthetic fixture.

## Build Order

1. Repair and verify the two Codex named-session readers in one implementation Task.
2. Correct the memory use identified by pre-PR review and prove that unrelated top-level keys do not incur per-key allocation (depends on: 1).
3. Run the authored QA gate over the completed Tasks and outside evidence (depends on: 2).

## Risks & Considerations

A large ACPX reply still occupies the existing subprocess output buffer. The response-budget check must neither copy the history into another allocation nor publish it in errors. An unsuccessful final proof still terminates the same prompt attempt. The installation check on the Mini confirms the shipped binary version, with the next live review owned by Quaestor Legacy.

## Decisions

- Apply the budget to selection evidence in the existing adapter per decision 547. Keep the published ACPX boundary and existing runtime proof.
