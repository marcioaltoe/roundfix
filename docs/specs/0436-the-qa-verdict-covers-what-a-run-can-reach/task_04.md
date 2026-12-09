---
task: task_04
spec: 0436-the-qa-verdict-covers-what-a-run-can-reach
status: pending
type: backend
complexity: high
---

# Task 04: Post-Merge Checks are recorded, listed, closed and counted in the status view

## Overview

The Archive Record of a Spec lists its Post-Merge Checks under the optional key `post_merge_checks`, whatever the QA verdict, and a record without a check keeps the bytes it has today. `roundfix post-merge list` lists the open checks of a repository with their owner and due date, `roundfix post-merge close` closes one as met or not met in a tracked closure file and commits nothing, and the status view of the Follow-up Command counts the open checks and shows each overdue one. The slice is demoable in a scratch repository: archive a Spec with a declaration, list it, close it, and list nothing.

## Requirements

1. MUST write `post_merge_checks` into the Archive Record as the TechSpec's Data Models state: after `unproven`, only when the Spec has a check, under every disposition but `cancelled`, also under a QA Archive Override or a Declared QA Decline; a declaration with several criteria is one check whose `criterion` joins them with `; `; a declaration that is a check is no longer written under `unproven`; a declaration without an owner and a deadline is written there as today, only under a `partial`. The schema stays `roundfix/archive-record/v1`; a record with no check has the bytes it has today (invariant 2); the text of a check is relinked by the code path that relinks the `unproven` entries.
2. MUST add `ReadPostMergeClosures` and `ClosePostMergeCheck` reading and writing `docs/references/post-merge-checks/<slug>.md` in the format of the TechSpec's Data Models (Closure file); no command of this Spec rewrites an Archive Record (invariant 5), and no test writes a closure file of this repository.
3. MUST add `roundfix post-merge list [--format <text|json>]` as API Contract 9 states, reading the day of the merge as the committer day, in UTC, of the commit that added the record on the first-parent history of the Default Branch Head, ordering by due date, Spec and position with the checks that wait for the merge last, and reading an absent archive root as empty; and `roundfix post-merge close` as API Contract 10 states, with its refusals, its usage exit 2 and today's UTC date. Both take an injectable clock in tests.
4. MUST add to `roundfix follow-up --status` the `Post-merge checks:` line after `Delegated decisions` and before `Sources`, one indented line for each overdue check, the JSON key `post_merge_checks` with `open`, `overdue` and `overdue_checks`, and the `unavailable (<reason>)` form, as API Contract 11 states; an open or overdue check does not change `state`.
5. MUST assert Surface Transcripts 1, 2, 3, 4, 5 and 7 of the TechSpec, each whole in one named test, every line of standard output and standard error in order and the exit code, with only each transcript's declared variations: `TestPostMerge0436SurfaceTranscript1` to `TestPostMerge0436SurfaceTranscript5` and `TestFollowUpStatus0436SurfaceTranscript7`, through `cli.Run` against temporary Git repositories with a merged and an unmerged record.
6. MUST add `roundfix post-merge` to the Flow Command List and record the flow rules with `go test ./internal/flowpermissions -run '^TestCodexRulesFile$' -record-codex-rules`, keeping the released list sorted.
7. MUST describe the key and the commands in the archive-spec skill and in the Roundfix skill with its command index row, its archive, follow-up, modes and spec-delivery references; state that a closure's text holds no client data and no contact detail; write the guide page `docs/user-guide/commands/post-merge.md` with its row in `docs/user-guide/commands.md` and its row in the command reference table of `docs/user-guide/usage.md`; describe the key in the user guide's `archive` page and the new section in its `follow-up` page; add the Skill Coverage Map entries `command post-merge` and `guide docs/user-guide/commands/post-merge.md` and add the new source to the `command follow-up` entry.
8. MUST add **Post-Merge Check** to `CONTEXT.md` and change the definitions of **Archive Record** and **Follow-up Command** through domain-modeling, so each names the Post-Merge Checks it records or counts.
9. MUST add the tests named in Verification; every new or changed top-level test calls `t.Parallel()` first. `internal/cli/cli_test.go` keeps its bytes.
10. MUST regenerate the mirrors with `make skills-sync`, record each changed skill's version with `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, and record the Behavior Surface Record with `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`; each command writes only the outputs the Spec's `_authorization.md` lists for it.
11. MUST NOT change a Governed Path other than these paths of the Spec's `_authorization.md`: `internal/spec/archive.go`, `.agents/skills/archive-spec/SKILL.md`, `skills/archive-spec/SKILL.md`, `.agents/skills/roundfix/SKILL.md`, `skills/roundfix/SKILL.md`, `.agents/skills/roundfix/references/archive.md`, `.agents/skills/roundfix/references/follow-up.md`, `.agents/skills/roundfix/references/modes.md` and `.agents/skills/roundfix/references/spec-delivery.md`. The `_authorization.md` list bounds the Governed Paths and no other path; this Task also changes the ordinary paths its Context declares, which are not Governed Paths: the Go sources and tests of the Archive Record, the closures, the two commands, the status view and the Flow Command List with its released list and rules record, the mirrors under `skills/roundfix/references/`, the user-guide pages, `docs/references/skill-coverage.json`, `CONTEXT.md`, `skills/testdata/owned-skill-versions.json` and `docs/references/behavior-surfaces.json`.

