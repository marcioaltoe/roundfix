---
type: fix
status: open
created: 2026-12-02
spec: null
reason: null
---

# The closed-path-list check reads a descriptive "only" and a dotted identifier as a path limit

## Symptom

On 2026-12-02, while the plan of Spec 0424 was being written, `roundfix spec check --strict` (0.155.0) reported `SC-REQUIREMENT-PATHS-EXCLUSIVE` twice on Requirements that set no path limit:

- "… refuses the whole candidate … when any report among its files fails `speccheck.ReportShapeFindings`, not only its newest." The phrase "not only" was read as a closing word, and the Go identifier `speccheck.ReportShapeFindings` as a missing path.
- a Requirement that lists the test files a Task adds and ends "… the new report's carry-forward table names only rows of the reports the branch kept." Its "only" says what the table holds, not which files the Task may change, so the check named the Task's new ADR as outside a list that the Requirement never closed.

The author reworded both. Spec 0422 added the check.

## Expected

The check reads a closing word only when it limits what the Task changes, as in "change only", "modify only", "mudar só", and not after "not" or when "only" qualifies another noun. A backticked token reads as a path only when it holds a `/` or names a file with an extension the repository holds, not when it is a dotted code identifier.

## Source

Observed by the Supervisor while planning Spec 0424 on 2026-12-02. Nature: measured.
