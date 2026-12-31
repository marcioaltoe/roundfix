---
task: task_12
spec: 0452-the-baseline-states-the-praetor-protocol
status: pending
type: backend
complexity: medium
---

# Task 12: State the committed queue policy in the guide

## Overview

The module `coordination` gains the ten rules of the committed queue policy, rendered as the last run of lines of the coordination guide's rules. A session of an adopter with the protocol on reads there what it may start, what waits, what a hotfix is and what finishes a Spec in the queue the user committed. An adopter with the protocol off renders nothing new.

## Requirements

1. MUST add to the module file Task 03 created, `internal/baseline/assets/modules/coordination.json`, the ten rules `rule.coordination.queue-policy`, `rule.coordination.queue-commitment`, `rule.coordination.queue-hotfix`, `rule.coordination.queue-start`, `rule.coordination.queue-empty`, `rule.coordination.queue-waiting`, `rule.coordination.queue-prerequisites`, `rule.coordination.queue-deadline`, `rule.coordination.queue-completion` and `rule.coordination.queue-legal-basis`, stating `_prd.md` → Core Features 18 to 27, one each and in that order, each with clauses in the existing shape, one of the existing enforcement values and the coverage id `coverage.coordination`, and with no `appliesWhen` gate.
2. MUST list the ten rules last in the `rules` of `guide.coordination`, after `rule.coordination.spec-events` and in the order above, as `_techspec.md` → Implementation Design → Interfaces shows, and leave the guide template, the template index and the decisions as they are.
3. MUST write the clauses as `_techspec.md` → Data Models → "Clause text of the policy" says: no token, adopter's value, decision record, Spec number, board product, board column, product or person; "the user" and "the Coordinator" named as the ones who hold each control; and direct instructions with narrow conditions. The clause that sorts first in `rule.coordination.queue-policy` names the committed queue policy and defines the Committed Queue, and the clause that sorts first in each of the ten rules names the Committed Queue, the Queue Review or the Queue Prerequisite.
4. MUST say that Roundfix enforces none of the policy only once, in `rule.coordination.queue-policy`, as part of who holds the queue.
5. MUST use each phrase below word for word in a clause of its rule, named here by its id without the `rule.coordination.` prefix, so the test of requirement 10 fails when a rule loses its statement:
   - `queue-policy`: "the user and the Coordinator hold the queue"
   - `queue-commitment`: "only a new Queue Review or a hotfix changes the Committed Queue"
   - `queue-hotfix`: "a client service is down", "a legal deadline or a delivery of the same day is blocked" and "data is at risk"
   - `queue-start`: "only when that Spec is in the Committed Queue" and "in the queue's order"
   - `queue-empty`: "take no work from the backlog"
   - `queue-waiting`: "wait for a Queue Review"
   - `queue-prerequisites`: "another Spec of the repository stays a Prerequisite Spec"
   - `queue-deadline`: "a client, a law or a measurement"
   - `queue-completion`: "merge into the default branch finishes the Spec in the queue"
   - `queue-legal-basis`: "the provision, the period it is in force and the interpretation chosen"
6. MUST read each new clause against the eight protocol rules and leave no contradiction: a session with an empty queue still handles its inbox, the three hotfix cases stay apart from the four harms of the urgent subject, and a Blocking Request is still handled next. The text MUST state no rule for a conflict between a Spec and a recorded rule, which the PRD leaves out.
7. MUST change the description of `coverage.coordination` in `internal/baseline/assets/coverage.json`, so that it names the Coordination Protocol and its "committed queue policy", and leave it one entry; and MUST add one sentence with that phrase to the summary of the corpus file Task 03 created, `internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/corpus/docs/agents/coordination.md`, inside its one marker pair. The Source Baseline's entry count stays 164.
8. MUST add to the force map of `TestBaselineClauseForceIsCharacterized` one entry for each new clause, and regenerate the derived files only through the first and the second command of `_authorization.md` → Sanctioned regeneration, the module record command and then `make baseline-digests`, never by hand.
9. MUST stop and report, without keeping the change, when a Governed Path outside `_authorization.md` → paths would change, by hand or by one of those two commands.
10. MUST add the tests TestTheCoordinationGuideStatesTheCommittedQueuePolicy and TestTheCommittedQueuePolicyRendersOnlyWithTheProtocolOn in the new file `internal/baseline/coordination_queue_rules_test.go`, on the temporary repositories and fixture values of Task 03's render tests. Each top-level test calls `t.Parallel()` as its first statement or carries a `// Sequential: <reason>` comment.
    - With the switch on, the first test reads the ten rules by id from the embedded catalog and fails when one is missing from the module or from the guide's `rules`. It finds every clause of each rule as a labelled line of the rendered guide, the ten rules in the order of requirement 1, the first of those lines after the last line of `rule.coordination.spec-events` and the last one above `## Coordination Blocks`. The test file holds the phrases of requirement 5 itself and finds each one in a clause of its own rule, without regard to the case of its first letter. It checks that the first clause of each rule names one of the three terms, and finds zero occurrences of `Todoist` and of `Praetor` in the guide.
    - With the switch unanswered or `false`, the second test finds no line of the ten rules in any rendered file.

## Subtasks

- [ ] Write the ten rules and their clauses, listed last in the guide's rules
- [ ] Read the new clauses against the protocol's rules
- [ ] Update the coverage description and the Source Baseline corpus sentence
- [ ] Update the force map and regenerate the derived files
- [ ] Add the on and off tests of the committed queue policy