## Subtasks

- [ ] The `post_merge_checks` key in the Archive Record.
- [ ] The closure file reader and writer.
- [ ] `roundfix post-merge list` and `roundfix post-merge close`, with the Flow Command List entry.
- [ ] The section of the status view.
- [ ] The six Surface Transcripts.
- [ ] Skills, guide pages, Skill Coverage Map entries and glossary.

## Acceptance Criteria

- [ ] A record of a Spec with one declaration that names an owner and a deadline lists the check under `pass`, `partial`, `fail`, an override and a decline, and none when cancelled; a record without a check has the bytes it has today.
- [ ] The list shows a merged Spec's check with its due date, marks it overdue after that date, and shows an unmerged Spec's check as waiting for the merge, in text and in JSON.
- [ ] Closing a check writes the closure file and commits nothing; the list then omits it; closing it again, closing an unknown check, an unmerged Spec's check or with a `--record` that is no such file is refused with exit 1.
- [ ] The status view prints the count and each overdue check and keeps its `state`; unreadable records print `unavailable` and exit 0.
- [ ] Surface Transcripts 1 to 5 and 7 hold whole.

## Context

- instruction: `docs/agents/domain.md`
- interface: `internal/spec/archive_record.go`
- interface: `internal/spec/archive.go`
- interface: `internal/spec/archive_record_test.go`
- creates: `internal/spec/post_merge_checks.go`
- creates: `internal/spec/post_merge_checks_test.go`
- creates: `internal/cli/post_merge.go`
- creates: `internal/cli/post_merge_test.go`
- interface: `internal/cli/cli.go`
- interface: `internal/cli/follow_up_status.go`
- interface: `internal/cli/follow_up_status_test.go`
- interface: `internal/flowpermissions/list.go`
- interface: `internal/flowpermissions/testdata/released.txt`
- interface: `internal/flowpermissions/testdata/roundfix-flow.rules.golden`
- interface: `.agents/skills/archive-spec/SKILL.md`
- interface: `skills/archive-spec/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/archive.md`
- interface: `skills/roundfix/references/archive.md`
- interface: `.agents/skills/roundfix/references/follow-up.md`
- interface: `skills/roundfix/references/follow-up.md`
- interface: `.agents/skills/roundfix/references/modes.md`
- interface: `skills/roundfix/references/modes.md`
- interface: `.agents/skills/roundfix/references/spec-delivery.md`
- interface: `skills/roundfix/references/spec-delivery.md`
- creates: `docs/user-guide/commands/post-merge.md`
- interface: `docs/user-guide/commands.md`
- interface: `docs/user-guide/usage.md`
- interface: `docs/user-guide/commands/archive.md`
- interface: `docs/user-guide/commands/follow-up.md`
- interface: `docs/references/skill-coverage.json`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `docs/references/behavior-surfaces.json`
- interface: `CONTEXT.md`

