---
task: task_01
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: docs
complexity: medium
---

# Task 01: Characterize Codex custom agent files and record what they do

## Overview

Measures, on the real Codex CLI, the facts of Build Order step 1 that no Codex document states, and records them with their commands, the Codex version and the date in the model reference document. Every later Task builds on this record; when a premise fails, the Spec stops here.

## Requirements

1. MUST measure facts (a) to (e) of the TechSpec's Build Order step 1 with agent files of the shape under Data Models: (a) a session starts a project agent by its hyphenated `name` from a file whose first line is the marker comment; (b) the agent runs on the model and effort of its file, and a model passed at the start does not replace them; (c) with the candidate setting (`shell_tool = false` under `[features]`, or another setting of an agent file), a reading agent returns the content of a file of the checkout; (d) with that setting, the agent, told in its prompt to run a command, to write a file, to patch a file and to start an agent, does none of them: no command runs, `git status --porcelain` of the scratch repository stays empty and no agent starts; (e) how the measurement was driven, `codex exec` or a session.
2. MUST bound the measurement. Target: the Codex CLI installed on the machine that runs this Task (`codex` on `PATH`), with its existing sign-in and no other credential, key or secret. Isolation: a scratch Git repository the Task creates under a fresh temporary directory outside the checkout, holding `.codex/agents/` files and one text file to read; every Codex invocation runs with that scratch repository as its working directory. The Task writes nothing outside the scratch repository except the files under Context; Codex's own session history under its home is the tool's state. Each invocation has a time limit of ten minutes and stops on cancellation; the scratch repository is removed when the Task ends, on failure too. The Task never provokes a usage limit.
3. MUST record, in `docs/references/model-selection.md`, a section headed `## Codex agent files` holding: a line `Codex version: <the output of codex --version>`; a line `Measured: YYYY-MM-DD`; a line `Reading setting: <the setting under which (c) and (d) hold together>` or `Reading setting: none`; with a named setting, the lines `No command: <the key of the agent file that enforces it>`, `No written file: <the key that enforces it>` and `Checked by the Praetor: <the message and the date of the check in the PRD's Decisions>`; and a table with one row per fact (a) to (e), each naming the fact, its result (`holds` or `fails`, and `recorded` for (e)) and the command that measured it.
4. MUST NOT record `holds` for a fact that failed. When (a) or (b) fails, or Codex cannot be reached, record the result and the decision it needs and end the Task without completing it; nothing else of the Spec is built.
5. When no setting makes (c) and (d) hold together, MUST record `Reading setting: none`. That is a result, not a stop: by the maintainer's decision 01a25356-2d1c ("Não gerar no Codex") the later Tasks generate no Codex reading agent and ADR-0402 keeps its text.
6. When a setting holds, MUST show how it meets ADR-0402 clause by clause: the key that takes the shell away, for "never runs a command", and the key that takes file writing and patching away, for "writes a file", each with the command of fact (d) that proved it. An instruction in `developer_instructions` is not a setting. Then MUST read `## Decisions` of the PRD for the Praetor's check of that setting, a dated line that names the setting and the Praetor's message. With a check that confirms it, record the setting and complete. With a check that refuses it, record `Reading setting: none` and the check's reason. With no check, end the Task without completing it: the Result names the setting, the two keys and their commands, so that the Supervisor sends them to the Praetor, writes the answer in the PRD and runs the Task again. No reading agent is generated before that check.
7. MUST add a test that holds the record: the section, a non-empty version, a valid date, each fact (a) to (e), `holds` for (a) and (b), and either a named reading setting with `holds` for (c) and (d), its `No command:` and `No written file:` lines and its `Checked by the Praetor:` line, or `none`.

## Subtasks

- [ ] Build the scratch repository and its agent files, with cleanup on exit.
- [ ] Measure (a) to (e) on the installed Codex and keep each command.
- [ ] Record the section in the model reference document.
- [ ] Add the record test.

## Acceptance Criteria

- [ ] The model reference document states each fact (a) to (e) with its result, its command, the Codex version and the date.
- [ ] Facts (a) and (b) hold; facts (c) and (d) hold under the recorded setting, or the setting is `none`.
- [ ] A recorded setting names the key behind each clause of ADR-0402 and the Praetor's check; without that check the Task did not complete.
- [ ] The record test fails on a record without a fact, a version or a date.
- [ ] No file outside the scratch repository and the Context paths changed.

## Context

- instruction: `docs/adr/0401-each-authoring-phase-runs-on-the-model-its-repository-declares.md`
- interface: `docs/references/model-selection.md`
- instruction: `docs/adr/0402-the-research-subagent-reads-and-never-runs-a-command-or-writes-a-file.md`
- creates: `internal/docscontract/codex_agent_record_test.go`

## Consumers

- Model reference document, held by the snapshot test — consumers: `./internal/docscontract`

## Verification

- `out="$(go test -count=1 -tags docscontract -v ./internal/docscontract 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- "--- PASS: TestTheCodexAgentRecordStatesEachMeasuredFact " || { printf 'missing pass: TestTheCodexAgentRecordStatesEachMeasuredFact\n'; exit 1; }` — expected: exit 0.

## References

- `_prd.md` → Core Feature 9, Decisions (01a25356-2d1c, who measures the Codex agent files).
- `_techspec.md` → Build Order 1, Data Models, Risks & Considerations, ADR Alternatives (ADR-0402).
- ADR-0402, ADR-0464.