## Acceptance Criteria

- [ ] With the switch on, the rendered guide states every rule of `_prd.md` → Core Features 18 to 27, as one run of lines below the protocol's rules and above `## Coordination Blocks`.
- [ ] The guide rendered with fixture values holds zero occurrences of `Todoist` and of `Praetor` (Success Metric 4).
- [ ] With the switch unanswered or `false`, no line of the policy renders and the formatter goldens are unchanged.
- [ ] Every derived file is regenerated by the two sanctioned commands, and no Governed Path outside `_authorization.md` → paths changes.

## Context

- instruction: `docs/adr/0497-the-baseline-states-the-coordination-protocol-for-an-adopter-that-turns-it-on.md`
- interface: `internal/baseline/assets/coverage.json`
- interface: `internal/baseline/assets/source-baselines/index.json`
- interface: `internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/manifest.json`
- interface: `internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/baseline.json`
- interface: `internal/baseline/module-versions.json`
- interface: `internal/baseline/testdata/catalog.digest`
- interface: `internal/baseline/testdata/catalog.normalized.json`
- interface: `internal/baseline/testdata/plan-characterization/advisory-only-divergences.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/clean-adoption.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/idempotent-replan-after-verified-apply.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/same-baseline-changed-profile-and-catalog-digests.golden.json`
- interface: `internal/baseline/testdata/plan-characterization/unsatisfied-blocking-capabilities.golden.json`
- interface: `internal/baseline/clause_characterization_test.go`
- creates: `internal/baseline/coordination_queue_rules_test.go`

## Consumers

- The embedded catalog, its snapshots, the plan goldens and the Source Baseline — consumers: `./internal/baseline`

## Verification

- `for r in queue-policy queue-commitment queue-hotfix queue-start queue-empty queue-waiting queue-prerequisites queue-deadline queue-completion queue-legal-basis; do grep -qF -- "rule.coordination.$r" internal/baseline/assets/modules/coordination.json || { printf 'missing rule: %s\n' "$r" >&2; exit 1; }; done; tr -s '[:space:]' ' ' < internal/baseline/assets/coverage.json | grep -qF -- 'committed queue policy' || { printf 'missing phrase in %s: %s\n' internal/baseline/assets/coverage.json 'committed queue policy' >&2; exit 1; }; tr -s '[:space:]' ' ' < internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/corpus/docs/agents/coordination.md | grep -qF -- 'committed queue policy' || { printf 'missing phrase in %s: %s\n' internal/baseline/assets/source-baselines/baseline.standard-typescript-monorepo-0.0.1/corpus/docs/agents/coordination.md 'committed queue policy' >&2; exit 1; }; f="$(mktemp)"; go test -count=1 -v ./internal/baseline -run '^(TestTheCoordinationGuideStatesTheCommittedQueuePolicy|TestTheCommittedQueuePolicyRendersOnlyWithTheProtocolOn|TestTheCoordinationGuideStatesEveryRuleOfTheProtocol|TestAnUnansweredCoordinationSwitchRendersNoProtocol|TestACoordinationSwitchAnsweredNoRendersNoProtocol|TestACoordinationSwitchAnsweredYesRendersTheGuideWithTheAdoptersValues|TestNoTwoBaselineClausesShareText|TestShippedGuidanceCitesNoRepositoryRecord|TestEmbeddedCatalog|TestCatalogDigest|TestCatalogCompatibility|TestCatalogDiagnosticCharacterization|TestEveryBaselineModuleVersionIsRecorded|TestReadoptionCompatibilityMaintainedFixture|TestBaselineClauseForceIsCharacterized|TestFormatterComposition|TestBaselinePlanCharacterization)$' > "$f" 2>&1; s=$?; grep -E '^(--- FAIL|FAIL|ok|panic)' "$f"; test "$s" -eq 0 || exit 1; for t in TestTheCoordinationGuideStatesTheCommittedQueuePolicy TestTheCommittedQueuePolicyRendersOnlyWithTheProtocolOn TestTheCoordinationGuideStatesEveryRuleOfTheProtocol TestAnUnansweredCoordinationSwitchRendersNoProtocol TestACoordinationSwitchAnsweredNoRendersNoProtocol TestACoordinationSwitchAnsweredYesRendersTheGuideWithTheAdoptersValues TestNoTwoBaselineClausesShareText TestShippedGuidanceCitesNoRepositoryRecord TestEmbeddedCatalog TestCatalogDigest TestCatalogCompatibility TestCatalogDiagnosticCharacterization TestEveryBaselineModuleVersionIsRecorded TestReadoptionCompatibilityMaintainedFixture TestBaselineClauseForceIsCharacterized TestFormatterComposition TestBaselinePlanCharacterization; do grep -q -- "--- PASS: $t " "$f" || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done` — expected: exit 0.

## References

- `_techspec.md` → Build Order 5; Data Models → Committed queue policy, Where the policy sits in the guide, Clause text of the policy, Coverage, Source Baseline; Testing Approach → Committed queue policy; Risks & Considerations → Measures of the amendment, Rules of the policy against rules of the protocol
- `_prd.md` → Goal 4; User Stories 6 and 7; Core Features 18, 19, 20, 21, 22, 23, 24, 25, 26 and 27; Success Metric 4
- ADR-0497; ADR-0186; ADR-0414; ADR-0193; ADR-0436
