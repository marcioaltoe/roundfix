---
schema: roundfix/archive-record/v1
spec: 0430-a-machine-restricts-the-runtimes-its-runs-select
title: A machine restricts the runtimes its Runs select
status: archived
created: "2026-12-07"
archived: "2026-12-08"
disposition: qa-override
source: docs/specs/0430-a-machine-restricts-the-runtimes-its-runs-select
source_revision: 3e26a1411a8c6f0f640e82816d4fe1219fea36da
qa_task: task_02
qa_report: qa-report-2026-12-08.md
qa_verdict: partial
unproven: []
qa_override: true
qa_override_approval: ai-memory 01a25813-99b4-79c0-a704-56c6eed41288 (DECISÃO DE MARCIO, 08/12/2026 20:30 BRT, Re 01a257f9)
qa_override_reason: 'QA partial only by environment: row 2 (droplet with runs.allowed_runtimes [codex] lists only codex tuples) supplied by the built binary at 1a83c818, exit 0, evidence ~/evidence-0430/validate-restricted.txt on dev-runs-test; row 4 (Task models) supplied from run_agent_selections, task_01 and qa on codex gpt-6.1-sol high, ~/evidence-0430/selections.txt; row 1 covered by task_01 focused tests and the CLI refusal the QA observed; row 5 is the Pull Request, blocked before delivery. No row failed.'
qa_override_qa_outcome: partial
qa_override_qa_task_status: failed
qa_override_revision: 3e26a1411a8c6f0f640e82816d4fe1219fea36da
adrs: []
sources: []
regeneration: []
promoted: []
pull_request: "1017"
type: feat
---

# A machine restricts the runtimes its Runs select

Runtime restriction is supported by focused passing tests and an observed public validation refusal; full acceptance remains unverified.
