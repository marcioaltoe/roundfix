---
type: fix
status: open
created: 2026-12-06
spec: null
reason: null
---

# A fixture snapshot fails when git maintenance removes its lock

## Symptom

On 2026-12-06 00:57 UTC the `Part (packages)` job of Pull Request #988 failed in `internal/baseline`:

```text
--- FAIL: TestACodeLanguageExceptionSwapsTheCodeClauses/no_declaration_states_english (1.05s)
    code_language_exception_test.go:15: snapshot fixture repository: lstat /var/folders/.../001/.git/objects/maintenance.lock: no such file or directory
```

The fixture snapshot walks the fixture repository's `.git` while a background `git maintenance` run, started by an earlier Git command in the same fixture, creates and removes `objects/maintenance.lock`. The walk lists the lock and then fails to `lstat` it. The rerun of the same job passed, so the failure depends on timing.

A second occurrence on 2026-12-06 15:07 UTC, in the `Part (packages)` job of Pull Request #994: `TestACodeLanguageExceptionValueIsRefused/a_blank_source` failed at `code_language_exception_test.go:99` with the same `lstat .../.git/objects/maintenance.lock: no such file or directory`, and the rerun passed.

## Expected

A fixture repository never starts background maintenance (`maintenance.auto=false` and `gc.auto=0` in its config, or `GIT_CONFIG` overrides in the fixture helper), or the snapshot skips a file that vanishes between listing and reading. The test then fails only for its own assertions.

## Source

Observed by the Roundfix Supervisor in the CI of Pull Request #988 (job 145893856474), 2026-12-06. Nature: measured.
