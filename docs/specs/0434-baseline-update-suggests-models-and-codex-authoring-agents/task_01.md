---
task: task_01
spec: 0434-baseline-update-suggests-models-and-codex-authoring-agents
status: pending
type: test
complexity: medium
---

# Task 01: Hold the plan to the Codex Role record of the Run machine's Codex

## Overview

Every Codex Role this Spec generates rests on facts about how Codex loads a role file. The Supervisor session measures those facts outside the Agent sandbox and records them, before the Spec is queued, in the `## Codex agent files` section of the model reference document. This Task adds the test that holds the plan to that record: it reads the record, refuses a record that is missing, of another Codex version, or states a needed fact that does not hold, and so stops the Run before anything is built on an unproven mechanism. The Task measures nothing and makes no record.

## Requirements

1. MUST add `TestTheCodexRoleRecordHoldsThePlan` in the docscontract package, with the build tag and the `//verify:always` marker the other tests of that package carry. It reads the `## Codex agent files` section of `docs/references/model-selection.md` as API Contract 1 of the TechSpec defines it.
2. MUST fail when any of the lines `Codex version:`, `Measured:`, `Trust given by:`, `Reading setting:` or `Reading setting check:` is missing, and when any of the three fenced samples is missing: the measured role file, the configuration lines that carried the trust, and Codex's usage-limit lines.
3. MUST fail when fact (a1), (a2), (b1), (b2) or (d) is not `holds`; when `Trust given by:` is `invocation override`, so a trust that reached Codex only through an invocation override never passes; when fact (c) does not state `file wins`, `start value wins` or `start value refused`; and when the reading lines differ from `Reading setting: none` and `Reading setting check: not needed`. Require the Supervisor's trusted writable parent (`on-request`, `workspace-write`, no YOLO), the candidate `sandbox_mode = "read-only"`, the effective sandbox from the child's own turn after inherited history and all four observations (file read, command, write and nested agent). The child retained `workspace-write`, returned the token, ran `pwd`, created `probe.txt` and started another reader. Accept this failure of isolation for authoring only.
4. MUST define the test flag `-codex-version`. With the flag, the test also fails when its text differs from the record's `Codex version:` value, an empty text included; without it, as in CI, the version is not compared.
5. MUST hold the rules of requirements 2 to 4 in one function that a second test, `TestTheCodexRoleRecordCheckRefusesEachGap`, exercises with one record text per failure condition and one that passes. That test reads no file outside the package's test data and needs no Codex.
6. MUST NOT start Codex, read the user's Codex configuration, or write any file; the record and the Spec's `references/` are read-only here.
7. MUST NOT change the record. On the tree of the planning change the record of 2026-12-10 fails this test; the Supervisor replaces it before the Spec is queued, and a record that still fails returns the Spec to the maintainer.

## Subtasks

- [ ] Parse the record's lines, fact rows and fenced samples into one value.
- [ ] Write the check function for every failure condition of API Contract 1.
- [ ] Add the `-codex-version` flag and the comparison.
- [ ] Add the table test with one case per failure condition and one passing case.
- [ ] Add the test that reads the real record.

## Acceptance Criteria

- [ ] `TestTheCodexRoleRecordCheckRefusesEachGap` fails a record for each of: a missing line, a missing sample, each of (a1), (a2), (b1), (b2) and (d) stated `fails`, trust given by an invocation override, fact (c) unstated, either reading line changed, a read-only parent, missing parent or child permissions, candidate configuration alone, any omitted probe outcome, and a version that differs from the flag; it passes the complete record with the writable child and no reading role.
- [ ] `TestTheCodexRoleRecordHoldsThePlan`, run with `-codex-version "$(codex --version)"`, passes only on a machine whose installed Codex is the record's version and whose record holds every needed fact.
- [ ] Outside evidence: the facts the test reads come from Codex itself, measured by the Supervisor with `codex exec --json` on the Run machine and kept with their raw commands and output in this Spec's `references/`; the record of 2026-12-10 (`2026-12-10-codex-agent-file-characterization.md`) is the first such measurement and fails the test.
- [ ] No file under the user's home directory is read or written by either test.

## Context

- instruction: `docs/references/model-selection.md`
- instruction: `internal/docscontract/model_selection_test.go`
- creates: `internal/docscontract/codex_role_record_test.go`

## Consumers

None. The Task adds a test and changes no route, signature, persisted format or report.

## Verification

- `f="$(mktemp)"; nice go test -count=1 -tags docscontract -v -run '^(TestTheCodexRoleRecordHoldsThePlan|TestTheCodexRoleRecordCheckRefusesEachGap)$' ./internal/docscontract -args -codex-version "$(codex --version)" > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestTheCodexRoleRecordHoldsThePlan TestTheCodexRoleRecordCheckRefusesEachGap; do grep -q -- "--- PASS: $t " "$f" || { cat "$f"; printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0 on the Run machine once the Supervisor's record matches its Codex; it fails before the work, because neither test exists, and afterwards whenever the record is missing, of another version or fails a needed fact.

## References

- `_prd.md` → Core Feature 9, Core Feature 10, Success Metric 3.
- `_techspec.md` → API Contract 1, Build Order 1, Testing Approach (Record), Risks & Considerations.
- `references/2026-12-10-codex-agent-file-characterization.md`.
- ADR-0499, ADR-0500.
