---
task: task_13
spec: 0450-spec-artifacts-are-written-by-their-author-subagent
status: completed
type: docs
complexity: medium
verification: independent
---

# Task 13: Correct who writes Authoring Artifacts in the skills and guides

## Overview

A session following the installed instructions can try a write the Authoring Write Guard refuses. Make the instructions agree with the writer selected in Task 01. The [retired activation work](references/repository-activation.md) stays outside this graph.

## Requirements

1. MUST resolve the 2026-12-13 final QA Row 7 finding on `fed2848796f3a6895d5296e6ee771d3b363c9928` (Task 12 Requirement 6). The Reader found an unconditional inline route in four skills, a user-assent exception after failure, two guides telling the session to write a decision, missing handoff guidance beside a quoted correction, and routing prose inside a heading. Search the owned skills, mirrors, agent guides, Baseline texts and user guides for those instructions, including wrapped text. Record the passages checked and any remaining conflict.
2. MUST replace the `Otherwise` branch under `Declared model` in each of the four authoring skills. Keep the assigned Author Subagent when listed. If that phase has none but another is listed, use the first declared Author Subagent in `idea`, `prd`, `techspec`, `tasks` order, skipping undeclared phases (Task 01 Requirement 4). Give it the requested phase's brief and decisions. Identify the selected author as the one running that phase so it never hands the work on. Preserve approval, question and continuation rules, including the Idea approval. Replace the unconditional instruction with “Only if the session lists no Author Subagents may it run the phase here, as before.”
3. MUST keep the same selection for typed and activated skills, features, fixes and refactors. Any declared author may write all five kinds. Retain phase responsibilities, including Idea promotion and the minimal PRD. A failed start never selects another author. In the phase guide keep the existing restart of the same author on the authorized fallback printed by `roundfix phase fallback`. State “If no fallback applies, the author cannot start or the restart fails, report the reason and leave the phase and artifact pending.” Remove the assent exception. Preserve the recorded fallback entry and all command behavior.
4. MUST correct both `Open authoring questions` passages, including the `follow` table row. The session still adopts an eligible recommendation. Use “If the session lists an Author Subagent, it gives that author the exact Delegated Decision to record in the PRD.” Route later answers the same way. Retain the no-author route, Reserved Questions, record format and session ownership of the authorization record. In the delivery guide put the same handoff for a Task amendment immediately after the intact `run-unresolved` Secret Match next action. Keep the quoted CLI text unchanged.
5. MUST restore `## Spec Consistency Check` alone on line one of the Roundfix Spec reference. Follow it with a blank line and the existing routing paragraph as body prose, including who writes the authorization record.
6. MUST strengthen the existing `TestTheAuthoringSkillsDelegateADeclaredPhase` case `without_the_subagent_nothing_changes` to require the explicit no-author condition. Add a `partial_declaration` subtest under each copy and skill checking the first-declared route beside the phase-specific route. Reject the former unconditional branch even beside correct text. Extend `TestTheDeliverGuideAndReferenceDescribeTheRecoveryLines` with `guide/author_amendment` comparing the complete next action with the existing reference and checking the adjacent handoff outside the quote. Keep the existing fixtures and assertions for fallback, Idea approval, recovery lines and both reference copies. Use subtests of these tests without new top-level tests or golden changes.
7. MUST edit canonical skill text first. Run `make skills-sync`, `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions`, `make skills-sync` again, then `make baseline-digests`. After all guide edits run `go test -count=1 -tags docscontract ./internal/docscontract -run '^TestTheSkillCoverageMapIsCurrent$' -record-skill-coverage`. Use only these sanctioned commands for derived writes. Expect the five skill version pairs and their record, the Spec mirror and four guide fingerprints. The Baseline digests stay unchanged.
8. MUST limit writes to the interfaces below. The eleven governed interfaces are the five canonical and five mirrored `SKILL.md` files and the canonical Spec reference. The Roundfix entry file changes only through version recording and sync. Keep the approved paths and operations unchanged. Leave every other skill, the coverage map, all Governed tests, settings, profiles, models, efforts, fallbacks, CLI and production code untouched. Keep `ROUNDFIX_LIVE_CLAUDE_HOOK_PROOF` unset. Run no Claude Code, installation or Baseline update.

For checks and regeneration use a writable temporary `GOCACHE` if the default is read-only, keeping `GOMODCACHE` unchanged. If the sandbox refuses an authorized write, request `require_escalated` for that command alone, citing `_authorization.md` and the exact affected interfaces. On refusal or unexpected output outside scope, stop and report the command and paths. Never edit generated files by hand or change permissions.

