---
type: fix
status: open
created: 2026-11-30
spec: null
reason: null
---

# The release guidance lets a local tag ride a branch push with push.followTags

## Symptom

On 2026-11-26 at 23:20 BRT, the Fiscus v0.21.0 went live before its database backup. The operator's global `~/.gitconfig` sets `push.followTags=true`, so an annotated tag created in the local clone was pushed together with the next ordinary branch push and started the deploy workflow that a version tag triggers. The `release` reference of the `roundfix` skill (`skills/roundfix/references/release.md`, the publication-trigger paragraph) describes a tag-push trigger but says nothing about when the local tag may be created or how it is pushed, so every adopter that follows it on this machine carries the same risk.

## Expected

The `release` reference says, for a repository whose publication trigger is a pushed version tag:

- the local tag is created only after the release is authorized and any pre-release step the repository declares, such as a backup, has finished;
- the tag is pushed only with an explicit `git push origin <tag>`, never as a side effect of a branch push;
- a plan that starts from a release not yet tagged uses the commit as its base, without a provisional tag.

Whether the machine's global `push.followTags` should change is the operator's decision, asked through a decision request, not part of this entry.

## Source

Praetor, cross-project message `01a21ebf-7a69` of 2026-11-27 17:43 BRT, relaying the Fiscus incident and its own backlog entry `docs/backlog/2026-11-27-a-tag-de-release-so-implanta-depois-do-backup.md` (gesttione-solutions/fiscus PR #478). Nature: reported.
