# hook

`roundfix hook authoring-write` is the Authoring Write Guard invoked by Claude
Code before Write and Edit. It requires Claude Code 2.1.69 or newer.

## Input

One JSON object on stdin, with `hook_event_name`, `tool_name`,
`tool_input.file_path`, `cwd` and optional `agent_type`. Relative targets use
the input cwd, or the process directory when absent. The target repository is
considered before CLAUDE_PROJECT_DIR (or cwd). Project Config declares the
Spec Root and Author Subagents.

## Output and exit codes

A refusal prints one JSON line on stdout with `hookSpecificOutput` containing
`hookEventName: "PreToolUse"`, `permissionDecision: "deny"` and
`permissionDecisionReason` explaining which author to start. Stderr stays
empty. Allowed calls and errors print nothing. Hook inputs exit 0; unknown
arguments exit 2. Use `--help` or `-h` for help.

## Limits

This is not a security boundary. Shell commands are not read. Hooks can be
turned off. A project's hooks load for a session started at the repository
root, not one started elsewhere. A person who sets `ROUNDFIX_RUN_ID` turns
the guard off; it exits before reading stdin. The guard never reads or writes
the target.


Settings access stays confined to the intended checkout: linked or non-regular
settings paths and changed directory identities are refused. Doctor uses the
same confinement for read-only inspection. All settings and generated-author
preflight checks finish before installation writes. A preflight refusal writes
no installation files. Installation publishes a new or replacement guard only
after skills and authors succeed; withdrawal removes the guard before authors.

If settings change during installation, publication is refused and the newer
file is preserved. This late failure can leave skills or authors installed;
it does not roll back unrelated writes. Run a fresh
`roundfix skills install --target project` to replan and retry. Snapshot checks
cover existence, file identity, contents and permissions. Cooperating Roundfix
settings applies serialize on the checkout directory on Unix. External editors
can still race the final check and atomic rename; this is not filesystem
compare-and-swap.

The first governing repository decides the hook call, including silent
acceptance of an exact declared author. Session configuration is consulted only
when the target checkout does not govern. Existing directory aliases resolve
consistently for the Spec Root and target parent; uncreated directory suffixes
remain valid. The guard still covers only Write/Edit on the five Authoring
Artifact kinds directly inside a Spec folder, with archive paths excluded.