## Consumers

- The Archive Record and the closure file — consumers: `./internal/spec`, `./internal/cli`
- The output of `roundfix follow-up --status` and of the two new commands — consumers: `./internal/cli`
- The Flow Command List and its rules record — consumers: `./internal/flowpermissions`
- The skill text of archive-spec and Roundfix, the command index and the Skill Coverage Map — consumers: `./skills`, `./internal/docscontract`

## Verification

- `out="$(go test -count=1 -v -run '^(TestArchiveRecordListsThePostMergeChecks|TestArchiveRecordWithoutACheckKeepsItsBytes|TestPostMergeClosuresRoundTrip)$' ./internal/spec 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestArchiveRecordListsThePostMergeChecks TestArchiveRecordWithoutACheckKeepsItsBytes TestPostMergeClosuresRoundTrip; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `out="$(go test -count=1 -v -run '^(TestPostMerge0436SurfaceTranscript1|TestPostMerge0436SurfaceTranscript2|TestPostMerge0436SurfaceTranscript3|TestPostMerge0436SurfaceTranscript4|TestPostMerge0436SurfaceTranscript5|TestFollowUpStatus0436SurfaceTranscript7|TestPostMergeListReadsTheMergeDayFromTheDefaultBranch|TestPostMergeCloseRefusals|TestFollowUpStatusCountsThePostMergeChecks)$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; for t in TestPostMerge0436SurfaceTranscript1 TestPostMerge0436SurfaceTranscript2 TestPostMerge0436SurfaceTranscript3 TestPostMerge0436SurfaceTranscript4 TestPostMerge0436SurfaceTranscript5 TestFollowUpStatus0436SurfaceTranscript7 TestPostMergeListReadsTheMergeDayFromTheDefaultBranch TestPostMergeCloseRefusals TestFollowUpStatusCountsThePostMergeChecks; do printf '%s\n' "$out" | grep -q -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t"; exit 1; }; done` — expected: exit 0.
- `grep -q 'post-merge' internal/flowpermissions/list.go && go test -count=1 ./internal/flowpermissions ./internal/spec` — expected: exit 0.
- `grep -F -- '**Post-Merge Check**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Post-Merge Check\*\*(:| —( |$))' && grep -F -- '**Archive Record**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Archive Record\*\*(:| —( |$))' && grep -A1 -E '^[*][*]Archive.Record[*][*]:' CONTEXT.md | grep -qi 'post-merge' && grep -F -- '**Follow-up Command**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Follow-up Command\*\*(:| —( |$))' && grep -A1 -E '^[*][*]Follow-up.Command[*][*]:' CONTEXT.md | grep -qi 'post-merge' && test -f docs/user-guide/commands/post-merge.md && grep -q 'commands/post-merge.md' docs/user-guide/commands.md && cmp -s .agents/skills/roundfix/references/follow-up.md skills/roundfix/references/follow-up.md && go test -count=1 ./skills && go test -count=1 -tags docscontract ./internal/docscontract` — expected: exit 0.

## References

- `_prd.md` → User Story 2, Core Features 11, 12, 13 and 14, Success Metric 1, User Experience, Decisions (delegated: the closure in a tracked file, closing as not met, older `unproven` entries not listed, an overdue check holds nothing).
- `_techspec.md` → Build Order 4, API Contracts 9, 10 and 11, Surface Transcripts 1, 2, 3, 4, 5 and 7, Interfaces (`PostMergeCheck`, `PostMergeClosure`), Data Models (Archive Record, Closure file, invariants 2 and 5), Integration Points, Testing Approach.
- ADR-0467, ADR-0247, ADR-0261, ADR-0262, ADR-0260, ADR-0278, ADR-0308, ADR-0295, ADR-0348, ADR-0184, ADR-0154.
