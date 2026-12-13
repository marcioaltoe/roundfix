---
status: accepted
created_at: 2026-12-13T12:23:31Z
updated_at: 2026-12-13T12:23:31Z
deprecated_at: null
superseded_by: null
---

# A project may defer installation of its Authoring Write Guard

Marcio’s decision 129 of 2026-12-13 permits Project Config to set
`skills.defer_claude_authoring_guard: true` while skills and authors refresh.
This narrowly amends ADR-0493: the declaration remains sufficient by default,
but explicit project deferral suspends creation, addition, replacement and
removal of the entry through `roundfix skills install --target project` and
the applied skills stage of `roundfix baseline update`.

The key is a YAML boolean, defaults to false and is ignored in User Config
before validation with the existing skills warning. True skips all guard
planning, inspection, directory preparation, locking and publication, even
without authors. It preserves existing settings, including a preinstalled
entry on declaration withdrawal. Ordinary skill installation, Declared Skill
Headers, generated authors, cleanup and lock recording retain their behavior
and independent failures. A successful deferred installation reports
`Authoring Write Guard: .claude/settings.json deferred`; Baseline JSON records
`skills.authoring.writeGuard` as
`{"path":".claude/settings.json","action":"deferred"}` even when it is the
sole authoring result. Deferral is a policy report, never a file action,
evidence of guard installation or a disabled guard.

Removing the key or setting false resumes ADR-0493, including removal of an
owned entry on declaration withdrawal. Doctor still reports physical settings
and reinstall cannot clear a missing-entry warning during deferral. Hook
decisions, the deny-only rule, personal permissions and hooks, the Flow
Command List and ADR-0494 remain unchanged. Baseline preview and `--no-skills`
perform no skills installation and report no deferral.

For Roundfix itself, the local hold stays until the Supervisor obtains the
real successful Run Exemption Proof from 2026-12-14 BRT onward, independent of
migration and preserving ongoing Runs, and separate express activation
authority. Fixture success confers no activation authority. This decision
ships no settings entry and authorizes no release or rollout.
