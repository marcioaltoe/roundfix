---
status: accepted
amended_by: [ADR-0501]
knowledge: true
created_at: 2026-12-11T14:20:00Z
updated_at: 2026-12-11T14:20:00Z
deprecated_at: null
superseded_by: null
---

# The skills installation keeps one deny-only hook entry in a project's Claude Code settings file

Besides the confirmed Flow Command List of ADR-0444, Roundfix writes a
project's Claude Code settings file in one more case. The skills installation,
which the Baseline update also runs, adds and removes one hook entry of
Roundfix's own: the entry that runs the Authoring Write Guard of ADR-0494. The
entry can refuse a tool call and can never allow one, and it exists only in a
repository whose Project Config declares Author Subagents for Claude Code.
This amends ADR-0444 and changes nothing else in it.

## Context

The maintainer decided on 2026-12-11 that the rule about who writes a Spec's
Authoring Artifacts is enforced and not only written, "Spec nova que impõe"
(ai-memory message `01a264d7`), and that adopters receive it by reinstalling
their skills. In Claude Code an enforcement is a hook that runs before a tool
call, and the hook that binds the main session of every clone lives in the
project's shared settings file.

ADR-0444 let Roundfix write that file only as a list a person saw and
confirmed: "Nothing else in Roundfix writes such a file". Its options refused
a write "at installation or at a Baseline update", and it noted that "no hook
is written". It was decided for entries that allow a command. It did not
consider an entry that only denies, in a repository that asked for Author
Subagents by declaring them.

The Praetor closed the question on 2026-12-11 (ai-memory message `01a2656d`)
without a new question to the maintainer. It follows from the decision above
and from the maintainer's rule of 2026-11-25 and 2026-11-30 that an ADR that
stops a plan is amended in the same Spec.

## Decision

**The declaration is the ask.** `roundfix skills install --target project`
and the skills stage of `roundfix baseline update` write the entry only when
Project Config declares `skills.authoring.claude`. Where the declaration is
absent they write none, and they remove the entry a former declaration left.

Amended by ADR-0501 (2026-12-13): this remains the default. A project may set
`skills.defer_claude_authoring_guard: true` to suspend entry creation, addition,
replacement and removal through both installation routes. Deferral preserves
any existing entry and changes neither the deny-only rule nor ADR-0494.


**One entry, and nothing else.** The installation adds, replaces and removes
its own entry. It creates the file when none exists. In a file that exists it
changes no other byte: the keys, the permission rules and the hooks a person
wrote stay as they were. It sets no permission, no permission mode and no
other hook.

**The entry only denies.** The command it runs refuses a call or stays
silent. It never approves a call, never asks and never rewrites one. When the
command cannot run or cannot decide, the call goes on as if no entry existed.

**Only the shared project file.** The installation writes the settings file
the repository commits. It writes neither the local settings file nor a file
under the user's home directory, and nothing for Codex or OpenCode.

**A file it cannot read is left alone.** When the file cannot be parsed, or
the entry cannot be placed without changing what a person wrote, the
installation writes nothing to it and reports the file and the reason as an
error.

**The Doctor Command reports and never writes.** It names a repository that
declares Author Subagents for Claude Code and whose settings file lacks the
entry or holds another form of it, with the command that restores it.

**The rest of ADR-0444 stands.** The Flow Command List is still written only
by `roundfix permissions`, with the digest of a preview a person saw. The
settings file stays a Governed Path, so a Task changes it only under a grant
that names it.

**It is not a boundary.** A write through a shell command is not inspected,
and a person can turn hooks off. Every surface that describes the entry says
so.

## Considered Options

- **Show the entry and write it only with a confirmed digest, as the
  permission list is written.** Rejected. Each repository would need a
  separate yes before the enforcement exists, where the decision says adopters
  receive it by reinstalling. An entry that only denies grants nothing that a
  person has to approve.
- **Ship the command and let each repository add the entry by hand.**
  Rejected. Reinstalling would not deliver the enforcement, each adopter would
  need a grant and an edit, and nothing would remove the entry when the
  declaration leaves.
- **A hook in the header of each authoring skill or subagent.** Rejected. It
  binds only a session that activated the skill, so a write made without the
  skill is not seen.
- **The local settings file.** Rejected. It is not committed, so each clone
  would differ and a new clone would have no enforcement.
- **Retire ADR-0444.** Rejected. The protection of the permission list would
  go with it.

## Consequences

- A reinstall or a Baseline update changes a Governed Path of the adopter
  without a separate confirmation, on the strength of the declaration. The
  installation's report names the file, and the change is reviewed in the
  commit that carries it.
- The sentences of ADR-0444 that say nothing else writes the file and that no
  hook is written have this one exception.
- The decision of ADR-0371 is untouched: the Update Check still runs through
  an instruction and not through a hook.
- A repository whose settings file cannot be parsed has no entry until a
  person fixes the file, and the Doctor Command says so.
- A session on a machine without a Roundfix that knows the command is neither
  guarded nor blocked.
