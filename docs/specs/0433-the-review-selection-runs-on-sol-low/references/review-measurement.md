# Review measurement of 2026-12-07

The outside evidence for this Spec. The Supervisor ran the measurement on
2026-12-07, as the maintainer's decision 01a252e5 asked, and the maintainer
chose the `review` selection from its summary (decision 01a2531d).

## Method

- **Sample.** Eight Pull Requests of this repository, already merged, each
  with a defect that a later Pull Request fixed. A Pull Request entered the
  sample when the fix changes lines that `git blame` gives to it and a source
  names the cause: the body of the fixing Pull Request, the PRD of the fixing
  Spec, or a Backlog Entry.
- **Candidates.** The pre-PR review ran on each Pull Request at its merge
  commit, against the parent commit on `main`, on `codex / gpt-6.2-sol / low`,
  `codex / gpt-6.1-terra / medium` and `codex / gpt-6.1-terra / high`.
- **Classification.** The Supervisor read every finding against the code at
  the merge commit. `HIT` names the root cause of the known defect.
  `VALID-OTHER` is another real defect or a real mismatch between code and
  documents. `NOISE` is speculative, wrong or a wording remark. The review's
  own validation kept every finding ("stands") and dismissed none.
- **Cost.** Credits are computed from the token counts of each run at the
  Standard rates of the Codex rate card, per million tokens of input, cached
  input and output: 50, 2.5 and 250 for `gpt-6.2-sol`; 25, 1.25 and 125 for
  `gpt-6.1-terra`.
- **Time.** Seconds per review run.

## Summary

| Candidate | Known defects found, of 8 | Real findings (`HIT` + `VALID-OTHER`) | Noise | Precision | Credits per Pull Request | Seconds per Pull Request |
| --- | --- | --- | --- | --- | --- | --- |
| `gpt-6.2-sol` at `low` | 2 | 17 (2 + 15) | 16 | 52% (17 of 33) | 5.85 | 103 |
| `gpt-6.1-terra` at `medium` | 0 | 5 (0 + 5) | 2 | 71% (5 of 7) | 1.41 | 48 |
| `gpt-6.1-terra` at `high` | 0 | 7 (0 + 7) | 3 | 70% (7 of 10) | 1.36 | 48 |

Totals over the eight Pull Requests: 46.79 credits and 824 seconds for Sol,
11.24 and 386 for Terra at `medium`, 10.84 and 380 for Terra at `high`. Every
candidate missed six of the eight known defects. Sol found the defects of
#759 and #742.

The 17 real findings of Sol include its two hits. The question put to the
maintainer said "2/8 conhecidos + 17 reais"; read as 17 further findings it
overstates Sol by two, and the order of the three candidates is the same
either way.

## The eight Pull Requests

| # | Defective PR (merge / base short) | Size all / Go | Defect | Fixed by | Conf. |
|---|---|---|---|---|---|
| 1 | #774 0360 build cache bound, full disk (2aa3c360 / c249c85d) | 55f +1484/-1880 / Go +1284/-46 | disk-full tests hard-code real host path /tmp/x; ENOTDIR not handled by ancestor walk | #799 (15811f11) | high |
| 2 | #709 0329 skills lock matches installed (461e64b5 / 96e7f105) | 46f +1406/-1702 / Go +1222/-18 | RecordInstalledOwnedSkills rewrites only computedHash, leaves stale `ref` | #744 (5fd01d70) | high |
| 3 | #903 0402 recommend authoring declaration (7b9bbe94 / 62971267) | 40f +678/-1136 / Go +501/-19 | researcher recommendation declares no research tools (no WebSearch/WebFetch) | #923 (6cd5aa2a) | high |
| 4 | #759 0356 main merge is a review delta (f0db7127 / f3018091) | 36f +987/-1744 / Go +861/-21 | conflicting carry keeps original measurement; main's work shows as candidate change, lineage restarts | #837 (4e945aea) | medium |
| 5 | #742 0345 retry after precondition refusal (20d8b797 / 1e7f3b43) | 22f +319/-1195 / Go +165/-0 | refusal guard ignores report read errors (`err == nil && ...`), malformed report imported | #985 (fbf85b4d) | low-med |
| 6 | #821 0374 machine verification capacity (996769bb / d8158b00) | 50f +2721/-2136 / Go +2239/-50 (over target) | nil `workflow.log` written in Gate -> Delivery Owner panics when waiting for capacity | #847 (32b39e54) | high |
| 7 | #887 0398 status view with forecasts (16428f65 / 5d4bc999) | 47f +4039/-2814 / Go +3230/-17 (over target) | (a) Task counts read from checkout, not Item Branch; (b) renamed Spec listed twice | #930 (96eca968), #917 (e3636ec9) | high |
| 8 | #962 0421 test time targets (023ffc2e / 3efb7245) | 102f +4101/-4832 / Go +3289/-2005 (far over target) | in internal/gatetime: git_root vs repository_root filter; unbounded `gh run view` loop; test reads live doc | #970 (77a900af), #966 (8ac0224b) | high |

