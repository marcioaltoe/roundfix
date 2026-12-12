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
