---
status: proposed
knowledge: false
created_at: 2026-12-11T22:48:49Z
updated_at: 2026-12-11T22:48:49Z
deprecated_at: null
superseded_by: null
---

# What Roundfix generates for Codex lives in the repository, and Roundfix never writes the user's Codex configuration

Codex reads a project's roles from the repository, but only for a folder that the user's own Codex configuration marks as trusted. On codex-cli 0.174.0 the only way measured to make a role load was a registration passed to each invocation, which a session a person starts does not carry. On 2026-12-11 the maintainer decided where Codex configuration lives (DECISÃO DE MARCIO, ai-memory `01a2673f`, relayed by the Praetor): "Vamos ter todas as configuracoes no repositorio como solicitei para o claude. MCP e tudo mais configurado para funcionar no repo, exceto plugins que é global por vir pelo codex."

## Decision

- **In the repository.** What Roundfix generates for a Codex session is written inside the repository's `.codex` folder and committed with it. This mirrors what a repository holds for Claude Code.
- **Never the user's file.** Roundfix writes no file of the user's Codex configuration: neither the trust mark, nor a role, nor a registration, nor an MCP server.
- **Trust is the user's step.** Codex Folder Trust is the mark, in the user's own Codex configuration, that a folder is trusted. The Doctor Command reads that mark, warns when a repository that holds Codex Roles is not trusted, and names the step. It writes nothing and fails nothing.
- **Plugins stay global.** They come from Codex itself and are no part of a repository.
- **Beyond trust.** When a measurement shows that a Codex Role needs something outside the repository other than the trust mark, the plan returns to the maintainer. Roundfix does not write the user's file to work around it.

This amends one consequence of ADR-0444 for Codex: Roundfix now reads whether the folder is trusted, in the Doctor Command only.

## Considered options

- **A command that writes the registration or the trust mark into the user's Codex configuration.** Rejected by the maintainer. ADR-0293 and ADR-0444 had already rejected editing that file: it reaches every repository of the machine and no teammate can review it.
- **A registration passed at each invocation.** Rejected: a session a person starts carries no such flag, and the configuration would live in a command line instead of in the repository.

## Consequences

Each person marks a clone as trusted once, in Codex, before a Codex session there lists the roles. The Doctor Command reads one fact of the user's Codex configuration, as ADR-0462 has it read the user's Claude Code settings. This decision adds no generated configuration file: the repository's own Codex configuration and its MCP servers stay the repository's to write, as its Claude Code MCP file is, and `roundfix permissions` keeps writing its own rules file under ADR-0444.