"Conf." is the confidence that the later fix repairs a defect this Pull
Request introduced. Items 6 to 8 are above the size the sample aimed for,
about 1,500 changed Go lines, and stayed in the sample.

## Per Pull Request

| PR | GT conf | variant | known defect found | HIT | VALID-OTHER | NOISE | seconds | credits |
|---|---|---|---|---|---|---|---|---|
| #774 | high/med | gpt-6.2-sol low | no | 0 | 2 | 3 | 107 | 5.98 |
| #774 | high/med | gpt-6.1-terra medium | no | 0 | 1 | 0 | 45 | 1.04 |
| #774 | high/med | gpt-6.1-terra high | no | 0 | 1 | 1 | 41 | 1.44 |
| #709 | high | gpt-6.2-sol low | no | 0 | 1 | 2 | 125 | 5.88 |
| #709 | high | gpt-6.1-terra medium | no | 0 | 0 | 0 | 46 | 1.03 |
| #709 | high | gpt-6.1-terra high | no | 0 | 0 | 0 | 47 | 1.03 |
| #903 | high | gpt-6.2-sol low | no | 0 | 2 | 1 | 103 | 4.55 |
| #903 | high | gpt-6.1-terra medium | no | 0 | 0 | 0 | 51 | 1.10 |
| #903 | high | gpt-6.1-terra high | no | 0 | 0 | 0 | 51 | 0.43 |
| #759 | medium | gpt-6.2-sol low | yes | 1 | 1 | 1 | 88 | 4.24 |
| #759 | medium | gpt-6.1-terra medium | no | 0 | 1 | 0 | 49 | 0.47 |
| #759 | medium | gpt-6.1-terra high | no | 0 | 1 | 0 | 47 | 1.00 |
| #742 | low-med | gpt-6.2-sol low | yes | 1 | 0 | 3 | 102 | 3.45 |
| #742 | low-med | gpt-6.1-terra medium | no | 0 | 0 | 0 | 52 | 0.62 |
| #742 | low-med | gpt-6.1-terra high | no | 0 | 0 | 0 | 48 | 0.10 |
| #821 | high | gpt-6.2-sol low | no | 0 | 3 | 1 | 86 | 5.29 |
| #821 | high | gpt-6.1-terra medium | no | 0 | 0 | 0 | 56 | 1.99 |
| #821 | high | gpt-6.1-terra high | no | 0 | 2 | 0 | 51 | 1.81 |
| #887 | high | gpt-6.2-sol low | no | 0 | 2 | 3 | 72 | 6.48 |
| #887 | high | gpt-6.1-terra medium | no | 0 | 1 | 1 | 43 | 2.15 |
| #887 | high | gpt-6.1-terra high | no | 0 | 2 | 1 | 43 | 2.16 |
| #962 | high | gpt-6.2-sol low | no | 0 | 4 | 2 | 141 | 10.91 |
| #962 | high | gpt-6.1-terra medium | no | 0 | 2 | 1 | 44 | 2.84 |
| #962 | high | gpt-6.1-terra high | no | 0 | 1 | 1 | 52 | 2.86 |

## Findings

Each line is one finding: the Pull Request, the candidate, the finding's
number, where it points, its class and the reason for the class. The lines
are the Supervisor's; one names a decision record by its number alone.

