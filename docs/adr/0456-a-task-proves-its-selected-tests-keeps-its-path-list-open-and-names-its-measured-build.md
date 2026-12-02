---
status: accepted
created_at: 2026-12-02T00:16:32Z
updated_at: 2026-12-02T00:16:32Z
deprecated_at: null
superseded_by: null
knowledge: true
---

# A Task proves its selected tests, keeps its path list open and names its measured build

Legatus reported on 2026-12-01 that its Spec 0001 stopped because a test
selector passed without running the named test, a closed path list excluded
new files the same Task requested, and a memory rehearsal passed under
`go test` but exceeded its ceiling under `make verify` with `-race`.
The Task had not named the build it measured.

The Spec Consistency Check therefore reads three Task authoring rules:

- `SC-VERIFY-SELECTOR-UNPROVEN` is a gap when a Go or Cargo test selector
  lacks pass-line proof in the same Verification command. Capture verbose
  output and require each selected test's `--- PASS` or `... ok` line.
- `SC-REQUIREMENT-PATHS-EXCLUSIVE` is an error when a Requirement states
  `MUST`, a closing word (`only`, `só`, `somente`, `apenas`) and at least two
  backticked repository paths, while Context, Requirements or References
  cites a missing path outside that list and its listed directories. Include
  the new paths or directories, or leave the list open to new Context files.
- `SC-MEASUREMENT-BUILD-UNNAMED` is a gap when a Requirement pairs a memory
  or time word with a numeric resource unit but names no Measured Build.
  Name the product binary, build command or test binary with the race detector
  beside the ceiling. Strict mode promotes both gaps to errors.

These detectors read text and stat repository paths; they execute no authored
command. Completed Tasks retain their historical authoring evidence. The path
rule can miss a restriction without a closing word, and the measurement rule
can report a harmless sentence; an author can make its intent explicit in the
Task. Neither detector compares build scripts or measures resource use.

We rejected asking the advisory judge: these checks decide textual and tree
facts under [ADR-0093](0093-spec-consistency-is-checked-by-citation-never-by-inference.md),
while [ADR-0200](0200-spec-authoring-gets-an-advisory-judge-that-never-gates.md)
keeps model judgments advisory. The active corpus remains held to its claims
under [ADR-0265](0265-a-spec-proves-what-it-claims-and-every-active-spec-is-held-to-it.md).
