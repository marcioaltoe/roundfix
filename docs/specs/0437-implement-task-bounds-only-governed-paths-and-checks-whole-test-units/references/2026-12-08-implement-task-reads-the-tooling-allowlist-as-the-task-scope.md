---
type: fix
status: promoted
created: 2026-12-08
spec: 0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units
reason: null
---

# implement-task reads the tooling allowlist as the whole Task scope

## Symptom

On 2026-12-08 the second Run of Spec 0431 stopped at task_01 with `Decision needed: May the tooling mutation allowlist include this Task's declared generator, tests, ADR and glossary paths?`. The implement-task skill says, for a tooling Task, "The mutation allowlist is those exact paths plus the assigned Task file itself". The Agent took the thirteen Governed Paths of the Spec's `_authorization.md` as the bound of every path task_01 changes, although task_01 changes none of them and declares only product code, tests, ADRs, the glossary and sanctioned regenerations. The plan was amended (PR #1019) to state that, at the cost of a Run.

## Expected

The skill says that the allowlist bounds the Task's tooling paths only, and that a Task whose declared paths include no Governed Path is not a tooling Task; its scope stays the paths its `## Context` declares.
