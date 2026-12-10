# QA verdict census, 2026-11-08 to 2026-12-09

Measured by the Supervisor session of this repository on 2026-12-08, from the Archive Records and the QA Reports of 12 repositories that use Roundfix, each read at its `origin/HEAD`. The window is the 30 days of Specs archived from 2026-11-08 to 2026-12-09. The Spec did not build these repositories and did not design their QA Reports: the census is evidence from outside the Spec's own artifacts.

## Archived Specs

434 archived Specs; 388 QA Reports read.

| Repository | Archived Specs |
| --- | --- |
| indexus | 91 |
| roundfix | 65 |
| quaestor-legacy | 61 |
| vortex | 55 |
| quaestor | 47 |
| fiscus | 45 |
| fluxus | 26 |
| oraculum | 22 |
| pantheon | 13 |
| argus | 5 |
| secondbrain | 3 |
| legatus | 1 |

## Verdicts

| Verdict | Specs |
| --- | --- |
| `partial` | 382 |
| `fail` | 7 |
| `pass` | 2 (roundfix 0366 and 0382) |
| no verdict | 43 |

The 43 Specs without a verdict are 27 with a Declared QA Decline, 5 cancelled and 11 archived with a QA Archive Override and no report.

## QA Archive Overrides

37 overrides: indexus 14, vortex 10, argus 4, roundfix 4, oraculum 2, fluxus 1, legatus 1, quaestor-legacy 1. Spec 0431 of this repository is its fifth and falls after the count.

No override is proven to have hidden a defect. One risk signal exists: indexus Specs 0084 and 0085 left their production rows to the deploy, and four corrections followed (commits `61160559`, `16fc8ffa` "Two defects of Spec 0084 found after its release", `e8c1bd39` and `f81df58b`). The link is probable and not proven.

## Rows that did not pass

909 rows did not pass.

| Class | Rows | What they are |
| --- | --- | --- |
| After the Run | 834 | The Pull Request row, 388, one in each of the 388 reports; declared rows, 437, of which 281 are Success Metric rows in 203 Specs and 156 are other Unreachable Acceptance rows; production and deploy rows, 9 |
| Environment | 62, in 26 Specs | legatus 0001, 25 rows: a Windows service, DPAPI and a real store; storage or database isolation missing, 13, mostly indexus; network denied, 17; the Inngest service and the backend of vortex; roundfix 0400 and 0401, `rustup` absent in the isolated home |
| Real defect | 11, in 5 Specs | argus 0007 to 0010, indexus 0083, quaestor-legacy 0136, fiscus 0121 |
| Skipped | 2 | roundfix 0430, rows 1 and 4 |

Skipped rows outside the count: roundfix 0429, rows skipped by a QA setup error, and roundfix 0431, row 7, the governed-path audit.

In 92 Specs the Pull Request row is the only row that did not pass. 131 rows, in 103 Specs, mention a release, a deploy or production.

## The recent cases of this repository

- Spec 0433 (2026-12-10, droplet): the verdict was `fail` by finding F1, which was an environment cause: `profiles validate --category review` timed out preparing the Codex adapter inside the QA sandbox, without network or authentication. The Supervisor ran the same command with the Run binary outside the sandbox (exit 0 on both selections) and archived with a QA Archive Override; the supplied output sits in the Archive Record. Row R3 was blocked by a read-only Go cache in the QA sandbox, and row R9 is the Pull Request row.
- Spec 0432 (2026-12-10, droplet): `partial`; row Q3, the same `profiles validate` proof, was blocked because the QA ran under a fresh HOME without Codex authentication, and row Q8 is the Pull Request row. The Supervisor supplied Q3 outside the sandbox and archived with a QA Archive Override.
- Spec 0431: row 7, the governed-path audit, was skipped; row 8, the Task models, was not read; row 10 is the Pull Request row.
- Spec 0430: rows 1 and 4 were skipped, row 4 being the Task models; row 2 needed access to another machine.
- Spec 0429: rows were skipped by a QA setup error, and the Task models were supplied by the Supervisor from the Run store.

## Four vortex Specs whose report holds only the Pull Request row

The Supervisor read vortex Specs 0212, 0228, 0230 and 0231, each archived with a QA Archive Override while its committed report shows the Pull Request row as the only row that did not pass.

- 0228, 0230 and 0231: the Run's QA could not run in the Run sandbox, which held no API and no workbench ("ambiente do agente sem API", "sem a bancada"). The Supervisor repeated the QA on its own machine and committed that report. A QA Report relies only on evidence its own Run produced, so the Run could not accept it and the archive needed the override. The Pull Request row of those reports names its source as "linha do PR, pelo ADR-0080 na revisão do PR" and not as the fixed text `Pull Request row`, so the exemption of that row, which reads the exact status and that fixed text, would not have matched either.
- 0212: the QA was repeated outside the Run (report `qa-report-2026-11-24`, build `a53c97468`), with 11 rows passing and only row Q05, the Pull Request row, blocked, its source named `Pull Request row`. The override answers the Run's own failed QA, not the Pull Request row.

Neither an old version nor the status format alone explains the four: three come from a QA environment the Run did not hold, with the translated source name as a second cause, and one from a failed Run QA.
