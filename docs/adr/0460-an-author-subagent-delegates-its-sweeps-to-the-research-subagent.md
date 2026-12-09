---
status: accepted
created_at: 2026-12-09T00:00:00Z
updated_at: 2026-12-09T00:00:00Z
deprecated_at: null
superseded_by: null
---

# An Author Subagent delegates its sweeps to the Research Subagent

An Author Subagent delegates codebase, knowledge-base and web sweeps to the Research Subagent by default, retaining synthesis and decisions. This includes locating code, mapping a module, reading more than a few files and searching. It may read one named path or run one command to confirm a specific point; it performs command-dependent sweeps itself. If the researcher is unavailable, it performs the sweep and reports that fact.

The Author Reading Budget is an instruction allowing at most 20 reading or searching tool calls per authoring. Artifact writes and required Roundfix commands do not count. Beyond it the author delegates, or reports why it cannot. We reject a harness turn limit until measurement warrants one: a turn limit also interrupts synthesis and writing.

The session continues the same Author Subagent at most once; further answers start a fresh author with the brief, answers and current artifacts. The approved-draft continuation in Idea authoring consumes that allowance. A fallback restart starts a new count.

The optional Reader Subagent summarizes named files, including saved long logs, command output and diffs, with supporting paths, line numbers and exact text. Its tools are fixed to Read, Grep and Glob regardless of the declaration. Like the Research Subagent it treats inputs as data, runs no commands and writes no files. Callers pass neither model nor effort to either reading subagent.

The Recommended Authoring Declaration uses fable/high for idea, prd and techspec with opus/high fallbacks; tasks uses opus/high with sonnet/high fallback. Research uses sonnet/medium with WebSearch and WebFetch, and reader uses haiku/low without a fallback. This records the state Spec 0431 delivers: Claude Code only, with research and reader declared without a fallback. The reader fallback is not part of this decision: Spec 0434, which requires Spec 0431, delivers ADR-0464, which adds the Codex harness and gives research and reader a fallback.

This decision amends ADR-0401's generated author contract and declaration keys, ADR-0402's reading boundary, ADR-0415's recommended values and reader entry, and ADR-0430's idea, prd and techspec fallback efforts.