## Subtasks

- [ ] Reproduce the contradictions and strengthen the two existing tests.
- [ ] Correct the four skill branches, the Spec reference and the four guide passages.
- [ ] Regenerate the mirrors, versions and guide fingerprints. Compare the changes with Context and record focused evidence.

## Acceptance Criteria

- [ ] For `_idea.md`, `_prd.md`, `_techspec.md`, `_tasks.md` and `task_*.md`, the matching author wins when listed. With only the PRD author listed it writes all five kinds. With PRD and Tasks listed, PRD handles Idea and TechSpec and Tasks keeps both Task Graph kinds. Only zero authors permits the session to write.
- [ ] An eligible fallback restarts the same author. Neither failure nor user assent permits a session write. Both follow passages distinguish adoption from recording. The unchanged CLI quote has its handoff in the next sentence.
- [ ] Both Spec references have the separate heading and body. The two new subtest cases fail on the prior text and pass on the repaired copies. All mirrors match and the version and guide records validate.
- [ ] The diff fits the eleven governed interfaces in Requirement 8 and the nine ordinary interfaces below. No other grant, fixture, derived output or activation change is needed.

## Context

- instruction: `docs/agents/specific-repository.md`
- instruction: `docs/adr/0494-a-session-that-has-author-subagents-writes-none-of-a-specs-authoring-artifacts.md`
- instruction: `CONTEXT.md`
- instruction: `internal/authoringguard/guard.go`
- instruction: `internal/cli/hook.go`
- instruction: `skills/authoring.go`
- instruction: `skills/authoring_fallback_paragraph_test.go`
- instruction: `.agents/skills/roundfix/references/phase.md`
- instruction: `.agents/skills/roundfix/references/deliver.md`
- instruction: `docs/references/skill-coverage.json`
- instruction: `internal/docscontract/skill_coverage_test.go`
- interface: `.agents/skills/write-idea/SKILL.md`
- interface: `.agents/skills/write-prd/SKILL.md`
- interface: `.agents/skills/write-techspec/SKILL.md`
- interface: `.agents/skills/write-tasks/SKILL.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `.agents/skills/roundfix/references/spec.md`
- interface: `skills/write-idea/SKILL.md`
- interface: `skills/write-prd/SKILL.md`
- interface: `skills/write-techspec/SKILL.md`
- interface: `skills/write-tasks/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/roundfix/references/spec.md`
- interface: `skills/testdata/owned-skill-versions.json`
- interface: `skills/authoring_delegation_test.go`
- interface: `internal/docscontract/deliver_recovery_lines_test.go`
- interface: `docs/user-guide/commands/phase.md`
- interface: `docs/user-guide/configuration.md`
- interface: `docs/user-guide/context-driven-development.md`
- interface: `docs/user-guide/commands/deliver.md`
- interface: `docs/references/behavior-surfaces.json`

## Consumers

- Authoring routes and embedded references — consumers: `./skills`
- Guide wording and fingerprints — consumers: `./internal/docscontract`

## Verification

- `for p in idea prd techspec tasks; do f=skills/write-$p/SKILL.md; cmp ".agents/$f" "$f" || exit 1; awk '/^## / {active=($0=="## Declared model")} active {s=s " " $0} END {gsub(/[[:space:]]+/," ",s); exit !(index(s,"use the first declared Author Subagent") && index(s,"Only if the session lists no Author Subagents may it run the phase here, as before.") && !index(s,"Otherwise** run the phase here"))}' "$f" || { echo "invalid author selection: $f" >&2; exit 1; }; done; f="$(mktemp)" || exit 1; go test -count=1 -v ./skills -run '^(TestTheAuthoringSkillsDelegateADeclaredPhase|TestTheAuthoringSkillsSwitchToTheDeclaredFallback|TestAuthorialSkillSync|TestEveryOwnedSkillVersionIsRecorded)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestTheAuthoringSkillsDelegateADeclaredPhase TestTheAuthoringSkillsSwitchToTheDeclaredFallback TestAuthorialSkillSync TestEveryOwnedSkillVersionIsRecorded; do grep -qF -- "--- PASS: $t " "$f" || exit 1; done; for c in canonical embedded; do for p in idea prd techspec tasks; do grep -qF -- "--- PASS: TestTheAuthoringSkillsDelegateADeclaredPhase/$c/write-$p/partial_declaration " "$f" || exit 1; done; done` — both copies select a writer and all eight partial cases pass.
- `awk 'BEGIN {RS=""} {gsub(/[[:space:]]+/," "); if (index($0,"author in the session") || index($0,"only if the user says so")) bad=1; if (index($0,"start the same Author Subagent with the printed model and effort") && index($0,"If no fallback applies, the author cannot start or the restart fails, report the reason and leave the phase and artifact pending.")) good++} END {exit !(good==1 && !bad)}' docs/user-guide/commands/phase.md` — only the authorized restart, with an explicit wait on failure.
- `failed=0; for f in docs/user-guide/configuration.md docs/user-guide/context-driven-development.md; do awk 'BEGIN {RS=""} {gsub(/[[:space:]]+/," "); s=tolower($0); if (index(s,"and records it in the prd")) bad=1; if (index(s,"follow") && index(s,"the session adopts the option the author recommends") && index(s,"if the session lists an author subagent, it gives that author the exact delegated decision to record in the prd.")) good++} END {exit !(good==1 && !bad)}' "$f" || { echo "invalid follow route: $f" >&2; failed=1; }; done; exit "$failed"` — check the two follow passages separately.
- `awk 'BEGIN {RS=""} {gsub(/[[:space:]]+/," "); if (index($0,"text prescribes the value the blocker locates") && index($0,"Match to the Agent as Verification Feedback" sprintf("%c",96) ". If the session lists an Author Subagent") && index($0,"the exact text") && index($0,"makes the amendment")) good++} END {exit !(good==1)}' docs/user-guide/commands/deliver.md || exit 1; f="$(mktemp)" || exit 1; go test -count=1 -v -tags docscontract ./internal/docscontract -run '^(TestTheDeliverGuideAndReferenceDescribeTheRecoveryLines|TestTheSkillCoverageMapIsCurrent)$' > "$f" 2>&1 || { cat "$f"; exit 1; }; for t in TestTheDeliverGuideAndReferenceDescribeTheRecoveryLines TestTheDeliverGuideAndReferenceDescribeTheRecoveryLines/guide/author_amendment TestTheSkillCoverageMapIsCurrent; do grep -qF -- "--- PASS: $t " "$f" || exit 1; done` — the intact quote and adjacent handoff pass with current guide fingerprints.
- `cmp .agents/skills/roundfix/references/spec.md skills/roundfix/references/spec.md && awk 'NR==1 {heading=($0=="## Spec Consistency Check")} NR==2 {blank=($0=="")} NR>=3 && !done {if ($0=="") done=1; else s=s " " $0} END {gsub(/[[:space:]]+/," ",s); exit !(heading && blank && index(s," When the session lists an Author Subagent, route records and corrections to Authoring Artifacts through it.")==1 && index(s,"the Author Subagent writes it.") && index(s,"The session itself writes the authorization record"))}' skills/roundfix/references/spec.md` — a heading alone cannot satisfy the body check.

