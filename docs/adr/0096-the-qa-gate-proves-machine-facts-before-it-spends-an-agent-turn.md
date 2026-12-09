---
status: accepted
knowledge: true
amended_by: [ADR-0468, ADR-0482]
created_at: 2026-08-06T21:23:58Z
updated_at: 2026-12-09T18:30:00Z
deprecated_at: null
superseded_by: null
---

# The QA gate proves machine facts before it spends an agent turn

The QA gate runs a Daemon-owned mechanical stage before its Agent Session: a
deterministic, hermetic, citation-only pass that computes the facts the gate
performs by hand today — the tooling authorization's bounded files against each
Task commit's actual changed paths, consequent-fix commit shape, report
structural shape, evidence-path resolution, and the repository verification
gate — reports every failure it finds in one pass rather than the first, and
withholds the Agent Session when a blocking fact is present. The stage
computes; ADR-0080 keeps sole ownership of verdict semantics and the three
typed blocked-cause counts, and no stage may make a verdict more permissive.

The gate stays one terminal `qa` Task node under ADR-0091: the stage is a step
inside it, never a command outside the graph, because a stage that could run
independently would reintroduce the per-run choice ADR-0088 removed. Placing
it with the Daemon follows ADR-0014, which already gives the Daemon ownership
of Verification execution, and keeps its cost and failures visible without an
Agent turn. Measured across Spec 0079's first three Runs, the first took 92
minutes for seven Tasks plus the gate, and the two corrective Runs took 29 and
30 minutes. Those Runs exposed three distinct defects; two were facts a Git
read or an exit status already knew.

**Amended by [ADR-0468](0468-the-daemon-writes-the-machine-facts-it-proved-as-rows-of-the-qa-report.md) (2026-12-09).** The facts the stage proves gain the Agent Selection of each Task and the Task commits of earlier Runs, and a proved fact reaches the QA Report as a Machine Fact Row that the Agent keeps. It holds from the version that delivers ADR-0468; until then the text above describes what Roundfix does.

**Amended by [ADR-0482](0482-a-failing-integrated-repository-verification-before-the-qa-gate-returns-to-the-last-integrated-task.md) (2026-12-09).** The repository Verification of the integrated tree runs before the QA gate starts, as the Run's Integrated Repository Verification. The mechanical stage takes its pass as the repository verification fact and does not run the command again; a failure returns to the last integrated implementation Task and never reaches the stage. It holds from the version that delivers ADR-0482; until then the text above describes what Roundfix does.
