<!-- setup-context-driven:begin id=root.core version=0.0.1 -->

### Instruction hierarchy

Apply active guidance in this order. A narrower guide may add constraints for its concern but cannot weaken a universal Normative Clause or confirmed project decision.

1. **Universal instructions**
2. **Context and documentation**
3. **Spec workflow**
4. **Autonomous work**
5. **Stack guidance**
6. **Optional knowledge sources**

### Universal instructions

- Follow the mandatory setup-owned baseline in `docs/agents/agent-instructions.md`.
- Activate skills through `docs/agents/skill-dispatch.md` before governed work.

<!-- setup-context-driven:end id=root.core -->
<!-- setup-context-driven:begin id=root.context-workflow version=0.0.1 -->

### CONTEXT-driven workflow

- Domain rules are mandatory: `docs/agents/domain.md`. Read `docs/agents/docs-layout.md`, whose rules then apply, before creating, changing, moving, or retiring `CONTEXT.md` or a document under `docs/`, and before a test or build step reads one.

<!-- setup-context-driven:end id=root.context-workflow -->
<!-- setup-context-driven:begin id=root.spec-workflow version=0.0.1 -->

### Local Spec workflow

- Route and execute local Specs through `docs/agents/spec-routing.md` and `docs/agents/issue-tracker.md`.
- In Claude Code, a skill's `model` and `effort` header applies only when a
  person types the skill (`/skill`); a skill an Agent activates runs on the
  session's model (anthropics/claude-code#98898, measured 2026-11-14). To
  hold an Authoring Phase to its declared model there, hand the phase to its
  Author Subagent, `.claude/agents/roundfix-<phase>-author.md`, which
  `roundfix skills install --target project` generates from
  `skills.authoring.<harness>`; when that model's usage limit ends the
  subagent, run `roundfix phase fallback` and restart it on the model it prints.
  This bullet does not apply to Codex or OpenCode, whose models come from
  the Agent Selection Profiles.

- Where Author Subagents are declared for Claude Code, a session writes no Authoring Artifact; the Authoring Write Guard refuses the attempt. After the Baseline update, when the repository’s activation prerequisites are satisfied, run `roundfix skills install --target project`.

<!-- setup-context-driven:end id=root.spec-workflow -->
<!-- setup-context-driven:begin id=root.external-triage version=0.0.1 -->

### External triage

- Before changing forge labels, follow `docs/agents/external-triage.md`.

<!-- setup-context-driven:end id=root.external-triage -->
<!-- setup-context-driven:begin id=root.autonomous-work version=0.0.1 -->

### Autonomous work

- Supervisor and ACP Runtime rules are mandatory: `docs/agents/autonomous-work.md`.

<!-- setup-context-driven:end id=root.autonomous-work -->
<!-- setup-context-driven:begin id=root.typescript version=0.0.1 -->

### TypeScript

- TypeScript rules are mandatory: `docs/agents/typescript-bun.md`.

<!-- setup-context-driven:end id=root.typescript -->
<!-- setup-context-driven:begin id=root.bun version=0.0.1 -->

### Bun

- Bun runtime constraints compose into the active TypeScript stack guide above.

<!-- setup-context-driven:end id=root.bun -->
<!-- setup-context-driven:begin id=root.monorepo version=0.0.1 -->

### Monorepo

- Before cross-package work, follow `docs/agents/monorepo.md`.

<!-- setup-context-driven:end id=root.monorepo -->
<!-- setup-context-driven:begin id=root.backend version=0.0.1 -->

### Backend

- Backend boundary rules are mandatory: `docs/agents/backend.md`.

<!-- setup-context-driven:end id=root.backend -->
<!-- setup-context-driven:begin id=root.frontend version=0.0.1 -->

### Frontend

- Frontend behavior and design-contract rules are mandatory: `docs/agents/frontend.md`.

<!-- setup-context-driven:end id=root.frontend -->
<!-- setup-context-driven:begin id=root.secondbrain version=0.0.1 -->

### Secondbrain

- Read `docs/agents/secondbrain.md` before consulting or writing the Secondbrain or authoring an Idea, PRD, or TechSpec; a Run session, which cannot reach it, skips it.

<!-- setup-context-driven:end id=root.secondbrain -->
