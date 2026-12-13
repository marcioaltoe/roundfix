---
status: accepted
knowledge: true
created_at: 2026-12-11T16:05:00Z
updated_at: 2026-12-11T16:05:00Z
deprecated_at: null
superseded_by: null
---

# The Baseline stops requiring twenty-two unused skills without retiring them

The maintainer decided on 2026-12-11 to remove the twenty-two unused skills
listed below from the required skills and dispatch entries of seven modules.
Skills still used remain required, including those loaded only one to three
times. A skill can return individually by a later maintainer decision if
quality drops.

## Decision

Remove these requirements and their matching dispatch entries:

- backend: inngest-middleware, inngest-setup, vertical-slice-architecture.
- frontend: core-web-vitals, fixing-motion-performance, frontend-docs, motion,
  react-hook-form-zod, tanstack-table, wcag-audit-patterns, web-design-guidelines.
- go: golang-lint.
- python: fastapi, developing-with-streamlit.
- rust: clap-rust, cut-release, rust-cli.
- tui-surface: bubbletea.
- typescript: architectural-analysis, business-storyteller, git-rebase,
  typescript-advanced.

The backend module requires five of the seven official Inngest skills; the
python module requires seven of the nine Python skills. The rust module stays
with rust-expert and tui-surface stays with tui-design. No profile or Skill
Activation is removed.

A skill may leave the required skills without becoming a Retired Skill.
Installed copies and lock entries stay. An approved update does not delete
them, offer them as missing requirements, or report them as retired. Doctor
ignores unrequired installed skills. Adopters may remove their copies by hand.

## Consequences

Setup Snapshots and Vendored Skills remain owned by the Catalog Skill Bump;
this cut changes neither them nor the lock. Restore continues to follow the
snapshot until the release's Catalog Skill Bump updates it. The release notes
explain how adopters update, validate, and optionally remove installed copies.

## Considered Options

Retiring the twenty-two was rejected: retirement refuses a skill in modules,
bundles and snapshots, while the maintainer wants individual returns possible.
Deleting installed copies was rejected in favor of leaving removal to adopters.
Removing the rust module was unnecessary because retaining rust-expert is simpler.
