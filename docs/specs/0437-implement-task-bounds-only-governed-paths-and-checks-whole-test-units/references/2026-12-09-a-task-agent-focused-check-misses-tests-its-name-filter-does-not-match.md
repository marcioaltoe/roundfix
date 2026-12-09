---
type: fix
status: promoted
created: 2026-12-09
spec: 0437-implement-task-bounds-only-governed-paths-and-checks-whole-test-units
reason: null
---

# A Task Agent's focused check misses tests its name filter does not match

## Symptom

Found on 2026-12-09 in Spec 0432, Run `run_20261209T043341Z_137185afcd368e99`: task_06 reported its focused checks green, but the declared Verification failed on `TestRunDoctorProfileReadinessReportsLegacyAdapterThroughEffectiveProfile` in `internal/cli/doctor_test.go`. The Agent had run `go test ./internal/cli -run 'Test(ProfilesShow|ProfilesValidate|Doctor|Characterization|Setup)'`, whose pattern needs `Test` directly before `Doctor` and so never selects `TestRunDoctor…`. The repair turn of the same Run did not rerun the declared Verification either. The Run ended unresolved for one test expectation, and the whole Task turn was spent again.

## Expected

Before a Task Agent hands back, it runs the declared Verification commands of its Task, or the whole test packages its change touches, rather than a name filter it wrote. A filter may speed the loop, never close it. The repair turn after a failed Verification reruns the failing command.

## Notes

- This is repeatable in any Spec whose change moves expectations across tests that a hand-written `-run` pattern does not name.
- The `implement-task` skill is a Governed Path, so the fix needs its own Spec with an express grant.
