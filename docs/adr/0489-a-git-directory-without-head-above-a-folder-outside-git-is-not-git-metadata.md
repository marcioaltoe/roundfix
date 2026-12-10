---
status: accepted
knowledge: true
created_at: 2026-12-10T09:00:00Z
updated_at: 2026-12-10T09:00:00Z
deprecated_at: null
superseded_by: null
---

# A .git directory without HEAD above a folder outside Git is not Git metadata

When `git rev-parse` answers "not a git repository" for a folder, three
checks decide whether the folder is outside Git or inside a broken one: the
Archive Relink's work tree check, the QA Report evidence link check and the
borrowed evidence check. They walked every ancestor up to `/` and refused at
the first `.git` entry of any kind. On 2026-12-10 the Codex sandbox on the
droplet left an empty `/tmp/.git`, the mount point it creates for a writable
`/tmp`, and every test that places a record or a QA Report under a temporary
folder failed with "not a git repository"; the QA gates of Specs 0433 and 0445
failed on it.

## Decision

The three checks refuse a folder that Git reports outside a repository only
when an ancestor holds a `.git` regular file, such as a linked worktree's
`gitdir:` file whose target is missing, or a `.git` directory that holds a
`HEAD` entry, valid or not. Any other `.git` entry, an empty directory or a
directory without `HEAD` included, is skipped, and the folder is read as
outside Git. A refusal keeps its error text.

## Considered Options

- Use the walk of ADR-0362, which accepts only a `.git` entry Git itself
  accepts: rejected because a real repository with a corrupt `HEAD` would then
  read as outside Git, and the checks must keep refusing a broken repository;
  ADR-0362 decides where a Git root is, this decision decides what metadata is
  too broken to ignore.
- Set `GIT_CEILING_DIRECTORIES` to the temporary folder in every test suite:
  rejected because a real report outside Git on a machine with a stray `.git`
  would still be refused.
- Keep `/tmp` out of the sandbox's writable roots: rejected as the fix because
  it depends on each machine's sandbox configuration; it stays an environment
  option.

## Consequences

A stray `.git` directory without `HEAD` no longer refuses an archive or a QA
Report outside Git. A corrupt repository and a broken linked worktree still
refuse. The cleanup loop that removes `/tmp/.git` on the droplet is no longer
needed once the version that delivers this decision runs there. ADR-0362 is
unchanged.
