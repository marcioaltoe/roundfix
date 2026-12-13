---
task: task_11
spec: 0451-the-baseline-lists-and-trims-its-required-skills
status: completed
type: docs
complexity: low
verification: independent
---

# Task 11: Correct the backend Inngest requirement in the Roundfix skill

## Overview

Both copies of the Baseline reference tell Agents that the backend requires all seven replacements for the retired `inngest` skill. The user guide and the Required Skills List already show that the backend requires five.

## Requirements

1. MUST correct Q8-F1 of 2026-12-13 (Run `run_20261213T072048Z_b055c9a82df801f0`, failed QA report `878fdb2d`). In the canonical `.agents/skills/roundfix/references/baseline.md`, change only the sentence about `inngest` in the Retired Skills paragraph. Use the guide's sentence verbatim.

   > `inngest` joined them when the catalog replaced it with seven `inngest-*` skills, five of which the `backend` module requires.

2. MUST measure before writing to the Task worktree. Check the approved grant on the Delivery Base and both Project Constraints rows. Run `speccheck.GovernedPath` via a read-only `go test -overlay` probe on every declared path and measured output. The only governed edits are `.agents/skills/roundfix/references/baseline.md`, `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md`. The only ordinary outputs are `skills/roundfix/references/baseline.md` and `skills/testdata/owned-skill-versions.json`.
3. MUST inventory existing files, modes and local changes, including untracked files in the mirror trees. Rehearse the sentence and both commands below on a disposable copy of the same inputs. Compare all paths and bytes after each step. Sync replaces every owned mirror directory. Stop before a worktree write if it would lose local content, another skill differs, a measurement fails or any delta exceeds the bounds. Record the measurements and repeat the comparisons on the actual worktree.
4. MUST limit hand edits to the canonical sentence. Use only the following regeneration commands from `_authorization.md` → Sanctioned regeneration in this order.

   - `make skills-sync` may change only the packaged Baseline reference. Never edit the mirror directly.
   - `go test ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' -record-skill-versions` owns the two entry files and the version record in Requirement 2. The folder digest includes references. For changed content under a recorded version let the recorder raise both fields in both copies once to the next patch above the highest recorded version and append one Roundfix entry. Never set a version manually, edit history or record another skill.

5. MUST preserve every other file. Leave the guides, required and retired sets, installer, update, catalog, policy, authorization, tests, coverage records, Baseline assets and workflows untouched. No other regeneration, refresh, installation, tag or release. Report any unexpected drift without expanding scope.

## Subtasks

- [ ] Reproduce the mismatch and search live documentation, agent guides and skill copies for the obsolete claim.
- [ ] Confirm the grant, measure the scratch changes and apply the bounded correction.
- [ ] Recheck both copies, the command, the backend names, retirement and version history. Repeat the search and record focused evidence.

## Acceptance Criteria

- [ ] Both references are identical and retain `roundfix baseline skills list`. Each states the guide's sentence once in the retirement passage. Neither implies that all seven remain required.
- [ ] The backend's exact Inngest requirements are `inngest-cli`, `inngest-durable-functions`, `inngest-events`, `inngest-flow-control` and `inngest-steps`. Only the original `inngest` is retired. `inngest-middleware` and `inngest-setup` left the requirements and remain optional.
- [ ] The governed diff contains only `.agents/skills/roundfix/references/baseline.md` and the version fields in `.agents/skills/roundfix/SKILL.md` and `skills/roundfix/SKILL.md`. Only `skills/roundfix/references/baseline.md` and `skills/testdata/owned-skill-versions.json` follow as ordinary outputs. The mirror and source hashes match, the recorder validates the new version and digest, and all prior entries survive unchanged.

## Context

- interface: `.agents/skills/roundfix/references/baseline.md`
- interface: `skills/roundfix/references/baseline.md`
- interface: `.agents/skills/roundfix/SKILL.md`
- interface: `skills/roundfix/SKILL.md`
- interface: `skills/testdata/owned-skill-versions.json`
- instruction: `docs/user-guide/commands/baseline.md`
- instruction: `internal/baseline/assets/modules/backend.json`
- instruction: `internal/baseline/retired_skills.go`
- instruction: `skills/owned_skill_versions_test.go`

## Consumers

None. The correction changes guidance and its recorded version. The public command, JSON schema and version record format stay unchanged.

## Verification

