---
type: fix
status: promoted
created: 2026-12-08
spec: 0436-the-qa-verdict-covers-what-a-run-can-reach
reason: null
---

# The QA gate cannot read the model of a carried-forward Task

## Symptom

Spec 0429 requires the QA report to record the runtime and model each Task's Run used. Tasks 01–03 ran in `run_20261208T110548Z_0fb4a4b79a0a5e53` and were carried forward into the Run whose QA gate wrote the report. That QA gate reads only its own Run's events, so it reported the row as blocked, and the Supervisor supplied the answer from the `run_agent_selections` table of `roundfix.db` (codex, gpt-6.1-sol, high). Spec 0430 reported the same row as not established. Both Specs closed with `roundfix archive --qa-override`.

## Expected

The QA gate's context names, for each Task, the Run that completed it and the Agent Selection that Run recorded, including a Task carried forward from an earlier Run, so a QA row about Task models never needs the Supervisor.
