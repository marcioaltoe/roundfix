# Supplied QA evidence for Spec 0445

Row R3 of the QA Report of run_20261210T080309Z_b18150306e05f50b, run by the Supervisor on the droplet on 2026-12-10 outside the Codex sandbox, in the Run worktree at 81be69fb (exit 0):

```text
=== RUN   TestArchiveRecordOutcomeKeepsTheFloorUnderALongFrontMatter
=== PAUSE TestArchiveRecordOutcomeKeepsTheFloorUnderALongFrontMatter
=== RUN   TestRecordArchivePullRequestKeepsTheBodyBytes
=== PAUSE TestRecordArchivePullRequestKeepsTheBodyBytes
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField
=== PAUSE TestRecordArchivePullRequestChangesOnlyThatField
=== RUN   TestArchiveRecordStaysWithinTheTargetSize
=== PAUSE TestArchiveRecordStaysWithinTheTargetSize
=== RUN   TestArchiveRecordShorteningKeepsGitLocatorsWhole
=== PAUSE TestArchiveRecordShorteningKeepsGitLocatorsWhole
=== CONT  TestArchiveRecordOutcomeKeepsTheFloorUnderALongFrontMatter
=== CONT  TestArchiveRecordShorteningKeepsGitLocatorsWhole
=== CONT  TestArchiveRecordStaysWithinTheTargetSize
=== CONT  TestRecordArchivePullRequestChangesOnlyThatField
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/pass/short
=== CONT  TestRecordArchivePullRequestKeepsTheBodyBytes
--- PASS: TestRecordArchivePullRequestKeepsTheBodyBytes (0.00s)
--- PASS: TestArchiveRecordOutcomeKeepsTheFloorUnderALongFrontMatter (0.01s)
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/pass/long
--- PASS: TestArchiveRecordStaysWithinTheTargetSize (0.02s)
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/partial/short
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/partial/long
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/qa-override/short
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/qa-override/long
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/superseded/short
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/superseded/long
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/failed-qa/short
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/failed-qa/long
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/no-qa/short
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/no-qa/long
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/malformed
=== RUN   TestRecordArchivePullRequestChangesOnlyThatField/missing
--- PASS: TestRecordArchivePullRequestChangesOnlyThatField (0.07s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/pass/short (0.01s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/pass/long (0.01s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/partial/short (0.01s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/partial/long (0.00s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/qa-override/short (0.01s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/qa-override/long (0.01s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/superseded/short (0.01s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/superseded/long (0.01s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/failed-qa/short (0.00s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/failed-qa/long (0.00s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/no-qa/short (0.00s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/no-qa/long (0.01s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/malformed (0.00s)
    --- PASS: TestRecordArchivePullRequestChangesOnlyThatField/missing (0.00s)
--- PASS: TestArchiveRecordShorteningKeepsGitLocatorsWhole (0.59s)
PASS
suiteguard: guard cost: measured 3613 paths; fingerprint took 288.763171ms before and 264.940354ms after
ok  	roundfix/internal/spec	1.162s
```
