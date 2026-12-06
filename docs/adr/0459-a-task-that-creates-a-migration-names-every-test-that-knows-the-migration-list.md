---
status: accepted
knowledge: true
created_at: 2026-12-06T14:40:00Z
updated_at: 2026-12-06T14:40:00Z
deprecated_at: null
superseded_by: null
---

# A Task that creates a migration names every test that knows the migration list

`roundfix spec check` reports `SC-MIGRATION-CONSUMERS-UNNAMED`, an error, for each tracked test file that knows the list of a Migration Directory in which a pending non-QA Task creates a file, when the Task, or the Integration Checkpoint it names, names that test nowhere in `## Context` or `## Consumers`.

## Context

On 2026-12-05 the Indexus planned three corrections after three parked Runs (Spec 0428, the sources of its PRD): a new migration broke a test that lists the exact migrations, a test that copies every migration but one, and a test whose teardown drops a table the new migration references. The Praetor reports five Quaestor decision requests from the same cause. The write-tasks skill asked for a Consumer Declaration of each Shared Contract, without saying that a migration is one, and the check only verified the declaration's shape.

## Decision

**A migration's list is a Shared Contract the check can see.** A Migration Directory is a directory with a path component named `migrations`, `migration` or `migrate` holding tracked files of the extension the Task creates there. A tracked test file knows its list when its text cites the directory's last two path components or two or more of its file names. Each such test must be named by the Task, under `## Context` (as `interface:` when the Task changes it, `instruction:` when it only reads it) or as a Consumer Declaration suite, or by the Integration Checkpoint the Task names. The check reads tracked files only and executes no authored command.

**The rest is guidance.** The consumers of a command's exact output and of an exact contract, and a test whose teardown drops a table a migration now references, are named by the write-tasks skill, not by a detector.

## Considered Options

- **Only the skill text.** Rejected: the skill already asked for consumers and three Runs still parked in one day; a refusal before the queue (ADR-0455) costs one line in the plan.
- **Run the test suite at planning time.** Rejected: the check is structural and executes no authored command, and a suite run would cost minutes per Spec.
- **Flag any test that names one migration file.** Rejected: a test's own fixture migration is named once; two names or the directory mark a list.

## Consequences

- A plan that adds a migration names its list tests before the queue, and the Agent of the Run reads them.
- A test that cites the directory without depending on it costs one `instruction:` line.
- Adopters receive the detector with the next release.
