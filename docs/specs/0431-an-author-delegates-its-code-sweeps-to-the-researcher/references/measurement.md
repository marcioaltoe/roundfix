# Measurement — authoring cost before and after delegation

Measured by the Supervisor session from the harness transcripts (Claude Code subagent JSONL). "Calls" counts distinct model responses of the Author Subagent; "max context" is the largest prompt (input plus cache read plus cache creation) of one call; the Research Subagent's own calls run on sonnet and are not counted as author calls.

## Before (Praetor, ai-memory message 01a25279, 2026-12-07 18:59 BRT)

| Project / phase | Model | Calls | Own Bash | Delegations | Max context | Duration | Continuations |
|---|---|---|---|---|---|---|---|
| Project A, TechSpec 0138 | fable | 116 | 224 | 10 | 367k | 43 min | — |
| Project B, TechSpec 0178 | fable | 72 | 68 | 3 | 360k | 26 min | 0 |
| Project B, PRD 0178 | fable | 31 | — | — | 287k | — | 4 |
| Project C, PRD/TechSpec 0049, 0050 | fable | — | — | — | >200k | — | several |

## After: this Spec's own authoring (2026-12-07, rule of DECISÃO 01a2527a-5f3f applied by the brief)

| Phase | Model | Calls | Own Bash | Own Read | Delegations | Max context | Duration | Continuations |
|---|---|---|---|---|---|---|---|---|
| PRD | fable | 15 | 8 | 3 | 2 | 160k | 8.4 min | 0 (one scope message queued before it ended) |
| TechSpec | fable | 19 | 13 | 1 | 4 | 194k | 11.3 min | 0 (one grant message queued) |
| Tasks | opus | 19 | 15 | 2 | 1 | 193k | 7.5 min | 0 |

Own Bash includes the required Roundfix commands (phase start, spec check, spec judge) and the file writes made with the shell; the authors reported 9, 9 and 9 own reading or searching calls, within the budget of 20.

## Reading

- TechSpec: 19 calls against 72 and 116 (−74% and −84%); max context 194k against 360k and 367k (−46%); 11 min against 26 and 43.
- PRD: 15 calls against 31; max context 160k against 287k; no continuation against 4.
- Since each call rereads the whole context, the Fable tokens of a phase scale roughly with calls × average context: for the TechSpec about 19 × ~150k ≈ 2.9M against 72 × ~250k ≈ 18M (Project B), about −84%.
- Quality: every phase passed `roundfix spec check --strict` at its stage with no findings, and the documents hold every section their skills require. A content comparison with a document authored the old way on the same Spec is not available; the post-release measurement on a project's next Spec (PRD Unreachable Acceptance) completes it.