## References

- `_prd.md` → Goal 4, User Stories 1 and 2, Core Features 2–5, 7 and 24, Decisions on verification and activation.
- `_techspec.md` → Rule Texts, Build Order 5 and 7, Testing Approach (Texts and Final QA in Task 12).
- Task 01 Requirement 4, Tasks 07–09, Task 12 Requirement 6, ADR-0494.

## Result

Skills loaded: implement-task, tech-writer, golang-testing, testing-boss, evidence-gate.

- The four declared-model sections now retain the phase author when declared, select the first declared author in phase order otherwise, and reserve inline writing for zero authors. The phase guide leaves failed starts pending; both follow passages route recording and later answers through an author, and the delivery correction keeps the CLI quote intact with an adjacent handoff.
- The Spec reference heading is separate from its routing paragraph. The delegation test checks the partial declaration and forbids the old branch; the recovery test compares the complete action to the canonical reference and checks the adjacent handoff. Prior text contained all four unconditional branches, the fallback assent exception, both direct recording passages, and the joined heading. A whitespace-normalized search of owned skills and mirrors, agent guides, Baseline markdown and user guides found no remaining instances of those former phrases. The new subtests were not run against the prior text.
- `make skills-sync`, the skill version recorder, a second sync, `make baseline-digests`, and the guide fingerprint recorder ran successfully; baseline digests reported unchanged. The recorder initially hit the read-only default cache; a temporary `GOCACHE` and authorized escalation for canonical skill writes resolved it. `go test ./skills` passed, as did the focused delivery recovery test and `git diff --check`. Full `go test -tags docscontract ./internal/docscontract` was interrupted after running without output for several minutes; it has no result and remains to be run. The final changed paths match the listed interfaces and this Task record; status was left daemon-owned.
