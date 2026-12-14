---
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
prd: _prd.md
created: 2026-12-12
---

# Codex keeps the selected effort after session replacement — Technical Spec

## Executive Summary

An explicit prompt model suppresses acpx's replay of saved effort in the [paired measurement](measurement.md). Preserve both controls on the named session and check what reached the actual prompt before returning success.

## Project Constraints

- Identifier strategy: applicable — correlate the existing ACP session ID with the named Agent Session. No identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the runner uses the existing local acpx process and credentials unchanged. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0037: "passes both explicitly for every Agent Session". ADR-0140: "An empty Default Reasoning Effort is itself a valid selection". ADR-0049, ADR-0093, ADR-0217 and ADR-0344 are accounted for under ADR Alternatives. Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: not applicable — only Go runtime code and its tests change. No Governed Path, dependency, settings file or Verification change. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`.

## System Architecture

Keep the change in ACPXRunner. The named Agent Session survives a change of ACP thread. Its cached assignment identifies the target. Neither that cache nor the first session/update proves which thread received work. Scope the change to prepared Codex sessions with independently selected nonempty effort, including custom commands identified by runtime ID. Keep disposable proof, model-managed effort, other adapters and unprepared calls unchanged.

## Implementation Design

### Interfaces

1. During live setup save the adapter model explicitly, even when already current, then set reasoning_effort using the existing advertised option checks. Preserve the model on ensure. Require the same `acpxRecordId` across setup. Each command may return a different `acpxSessionId`. The model_set acknowledgement alone proves no pair. Require both effective values together in the final effort response’s `configOptions` and bind them to its `acpxSessionId`. After access setup and immediately before each work prompt, including a reused session, read the named session through the existing bounded sessions show path with the same cwd and environment. Require `acpxRecordId`, `acpSessionId` (the sessions show spelling), `acpx.current_model_id`, the effective model and effort in `acpx.config_options` and the desired effort in `acpx.desired_config_options.reasoning_effort` to agree with the live assignment. If identity changes or state drifts, reapply model then effort once on the same named record and read back once. Require the final set ID to match that readback and the exact pair to hold or fail before sending work. Never combine values across IDs. Refuse changed record, missing identity or malformed evidence. Keep cancellation and setup budgets.
2. Omit --model only from the prompt built for that verified pair. Keep the agent command, named session, access flags, stdin and working directory. acpx can silently skip a saved value at acceptsSavedConfigValue when the new catalogue rejects it. Do not treat successful setup or command exit as replay evidence.
3. In readPromptStream correlate the actual session/prompt params.sessionId with this invocation's successful ACP responses by request ID and session identity. Track only bounded selection fields. Establish identity and an invocation-local lifecycle generation from successful session/new, resume or load acknowledgements: a new result establishes its returned ID, while resume/load establishes its request's ID. Keep this established identity and generation separate from the observed selection pair. A successful option reply can prove a pair only when its request was sent for the already established identity in the current generation and its reply still belongs to that generation. Reject unknown identities and replies to requests sent before establishment or before replacement, even if their IDs or a later readback appear to match. A lifecycle acknowledgement is eligible only when its pending request was sent in the current generation; a stale acknowledgement cannot establish or reopen a superseded ID or advance the generation, including when an ID is reused. Replacement invalidates the prior pair and all pending prior-generation replies, including lifecycle replies. Use the latest complete effective configOptions before the prompt. A new thread must supply fresh matching model and effort. For an unchanged ID allow a matching live snapshot when no configuration change intervened. Invalidate stale state on replacement, conflicting update, failed or ambiguous assignment. Check the named session again after the command for that same prompted ID and effective pair. A later snapshot cannot repair contrary or missing replacement evidence. Retain the proven ID for the next turn only after successful verification.
4. Parse the typed fields of every relevant lifecycle, option and prompt message successfully before using any of its fields as proof or to suppress a failure. Reject malformed or partial proof data, even when a readable identity or matching field was decoded before the error. Valid notifications unrelated to selection remain unaffected.
5. Gate every otherwise successful return in RunPrompt, including parsed transport anomalies and read-only permission outcomes. Preserve the original process, authentication, prompt, provider and cancellation errors and their diagnostics; partial evidence must not replace or suppress them. Return the prompted ACPSessionID and publish the existing applied selection receipt with observed effort only after proof. On missing, malformed, ambiguous or contrary evidence retain work and usage, report the stage and bounded requested and observed selection or missing field, and return a terminal error outside automatic fallback and retry, without a receipt. Never resubmit that work. For a parsed result with a competing protocol or provider failure and an infrastructure exit such as exit 4, classify the infrastructure exit first; do not let either stream failure or the parsed result hide it. Preserve cancellation precedence, original normal process, protocol and provider failures, the actually allowed parsed transport anomaly and the supported read-only outcome. Selection rejection diagnostics carry the stage, validated bounded selection fields and a typed error code, never adapter-supplied message text; the rejection remains observable. No new raw log, prompt, tool arguments, credentials or home directory scans.

6. For the prepared Codex flow only, resolve competing outcomes in this order, before any proof-gated success or receipt:
   1. True cancellation (context cancellation or exit 130) returns the existing stop outcome, even with a parsed result or another failure.
   2. A typed infrastructure exit (the existing infrastructure classifications, including exit 4), timeout (exit 3), or permission failure (exit 5) wins over a parsed result and correlated protocol or provider failure. Return its existing typed failure and no receipt. The sole exit-5 exception is a parsed `end_turn` on a non-inert read-only request, and only when no correlated protocol or provider failure competes; retain the existing permission-refused outcome and require selection proof before success.
   3. For all remaining exits, a correlated protocol failure or provider failure remains a failure even with a parsed result; preserve its classification and useful diagnostic. With neither, the previously supported parsed exit-1 transport anomaly remains eligible for success, subject to selection proof. Other nonzero or non-exit wait failures retain their existing failure routing; zero exit still requires a valid parsed result and selection proof. A parsed result alone never turns timeout, permission denial outside the exact exception, or infrastructure into success. Preserve output and usage on failure; never issue a receipt or resubmit work after submission.
7. For a rejected `set_model` or `set_config_option` response without a parsed prompt result, retain the existing failure routing and type, with the safe selection step and numeric error code observable. Sanitize the relevant public error, structured protocol failure description and emitted events so adapter response and stderr text cannot carry a synthetic marker through any of those surfaces. Do not log real response material. Keep ordinary authentication, prompt and provider failure classification and diagnostics intact; apply this protection only to selection rejection in the prepared flow.

### Data Models

Invocation-local evidence and runner-owned live session state only. Clear identity with the existing session cache. No persistent schema change.

### API Contracts

None. The runner retains its existing result, failure and Run Event interfaces.

### Surface Transcripts

None. No command or interactive flow changes.

## Coverage Map

- Goal 1 → ACPXRunner setup and prompt arguments
- Goal 2 → ACPXRunner result and receipt
- Core Feature 1 → live selection validation
- Core Feature 2 → prompt stream correlation and result check
- Success Metric 1 → replacement matrix and receipt assertions
- Success Metric 2 → fake acpx prompt counts

Deviations from the PRD: None.

## Absence Evidence

None. All changes extend the current runner, selection parser and fake acpx harness.

## ADR Alternatives

- ADR-0037: keep explicit settings on the named session and reject silent defaults or machine configuration edits.
- ADR-0140: keep exact advertised proof and skip effort assignment for model-managed reasoning.
- ADR-0049: not applicable — no profile precedence or chain changes.
- ADR-0093: not applicable — the citation checker stays unchanged.
- ADR-0217: not applicable — Cursor is outside this fix.
- ADR-0344: not applicable — disposable proof cleanup stays unchanged.

## Integration Points

Use acpx sessions show and the current prompt's JSON-RPC stream. Codex rollouts supplied independent corroboration for the measurement only.

## Testing Approach

Drive the public runner through the fake acpx process. Replay the two observed sequences, including an earlier unrelated session/update, and vary one field at a time. Establish red controls against audited implementation `dd0e6730`: an option reply for an unestablished identity; a pending old-generation reply after replacement, both with apparently matching readback and zero receipts required; authentication failure without a result and a correlated prompt error, preserving original type and diagnostic with zero receipts; and malformed relevant parameters containing a readable identity, which must not supply proof or suppress a failure. Demonstrate that these controls detect the corresponding defects on that base, then pass them after correction. Positive controls cover stable sessions, legitimate replacement with complete fresh replay, valid typed fields and unrelated notifications, valid parsed result with nonzero process exit, and valid read-only outcomes. Assert prompt counts, original outcomes, effective selection and receipts; retain existing coverage. For the second recovery, demonstrate hermetic negative controls on `0b4098be`: a delayed lifecycle acknowledgement after confirmed replacement, with matching readback and no receipt; a parsed result with infrastructure exit 4 and a competing protocol error, and separately a provider error, each classified as infrastructure with no receipt; and a selection rejection with a synthetic marker in adapter text, asserting that neither public error nor receipt contains it while typed code and safe operational context remain observable. Run these controls and the previous recovery controls on the correction, alongside stable sessions, valid resume/load, legitimate replacement, delayed option rejection, allowed parsed anomaly, read-only outcome, cancellation and original normal failures. Assert one submitted prompt, no re-prompt and no receipt on every failed proof or error. Run the runner package tests after correction. Fresh terminal QA exercises these regressions and compares traces with the independent measurement offline; no live provider is used for proof.

For the third recovery, reproduce timeout (3) and permission denial (5), each with a parsed result and otherwise valid selection proof, against review `afa5266e` using offline fixtures; both must fail without a receipt on the correction. Cover each with competing correlated protocol and provider failures, and exercise true cancellation against each competing failure. Check the exact read-only `end_turn` exception, its non-read-only, inert and non-`end_turn` boundaries, and its competing-failure cases. Preserve infrastructure exit 4, parsed exit-1 anomaly, zero-exit success and failure, normal provider and protocol failures, and all prior evidence and controls. For both option operations, reproduce rejection before a parsed prompt result on `afa5266e` with a synthetic marker in response and stderr, then exercise it on the correction; assert the existing failure type and routing, safe step and numeric code, marker absence from public error, structured protocol description and events, and zero receipts. Assert retained work and usage where present, one submitted prompt and no retry after submission. Run the identical earlier regression matrices on the correction, and independently verify effective model and effort in the replacement session against both measurements. Fresh terminal QA repeats these offline checks and records red-to-green evidence without changing earlier reports.

For decision 202, fresh QA also independently reproduces the terminal selection-rejection contracts at the runner and CLI: safe step and numeric code survive in CLI diagnostics even when prompt-size classification wins, with no adapter marker; prompt-sent indication remains accurate when the prompt appears late; timeout exit 3 and permission exit 5 retain their typed routing with and without work. Check one attempt with tokens, retained work and usage where present, no receipt, fallback or retry in the terminal case, and legitimate ordinary retry, fallback and failure cases. Exercise the corrected selection macro with its actual session identity. Compare all five imported file blobs with `c6366516` through Git ancestry, build a fresh binary, rerun existing focused tests, and retain every older QA report. Both external replacement measurements and the effective model and effort of the prompted replacement remain required. Separately, the Supervisor reruns the independent 32-case F2 matrix and older matrices on the official head, alongside full applicable verification.

## Build Order

1. Task 01 (completed): preserve the pair and prove the prompted session together. Omitting the flag alone leaves a silent replay failure undetected; retain its settlement and prior QA as historical evidence.
2. Task 03, corrective backend (depends on: 1): implement and verify F1–F3 above, including red controls on `dd0e6730` and positive controls after the correction. Limit implementation and tests to `internal/agent/codex_effort.go`, `internal/agent/codex_effort_test.go`, `internal/agent/acpx_runner.go` and, if needed for the existing mock, `internal/agent/acpx_runner_test.go`.
3. Task 04, second corrective backend (depends on: 2): address the three distinct findings of review `2536ece6` together using Interfaces 3–5 and the second-recovery controls above. Keep the ordinary implementation and fixture paths bounded to those listed for Task 03; preserve its completed settlement and evidence. Demonstrate negative controls against `0b4098be`, then run them and the previous controls against the correction. No protected paths or configuration changes.
4. Task 05, third and final corrective backend (depends on: 3): implement Interfaces 6–7 and the third-recovery controls above in only `internal/agent/codex_effort.go`, `internal/agent/codex_effort_test.go`, `internal/agent/acpx_runner.go` and `internal/agent/acpx_runner_test.go`. Demonstrate the new red controls on `afa5266e` and run the new and identical earlier matrices on the corrective commit. Preserve settled Tasks 01, 03 and 04, their interfaces and evidence; no protected paths or configuration changes.
5. Task 02, terminal QA (depends on: 1, 2, 3, 4): reopen QA and obtain fresh acceptance on the corrective commit, exercising all approved PRD rows, both independent measurements, prior matrices and the third-recovery controls, including effective replacement-session model and effort. Preserve previous reports and review dispositions. Bind each of the two findings from review `afa5266e` exactly once as fixed by that commit. The official Correction Review is spent: after QA acceptance and valid dispositions use only the normal `ceiling-closed` route under the unchanged ceiling of 2; create no reviewer and change no limit. Retain archive, repository gate and CI through merge under the existing grant. If closure is refused or another blocker arises, stop and return it to Praetor; do not start another review or parallel Run.

Steps 4–5 describe the third recovery and remain historical. Decision 202 adds the following current handling; it does not erase the settled corrections or the original C3 task.

6. Task 06, incorporation evidence (depends on: 4): on the same official idle item `d57d21194f925c9953e239e298531388df0d5b62`, first confirm effective upstream base `58f01c5efb70755abf19ba90f84b08a9193352b4` and the supported path. Preserve direct ancestry and fast-forward the item once to incorporate exactly `195c9dc7`, `8b7b4395`, `c77d0561` and `c6366516c818f4f9396b8d53cc929e0590c35ef8`. The imported chain changes only `internal/agent/acpx_runner.go`, `internal/agent/codex_effort_test.go`, `internal/cli/implement_test.go`, `internal/cli/review.go` and `internal/cli/review_selection_retry_test.go`. Record the four commits and all five exact file blob identities and their equivalence in `task_06.md`; validate focused versioned controls. The official task makes no new production, test or configuration changes.
7. Task 02, terminal QA (depends on: 6 and the settled earlier tasks): the Supervisor uses the public reopen operation for fresh QA in the one recovery Run. Apply all existing QA requirements and the decision 202 controls above. After accepted QA, record F1 and F2 individually, exactly once each, against their real reviewed head `afa5266e`, binding each to the incorporated correction and preserving existing dispositions. With the configured round ceiling still 2 and the official Correction Review already spent, use the established mechanical `ceiling-closed` closure before archive, repository gate, PR, CI and merge; create no reviewer or extra attempt. Stop on any refusal or new finding and return the cause to Praetor.

## Risks & Considerations

A replacement during the command may already have done work by the time a mismatch becomes visible. Preserve output for inspection. The six Go paths in Task 01 each returned false from speccheck.GovernedPath in a read-only Go overlay probe. No protected files are needed.

## Glossary

None.

## Decisions

Use the Supervisor's paired measurement and the scope recorded in the PRD. Secondbrain and Exa were unavailable.

Corrective plan: decisions 138 and 159 and Praetor coordination `01a27063-39dd-79c0-bcc5-6d1fd665b391`; approved plan SHA-256 `e49a90ffc0dfe83934657cca172e8776fd4c36218ecb0959d9080d3ce74ed8a1`. This bounded correction adds no public scope or authority. Indexus and Exa MCP tools were unavailable for this amendment; no external evidence is claimed.

Second recovery: decisions 138 and 159, coordination `01a27091-8652-7292-9608-01667e04b8d8`, approved plan SHA-256 `e39639ef2cfbd98e486f0c381be62e0d34099947523ddb13606e16603448729a`; review `2536ece6`, source `0b4098be`. This amendment adds no scope or authority. Indexus and Exa MCP tools are unavailable in this session; no external validation is claimed.

Third and final recovery: decisions 138 and 159, Praetor coordination `01a27236-19ab-7811-af39-06a3e53808a8`, approved plan SHA-256 `36d21a6738ebd16037ff077e9cf2d3e6ce539a6ef4837d62830801a3c8ccfc97`; correction review `afa5266e`, source `578206df`. The existing correction review is spent; this amendment adds no authority or wider scope.

Fourth official recovery: decision 202, ai-memory `01a2747e-4f9c-7403-bd6b-ee1812916ff5`, grants exactly one additional official recovery through merge under the existing limits. The earlier third/final authorization remains history. This decision grants no override, expanded scope, additional attempt, release or configuration change. Preserve the backup and host window, including withdrawal from dev by 15 December 2026 at 23:59 BRT; stop if the supported incorporation, limits or window cannot be met. Keep 0438 conditional on the actual merge of 0453 and its own authorization; do not launch 0438 on dev. Report stage, proof identifiers and blockers to Praetor.
