---
spec: 0453-codex-keeps-the-selected-effort-after-session-replacement
status: active
created: 2026-12-12
surfaces: [backend]
type: fix
---

# Codex keeps the selected effort after session replacement

## Problem

Run `run_20261211T133424Z_9ee99d01d313fcef` recorded high effort while Codex recorded low. The [Supervisor's paired measurement](measurement.md) reproduced the loss when acpx replaced an unresumable thread inside the prompt command. Whether low effort caused a Task to stop early remains unknown.

## Project Constraints

- Identifier strategy: applicable — correlate the existing ACP session ID with the named Agent Session. No identifier is minted. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — the runner uses the existing local acpx process and credentials unchanged. Source: `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0037: "passes both explicitly for every Agent Session". ADR-0140: "An empty Default Reasoning Effort is itself a valid selection". ADR-0049, ADR-0093, ADR-0217 and ADR-0344 are accounted for under ADR Alternatives. Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: not applicable — only Go runtime code and its tests change. No Governed Path, dependency, settings file or Verification change. Source: `docs/agents/agent-instructions.md`, `docs/agents/specific-repository.md`.

## Goals

1. Preserve the selected model and explicit effort on the Codex thread that receives work.
2. Make a mismatch or missing proof visible before a turn can succeed.

## Core Features

1. Validate the live Agent Session before each prompt and preserve both settings across replacement, including with a custom Codex command.
2. Record the effective selection of the prompted thread or fail with the evidence gap. Never repeat submitted work to repair a selection.

## Non-Goals

No change to other runtimes, empty effort, profile defaults, reviewer continuation policy, usage accounting, global configuration or installed tools. Machine audits and removal of the droplet workaround stay with the Supervisor.

## Success Metrics

1. Zero successful turns with missing or mismatched selection evidence in the replacement matrix.
2. Zero work prompts after a persistent pre-send mismatch and exactly one for each post-send mismatch.

## Glossary

None.

## Decisions

Autonomous route: no person present; decisions taken from the Praetor's scope (`01a26b16-a7b7-7650-9c72-9561f552f586`, `01a26b0c`), the incident and the paired measurement.

Secondbrain and Exa were unavailable. No outside lookup supplemented the local evidence.
