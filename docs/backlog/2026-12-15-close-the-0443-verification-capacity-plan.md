---
type: feat
status: open
created: 2026-12-15
spec: null
reason: null
waiting_on: Praetor plan closure, Legacy 0166 reaching production and the explicit start notice for the serial MacBook Run
since: 2026-12-15
---

# Close the plan for machine-sized verification capacity

## Opportunity

Spec folder: [0443, The Machine Verification Capacity fits the machine](../specs/0443-the-verification-capacity-fits-the-machine/_idea.md), proposed in [PR #1040](https://github.com/marcioaltoe/roundfix/pull/1040).

The maintainer authorized planning in ai-memory message `01a27c3f-a952-7481-b4b2-913a2708eeb0` at 21:26 BRT on 2026-12-15. Planning follows the Baseline patch published as [v0.159.3](https://github.com/marcioaltoe/roundfix/releases/tag/v0.159.3). The Praetor closes the plan and explicitly confirms that Quaestor Legacy Spec 0166 is in production before a Run can start. The grant covers an individual Roundfix release and Mini installation. It keeps the other Roundfix work paused.

## Value

The Idea reports 93 waits that totalled 11.3 hours over seven days on the Mini, including a longest wait of 23 minutes. The proposed outcome is under four hours of total waits and under ten minutes for the longest wait over a comparable seven-day Run count. After rollout, observe contention-related timeouts in tests outside a Task's change and monitor the Idea's production load target for 14 days. Each comparison needs comparable Run volume, a dated host sample and its effective capacity. The Mini already uses an explicit 2, so an unchanged override supplies operational observations only. Establish the effect of the computed default with absent-key fixtures and a separately approved capacity comparison before attributing any fleet improvement to the change.

## Shape

The recommendations below record what was sent to the Praetor. His answers are recorded at the end of this entry.

### Product

- An absent User Config key selects a computed Machine Verification Capacity using logical CPUs and total memory. An explicit integer, including zero to turn the bound off, selects the effective capacity. Project Config retains its existing warning and has no authority over the key.
- New User Config templates explain the computed value with a comment. Owners keep control of existing files. An older binary reading the new template falls back to its own default.
- Doctor shows the source, effective capacity, computed capacity, and counts, total and longest acquired waits for the last seven days. Show a small or oversized explicit setting according to the warning policy the Praetor closes below and give an edit suggestion. Preserve the holder and waiter display and the Verification Core Budget diagnostic.

### Technical direction

- Capture a single machine resource snapshot during configuration load when evaluating the default. Keep the sizing arithmetic pure with injected CPU and memory values, integer rounding, and a conservative capacity of one when memory is unavailable. Retain whether the User Config explicitly specified the key, including zero, so all consumers inherit the same effective value and Doctor can explain it.
- Keep the current ADR-0385 half-CPU budget arithmetic and its explicit positive `GOMAXPROCS` precedence, including the `runs.max_active` fallback at capacity zero. The proposed two-core floor applies to the computed rule when the machine has enough CPUs. Tiny hosts and explicit overrides still use the existing one-core minimum.
- Aggregate acquired waits from the persisted Run Events already emitted by the Daemon. Use a fixed seven-day boundary and a controlled clock in tests. Define the reporting window, empty history, missing or unreadable history, and any unmeasurable Delivery Queue waits in the TechSpec. An unavailable data source should be distinguishable from zero waits. Preserve the shared entry file format, FIFO and dead-owner reclaim proof.
- Review the portable machine-memory source, the current key-precedence path, and the existing event store in the TechSpec. The config overlay already distinguishes an absent key from explicit zero. Cover the `doctor` human and JSON surfaces with the existing health-check identity. Amend ADR-0384, keep the ADR-0385 formula, and align the glossary and configuration guide. This scope calls for no service, credentials, test-runner change, or new operator key.

### Proposed implementation order and verification

1. **Computed capacity and compatibility.** Add the resource calculation, config source and generated-template behavior. Table cases cover small hosts, odd CPU counts, CPU and memory limits, missing memory and the measured Mini inputs. Exercise absent, positive, zero, invalid, and Project Config values, plus the full init and setup templates. Exercise a legacy reader or a faithful pinned legacy fixture against the new absent-key template. Assert the existing budget outputs, explicit environment override, and entry-file compatibility.
2. **Doctor evidence.** On the resolved configuration API, report effective and computed values and wait evidence from a fixed clock and isolated Run store. Assert the seven-day boundary, no waits, available versus unreadable history, positive and off overrides, existing wait holders and queue behavior, and the chosen warning rules. Assert full controlled text and JSON surfaces with stable values. Carry the ADR, glossary and guide updates with the contracts they describe.
3. **Terminal QA.** Use a Run-built CLI in a temporary Roundfix Home with disposable repositories and synthetic Verification commands. Demonstrate admission, waiting, FIFO, explicit-zero behavior, and the prior version reading the new template. Keep host metrics and seven-day post-release evidence separate from the deterministic QA result.
4. **Avoid competition with the Legacy project.** Planning runs no suite on the Mini. After the Praetor closes the plan and confirms 0166 in production, run GitHub's required hosted tests and select an authorized isolated macOS host for native Daemon Verifications and QA. If the Mini is the only approved macOS host, the Praetor reserves a serial window with the Legacy owner. Confirm the Legacy queue and active Runs are drained before starting. Use one implementation Run and no ad hoc parallel suites. If the Legacy cannot cede the slot, leave 0443 queued. The hosted gate and synthetic fixture coverage reinforce the standard Daemon and QA gates.

### Questions sent to the Praetor before the recorded answers

1. **Capacity calculation, pending.** A (recommended) uses `max(1, min(floor(logical CPUs / 4), floor(memory bytes / (6 GiB))))`. It reproduces two slots on the Mini and preserves headroom. B uses only `max(1, floor(logical CPUs / 5))` and ignores memory. C sets aside one core in four for colocated work and needs a separately defined per-slot rule. The 6 GiB unit is a proposed implementation choice.
2. **Core budget, pending.** A (recommended) keeps ADR-0385's half-CPU formula and override precedence. B uses all CPUs outside a reserve, raising each Verification's allocation and potential contention.
3. **Doctor warnings, pending.** A (recommended) warns on a smaller positive explicit value only when waits were observed, warns above the calculated capacity on resource grounds, and presents intentional zero as off. B warns on differences without using waits to decide. C reports the comparison without warnings. The asymmetric rule reconciles the Idea's F3 wording with its question about a lower old setup pin.
4. **Spec 0442 grouping, reserved.** The Idea preferred grouping with 0442 if both fit in the same scope, with two separate releases otherwise. The current authorization calls for an individual release and pauses the other work. The plan therefore carries 0443 separately. Any grouping needs a new scope decision. Spec 0442 remains an Idea in [PR #1039](https://github.com/marcioaltoe/roundfix/pull/1039).
5. **Mini setting, reserved.** A (recommended) keeps the observed explicit 2. B restores 1 and lowers the machine's throughput. Read-only checks on 2026-12-15 confirmed 10 logical CPUs, 16 GiB RAM and an explicit 2, annotated with the 2026-12-10 18:02 BRT decision. The repository leaves User Config under operator control. Praetor confirms the rollout setting.
6. **Droplet inputs, pending verification.** A (recommended) obtains dated CPU and RAM counts from the infrastructure owner or a trusted inventory, then derives the value as a reference result. B keeps the retired host out of rollout and uses synthetic Linux inputs. Available historical notes describe the planned shutdown and supply no measured resource profile. The plan does not depend on reactivating the host.

### Sources

- The Roundfix history in Secondbrain, `wiki/entities/roundfix-historico.md`, documents the Vortex contention that led to ADR-0384 and ADR-0385. The live repository ADRs explain the machine-wide admission rule and core-budget precedence. The Idea's Mini wait figures are historical measurements.
- [Bazel's command-line reference](https://bazel.build/reference/command-line-reference#flag--local_resources) documents independent host CPU and RAM constraints for local actions. This supports a two-resource design. The proposed Roundfix thresholds still need local evidence.

### Answers received on 2026-12-15

The Praetor answered the authorship questions under decision 258 in ai-memory message `01a27c6b-bd92-78c2-9bce-b9cde75c7633` at 22:16 BRT. He authorized writing the PRD, TechSpec, and Tasks locally and asked for their paths and hashes before closing the plan.

1. Compute capacity as `max(1, min(floor(CPUs/4), floor(RAM/6 GiB)))`. Treat the RAM threshold as the project's estimate and say how to measure it in the TechSpec.
2. Preserve ADR-0385 and explicit positive `GOMAXPROCS` precedence.
3. Doctor warns with recorded waits or resource pressure. Explicit zero is off.
4. Deliver 0443 individually. Keep 0442 paused.
5. Keep the Mini's explicit 2 under the 2026-12-10 decision. Rollout makes no User Config changes.
6. Use synthetic Linux cases. The droplet was retired on 2026-12-14 and is outside rollout.

Use the Mini in a serial window after Legacy 0166 is in production and the Legacy queue is drained. The Praetor confirms the time and closes the plan. Planning starts no Run and runs no suite on the Mini. The minor release ceiling still awaits the maintainer.

For v0.159.3, the Legacy owner will send a separate notice when Run 0169 ends and hold the next Run for up to twenty minutes. Confirm machine-wide zero active Runs before installing, then check the CLI version and Doctor. Notify the Legacy, Indexus, and Praetor after the verified install.

The owned skill's current setup instructions pin the old default and the old Doctor line. The bounded tooling decision request sent to the Praetor is ai-memory message `01a27c7a-1f1f-7841-bdaf-df4219bf9bec`.

### Plan review on 2026-12-15

Praetor review `01a27c87-03d7-7572-9962-1a5c301e3254` requires the implementation reference and its generated mirror in the plan, in addition to the setup reference and its mirror. The revised bounded tooling request `01a27c94-d14f-75d0-aafd-0460d8e4c589` supersedes `01a27c7a-1f1f-7841-bdaf-df4219bf9bec` and covers the four governed paths. The authorization record remains proposed.

The Roundfix Supervisor session owns read-only KPI readings and reports to the Praetor 7 and 14 days after installation on the Mini. The PRD records this under Unreachable Acceptance and the TechSpec describes the read-only evidence.

### Prerequisite patch installed on 2026-12-15

The Legacy project confirmed the Run for Spec 0169 reached Clean and offered a pause before its next Run in ai-memory message `01a27c95-4c8f-7a23-854b-046f3641dcfc`. The machine-wide store showed zero active Runs immediately before upgrading. The Mini reported Roundfix 0.159.3 at 23:02 BRT and its installed Darwin arm64 SHA-256 matched the published asset, `2ddd38fac9fa76463d0cac0cd09a9e6c14c187ab98e11f32e62cce73419c864e`. This patch settles the Baseline correction. Spec 0443 retains its separate authorization and rollout conditions.

Doctor on the primary Roundfix checkout confirmed capacity two with zero held or waiting, and reported its older Roundfix skill copy, 0.1.318, below the installed CLI's minimum 0.1.324. The release worktree showed the current Baseline catalog and passed the skill check with the installed CLI. Installation notices: Legacy `01a27c99-be1a-7882-996a-8d2d101ac3eb`, Indexus `01a27c99-be4d-7332-bf86-e7cbd600066c`, Praetor `01a27c99-bddf-7bc3-8e9e-14c0cf4e9de0`.

### Praetor review completed on 2026-12-15

The Praetor confirmed both requested edits and the reported checksums in ai-memory message `01a27ca1-f373-7fd2-9c71-7150255c6dd4` at 23:15 BRT. Marcio's decisions on the four governed skill paths (replacement request `01a27c94-d14f-75d0-aafd-0460d8e4c589`) and on the individual minor release are still pending. After both decisions, record the authorization and send the Praetor only the checksums of the files that changed. The Praetor closes the plan and confirms a serial Mini window only after Legacy 0166 is in production and its queue is drained.

### Execution environment decision on 2026-12-17

Decision 285 arrived from the Praetor in ai-memory `01a283c9-1a09-7911-ab83-ebbc9c909aeb`. Marcio answered “No MacBook, após a 0166 (Recomendado)”. The Run and native Verification move to the MacBook, after Legacy 0166 reaches production. The current drafts reflect the new host. The governed skill paths and the minor release ceiling return to Marcio with the closed plan. The Run awaits express authorization. The Mini's post-installation observation remains read-only on days 7 and 14.

### Bounded tooling and release decisions on 2026-12-17

The Praetor relayed Marcio's decisions 302 and 304 in ai-memory `01a28544-81af-77e2-9b97-159762414870`. The Spec authorization records the four approved skill paths, sanctioned regeneration and the individual minor release ceiling. The serial MacBook Run awaits the Praetor's explicit start notice after Legacy 0166 reaches production.
