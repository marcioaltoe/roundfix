---
status: accepted
knowledge: true
created_at: 2026-12-07T22:40:00Z
updated_at: 2026-12-07T22:40:00Z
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
Doctor also warns when the user's Claude settings give a Claude model that the repository uses no auto-compact window, or one above the Recommended Auto-Compact Window.
That window is 300,000 tokens for every Claude model, the size the maintainer
chose for his own sessions.
Both checks only warn, and Doctor reads the Claude settings without ever writing them.
This amends ADR-0415.

## Considered Options

- **Failing the check.** Rejected, as in ADR-0415: the skills stay usable, and
  a window above the recommendation breaks nothing.
- **Writing the settings or the declaration.** Rejected: the checks never
  write, and the Claude settings belong to the user.
- **Comparing the research tools.** Rejected: which tools the Research
  Subagent reaches stays each repository's choice.
- **The same report in the Update Check.** Rejected: the maintainer asked for
  a check in each repository, and Doctor is the command that diagnoses one.
- **A key that silences the warning.** Rejected, as in ADR-0415.

## Consequences

- A repository that declares other models on purpose keeps seeing the warning.
- The window the check reads is the one Claude gives a session on that model.
  The Claude Code documentation states no rule by which a per-model window
  reaches a subagent, so the check proves nothing about an Author Subagent.
