---
schema: roundfix/archive-record/v1
spec: 0429-the-repository-verification-spends-less-time-and-runs-on-linux
title: The repository verification spends less time and runs on Linux
status: archived
created: "2026-12-07"
archived: "2026-12-08"
disposition: qa-override
source: docs/specs/0429-the-repository-verification-spends-less-time-and-runs-on-linux
source_revision: 2ac36ce61672376604f7cf2b2dd3a63084d88aaf
qa_task: task_04
qa_report: ""
qa_verdict: ""
unproven: []
qa_override: true
qa_override_approval: DECISÃO DE MARCIO 01a25789-9577 (08/12/2026, via Praetor)
qa_override_reason: 'QA runs 6 (run_20261208T192931Z_40c05cd30882db10, paired base/candidate timing: suite 93%, internal/cli 95%, internal/baseline 69%, daemon test 71%, gate 75%; built-product sync byte-identical) and 7 (run_20261208T204356Z_5741f70931d958bb: R3, R4, R6, R7, R9 pass; R1/R2 skipped by a QA setup error) cover every row; R5 from run_agent_selections of run_20261208T110548Z_0fb4a4b79a0a5e53 (task_01-03 codex gpt-6.1-sol high); R8 is the delivery Pull Request itself.'
qa_override_qa_outcome: missing
qa_override_qa_task_status: pending
qa_override_revision: 2ac36ce61672376604f7cf2b2dd3a63084d88aaf
adrs: []
sources: []
regeneration:
  - command: go run -buildvcs=false ./cmd/roundfix baseline update --repo . --no-skills --yes
    outputs:
      - docs/agents/setup-context.json
promoted: []
pull_request: "1013"
type: refactor
---

# The repository verification spends less time and runs on Linux

The repository's own verification is over its time: the pull request window reads a median of 505 s against 480 s, and the Task settlement window is still open far above its number. Most of the time goes to a few tests that repeat work, not to coverage. An asset sync starts about 480 Git processes, one gate test compiles the standard library into an empty cache, two policy tests run 24 shapes one after another, and 326 CLI tests each build the same seeded repository with five Git processes.
