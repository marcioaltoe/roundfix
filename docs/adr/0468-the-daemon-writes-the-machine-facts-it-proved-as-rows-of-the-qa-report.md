---
status: accepted
knowledge: true
created_at: 2026-12-09T03:10:00Z
updated_at: 2026-12-09T03:10:00Z
deprecated_at: null
superseded_by: null
---

# The Daemon writes the machine facts it proved as rows of the QA Report, and the Agent keeps them

ADR-0096 gave the QA gate a Daemon-owned mechanical stage that proves machine
facts before the Agent Session and withholds that session when a fact blocks.
A fact that passed reached the report only as an audit table, never as a row,
and two facts stayed with the Agent. When the stage reads the Task commits
from the start of its own Run, it leaves the commits of earlier Runs to the
Agent, which audits them by command, and it skips the audit when it finds no
tooling authorization to read. The runtime, the model and the
reasoning effort of each Task are recorded in the Run store, which a sandboxed
Agent cannot read, and the record of a Task carried forward from an earlier
Run is kept under that Run. In Specs 0429, 0430 and 0431 of this repository
the QA Report left those rows blocked, unread or skipped, the Supervisor
supplied the answer from the Run store, and the Specs were archived with the
QA Archive Override.

On 2026-12-08 the maintainer decided (decision 01a258bb) that "o gate prova
sozinho os fatos de máquina (modelos, caminhos protegidos)".

Before the QA Agent Session opens, the Daemon writes into the seeded QA Report one Machine Fact Row for each machine fact it proved.
Two facts are rows from this decision on:

- the governed-path audit: every Task commit of the Spec, those of earlier
  Runs included, changes a Governed Path only inside the Spec's authorization;
- the Agent Selections: for each Task of the Spec, the Run that completed it
  and the runtime, the model and the reasoning effort that Run recorded.
  A Task carried forward from an earlier Run is read from the Run that completed it.
  A Task settled outside a Run is named as such.

The Agent keeps a Machine Fact Row as written and never repeats its check; a report whose Machine Fact Row was changed or removed settles nothing.
A QA Requirement about the runtime or the model of a Task is answered from the
row, in the Run.
A fact the Daemon cannot establish is a row blocked with its cause, never a skipped one.
A fact that fails still withholds the Agent Session, as ADR-0096 decided.

This amends ADR-0096: the facts the stage proves gain the Agent Selections and
the Task commits of earlier Runs, and a proved fact reaches the report as a
row. The stage still makes no verdict more permissive: a Machine Fact Row
records a result that the Daemon computed, and a failing fact blocks as
before.

## Considered Options

- **Letting the QA Agent read the Run store.** Rejected: the Agent runs
  sandboxed, and it would compute again what the Daemon already holds.
- **Leaving the commits of earlier Runs to the Agent.** Rejected: the audit is
  a Git read against a written list, which is what ADR-0096 gave the Daemon.
- **A section of the report instead of rows.** Rejected: a QA Requirement
  about the Task models is a row of the matrix, and a row that the Agent
  cannot answer was skipped or blocked in three Specs.
