---
type: fix
status: open
created: 2026-12-06
spec: null
reason: null
---

# A profile cannot declare an external auth provider

## Symptom

The Oraculum backend authenticates nothing locally: it is a protected resource of the Gesttione login and validates OAuth tokens issued by the Vortex through introspection (Oraculum ADR-0052 and ADR-0064). It has no Better Auth and no `/api/auth/*` routes. With Roundfix 0.155.2, on the Oraculum repository at `f63a9e8b`, in a disposable worktree:

1. `roundfix baseline profile validate oraculum-backend` fails with `custom.profile.decision.template-required: profile oraculum-backend does not list decision auth.provider, which template template.guide.backend requires`, and suggests `{"kind":"better-auth",...}`.
2. With `auth.provider` listed: `custom.profile.decision.capability.unselected: auth.provider requires capability.stack.better-auth`.
3. With that capability: `capability.stack.better-auth requires auth.base_path`.

The only way to validate the profile is to declare Better Auth, which would be false. `roundfix baseline update` itself does not require the decision (it stays `plan_ready`); only `profile validate` does.

## Expected

The Baseline accepts an auth provider outside the repository, either as a `kind` such as `external` (or `oauth-resource-server`) with `owner` and `note` fields and no stack capability or route exception, or by making `auth.provider` optional in `template.guide.backend` when the profile selects no authentication capability. The Oraculum asks to be told the version and the decision's format when it ships (default/gesttione-solutions-oraculum).

## Source

The Oraculum's message of 2026-12-06 (ai-memory `01a24bde-bcc7-7ae2-887f-cd932b1153ee`, copied to the Praetor), after the Praetor's decision of 2026-12-02 that the Oraculum does not declare Better Auth. Nature: measured.
