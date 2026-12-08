---
status: accepted
knowledge: true
created_at: 2026-12-07T22:40:00Z
updated_at: 2026-12-08T00:30:00Z
deprecated_at: null
superseded_by: null
---

# Doctor compares the Authoring Model Declaration and Claude's auto-compact window with the recommendation

ADR-0415 made the Doctor Command print the Recommended Authoring Declaration
only when a repository declares none, so a declaration with other models or
efforts was never reported, and nothing reported the auto-compact window that
Claude uses for those models. On 2026-12-07 the maintainer asked for a check,
in each repository, that compares the models, the effort of each phase and
Claude's auto-compact with the standard and points out what is off.

Doctor warns when a declared model, reasoning effort or fallback differs from the Recommended Authoring Declaration, and names each phase and field.
The warning also names, as not declared, a phase or a fallback that the
recommendation has and the declaration leaves out. ADR-0401 lets a repository
declare only some phases, so that item is advice: the declaration stays valid
and the item never fails Doctor. ADR-0430 compares no undeclared fallback
because its comparison is a repository contract test, which fails; Doctor's
item only reports the gap.
Doctor also warns when the user's Claude settings give a Claude model that the repository uses no auto-compact window, or one above the Recommended Auto-Compact Window.
That window is 300,000 tokens for every Claude model, the size the maintainer
chose for his own sessions.
Doctor reads `settings.json` in the Claude folder that ADR-0405 resolves for
user skill copies: `$CLAUDE_HOME` when it is set, else `~/.claude`.
Both checks only warn, and Doctor reads the Claude settings without ever writing them.
Reading the file does not contradict ADR-0444, which covers only the
permission file that `roundfix permissions` writes.
This amends ADR-0415.

## Considered Options

- **Failing the check.** Rejected, as in ADR-0415: the skills stay usable, and
  a window above the recommendation breaks nothing.
- **Comparing only the declared fields.** Rejected: a repository that declares
  some phases would never learn which phases and fallbacks the recommendation
  adds, and the maintainer asked for every phase to be compared.
- **Writing the settings or the declaration.** Rejected: the checks never
  write, and the Claude settings belong to the user.
- **Reading only `~/.claude`.** Rejected: Doctor would read another folder
  than the one it already reports user skill copies from.
- **Comparing the research tools.** Rejected: which tools the Research
  Subagent reaches stays each repository's choice.
- **The same report in the Update Check.** Rejected: the maintainer asked for
  a check in each repository, and Doctor is the command that diagnoses one.
- **A key that silences the warning.** Rejected, as in ADR-0415.

## Consequences

- A repository that declares other models on purpose, or declares only some
  phases, keeps seeing the warning.
- The window the check reads is the one Claude gives a session on that model.
  The Claude Code documentation states no rule by which a per-model window
  reaches a subagent, so the check proves nothing about an Author Subagent.