```text
#709 gpt-6.2-sol low F1 `internal/baseline/owned_skills_lock.go:98-121` **NOISE**: speculative read-modify-write race on skills-lock.json; no concurrent writer shown
#709 gpt-6.2-sol low F2 `internal/daemon/task_engine.go:901-904` **VALID-OTHER**: real: taskWithRequiredRepositoryVerification keeps an earlier copy in place, but the user guide says it runs as the attempt's last command (task_engine.go:1374-1389)
#709 gpt-6.2-sol low F3 `docs/user-guide/commands/implement.md:110-112` **NOISE**: documentation wording nit, not a defect
#742 gpt-6.2-sol low F1 `internal/daemon/qa_prior_pass.go:399-402` **HIT**: same root cause as known defect: qa_prior_pass.go:399-400 ignores ReadQAReportFile error (err == nil && ...), malformed report is imported
#742 gpt-6.2-sol low F2 `internal/daemon/qa_prior_pass_test.go:449-449` **NOISE**: test-hygiene speculation; the test asserts other behaviour and grep is standard
#742 gpt-6.2-sol low F3 `.agents/skills/roundfix/references/implement.md:216-219` **NOISE**: speculative procedure scenario in skill doc, unverified
#742 gpt-6.2-sol low F4 `skills/roundfix/references/implement.md:216-219` **NOISE**: duplicate of F3 for the shipped copy
#759 gpt-6.1-terra high F1 `internal/cli/review_effective_base.go:39-39` **VALID-OTHER**: real: git merge-tree --write-tree writes objects while docs say deliver status is read-only (minor)
#759 gpt-6.1-terra medium F1 `internal/cli/review_lineage_notice.go:42-42` **VALID-OTHER**: real: same merge-tree --write-tree write from deliver status vs documented read-only (minor)
#759 gpt-6.2-sol low F1 `internal/cli/review.go:771-771` **HIT**: review.go:771 discards the carried flag of reviewMeasuredFrom; a conflicting carry keeps the old measurement so the delta includes main's work (same root cause as known defect, different caller)
#759 gpt-6.2-sol low F2 `internal/cli/deliver.go:438-438` **VALID-OTHER**: real: same merge-tree write from read-only deliver status (minor)
#759 gpt-6.2-sol low F3 `internal/cli/deliver.go:172-175` **NOISE**: unverifiable race, affects only an informational notice
#774 gpt-6.1-terra high F1 `Makefile:63-64` **VALID-OTHER**: real limitation: the trimmer is built with go run using the cache it must shrink, so a full disk can defeat it (degrades to a warning)
#774 gpt-6.1-terra high F2 `internal/cli/deliver_disk_full.go:29-30` **NOISE**: stale-log misclassification needs a narrow failure path; log is replaced on failure and removed on success
#774 gpt-6.1-terra medium F1 `Makefile:65-65` **VALID-OTHER**: real limitation: same go run of the trimmer on a full disk
#774 gpt-6.2-sol low F1 `Makefile:65-66` **NOISE**: shell injection via TMPDIR/GOCACHE requires a hostile environment; not a realistic defect
#774 gpt-6.2-sol low F2 `internal/delivery/engine.go:1298-1300` **NOISE**: store write failure would already break the queue; advisory-only claim is weak
#774 gpt-6.2-sol low F3 `internal/cli/deliver_disk_full.go:82-82` **NOISE**: deliberate 64 KiB tail bound; speculative
#774 gpt-6.2-sol low F4 `internal/cli/deliver_disk_full.go:47-53` **VALID-OTHER**: real: AvailableBytes stays 0 when the ancestor lookup fails (deliver_disk_full.go:47-53); near-miss of known defect (the ENOTDIR walk) but blames the fallback, not the walk
#774 gpt-6.2-sol low F5 `README.md:150-152` **VALID-OTHER**: real doc/code mismatch: README says every building/testing target runs gocache-bound, but baseline-digests, skills-check, skills-sync-check do not
#821 gpt-6.1-terra high F1 `internal/store/machine_verification.go:326-328` **VALID-OTHER**: real: unreadable entries are collected (Unreadable) but never counted in admission (machine_verification.go:173,317)
#821 gpt-6.1-terra high F2 `internal/store/machine_verification.go:245-246` **VALID-OTHER**: real: sequence file rewritten non-atomically with os.WriteFile; a kill leaves it empty and every acquisition fails (still on main)
#821 gpt-6.2-sol low F1 `internal/config/config.go:536-536` **VALID-OTHER**: real: verified yaml.v3 decodes 0.5 into *int as 0, silently disabling the limit
#821 gpt-6.2-sol low F2 `internal/store/machine_verification.go:246-246` **VALID-OTHER**: real: non-atomic sequence write blocks all verification when truncated
#821 gpt-6.2-sol low F3 `internal/store/machine_verification.go:173-173` **VALID-OTHER**: real: unreadable holder entries do not count against capacity
#821 gpt-6.2-sol low F4 `internal/daemon/task_engine.go:383-383` **NOISE**: narrow timer race, unverified
#887 gpt-6.1-terra high F1 `internal/queueforecast/forecast.go:62-62` **VALID-OTHER**: real: start gaps use every Spec with a Run (NewBasis, forecast.go:67-69) while CONTEXT defines the basis as delivered Specs
#887 gpt-6.1-terra high F2 `internal/queueforecast/forecast.go:184-185` **VALID-OTHER**: real: counted++ counts planned rows above the anchor too (forecast.go:199), unlike the documented "rows behind"
#887 gpt-6.1-terra high F3 `internal/cli/follow_up_status.go:203-203` **NOISE**: nothing_to_do is debatable; pending specs already cover authoring Spec folders
#887 gpt-6.1-terra medium F1 `internal/queueforecast/forecast.go:64-64` **VALID-OTHER**: real: same start-gap basis includes undelivered Specs
#887 gpt-6.1-terra medium F2 `internal/cli/follow_up_status.go:202-202` **NOISE**: same nothing_to_do debate, by design
#887 gpt-6.2-sol low F1 `internal/cli/follow_up_history.go:91-91` **NOISE**: speculative about merge commit timestamps; deliveries are squash merges
#887 gpt-6.2-sol low F2 `internal/queueforecast/forecast.go:198-218` **VALID-OTHER**: real: forecast counts eligible rows from the top, not behind the anchor
#887 gpt-6.2-sol low F3 `internal/cli/follow_up_queue.go:99-99` **VALID-OTHER**: plausible real: rows are marked Planned without a check that the PRD reached the default branch (follow_up_queue.go:99); weak
#887 gpt-6.2-sol low F4 `internal/queueforecast/forecast.go:67-67` **NOISE**: zero Plan meaning "predates window" is documented design
#887 gpt-6.2-sol low F5 `internal/cli/follow_up_queue.go:246-250` **NOISE**: symlinked backlog read in the user's own checkout; negligible threat
#903 gpt-6.2-sol low F1 `skills/roundfix/references/modes.md:60-60` **VALID-OTHER**: real doc flow bug: modes.md step 3 stops on baseline "current" before step 5 can relay the undeclared recommendation
#903 gpt-6.2-sol low F2 `skills/roundfix/references/setup.md:197-197` **VALID-OTHER**: real doc inaccuracy: code recommends when any installed authoring skill is unpublished (installedUnpublishedAuthoringSkills), setup.md says none published
#903 gpt-6.2-sol low F3 `CONTEXT.md:978-982` **NOISE**: definition wording nit
#962 gpt-6.1-terra high F1 `.github/workflows/ci-verify.yml:27-27` **NOISE**: wrong: go ignores GOFLAGS entries a command does not know
#962 gpt-6.1-terra high F2 `internal/gatetime/windows.go:33-41` **VALID-OTHER**: real: Windows always takes the first N samples after since, so -latest/recovery cannot change a closed window (windows.go:31-42); conflicts with decision record 0453 hold-until-time-returns
#962 gpt-6.1-terra medium F1 `internal/verifyselect/plan.go:48-52` **NOISE**: speculative ordering of settlement vs archive detection, not verified
#962 gpt-6.1-terra medium F2 `internal/gatetime/windows.go:34-41` **VALID-OTHER**: real: same first-N window ignoring -latest
#962 gpt-6.1-terra medium F3 `internal/gatetime/gatetime.go:150-158` **VALID-OTHER**: real: package-level failure output is collected but only printed for test-level failures (gatetime.go:157-166)
#962 gpt-6.2-sol low F1 `.github/workflows/release.yml:61-61` **NOISE**: check name from github-actions app on the same SHA; repository-controlled, weak
#962 gpt-6.2-sol low F2 `.github/workflows/ci-verify.yml:57-59` **VALID-OTHER**: real but low: each matrix part merges main at its own time (ci-verify.yml:57-59), so parts can test different trees
#962 gpt-6.2-sol low F3 `internal/verifyselect/plan.go:66-66` **VALID-OTHER**: real gap: package selection follows imports only; cmd/roundfix change does not select tests that build the binary
#962 gpt-6.2-sol low F4 `internal/gatetime/windows.go:32-41` **VALID-OTHER**: real: same first-N window ignoring -latest
#962 gpt-6.2-sol low F5 `internal/gatetime/gatetime.go:155-165` **VALID-OTHER**: real: same package-level output dropped
#962 gpt-6.2-sol low F6 `internal/cli/detach_unix_test.go:235-248` **NOISE**: test-timing speculation, unverified
```

Runs that returned no finding: #709, #742 and #903 on both Terra efforts, and
#821 on Terra at `medium`.

## Limits

- Eight Pull Requests and one run per candidate: the figures order the
  candidates and do not estimate a rate.
- One reader classified the findings.
- No higher effort of `gpt-6.2-sol` and no other model was measured.
- The known defects are those a later fix names; a finding classed
  `VALID-OTHER` may be a defect nobody fixed yet.
