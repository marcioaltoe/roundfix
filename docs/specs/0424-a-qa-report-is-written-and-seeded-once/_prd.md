---
spec: 0424-a-qa-report-is-written-and-seeded-once
status: active
created: 2026-12-02
surfaces: [backend]
type: fix
---

# A QA report is written and seeded once

Reported by vortex on 2026-11-26: a QA report of its Spec 0222 held its front matter twice and three sections twice, and the queue stopped as "QA verdict unreadable", with no word on what was wrong. The Vortex then removed the whole `qa/` folder from the item branch, and the next Run brought the malformed report and an earlier failed one back beside the new report, whose row carry-forward table listed rows from the reports it should not have read. The cause is in two places. The report reader looks only at the first front-matter block and lets a key other than `verdict` repeat. The import of the previous pass copies every file of the newest unintegrated QA commit, whatever the branch did since, and shape-checks only that commit's newest report. After this Spec, a duplicated header or section is refused with a reason that names it, and the next Run imports no report the item branch removed and no report the shape check refuses.

## Sources

The Spec adopts two Backlog Entries: [the duplicated header](references/2026-11-26-a-qa-report-is-written-with-a-duplicated-header-and-the-queue-stops-on-an-unreadable-verdict.md) and [the removed reports seeded again](references/2026-11-26-removed-qa-reports-are-seeded-again-by-the-next-run-with-a-stale-row-carry-forward-table.md), both from the same Vortex message. `references/sources.md` holds the decision (section 1), the Vortex account (section 2) and the code read (section 3). The other open Backlog Entries change other components.

## Project Constraints

- Identifier strategy: not applicable — no identifier is minted; the Spec takes ADR number 0457. Source: `docs/agents/domain.md`.
- Authentication and HTTP: not applicable — no endpoint, credential or network call is added. Source: `docs/agents/cli.md`, `docs/agents/agent-instructions.md`.
- Active ADR obligations: applicable — ADR-0194 (the Daemon imports the newest unintegrated QA Report commit byte for byte) changes in part, so the new ADR-0457 states the new import rule and ADR-0194 gains its amendment notice; ADR-0355 (a precondition refusal is never imported), ADR-0097 (a row carries forward on unmoved evidence) and ADR-0249 (the import is kept and the QA directory is formatted) apply unchanged; ADR-0104, ADR-0195 and ADR-0210 are listed only to record that they do not apply. The maintainer approved ADR-0457 on 2026-12-02 (ai-memory message `01a23640-5d7e`). Source: `docs/agents/domain.md`, `docs/agents/docs-layout.md`.
- Tooling authority: applicable — no protected tooling mutation proposed or authorized; the qa-gate skill already forbids a second front matter and does not change. Spec-contained authorization record: `docs/specs/0424-a-qa-report-is-written-and-seeded-once/_authorization.md`; bounded files: none. Source: `docs/agents/agent-instructions.md`.

## Goals

- A QA report whose front matter repeats a key, or that holds a second front-matter block or a second copy of a top-level section, is refused with a reason that names the duplicate.
- The next Run never imports a QA report the item branch removed, nor one the shape check refuses.

## Core Features

1. The QA report reader refuses a front matter that holds a key twice, and a body that holds a second front-matter block, naming the key or the line; the shape detector reports it through its existing finding.
2. The shape detector reports a top-level section heading of the report that appears twice, naming it and both lines.
3. The import of the previous QA pass skips a candidate whose report or evidence path the history of the Run's head deleted after the candidate's commit, and imports no file of a candidate whose any imported report the shape check refuses.
4. ADR-0457 records the import rule and amends ADR-0194.

## Non-Goals / Out of Scope

- Any change to the qa-gate skill, the report template or the row carry-forward algorithm, which is right once its input is right.
- Repairing a malformed report automatically.
- A release.

## Success Metrics

1. Success Metric: a report whose front matter repeats `surfaces`, and one with a second front-matter block, are refused by the reader with a reason naming the key or the line, and the shape detector reports them; on the unchanged tree both read as valid.
2. Success Metric: a report with `## Findings` twice is reported by the shape detector naming both lines; on the unchanged tree it is not.
3. Success Metric: after a commit on the Run's head deletes the `qa/` folder that an unintegrated QA commit added, the next QA pass imports nothing from it; on the unchanged tree it imports every file.
4. Success Metric: a candidate whose older report fails the shape check is not imported; on the unchanged tree it is.
5. Success Metric: every existing import, carry-forward and report-shape test keeps its result, and ADR-0457 is accepted with ADR-0194 listing it in `amended_by`.
6. Success Metric, outside evidence: the Vortex sequence of `references/sources.md` section 2, rebuilt in a temporary repository, ends with one report in `qa/` and a carry-forward table that names only the rows of the reports the branch kept.

## Acceptance evidence

The outside-evidence row of Success Metric 6 rests on the Vortex account of a repository Roundfix did not build, committed in `references/sources.md` section 2 by the planning change, so the QA gate reads it offline.

## Unreachable Acceptance

None.

## Decisions

- 2026-12-01: Continuous work up to the merge for items that do not interfere with the roadmap — "Até o merge (Recomendado)" (the maintainer, 21:56 BRT; ai-memory message `01a23494-62bd-7341-aaf6-1db9acb53397`).
- 2026-12-02: May the Spec create ADR-0457, amending ADR-0194, and fix both items? — "Sim, ADR e os dois itens (Recomendado)" (ai-memory message `01a23640-5d7e-7be0-81ec-a9b8ed0412fa`, from the Praetor, 07:17 BRT).

Autonomous route: no person present; decisions taken from the maintainer's decision above, the two adopted entries and the code read at `f71776bb`.

- delegated: 2026-12-02, techspec
  - question: How does the import tell that the branch removed a candidate's report?
  - options: the history of the Run's head holds a commit after the candidate's commit that deleted one of the candidate's `qa/` paths; the report is absent from the Run's head tree
  - adopted: the history of the Run's head holds a commit after the candidate's commit that deleted one of the candidate's `qa/` paths — absence alone is the normal state of an unintegrated pass, which the import exists to bring in
  - under: Project Config
  - answer: none yet

- delegated: 2026-12-02, techspec
  - question: What happens to a candidate whose older report fails the shape check?
  - options: import none of its files; import its files without the failing report
  - adopted: import none of its files — its evidence and its newest report were written beside the malformed one and carry its rows, and ADR-0355 already refuses a whole candidate for a bad report
  - under: Project Config
  - answer: none yet

## Open Questions

None.