- `cmp .agents/skills/roundfix/references/baseline.md skills/roundfix/references/baseline.md && python3 -I -c 'import json,re,sys; from pathlib import Path; read=lambda p: Path(p).read_text(encoding="utf-8"); text=lambda p: " ".join(read(p).split()); source,mirror,guide=map(text,sys.argv[1:]); sentence="\x60inngest\x60 joined them when the catalog replaced it with seven \x60inngest-*\x60 skills, five of which the \x60backend\x60 module requires."; all(t.count(sentence)==1 and "\x60roundfix baseline skills list\x60" in t for t in (source,mirror,guide)) or sys.exit("missing exact Inngest sentence or list command"); all(t.lower().count("inngest")==2 and sentence in t.partition("The Retired Skills are ")[2] and "module requires instead" not in t for t in (source,mirror)) or sys.exit("conflicting Inngest retirement or requirement"); m=json.loads(read("internal/baseline/assets/modules/backend.json")); actual=sorted(s for s in m["requiredSkills"] if s=="inngest" or s.startswith("inngest-")); m["id"]=="backend" and actual==["inngest-cli","inngest-durable-functions","inngest-events","inngest-flow-control","inngest-steps"] or sys.exit(f"unexpected backend Inngest requirements {actual}"); re.findall(r"(?m)^\s*\"(inngest[^\"]*)\"\s*:",read("internal/baseline/retired_skills.go"))==["inngest"] or sys.exit("unexpected retired Inngest skills")' .agents/skills/roundfix/references/baseline.md skills/roundfix/references/baseline.md docs/user-guide/commands/baseline.md` — Require matching bytes, the exact claim and command in each document, and independent agreement with the module and Retired Skills.
- `for f in .agents/skills/roundfix/references/baseline.md skills/roundfix/references/baseline.md; do tr -s '[:space:]' ' ' < "$f" | grep -qF -- "skills, five of which the" || { printf 'missing five-of-seven correction in %s\n' "$f" >&2; exit 1; }; done; out="$(go test -count=1 -v -tags docscontract ./internal/docscontract -run '^(TestEveryCommandIsNamedInTheRoundfixSkill|TestTheSkillCoverageMapIsCurrent)$' 2>&1)" || { printf '%s\n' "$out" >&2; exit 1; }; for t in TestEveryCommandIsNamedInTheRoundfixSkill TestTheSkillCoverageMapIsCurrent; do printf '%s\n' "$out" | grep -qF -- "--- PASS: $t " || { printf 'missing pass: %s\n' "$t" >&2; exit 1; }; done; out="$(go test -count=1 -v ./skills -run '^TestEveryOwnedSkillVersionIsRecorded$' 2>&1)" || { printf '%s\n' "$out" >&2; exit 1; }; printf '%s\n' "$out" | grep -qF -- '--- PASS: TestEveryOwnedSkillVersionIsRecorded '` — Both stale references fail the precondition. Require exit zero and explicit named passes without recording.

## References

- `_prd.md` → User Stories 3 to 5, Core Features 5, 6 and 9 to 12, Decisions.
- `_techspec.md` → API Contracts 1 and 2, Coverage Map, Build Order 2 and 6.
- ADR-0380 with the amendment in Build Order 4, ADR-0350 and ADR-0495.

## Result

Skills loaded: implement-task, tech-writer, evidence-gate

The two references now carry the guide's five-of-seven sentence and retain the list command; they are byte-identical (SHA-256 `d5dfe11cb842755cab35f1ec3a6c86640823f6b4645a111895e1fb8ae0b317f3`). The initial search of live guides and Roundfix skill copies found the obsolete claim only in those references. The backend module lists exactly `inngest-cli`, `inngest-durable-functions`, `inngest-events`, `inngest-flow-control`, and `inngest-steps`; the retirement map lists only `inngest`. The guide identifies middleware and setup as removed requirements.

The approved grant and both Project Constraints rows cover the three governed edits. The overlay `speccheck.GovernedPath` probe classified those three as governed and the two derived outputs as ordinary. Initial status contained only the Daemon's Task status change; inventory included modes, hashes, symlinks and untracked files. A disposable copy measured successive changes: canonical reference only; packaged reference only after sync; then the two entry files and version record only after recording. Actual final inventory matched the rehearsal except for the worktree's `.git` file, which the disposable copy omitted. The recorder raised both versions from 0.1.306 to 0.1.307 and appended one digest, preserving previous entries. The final diff contains only the five authorized outputs and this Result.

The direct overlay attempt initially hit a read-only Go cache; the repository Makefile selected its shared writable cache for the successful probe and tests. The canonical skill mount was read-only; the authorized edit and recorder ran with sandbox escalation. Focused `go test ./skills` passed through Makefile cache selection. The full `go test -tags docscontract ./internal/docscontract` package passed in 149.658s.
