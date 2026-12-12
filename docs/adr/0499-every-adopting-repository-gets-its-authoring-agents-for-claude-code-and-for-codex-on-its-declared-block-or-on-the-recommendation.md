---
status: proposed
knowledge: false
created_at: 2026-12-11T22:48:49Z
updated_at: 2026-12-11T22:48:49Z
deprecated_at: null
superseded_by: null
---

# Every adopting repository gets its authoring agents for Claude Code and for Codex, on its declared block or on the recommendation

ADR-0401 generates the authoring subagents only from a block a repository declares, and ADR-0464 added the Codex harness for a repository that declares it and authors only with Codex. A measurement of 2026-12-10 on codex-cli 0.174.0 refuted two premises of ADR-0464: Codex refuses a hyphenated name, and a file in a project's Codex agents folder was not an agent by itself. On 2026-12-11 the maintainer decided that a project works with Codex as the session that authors, as it does with Claude Code, and that this holds in every adopting repository and not only in one that authors with Codex alone (DECISÃO DE MARCIO, ai-memory `01a2672f` and `01a2673f`, relayed by the Praetor).

## Decision

- **Both sets, everywhere.** Skill installation for a project and the skills stage of `roundfix baseline update` generate both sets in every repository, whatever its Project Config declares. One set is the Claude Code subagents that ADR-0401 and ADR-0460 name. The other is the Codex Roles: one role file for each Author Subagent, and one for the Research Subagent and the Reader Subagent only under the condition ADR-0464 set for them.
- **The declared block wins, else the recommendation.** Each harness is decided on its own. A declared block is generated exactly as declared, and Roundfix fills no entry it leaves out. A harness with no block is generated from the Recommended Authoring Declaration of the installed Roundfix for that harness.
- **One source.** The instructions of a role are the same text in both harnesses, kept once in Roundfix, and no adopter edits a skill or a generated file to author with either harness.
- **The name of a Codex Role.** A Codex Role's name holds only lowercase letters, digits and underscores, because Codex refuses any other. It is derived from the Claude Code subagent's name by one fixed rule, and the phase commands print the name a session starts.
- **The reports.** No report calls a harness without a block a problem, and none asks a repository to add one. Each report says which harness follows the recommendation, and still names installed files that do not match what is in effect.
- **What does not follow the generated files.** The Declared Skill Header of ADR-0401 and the settings entry of ADR-0493 are written, as before, only for a repository that declares its Claude block. Both conditions stay a declared `skills.authoring.claude` block.

This amends ADR-0401, where a repository that declares nothing kept every byte; ADR-0415, whose warning and block to add no longer apply to a harness without a block; ADR-0447, whose list of the files a Roundfix update changes gains the Codex Roles; and ADR-0464, in the name of a generated Codex agent and in the sentence that a repository which declares only the Codex harness authors only with Codex.

## Considered options

- **Each harness generated only from its own declared block.** Rejected by the maintainer: every repository would need an edit of its Project Config before a Codex session could author in it.
- **One declaration without a harness, translated by the table of equivalent models.** Rejected: it changes the contract of the Claude block, which repositories already declare, to save one optional block.
- **A key that turns a harness off.** Not added: nobody asked for one, and a role file that no session starts costs nothing.

## Consequences

A repository that declared nothing gains generated files at its next skill installation or Baseline update. The models of a harness without a block change when a new Roundfix brings a new recommendation, at the next installation; a repository that wants its models fixed declares the block, and a declared block is never changed by Roundfix. The Codex Roles load only on a Codex that reads a project's roles and only in a trusted folder, which ADR-0500 covers.
