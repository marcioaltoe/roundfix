---
status: accepted
knowledge: true
created_at: 2026-12-11T14:21:49Z
updated_at: 2026-12-11T14:21:49Z
deprecated_at: null
superseded_by: null
---

# The Baseline publishes the skills each module requires as one list that a command prints and each release ships

The upstream catalog, `marcioaltoe/skills`, keeps the setups that the Setup Snapshots mirror. To learn which skills the modules of the Context-Driven Baseline require, it had to read Roundfix's source, whose module files are not a public contract. On 2026-12-11 the maintainer approved a contract for that list (DECISÃO DE MARCIO, ai-memory `01a264e2`, relayed by the Praetor in `01a264e5`), in the format agreed with the catalog's repository (ai-memory `01a26529` and `01a2652e`).

## Decision

The Required Skills List is one JSON document that names, for each module the binary embeds, the skills that module requires:

```json
{"schema":"roundfix/baseline-required-skills/v1","modules":[{"module":"core","skills":["..."]}]}
```

- It holds one entry per module, a module that requires no skill included with an empty list. Modules are sorted by name, a module's name is the name its file carries, and each module's skills are sorted alphabetically. A skill that two modules require appears under each.
- `roundfix baseline skills list --format json` prints it from the modules the binary embeds. The command reads no repository and writes nothing.
- Each release publishes the same bytes as the asset `baseline-required-skills.json`, produced in the release job by the binary that release ships.
- The key that names the shape is `schema`, as agreed with the catalog, although the other outputs of `roundfix baseline` name theirs `schemaVersion`. A shape that a reader of `v1` cannot read takes a new identifier.

## Considered options

Naming the key `schemaVersion`, as the Baseline plan and its result do, was rejected: the reader is another repository, which agreed on `schema`, and no reader of the Baseline plan reads this list. Letting the catalog read the module files from Roundfix's source was rejected, because their shape changes with the Baseline and a default branch describes a Baseline that no release ships. A file committed to the repository was rejected for the same reason: only an asset of a release states what that release's binary requires.

## Consequences

The command's name, the key, the identifier and the two orderings are public API, and they change only with a new identifier. The release job gains one step, and a release publishes one asset that is not a binary; the Upgrade Command never takes it for one, because its name holds no platform. The list says what a module requires. It does not say what a repository installs, which depends on its Baseline Profile, nor what a Setup Snapshot lists.
