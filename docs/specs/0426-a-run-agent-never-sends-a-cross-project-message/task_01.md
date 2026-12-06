---
task: task_01
spec: 0426-a-run-agent-never-sends-a-cross-project-message
status: completed
type: backend
complexity: medium
---

# Task 01: Every Daemon prompt forbids a cross-project message

## Overview

This Task delivers the Run Message Rule of `_techspec.md` → Build Order 1. It answers [the decision requests a Run Agent sent from inside a Run](references/2026-11-27-a-run-agent-sends-decision-requests-to-the-coordinator-from-inside-a-run.md) and the later cases of `references/sources.md` section 2. It also writes the Decision Needed Line into the glossary.

## Requirements

1. MUST add to `internal/agent/spec_prompt.go` the exported constant `RunMessageRule`, holding exactly this text on one line: `Inside this Run, send no cross-project message: no decision request, finding or Spec event, through ai-memory or any other channel. Record a decision this work needs on its own line, Decision needed: <question>, in the Task's ## Result, or in the QA report in the QA gate, and hand back; the Supervisor session takes it from there.`
2. MUST include `RunMessageRule` once in `taskExecutionInvariants` as one of its bullet lines, once in `qaGateContract` as one of its bullet lines, once in the prompt `BuildPrompt` builds in `internal/agent/agent.go`, and once in the prompt `buildReviewPrompt` builds in `internal/cli/review.go`, every review segment and round included.
3. MUST add `TestEveryDaemonPromptForbidsACrossProjectMessage` to `internal/agent/spec_prompt_test.go`, calling `t.Parallel()` first: the Task prompt, the QA prompt and the batch prompt each contain `RunMessageRule` exactly once.
4. MUST add `TestTheReviewPromptForbidsACrossProjectMessage` to `internal/cli/review_test.go`, calling `t.Parallel()` first: `buildReviewPrompt` output contains `RunMessageRule` exactly once. Update any existing assertion of the whole review or Task prompt text only by the added rule.
5. MUST add the glossary entry for **Decision Needed Line** to `CONTEXT.md` through domain-modeling, with the definition `_techspec.md` → Glossary gives and a link to ADR-0458, and add to the existing **Cross-project Message** entry one sentence: an Agent inside a Daemon-assigned Run never sends one and records the decision it needs on a Decision Needed Line.
6. MUST add to `docs/user-guide/commands/review.md` one sentence saying that the review prompt forbids the reviewer a cross-project message.
7. MUST record the Coverage Review of the review surfaces, which `_prd.md` → Skills lists as unchanged, by running `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` after the edits, and MUST NOT change any skill file.

## Subtasks

- [ ] Add the rule constant and put it in the four prompts.
- [ ] Add the two prompt tests.
- [ ] Write the glossary entries.
- [ ] Record the skill coverage.

## Acceptance Criteria

- [ ] The Task, QA, batch and review prompts each carry the rule once.
- [ ] `CONTEXT.md` defines the Decision Needed Line and the Cross-project Message entry names the exception.

## Context

- instruction: `docs/adr/0458-a-run-agent-sends-no-cross-project-message-and-records-the-decision-it-needs.md`
- interface: `internal/agent/spec_prompt.go`
- interface: `internal/agent/agent.go`
- interface: `internal/agent/spec_prompt_test.go`
- interface: `internal/cli/review.go`
- interface: `internal/cli/review_test.go`
- interface: `CONTEXT.md`
- interface: `docs/user-guide/commands/review.md`
- interface: `docs/references/behavior-surfaces.json`
- interface: `docs/references/skill-coverage.json`

## Consumers

- the prompts every Agent session receives — consumers: `./internal/agent`, `./internal/cli`, `./internal/daemon`

## Verification

- `out="$(go test -count=1 -timeout 20m -v -run '^TestEveryDaemonPromptForbidsACrossProjectMessage$' ./internal/agent 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- '--- PASS: TestEveryDaemonPromptForbidsACrossProjectMessage ' || { echo 'missing PASS: TestEveryDaemonPromptForbidsACrossProjectMessage' >&2; exit 1; }; out="$(go test -count=1 -timeout 20m -v -run '^TestTheReviewPromptForbidsACrossProjectMessage$' ./internal/cli 2>&1)" || { printf '%s\n' "$out"; exit 1; }; printf '%s\n' "$out" | grep -q -- '--- PASS: TestTheReviewPromptForbidsACrossProjectMessage ' || { echo 'missing PASS: TestTheReviewPromptForbidsACrossProjectMessage' >&2; exit 1; }; go test -count=1 -timeout 20m ./internal/agent ./internal/daemon && go test -count=1 -timeout 30m ./internal/cli` — expected: exit 0; both tests pass by name and every package that builds or sends a prompt passes.
- `grep -F -- '**Decision Needed Line**' < CONTEXT.md | grep -qE '^([-*+] )?\*\*Decision Needed Line\*\*(:| —( |$))' && go test -count=1 -timeout 20m -tags docscontract ./internal/docscontract` — expected: exit 0; the glossary defines the term and the documentation contracts, the skill coverage map included, pass.

## References

- `_prd.md` → Goals; Core Feature 1; Success Metric 1; Success Metric 5; Skills; Decisions
- `_techspec.md` → System Architecture; Interfaces; Coverage Map; Testing Approach; Build Order 1; Glossary
- ADR-0458

## Result

Skills loaded: implement-task, coding-guidelines, domain-modeling, golang-testing, testing-boss, tech-writer, evidence-gate, systematic-debugging.

- Prompt criterion: added the exact exported `RunMessageRule` and included it once in the Task and QA bullet contracts, batch prompt and shared review prompt builder. Review segments, data segments and later rounds use that shared builder. Both new tests call `t.Parallel()` first and count the shared constant exactly once; no existing whole-prompt assertion required a change.
- Red evidence: `rtk proxy go test -count=1 ./internal/agent ./internal/cli -run 'Test(EveryDaemonPromptForbidsACrossProjectMessage|TheReviewPromptForbidsACrossProjectMessage)$'` failed before prompt insertion: Task, QA, batch and review each reported zero occurrences. The initial sandbox attempt could not access the configured Go cache; the approved retry produced that behavioral failure.
- Focused prompt evidence: `rtk proxy go test -count=1 ./internal/agent ./internal/cli -run 'Test(EveryDaemonPromptForbidsACrossProjectMessage|TheReviewPromptForbidsACrossProjectMessage|BuildTaskPrompt|BuildQAPrompt|BuildPrompt|ReviewPrompt)'` exited 0 for both packages after insertion.
- Glossary criterion: defined **Decision Needed Line** with the TechSpec meaning and ADR-0458 link, and added the Daemon-assigned Run exception to **Cross-project Message**. Used “an Agent inside a Run” because the glossary contract identified “Run Agent” as an undefined phrase. The review guide now states that the prompt forbids a cross-project message.
- Focused glossary evidence: `rtk proxy go test -count=1 -tags docscontract ./internal/docscontract -run '^TestGlossary(PhrasesAreDefinedTerms|LinksNameAcceptedADRs|AvoidLinesArePlainLists|StatesEachRuleOnce)$'` exited 0 after that vocabulary correction.
- Coverage Review: `rtk proxy go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage` exited 0; it refreshed the review guide fingerprint in `docs/references/behavior-surfaces.json`. `docs/references/skill-coverage.json` stayed byte-identical, consistent with the PRD's unchanged review skill surfaces. No skill file was changed.
- Declared Verification and repository gates were not run; settlement and Task status remain Daemon-owned. No other Task or graph manifest was edited, and no commit, push or pull request was created.
