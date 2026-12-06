---
type: feature
status: open
created: 2026-12-06
spec: null
reason: null
---

# roundfix runs does not show the Codex weekly usage

## Symptom

On 2026-12-01 the maintainer saw 94% of the ChatGPT Pro weekly Codex limit unused and could not tell from Roundfix whether the limit had reset or the Runs underused Codex. The read-only investigation of 2026-12-05 had to mine `~/.codex/sessions/**/rollout-*.jsonl` for the `rate_limits` records (primary and secondary `used_percent`, `resets_at`) that Codex already reports in every session's token-count events, and found two resets outside the weekly cycle (2026-12-02 and 2026-12-03).

## Expected

The Run Database keeps the last `rate_limits` reading of each Codex Agent session next to its token usage, and `roundfix runs` (or `roundfix deliver status`) shows the weekly window's used percent and reset time, so a maintainer sees the quota without reading session files.

## Source

The Praetor's continuous-work candidate (b) of 2026-12-06 (ai-memory message `01a24ba7-d816-78f2-b71c-37eeffbba816`), from the investigation the Roundfix session delivered on 2026-12-05 (message `01a248ca-9b57-76a2-8722-8293658c117a`). Nature: measured.
