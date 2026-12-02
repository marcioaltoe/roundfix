# Sources of Spec 0424

## 1. The maintainer's decision

ai-memory message `01a23494-62bd-7341-aaf6-1db9acb53397`, from the Praetor, 2026-12-01: the maintainer's standing decision of 2026-12-01 21:56 BRT for continuous work up to the merge, quoted verbatim in the archived Spec 0423's `references/sources.md` section 1. Its scope keeps an ADR behind a decision request; this Spec's ADR is requested in ai-memory message `01a23576-e620-7322-a4d5-b8337f8a091b` (2026-12-02), and the Praetor accepted the item on 2026-12-02 (~03:50 BRT, session message) as continuous work.

## 2. The Vortex account (outside evidence)

Cross-project message `01a2168c-7b8e-7580-9d8e-8f08971b2f10` from the Vortex project, 2026-11-26, recorded in the two adopted entries. In the delivery of Vortex Spec 0222, a repository Roundfix did not build:

- the QA of one Run wrote `qa-report-2026-11-26-01.md` with two sets of `status`, `build`, `surfaces` and `user_flow_executables`, the first closed with 8 executables and the second in progress with `[]`, and the sections `## Findings`, `## Blocked and skipped` and `## Coverage` twice; the queue stopped as "QA verdict unreadable";
- the whole `qa/` folder was then removed from the item branch, in a commit that also reopened the QA Task, and the next Run seeded the malformed `-01` and the earlier failed report again beside the new `-02`, whose `Row carry-forward` table listed rows that its own Results did not hold.

## 3. The code read on 2026-12-02 at `f71776bb`

- `internal/daemon/qa_prior_pass.go`, `findRecordedPriorQAPass` and `copyPriorQAPass`: the next Run imports byte for byte the newest QA Report commit that its history does not contain; nothing compares the candidate with a removal on the item branch, and only the candidate's newest report passes the shape check.
- `internal/spec/qa.go`, `splitQAReportFrontmatter`: only the first front-matter block is read; a key other than `verdict:` may repeat, and a second block after it is never seen.
