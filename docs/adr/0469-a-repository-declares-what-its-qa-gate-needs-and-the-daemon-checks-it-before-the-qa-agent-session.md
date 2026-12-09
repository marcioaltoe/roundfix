---
status: accepted
knowledge: true
created_at: 2026-12-09T03:10:00Z
updated_at: 2026-12-09T03:10:00Z
deprecated_at: null
superseded_by: null
---

# A repository declares what its QA gate needs, and the Daemon checks it before the QA Agent Session

A QA gate that needs a service, an environment variable, a writable store or a
host learns that one is missing only while its Agent runs a row. The row is
then blocked by the environment, the report closes `partial`, the Delivery
Queue item parks as `qa-environment-partial`, and the operator repeats the QA
by hand and archives with the QA Archive Override. A count over the Specs that
12 repositories archived from 2026-11-08 to 2026-12-09 found 62 such rows in
26 Specs: a service or a backend that was not running, storage or a database
that was not isolated, a host that the sandbox denied, a toolchain that an
isolated home hid. Nothing in Project Config says what a repository's QA gate
needs.

On 2026-12-08 the maintainer decided (decision 01a258bb) on "um perfil de
ambiente do QA, conferido antes de gastar o agente".

Project Config may hold a QA Environment Profile: the services, the environment variable names, the storage and the hosts that the repository's QA gate needs.
The Daemon checks every entry after the mechanical stage and before the QA Agent Session, and when one is missing it opens no Agent Session and writes no `partial`.
The Delivery Queue item then parks in the environment Park Class with a reason
that names each missing entry, and a Run outside the queue ends unresolved
with the same reason. After the operator provides what is missing, a Delivery
Retry carries the completed Tasks forward and repeats the check.

The check reads whether a variable is set and never its value.
A repository that declares no profile is checked for nothing.
The check is a step of its own, and the mechanical stage of ADR-0096 stays
hermetic: it reads the environment and the network, which that stage never
does.

## Considered Options

- **Roundfix provides the environment.** Rejected: starting a service or
  creating a store is the repository's own bootstrap. The profile says what
  must exist, and the operator or the repository's tooling provides it.
- **Checking the profile when the Run starts.** Rejected for now: the entries
  are needed at the gate, a Delivery Retry keeps the completed Tasks, and an
  earlier check would refuse a Run whose service is started later.
- **Accepting a QA repeated outside the Run.** Rejected: ADR-0376 keeps a QA
  Report to the evidence its own Run produced.

## Consequences

- A need that the profile does not declare still ends as an
  environment-blocked row and a `qa-environment-partial` park. The next action
  of that park names the profile.
- An older Roundfix binary refuses a Project Config that holds a key it does
  not know, so a repository declares its profile only after every machine that
  runs it is updated.
