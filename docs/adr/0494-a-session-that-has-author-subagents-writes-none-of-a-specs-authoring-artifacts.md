---
status: accepted
knowledge: true
created_at: 2026-12-11T14:20:00Z
updated_at: 2026-12-11T14:20:00Z
deprecated_at: null
superseded_by: null
---

# A session that has Author Subagents writes none of a Spec's Authoring Artifacts

Where a session lists the Author Subagents of its repository, the session
writes none of a Spec's Authoring Artifacts: `_idea.md`, `_prd.md`,
`_techspec.md`, `_tasks.md` and each `task_*.md`. Every such write goes
through an Author Subagent, with no exception for a fix, a refactor, a skill
the user typed, a small record or a correction of the plan. In Claude Code the
rule is enforced: the Authoring Write Guard refuses the session's attempt
before the file changes. This amends ADR-0401 and ADR-0408.

## Context

ADR-0401 handed a feature's phases to the Author Subagents and left a skill
the user typed where it was, on its header. ADR-0408 then kept a fix or a
refactor in the session, on the session's model. The rest was a written rule,
and a written rule lowers the chance of a session writing these files without
removing it.

Authoring and re-authoring Specs is the largest token cost of a supervising
session. In one adopter, over seven days, the PRD skill used 170M tokens, the TechSpec skill 89M, the Tasks skill 76M and the Roundfix
skill 43M, because a skill the session activates runs on the session's model
and in the session's context.

The maintainer decided on 2026-12-11, "Spec nova que impõe" (ai-memory message
`01a264d7`): the rule is enforced, and the authoring models and their
fallbacks do not change. The Praetor closed on the same day (ai-memory message
`01a2656d`) that any Author Subagent may write all five kinds.

## Decision

**The session writes none.** Where the session lists the phase's Author
Subagent, an authoring skill hands its phase to it, whether the agent
activated the skill or the user typed it, and on the fix or refactor route as
on a feature.

**Records and corrections too.** What a session wrote into a PRD or a Task
file itself goes through an Author Subagent: a Delegated Decision, the user's
later answer, the lines of the follow-up and unattended Skill Modes, the
Tooling authority row after a grant, a corrective Task and a corrected
Verification. The session gives the author the exact text or the decision.

**Any Author Subagent may write any of the five kinds.** The skills keep
saying which phase writes what, so the PRD phase still sets the status of an
Idea and the TechSpec phase still writes the minimal PRD of a fix.

**When no Author Subagent can start, the phase waits.** The session reports
the error and does not author in its place.

**Claude Code enforces it.** In a repository that declares Author Subagents
for Claude Code, the Authoring Write Guard refuses a file-writing tool call on
an Authoring Artifact that no Author Subagent makes, and tells the session
which Author Subagent to start. ADR-0493 decides how the guard reaches a
repository.

**A Run is not a session.** The Agent of a Run writes the record of its own
Task as before, and the Run Marker tells its calls apart. The Daemon and the
commands that write a Task file are not tool calls of a session and do not
change.

**Elsewhere the rule is only written.** Codex gives its pre-tool hook no
identity of the calling agent, so Codex and OpenCode keep the written rule.
A repository that declares no Author Subagents keeps what ADR-0401 and
ADR-0408 decided for it.

## Considered Options

- **Keep the written rule only.** Rejected by the maintainer's decision.
- **Keep the fix or refactor exception.** Rejected. The decision has none, and
  an exception the guard would recognise by reading the Spec is where the rule
  leaks.
- **Let only the artifact's own phase write it.** Rejected. The skills make
  one phase touch another phase's file in two places, and each of those writes
  would need one more subagent start.
- **Inspect shell commands as well.** Rejected. A command line cannot be read
  reliably for the file it writes, so the guard covers the file-writing tools
  and the limit is stated.

## Consequences

- The authoring of a fix or a refactor, and each small record in a PRD, costs
  the start of an Author Subagent on its declared model, where ADR-0408 kept
  it on the session's model.
- Typing an authoring skill no longer runs the phase in the session. The
  Declared Skill Header is still written and decides nothing about who writes.
- A session that executes a Task itself, outside a Run, is refused the write
  to that Task file like any other session. Whether its execution record gets
  a route of its own was an open question when this was written.
- The guard is not a boundary: a shell command is not inspected and a person
  can turn hooks off. There the written rule still binds.
