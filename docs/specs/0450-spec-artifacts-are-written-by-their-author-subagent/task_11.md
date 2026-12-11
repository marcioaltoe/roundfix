---
task: task_11
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: pending
type: chore
complexity: low
---

# Task 11: Write the guard's entry into this repository's Claude Code settings

## Overview

This repository declares Author Subagents, so it receives the Authoring Write Guard's entry. The built installation writes it into `.claude/settings.json`, after task_06 recorded that a Run's Claude Code session would not be refused its own Task record. No other byte of the file changes.

## Requirements

1. MUST start only when the Spec's `references/run-exemption-proof.md` holds `verdict: safe`; otherwise stop and report, writing nothing.
2. MUST write the entry only through the sanctioned command `go run -buildvcs=false ./cmd/roundfix skills install --target project`, never by hand, and the installation MUST report `Authoring Write Guard: .claude/settings.json entry added`.
3. MUST keep every byte of `.claude/settings.json` outside the entry, the Flow Command List and the permission rules a person wrote included (Success Metric 2), and MUST change no other Harness Permission File.
4. MUST change no other Governed Path: if the installation rewrites another file, restore it and report the drift instead of keeping it.
5. MUST NOT add `.claude/settings.json` to the Adopter Maintenance Paths of ADR-0447 (the Delegated Decision of 2026-12-11 of phase techspec).

## Subtasks

- [ ] Confirm the proof's verdict.
- [ ] Run the sanctioned installation and read its report.
- [ ] Confirm that only the entry changed in the settings file.

## Acceptance Criteria

- [ ] `.claude/settings.json` holds exactly one `PreToolUse` group on `Write|Edit` whose command is `roundfix hook authoring-write || exit 0` with timeout 10.
- [ ] A second run of the installation reports `unchanged` (Surface Transcript 4).

## Context

- interface: `.claude/settings.json`

## Consumers

None. The Task writes this repository's settings entry and changes no Shared Contract.

## Verification

- `r=docs/specs/0450-spec-artifacts-are-written-by-their-author-subagent/references/run-exemption-proof.md; grep -qx 'verdict:.safe' "$r" || exit 1; grep -qF '"matcher": "Write|Edit"' .claude/settings.json && grep -qF '"command": "roundfix hook authoring-write || exit 0"' .claude/settings.json` — expected: exit 0.

## References

- `_prd.md` → Goals 1 and 2, User Story 3, Core Features 15 and 16, Open Question 4, `## Decisions` (the Delegated Decision on ADR-0447).
- `_techspec.md` → Build Order 7, System Architecture: Repository Entry, Data Models, Surface Transcript 4.
- ADR-0493, ADR-0447.
